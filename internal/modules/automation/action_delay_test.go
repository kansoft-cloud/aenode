package automation

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestDelayActionHandler_SubSecondPrecision(t *testing.T) {
	handler := NewDelayActionHandler()
	ctrl := NewPauseController()
	var tickCount atomic.Int32
	ctrl.onTick = func(step int, remaining int) {
		tickCount.Add(1)
	}

	ctx := context.WithValue(context.Background(), pauseControllerKey, ctrl)
	start := time.Now()
	err := handler.Execute(ctx, Action{Type: ActionTypeDelay, DurationSec: 0.15}, ExecutionContext{})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if elapsed < 130*time.Millisecond || elapsed > 400*time.Millisecond {
		t.Fatalf("expected delay around 150ms, took %v", elapsed)
	}
	if tickCount.Load() != 0 {
		t.Fatalf("expected no remaining_sec WS ticks for <1s delay, got %d", tickCount.Load())
	}
}

func TestDelayActionHandler_PauseResumePreservesMs(t *testing.T) {
	handler := NewDelayActionHandler()
	ctrl := NewPauseController()
	ctx := context.WithValue(context.Background(), pauseControllerKey, ctrl)

	doneCh := make(chan error, 1)
	start := time.Now()
	go func() {
		doneCh <- handler.Execute(ctx, Action{Type: ActionTypeDelay, DurationSec: 0.3}, ExecutionContext{})
	}()

	time.Sleep(100 * time.Millisecond)
	if !ctrl.Pause() {
		t.Fatal("expected Pause() to return true")
	}

	time.Sleep(150 * time.Millisecond)
	select {
	case err := <-doneCh:
		t.Fatalf("delay finished while paused: %v", err)
	default:
	}

	resumeAt := time.Now()
	if !ctrl.Resume() {
		t.Fatal("expected Resume() to return true")
	}

	select {
	case err := <-doneCh:
		if err != nil {
			t.Fatalf("expected nil error after resume, got %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("delay did not complete promptly after resume")
	}

	afterResume := time.Since(resumeAt)
	total := time.Since(start)
	if afterResume < 120*time.Millisecond || afterResume > 350*time.Millisecond {
		t.Fatalf("expected ~200ms remaining after resume, got %v (total %v)", afterResume, total)
	}
}

func TestDelayActionHandler_ContextCancel(t *testing.T) {
	handler := NewDelayActionHandler()
	ctrl := NewPauseController()
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), pauseControllerKey, ctrl))

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- handler.Execute(ctx, Action{Type: ActionTypeDelay, DurationSec: 2}, ExecutionContext{})
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-doneCh:
		if err != context.Canceled {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("delay did not cancel promptly")
	}
}

func TestValidateAction_DelayFloatSec(t *testing.T) {
	for _, sec := range []float64{0.001, 0.5, 1.25, 5} {
		if err := ValidateAction(Action{Type: ActionTypeDelay, DurationSec: sec}); err != nil {
			t.Errorf("expected DurationSec=%v to be valid, got %v", sec, err)
		}
	}
	for _, sec := range []float64{0, -1, 0.0001} {
		if err := ValidateAction(Action{Type: ActionTypeDelay, DurationSec: sec}); err != ErrDelayDurationInvalid {
			t.Errorf("expected ErrDelayDurationInvalid for DurationSec=%v, got %v", sec, err)
		}
	}
}

func TestPauseController_PausedDuration(t *testing.T) {
	ctrl := NewPauseController()
	if ctrl.PausedDuration() != 0 {
		t.Fatalf("expected initial PausedDuration=0, got %v", ctrl.PausedDuration())
	}

	if !ctrl.Pause() {
		t.Fatal("expected Pause() to succeed")
	}
	time.Sleep(80 * time.Millisecond)
	whilePaused := ctrl.PausedDuration()
	if whilePaused < 60*time.Millisecond {
		t.Fatalf("expected PausedDuration while paused >= 60ms, got %v", whilePaused)
	}

	if !ctrl.Resume() {
		t.Fatal("expected Resume() to succeed")
	}
	afterResume := ctrl.PausedDuration()
	time.Sleep(50 * time.Millisecond)
	later := ctrl.PausedDuration()
	if later != afterResume {
		t.Fatalf("expected PausedDuration to stop growing after resume: %v vs %v", afterResume, later)
	}
}
