package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
)

type mockAuditRecorder struct {
	mu      sync.Mutex
	records []auditlog.RecordParams
}

func (m *mockAuditRecorder) Record(_ context.Context, params auditlog.RecordParams) error {
	m.mu.Lock()
	m.records = append(m.records, params)
	m.mu.Unlock()
	return nil
}

func (m *mockAuditRecorder) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.records)
}

func (m *mockAuditRecorder) Last() (auditlog.RecordParams, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.records) == 0 {
		return auditlog.RecordParams{}, false
	}
	return m.records[len(m.records)-1], true
}

func setupWorkerTestDB(t *testing.T) (*sql.DB, string, string) {
	t.Helper()
	db, tempDir := setupTestDB(t)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_at TEXT)`); err != nil {
		t.Fatalf("create settings: %v", err)
	}
	return db, tempDir, filepath.Join(tempDir, "test.db")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newMockHandlerClient(handler http.HandlerFunc) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			rr := httptest.NewRecorder()
			handler(rr, req)
			return rr.Result(), nil
		}),
	}
}

func TestWorker_PolicyCacheAndFallback(t *testing.T) {
	db, tempDir, dbPath := setupWorkerTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	var policyCalls atomic.Int32
	var shouldFail atomic.Bool
	due := time.Now().UTC().Add(2 * time.Hour)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/nodes/backup/policy" {
			policyCalls.Add(1)
			if shouldFail.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": CloudPolicy{
					Enabled:               true,
					PlanCode:              "pro",
					MaxSizeBytes:          150 * 1024 * 1024,
					MaxBackups:            7,
					AutoIntervalHours:     24,
					AutoLeewayMinutes:     120,
					ManualCooldownMinutes: 60,
					NextAutoDueAt:         &due,
				},
			})
		}
	})

	svc := NewService(db, "node-1", tempDir)
	svc.SetDBPath(dbPath)
	w := NewWorker(svc, db, nil)
	w.httpClient = newMockHandlerClient(handler)
	w.SetCloudConfigProvider(func() (string, string) {
		return "https://cloud.example.com", "ae-test-token-123456"
	})

	status := w.GetCloudStatus(context.Background(), false)
	if !status.CloudLinked || status.Policy == nil || status.Policy.PlanCode != "pro" {
		t.Fatalf("expected linked pro policy, got %+v", status)
	}
	if status.DBSizeBytes <= 0 {
		t.Fatalf("expected positive DBSizeBytes, got %d", status.DBSizeBytes)
	}

	// Second call without refresh=true should use cached policy
	_ = w.GetCloudStatus(context.Background(), false)
	if policyCalls.Load() != 1 {
		t.Fatalf("expected 1 policy call due to cache, got %d", policyCalls.Load())
	}

	// Force refresh while Cloud fails -> fallback to cached policy + PolicyError set
	shouldFail.Store(true)
	status2 := w.GetCloudStatus(context.Background(), true)
	if status2.Policy == nil || status2.Policy.PlanCode != "pro" {
		t.Fatalf("expected cached policy fallback, got %+v", status2.Policy)
	}
	if status2.PolicyError == "" {
		t.Fatalf("expected PolicyError to be populated when refresh fails")
	}
}

func TestWorker_AutoBackup_ToggleDueDedupeAndAudit(t *testing.T) {
	db, tempDir, dbPath := setupWorkerTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	var uploadCalls atomic.Int32
	var lastSHA string
	var mu sync.Mutex
	pastDue := time.Now().UTC().Add(-10 * time.Minute)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/nodes/backup/policy":
			mu.Lock()
			sha := lastSHA
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": CloudPolicy{
					Enabled:           true,
					PlanCode:          "free",
					MaxSizeBytes:      20 * 1024 * 1024,
					MaxBackups:        2,
					AutoIntervalHours: 168,
					NextAutoDueAt:     &pastDue,
					LastSHA256:        sha,
				},
			})
		case "/api/v1/nodes/backup/upload":
			uploadCalls.Add(1)
			_, _ = io.Copy(io.Discard, r.Body)
			mu.Lock()
			lastSHA = r.Header.Get("X-Backup-SHA256")
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    map[string]any{"deduplicated": false},
			})
		}
	})

	svc := NewService(db, "node-1", tempDir)
	svc.SetDBPath(dbPath)
	audit := &mockAuditRecorder{}
	w := NewWorker(svc, db, nil)
	w.httpClient = newMockHandlerClient(handler)
	w.SetAuditRecorder(audit)
	w.SetCloudConfigProvider(func() (string, string) {
		return "https://cloud.example.com", "ae-test-token-123456"
	})

	// 1. Disabled -> should not upload
	if err := w.SetAutoEnabled(false); err != nil {
		t.Fatalf("SetAutoEnabled(false): %v", err)
	}
	w.checkAndExecuteBackup()
	if uploadCalls.Load() != 0 {
		t.Fatalf("expected 0 uploads when auto disabled, got %d", uploadCalls.Load())
	}

	// 2. Enabled & past due -> uploads and records system audit
	if err := w.SetAutoEnabled(true); err != nil {
		t.Fatalf("SetAutoEnabled(true): %v", err)
	}
	w.checkAndExecuteBackup()
	if uploadCalls.Load() != 1 {
		t.Fatalf("expected 1 upload, got %d", uploadCalls.Load())
	}
	if audit.Count() != 1 {
		t.Fatalf("expected 1 audit record, got %d", audit.Count())
	}
	rec, _ := audit.Last()
	if rec.Action != "cloud_backup_auto" || rec.Status != "success" || rec.ActorType != "system" {
		t.Fatalf("unexpected audit record: %+v", rec)
	}

	// 3. Run again with same DB -> deduped via policy.last_sha256 -> no upload, no extra audit
	// Capture current DB SHA (after persistSuccessState wrote settings) as Cloud's last_sha256.
	metaNow, _, cleanupNow, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("CreateSnapshotArchive: %v", err)
	}
	cleanupNow()
	mu.Lock()
	lastSHA = metaNow.SHA256
	mu.Unlock()

	w.checkAndExecuteBackup()
	if uploadCalls.Load() != 1 {
		t.Fatalf("expected dedupe to skip upload, got %d", uploadCalls.Load())
	}
	if audit.Count() != 1 {
		t.Fatalf("expected no audit record on auto dedupe, got %d", audit.Count())
	}
}

func TestWorker_AutoBackup_SizeExceededAntiSpam(t *testing.T) {
	db, tempDir, dbPath := setupWorkerTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	var reportCalls atomic.Int32
	var maxBytes atomic.Int64
	maxBytes.Store(100) // Force size exceeded
	pastDue := time.Now().UTC().Add(-5 * time.Minute)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/nodes/backup/policy":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": CloudPolicy{
					Enabled:       true,
					PlanCode:      "free",
					MaxSizeBytes:  maxBytes.Load(),
					MaxBackups:    2,
					NextAutoDueAt: &pastDue,
				},
			})
		case "/api/v1/nodes/backup/report-failure":
			reportCalls.Add(1)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		case "/api/v1/nodes/backup/upload":
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"deduplicated": false}})
		}
	})

	svc := NewService(db, "node-1", tempDir)
	svc.SetDBPath(dbPath)
	audit := &mockAuditRecorder{}
	w := NewWorker(svc, db, nil)
	w.httpClient = newMockHandlerClient(handler)
	w.SetAuditRecorder(audit)
	w.SetCloudConfigProvider(func() (string, string) {
		return "https://cloud.example.com", "ae-test-token-123456"
	})

	// 1st run -> report-failure once + failure audit
	w.checkAndExecuteBackup()
	if reportCalls.Load() != 1 {
		t.Fatalf("expected 1 report-failure call, got %d", reportCalls.Load())
	}
	if audit.Count() != 1 {
		t.Fatalf("expected 1 failure audit, got %d", audit.Count())
	}
	rec, _ := audit.Last()
	if rec.Status != "failure" || rec.ErrorCode == nil || *rec.ErrorCode != "backup_size_exceeded" {
		t.Fatalf("unexpected failure audit: %+v", rec)
	}

	// 2nd run with same limit & SHA -> suppressed
	w.checkAndExecuteBackup()
	if reportCalls.Load() != 1 {
		t.Fatalf("expected report-failure to be suppressed on repeat tick, got %d", reportCalls.Load())
	}

	// Upgrade plan limit -> uploads successfully
	maxBytes.Store(10 * 1024 * 1024)
	w.checkAndExecuteBackup()
	if audit.Count() != 2 {
		t.Fatalf("expected success audit after plan upgrade, got %d", audit.Count())
	}
}

func TestWorker_PushManual_CasesAndResetState(t *testing.T) {
	db, tempDir, dbPath := setupWorkerTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	var mode atomic.Value
	mode.Store("ok")

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/nodes/backup/policy":
			m := mode.Load().(string)
			maxBytes := int64(20 * 1024 * 1024)
			if m == "size" {
				maxBytes = 100
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": CloudPolicy{
					Enabled:               true,
					PlanCode:              "pro",
					MaxSizeBytes:          maxBytes,
					MaxBackups:            7,
					ManualCooldownMinutes: 60,
				},
			})
		case "/api/v1/nodes/backup/upload":
			_, _ = io.Copy(io.Discard, r.Body)
			if mode.Load().(string) == "cooldown" {
				w.Header().Set("Retry-After", "120")
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"success": false,
					"error":   map[string]string{"code": "BACKUP_COOLDOWN_ACTIVE", "message": "cooldown"},
				})
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    map[string]any{"deduplicated": false},
			})
		case "/api/v1/nodes/backup/report-failure":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		}
	})

	svc := NewService(db, "node-1", tempDir)
	svc.SetDBPath(dbPath)
	w := NewWorker(svc, db, nil)
	w.httpClient = newMockHandlerClient(handler)
	w.SetCloudConfigProvider(func() (string, string) {
		return "https://cloud.example.com", "ae-test-token-123456"
	})

	// 1. Success
	res, err := w.PushManual(context.Background())
	if err != nil {
		t.Fatalf("PushManual success failed: %v", err)
	}
	if res.Deduplicated || res.SizeBytes <= 0 {
		t.Fatalf("unexpected PushManual result: %+v", res)
	}

	// 2. Cooldown 429
	mode.Store("cooldown")
	_, err = w.PushManual(context.Background())
	if !errors.Is(err, ErrBackupCooldown) {
		t.Fatalf("expected ErrBackupCooldown, got %v", err)
	}

	// 3. Size exceeded
	mode.Store("size")
	_, err = w.PushManual(context.Background())
	if !errors.Is(err, ErrBackupSizeExceeded) {
		t.Fatalf("expected ErrBackupSizeExceeded, got %v", err)
	}

	// 4. ResetCloudState preserves auto toggle while clearing sync/error state
	_ = w.SetAutoEnabled(false)
	w.ResetCloudState()
	if w.IsAutoEnabled() {
		t.Fatalf("expected ResetCloudState to preserve backup_auto_cloud_enabled=false")
	}
	if v, _ := database.GetSetting(db, settingLastPushedSHA256); v != "" {
		t.Fatalf("expected last_pushed_sha256 cleared, got %q", v)
	}
	if v, _ := database.GetSetting(db, settingLastError); v != "" {
		t.Fatalf("expected last_error cleared, got %q", v)
	}
}
