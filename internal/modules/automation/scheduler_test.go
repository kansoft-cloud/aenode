package automation

import (
	"context"
	"testing"
	"time"
)

func TestScheduler_Tick(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})

	scheduler := NewScheduler(engine)

	thursday0630 := time.Date(2026, 10, 15, 6, 30, 0, 0, time.UTC)

	auto := &Automation{
		ID:        "sched-auto-1",
		Name:      "Morning Routine",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{
				ID:   "t1",
				Type: TriggerTypeSchedule,
				Value: ScheduleSpec{
					Mode: ScheduleModeCron,
					Time: "06:30",
					Days: []int{4},
				},
			},
		},
	}
	engine.UpdateSnapshot([]*Automation{auto})

	// 1. Tick at matching time
	scheduler.tick(thursday0630)

	select {
	case ev := <-engine.queue:
		if ev.AutomationID != "sched-auto-1" {
			t.Errorf("expected automation ID sched-auto-1, got %s", ev.AutomationID)
		}
		if len(ev.ScheduleIndices) != 1 || ev.ScheduleIndices[0] != 0 {
			t.Errorf("expected ScheduleIndices [0], got %v", ev.ScheduleIndices)
		}
	default:
		t.Fatalf("expected trigger event to be enqueued by scheduler")
	}

	// 1b. Second tick in same minute must be deduplicated
	scheduler.tick(thursday0630.Add(10 * time.Second))
	select {
	case ev := <-engine.queue:
		t.Fatalf("expected deduplication in same minute, got %+v", ev)
	default:
	}

	// 2. Clock jump before 2024 should be ignored
	oldTime := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	scheduler.tick(oldTime)

	select {
	case ev := <-engine.queue:
		t.Fatalf("unexpected event enqueued before 2024: %+v", ev)
	default:
		// OK
	}
}

func TestEngine_TriggerAutomationManual(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	auto := &Automation{
		ID:        "manual-auto-1",
		Name:      "Manual Automation",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{ID: "t1", Type: TriggerTypeSchedule},
		},
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeIOWrite, TargetID: "light_1", Value: true},
		},
	}
	engine.UpdateSnapshot([]*Automation{auto})

	ok := engine.TriggerAutomation("manual-auto-1")
	if !ok {
		t.Fatalf("expected TriggerAutomation to return true")
	}

	time.Sleep(50 * time.Millisecond)

	executed := mockHandler.getExecuted()
	if len(executed) != 1 || executed[0].TargetID != "light_1" || executed[0].Value != true {
		t.Errorf("expected light_1 to be true, got %+v", executed)
	}
}

func TestEngine_TriggerAutomationManual_IOPoint(t *testing.T) {
	reader := &mockStateReader{states: map[string]any{"sensor_1": "MANUAL"}}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	auto := &Automation{
		ID:        "manual-auto-iopoint",
		Name:      "Manual IO Point Automation",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{
				ID:       "t1",
				Type:     TriggerTypeIOPoint,
				TargetID: "sensor_1",
				Operator: OpEq,
				Value:    "AUTO",
			},
		},
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeIOWrite, TargetID: "fan_1", Value: true},
		},
	}
	engine.UpdateSnapshot([]*Automation{auto})

	ok := engine.TriggerAutomation("manual-auto-iopoint")
	if !ok {
		t.Fatalf("expected TriggerAutomation to return true")
	}

	time.Sleep(50 * time.Millisecond)

	executed := mockHandler.getExecuted()
	if len(executed) != 1 || executed[0].TargetID != "fan_1" || executed[0].Value != true {
		t.Errorf("expected fan_1 to be true on manual trigger, got %+v", executed)
	}
}
