package automation

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/database"
	_ "modernc.org/sqlite"
)

type stubDeviceResolver struct {
	devices map[string]*DeviceTargetInfo
}

func (s *stubDeviceResolver) GetDeviceTarget(_ context.Context, deviceID string) (*DeviceTargetInfo, error) {
	d, ok := s.devices[deviceID]
	if !ok {
		return nil, errors.New("not found")
	}
	return d, nil
}

type stubPointWriter struct {
	writes []struct {
		id  string
		val any
	}
}

func (w *stubPointWriter) Write(_ context.Context, id string, val any) error {
	w.writes = append(w.writes, struct {
		id  string
		val any
	}{id: id, val: val})
	return nil
}

func TestValidateDeviceConditionAndAction(t *testing.T) {
	if err := ValidateCondition(Condition{Type: ConditionTypeDevice, TargetID: "dev-1", Operator: OpEq, Value: true}); err != nil {
		t.Fatalf("expected valid device condition, got %v", err)
	}
	if err := ValidateCondition(Condition{Type: ConditionTypeDevice, Operator: OpEq}); !errors.Is(err, ErrConditionTargetRequired) {
		t.Fatalf("expected ErrConditionTargetRequired, got %v", err)
	}
	if err := ValidateAction(Action{Type: ActionTypeDeviceControl, TargetID: "dev-1", Value: true}); err != nil {
		t.Fatalf("expected valid device_control action, got %v", err)
	}
	if err := ValidateAction(Action{Type: ActionTypeDeviceControl}); !errors.Is(err, ErrActionTargetRequired) {
		t.Fatalf("expected ErrActionTargetRequired, got %v", err)
	}
}

func TestResolveConditionAndActionPoints(t *testing.T) {
	ctx := context.Background()
	resolver := &stubDeviceResolver{
		devices: map[string]*DeviceTargetInfo{
			"dev-fb": {
				ID:                       "dev-fb",
				Name:                     "Pump 1",
				IsEnabled:                true,
				PrimaryFeedbackIOPointID: "pt-fb",
				PrimaryCommandIOPointID:  "pt-cmd",
			},
			"dev-cmd-only": {
				ID:                      "dev-cmd-only",
				Name:                    "Light 1",
				IsEnabled:               true,
				PrimaryCommandIOPointID: "pt-light",
			},
			"dev-disabled": {
				ID:                       "dev-disabled",
				Name:                     "Disabled Pump",
				IsEnabled:                false,
				PrimaryFeedbackIOPointID: "pt-fb",
				PrimaryCommandIOPointID:  "pt-cmd",
			},
		},
	}

	// Condition prefers primary feedback, falls back to primary command, respects explicit point_id
	pt, disabled, err := ResolveConditionPoint(ctx, resolver, Condition{Type: ConditionTypeDevice, TargetID: "dev-fb"})
	if err != nil || disabled || pt != "pt-fb" {
		t.Fatalf("expected pt-fb, got pt=%q disabled=%v err=%v", pt, disabled, err)
	}
	pt, disabled, err = ResolveConditionPoint(ctx, resolver, Condition{Type: ConditionTypeDevice, TargetID: "dev-cmd-only"})
	if err != nil || disabled || pt != "pt-light" {
		t.Fatalf("expected fallback pt-light, got pt=%q disabled=%v err=%v", pt, disabled, err)
	}
	pt, disabled, err = ResolveConditionPoint(ctx, resolver, Condition{Type: ConditionTypeDevice, TargetID: "dev-fb", PointID: "pt-sec"})
	if err != nil || disabled || pt != "pt-sec" {
		t.Fatalf("expected explicit pt-sec, got pt=%q disabled=%v err=%v", pt, disabled, err)
	}
	_, disabled, err = ResolveConditionPoint(ctx, resolver, Condition{Type: ConditionTypeDevice, TargetID: "dev-disabled"})
	if !disabled || !errors.Is(err, ErrDeviceDisabled) {
		t.Fatalf("expected ErrDeviceDisabled, got disabled=%v err=%v", disabled, err)
	}

	// Action uses primary command or explicit point_id, blocks disabled devices
	writer := &stubPointWriter{}
	handler := NewDeviceControlActionHandler(writer, resolver)
	if err := handler.Execute(ctx, Action{Type: ActionTypeDeviceControl, TargetID: "dev-fb", Value: true}, ExecutionContext{}); err != nil {
		t.Fatalf("execute device_control: %v", err)
	}
	if len(writer.writes) != 1 || writer.writes[0].id != "pt-cmd" {
		t.Fatalf("expected write to pt-cmd, got %+v", writer.writes)
	}
	if err := handler.Execute(ctx, Action{Type: ActionTypeDeviceControl, TargetID: "dev-disabled", Value: true}, ExecutionContext{}); !errors.Is(err, ErrDeviceDisabled) {
		t.Fatalf("expected ErrDeviceDisabled on disabled device action, got %v", err)
	}
}

func TestBuildSnapshotWithDeviceResolverAndUsageChecker(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("migrations: %v", err)
	}

	ctx := context.Background()
	repo := NewRepository(db)
	auto := &Automation{
		ID:        "auto-dev-1",
		Name:      "Auto Fan",
		IsEnabled: true,
		Mode:      ConcurrencyModeSingle,
		Triggers: []AutomationTrigger{
			{ID: "t1", Type: TriggerTypeDevice, TargetID: "dev-1", Operator: OpEq, Value: true},
		},
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeDeviceControl, TargetID: "dev-2", PointID: "pt-sec", Value: false},
		},
	}
	if err := repo.Create(ctx, auto); err != nil {
		t.Fatalf("create automation: %v", err)
	}

	resolver := &stubDeviceResolver{
		devices: map[string]*DeviceTargetInfo{
			"dev-1": {ID: "dev-1", Name: "Sensor", IsEnabled: true, PrimaryFeedbackIOPointID: "pt-fb-1"},
		},
	}
	snap := BuildSnapshotWithResolver(ctx, []*Automation{auto}, resolver)
	if autos := snap.GetAutomationsByIOPoint("pt-fb-1"); len(autos) != 1 || autos[0].ID != "auto-dev-1" {
		t.Fatalf("expected automation indexed under pt-fb-1, got %+v", autos)
	}

	checker := NewDeviceUsageChecker(db)
	if inUse, err := checker.IsDeviceInUse(ctx, "dev-1"); err != nil || !inUse {
		t.Fatalf("expected dev-1 in use, got inUse=%v err=%v", inUse, err)
	}
	if inUse, err := checker.IsDeviceInUse(ctx, "dev-3"); err != nil || inUse {
		t.Fatalf("expected dev-3 not in use, got inUse=%v err=%v", inUse, err)
	}
	fb := "pt-fb-1"
	if inUse, err := checker.IsDevicePointInUse(ctx, "dev-1", "pt-fb-1", &fb, nil); err != nil || !inUse {
		t.Fatalf("expected primary feedback point in use, got inUse=%v err=%v", inUse, err)
	}
	if inUse, err := checker.IsDevicePointInUse(ctx, "dev-2", "pt-sec", nil, nil); err != nil || !inUse {
		t.Fatalf("expected secondary point in use, got inUse=%v err=%v", inUse, err)
	}
}
