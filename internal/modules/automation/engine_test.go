package automation

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type mockActionHandler struct {
	mu           sync.Mutex
	executedList []Action
	failType     string
}

func (m *mockActionHandler) Type() string {
	return ActionTypeIOWrite
}

func (m *mockActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.executedList = append(m.executedList, action)
	if m.failType == action.Type {
		return errors.New("mock write failed")
	}
	return nil
}

func (m *mockActionHandler) getExecuted() []Action {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := make([]Action, len(m.executedList))
	copy(copied, m.executedList)
	return copied
}

func TestEngine_EdgeTriggerAndLevelReset(t *testing.T) {
	reader := &mockStateReader{
		states: map[string]any{},
	}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	bus := eventbus.New()
	eng := NewEngine(reader, actions, bus, EngineConfig{
		MaxWorkers: 1,
		QueueSize:  10,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	eng.Start(ctx)
	defer eng.Stop()

	rule := &Rule{
		ID:        "rule-high-temp",
		Name:      "Bật quạt khi nhiệt độ cao",
		IsEnabled: true,
		Conditions: []Condition{
			{
				Type:     ConditionTypeIOPoint,
				TargetID: "temp_sensor",
				Operator: OpGt,
				Value:    35.0,
			},
		},
		Actions: []Action{
			{
				Type:     ActionTypeIOWrite,
				TargetID: "fan_relay",
				Value:    true,
			},
		},
	}
	eng.UpdateSnapshot([]*Rule{rule})

	// 1. Initial event: temp = 34.0 (<= 35) -> Should NOT fire
	eng.Enqueue(TriggerEvent{
		PointID: "temp_sensor",
		Value:   34.0,
	})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 0 {
		t.Fatalf("expected 0 actions, got %d", len(mockHandler.getExecuted()))
	}

	// 2. Rise: temp = 36.0 (> 35) -> Edge crossed -> Should fire once!
	eng.Enqueue(TriggerEvent{
		PointID: "temp_sensor",
		Value:   36.0,
	})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 1 {
		t.Fatalf("expected 1 action after rising edge, got %d", len(mockHandler.getExecuted()))
	}

	// 3. Stays high: temp = 37.0 (> 35) -> Already satisfied -> Should NOT fire again!
	eng.Enqueue(TriggerEvent{
		PointID: "temp_sensor",
		Value:   37.0,
	})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 1 {
		t.Fatalf("expected still 1 action (edge trigger), got %d", len(mockHandler.getExecuted()))
	}

	// 4. Drop: temp = 33.0 (<= 35) -> Level reset -> Should NOT fire
	eng.Enqueue(TriggerEvent{
		PointID: "temp_sensor",
		Value:   33.0,
	})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 1 {
		t.Fatalf("expected still 1 action on level drop, got %d", len(mockHandler.getExecuted()))
	}

	// 5. Rise again: temp = 38.0 (> 35) -> Edge crossed again -> Should fire 2nd time!
	eng.Enqueue(TriggerEvent{
		PointID: "temp_sensor",
		Value:   38.0,
	})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 2 {
		t.Fatalf("expected 2 actions after 2nd edge crossing, got %d", len(mockHandler.getExecuted()))
	}

	// Check logs
	logs := eng.Logs().Snapshot(10)
	if len(logs) == 0 {
		t.Errorf("expected logs to be recorded in in-memory ring buffer")
	}
}

func TestEngine_Cooldown(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	eng := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1, QueueSize: 10})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	eng.Start(ctx)
	defer eng.Stop()

	rule := &Rule{
		ID:          "rule-cooldown",
		Name:        "Rule with Cooldown",
		IsEnabled:   true,
		CooldownSec: 2, // 2s cooldown
		Conditions: []Condition{
			{
				Type:     ConditionTypeIOPoint,
				TargetID: "button_1",
				Operator: OpChanged,
			},
		},
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "relay_1", Value: true},
		},
	}
	eng.UpdateSnapshot([]*Rule{rule})

	// 1st fire
	eng.Enqueue(TriggerEvent{PointID: "button_1", Value: 1})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 1 {
		t.Fatalf("expected 1 action, got %d", len(mockHandler.getExecuted()))
	}

	// Reset level and immediately trigger again -> Should be blocked by cooldown
	eng.ruleStates["rule-cooldown"].lastConditionMet = false
	eng.Enqueue(TriggerEvent{PointID: "button_1", Value: 2})
	time.Sleep(20 * time.Millisecond)
	if len(mockHandler.getExecuted()) != 1 {
		t.Fatalf("expected still 1 action due to cooldown, got %d", len(mockHandler.getExecuted()))
	}
}

func TestEngine_LoopGuard(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	eng := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1, QueueSize: 10, MaxDepth: 5})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	eng.Start(ctx)
	defer eng.Stop()

	rule := &Rule{
		ID:        "rule-loop",
		Name:      "Loop Rule",
		IsEnabled: true,
		Conditions: []Condition{
			{
				Type:     ConditionTypeIOPoint,
				TargetID: "loop_point",
				Operator: OpChanged,
			},
		},
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "out", Value: true},
		},
	}
	eng.UpdateSnapshot([]*Rule{rule})

	// Event with depth 5 >= maxDepth 5
	eng.Enqueue(TriggerEvent{
		PointID: "loop_point",
		Value:   1,
		Depth:   5,
	})
	time.Sleep(20 * time.Millisecond)

	// Should not have executed action
	if len(mockHandler.getExecuted()) != 0 {
		t.Fatalf("expected 0 actions due to loop guard, got %d", len(mockHandler.getExecuted()))
	}

	// Check error log
	logs := eng.Logs().Snapshot(5)
	if len(logs) == 0 || logs[0].Status != "error" {
		t.Errorf("expected error log for loop guard exceeded")
	}
}

func TestEngine_OrConditionEdgeTrackingAndOnceDisable(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{"temp": 40.0}}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	eng := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})
	disabledCh := make(chan string, 2)
	eng.SetDisableRuleCallback(func(ruleID string) { disabledCh <- ruleID })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	eng.Start(ctx)
	defer eng.Stop()

	futureAt := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	orRule := &Rule{
		ID:             "or-mixed-rule",
		Name:           "OR Mixed",
		IsEnabled:      true,
		ConditionLogic: ConditionLogicOr,
		Conditions: []Condition{
			{Type: ConditionTypeSchedule, Value: ScheduleSpec{Mode: ScheduleModeOnce, At: futureAt}},
			{Type: ConditionTypeIOPoint, TargetID: "temp", Operator: OpGt, Value: 35.0},
		},
		Actions: []Action{{Type: ActionTypeIOWrite, TargetID: "fan", Value: true}},
	}
	eng.UpdateSnapshot([]*Rule{orRule})

	// Two consecutive IO events above 35 should fire only once (edge tracking)
	eng.Enqueue(TriggerEvent{PointID: "temp", Value: 40.0, TraceID: "t1"})
	eng.Enqueue(TriggerEvent{PointID: "temp", Value: 41.0, TraceID: "t2"})
	time.Sleep(50 * time.Millisecond)

	if got := len(mockHandler.getExecuted()); got != 1 {
		t.Fatalf("expected 1 execution with edge tracking in OR rule, got %d", got)
	}

	// Firing the once schedule in mixed OR rule must NOT disable the whole rule
	eng.Enqueue(TriggerEvent{RuleID: "or-mixed-rule", ScheduleIndices: []int{0}, TraceID: "t3"})
	time.Sleep(50 * time.Millisecond)

	select {
	case id := <-disabledCh:
		t.Fatalf("expected mixed OR rule not to be disabled, got disable for %s", id)
	default:
	}

	// Firing all-once OR rule MUST disable the rule once all once conditions have fired
	allOnceRule := &Rule{
		ID:             "or-all-once",
		Name:           "OR All Once",
		IsEnabled:      true,
		ConditionLogic: ConditionLogicOr,
		Conditions: []Condition{
			{Type: ConditionTypeSchedule, Value: ScheduleSpec{Mode: ScheduleModeOnce, At: futureAt}},
		},
		Actions: []Action{{Type: ActionTypeIOWrite, TargetID: "fan", Value: true}},
	}
	eng.UpdateSnapshot([]*Rule{allOnceRule})
	eng.Enqueue(TriggerEvent{RuleID: "or-all-once", ScheduleIndices: []int{0}, TraceID: "t4"})

	select {
	case id := <-disabledCh:
		if id != "or-all-once" {
			t.Fatalf("expected or-all-once disabled, got %s", id)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("expected all-once OR rule to be disabled")
	}
}

func TestEngine_BootReconciliationAndStartupSkip(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	eng := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})

	pastAt := time.Date(2026, 12, 18, 7, 0, 0, 0, time.UTC).Format(time.RFC3339)
	now := time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)

	ruleOnce := &Rule{
		ID:             "boot-once",
		Name:           "Boot Once",
		IsEnabled:      true,
		ConditionLogic: ConditionLogicAnd,
		Conditions: []Condition{
			{Type: ConditionTypeSchedule, Value: ScheduleSpec{Mode: ScheduleModeOnce, At: pastAt}},
		},
	}
	ruleInterval := &Rule{
		ID:             "boot-interval",
		Name:           "Boot Interval",
		IsEnabled:      true,
		ConditionLogic: ConditionLogicAnd,
		Conditions: []Condition{
			{Type: ConditionTypeSchedule, Value: ScheduleSpec{Mode: ScheduleModeInterval, IntervalSec: 60}},
		},
	}
	eng.UpdateSnapshot([]*Rule{ruleOnce, ruleInterval})

	updated, toDisable := eng.ReconcileSchedulesOnBoot(now)
	if len(toDisable) != 1 || toDisable[0] != "boot-once" {
		t.Fatalf("expected boot-once to be disabled on boot, got %v", toDisable)
	}
	if updated["boot-interval"]["0"] == "" {
		t.Fatalf("expected boot-interval anchor to be initialized on boot")
	}

	// StartupGate active with missing controller must skip scheduled event immediately
	gate := NewStartupGate(30*time.Second, nil, func(string) bool { return false }, func(string) string { return "ctrl-1" }, nil, nil)
	eng.SetStartupGate(gate)
	ruleSchedCtrl := &Rule{
		ID:             "sched-ctrl",
		Name:           "Sched Ctrl",
		IsEnabled:      true,
		ConditionLogic: ConditionLogicAnd,
		Conditions:     []Condition{{Type: ConditionTypeSchedule, Value: ScheduleSpec{Mode: ScheduleModeCron, Time: "08:00"}}},
		Actions:        []Action{{Type: ActionTypeIOWrite, TargetID: "pt-1", Value: true}},
	}
	eng.UpdateSnapshot([]*Rule{ruleSchedCtrl})
	eng.processRule(ruleSchedCtrl, TriggerEvent{RuleID: "sched-ctrl", ScheduleIndices: []int{0}})

	logs := eng.Logs().Snapshot(5)
	if len(logs) == 0 || logs[0].Status != "skipped" || logs[0].Reason != "controller_not_ready" {
		t.Fatalf("expected controller_not_ready skip log, got %+v", logs)
	}
}
