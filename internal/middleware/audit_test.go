package middleware

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"
)

func setupAuditMiddlewareTestDB(t *testing.T) *auditlog.Service {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
	CREATE TABLE audit_logs (
		id TEXT PRIMARY KEY,
		actor_type TEXT NOT NULL,
		actor_id TEXT,
		actor_name TEXT NOT NULL,
		actor_identifier TEXT,
		action TEXT NOT NULL,
		resource_type TEXT NOT NULL,
		resource_id TEXT,
		resource_name TEXT,
		status TEXT NOT NULL,
		error_code TEXT,
		reason TEXT,
		before_data TEXT,
		after_data TEXT,
		metadata TEXT,
		created_at TEXT NOT NULL
	);`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	svc := auditlog.NewService(auditlog.NewRepository(db), 30, nil)
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestAuditMiddleware(t *testing.T) {
	svc := setupAuditMiddlewareTestDB(t)

	r := chi.NewRouter()
	r.Use(Audit(svc))
	r.Post("/api/v1/devices/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":"dev-1","name":"Relay 1"}}`))
	})
	r.Post("/api/v1/controllers/{id}/config/apply", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"invalid","message":"board offline"}}`))
	})
	r.Post("/api/v1/io-points/{id}/write", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true}`))
	})
	r.Post("/api/v1/io-points/{id}/simulate", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{"ok":true,"id":"pt-1","value":1}}`))
	})
	r.Post("/api/v1/controllers/{id}/firmware", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":"ctrl-1","name":"Ctrl 1"}}`))
	})
	r.Delete("/api/v1/automation/logs", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true}`))
	})
	r.Get("/api/v1/system/backup/export", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("backup-bytes"))
	})

	// 1. Device create -> recorded as success
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/devices/", bytes.NewBufferString(`{"name":"Relay 1"}`))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)

	// 2. Controller apply config failure -> recorded as failure with reason
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/controllers/ctrl-1/config/apply", nil)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)

	// 3. IO point write -> skipped (handled by activity_logs)
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/io-points/pt-1/write", bytes.NewBufferString(`{"value":1}`))
	req3.Header.Set("Content-Type", "application/json")
	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, req3)

	// 3b. IO point simulate -> skipped (handled by activity_logs)
	req3b := httptest.NewRequest(http.MethodPost, "/api/v1/io-points/pt-1/simulate", bytes.NewBufferString(`{"value":1}`))
	req3b.Header.Set("Content-Type", "application/json")
	rec3b := httptest.NewRecorder()
	r.ServeHTTP(rec3b, req3b)

	// 4. Controller firmware upload -> recorded as upload_firmware
	req4 := httptest.NewRequest(http.MethodPost, "/api/v1/controllers/ctrl-1/firmware", nil)
	rec4 := httptest.NewRecorder()
	r.ServeHTTP(rec4, req4)

	// 5. Automation logs clear -> recorded as automation_log / delete
	req5 := httptest.NewRequest(http.MethodDelete, "/api/v1/automation/logs", nil)
	rec5 := httptest.NewRecorder()
	r.ServeHTTP(rec5, req5)

	// 6. Backup export -> recorded as system / export
	req6 := httptest.NewRequest(http.MethodGet, "/api/v1/system/backup/export", nil)
	rec6 := httptest.NewRecorder()
	r.ServeHTTP(rec6, req6)

	logs, _, err := svc.List(context.Background(), auditlog.ListFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list audit logs: %v", err)
	}
	if len(logs) != 5 {
		t.Fatalf("expected 5 audit logs, got %d", len(logs))
	}

	if logs[0].ResourceType != "system" || logs[0].Action != "export" || logs[0].Status != "success" {
		t.Fatalf("unexpected export log: %+v", logs[0])
	}
	if logs[1].ResourceType != "automation_log" || logs[1].Action != "delete" || logs[1].Status != "success" {
		t.Fatalf("unexpected automation_log delete log: %+v", logs[1])
	}
	if logs[2].ResourceType != "controller" || logs[2].Action != "upload_firmware" || logs[2].Status != "success" {
		t.Fatalf("unexpected firmware log: %+v", logs[2])
	}
	if logs[3].ResourceType != "controller" || logs[3].Action != "apply_config" || logs[3].Status != "failure" {
		t.Fatalf("unexpected apply_config log: %+v", logs[3])
	}
	if logs[3].ErrorCode == nil || *logs[3].ErrorCode != "invalid" {
		t.Fatalf("expected error_code 'invalid', got %v", logs[3].ErrorCode)
	}
	if logs[3].Reason == nil || *logs[3].Reason != "board offline" {
		t.Fatalf("expected reason 'board offline', got %v", logs[3].Reason)
	}

	if logs[4].ResourceType != "device" || logs[4].Action != "create" || logs[4].Status != "success" {
		t.Fatalf("unexpected device create log: %+v", logs[4])
	}
	if logs[4].ResourceName == nil || *logs[4].ResourceName != "Relay 1" {
		t.Fatalf("expected resource_name 'Relay 1', got %v", logs[4].ResourceName)
	}
}
