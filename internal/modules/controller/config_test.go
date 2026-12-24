package controller_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	_ "modernc.org/sqlite"
)

type mockConfigApplyDispatcher struct {
	calledCode     string
	calledConfigID string
	calledSHA      string
	returnErr      error
}

func (m *mockConfigApplyDispatcher) DispatchConfigApply(ctx context.Context, controllerCode, configID, sha256Str string) error {
	m.calledCode = controllerCode
	m.calledConfigID = configID
	m.calledSHA = sha256Str
	return m.returnErr
}

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return db
}

func TestControllerConfig_SaveAndGet(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)

	ctx := context.Background()
	ctrlName := "ESP32 Controller 1"
	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{
		Name: ctrlName,
	})
	if err != nil {
		t.Fatalf("create controller failed: %v", err)
	}

	// 1. Get non-existing config -> ErrConfigNotFound
	_, err = svc.GetConfig(ctx, ctrl.ID)
	if err == nil {
		t.Fatalf("expected error getting empty config")
	}

	// 2. Save draft
	cfgJSON := `{"schema_version":"2.0","board_profile":"waveshare_esp32_s3_8ch_rs485"}`
	saved, err := svc.SaveConfig(ctx, ctrl.ID, controller.SaveControllerConfigInput{
		BoardProfile: "waveshare_esp32_s3_8ch_rs485",
		ConfigJSON:   cfgJSON,
	})
	if err != nil {
		t.Fatalf("save config failed: %v", err)
	}
	if saved.ApplyStatus != "unapplied" {
		t.Errorf("expected apply_status unapplied, got %s", saved.ApplyStatus)
	}
	if saved.BoardProfile != "waveshare_esp32_s3_8ch_rs485" {
		t.Errorf("expected board_profile waveshare_esp32_s3_8ch_rs485, got %s", saved.BoardProfile)
	}

	// 3. Get config
	got, err := svc.GetConfig(ctx, ctrl.ID)
	if err != nil {
		t.Fatalf("get config failed: %v", err)
	}
	if got.ConfigJSON != cfgJSON {
		t.Errorf("expected config_json %s, got %s", cfgJSON, got.ConfigJSON)
	}
}

func TestControllerConfig_Apply(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	dispatcher := &mockConfigApplyDispatcher{}
	svc.SetConfigApplyDispatcher(dispatcher)

	ctx := context.Background()
	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{
		Name: "ESP32 Board",
	})
	if err != nil {
		t.Fatalf("create controller: %v", err)
	}

	cfgJSON := `{"schema_version":"2.0","board_profile":"waveshare_esp32_s3_8ch_rs485"}`
	_, err = svc.SaveConfig(ctx, ctrl.ID, controller.SaveControllerConfigInput{
		BoardProfile: "waveshare_esp32_s3_8ch_rs485",
		ConfigJSON:   cfgJSON,
	})
	if err != nil {
		t.Fatalf("save config: %v", err)
	}

	// Offline controller cannot apply
	_, err = svc.ApplyConfig(ctx, ctrl.ID)
	if err == nil {
		t.Fatalf("expected error applying to offline controller")
	}

	// Set online
	_ = repo.UpdateOnlineStatus(ctx, ctrl.ID, true, "2026-10-15T00:00:00Z")

	// Apply config sets status to pending and triggers MQTT lightweight dispatch
	applied, err := svc.ApplyConfig(ctx, ctrl.ID)
	if err != nil {
		t.Fatalf("apply config failed: %v", err)
	}
	if applied.ApplyStatus != "pending" {
		t.Errorf("expected pending, got %s", applied.ApplyStatus)
	}
	if dispatcher.calledCode != ctrl.Code {
		t.Errorf("expected dispatched to %s, got %s", ctrl.Code, dispatcher.calledCode)
	}

	// 1. ESP32 calls Sync
	syncRes, err := svc.SyncRuntimeConfig(ctx, ctrl.ID, controller.RuntimeSyncRequest{
		FirmwareVersion: "1.2.0",
		IPAddress:       "192.168.1.50",
	}, nil)
	if err != nil {
		t.Fatalf("sync runtime config failed: %v", err)
	}
	if syncRes.ServerTimeUnix <= 0 {
		t.Errorf("invalid server time unix: %d", syncRes.ServerTimeUnix)
	}
	if syncRes.Controller["id"] != ctrl.ID {
		t.Errorf("expected controller id %s, got %v", ctrl.ID, syncRes.Controller["id"])
	}

	// 2. ESP32 calls GetCurrent
	currRes, err := svc.GetRuntimeConfigCurrent(ctx, ctrl.ID)
	if err != nil {
		t.Fatalf("get runtime config current failed: %v", err)
	}
	if currRes.RuntimeConfig["yaml_sha256"] != dispatcher.calledSHA {
		t.Errorf("expected sha256 %s, got %v", dispatcher.calledSHA, currRes.RuntimeConfig["yaml_sha256"])
	}

	// 3. ESP32 reports ApplyResult success
	if err := svc.ReportRuntimeConfigApplyResult(ctx, ctrl.ID, controller.RuntimeApplyResultRequest{
		Status: "applied",
	}); err != nil {
		t.Fatalf("report apply result failed: %v", err)
	}

	finalCfg, err := svc.GetConfig(ctx, ctrl.ID)
	if err != nil {
		t.Fatalf("get final config failed: %v", err)
	}
	if finalCfg.ApplyStatus != "applied" {
		t.Errorf("expected applied after report, got %s", finalCfg.ApplyStatus)
	}
}

func TestControllerConfig_UnbindIOPoint(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	ctx := context.Background()

	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{
		Name: "ESP32 Board",
	})
	if err != nil {
		t.Fatalf("create controller: %v", err)
	}

	cfgJSON := `{
		"schema_version": "2.0",
		"relays": {
			"channels": [
				{"index": 0, "point_id": "p-1", "point_code": "IO-001", "point_name": "Relay 1"},
				{"index": 1, "point_id": "p-2", "point_code": "IO-002", "point_name": "Relay 2"}
			]
		},
		"digital_inputs": {
			"channels": [
				{"index": 0, "pin": 4, "point_id": "p-1", "point_code": "IO-001"}
			]
		},
		"rs485_slaves": [
			{
				"registers": [
					{"address": 0, "point_id": "p-1"}
				]
			}
		],
		"can_signals": [
			{"can_id": "0x100", "point_id": "p-1"}
		]
	}`

	_, err = svc.SaveConfig(ctx, ctrl.ID, controller.SaveControllerConfigInput{
		BoardProfile: "custom",
		ConfigJSON:   cfgJSON,
	})
	if err != nil {
		t.Fatalf("save config: %v", err)
	}

	// Unbind point p-1
	if err := repo.UnbindIOPoint(ctx, ctrl.ID, "p-1"); err != nil {
		t.Fatalf("unbind io point failed: %v", err)
	}

	cfg, err := repo.GetControllerConfig(ctx, ctrl.ID)
	if err != nil {
		t.Fatalf("get config failed: %v", err)
	}

	if cfg.ApplyStatus != "unapplied" {
		t.Errorf("expected unapplied after unbind, got %s", cfg.ApplyStatus)
	}

	if strings.Contains(cfg.ConfigJSON, "p-1") {
		t.Errorf("configJSON still contains p-1: %s", cfg.ConfigJSON)
	}
	if !strings.Contains(cfg.ConfigJSON, "p-2") {
		t.Errorf("configJSON should still contain p-2: %s", cfg.ConfigJSON)
	}
}

func TestBoardProfiles_EmbeddedAndOverride(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)

	profiles, err := svc.ListBoardProfiles()
	if err != nil {
		t.Fatalf("list embedded board profiles: %v", err)
	}
	if len(profiles) < 5 {
		t.Fatalf("expected at least 5 embedded board profiles, got %d", len(profiles))
	}

	dir := t.TempDir()
	svc.SetBoardProfilesDir(dir)
	customJSON := `[{"id":"cloud_board","name":"Cloud Board","default_config":{"board_profile":"cloud_board"}}]`
	if err := os.WriteFile(filepath.Join(dir, "board_profiles.json"), []byte(customJSON), 0o600); err != nil {
		t.Fatalf("write override file: %v", err)
	}

	overridden, err := svc.ListBoardProfiles()
	if err != nil {
		t.Fatalf("list overridden board profiles: %v", err)
	}
	if len(overridden) != 1 || overridden[0].ID != "cloud_board" {
		t.Fatalf("expected disk override profile, got %+v", overridden)
	}
}

func TestSaveConfig_RejectsInvalidRuntimeConfig(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	ctx := context.Background()
	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{Name: "ESP32 Test"})
	if err != nil {
		t.Fatalf("create controller: %v", err)
	}

	_, err = svc.SaveConfig(ctx, ctrl.ID, controller.SaveControllerConfigInput{
		BoardProfile: "custom",
		ConfigJSON:   `{invalid json`,
	})
	if !errors.Is(err, controller.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestControllerConfig_SaveAutoCreatesIOPointsSequentially(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	ctx := context.Background()

	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{Name: "ESP32 Auto"})
	if err != nil {
		t.Fatalf("create controller: %v", err)
	}

	// Pre-seed IO-001 and IO-003 (simulating IO-002 deleted earlier)
	for i, code := range []string{"IO-001", "IO-003"} {
		if _, err := db.Exec(`INSERT INTO io_points (id, controller_id, code, name, role, data_type, access_mode, display_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'switch_control', 'boolean', 'read_write', ?, '2026-12-21T00:00:00Z', '2026-12-21T00:00:00Z')`,
			"seed-"+code, ctrl.ID, code, "Seed "+code, i); err != nil {
			t.Fatalf("seed %s: %v", code, err)
		}
	}

	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"is_custom": true,
		"relays": {
			"driver": "gpio",
			"count": 3,
			"channels": [
				{"index": 0, "source": "gpio", "pin": 10, "point_name": "Rơ-le 1", "auto_create_point": true},
				{"index": 1, "source": "gpio", "pin": 11, "point_name": "Rơ-le 2", "auto_create_point": true},
				{"index": 2, "source": "gpio", "pin": 12, "point_name": "Rơ-le 3", "auto_create_point": true}
			]
		},
		"digital_inputs": {
			"count": 1,
			"channels": [
				{"index": 0, "source": "gpio", "pin": 13, "auto_create_point": true}
			]
		}
	}`

	saved, err := svc.SaveConfig(ctx, ctrl.ID, controller.SaveControllerConfigInput{
		BoardProfile: "custom",
		ConfigJSON:   cfgJSON,
	})
	if err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	var parsed struct {
		Relays struct {
			Channels []struct {
				PointID         string `json:"point_id"`
				PointCode       string `json:"point_code"`
				PointName       string `json:"point_name"`
				AutoCreatePoint bool   `json:"auto_create_point"`
			} `json:"channels"`
		} `json:"relays"`
		DigitalInputs struct {
			Channels []struct {
				PointID         string `json:"point_id"`
				PointCode       string `json:"point_code"`
				PointName       string `json:"point_name"`
				AutoCreatePoint bool   `json:"auto_create_point"`
			} `json:"channels"`
		} `json:"digital_inputs"`
	}
	if err := json.Unmarshal([]byte(saved.ConfigJSON), &parsed); err != nil {
		t.Fatalf("unmarshal saved config_json: %v", err)
	}

	expectedCodes := []string{"IO-004", "IO-005", "IO-006"}
	for i, ch := range parsed.Relays.Channels {
		if ch.PointID == "" || ch.PointCode != expectedCodes[i] || ch.AutoCreatePoint {
			t.Fatalf("relay %d mismatch: %+v", i, ch)
		}
	}
	di0 := parsed.DigitalInputs.Channels[0]
	if di0.PointID == "" || di0.PointCode != "IO-007" || di0.PointName != "DI 1" || di0.AutoCreatePoint {
		t.Fatalf("di 0 mismatch: %+v", di0)
	}

	if saved.RuntimeJSON == nil {
		t.Fatalf("expected runtime_json to be compiled")
	}
	for _, code := range []string{"IO-004", "IO-005", "IO-006", "IO-007"} {
		if !strings.Contains(*saved.RuntimeJSON, code) {
			t.Fatalf("expected runtime_json to contain %s, got %s", code, *saved.RuntimeJSON)
		}
	}

	rows, err := db.Query(`SELECT code, display_order FROM io_points WHERE controller_id = ? ORDER BY display_order ASC`, ctrl.ID)
	if err != nil {
		t.Fatalf("query io_points: %v", err)
	}
	defer rows.Close()

	var gotCodes []string
	var gotOrders []int
	for rows.Next() {
		var code string
		var order int
		if err := rows.Scan(&code, &order); err != nil {
			t.Fatalf("scan io_point: %v", err)
		}
		gotCodes = append(gotCodes, code)
		gotOrders = append(gotOrders, order)
	}
	wantCodes := []string{"IO-001", "IO-003", "IO-004", "IO-005", "IO-006", "IO-007"}
	if strings.Join(gotCodes, ",") != strings.Join(wantCodes, ",") {
		t.Fatalf("expected codes %v, got %v", wantCodes, gotCodes)
	}
	for i, order := range gotOrders {
		if order != i {
			t.Fatalf("expected sequential display_order %d, got %d", i, order)
		}
	}
}

func TestControllerConfig_SaveAutoCreatesRollbackOnCompileError(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	ctx := context.Background()

	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{Name: "ESP32 Rollback"})
	if err != nil {
		t.Fatalf("create controller: %v", err)
	}

	// Duplicate GPIO pin 10 on two relays causes CompileRuntimeConfig to fail validation
	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"is_custom": true,
		"relays": {
			"driver": "gpio",
			"count": 2,
			"channels": [
				{"index": 0, "source": "gpio", "pin": 10, "point_name": "Relay 1", "auto_create_point": true},
				{"index": 1, "source": "gpio", "pin": 10, "point_name": "Relay 2", "auto_create_point": true}
			]
		}
	}`

	_, err = svc.SaveConfig(ctx, ctrl.ID, controller.SaveControllerConfigInput{
		BoardProfile: "custom",
		ConfigJSON:   cfgJSON,
	})
	if !errors.Is(err, controller.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM io_points WHERE controller_id = ?`, ctrl.ID).Scan(&count); err != nil {
		t.Fatalf("count io_points: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 io_points after rollback, got %d", count)
	}
}

func TestVerifyPairingStatus_PairedUnpairedAndServerMismatch(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	store := controller.NewPairingStore()
	defer store.Close()
	svc := controller.NewService(repo, nil, store, nil, nil)
	svc.SetServerID("node-A")

	ctx := context.Background()
	meta := `{"mac":"24:58:7C:00:11:22","ip":"192.168.100.102"}`
	ctrl, err := svc.CreateController(ctx, controller.CreateControllerInput{
		Name:     "ESP-1",
		Metadata: &meta,
	})
	if err != nil {
		t.Fatalf("create controller failed: %v", err)
	}

	// 1. Paired controller (with and without esp- prefix, case-insensitive)
	res1 := svc.VerifyPairingStatus(ctx, "esp-24:58:7c:00:11:22", "node-A")
	if !res1.Paired || res1.ServerMismatch || res1.ServerID != "node-A" {
		t.Fatalf("expected paired on matching server, got %+v", res1)
	}
	res2 := svc.VerifyPairingStatus(ctx, "24:58:7C:00:11:22", "")
	if !res2.Paired || res2.ServerMismatch {
		t.Fatalf("expected paired without esp- prefix, got %+v", res2)
	}

	// 2. Server mismatch must NOT report unpaired
	resMismatch := svc.VerifyPairingStatus(ctx, "esp-99:99:99:99:99:99", "node-B")
	if !resMismatch.ServerMismatch || !resMismatch.Paired || resMismatch.Status != "server_mismatch" {
		t.Fatalf("expected server_mismatch with paired=true, got %+v", resMismatch)
	}

	// 3. Delete controller -> same server_id reports unpaired
	if err := svc.DeleteController(ctx, ctrl.ID); err != nil {
		t.Fatalf("delete controller failed: %v", err)
	}
	resUnpaired := svc.VerifyPairingStatus(ctx, "esp-24:58:7c:00:11:22", "node-A")
	if resUnpaired.Paired || resUnpaired.Status != "unpaired" || resUnpaired.ServerMismatch {
		t.Fatalf("expected unpaired after delete, got %+v", resUnpaired)
	}
}
