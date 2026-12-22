package automation

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type mockStateReader struct {
	mu     sync.RWMutex
	states map[string]any
}

func (m *mockStateReader) Get(pointID string) (any, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.states[pointID]
	return v, ok
}

func (m *mockStateReader) Set(pointID string, val any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states[pointID] = val
}

type mockActionHandler struct {
	mu       sync.Mutex
	executed []Action
	err      error
}

func (m *mockActionHandler) Type() string { return ActionTypeIOWrite }
func (m *mockActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.executed = append(m.executed, action)
	return m.err
}
func (m *mockActionHandler) getExecuted() []Action {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]Action, len(m.executed))
	copy(cp, m.executed)
	return cp
}

type failOnTargetHandler struct {
	mu       sync.Mutex
	executed []Action
	failID   string
}

func (m *failOnTargetHandler) Type() string { return ActionTypeIOWrite }
func (m *failOnTargetHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.executed = append(m.executed, action)
	if action.TargetID == m.failID {
		return errors.New("simulated failure")
	}
	return nil
}
func (m *failOnTargetHandler) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.executed)
}

func TestEngine_EdgeTriggeredVsChanged(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{"temp": 20.0}}
	actions := NewActionRegistry()
	mockAct := &mockActionHandler{}
	actions.Register(mockAct)

	bus := eventbus.New()
	engine := NewEngine(reader, actions, bus, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	auto := &Automation{
		ID:        "edge-auto",
		Name:      "Edge Trigger",
		IsEnabled: true,
		Mode:      ConcurrencyModeSingle,
		Triggers: []AutomationTrigger{
			{ID: "t1", Type: TriggerTypeIOPoint, TargetID: "temp", Operator: OpGt, Value: 25.0},
		},
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeIOWrite, TargetID: "fan", Value: true},
		},
	}
	engine.UpdateSnapshot([]*Automation{auto})

	// 1. 26 > 25: rising edge -> fires once
	bus.Publish("iopoint.state", map[string]any{"point_id": "temp", "value": 26.0})
	time.Sleep(40 * time.Millisecond)
	if got := len(mockAct.getExecuted()); got != 1 {
		t.Fatalf("expected 1 fire on rising edge, got %d", got)
	}

	// 2. 28 > 25: still true -> must NOT re-fire
	bus.Publish("iopoint.state", map[string]any{"point_id": "temp", "value": 28.0})
	time.Sleep(40 * time.Millisecond)
	if got := len(mockAct.getExecuted()); got != 1 {
		t.Fatalf("expected still 1 fire while staying above 25, got %d", got)
	}

	// 3. 20 <= 25: resets edge; then 27 > 25 -> fires again
	bus.Publish("iopoint.state", map[string]any{"point_id": "temp", "value": 20.0})
	time.Sleep(30 * time.Millisecond)
	bus.Publish("iopoint.state", map[string]any{"point_id": "temp", "value": 27.0})
	time.Sleep(40 * time.Millisecond)
	if got := len(mockAct.getExecuted()); got != 2 {
		t.Fatalf("expected 2 fires after reset and re-cross, got %d", got)
	}
}

func TestEngine_IfElseIfElse_Nested(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{"temp": 27.0}}
	actions := NewActionRegistry()
	mockAct := &mockActionHandler{}
	actions.Register(mockAct)

	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	auto := &Automation{
		ID:        "if-auto",
		Name:      "Multi-stage Cooling",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{ID: "t1", Type: TriggerTypeIOPoint, TargetID: "temp", Operator: OpChanged},
		},
		Steps: []FlowStep{
			{
				ID:   "if-1",
				Type: StepTypeIf,
				Branches: []FlowBranch{
					{
						ID:             "b-high",
						ConditionLogic: ConditionLogicAnd,
						Conditions:     []Condition{{Type: ConditionTypeIOPoint, TargetID: "temp", Operator: OpGt, Value: 30.0}},
						Steps:          []FlowStep{{ID: "s-high", Type: ActionTypeIOWrite, TargetID: "fan_high", Value: true}},
					},
					{
						ID:             "b-med",
						ConditionLogic: ConditionLogicAnd,
						Conditions:     []Condition{{Type: ConditionTypeIOPoint, TargetID: "temp", Operator: OpGt, Value: 25.0}},
						Steps:          []FlowStep{{ID: "s-med", Type: ActionTypeIOWrite, TargetID: "fan_med", Value: true}},
					},
				},
				ElseSteps: []FlowStep{{ID: "s-off", Type: ActionTypeIOWrite, TargetID: "fan_off", Value: true}},
			},
		},
	}
	engine.UpdateSnapshot([]*Automation{auto})

	// temp=27 -> matches ELSE IF (b-med)
	engine.Enqueue(TriggerEvent{PointID: "temp", Value: 27.0})
	time.Sleep(40 * time.Millisecond)

	// temp=20 -> matches ELSE
	reader.Set("temp", 20.0)
	engine.Enqueue(TriggerEvent{PointID: "temp", Value: 20.0})
	time.Sleep(40 * time.Millisecond)

	exec := mockAct.getExecuted()
	if len(exec) != 2 || exec[0].TargetID != "fan_med" || exec[1].TargetID != "fan_off" {
		t.Fatalf("unexpected branch executions: %+v", exec)
	}
}

func TestEngine_SingleVsRestartAndStop(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	mockAct := &mockActionHandler{}
	actions.Register(mockAct)
	actions.Register(NewDelayActionHandler())

	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 2})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	autoSingle := &Automation{
		ID:        "single-auto",
		Name:      "Single",
		IsEnabled: true,
		Mode:      ConcurrencyModeSingle,
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeDelay, DurationSec: 0.3},
			{ID: "s2", Type: ActionTypeIOWrite, TargetID: "out", Value: true},
		},
	}
	engine.UpdateSnapshot([]*Automation{autoSingle})

	engine.TriggerAutomation("single-auto")
	time.Sleep(30 * time.Millisecond)
	engine.TriggerAutomation("single-auto") // should be skipped
	time.Sleep(30 * time.Millisecond)

	// Stop before delay finishes -> action s2 must NOT run
	if !engine.StopAutomation("single-auto") {
		t.Fatal("expected StopAutomation to return true while running")
	}
	time.Sleep(50 * time.Millisecond)
	if len(mockAct.getExecuted()) != 0 {
		t.Fatalf("expected 0 executions after StopAutomation, got %d", len(mockAct.getExecuted()))
	}
}

func TestEngine_ContinueOnError(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	failH := &failOnTargetHandler{failID: "bad"}
	actions.Register(failH)

	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	autoStop := &Automation{
		ID:        "stop-err",
		Name:      "Stop on Error",
		IsEnabled: true,
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeIOWrite, TargetID: "bad", Value: true, ContinueOnError: false},
			{ID: "s2", Type: ActionTypeIOWrite, TargetID: "good", Value: true},
		},
	}
	autoCont := &Automation{
		ID:        "cont-err",
		Name:      "Continue on Error",
		IsEnabled: true,
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeIOWrite, TargetID: "bad", Value: true, ContinueOnError: true},
			{ID: "s2", Type: ActionTypeIOWrite, TargetID: "good", Value: true},
		},
	}
	engine.UpdateSnapshot([]*Automation{autoStop, autoCont})

	engine.TriggerAutomation("stop-err")
	time.Sleep(50 * time.Millisecond)
	if failH.count() != 1 {
		t.Fatalf("expected stop-err to stop after 1 step, got %d", failH.count())
	}

	engine.TriggerAutomation("cont-err")
	time.Sleep(50 * time.Millisecond)
	if failH.count() != 3 {
		t.Fatalf("expected cont-err to run both steps (total 3), got %d", failH.count())
	}
}

func TestEngine_TriggerConditionRouting(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{"temp": 34.0}}
	actions := NewActionRegistry()
	mockAct := &mockActionHandler{}
	actions.Register(mockAct)

	bus := eventbus.New()
	engine := NewEngine(reader, actions, bus, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	auto := &Automation{
		ID:        "trig-cond-auto",
		Name:      "Fan Hysteresis",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{ID: "t-hot", Name: "Hot", Type: TriggerTypeIOPoint, TargetID: "temp", Operator: OpGt, Value: 35.0},
			{ID: "t-cool", Name: "Cool", Type: TriggerTypeIOPoint, TargetID: "temp", Operator: OpLt, Value: 33.0},
		},
		Steps: []FlowStep{
			{
				ID:   "if-1",
				Type: StepTypeIf,
				Branches: []FlowBranch{
					{
						ID:             "br-hot",
						ConditionLogic: ConditionLogicAnd,
						Conditions:     []Condition{{Type: ConditionTypeTrigger, TargetID: "t-hot"}},
						Steps:          []FlowStep{{ID: "s-on", Type: ActionTypeIOWrite, TargetID: "fan", Value: true}},
					},
				},
				ElseSteps: []FlowStep{{ID: "s-off", Type: ActionTypeIOWrite, TargetID: "fan", Value: false}},
			},
		},
	}
	engine.UpdateSnapshot([]*Automation{auto})

	// Trigger Hot (temp > 35)
	bus.Publish("iopoint.state", map[string]any{"point_id": "temp", "value": 36.0})
	time.Sleep(50 * time.Millisecond)

	// Trigger Cool (temp < 33)
	bus.Publish("iopoint.state", map[string]any{"point_id": "temp", "value": 31.0})
	time.Sleep(50 * time.Millisecond)

	// Manual run -> trigger condition is false -> executes else_steps (fan=false)
	engine.TriggerAutomation("trig-cond-auto")
	time.Sleep(50 * time.Millisecond)

	exec := mockAct.getExecuted()
	if len(exec) != 3 {
		t.Fatalf("expected 3 executed actions, got %d", len(exec))
	}
	if exec[0].Value != true || exec[1].Value != false || exec[2].Value != false {
		t.Fatalf("unexpected action sequence: %+v", []any{exec[0].Value, exec[1].Value, exec[2].Value})
	}
}

func TestValidateFlowTriggerRefs_AndWaitRejection(t *testing.T) {
	waitAct := Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 10,
		Conditions:  []Condition{{Type: ConditionTypeTrigger, TargetID: "t-1"}},
	}
	if err := ValidateAction(waitAct); !errors.Is(err, ErrTriggerConditionNotAllowedInWait) {
		t.Fatalf("expected ErrTriggerConditionNotAllowedInWait, got %v", err)
	}

	triggers := []AutomationTrigger{{ID: "t-1", Name: "Trigger 1", Type: TriggerTypeIOPoint, TargetID: "p1", Operator: OpChanged}}
	badSteps := []FlowStep{
		{
			ID:   "if-1",
			Type: StepTypeIf,
			Branches: []FlowBranch{
				{
					ID:         "br-1",
					Conditions: []Condition{{Type: ConditionTypeTrigger, TargetID: "missing-id"}},
				},
			},
		},
	}
	if err := ValidateFlowTriggerRefs(triggers, badSteps); !errors.Is(err, ErrTriggerRefNotFound) {
		t.Fatalf("expected ErrTriggerRefNotFound, got %v", err)
	}

	goodSteps := []FlowStep{
		{
			ID:   "if-1",
			Type: StepTypeIf,
			Branches: []FlowBranch{
				{
					ID:         "br-1",
					Conditions: []Condition{{Type: ConditionTypeTrigger, TargetID: "t-1"}},
				},
			},
		},
	}
	if err := ValidateFlowTriggerRefs(triggers, goodSteps); err != nil {
		t.Fatalf("expected valid trigger ref to pass, got %v", err)
	}
}
