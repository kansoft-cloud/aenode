package automation

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type mockActRecorder struct {
	mu   sync.Mutex
	logs []*activitylog.ActivityLog
}

func (m *mockActRecorder) Record(_ context.Context, log *activitylog.ActivityLog) error {
	m.mu.Lock()
	m.logs = append(m.logs, log)
	m.mu.Unlock()
	return nil
}

func (m *mockActRecorder) List() []*activitylog.ActivityLog {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*activitylog.ActivityLog, len(m.logs))
	copy(out, m.logs)
	return out
}

type mockGateStateReader struct{}

func (m *mockGateStateReader) Get(pointID string) (any, bool) {
	return true, true
}

type mockGateAction struct {
	ran atomic.Int32
}

func (h *mockGateAction) Type() string { return ActionTypeIOWrite }
func (h *mockGateAction) Execute(_ context.Context, _ Action, _ ExecutionContext) error {
	h.ran.Add(1)
	return nil
}

type mockGateSceneRepo struct {
	SceneRepository
	mu      sync.Mutex
	scenes  map[string]*Scene
	running map[string]bool
}

func (r *mockGateSceneRepo) List(ctx context.Context) ([]*Scene, error) { return nil, nil }
func (r *mockGateSceneRepo) ListCursor(ctx context.Context, cursor string, limit int) ([]*Scene, error) {
	return nil, nil
}
func (r *mockGateSceneRepo) ListOrder(ctx context.Context) ([]*Scene, error) { return nil, nil }
func (r *mockGateSceneRepo) GetByID(ctx context.Context, id string) (*Scene, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if sc, ok := r.scenes[id]; ok {
		return sc, nil
	}
	return nil, ErrSceneNotFound
}
func (r *mockGateSceneRepo) Create(ctx context.Context, scene *Scene) error  { return nil }
func (r *mockGateSceneRepo) Update(ctx context.Context, scene *Scene) error  { return nil }
func (r *mockGateSceneRepo) Delete(ctx context.Context, id string) error     { return nil }
func (r *mockGateSceneRepo) UpdateOrder(ctx context.Context, ids []string, u string) error {
	return nil
}
func (r *mockGateSceneRepo) SetRunningState(ctx context.Context, id string, isRunning bool, step int, startedAt *string) error {
	r.mu.Lock()
	if r.running == nil {
		r.running = make(map[string]bool)
	}
	r.running[id] = isRunning
	r.mu.Unlock()
	return nil
}
func (r *mockGateSceneRepo) SetRuntimeState(ctx context.Context, id string, state SceneRuntimeState) error {
	return nil
}
func (r *mockGateSceneRepo) ListRunningScenes(ctx context.Context) ([]*Scene, error) {
	return nil, nil
}
func (r *mockGateSceneRepo) FindAutomationsReferencingScene(ctx context.Context, sceneID string) ([]string, error) {
	return nil, nil
}
func (r *mockGateSceneRepo) GetAutomationSceneIDs(ctx context.Context, automationID string) ([]string, error) {
	return nil, nil
}

func TestStartupGate_ControllerBecomesReadyBeforeTimeout(t *testing.T) {
	bus := eventbus.New()
	var ready atomic.Bool

	gate := NewStartupGate(
		800*time.Millisecond,
		bus,
		func(ctrlID string) bool { return ctrlID == "ctrl-1" && ready.Load() },
		func(pointID string) string {
			if pointID == "pt-1" {
				return "ctrl-1"
			}
			return ""
		},
		nil,
		nil,
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gate.Start(ctx)
	defer gate.Stop()

	actions := NewActionRegistry()
	actHandler := &mockGateAction{}
	actions.Register(actHandler)

	eng := NewEngine(&mockGateStateReader{}, actions, bus, EngineConfig{MaxWorkers: 2, QueueSize: 16})
	eng.SetStartupGate(gate)
	eng.Start(ctx)
	defer eng.Stop()

	auto := &Automation{
		ID:        "auto-1",
		Name:      "Pump Automation",
		IsEnabled: true,
		Steps:     []FlowStep{{ID: "s1", Type: ActionTypeIOWrite, TargetID: "pt-1", Value: true}},
	}
	eng.UpdateSnapshot([]*Automation{auto})

	if !eng.TriggerAutomation("auto-1") {
		t.Fatal("failed to trigger automation")
	}

	time.Sleep(80 * time.Millisecond)
	if !gate.IsAutomationWaiting("auto-1") {
		t.Fatal("expected auto-1 to be waiting for controller")
	}
	if actHandler.ran.Load() != 0 {
		t.Fatalf("expected action not to run before controller ready, ran=%d", actHandler.ran.Load())
	}

	ready.Store(true)
	bus.Publish("controller.telemetry", map[string]any{"controller_id": "ctrl-1"})

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if actHandler.ran.Load() == 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if actHandler.ran.Load() != 1 {
		t.Fatalf("expected action to run once after controller ready, ran=%d", actHandler.ran.Load())
	}
}

func TestStartupGate_TimeoutRecordsErrorWithoutDisablingRule(t *testing.T) {
	bus := eventbus.New()
	gate := NewStartupGate(
		120*time.Millisecond,
		bus,
		func(ctrlID string) bool { return false },
		func(pointID string) string { return "ctrl-1" },
		nil,
		nil,
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gate.Start(ctx)
	defer gate.Stop()

	actions := NewActionRegistry()
	actHandler := &mockGateAction{}
	actions.Register(actHandler)
	recorder := &mockActRecorder{}

	eng := NewEngine(&mockGateStateReader{}, actions, bus, EngineConfig{MaxWorkers: 2, QueueSize: 16})
	eng.SetStartupGate(gate)
	eng.SetActivityRecorder(recorder)
	var disabledCalled atomic.Bool
	eng.SetDisableAutomationCallback(func(_ string) { disabledCalled.Store(true) })
	eng.Start(ctx)
	defer eng.Stop()

	eng.UpdateSnapshot([]*Automation{{
		ID:        "auto-timeout",
		Name:      "Timeout Automation",
		IsEnabled: true,
		Steps:     []FlowStep{{ID: "s1", Type: ActionTypeIOWrite, TargetID: "pt-1", Value: true}},
	}})

	eng.TriggerAutomation("auto-timeout")

	time.Sleep(250 * time.Millisecond)
	if actHandler.ran.Load() != 0 {
		t.Fatalf("expected 0 executions on timeout, got %d", actHandler.ran.Load())
	}
	if disabledCalled.Load() {
		t.Fatal("expected automation not to be disabled on startup timeout")
	}
	logs := recorder.List()
	if len(logs) == 0 || logs[0].Status != activitylog.StatusFailed {
		t.Fatalf("expected failed activity log on timeout, got %+v", logs)
	}
	status := gate.Status()
	if _, ok := status.AutomationErrors["auto-timeout"]; !ok {
		t.Fatalf("expected automation_errors to contain auto-timeout, got %+v", status.AutomationErrors)
	}
}

func TestStartupGate_SceneStopCancelsWaitImmediately(t *testing.T) {
	bus := eventbus.New()
	gate := NewStartupGate(
		2*time.Second,
		bus,
		func(ctrlID string) bool { return false },
		func(pointID string) string { return "ctrl-1" },
		nil,
		nil,
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gate.Start(ctx)
	defer gate.Stop()

	actions := NewActionRegistry()
	actHandler := &mockGateAction{}
	actions.Register(actHandler)
	repo := &mockGateSceneRepo{}
	runner := NewSceneRunner(repo, actions, bus, 5)
	runner.SetStartupGate(gate)

	sc := &Scene{
		ID:      "scene-1",
		Name:    "Morning Scene",
		Actions: []Action{{Type: ActionTypeIOWrite, TargetID: "pt-1", Value: true}},
	}

	done := make(chan error, 1)
	go func() {
		done <- runner.TriggerScene(context.Background(), sc, 0, ExecutionContext{TriggeredAt: time.Now()})
	}()

	time.Sleep(60 * time.Millisecond)
	if err := runner.StopScene(context.Background(), "scene-1"); err != nil {
		t.Fatalf("StopScene failed: %v", err)
	}

	select {
	case <-done:
	case <-time.After(400 * time.Millisecond):
		t.Fatal("expected TriggerScene to exit immediately on StopScene")
	}

	rs := runner.GetRunState("scene-1")
	if rs == nil || rs.Status != "stopped" {
		t.Fatalf("expected scene status stopped, got %+v", rs)
	}
	if actHandler.ran.Load() != 0 {
		t.Fatalf("expected no action executed after stop, got %d", actHandler.ran.Load())
	}
}
