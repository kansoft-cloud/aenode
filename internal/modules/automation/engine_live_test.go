package automation

import (
	"testing"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

func TestEvaluateLiveState_IdleAndDisabled(t *testing.T) {
	store := newTestStateStore()
	bus := eventbus.New()
	engine := NewEngine(store, NewActionRegistry(), bus, EngineConfig{MaxWorkers: 1, QueueSize: 8})

	auto := &Automation{
		ID:        "auto-1",
		Name:      "Test",
		IsEnabled: true,
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeIOWrite, TargetID: "p1", Value: true},
			{ID: "s2", Type: ActionTypeDelay, DurationSec: 5},
		},
	}

	live := engine.EvaluateLiveState(auto)
	if live == nil {
		t.Fatal("expected non-nil live state for enabled automation")
	}
	if live.Status != "idle" {
		t.Fatalf("expected status=idle, got %s", live.Status)
	}
	if live.TotalSteps != 2 {
		t.Fatalf("expected TotalSteps=2, got %d", live.TotalSteps)
	}

	auto.IsEnabled = false
	if disabledLive := engine.EvaluateLiveState(auto); disabledLive != nil {
		t.Fatalf("expected nil live state for disabled automation, got %+v", disabledLive)
	}
}
