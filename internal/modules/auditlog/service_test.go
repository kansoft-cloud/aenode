package auditlog

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}

	createTableQuery := `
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
	);
	`
	if _, err := db.Exec(createTableQuery); err != nil {
		t.Fatalf("create audit_logs table: %v", err)
	}

	return db
}

func TestAuditLogService_RecordAndList(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	svc := NewService(repo, 30, nil)
	defer svc.Close()

	ctx := context.Background()

	// 1. Record an event with sensitive data
	err := svc.Record(ctx, RecordParams{
		ActorType: "user",
		ActorName: "admin",
		Action:    "create",
		ResourceType: "user",
		Status:    "success",
		AfterData: map[string]any{
			"username": "john",
			"password": "supersecretpassword",
			"token":    "secret-token-123",
		},
	})
	if err != nil {
		t.Fatalf("record audit log: %v", err)
	}

	// 2. List logs
	logs, meta, err := svc.List(ctx, ListFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list audit logs: %v", err)
	}
	if meta.HasMore || len(logs) != 1 {
		t.Fatalf("expected 1 log, got has_more=%v len=%d", meta.HasMore, len(logs))
	}

	log := logs[0]
	if log.Action != "create" || log.ResourceType != "user" {
		t.Errorf("unexpected log content: %+v", log)
	}

	// Verify sensitive redaction
	if log.AfterDataJSON == nil {
		t.Fatal("expected after_data_json not nil")
	}
	afterStr := *log.AfterDataJSON
	if stringContains(afterStr, "supersecretpassword") || stringContains(afterStr, "secret-token-123") {
		t.Errorf("sensitive data was not redacted: %s", afterStr)
	}
	if !stringContains(afterStr, "***") {
		t.Errorf("expected *** in redacted data, got: %s", afterStr)
	}
}

func TestAuditLogService_Prune(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	svc := NewService(repo, 30, nil)
	defer svc.Close()

	ctx := context.Background()

	// Insert an old log directly into DB
	oldDate := time.Now().UTC().AddDate(0, 0, -40).Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO audit_logs (id, actor_type, actor_name, action, resource_type, status, created_at)
		VALUES ('old-1', 'system', 'System', 'test', 'system', 'success', ?)
	`, oldDate)
	if err != nil {
		t.Fatalf("insert old log: %v", err)
	}

	// Insert a new log
	err = svc.Record(ctx, RecordParams{
		ActorType:    "system",
		ActorName:    "System",
		Action:       "recent",
		ResourceType: "system",
		Status:       "success",
	})
	if err != nil {
		t.Fatalf("record new log: %v", err)
	}

	// Prune logs older than 30 days
	pruned, err := repo.PruneOlderThan(ctx, 30)
	if err != nil {
		t.Fatalf("prune failed: %v", err)
	}
	if pruned != 1 {
		t.Errorf("expected 1 pruned row, got %d", pruned)
	}

	logs, meta, err := svc.List(ctx, ListFilter{})
	if err != nil {
		t.Fatalf("list logs: %v", err)
	}
	if meta.HasMore || len(logs) != 1 || logs[0].Action != "recent" {
		t.Errorf("expected only recent log remaining, got %+v", logs)
	}
}

func stringContains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
