package backup

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) (*sql.DB, string) {
	tempDir, err := os.MkdirTemp("", "ae_backup_test_*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	dbPath := filepath.Join(tempDir, "test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	schema := `
	CREATE TABLE test_data (id INTEGER PRIMARY KEY, content TEXT);
	INSERT INTO test_data (content) VALUES ('hello automation engine');
	INSERT INTO test_data (content) VALUES ('beszel telemetry');
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("exec schema: %v", err)
	}

	return db, tempDir
}

func TestBackupService_CreateSnapshotArchive(t *testing.T) {
	db, tempDir := setupTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	svc := NewService(db, "station-01", tempDir)
	meta, file, cleanup, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("CreateSnapshotArchive failed: %v", err)
	}
	defer cleanup()

	if meta.FileName == "" {
		t.Errorf("expected non-empty FileName")
	}
	if meta.CompressedSizeBytes <= 0 {
		t.Errorf("expected CompressedSizeBytes > 0, got %d", meta.CompressedSizeBytes)
	}
	if len(meta.SHA256) != 64 {
		t.Errorf("expected 64-char hex SHA-256, got %s", meta.SHA256)
	}

	// Verify gzip can be uncompressed
	gzReader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatalf("NewReader gzip failed: %v", err)
	}
	defer gzReader.Close()

	uncompressed, err := io.ReadAll(gzReader)
	if err != nil {
		t.Fatalf("read uncompressed failed: %v", err)
	}
	if int64(len(uncompressed)) != meta.SizeBytes {
		t.Errorf("uncompressed size mismatch: got %d, expected %d", len(uncompressed), meta.SizeBytes)
	}
}

func TestBackupHandler_Export(t *testing.T) {
	db, tempDir := setupTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	svc := NewService(db, "hub-hanoi", tempDir)
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/backup/export", nil)
	rr := httptest.NewRecorder()

	h.Export(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	if ct := rr.Header().Get("Content-Type"); ct != "application/gzip" {
		t.Errorf("expected Content-Type application/gzip, got %s", ct)
	}
	if sha := rr.Header().Get("X-Backup-SHA256"); len(sha) != 64 {
		t.Errorf("expected 64-char X-Backup-SHA256 header, got %s", sha)
	}
	if rr.Body.Len() == 0 {
		t.Errorf("expected non-empty gzip body")
	}
}

func TestBackupService_Restore(t *testing.T) {
	db, tempDir := setupTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	dbPath := filepath.Join(tempDir, "test.db")
	svc := NewService(db, "station-restore", tempDir)
	svc.SetDBPath(dbPath)

	restarted := false
	svc.SetRestartFn(func() {
		restarted = true
	})

	// 1. Create a snapshot archive
	_, file, cleanup, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("CreateSnapshotArchive failed: %v", err)
	}
	defer cleanup()

	// 2. Perform restore into a target database
	targetDir, err := os.MkdirTemp("", "ae_target_test_*")
	if err != nil {
		t.Fatalf("create target dir: %v", err)
	}
	defer os.RemoveAll(targetDir)

	targetDBPath := filepath.Join(targetDir, "live.db")
	targetSvc := NewService(nil, "station-target", targetDir)
	targetSvc.SetDBPath(targetDBPath)
	targetSvc.SetRestartFn(func() {
		restarted = true
	})

	if err := targetSvc.RestoreFromArchive(context.Background(), file); err != nil {
		t.Fatalf("RestoreFromArchive failed: %v", err)
	}

	if !restarted {
		t.Errorf("expected restartFn to be called on successful restore")
	}

	if _, err := os.Stat(PendingRestorePath(targetDBPath)); err != nil {
		t.Fatalf("expected staged restore file to exist: %v", err)
	}
	if _, err := os.Stat(targetDBPath); !os.IsNotExist(err) {
		t.Fatalf("expected live targetDBPath not to be swapped before restart")
	}

	applied, err := ApplyPendingRestore(targetDBPath)
	if err != nil {
		t.Fatalf("ApplyPendingRestore failed: %v", err)
	}
	if !applied {
		t.Fatalf("expected ApplyPendingRestore to apply staged db")
	}
	if _, err := os.Stat(PendingRestorePath(targetDBPath)); !os.IsNotExist(err) {
		t.Fatalf("expected staged restore file to be removed after apply")
	}

	appliedAgain, err := ApplyPendingRestore(targetDBPath)
	if err != nil || appliedAgain {
		t.Fatalf("expected second ApplyPendingRestore to be no-op, got applied=%v err=%v", appliedAgain, err)
	}

	// Concurrent/duplicate restore while restart is pending must return ErrRestoreInProgress
	_, file2, cleanup2, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("CreateSnapshotArchive 2 failed: %v", err)
	}
	defer cleanup2()
	if err := targetSvc.RestoreFromArchive(context.Background(), file2); !errors.Is(err, ErrRestoreInProgress) {
		t.Fatalf("expected ErrRestoreInProgress, got %v", err)
	}

	// Verify target DB has the restored content
	checkDB, err := sql.Open("sqlite", targetDBPath)
	if err != nil {
		t.Fatalf("open restored db: %v", err)
	}
	defer checkDB.Close()

	var count int
	if err := checkDB.QueryRow("SELECT COUNT(*) FROM test_data").Scan(&count); err != nil {
		t.Fatalf("query test_data: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 restored records, got %d", count)
	}
}

func TestBackupService_ApplyPendingRestore_ReplacesExisting(t *testing.T) {
	db, tempDir := setupTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	svc := NewService(db, "station-src", tempDir)
	_, file, cleanup, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("CreateSnapshotArchive failed: %v", err)
	}
	defer cleanup()

	targetDir, err := os.MkdirTemp("", "ae_replace_test_*")
	if err != nil {
		t.Fatalf("create target dir: %v", err)
	}
	defer os.RemoveAll(targetDir)

	targetDBPath := filepath.Join(targetDir, "node.db")
	if err := os.WriteFile(targetDBPath, []byte("old-db"), 0o600); err != nil {
		t.Fatalf("write old db: %v", err)
	}
	if err := os.WriteFile(targetDBPath+"-wal", []byte("old-wal"), 0o600); err != nil {
		t.Fatalf("write old wal: %v", err)
	}
	if err := os.WriteFile(targetDBPath+"-shm", []byte("old-shm"), 0o600); err != nil {
		t.Fatalf("write old shm: %v", err)
	}

	targetSvc := NewService(nil, "station-target", targetDir)
	targetSvc.SetDBPath(targetDBPath)
	targetSvc.SetRestartFn(func() {})
	if err := targetSvc.RestoreFromArchive(context.Background(), file); err != nil {
		t.Fatalf("RestoreFromArchive failed: %v", err)
	}

	applied, err := ApplyPendingRestore(targetDBPath)
	if err != nil || !applied {
		t.Fatalf("ApplyPendingRestore failed: applied=%v err=%v", applied, err)
	}

	if _, err := os.Stat(targetDBPath + ".bak"); err != nil {
		t.Errorf("expected .bak file to exist: %v", err)
	}
	if _, err := os.Stat(targetDBPath + "-wal"); !os.IsNotExist(err) {
		t.Errorf("expected -wal to be removed")
	}
	if _, err := os.Stat(targetDBPath + "-shm"); !os.IsNotExist(err) {
		t.Errorf("expected -shm to be removed")
	}

	checkDB, err := sql.Open("sqlite", targetDBPath)
	if err != nil {
		t.Fatalf("open restored db: %v", err)
	}
	defer checkDB.Close()

	var count int
	if err := checkDB.QueryRow("SELECT COUNT(*) FROM test_data").Scan(&count); err != nil {
		t.Fatalf("query test_data: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 restored records, got %d", count)
	}
}

func TestBackupHandler_Import(t *testing.T) {
	db, tempDir := setupTestDB(t)
	defer os.RemoveAll(tempDir)
	defer db.Close()

	svc := NewService(db, "station-import", tempDir)
	svc.SetDBPath(filepath.Join(tempDir, "test.db"))

	rr := httptest.NewRecorder()
	restarted := false
	bodyAtRestart := ""
	svc.SetRestartFn(func() {
		restarted = true
		bodyAtRestart = rr.Body.String()
	})

	// Create valid archive
	_, file, cleanup, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("create archive failed: %v", err)
	}
	defer cleanup()

	h := NewHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/backup/import", file)
	req.Header.Set("Content-Type", "application/gzip")

	h.Import(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if !restarted {
		t.Errorf("expected restartFn to be called")
	}
	if bodyAtRestart == "" {
		t.Errorf("expected response body to be written before restartFn")
	}

	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			Message string `json:"message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response json: %v", err)
	}
	if !resp.Success || resp.Data.Message == "" {
		t.Errorf("expected success envelope with message, got %+v", resp)
	}

	// Second concurrent/pending import must return 409 Conflict
	_, file2, cleanup2, err := svc.CreateSnapshotArchive(context.Background())
	if err != nil {
		t.Fatalf("create archive 2 failed: %v", err)
	}
	defer cleanup2()

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/system/backup/import", file2)
	req2.Header.Set("Content-Type", "application/gzip")
	rr2 := httptest.NewRecorder()

	h.Import(rr2, req2)
	if rr2.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate import, got %d: %s", rr2.Code, rr2.Body.String())
	}
}

func TestResolveHTTPBaseURL(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"172.20.10.2:8081", "http://172.20.10.2:8081"},
		{"172.20.10.2:8081/api/v1/tunnel/connect", "http://172.20.10.2:8081"},
		{"ws://172.20.10.2:8081", "http://172.20.10.2:8081"},
		{"ws://172.20.10.2:8081/api/v1/tunnel/connect/", "http://172.20.10.2:8081"},
		{"localhost:8081", "http://localhost:8081"},
		{"http://localhost:8081", "http://localhost:8081"},
		{"https://hub.domain.com", "https://hub.domain.com"},
		{"wss://hub.domain.com/api/v1/tunnel/connect", "https://hub.domain.com"},
		{"hub.domain.com", "https://hub.domain.com"},
		{"", ""},
	}

	for _, c := range cases {
		got := resolveHTTPBaseURL(c.input)
		if got != c.expected {
			t.Errorf("resolveHTTPBaseURL(%q) = %q, expected %q", c.input, got, c.expected)
		}
	}
}

