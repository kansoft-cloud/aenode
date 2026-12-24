package automation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type mockActivityRecorder struct {
	logs []*activitylog.ActivityLog
}

func (m *mockActivityRecorder) Record(_ context.Context, log *activitylog.ActivityLog) error {
	m.logs = append(m.logs, log)
	return nil
}

type stepAwareHandler struct {
	failTarget string
}

func (h *stepAwareHandler) Type() string { return ActionTypeIOWrite }
func (h *stepAwareHandler) Execute(_ context.Context, act Action, _ ExecutionContext) error {
	if act.TargetID == h.failTarget {
		return errors.New("controller is offline")
	}
	return nil
}

func TestSceneRunner_PerStepActivityStatuses(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	bus := eventbus.New()
	actions := NewActionRegistry()
	actions.Register(&stepAwareHandler{failTarget: "valve_2"})

	runner := NewSceneRunner(sceneRepo, actions, bus, 5)
	recorder := &mockActivityRecorder{}
	runner.SetActivityRecorder(recorder)

	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-step-statuses",
		Name: "Step Status Test",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeIOWrite, TargetID: "valve_2", Value: true},
			{Type: ActionTypeIOWrite, TargetID: "valve_3", Value: false},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sceneRepo.Create(context.Background(), scene); err != nil {
		t.Fatalf("create scene failed: %v", err)
	}

	err := runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{AutomationID: "test"})
	if err == nil {
		t.Fatalf("expected error from step 2")
	}

	if len(recorder.logs) != 1 || recorder.logs[0].Details == nil {
		t.Fatalf("expected 1 recorded activity log with details")
	}
	snaps := recorder.logs[0].Details.Actions
	if len(snaps) != 3 {
		t.Fatalf("expected 3 action snapshots, got %d", len(snaps))
	}
	if snaps[0].Status != activitylog.StatusSuccess {
		t.Errorf("step 0 expected success, got %s", snaps[0].Status)
	}
	if snaps[1].Status != activitylog.StatusFailed {
		t.Errorf("step 1 expected failed, got %s", snaps[1].Status)
	}
	if snaps[1].ErrorMessage != "controller is offline" {
		t.Errorf("step 1 expected error message 'controller is offline', got %q", snaps[1].ErrorMessage)
	}
	if snaps[2].Status != activitylog.StatusSkipped {
		t.Errorf("step 2 expected skipped, got %s", snaps[2].Status)
	}

	rs := runner.GetRunState("scene-step-statuses")
	if rs == nil || rs.Status != "error" || len(rs.Steps) != 3 {
		t.Fatalf("expected error run state with 3 steps, got %+v", rs)
	}
	if rs.Steps[0].Status != SceneStepSuccess || rs.Steps[1].Status != SceneStepFailed || rs.Steps[2].Status != SceneStepPending {
		t.Fatalf("unexpected step statuses in GetRunState: %+v", rs.Steps)
	}
	if rs.Steps[1].ErrorCode != "controller_offline" {
		t.Fatalf("expected error_code controller_offline, got %q", rs.Steps[1].ErrorCode)
	}

	runner.ClearLastRun("scene-step-statuses")
	if runner.GetRunState("scene-step-statuses") != nil {
		t.Fatalf("expected nil run state after ClearLastRun")
	}
}

type mockSceneActivityReader struct {
	logs map[string]*activitylog.ActivityLog
}

func (m *mockSceneActivityReader) GetLatestBySourceIDs(_ context.Context, _ string, _ []string) (map[string]*activitylog.ActivityLog, error) {
	return m.logs, nil
}

func TestSceneService_FallbackHydrationFromActivityLog(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	runner := NewSceneRunner(sceneRepo, NewActionRegistry(), nil, 5)
	svc := NewSceneService(sceneRepo, runner)

	sceneID := "scene-fallback"
	_ = sceneRepo.Create(context.Background(), &Scene{
		ID:   sceneID,
		Name: "Fallback Scene",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "p1", Value: true},
			{Type: ActionTypeIOWrite, TargetID: "p2", Value: true},
		},
		CreatedAt: "2026-01-01T00:00:00Z",
		UpdatedAt: "2026-01-01T00:00:00Z",
	})

	svc.SetActivityReader(&mockSceneActivityReader{
		logs: map[string]*activitylog.ActivityLog{
			sceneID: {
				SourceType: activitylog.SourceTypeScene,
				SourceID:   &sceneID,
				Status:     activitylog.StatusFailed,
				DurationMs: 120,
				CreatedAt:  "2026-01-02T00:00:00Z",
				Details: &activitylog.ActivityDetails{
					Actions: []activitylog.ActionSnapshot{
						{Type: ActionTypeIOWrite, TargetID: "p1", Status: activitylog.StatusSuccess},
						{Type: ActionTypeIOWrite, TargetID: "p2", Status: activitylog.StatusFailed, ErrorCode: "device_disabled", ErrorMessage: "device disabled"},
					},
				},
			},
		},
	})

	got, err := svc.GetByID(context.Background(), sceneID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if got.LastRun == nil || got.LastRun.Status != "error" || len(got.LastRun.Steps) != 2 {
		t.Fatalf("expected hydrated LastRun from activity log, got %+v", got.LastRun)
	}
	if got.LastRun.Steps[0].Status != SceneStepSuccess || got.LastRun.Steps[1].Status != SceneStepFailed || got.LastRun.Steps[1].ErrorCode != "device_disabled" {
		t.Fatalf("unexpected hydrated steps: %+v", got.LastRun.Steps)
	}

	if err := svc.Reset(context.Background(), sceneID); err != nil {
		t.Fatalf("Reset failed: %v", err)
	}
	afterReset, err := svc.GetByID(context.Background(), sceneID)
	if err != nil {
		t.Fatalf("GetByID after Reset failed: %v", err)
	}
	if afterReset.LastRun != nil {
		t.Fatalf("expected nil LastRun after Reset, got %+v", afterReset.LastRun)
	}
}

func TestSceneRunner_SkipStep(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	bus := eventbus.New()
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)
	actions.Register(NewDelayActionHandler())

	runner := NewSceneRunner(sceneRepo, actions, bus, 5)
	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-skip-step",
		Name: "Skip Step Test",
		Actions: []Action{
			{Type: ActionTypeDelay, DurationSec: 10},
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 10},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{AutomationID: "test"})
	}()

	time.Sleep(50 * time.Millisecond)
	if err := runner.SkipStep(context.Background(), scene.ID); err != nil {
		t.Fatalf("skip step 0 failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)
	if err := runner.PauseScene(context.Background(), scene.ID); err != nil {
		t.Fatalf("pause at step 2 failed: %v", err)
	}
	if err := runner.SkipStep(context.Background(), scene.ID); err != nil {
		t.Fatalf("skip paused last step failed: %v", err)
	}

	select {
	case err := <-doneCh:
		if err != nil {
			t.Fatalf("expected nil error on completion, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("scene did not complete promptly after skipping steps")
	}

	executed := mockHandler.getExecuted()
	if len(executed) != 1 || executed[0].TargetID != "valve_1" {
		t.Fatalf("expected valve_1 to execute, got %+v", executed)
	}
	rs := runner.GetRunState(scene.ID)
	if rs == nil || rs.Status != "completed" || len(rs.Steps) != 3 {
		t.Fatalf("expected completed run state with 3 steps, got %+v", rs)
	}
	for i, st := range rs.Steps {
		if st.Status != SceneStepSuccess {
			t.Fatalf("step %d expected success, got %s", i, st.Status)
		}
	}
}

