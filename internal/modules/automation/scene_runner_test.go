package automation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

func TestSceneRunner_ExecutionAndStop(t *testing.T) {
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
		ID:             "scene-stop-test",
		Name:           "Long Watering",
		ResumeOnReboot: true,
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 5},
			{Type: ActionTypeIOWrite, TargetID: "valve_2", Value: true},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sceneRepo.Create(context.Background(), scene); err != nil {
		t.Fatalf("create scene failed: %v", err)
	}

	var statusEvents []string
	sub := bus.Subscribe("scene.status", func(ev eventbus.Event) {
		if statusEv, ok := ev.Payload.(SceneStatusEvent); ok {
			statusEvents = append(statusEvents, statusEv.Status)
		}
	})
	defer sub.Unsubscribe()

	// Start scene in background goroutine
	doneCh := make(chan error, 1)
	go func() {
		err := runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{
			AutomationID:      "test-rule",
			TriggeredAt: time.Now(),
		})
		doneCh <- err
	}()

	// Wait for scene to start and enter delay
	time.Sleep(50 * time.Millisecond)

	if !runner.IsRunning("scene-stop-test") {
		t.Fatalf("expected scene to be running")
	}

	// Parallel trigger while running should be rejected
	errParallel := runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{AutomationID: "parallel"})
	if errParallel != ErrSceneAlreadyRunning {
		t.Fatalf("expected ErrSceneAlreadyRunning, got %v", errParallel)
	}

	// Emergency stop
	if err := runner.StopScene(context.Background(), "scene-stop-test"); err != nil {
		t.Fatalf("stop scene failed: %v", err)
	}

	// Should complete quickly after cancel (without waiting 5s)
	select {
	case err := <-doneCh:
		if err != context.Canceled {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("scene delay did not cancel promptly")
	}

	// Valve 1 should have run, but not valve 2
	executedActions := mockHandler.getExecuted()
	if len(executedActions) != 1 || executedActions[0].TargetID != "valve_1" {
		t.Errorf("expected only valve_1 executed, got %v", executedActions)
	}

	// Should no longer be running
	if runner.IsRunning("scene-stop-test") {
		t.Errorf("expected scene to not be running after stop")
	}
}

func TestSceneRunner_FullCompletion(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	bus := eventbus.New()
	actions := NewActionRegistry()

	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	runner := NewSceneRunner(sceneRepo, actions, bus, 5)

	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:        "scene-fast",
		Name:      "Fast Scene",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "p1", Value: true},
			{Type: ActionTypeIOWrite, TargetID: "p2", Value: 42.5},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sceneRepo.Create(context.Background(), scene); err != nil {
		t.Fatalf("create scene failed: %v", err)
	}

	err := runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{AutomationID: "test"})
	if err != nil {
		t.Fatalf("trigger scene failed: %v", err)
	}

	executed := mockHandler.getExecuted()
	if len(executed) != 2 || executed[0].TargetID != "p1" || executed[1].TargetID != "p2" {
		t.Errorf("unexpected executed actions: %v", executed)
	}

	dbScene, err := sceneRepo.GetByID(context.Background(), "scene-fast")
	if err != nil || dbScene.IsRunning {
		t.Fatalf("expected scene is_running=false in db after completion")
	}
}

func TestSceneRunner_LoopGuard(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	runner := NewSceneRunner(sceneRepo, NewActionRegistry(), nil, 5)

	scene := &Scene{
		ID:   "scene-loop",
		Name: "Loop Scene",
	}

	err := runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{
		Depth: 5, // At maxDepth
	})
	if err == nil {
		t.Fatalf("expected loop guard error at depth 5")
	}
}

func TestSceneRunner_PauseAndResume(t *testing.T) {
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
		ID:   "scene-pause-resume",
		Name: "Pause Resume Test",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 2},
			{Type: ActionTypeIOWrite, TargetID: "valve_2", Value: true},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)

	var pausedCount, resumedCount int
	sub := bus.Subscribe("scene.status", func(ev eventbus.Event) {
		if statusEv, ok := ev.Payload.(SceneStatusEvent); ok {
			if statusEv.Status == "paused" {
				pausedCount++
			} else if statusEv.Status == "resumed" {
				resumedCount++
			}
		}
	})
	defer sub.Unsubscribe()

	go func() {
		_ = runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{
			AutomationID:      "test-rule",
			TriggeredAt: time.Now(),
		})
	}()

	time.Sleep(50 * time.Millisecond)

	if !runner.IsRunning("scene-pause-resume") {
		t.Fatalf("expected scene to be running")
	}

	// 1. Pause
	if err := runner.PauseScene(context.Background(), "scene-pause-resume"); err != nil {
		t.Fatalf("pause scene failed: %v", err)
	}

	if !runner.IsPaused("scene-pause-resume") {
		t.Fatalf("expected scene to be paused")
	}

	running, paused, step, rem := runner.GetExecutionProgress("scene-pause-resume")
	if !running || !paused || step != 1 || rem == nil {
		t.Fatalf("unexpected progress: running=%v, paused=%v, step=%d, rem=%v", running, paused, step, rem)
	}

	// 2. Resume
	if err := runner.ResumeScene(context.Background(), "scene-pause-resume"); err != nil {
		t.Fatalf("resume scene failed: %v", err)
	}

	if runner.IsPaused("scene-pause-resume") {
		t.Fatalf("expected scene to not be paused after resume")
	}

	// Stop to finish cleanly
	_ = runner.StopScene(context.Background(), "scene-pause-resume")
}

func TestSceneRunner_StepErrorStop(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	bus := eventbus.New()
	actions := NewActionRegistry()

	mockHandler := &mockActionHandler{err: errors.New("simulated failure")}
	actions.Register(mockHandler)

	runner := NewSceneRunner(sceneRepo, actions, bus, 5)

	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-error-stop",
		Name: "Error Stop Scene",
		Actions: []Action{
			{
				Type:     ActionTypeIOWrite,
				TargetID: "valve_1",
				Target:   &NamedRef{ID: "valve_1", Name: "Valve 1"},
				Value:    true,
			},
			{
				Type:     ActionTypeIOWrite,
				TargetID: "valve_2",
				Target:   &NamedRef{ID: "valve_2", Name: "Valve 2"},
				Value:    true,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sceneRepo.Create(context.Background(), scene); err != nil {
		t.Fatalf("create scene failed: %v", err)
	}

	errorEvCh := make(chan SceneStatusEvent, 5)
	sub := bus.Subscribe("scene.status", func(ev eventbus.Event) {
		if statusEv, ok := ev.Payload.(SceneStatusEvent); ok {
			if statusEv.Status == "error" {
				errorEvCh <- statusEv
			}
		}
	})
	defer sub.Unsubscribe()

	err := runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{AutomationID: "test"})
	if err == nil {
		t.Fatalf("expected error from trigger scene")
	}

	var errorEv SceneStatusEvent
	select {
	case errorEv = <-errorEvCh:
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("timed out waiting for error event")
	}

	if len(errorEv.StepErrors) != 1 {
		t.Fatalf("expected 1 step error, got %d", len(errorEv.StepErrors))
	}
	if errorEv.StepErrors[0].Step != 0 || errorEv.StepErrors[0].TargetName != "Valve 1" {
		t.Fatalf("unexpected step error: %+v", errorEv.StepErrors[0])
	}

	executed := mockHandler.getExecuted()
	if len(executed) != 1 {
		t.Fatalf("expected exactly 1 action executed (step 2 should not run), got %d", len(executed))
	}
}
