package automation

import (
	"context"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

func TestEvaluateLiveState_StatefulAndDisabled(t *testing.T) {
	store := newTestStateStore()
	store.Set("temp", 35.0)
	bus := eventbus.New()
	engine := NewEngine(store, NewActionRegistry(), bus, EngineConfig{MaxWorkers: 1, QueueSize: 8})

	rule := &Rule{
		ID:             "rule-1",
		Name:           "Test",
		IsEnabled:      true,
		ConditionLogic: ConditionLogicAnd,
		Conditions: []Condition{
			{Type: ConditionTypeIOPoint, TargetID: "temp", Operator: OpGt, Value: 30.0},
			{Type: ConditionTypeIOPoint, TargetID: "temp", Operator: OpChanged},
			{Type: ConditionTypeTimeRange, StartTime: "00:00", EndTime: "23:59"},
			{Type: ConditionTypeSchedule, Schedule: &ScheduleSpec{Mode: ScheduleModeCron, Time: "08:00"}},
		},
	}

	live := engine.EvaluateLiveState(context.Background(), rule)
	if live == nil {
		t.Fatal("expected non-nil live state for enabled rule")
	}
	if live.Status != "idle" {
		t.Fatalf("expected status=idle, got %s", live.Status)
	}
	if len(live.ConditionsMet) != 4 {
		t.Fatalf("expected 4 conditions_met, got %d", len(live.ConditionsMet))
	}
	if !live.ConditionsMet[0] || live.ConditionsMet[1] || !live.ConditionsMet[2] || live.ConditionsMet[3] {
		t.Fatalf("unexpected conditions_met: %+v", live.ConditionsMet)
	}
	if live.AllMet {
		t.Fatalf("expected all_met=false when AND includes instantaneous conditions")
	}

	rule.IsEnabled = false
	if disabledLive := engine.EvaluateLiveState(context.Background(), rule); disabledLive != nil {
		t.Fatalf("expected nil live state for disabled rule, got %+v", disabledLive)
	}
}

func TestRecordAndEmitEvaluation_DeduplicatesStatefulChanges(t *testing.T) {
	bus := eventbus.New()
	events := make(chan RuleStatusEvent, 8)
	sub := bus.Subscribe("rule.status", func(ev eventbus.Event) {
		if payload, ok := ev.Payload.(RuleStatusEvent); ok {
			events <- payload
		}
	})
	defer sub.Unsubscribe()

	engine := NewEngine(newTestStateStore(), NewActionRegistry(), bus, EngineConfig{MaxWorkers: 1, QueueSize: 8})
	rule := &Rule{
		ID:        "rule-dedup",
		IsEnabled: true,
		Conditions: []Condition{
			{Type: ConditionTypeIOPoint, TargetID: "p1", Operator: OpEq, Value: true},
		},
	}

	waitEvent := func(label string) RuleStatusEvent {
		t.Helper()
		select {
		case ev := <-events:
			return ev
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for %s event", label)
			return RuleStatusEvent{}
		}
	}

	engine.recordAndEmitEvaluation(rule, []bool{true}, nil, true, false)
	first := waitEvent("initial")
	if first.Status != "idle" || !first.AllMet {
		t.Fatalf("unexpected first event: %+v", first)
	}

	engine.recordAndEmitEvaluation(rule, []bool{true}, nil, true, false) // unchanged, should NOT emit
	engine.recordAndEmitEvaluation(rule, []bool{true}, nil, true, true)  // cooldownBlocked -> emit
	second := waitEvent("cooldown")
	if second.Status != "cooldown" {
		t.Fatalf("expected second event status=cooldown, got %s", second.Status)
	}

	engine.recordAndEmitEvaluation(rule, []bool{false}, nil, false, false)
	third := waitEvent("change")
	if third.Status != "idle" || third.AllMet {
		t.Fatalf("unexpected third event: %+v", third)
	}

	select {
	case extra := <-events:
		t.Fatalf("unexpected extra event: %+v", extra)
	case <-time.After(30 * time.Millisecond):
	}
}

func TestEvaluateLiveState_IncludesActiveSceneStates(t *testing.T) {
	bus := eventbus.New()
	reg := NewActionRegistry()
	runner := NewSceneRunner(nil, reg, bus, 5)
	reg.Register(NewRunSceneActionHandler(nil, runner))

	ctrl := NewPauseController()
	runner.mu.Lock()
	runner.active["sc-1"] = &activeScene{ctrl: ctrl}
	runner.mu.Unlock()

	engine := NewEngine(newTestStateStore(), reg, bus, EngineConfig{MaxWorkers: 1, QueueSize: 8})
	rule := &Rule{
		ID:        "rule-scene",
		IsEnabled: true,
		Actions: []Action{
			{Type: ActionTypeRunScene, TargetID: "sc-1"},
		},
	}

	live := engine.EvaluateLiveState(context.Background(), rule)
	if live == nil || live.SceneStates["sc-1"] != "running" {
		t.Fatalf("expected scene_states[sc-1]=running, got %+v", live)
	}

	ctrl.Pause()
	livePaused := engine.EvaluateLiveState(context.Background(), rule)
	if livePaused == nil || livePaused.SceneStates["sc-1"] != "paused" {
		t.Fatalf("expected scene_states[sc-1]=paused, got %+v", livePaused)
	}
}
