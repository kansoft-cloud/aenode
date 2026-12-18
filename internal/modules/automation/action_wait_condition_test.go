package automation

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type testStateStore struct {
	mu     sync.RWMutex
	values map[string]any
}

func newTestStateStore() *testStateStore {
	return &testStateStore{values: make(map[string]any)}
}

func (s *testStateStore) Get(pointID string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[pointID]
	return v, ok
}

func (s *testStateStore) Set(pointID string, v any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[pointID] = v
}

func TestWaitForCondition_FastPath(t *testing.T) {
	store := newTestStateStore()
	store.Set("sensor_temp", 45.0)

	bus := eventbus.New()
	handler := NewWaitForConditionActionHandler(store, bus)

	action := Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 10,
		Conditions: []Condition{
			{TargetID: "sensor_temp", Operator: OpGt, Value: 40.0},
		},
	}

	start := time.Now()
	err := handler.Execute(context.Background(), action, ExecutionContext{})
	if err != nil {
		t.Fatalf("expected nil error on fast path, got: %v", err)
	}
	if time.Since(start) > 100*time.Millisecond {
		t.Fatalf("fast path should return immediately, took %v", time.Since(start))
	}
}

func TestWaitForCondition_EventDrivenMatch(t *testing.T) {
	store := newTestStateStore()
	store.Set("sensor_temp", 30.0)

	bus := eventbus.New()
	handler := NewWaitForConditionActionHandler(store, bus)

	action := Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 5,
		Conditions: []Condition{
			{TargetID: "sensor_temp", Operator: OpGte, Value: 50.0},
		},
	}

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- handler.Execute(context.Background(), action, ExecutionContext{})
	}()

	// Simulate event arrived after 100ms
	time.Sleep(100 * time.Millisecond)
	store.Set("sensor_temp", 55.0)
	bus.Publish("iopoint.state", map[string]any{
		"point_id": "sensor_temp",
		"value":    55.0,
	})

	select {
	case err := <-doneCh:
		if err != nil {
			t.Fatalf("expected condition satisfied after event, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for event-driven condition to satisfy")
	}
}

func TestWaitForCondition_TimeoutError(t *testing.T) {
	store := newTestStateStore()
	store.Set("sensor_temp", 20.0)

	bus := eventbus.New()
	handler := NewWaitForConditionActionHandler(store, bus)

	action := Action{
		Type:            ActionTypeWaitForCondition,
		DurationSec:     1,
		ContinueOnError: false,
		Conditions: []Condition{
			{TargetID: "sensor_temp", Operator: OpGte, Value: 100.0},
		},
	}

	err := handler.Execute(context.Background(), action, ExecutionContext{})
	if err != ErrWaitConditionTimeout {
		t.Fatalf("expected ErrWaitConditionTimeout, got: %v", err)
	}
}

func TestWaitForCondition_ContinueOnError(t *testing.T) {
	store := newTestStateStore()
	store.Set("sensor_temp", 20.0)

	bus := eventbus.New()
	handler := NewWaitForConditionActionHandler(store, bus)

	action := Action{
		Type:            ActionTypeWaitForCondition,
		DurationSec:     1,
		ContinueOnError: true,
		Conditions: []Condition{
			{TargetID: "sensor_temp", Operator: OpGte, Value: 100.0},
		},
	}

	err := handler.Execute(context.Background(), action, ExecutionContext{})
	if err != nil {
		t.Fatalf("expected nil error on timeout with continue_on_error=true, got: %v", err)
	}
}

func TestWaitForCondition_MultiCondition_And_Or(t *testing.T) {
	store := newTestStateStore()
	store.Set("temp", 35.0)
	store.Set("humidity", 80.0)

	bus := eventbus.New()
	handler := NewWaitForConditionActionHandler(store, bus)

	// AND logic: temp > 40 AND humidity > 70 (temp fails -> not satisfied)
	andAction := Action{
		Type:           ActionTypeWaitForCondition,
		DurationSec:    1,
		ConditionLogic: "and",
		Conditions: []Condition{
			{TargetID: "temp", Operator: OpGt, Value: 40.0},
			{TargetID: "humidity", Operator: OpGt, Value: 70.0},
		},
	}
	err := handler.Execute(context.Background(), andAction, ExecutionContext{})
	if err != ErrWaitConditionTimeout {
		t.Fatalf("expected timeout for AND condition, got: %v", err)
	}

	// OR logic: temp > 40 OR humidity > 70 (humidity passes -> satisfied on fast-path)
	orAction := Action{
		Type:           ActionTypeWaitForCondition,
		DurationSec:    1,
		ConditionLogic: "or",
		Conditions: []Condition{
			{TargetID: "temp", Operator: OpGt, Value: 40.0},
			{TargetID: "humidity", Operator: OpGt, Value: 70.0},
		},
	}
	err = handler.Execute(context.Background(), orAction, ExecutionContext{})
	if err != nil {
		t.Fatalf("expected success for OR condition, got: %v", err)
	}
}

func TestValidateAction_WaitForCondition(t *testing.T) {
	// Missing conditions
	err := ValidateAction(Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 5,
	})
	if err != ErrWaitConditionInvalid {
		t.Fatalf("expected ErrWaitConditionInvalid, got: %v", err)
	}

	// Invalid duration
	err = ValidateAction(Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 0,
		Conditions: []Condition{
			{TargetID: "temp", Operator: OpGt, Value: 40.0},
		},
	})
	if err != ErrWaitTimeoutInvalid {
		t.Fatalf("expected ErrWaitTimeoutInvalid, got: %v", err)
	}

	// Invalid logic
	err = ValidateAction(Action{
		Type:           ActionTypeWaitForCondition,
		DurationSec:    5,
		ConditionLogic: "xor",
		Conditions: []Condition{
			{TargetID: "temp", Operator: OpGt, Value: 40.0},
		},
	})
	if err != ErrConditionLogicInvalid {
		t.Fatalf("expected ErrConditionLogicInvalid, got: %v", err)
	}

	// Valid action
	err = ValidateAction(Action{
		Type:           ActionTypeWaitForCondition,
		DurationSec:    10,
		ConditionLogic: "and",
		Conditions: []Condition{
			{TargetID: "temp", Operator: OpGt, Value: 40.0},
		},
	})
	if err != nil {
		t.Fatalf("expected valid action, got: %v", err)
	}
}

func TestWaitForCondition_SubSecondAndPause(t *testing.T) {
	store := newTestStateStore()
	store.Set("sensor_temp", 20.0)

	bus := eventbus.New()
	handler := NewWaitForConditionActionHandler(store, bus)
	ctrl := NewPauseController()
	ctx := context.WithValue(context.Background(), pauseControllerKey, ctrl)

	action := Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 0.25,
		Conditions: []Condition{
			{TargetID: "sensor_temp", Operator: OpGte, Value: 100.0},
		},
	}

	doneCh := make(chan error, 1)
	start := time.Now()
	go func() {
		doneCh <- handler.Execute(ctx, action, ExecutionContext{})
	}()

	time.Sleep(100 * time.Millisecond)
	if !ctrl.Pause() {
		t.Fatal("expected Pause() to return true")
	}
	time.Sleep(150 * time.Millisecond)

	select {
	case err := <-doneCh:
		t.Fatalf("wait_for_condition finished while paused: %v", err)
	default:
	}

	resumeAt := time.Now()
	if !ctrl.Resume() {
		t.Fatal("expected Resume() to return true")
	}

	select {
	case err := <-doneCh:
		if err != ErrWaitConditionTimeout {
			t.Fatalf("expected ErrWaitConditionTimeout, got: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("wait_for_condition did not time out promptly after resume")
	}

	afterResume := time.Since(resumeAt)
	total := time.Since(start)
	if afterResume < 80*time.Millisecond || afterResume > 350*time.Millisecond {
		t.Fatalf("expected ~150ms remaining after resume, got %v", afterResume)
	}
	if total >= 700*time.Millisecond {
		t.Fatalf("expected sub-second timeout (<700ms total), got %v", total)
	}
}
