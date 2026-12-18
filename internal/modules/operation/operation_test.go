package operation_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/modules/operation"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) (*sql.DB, string, string) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	ctrlID := "ctrl-1"
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = db.Exec(`INSERT INTO controllers (id, code, name, is_enabled, is_online, created_at, updated_at) VALUES (?, ?, ?, 1, 1, ?, ?)`,
		ctrlID, "CTRL01", "Main Controller", now, now)
	if err != nil {
		t.Fatalf("insert controller: %v", err)
	}

	zoneID := "zone-1"
	_, err = db.Exec(`INSERT INTO zones (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		zoneID, "Living Room", now, now)
	if err != nil {
		t.Fatalf("insert zone: %v", err)
	}

	return db, ctrlID, zoneID
}

func TestOperationService_ListOperations(t *testing.T) {
	db, ctrlID, zoneID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)

	// 1. Insert Device Type
	dtID := "dt-1"
	_, err := db.Exec(`INSERT INTO device_types (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		dtID, "Fan Device", now, now)
	if err != nil {
		t.Fatalf("insert device type: %v", err)
	}

	// 2. Insert IO Points
	pt1 := "pt-1"
	pt2 := "pt-2"
	pt3 := "pt-3"
	_, _ = db.Exec(`INSERT INTO io_points (id, controller_id, code, name, role, data_type, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 'boolean', ?, ?)`,
		pt1, ctrlID, "IO-001", "Power Switch", "switch_control", now, now)
	_, _ = db.Exec(`INSERT INTO io_points (id, controller_id, code, name, role, data_type, unit, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 'number', 'RPM', ?, ?)`,
		pt2, ctrlID, "IO-002", "Fan Speed", "sensor", now, now)
	_, _ = db.Exec(`INSERT INTO io_points (id, controller_id, code, name, role, data_type, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 'sensor', ?, ?)`,
		pt3, ctrlID, "IO-003", "Status Indicator", "sensor", now, now)

	// 3. Insert Device with primary points
	devID := "dev-1"
	_, err = db.Exec(`INSERT INTO devices (id, name, type_id, zone_id, is_enabled, display_order, primary_command_io_point_id, primary_feedback_io_point_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, 1, ?, ?, ?, ?)`,
		devID, "Ceiling Fan", dtID, zoneID, pt1, pt2, now, now)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}

	// Attach all 3 points to device
	_, _ = db.Exec(`UPDATE io_points SET device_id = ? WHERE id IN (?, ?, ?)`, devID, pt1, pt2, pt3)

	pointRepo := iopoint.NewRepository(db)
	bus := eventbus.New()
	pointStore := iopoint.NewRuntimeStore(pointRepo, bus)
	pointStore.IngestData(ctx, ctrlID, map[string]any{"IO-001": true, "IO-002": 1500.0}, now)

	opRepo := operation.NewRepository(db)
	opSvc := operation.NewService(opRepo, pointStore)

	items, _, err := opSvc.ListOperations(ctx, "", "", "", 50)
	if err != nil {
		t.Fatalf("ListOperations error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	item := items[0]
	if item.Name != "Ceiling Fan" {
		t.Errorf("expected device name 'Ceiling Fan', got '%s'", item.Name)
	}
	if !item.IsOnline {
		t.Errorf("expected is_online = true when controller is online")
	}
	if item.Controller == nil || item.Controller.Name != "Main Controller" {
		t.Errorf("expected controller embedded object with name 'Main Controller'")
	}
	if item.Zone == nil || item.Zone.Name != "Living Room" {
		t.Errorf("expected zone embedded object with name 'Living Room'")
	}
	if item.Type == nil || item.Type.Name != "Fan Device" {
		t.Errorf("expected type embedded object with name 'Fan Device'")
	}
	if item.PrimaryControl == nil || item.PrimaryControl.Value != true {
		t.Errorf("expected primary_control value true from pointStore, got %v", item.PrimaryControl)
	}
	if item.PrimaryState == nil || item.PrimaryState.Value != 1500.0 {
		t.Errorf("expected primary_state value 1500.0, got %v", item.PrimaryState)
	}
	if len(item.OtherPoints) != 1 || item.OtherPoints[0].ID != pt3 {
		t.Errorf("expected other_points to have only pt3, got %v", item.OtherPoints)
	}

	// 4. Test Controller Offline
	_, _ = db.Exec(`UPDATE controllers SET is_online = 0 WHERE id = ?`, ctrlID)
	itemsOffline, _, err := opSvc.ListOperations(ctx, "", "", "", 50)
	if err != nil {
		t.Fatalf("ListOperations offline error: %v", err)
	}
	if itemsOffline[0].IsOnline {
		t.Errorf("expected device is_online = false when controller is offline")
	}
	if itemsOffline[0].Controller.IsOnline {
		t.Errorf("expected controller.is_online = false")
	}
}
