package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"database/sql"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
)

const (
	settingAutoCloudEnabled    = "backup_auto_cloud_enabled"
	settingLastPushedAt        = "backup_last_pushed_at"
	settingLastPushedSHA256    = "backup_last_pushed_sha256"
	settingLastSizeBytes       = "backup_last_size_bytes"
	settingLastError           = "backup_last_error"
	settingLastErrorAt         = "backup_last_error_at"
	settingLastSizeErrSHA256   = "backup_last_size_error_sha256"
	settingLastSizeErrLimit    = "backup_last_size_error_limit"
	policyCacheTTL             = time.Hour
	sizeErrorSuppressDuration  = 24 * time.Hour
	autoWorkerTickInterval     = 15 * time.Minute
)

type CloudConfigProvider func() (cloudURL, nodeToken string)

type AuditRecorder interface {
	Record(ctx context.Context, params auditlog.RecordParams) error
}

type Worker struct {
	svc             *Service
	db              *sql.DB
	log             *slog.Logger
	stopCh          chan struct{}
	checkTicker     *time.Ticker
	httpClient      *http.Client
	configProvider  CloudConfigProvider
	auditRecorder   AuditRecorder
	mu              sync.Mutex
	cachedPolicy    *CloudPolicy
	policyFetchedAt time.Time
	inProgress      bool
}

func NewWorker(svc *Service, db *sql.DB, logger *slog.Logger) *Worker {
	if logger == nil {
		logger = slog.Default()
	}
	return &Worker{
		svc:        svc,
		db:         db,
		log:        logger.With("component", "backup_worker"),
		stopCh:     make(chan struct{}),
		httpClient: &http.Client{Timeout: 180 * time.Second},
	}
}

func (w *Worker) SetCloudConfigProvider(provider CloudConfigProvider) {
	w.configProvider = provider
}

func (w *Worker) SetAuditRecorder(r AuditRecorder) {
	w.auditRecorder = r
}

func (w *Worker) Start() {
	w.checkTicker = time.NewTicker(autoWorkerTickInterval)
	go w.runLoop()
	w.log.Info("auto backup worker started")
}

func (w *Worker) Stop() {
	if w.checkTicker != nil {
		w.checkTicker.Stop()
	}
	close(w.stopCh)
	w.log.Info("auto backup worker stopped")
}

func (w *Worker) runLoop() {
	select {
	case <-time.After(15 * time.Second):
		w.checkAndExecuteBackup()
	case <-w.stopCh:
		return
	}

	for {
		select {
		case <-w.checkTicker.C:
			w.checkAndExecuteBackup()
		case <-w.stopCh:
			return
		}
	}
}

func (w *Worker) resolveCloudConfig() (baseURL, nodeToken string, linked bool) {
	if unlinked, _ := database.GetSetting(w.db, "cloud_unlinked"); unlinked == "true" {
		return "", "", false
	}

	var cloudURL string
	if w.configProvider != nil {
		cloudURL, nodeToken = w.configProvider()
	}
	if strings.TrimSpace(cloudURL) == "" {
		cloudURL, _ = database.GetSetting(w.db, "cloud_tunnel_url")
	}
	if strings.TrimSpace(nodeToken) == "" {
		nodeToken, _ = database.GetSetting(w.db, "cloud_node_token")
	}

	baseURL = resolveHTTPBaseURL(cloudURL)
	nodeToken = strings.TrimSpace(nodeToken)
	if baseURL == "" || nodeToken == "" {
		return "", "", false
	}
	return baseURL, nodeToken, true
}

func (w *Worker) IsAutoEnabled() bool {
	val, err := database.GetSetting(w.db, settingAutoCloudEnabled)
	if err != nil || strings.TrimSpace(val) == "" {
		return true
	}
	return strings.TrimSpace(val) != "false"
}

func (w *Worker) SetAutoEnabled(enabled bool) error {
	val := "false"
	if enabled {
		val = "true"
	}
	return database.SetSetting(w.db, settingAutoCloudEnabled, val)
}

func (w *Worker) ResetCloudState() {
	w.mu.Lock()
	w.cachedPolicy = nil
	w.policyFetchedAt = time.Time{}
	w.mu.Unlock()

	for _, key := range []string{
		settingLastPushedAt,
		settingLastPushedSHA256,
		settingLastSizeBytes,
		settingLastError,
		settingLastErrorAt,
		settingLastSizeErrSHA256,
		settingLastSizeErrLimit,
	} {
		_ = database.SetSetting(w.db, key, "")
	}
}

func (w *Worker) acquireUploadSlot() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.inProgress {
		return false
	}
	w.inProgress = true
	return true
}

func (w *Worker) releaseUploadSlot() {
	w.mu.Lock()
	w.inProgress = false
	w.mu.Unlock()
}

func clonePolicy(p *CloudPolicy) *CloudPolicy {
	if p == nil {
		return nil
	}
	cp := *p
	if p.NextAutoDueAt != nil {
		t := *p.NextAutoDueAt
		cp.NextAutoDueAt = &t
	}
	if p.ManualCooldownUntil != nil {
		t := *p.ManualCooldownUntil
		cp.ManualCooldownUntil = &t
	}
	return &cp
}

// FetchPolicy fetches the effective backup policy from Cloud or returns the cached copy if still fresh.
func (w *Worker) FetchPolicy(ctx context.Context, force bool) (*CloudPolicy, error) {
	baseURL, nodeToken, linked := w.resolveCloudConfig()
	if !linked {
		return nil, ErrCloudNotLinked
	}

	if !force {
		w.mu.Lock()
		if w.cachedPolicy != nil && time.Since(w.policyFetchedAt) < policyCacheTTL {
			cp := clonePolicy(w.cachedPolicy)
			w.mu.Unlock()
			return cp, nil
		}
		w.mu.Unlock()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/nodes/backup/policy", nil)
	if err != nil {
		return nil, &CloudBackupError{Err: ErrCloudUnreachable, Code: "backup_cloud_unreachable", Message: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+nodeToken)

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return nil, &CloudBackupError{Err: ErrCloudUnreachable, Code: "backup_cloud_unreachable", Message: err.Error()}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := extractCloudErrorMessage(bodyBytes, fmt.Sprintf("HTTP %d", resp.StatusCode))
		return nil, &CloudBackupError{Err: ErrCloudUnreachable, Code: "backup_cloud_unreachable", Message: msg}
	}

	var envelope struct {
		Success bool        `json:"success"`
		Data    CloudPolicy `json:"data"`
	}
	if err := json.Unmarshal(bodyBytes, &envelope); err != nil {
		return nil, &CloudBackupError{Err: ErrCloudUnreachable, Code: "backup_cloud_unreachable", Message: err.Error()}
	}

	now := time.Now().UTC()
	w.mu.Lock()
	w.cachedPolicy = clonePolicy(&envelope.Data)
	w.policyFetchedAt = now
	w.mu.Unlock()

	return &envelope.Data, nil
}

func (w *Worker) currentDBSizeBytes() int64 {
	dbPath := w.svc.DBPath()
	if dbPath == "" {
		return 0
	}
	if info, err := os.Stat(dbPath); err == nil {
		return info.Size()
	}
	return 0
}

func (w *Worker) GetCloudStatus(ctx context.Context, refresh bool) *CloudStatus {
	_, _, linked := w.resolveCloudConfig()

	w.mu.Lock()
	inProgress := w.inProgress
	cached := clonePolicy(w.cachedPolicy)
	fetchedAt := w.policyFetchedAt
	w.mu.Unlock()

	status := &CloudStatus{
		CloudLinked: linked,
		AutoEnabled: w.IsAutoEnabled(),
		InProgress:  inProgress,
		DBSizeBytes: w.currentDBSizeBytes(),
	}

	if lastAtStr, _ := database.GetSetting(w.db, settingLastPushedAt); lastAtStr != "" {
		if t, err := time.Parse(time.RFC3339, lastAtStr); err == nil {
			status.LastPushedAt = &t
		}
	}
	status.LastPushedSHA, _ = database.GetSetting(w.db, settingLastPushedSHA256)
	if lastSizeStr, _ := database.GetSetting(w.db, settingLastSizeBytes); lastSizeStr != "" {
		if n, err := strconv.ParseInt(lastSizeStr, 10, 64); err == nil {
			status.LastSizeBytes = n
		}
	}
	status.LastError, _ = database.GetSetting(w.db, settingLastError)
	if lastErrAtStr, _ := database.GetSetting(w.db, settingLastErrorAt); lastErrAtStr != "" {
		if t, err := time.Parse(time.RFC3339, lastErrAtStr); err == nil {
			status.LastErrorAt = &t
		}
	}

	if !linked {
		return status
	}

	fetchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	policy, err := w.FetchPolicy(fetchCtx, refresh)
	if err != nil {
		status.PolicyError = err.Error()
		if cached != nil {
			status.Policy = cached
			if !fetchedAt.IsZero() {
				t := fetchedAt
				status.PolicyFetchedAt = &t
			}
		}
		return status
	}

	status.Policy = policy
	w.mu.Lock()
	if !w.policyFetchedAt.IsZero() {
		t := w.policyFetchedAt
		status.PolicyFetchedAt = &t
	}
	w.mu.Unlock()

	return status
}

func (w *Worker) persistSuccessState(sha string, sizeBytes int64, now time.Time) {
	_ = database.SetSetting(w.db, settingLastPushedAt, now.UTC().Format(time.RFC3339))
	_ = database.SetSetting(w.db, settingLastPushedSHA256, sha)
	_ = database.SetSetting(w.db, settingLastSizeBytes, strconv.FormatInt(sizeBytes, 10))
	_ = database.SetSetting(w.db, settingLastError, "")
	_ = database.SetSetting(w.db, settingLastErrorAt, "")
	_ = database.SetSetting(w.db, settingLastSizeErrSHA256, "")
	_ = database.SetSetting(w.db, settingLastSizeErrLimit, "")
}

func (w *Worker) persistErrorState(errMsg string, now time.Time) {
	_ = database.SetSetting(w.db, settingLastError, errMsg)
	_ = database.SetSetting(w.db, settingLastErrorAt, now.UTC().Format(time.RFC3339))
}

func (w *Worker) updateCachedCooldown(retryAfterSec int) {
	if retryAfterSec <= 0 {
		return
	}
	until := time.Now().UTC().Add(time.Duration(retryAfterSec) * time.Second)
	w.mu.Lock()
	if w.cachedPolicy != nil {
		w.cachedPolicy.ManualCooldownUntil = &until
	}
	w.mu.Unlock()
}

func (w *Worker) reportFailure(ctx context.Context, baseURL, nodeToken, trigger, fileName string, sizeBytes int64, errMsg string) {
	payload := map[string]any{
		"trigger_type":  trigger,
		"file_name":     fileName,
		"size_bytes":    sizeBytes,
		"error_message": errMsg,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, baseURL+"/api/v1/nodes/backup/report-failure", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+nodeToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		w.log.Warn("report-failure request failed", "error", err)
		return
	}
	_ = resp.Body.Close()
}

func (w *Worker) uploadArchive(
	ctx context.Context,
	baseURL string,
	nodeToken string,
	trigger string,
	meta *ExportResult,
	file io.ReadSeeker,
) (deduplicated bool, retryable bool, err error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false, false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/v1/nodes/backup/upload", file)
	if err != nil {
		return false, false, err
	}

	req.Header.Set("Authorization", "Bearer "+nodeToken)
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Backup-Trigger", trigger)
	req.Header.Set("X-Backup-Filename", meta.FileName)
	req.Header.Set("X-Backup-SHA256", meta.SHA256)
	req.Header.Set("X-Backup-Raw-Size", strconv.FormatInt(meta.SizeBytes, 10))
	req.ContentLength = meta.CompressedSizeBytes

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return false, true, &CloudBackupError{Err: ErrCloudUnreachable, Code: "backup_cloud_unreachable", Message: err.Error()}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var envelope struct {
			Data struct {
				Deduplicated bool `json:"deduplicated"`
			} `json:"data"`
		}
		_ = json.Unmarshal(bodyBytes, &envelope)
		return envelope.Data.Deduplicated, false, nil
	}

	retryAfterSec := 0
	if ra := strings.TrimSpace(resp.Header.Get("Retry-After")); ra != "" {
		if n, convErr := strconv.Atoi(ra); convErr == nil && n > 0 {
			retryAfterSec = n
		}
	}

	cloudCode, cloudMsg := extractCloudError(bodyBytes, fmt.Sprintf("HTTP %d", resp.StatusCode))
	switch resp.StatusCode {
	case http.StatusRequestEntityTooLarge:
		return false, false, &CloudBackupError{
			Err:         ErrBackupSizeExceeded,
			Code:        "backup_size_exceeded",
			Message:     cloudMsg,
			ActualBytes: meta.CompressedSizeBytes,
		}
	case http.StatusForbidden:
		return false, false, &CloudBackupError{
			Err:     ErrBackupNotAllowed,
			Code:    "backup_not_allowed",
			Message: cloudMsg,
		}
	case http.StatusTooManyRequests:
		if cloudCode == "BACKUP_TOO_MANY_UPLOADS" {
			return false, true, &CloudBackupError{
				Err:           ErrBackupTooManyUploads,
				Code:          "backup_too_many_uploads",
				Message:       cloudMsg,
				RetryAfterSec: retryAfterSec,
			}
		}
		if cloudCode == "BACKUP_AUTO_TOO_EARLY" {
			return false, false, &CloudBackupError{
				Err:           ErrBackupCooldown,
				Code:          "BACKUP_AUTO_TOO_EARLY",
				Message:       cloudMsg,
				RetryAfterSec: retryAfterSec,
			}
		}
		return false, false, &CloudBackupError{
			Err:           ErrBackupCooldown,
			Code:          "backup_cooldown_active",
			Message:       cloudMsg,
			RetryAfterSec: retryAfterSec,
		}
	default:
		return false, resp.StatusCode >= 500, fmt.Errorf("cloud returned %d: %s", resp.StatusCode, cloudMsg)
	}
}

// PushManual executes an immediate manual cloud backup triggered by an operator.
func (w *Worker) PushManual(ctx context.Context) (*CloudPushResult, error) {
	baseURL, nodeToken, linked := w.resolveCloudConfig()
	if !linked {
		return nil, ErrCloudNotLinked
	}

	if !w.acquireUploadSlot() {
		return nil, ErrUploadInProgress
	}
	defer w.releaseUploadSlot()

	policy, err := w.FetchPolicy(ctx, true)
	if err != nil {
		return nil, err
	}
	if !policy.Enabled {
		return nil, ErrBackupNotAllowed
	}

	now := time.Now().UTC()
	if policy.ManualCooldownUntil != nil && policy.ManualCooldownUntil.After(now) {
		retryAfter := int(policy.ManualCooldownUntil.Sub(now).Seconds()) + 1
		return nil, &CloudBackupError{
			Err:           ErrBackupCooldown,
			Code:          "backup_cooldown_active",
			Message:       fmt.Sprintf("manual cooldown active, retry after %d seconds", retryAfter),
			RetryAfterSec: retryAfter,
		}
	}

	meta, file, cleanup, err := w.svc.CreateSnapshotArchive(ctx)
	if err != nil {
		w.persistErrorState(err.Error(), now)
		return nil, err
	}
	defer cleanup()

	if policy.MaxSizeBytes > 0 && meta.CompressedSizeBytes > policy.MaxSizeBytes {
		errMsg := FormatCloudSizeError(meta.CompressedSizeBytes, policy.MaxSizeBytes)
		w.reportFailure(ctx, baseURL, nodeToken, "manual", meta.FileName, meta.CompressedSizeBytes, errMsg)
		w.persistErrorState(errMsg, now)
		return nil, &CloudBackupError{
			Err:          ErrBackupSizeExceeded,
			Code:         "backup_size_exceeded",
			Message:      errMsg,
			MaxSizeBytes: policy.MaxSizeBytes,
			ActualBytes:  meta.CompressedSizeBytes,
		}
	}

	if policy.LastSHA256 != "" && strings.EqualFold(policy.LastSHA256, meta.SHA256) {
		w.persistSuccessState(meta.SHA256, meta.CompressedSizeBytes, now)
		return &CloudPushResult{
			FileName:     meta.FileName,
			SizeBytes:    meta.CompressedSizeBytes,
			SHA256:       meta.SHA256,
			Deduplicated: true,
			CreatedAt:    now,
		}, nil
	}

	deduplicated, _, err := w.uploadArchive(ctx, baseURL, nodeToken, "manual", meta, file)
	if err != nil {
		var cbErr *CloudBackupError
		if errors.As(err, &cbErr) {
			if errors.Is(cbErr.Err, ErrBackupCooldown) && cbErr.RetryAfterSec > 0 {
				w.updateCachedCooldown(cbErr.RetryAfterSec)
			}
			if errors.Is(cbErr.Err, ErrBackupSizeExceeded) {
				cbErr.MaxSizeBytes = policy.MaxSizeBytes
			}
		}
		w.persistErrorState(err.Error(), now)
		return nil, err
	}

	w.persistSuccessState(meta.SHA256, meta.CompressedSizeBytes, now)
	refreshCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	_, _ = w.FetchPolicy(refreshCtx, true)
	cancel()

	return &CloudPushResult{
		FileName:     meta.FileName,
		SizeBytes:    meta.CompressedSizeBytes,
		SHA256:       meta.SHA256,
		Deduplicated: deduplicated,
		CreatedAt:    now,
	}, nil
}

func (w *Worker) checkAndExecuteBackup() {
	baseURL, nodeToken, linked := w.resolveCloudConfig()
	if !linked || !w.IsAutoEnabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	policy, err := w.FetchPolicy(ctx, false)
	if err != nil || !policy.Enabled || policy.NextAutoDueAt == nil {
		return
	}
	if time.Now().UTC().Before(*policy.NextAutoDueAt) {
		return
	}

	if !w.acquireUploadSlot() {
		return
	}
	defer w.releaseUploadSlot()

	// Refresh policy right before snapshotting to pick up recent plan upgrades/downgrades.
	if freshPolicy, err := w.FetchPolicy(ctx, true); err == nil {
		policy = freshPolicy
	}
	if !policy.Enabled || policy.NextAutoDueAt == nil || time.Now().UTC().Before(*policy.NextAutoDueAt) {
		return
	}

	meta, file, cleanup, err := w.svc.CreateSnapshotArchive(ctx)
	if err != nil {
		w.log.Error("failed to create snapshot archive for auto backup", "error", err)
		w.persistErrorState(err.Error(), time.Now().UTC())
		w.recordAutoAudit(ctx, "failure", "backup_snapshot_failed", err.Error(), nil)
		return
	}
	defer cleanup()

	now := time.Now().UTC()
	if policy.LastSHA256 != "" && strings.EqualFold(policy.LastSHA256, meta.SHA256) {
		w.log.Info("database snapshot unchanged since last cloud backup, skipping upload",
			"sha256", meta.SHA256,
			"size_bytes", meta.CompressedSizeBytes)
		w.persistSuccessState(meta.SHA256, meta.CompressedSizeBytes, now)
		return
	}

	if policy.MaxSizeBytes > 0 && meta.CompressedSizeBytes > policy.MaxSizeBytes {
		if w.shouldSuppressSizeError(meta.SHA256, policy.MaxSizeBytes, now) {
			return
		}
		errMsg := FormatCloudSizeError(meta.CompressedSizeBytes, policy.MaxSizeBytes)
		w.reportFailure(ctx, baseURL, nodeToken, "auto_scheduled", meta.FileName, meta.CompressedSizeBytes, errMsg)
		w.persistErrorState(errMsg, now)
		_ = database.SetSetting(w.db, settingLastSizeErrSHA256, meta.SHA256)
		_ = database.SetSetting(w.db, settingLastSizeErrLimit, strconv.FormatInt(policy.MaxSizeBytes, 10))
		w.recordAutoAudit(ctx, "failure", "backup_size_exceeded", errMsg, map[string]any{
			"file_name":      meta.FileName,
			"size_bytes":     meta.CompressedSizeBytes,
			"max_size_bytes": policy.MaxSizeBytes,
			"plan_code":      policy.PlanCode,
		})
		return
	}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		deduplicated, shouldRetry, err := w.uploadArchive(ctx, baseURL, nodeToken, "auto_scheduled", meta, file)
		if err == nil {
			w.persistSuccessState(meta.SHA256, meta.CompressedSizeBytes, time.Now().UTC())
			refreshCtx, cancelRefresh := context.WithTimeout(context.Background(), 10*time.Second)
			_, _ = w.FetchPolicy(refreshCtx, true)
			cancelRefresh()

			if !deduplicated {
				w.recordAutoAudit(ctx, "success", "", "", map[string]any{
					"file_name":  meta.FileName,
					"size_bytes": meta.CompressedSizeBytes,
					"plan_code":  policy.PlanCode,
				})
				w.log.Info("auto backup successfully pushed to cloud",
					"file_name", meta.FileName,
					"compressed_size", meta.CompressedSizeBytes,
					"sha256", meta.SHA256)
			}
			return
		}

		var cbErr *CloudBackupError
		if errors.As(err, &cbErr) && cbErr.Code == "BACKUP_AUTO_TOO_EARLY" {
			refreshCtx, cancelRefresh := context.WithTimeout(context.Background(), 10*time.Second)
			_, _ = w.FetchPolicy(refreshCtx, true)
			cancelRefresh()
			return
		}

		lastErr = err
		if !shouldRetry || attempt == 3 {
			break
		}
		w.log.Warn("auto backup upload failed, retrying in 15s", "attempt", attempt, "error", err)
		select {
		case <-time.After(15 * time.Second):
		case <-w.stopCh:
			return
		}
	}

	if lastErr != nil {
		w.persistErrorState(lastErr.Error(), time.Now().UTC())
		errCode := "backup_push_failed"
		var cbErr *CloudBackupError
		if errors.As(lastErr, &cbErr) && cbErr.Code != "" {
			errCode = cbErr.Code
		}
		w.recordAutoAudit(ctx, "failure", errCode, lastErr.Error(), map[string]any{
			"file_name":  meta.FileName,
			"size_bytes": meta.CompressedSizeBytes,
			"plan_code":  policy.PlanCode,
		})
	}
}

func (w *Worker) shouldSuppressSizeError(_ string, maxSizeBytes int64, now time.Time) bool {
	lastLimit, _ := database.GetSetting(w.db, settingLastSizeErrLimit)
	lastErrAtStr, _ := database.GetSetting(w.db, settingLastErrorAt)

	if lastLimit != strconv.FormatInt(maxSizeBytes, 10) || lastErrAtStr == "" {
		return false
	}
	lastErrAt, err := time.Parse(time.RFC3339, lastErrAtStr)
	if err != nil {
		return false
	}
	return now.Sub(lastErrAt) < sizeErrorSuppressDuration
}

func (w *Worker) recordAutoAudit(ctx context.Context, status, errCode, reason string, metadata map[string]any) {
	if w.auditRecorder == nil {
		return
	}
	var errCodePtr, reasonPtr *string
	if errCode != "" {
		errCodePtr = &errCode
	}
	if reason != "" {
		reasonPtr = &reason
	}
	_ = w.auditRecorder.Record(ctx, auditlog.RecordParams{
		ActorType:    "system",
		ActorName:    "System",
		Action:       "cloud_backup_auto",
		ResourceType: "system",
		Status:       status,
		ErrorCode:    errCodePtr,
		Reason:       reasonPtr,
		Metadata:     metadata,
	})
}

func extractCloudErrorMessage(body []byte, fallback string) string {
	_, msg := extractCloudError(body, fallback)
	return msg
}

func extractCloudError(body []byte, fallback string) (code, msg string) {
	if len(body) == 0 {
		return "", fallback
	}
	var envelope struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil && envelope.Error != nil {
		code = strings.TrimSpace(envelope.Error.Code)
		msg = strings.TrimSpace(envelope.Error.Message)
	}
	if msg == "" {
		msg = fallback
	}
	return code, msg
}

func resolveHTTPBaseURL(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return ""
	}
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	if strings.HasSuffix(s, "/api/v1/tunnel/connect") {
		s = strings.TrimSuffix(s, "/api/v1/tunnel/connect")
	}
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}

	if strings.HasPrefix(s, "ws://") {
		return "http://" + strings.TrimPrefix(s, "ws://")
	}
	if strings.HasPrefix(s, "wss://") {
		return "https://" + strings.TrimPrefix(s, "wss://")
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return s
	}

	hostOnly := s
	if idx := strings.Index(hostOnly, "/"); idx != -1 {
		hostOnly = hostOnly[:idx]
	}
	if idx := strings.Index(hostOnly, ":"); idx != -1 {
		hostOnly = hostOnly[:idx]
	}
	if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
		return "http://" + s
	}
	return "https://" + s
}
