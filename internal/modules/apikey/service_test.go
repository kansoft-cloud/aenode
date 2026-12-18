package apikey

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	schema := `
	CREATE TABLE IF NOT EXISTS api_keys (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		key_hash TEXT UNIQUE NOT NULL,
		key_prefix TEXT NOT NULL,
		permissions TEXT NOT NULL DEFAULT '{}',
		metadata TEXT NOT NULL DEFAULT '{}',
		expires_at TEXT,
		last_used_at TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		revoked_at TEXT
	);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("exec schema: %v", err)
	}
	return db
}

func TestAPIKey_CreateAndValidate(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	svc := NewService(repo)
	ctx := context.Background()

	// 1. Create key
	gen, err := svc.Create(ctx, CreateAPIKeyInput{
		Name: "CTL-001 Controller API Key",
		Permissions: map[string]string{
			"controller": "manage",
		},
		Metadata: map[string]any{
			"controller_id": "ctrl-uuid-123",
		},
	})
	if err != nil {
		t.Fatalf("create api key failed: %v", err)
	}

	if gen.RawKey == "" || len(gen.RawKey) < 10 {
		t.Fatalf("invalid raw key: %s", gen.RawKey)
	}

	// 2. Validate key
	validKey, err := svc.Validate(ctx, gen.RawKey)
	if err != nil {
		t.Fatalf("validate api key failed: %v", err)
	}

	if validKey.Name != "CTL-001 Controller API Key" {
		t.Fatalf("unexpected name: %s", validKey.Name)
	}
	if validKey.ControllerID() != "ctrl-uuid-123" {
		t.Fatalf("unexpected controller_id: %s", validKey.ControllerID())
	}
	if validKey.Permissions["controller"] != "manage" {
		t.Fatalf("unexpected permission: %v", validKey.Permissions)
	}

	// 3. Revoke key
	if err := svc.Revoke(ctx, validKey.ID); err != nil {
		t.Fatalf("revoke key failed: %v", err)
	}

	// 4. Validate revoked key
	_, err = svc.Validate(ctx, gen.RawKey)
	if err != ErrAPIKeyRevoked {
		t.Fatalf("expected ErrAPIKeyRevoked, got: %v", err)
	}
}
