package device_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/device"
	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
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

	// Insert test controller
	ctrlID := "ctrl-1"
	_, err = db.Exec(`INSERT INTO controllers (id, code, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		ctrlID, "CTRL01", "Test Controller", time.Now().UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		t.Fatalf("insert controller: %v", err)
	}

	// Insert test zone
	zoneID := "zone-1"
	_, err = db.Exec(`INSERT INTO zones (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		zoneID, "Main Room", time.Now().UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		t.Fatalf("insert zone: %v", err)
	}

	return db, ctrlID, zoneID
}

func TestDeviceAndPoints_Workflow(t *testing.T) {
	db, ctrlID, zoneID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	devRepo := device.NewRepository(db)
	zoneRepo := zone.NewRepository(db)
	pointRepo := iopoint.NewRepository(db)
	bus := eventbus.New()
	pointStore := iopoint.NewRuntimeStore(pointRepo, bus)
	devSvc := device.NewService(devRepo, zoneRepo, pointRepo, pointStore)

	// 1. Create Device Type
	dt, err := devSvc.CreateDeviceType(ctx, device.CreateDeviceTypeInput{
		Name: "HVAC Fan",
	})
	if err != nil {
		t.Fatalf("CreateDeviceType: %v", err)
	}
	if dt.ID == "" {
		t.Fatalf("expected non-empty device type id")
	}

	// 2. Create IO Points for controller
	ptCmd := &iopoint.IOPoint{
		ID:           "pt-cmd",
		ControllerID: ctrlID,
		Code:         "IO-001",
		Name:         "Fan Speed Control",
		Role:         iopoint.RoleLevelControl,
		DataType:     iopoint.DataTypeInteger,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := pointRepo.Create(ctx, ptCmd); err != nil {
		t.Fatalf("Create ptCmd: %v", err)
	}

	ptFb := &iopoint.IOPoint{
		ID:           "pt-fb",
		ControllerID: ctrlID,
		Code:         "IO-002",
		Name:         "Fan RPM Sensor",
		Role:         iopoint.RoleSensor,
		DataType:     iopoint.DataTypeFloat,
		AccessMode:   iopoint.AccessModeRead,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := pointRepo.Create(ctx, ptFb); err != nil {
		t.Fatalf("Create ptFb: %v", err)
	}

	// 3. Create Device referencing points and type
	dev, err := devSvc.CreateDevice(ctx, device.CreateDeviceInput{
		Name:                     "Exhaust Fan 1",
		TypeID:                   &dt.ID,
		ZoneID:                   &zoneID,
		PrimaryCommandIOPointID:  &ptCmd.ID,
		PrimaryFeedbackIOPointID: &ptFb.ID,
	})
	if err != nil {
		t.Fatalf("CreateDevice: %v", err)
	}
	if dev.Type == nil || dev.Type.Name != "HVAC Fan" {
		t.Errorf("expected embedded type HVAC Fan, got %v", dev.Type)
	}
	if dev.Zone == nil || dev.Zone.Name != "Main Room" {
		t.Errorf("expected embedded zone Main Room, got %v", dev.Zone)
	}
	if dev.PrimaryCommandIOPoint == nil || dev.PrimaryCommandIOPoint.Code != "IO-001" {
		t.Errorf("expected embedded command point IO-001, got %v", dev.PrimaryCommandIOPoint)
	}

	// 4. Attach points to Device
	err = devSvc.AttachIOPoints(ctx, dev.ID, []string{ptCmd.ID, ptFb.ID})
	if err != nil {
		t.Fatalf("AttachIOPoints: %v", err)
	}

	// Ingest realtime value into store
	pointStore.IngestData(ctx, ctrlID, map[string]any{"IO-002": 1200.0}, "2026-03-31T12:00:00Z")

	// Get device with all points loaded
	devWithPoints, err := devSvc.GetDeviceByID(ctx, dev.ID)
	if err != nil {
		t.Fatalf("GetDeviceByID: %v", err)
	}
	if devWithPoints.IOPointCount != 2 {
		t.Errorf("expected 2 io points, got %d", devWithPoints.IOPointCount)
	}
	if devWithPoints.PrimaryFeedbackIOPoint == nil || devWithPoints.PrimaryFeedbackIOPoint.Value != 1200.0 {
		t.Errorf("expected feedback point live value 1200.0, got %v", devWithPoints.PrimaryFeedbackIOPoint)
	}

	// 5. Detach IO Point
	err = devSvc.DetachIOPoint(ctx, dev.ID, ptCmd.ID)
	if err != nil {
		t.Fatalf("DetachIOPoint: %v", err)
	}

	devAfterDetach, err := devSvc.GetDeviceByID(ctx, dev.ID)
	if err != nil {
		t.Fatalf("GetDeviceByID after detach: %v", err)
	}
	if devAfterDetach.IOPointCount != 1 {
		t.Errorf("expected 1 io point after detach, got %d", devAfterDetach.IOPointCount)
	}
	if devAfterDetach.PrimaryCommandIOPointID != nil {
		t.Errorf("expected primary_command_io_point_id to be cleared after detaching primary command point, got %v", devAfterDetach.PrimaryCommandIOPointID)
	}

	// 6. Test ListDeviceIOPoints
	attachedPoints, err := devSvc.ListDeviceIOPoints(ctx, dev.ID)
	if err != nil {
		t.Fatalf("ListDeviceIOPoints: %v", err)
	}
	if len(attachedPoints) != 1 || attachedPoints[0].ID != ptFb.ID {
		t.Fatalf("expected attached points to have ptFb, got %v", attachedPoints)
	}
	if attachedPoints[0].Value != 1200.0 {
		t.Errorf("expected attached point live value 1200.0, got %v", attachedPoints[0].Value)
	}

	// 7. Test ListAvailableIOPoints
	avail, _, err := devSvc.ListAvailableIOPoints(ctx, "", "", "", "", 50)
	if err != nil {
		t.Fatalf("ListAvailableIOPoints: %v", err)
	}
	if len(avail) != 1 || avail[0].ID != ptCmd.ID {
		t.Fatalf("expected available points to have ptCmd, got %v", avail)
	}
	if avail[0].Controller == nil || avail[0].Controller.Name != "Test Controller" {
		t.Errorf("expected controller embedded in available point, got %v", avail[0].Controller)
	}

	// Available points with matching search
	availSearch, _, err := devSvc.ListAvailableIOPoints(ctx, ctrlID, "", "Speed", "", 50)
	if err != nil {
		t.Fatalf("ListAvailableIOPoints search: %v", err)
	}
	if len(availSearch) != 1 {
		t.Errorf("expected 1 match for search 'Speed', got %d", len(availSearch))
	}

	// Available points with non-matching search
	availEmpty, _, err := devSvc.ListAvailableIOPoints(ctx, ctrlID, "", "NonExistent", "", 50)
	if err != nil {
		t.Fatalf("ListAvailableIOPoints non-matching: %v", err)
	}
	if len(availEmpty) != 0 {
		t.Errorf("expected 0 match, got %d", len(availEmpty))
	}
}

func TestDevicePrimaryPoints_AccessModeValidation(t *testing.T) {
	db, ctrlID, zoneID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	devRepo := device.NewRepository(db)
	zoneRepo := zone.NewRepository(db)
	pointRepo := iopoint.NewRepository(db)
	bus := eventbus.New()
	pointStore := iopoint.NewRuntimeStore(pointRepo, bus)
	devSvc := device.NewService(devRepo, zoneRepo, pointRepo, pointStore)

	// Create points: one read-only, one read_write, one write-only
	ptReadOnly := &iopoint.IOPoint{
		ID:           "pt-ro",
		ControllerID: ctrlID,
		Code:         "IO-RO",
		Name:         "Read Only Point",
		Role:         iopoint.RoleSensor,
		DataType:     iopoint.DataTypeFloat,
		AccessMode:   iopoint.AccessModeRead,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	_ = pointRepo.Create(ctx, ptReadOnly)

	ptWriteOnly := &iopoint.IOPoint{
		ID:           "pt-wo",
		ControllerID: ctrlID,
		Code:         "IO-WO",
		Name:         "Write Only Point",
		Role:         iopoint.RoleButtonControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   "write",
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	_ = pointRepo.Create(ctx, ptWriteOnly)

	ptReadWrite := &iopoint.IOPoint{
		ID:           "pt-rw",
		ControllerID: ctrlID,
		Code:         "IO-RW",
		Name:         "Read Write Point",
		Role:         iopoint.RoleSwitchControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	_ = pointRepo.Create(ctx, ptReadWrite)

	// 1. Primary Command rejects read-only point
	_, err := devSvc.CreateDevice(ctx, device.CreateDeviceInput{
		Name:                    "Dev Invalid Cmd",
		ZoneID:                  &zoneID,
		PrimaryCommandIOPointID: &ptReadOnly.ID,
	})
	if err == nil {
		t.Fatalf("expected error assigning read-only point to primary command")
	}

	// 2. Primary Feedback rejects write-only point
	_, err = devSvc.CreateDevice(ctx, device.CreateDeviceInput{
		Name:                     "Dev Invalid Fb",
		ZoneID:                   &zoneID,
		PrimaryFeedbackIOPointID: &ptWriteOnly.ID,
	})
	if err == nil {
		t.Fatalf("expected error assigning write-only point to primary feedback")
	}

	// 3. Valid assignment: command is read_write, feedback is read
	dev, err := devSvc.CreateDevice(ctx, device.CreateDeviceInput{
		Name:                     "Dev Valid",
		ZoneID:                   &zoneID,
		PrimaryCommandIOPointID:  &ptReadWrite.ID,
		PrimaryFeedbackIOPointID: &ptReadOnly.ID,
	})
	if err != nil {
		t.Fatalf("CreateDevice failed with valid points: %v", err)
	}

	// 4. Update with invalid command point should fail
	_, err = devSvc.UpdateDevice(ctx, dev.ID, device.UpdateDeviceInput{
		PrimaryCommandIOPointID: &ptReadOnly.ID,
	})
	if err == nil {
		t.Fatalf("expected error updating primary command to read-only point")
	}

	// 5. Update primary feedback to read_write point should succeed
	updated, err := devSvc.UpdateDevice(ctx, dev.ID, device.UpdateDeviceInput{
		PrimaryFeedbackIOPointID: &ptReadWrite.ID,
	})
	if err != nil {
		t.Fatalf("UpdateDevice failed with read_write feedback point: %v", err)
	}
	if updated.PrimaryFeedbackIOPointID == nil || *updated.PrimaryFeedbackIOPointID != ptReadWrite.ID {
		t.Errorf("expected feedback point to be ptReadWrite")
	}
}

func TestDeviceOrder_AndCursorPagination(t *testing.T) {
	db, _, zoneID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	devRepo := device.NewRepository(db)
	zoneRepo := zone.NewRepository(db)
	pointRepo := iopoint.NewRepository(db)
	devSvc := device.NewService(devRepo, zoneRepo, pointRepo, nil)

	d1, err := devSvc.CreateDevice(ctx, device.CreateDeviceInput{Name: "Dev 1", ZoneID: &zoneID})
	if err != nil {
		t.Fatalf("create d1: %v", err)
	}
	d2, err := devSvc.CreateDevice(ctx, device.CreateDeviceInput{Name: "Dev 2", ZoneID: &zoneID})
	if err != nil {
		t.Fatalf("create d2: %v", err)
	}
	d3, err := devSvc.CreateDevice(ctx, device.CreateDeviceInput{Name: "Dev 3", ZoneID: &zoneID})
	if err != nil {
		t.Fatalf("create d3: %v", err)
	}

	if d1.DisplayOrder != 0 || d2.DisplayOrder != 1 || d3.DisplayOrder != 2 {
		t.Fatalf("expected auto display_order 0,1,2 got %d,%d,%d", d1.DisplayOrder, d2.DisplayOrder, d3.DisplayOrder)
	}

	// Reject empty, duplicate, or unknown IDs
	if err := devSvc.UpdateDeviceOrder(ctx, []string{}); err == nil {
		t.Fatalf("expected error on empty order")
	}
	if err := devSvc.UpdateDeviceOrder(ctx, []string{d1.ID, d1.ID}); err == nil {
		t.Fatalf("expected error on duplicate id")
	}
	if err := devSvc.UpdateDeviceOrder(ctx, []string{d1.ID, "non-existent"}); err == nil {
		t.Fatalf("expected error on unknown id")
	}

	// Reorder subset (d3, d1) -> d2 should follow at index 2
	if err := devSvc.UpdateDeviceOrder(ctx, []string{d3.ID, d1.ID}); err != nil {
		t.Fatalf("UpdateDeviceOrder: %v", err)
	}

	ordered, err := devSvc.ListDeviceOrder(ctx)
	if err != nil {
		t.Fatalf("ListDeviceOrder: %v", err)
	}
	if len(ordered) != 3 || ordered[0].ID != d3.ID || ordered[1].ID != d1.ID || ordered[2].ID != d2.ID {
		t.Fatalf("unexpected order: %+v", ordered)
	}

	// Verify keyset cursor pagination with limit=2
	page1, meta1, err := devSvc.ListDevices(ctx, "", 2, "", "", "")
	if err != nil || len(page1) != 2 || !meta1.HasMore {
		t.Fatalf("page1 unexpected: len=%d hasMore=%v err=%v", len(page1), meta1.HasMore, err)
	}
	page2, meta2, err := devSvc.ListDevices(ctx, meta1.NextCursor, 2, "", "", "")
	if err != nil || len(page2) != 1 || meta2.HasMore {
		t.Fatalf("page2 unexpected: len=%d hasMore=%v err=%v", len(page2), meta2.HasMore, err)
	}
	if page1[0].ID != d3.ID || page1[1].ID != d1.ID || page2[0].ID != d2.ID {
		t.Fatalf("cursor pagination order mismatch: %s, %s, %s", page1[0].ID, page1[1].ID, page2[0].ID)
	}
}
