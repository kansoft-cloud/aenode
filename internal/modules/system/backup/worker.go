package backup

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
)

type CloudConfigProvider func() (cloudURL, nodeToken string)

type Worker struct {
	svc            *Service
	db             *sql.DB
	log            *slog.Logger
	stopCh         chan struct{}
	checkTicker    *time.Ticker
	httpClient     *http.Client
	configProvider CloudConfigProvider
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

func (w *Worker) Start() {
	// Kiểm tra chu kỳ mỗi 15 phút
	w.checkTicker = time.NewTicker(15 * time.Minute)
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
	// Kiểm tra một lần sau khi khởi động 15 giây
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

func (w *Worker) checkAndExecuteBackup() {
	// 1. Kiểm tra xem Node đã kết nối với Cloud chưa
	var cloudURL, nodeToken string
	if w.configProvider != nil {
		cloudURL, nodeToken = w.configProvider()
	}
	if strings.TrimSpace(cloudURL) == "" {
		cloudURL, _ = database.GetSetting(w.db, "cloud_tunnel_url")
	}
	if strings.TrimSpace(nodeToken) == "" {
		nodeToken, _ = database.GetSetting(w.db, "cloud_node_token")
	}
	if strings.TrimSpace(cloudURL) == "" || strings.TrimSpace(nodeToken) == "" {
		return // Chưa ghép nối với Cloud, bỏ qua
	}

	// 2. Kiểm tra chu kỳ sao lưu (mặc định 24h, có thể cấu hình 8h hoặc 1h theo gói)
	intervalHoursStr, _ := database.GetSetting(w.db, "backup_interval_hours")
	intervalHours, err := strconv.Atoi(intervalHoursStr)
	if err != nil || intervalHours <= 0 {
		intervalHours = 24
	}

	lastPushedAtStr, _ := database.GetSetting(w.db, "backup_last_pushed_at")
	if lastPushedAtStr != "" {
		if lastPushedAt, parseErr := time.Parse(time.RFC3339, lastPushedAtStr); parseErr == nil {
			elapsed := time.Since(lastPushedAt)
			if elapsed < time.Duration(intervalHours)*time.Hour {
				// Chưa tới thời hạn chu kỳ tiếp theo
				return
			}
		}
	}

	// 3. Thực hiện tạo Snapshot và đẩy lên Cloud (tối đa 3 lần thử)
	for attempt := 1; attempt <= 3; attempt++ {
		success, shouldRetry := w.executeBackupOnce(cloudURL, nodeToken)
		if success {
			return
		}
		if !shouldRetry {
			return
		}
		w.log.Warn("backup attempt failed, will retry in 15 seconds", "attempt", attempt)
		time.Sleep(15 * time.Second)
	}
}

func (w *Worker) executeBackupOnce(cloudURL, nodeToken string) (success bool, shouldRetry bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	meta, file, cleanup, err := w.svc.CreateSnapshotArchive(ctx)
	if err != nil {
		w.log.Error("failed to create snapshot archive for auto backup", "error", err)
		return false, false
	}
	defer cleanup()

	// 4. Change Detection: Nếu hash giống hệt lần trước -> dữ liệu không đổi -> bỏ qua upload (0 bytes)
	lastSHA, _ := database.GetSetting(w.db, "backup_last_pushed_sha256")
	if lastSHA != "" && strings.EqualFold(lastSHA, meta.SHA256) {
		w.log.Info("database snapshot unchanged since last backup, skipping upload to save bandwidth",
			"sha256", meta.SHA256,
			"size_bytes", meta.CompressedSizeBytes)
		_ = database.SetSetting(w.db, "backup_last_pushed_at", time.Now().UTC().Format(time.RFC3339))
		return true, false
	}

	// 5. Chuẩn hóa URL upload (luôn đảm bảo có scheme http:// hoặc https://)
	baseURL := resolveHTTPBaseURL(cloudURL)
	if baseURL == "" {
		w.log.Warn("cannot resolve cloud HTTP base URL from cloudURL", "cloudURL", cloudURL)
		return false, false
	}
	uploadURL := baseURL + "/api/v1/nodes/backup/upload"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, file)
	if err != nil {
		w.log.Error("failed to create backup upload request", "error", err)
		return false, false
	}

	req.Header.Set("Authorization", "Bearer "+nodeToken)
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Backup-Filename", meta.FileName)
	req.Header.Set("X-Backup-SHA256", meta.SHA256)
	req.Header.Set("X-Backup-Raw-Size", strconv.FormatInt(meta.SizeBytes, 10))
	req.Header.Set("Content-Length", strconv.FormatInt(meta.CompressedSizeBytes, 10))

	resp, err := w.httpClient.Do(req)
	if err != nil {
		w.log.Warn("network error uploading backup to cloud", "error", err, "url", uploadURL)
		return false, true
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		w.log.Warn("cloud server returned error on backup upload", "status", resp.StatusCode, "response", string(body))
		return false, resp.StatusCode >= 500
	}

	// Ghi nhận thành công
	_ = database.SetSetting(w.db, "backup_last_pushed_sha256", meta.SHA256)
	_ = database.SetSetting(w.db, "backup_last_pushed_at", time.Now().UTC().Format(time.RFC3339))

	w.log.Info("auto backup successfully pushed to cloud",
		"file_name", meta.FileName,
		"compressed_size", meta.CompressedSizeBytes,
		"sha256", meta.SHA256)

	return true, false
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

