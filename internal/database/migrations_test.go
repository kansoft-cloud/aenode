package database

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRunMigrations_FreshDatabase(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations failed: %v", err)
	}

	var version int
	if err := db.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if version != 7 {
		t.Errorf("expected user_version 7, got %d", version)
	}

	// Verify trigger and cleanup on delete
	_, err = db.Exec(`
		INSERT INTO controllers (id, code, name, protocol, created_at, updated_at)
		VALUES ('ctrl-1', 'C1', 'Ctrl 1', 'mqtt', '2026-10-17T00:00:00Z', '2026-10-17T00:00:00Z');
		INSERT INTO devices (id, name, primary_command_io_point_id, primary_feedback_io_point_id, created_at, updated_at)
		VALUES ('dev-1', 'Dev 1', 'pt-cmd', 'pt-fb', '2026-10-17T00:00:00Z', '2026-10-17T00:00:00Z');
		INSERT INTO io_points (id, controller_id, device_id, code, name, role, created_at, updated_at)
		VALUES ('pt-cmd', 'ctrl-1', 'dev-1', 'CMD', 'Command Pt', 'switch_control', '2026-10-17T00:00:00Z', '2026-10-17T00:00:00Z'),
		       ('pt-fb', 'ctrl-1', 'dev-1', 'FB', 'Feedback Pt', 'status', '2026-10-17T00:00:00Z', '2026-10-17T00:00:00Z');
	`)
	if err != nil {
		t.Fatalf("failed to insert test data for trigger: %v", err)
	}

	// Delete pt-cmd, verify primary_command_io_point_id is cleared to NULL
	if _, err := db.Exec("DELETE FROM io_points WHERE id = 'pt-cmd';"); err != nil {
		t.Fatalf("delete pt-cmd failed: %v", err)
	}
	var cmdID, fbID sql.NullString
	if err := db.QueryRow("SELECT primary_command_io_point_id, primary_feedback_io_point_id FROM devices WHERE id = 'dev-1';").Scan(&cmdID, &fbID); err != nil {
		t.Fatalf("query device failed: %v", err)
	}
	if cmdID.Valid {
		t.Errorf("expected primary_command_io_point_id to be NULL, got %s", cmdID.String)
	}
	if !fbID.Valid || fbID.String != "pt-fb" {
		t.Errorf("expected primary_feedback_io_point_id to remain pt-fb, got %v", fbID)
	}

	// Verify tables exist
	var count int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='controller_configs';").Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected table controller_configs to exist, count=%d, err=%v", count, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='scenes';").Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected table scenes to exist, count=%d, err=%v", count, err)
	}

	// Verify automations table has mode, triggers_json, steps_json, schedule_states_json
	var autoColCount int
	if err := db.QueryRow("SELECT count(*) FROM pragma_table_info('automations') WHERE name IN ('mode', 'triggers_json', 'steps_json', 'schedule_states_json');").Scan(&autoColCount); err != nil {
		t.Fatalf("pragma_table_info automations failed: %v", err)
	}
	if autoColCount != 4 {
		t.Errorf("expected 4 workflow columns on automations table, got %d", autoColCount)
	}
	var rulesTableCount int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='rules';").Scan(&rulesTableCount); err != nil {
		t.Fatalf("check rules table failed: %v", err)
	}
	if rulesTableCount != 0 {
		t.Errorf("expected rules table not to be created on fresh database, got %d", rulesTableCount)
	}

	// Verify devices table no longer has mode column
	var modeColCount int
	if err := db.QueryRow("SELECT count(*) FROM pragma_table_info('devices') WHERE name='mode';").Scan(&modeColCount); err != nil {
		t.Fatalf("pragma_table_info devices failed: %v", err)
	}
	if modeColCount != 0 {
		t.Errorf("expected mode column to be dropped from devices table, got %d", modeColCount)
	}
}

func TestRunMigrations_ExistingDatabase(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	// Simulate an existing database already at version 6
	if _, err := db.Exec("PRAGMA user_version = 6;"); err != nil {
		t.Fatalf("set user_version: %v", err)
	}

	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations should not fail: %v", err)
	}

	var version int
	if err := db.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if version != 7 {
		t.Errorf("expected user_version to advance to 7, got %d", version)
	}
}

func TestRunMigrations_NewerVersionFails(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec("PRAGMA user_version = 27;"); err != nil {
		t.Fatalf("set user_version: %v", err)
	}

	if err := RunMigrations(db); err == nil {
		t.Fatal("expected error when database user_version is newer than latest migration, got nil")
	}
}
