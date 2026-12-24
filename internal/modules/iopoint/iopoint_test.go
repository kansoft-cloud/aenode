package iopoint_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) (*sql.DB, string) {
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
	return db, ctrlID
}

func TestIOPointRepository_NextCodeAndCRUD(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)

	// Test NextCode
	code1, err := repo.GetNextCode(ctx, ctrlID)
	if err != nil {
		t.Fatalf("GetNextCode: %v", err)
	}
	if code1 != "IO-001" {
		t.Errorf("expected IO-001, got %s", code1)
	}

	// Create point 1
	p1 := &iopoint.IOPoint{
		ID:           "pt-1",
		ControllerID: ctrlID,
		Code:         code1,
		Name:         "Relay 1",
		Role:         iopoint.RoleSwitchControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := repo.Create(ctx, p1); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Next code should now be IO-002
	code2, err := repo.GetNextCode(ctx, ctrlID)
	if err != nil {
		t.Fatalf("GetNextCode 2: %v", err)
	}
	if code2 != "IO-002" {
		t.Errorf("expected IO-002, got %s", code2)
	}

	// Duplicate code conflict test
	pDup := &iopoint.IOPoint{
		ID:           "pt-dup",
		ControllerID: ctrlID,
		Code:         "io-001", // case-insensitive duplicate
		Name:         "Relay Dup",
		Role:         iopoint.RoleSwitchControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := repo.Create(ctx, pDup); err == nil {
		t.Errorf("expected conflict creating duplicate point code, got nil")
	}

	// Get point 1
	got, err := repo.GetByID(ctx, "pt-1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "Relay 1" {
		t.Errorf("expected name Relay 1, got %s", got.Name)
	}
}

func TestRuntimeStore_IngestAndRealtime(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)

	// Create point
	p := &iopoint.IOPoint{
		ID:           "pt-10",
		ControllerID: ctrlID,
		Code:         "IO-001",
		Name:         "Temp Sensor",
		Role:         iopoint.RoleSensor,
		DataType:     iopoint.DataTypeFloat,
		AccessMode:   iopoint.AccessModeRead,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	var mu sync.Mutex
	var eventReceived bool
	var receivedVal any
	bus.Subscribe("iopoint.state", func(event eventbus.Event) {
		m, ok := event.Payload.(map[string]any)
		if ok && m["point_id"] == "pt-10" {
			mu.Lock()
			eventReceived = true
			receivedVal = m["value"]
			mu.Unlock()
		}
	})

	// Ingest data
	store.IngestData(ctx, ctrlID, map[string]any{"IO-001": 25.5}, "2026-03-31T12:00:00Z")
	time.Sleep(20 * time.Millisecond)

	// Verify in-memory state
	val, ok := store.Get("pt-10")
	if !ok || val != 25.5 {
		t.Errorf("expected RAM store value 25.5, got %v (ok=%v)", val, ok)
	}

	// Verify DB update on change
	updated, err := repo.GetByID(ctx, "pt-10")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if updated.LastValue == nil || *updated.LastValue != "25.5" {
		t.Errorf("expected DB last_value 25.5, got %v", updated.LastValue)
	}

	mu.Lock()
	gotEvent := eventReceived
	gotVal := receivedVal
	mu.Unlock()
	if !gotEvent || gotVal != 25.5 {
		t.Errorf("expected eventbus event with 25.5, got received=%v, val=%v", gotEvent, gotVal)
	}
}

type mockDispatcher struct {
	called  bool
	value   any
	pulseMS uint32
	reset   any
}

func (m *mockDispatcher) DispatchPointWrite(ctx context.Context, controllerCode, pointCode, dataType string, value any, pulseMS uint32, resetVal any) error {
	m.called = true
	m.value = value
	m.pulseMS = pulseMS
	m.reset = resetVal
	return nil
}

func TestIOPointService_WritePoint(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)
	ctrlRepo := controller.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)
	svc := iopoint.NewService(repo, ctrlRepo, store, bus)

	disp := &mockDispatcher{}
	svc.SetCommandDispatcher(disp)

	// Mark controller online
	if _, err := db.Exec(`UPDATE controllers SET is_online = 1 WHERE id = ?`, ctrlID); err != nil {
		t.Fatalf("set controller online: %v", err)
	}

	// Create writable point
	p := &iopoint.IOPoint{
		ID:           "pt-w",
		ControllerID: ctrlID,
		Code:         "IO-001",
		Name:         "Switch",
		Role:         iopoint.RoleSwitchControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Write point
	err := svc.Write(ctx, "pt-w", true)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	if !disp.called || disp.value != true {
		t.Errorf("expected dispatcher called with true, got called=%v val=%v", disp.called, disp.value)
	}

	// RAM cache should be immediately updated
	val, ok := store.Get("pt-w")
	if !ok || val != true {
		t.Errorf("expected RAM store value true, got %v", val)
	}

	// Disable controller while keeping it online: Write must be rejected
	if _, err := db.Exec(`UPDATE controllers SET is_enabled = 0 WHERE id = ?`, ctrlID); err != nil {
		t.Fatalf("disable controller: %v", err)
	}
	disp.called = false
	err = svc.Write(ctx, "pt-w", false)
	if !errors.Is(err, iopoint.ErrControllerDisabled) {
		t.Fatalf("expected ErrControllerDisabled, got %v", err)
	}
	if disp.called {
		t.Errorf("expected dispatcher not to be called when controller is disabled")
	}
}

func TestIOPointService_DeleteUnbindsConfig(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)
	ctrlRepo := controller.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)
	svc := iopoint.NewService(repo, ctrlRepo, store, bus)

	// Save controller config binding pt-del
	cfgJSON := `{"schema_version":"2.0","relays":{"channels":[{"index":0,"point_id":"pt-del","point_code":"IO-001"}]}}`
	_ = ctrlRepo.SaveControllerConfig(ctx, &controller.ControllerConfig{
		ID:           "cfg-1",
		ControllerID: ctrlID,
		BoardProfile: "custom",
		ConfigJSON:   cfgJSON,
		ApplyStatus:  "applied",
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	})

	// Create point pt-del
	p := &iopoint.IOPoint{
		ID:           "pt-del",
		ControllerID: ctrlID,
		Code:         "IO-001",
		Name:         "Relay Delete",
		Role:         iopoint.RoleSwitchControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Delete point via Service
	if err := svc.Delete(ctx, "pt-del"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	// Verify unbind in controller config
	cfg, err := ctrlRepo.GetControllerConfig(ctx, ctrlID)
	if err != nil {
		t.Fatalf("GetControllerConfig: %v", err)
	}

	if cfg.ApplyStatus != "unapplied" {
		t.Errorf("expected apply_status unapplied, got %s", cfg.ApplyStatus)
	}
	if strings.Contains(cfg.ConfigJSON, "pt-del") {
		t.Errorf("expected config_json to not contain pt-del, got %s", cfg.ConfigJSON)
	}
}

func TestRuntimeStore_BatchFlushAndReportByException(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)
	store.StartFlushWorker(50 * time.Millisecond)
	defer store.Close()

	p := &iopoint.IOPoint{
		ID:           "pt-batch",
		ControllerID: ctrlID,
		Code:         "IO-B1",
		Name:         "Batch Temp",
		Role:         iopoint.RoleSensor,
		DataType:     iopoint.DataTypeFloat,
		AccessMode:   iopoint.AccessModeRead,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	var ctrlEvents atomic.Int32
	sub := bus.Subscribe("iopoint.controller."+ctrlID, func(_ eventbus.Event) {
		ctrlEvents.Add(1)
	})
	defer sub.Unsubscribe()

	// 1. First ingest -> changed=true -> publishes event & queues DB flush
	store.IngestData(ctx, ctrlID, map[string]any{"IO-B1": 24.5}, "2026-03-31T12:00:00Z")
	// 2. Same value again -> changed=false -> should NOT publish
	store.IngestData(ctx, ctrlID, map[string]any{"IO-B1": 24.5}, "2026-03-31T12:00:05Z")

	time.Sleep(120 * time.Millisecond)
	if got := ctrlEvents.Load(); got != 1 {
		t.Fatalf("expected 1 controller event (report-by-exception), got %d", got)
	}

	// Verify persisted in DB after flush worker tick
	got, err := repo.GetByID(ctx, "pt-batch")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.LastValue == nil || *got.LastValue != "24.5" {
		t.Fatalf("expected persisted last_value 24.5, got %v", got.LastValue)
	}
}

func TestIngestDataIgnoresNil(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	repo := iopoint.NewRepository(db)
	store := iopoint.NewRuntimeStore(repo, nil)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)
	p := &iopoint.IOPoint{
		ID:           "pt-nil",
		ControllerID: ctrlID,
		Code:         "IO-NIL",
		Name:         "Nil Switch",
		Role:         iopoint.RoleSwitchControl,
		DataType:     iopoint.DataTypeBoolean,
		AccessMode:   iopoint.AccessModeReadWrite,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// 1. Nil on unset point stays unset in RAM and DB
	store.IngestData(ctx, ctrlID, map[string]any{"IO-NIL": nil}, "2026-03-31T12:00:00Z")
	if _, ok := store.Get("pt-nil"); ok {
		t.Fatalf("expected no runtime value after nil ingest")
	}
	got, err := repo.GetByID(ctx, "pt-nil")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.LastValue != nil {
		t.Fatalf("expected nil last_value, got %q", *got.LastValue)
	}

	// 2. Valid value then nil preserves previous value
	store.IngestData(ctx, ctrlID, map[string]any{"IO-NIL": true}, "2026-03-31T12:00:01Z")
	store.IngestData(ctx, ctrlID, map[string]any{"IO-NIL": nil}, "2026-03-31T12:00:02Z")
	if val, ok := store.Get("pt-nil"); !ok || val != true {
		t.Fatalf("expected preserved runtime value true, got %v (ok=%v)", val, ok)
	}
	got, err = repo.GetByID(ctx, "pt-nil")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.LastValue == nil || *got.LastValue != "true" {
		t.Fatalf("expected persisted last_value true, got %v", got.LastValue)
	}
}

func TestIOPointRepository_SearchAndOrderByController(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)
	now := time.Now().UTC().Format(time.RFC3339)

	points := []*iopoint.IOPoint{
		{ID: "pt-1", ControllerID: ctrlID, Code: "IO-001", Name: "Living Room Light", Role: iopoint.RoleSwitchControl, DataType: iopoint.DataTypeBoolean, AccessMode: iopoint.AccessModeReadWrite, DisplayOrder: 0, CreatedAt: now, UpdatedAt: now},
		{ID: "pt-2", ControllerID: ctrlID, Code: "TEMP-02", Name: "Kitchen Temp", Role: iopoint.RoleSensor, DataType: iopoint.DataTypeFloat, AccessMode: iopoint.AccessModeRead, DisplayOrder: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "pt-3", ControllerID: ctrlID, Code: "IO-003", Name: "Garden Pump", Role: iopoint.RoleSwitchControl, DataType: iopoint.DataTypeBoolean, AccessMode: iopoint.AccessModeReadWrite, DisplayOrder: 2, CreatedAt: now, UpdatedAt: now},
	}
	for _, p := range points {
		if err := repo.Create(ctx, p); err != nil {
			t.Fatalf("Create %s: %v", p.ID, err)
		}
	}

	if err := repo.UpdateOrderByController(ctx, ctrlID, []string{"pt-3", "pt-1", "pt-2"}, now); err != nil {
		t.Fatalf("UpdateOrderByController: %v", err)
	}

	ordered, err := repo.ListByController(ctx, ctrlID, "", "", false, "", 10)
	if err != nil {
		t.Fatalf("ListByController: %v", err)
	}
	if len(ordered) != 3 || ordered[0].ID != "pt-3" || ordered[1].ID != "pt-1" || ordered[2].ID != "pt-2" {
		t.Fatalf("unexpected IO order: %v", []string{ordered[0].ID, ordered[1].ID, ordered[2].ID})
	}

	byName, err := repo.ListByController(ctx, ctrlID, "", "Kitchen", false, "", 10)
	if err != nil {
		t.Fatalf("ListByController search name: %v", err)
	}
	if len(byName) != 1 || byName[0].ID != "pt-2" {
		t.Fatalf("expected pt-2 for Kitchen search, got %+v", byName)
	}

	byCode, err := repo.ListByController(ctx, ctrlID, "", "IO-003", false, "", 10)
	if err != nil {
		t.Fatalf("ListByController search code: %v", err)
	}
	if len(byCode) != 1 || byCode[0].ID != "pt-3" {
		t.Fatalf("expected pt-3 for IO-003 search, got %+v", byCode)
	}
}

func TestIOPointService_ConcurrentAutoCodeCreate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	ctrlID := "ctrl-concurrent"
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`INSERT INTO controllers (id, code, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		ctrlID, "CTRL-CONC", "Concurrent Controller", now, now); err != nil {
		t.Fatalf("insert controller: %v", err)
	}

	repo := iopoint.NewRepository(db)
	ctrlRepo := controller.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)
	svc := iopoint.NewService(repo, ctrlRepo, store, bus)

	const total = 8
	var wg sync.WaitGroup
	errs := make(chan error, total)
	codes := make(chan string, total)

	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			pt, err := svc.Create(context.Background(), iopoint.CreateIOPointInput{
				ControllerID: ctrlID,
				Code:         "",
				Name:         fmt.Sprintf("Relay %d", idx+1),
				Role:         iopoint.RoleSwitchControl,
				DataType:     iopoint.DataTypeBoolean,
				AccessMode:   iopoint.AccessModeReadWrite,
			})
			if err != nil {
				errs <- err
				return
			}
			codes <- pt.Code
		}(i)
	}
	wg.Wait()
	close(errs)
	close(codes)

	for err := range errs {
		t.Fatalf("concurrent Create failed: %v", err)
	}

	seen := make(map[string]bool)
	for c := range codes {
		seen[c] = true
	}
	if len(seen) != total {
		t.Fatalf("expected %d unique codes, got %d (%v)", total, len(seen), seen)
	}
	for i := 1; i <= total; i++ {
		want := fmt.Sprintf("IO-%03d", i)
		if !seen[want] {
			t.Fatalf("missing expected code %s in %v", want, seen)
		}
	}
}

func TestIOPointService_ListOptionsByController(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := iopoint.NewRepository(db)
	ctrlRepo := controller.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)
	svc := iopoint.NewService(repo, ctrlRepo, store, bus)

	now := time.Now().UTC().Format(time.RFC3339)
	seed := []*iopoint.IOPoint{
		{ID: "pt-opt-1", ControllerID: ctrlID, Code: "IO-001", Name: "Living Room Light", Role: iopoint.RoleSwitchControl, DataType: iopoint.DataTypeBoolean, AccessMode: iopoint.AccessModeReadWrite, DisplayOrder: 0, CreatedAt: now, UpdatedAt: now},
		{ID: "pt-opt-2", ControllerID: ctrlID, Code: "IO-002", Name: "Kitchen Fan", Role: iopoint.RoleSwitchControl, DataType: iopoint.DataTypeBoolean, AccessMode: iopoint.AccessModeReadWrite, DisplayOrder: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "pt-opt-3", ControllerID: ctrlID, Code: "TEMP-03", Name: "Garden Sensor", Role: iopoint.RoleSensor, DataType: iopoint.DataTypeFloat, AccessMode: iopoint.AccessModeRead, DisplayOrder: 2, CreatedAt: now, UpdatedAt: now},
	}
	for _, p := range seed {
		if err := repo.Create(ctx, p); err != nil {
			t.Fatalf("Create %s: %v", p.ID, err)
		}
	}

	// Page 1 (limit=2)
	page1, meta1, err := svc.ListOptionsByController(ctx, ctrlID, "", "", 2)
	if err != nil {
		t.Fatalf("ListOptionsByController page 1: %v", err)
	}
	if len(page1) != 2 || !meta1.HasMore || meta1.NextCursor == "" {
		t.Fatalf("unexpected page 1: len=%d meta=%+v", len(page1), meta1)
	}
	if page1[0].ID != "pt-opt-1" || page1[1].ID != "pt-opt-2" {
		t.Fatalf("unexpected page 1 order: %+v", page1)
	}

	// Page 2
	page2, meta2, err := svc.ListOptionsByController(ctx, ctrlID, "", meta1.NextCursor, 2)
	if err != nil {
		t.Fatalf("ListOptionsByController page 2: %v", err)
	}
	if len(page2) != 1 || meta2.HasMore || page2[0].ID != "pt-opt-3" {
		t.Fatalf("unexpected page 2: len=%d meta=%+v", len(page2), meta2)
	}

	// Search by name (case-insensitive)
	byName, _, err := svc.ListOptionsByController(ctx, ctrlID, "kitchen", "", 10)
	if err != nil {
		t.Fatalf("search by name: %v", err)
	}
	if len(byName) != 1 || byName[0].ID != "pt-opt-2" {
		t.Fatalf("expected pt-opt-2, got %+v", byName)
	}

	// Search by code (case-insensitive)
	byCode, _, err := svc.ListOptionsByController(ctx, ctrlID, "temp-03", "", 10)
	if err != nil {
		t.Fatalf("search by code: %v", err)
	}
	if len(byCode) != 1 || byCode[0].ID != "pt-opt-3" {
		t.Fatalf("expected pt-opt-3, got %+v", byCode)
	}

	// Verify JSON payload only contains id, name, code
	raw, err := json.Marshal(byCode[0])
	if err != nil {
		t.Fatalf("marshal option: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal option: %v", err)
	}
	if len(m) != 3 || m["id"] != "pt-opt-3" || m["name"] != "Garden Sensor" || m["code"] != "TEMP-03" {
		t.Fatalf("expected only id/name/code in JSON, got %v", m)
	}
}

type mockSimInjector struct {
	err error
}

func (m *mockSimInjector) DispatchSimulatedPointValue(ctx context.Context, controllerID, controllerCode, pointCode string, rawValue any) error {
	return m.err
}

type mockActivityRecorder struct {
	logs []*activitylog.ActivityLog
}

func (m *mockActivityRecorder) Record(ctx context.Context, log *activitylog.ActivityLog) error {
	m.logs = append(m.logs, log)
	return nil
}

func TestService_SimulateValue_RecordsActivityLog(t *testing.T) {
	db, ctrlID := setupTestDB(t)
	defer db.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`UPDATE controllers SET is_enabled = 1, is_online = 1, simulation_mode = 1 WHERE id = ?`, ctrlID)
	if err != nil {
		t.Fatalf("enable simulation on controller: %v", err)
	}

	repo := iopoint.NewRepository(db)
	ctrlRepo := controller.NewRepository(db)
	bus := eventbus.New()
	store := iopoint.NewRuntimeStore(repo, bus)
	svc := iopoint.NewService(repo, ctrlRepo, store, bus)

	pt := &iopoint.IOPoint{
		ID:           "pt-sim-1",
		ControllerID: ctrlID,
		Code:         "TEMP-1",
		Name:         "Room Temp",
		Role:         iopoint.RoleSensor,
		DataType:     iopoint.DataTypeFloat,
		AccessMode:   iopoint.AccessModeRead,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := repo.Create(context.Background(), pt); err != nil {
		t.Fatalf("Create point: %v", err)
	}
	store.SetWithController(pt.ID, ctrlID, 22.5, now)

	injector := &mockSimInjector{}
	recorder := &mockActivityRecorder{}
	svc.SetSimulationInjector(injector)
	svc.SetActivityRecorder(recorder)

	ctx := context.WithValue(context.Background(), middleware.UserContextKey, &user.User{
		ID:          "user-1",
		Username:    "admin",
		DisplayName: "Admin",
	})

	// 1. Success path
	if err := svc.SimulateValue(ctx, pt.ID, 25.0); err != nil {
		t.Fatalf("SimulateValue success path failed: %v", err)
	}
	if len(recorder.logs) != 1 {
		t.Fatalf("expected 1 activity log, got %d", len(recorder.logs))
	}
	got := recorder.logs[0]
	if got.SourceType != activitylog.SourceTypeManual ||
		got.ActionType != activitylog.ActionTypePointSimulate ||
		got.TargetType != activitylog.TargetTypeIOPoint ||
		got.Status != activitylog.StatusSuccess {
		t.Fatalf("unexpected activity log: %+v", got)
	}
	if got.Details == nil || got.Details.PreviousValue != 22.5 || got.Details.NewValue != 25.0 ||
		got.Details.PointCode != "TEMP-1" || got.Details.ControllerName != "Test Controller" {
		t.Fatalf("unexpected activity log details: %+v", got.Details)
	}

	// 2. Dispatch failure path
	injector.err = errors.New("mqtt broker error")
	if err := svc.SimulateValue(ctx, pt.ID, 26.0); err == nil {
		t.Fatalf("expected error on dispatch failure")
	}
	if len(recorder.logs) != 2 {
		t.Fatalf("expected 2 activity logs, got %d", len(recorder.logs))
	}
	failed := recorder.logs[1]
	if failed.Status != activitylog.StatusFailed || failed.ErrorMessage == nil || *failed.ErrorMessage == "" || failed.ErrorCode == nil {
		t.Fatalf("expected failed activity log with error details, got %+v", failed)
	}

	// 3. Validation failure path (simulation disabled) -> no activity log
	_, err = db.Exec(`UPDATE controllers SET simulation_mode = 0 WHERE id = ?`, ctrlID)
	if err != nil {
		t.Fatalf("disable simulation: %v", err)
	}
	if err := svc.SimulateValue(ctx, pt.ID, 27.0); !errors.Is(err, iopoint.ErrSimulationNotEnabled) {
		t.Fatalf("expected ErrSimulationNotEnabled, got %v", err)
	}
	if len(recorder.logs) != 2 {
		t.Fatalf("expected no new activity log on validation failure, got %d", len(recorder.logs))
	}
}
