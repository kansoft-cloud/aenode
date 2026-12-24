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

func TestSceneRunner_PausePersistsAndClearsOnResume(t *testing.T) {
	db := setupTestDB(t)
	db.SetMaxOpenConns(1)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	bus := eventbus.New()
	actions := NewActionRegistry()
	actions.Register(&mockActionHandler{})
	actions.Register(NewDelayActionHandler())

	runner := NewSceneRunner(sceneRepo, actions, bus, 5)
	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-pause-persist",
		Name: "Pause Persist",
		Actions: []Action{
			{Type: ActionTypeDelay, DurationSec: 10},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sceneRepo.Create(context.Background(), scene); err != nil {
		t.Fatalf("create scene: %v", err)
	}

	go func() {
		_ = runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{AutomationID: "test"})
	}()
	time.Sleep(50 * time.Millisecond)

	if err := runner.PauseScene(context.Background(), scene.ID); err != nil {
		t.Fatalf("PauseScene: %v", err)
	}
	persisted, err := sceneRepo.GetByID(context.Background(), scene.ID)
	if err != nil || !persisted.IsRunning || !persisted.IsPaused || persisted.RemainingSec == nil || *persisted.RemainingSec <= 0 {
		t.Fatalf("expected paused state persisted in DB, got %+v (err=%v)", persisted, err)
	}

	if err := runner.ResumeScene(context.Background(), scene.ID); err != nil {
		t.Fatalf("ResumeScene: %v", err)
	}
	resumed, err := sceneRepo.GetByID(context.Background(), scene.ID)
	if err != nil || resumed.IsPaused {
		t.Fatalf("expected paused state cleared in DB after Resume, got %+v (err=%v)", resumed, err)
	}

	_ = runner.StopScene(context.Background(), scene.ID)
}

func TestSceneRunner_ResumeRunningScenes_RestoresPausedRegardlessOfResumeOnReboot(t *testing.T) {
	db := setupTestDB(t)
	db.SetMaxOpenConns(1)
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
		ID:             "scene-reboot-paused",
		Name:           "Reboot Paused",
		ResumeOnReboot: false,
		ResumeDelaySec: 60,
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 10},
			{Type: ActionTypeIOWrite, TargetID: "valve_2", Value: true},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sceneRepo.Create(context.Background(), scene); err != nil {
		t.Fatalf("create scene: %v", err)
	}

	rem := 1
	pausedAt := now
	if err := sceneRepo.SetRunningState(context.Background(), scene.ID, true, 1, &now); err != nil {
		t.Fatalf("SetRunningState: %v", err)
	}
	if err := sceneRepo.SetRuntimeState(context.Background(), scene.ID, SceneRuntimeState{
		IsPaused:     true,
		RemainingSec: &rem,
		PausedAt:     &pausedAt,
	}); err != nil {
		t.Fatalf("SetRuntimeState: %v", err)
	}

	if err := runner.ResumeRunningScenes(context.Background()); err != nil {
		t.Fatalf("ResumeRunningScenes: %v", err)
	}

	if !runner.IsRunning(scene.ID) || !runner.IsPaused(scene.ID) {
		t.Fatalf("expected scene to be immediately restored as running & paused")
	}
	rs := runner.GetRunState(scene.ID)
	if rs == nil || rs.Status != "paused" || len(rs.Steps) != 3 ||
		rs.Steps[0].Status != SceneStepSuccess || rs.Steps[1].Status != SceneStepPaused || rs.Steps[2].Status != SceneStepPending {
		t.Fatalf("unexpected restored run state: %+v", rs)
	}
	if rs.RemainingSec == nil || *rs.RemainingSec != 1 {
		t.Fatalf("expected remaining_sec=1, got %v", rs.RemainingSec)
	}
	if len(mockHandler.getExecuted()) != 0 {
		t.Fatalf("expected no actions executed while paused, got %v", mockHandler.getExecuted())
	}

	if err := runner.ResumeScene(context.Background(), scene.ID); err != nil {
		t.Fatalf("ResumeScene: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !runner.IsRunning(scene.ID) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if runner.IsRunning(scene.ID) {
		t.Fatalf("expected resumed scene to complete within 3s using 1s remaining override")
	}
	executed := mockHandler.getExecuted()
	if len(executed) != 1 || executed[0].TargetID != "valve_2" {
		t.Fatalf("expected only valve_2 executed after resume, got %v", executed)
	}
}

func TestSceneRunner_ResumeRunningScenes_PausedThenStop(t *testing.T) {
	db := setupTestDB(t)
	db.SetMaxOpenConns(1)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	actions := NewActionRegistry()
	actions.Register(NewDelayActionHandler())

	runner := NewSceneRunner(sceneRepo, actions, eventbus.New(), 5)
	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:      "scene-paused-stop",
		Name:    "Paused Stop",
		Actions: []Action{{Type: ActionTypeDelay, DurationSec: 10}},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)
	_ = sceneRepo.SetRunningState(context.Background(), scene.ID, true, 0, &now)
	_ = sceneRepo.SetRuntimeState(context.Background(), scene.ID, SceneRuntimeState{IsPaused: true})

	if err := runner.ResumeRunningScenes(context.Background()); err != nil {
		t.Fatalf("ResumeRunningScenes: %v", err)
	}
	if err := runner.StopScene(context.Background(), scene.ID); err != nil {
		t.Fatalf("StopScene: %v", err)
	}

	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) && runner.IsRunning(scene.ID) {
		time.Sleep(20 * time.Millisecond)
	}
	if runner.IsRunning(scene.ID) {
		t.Fatalf("expected scene to stop")
	}
	running, err := sceneRepo.ListRunningScenes(context.Background())
	if err != nil || len(running) != 0 {
		t.Fatalf("expected 0 running scenes after stop, got %d (err=%v)", len(running), err)
	}
	dbSc, err := sceneRepo.GetByID(context.Background(), scene.ID)
	if err != nil || dbSc.IsRunning || dbSc.IsPaused {
		t.Fatalf("expected DB scene cleared after stop, got %+v", dbSc)
	}
}

func TestSceneRunner_ResumeRunningScenes_PausedThenSkipStep(t *testing.T) {
	db := setupTestDB(t)
	db.SetMaxOpenConns(1)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)
	actions.Register(NewDelayActionHandler())

	runner := NewSceneRunner(sceneRepo, actions, eventbus.New(), 5)
	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-paused-skip",
		Name: "Paused Skip",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 10},
			{Type: ActionTypeIOWrite, TargetID: "valve_2", Value: true},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)
	_ = sceneRepo.SetRunningState(context.Background(), scene.ID, true, 1, &now)
	_ = sceneRepo.SetRuntimeState(context.Background(), scene.ID, SceneRuntimeState{IsPaused: true})

	if err := runner.ResumeRunningScenes(context.Background()); err != nil {
		t.Fatalf("ResumeRunningScenes: %v", err)
	}
	if err := runner.SkipStep(context.Background(), scene.ID); err != nil {
		t.Fatalf("SkipStep: %v", err)
	}

	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) && runner.IsRunning(scene.ID) {
		time.Sleep(20 * time.Millisecond)
	}
	if runner.IsRunning(scene.ID) {
		t.Fatalf("expected scene to complete promptly after SkipStep")
	}
	executed := mockHandler.getExecuted()
	if len(executed) != 1 || executed[0].TargetID != "valve_2" {
		t.Fatalf("expected valve_2 executed after skipping step 1, got %v", executed)
	}
}

func TestSceneRunner_ResumeRunningScenes_OutOfBoundsStepResets(t *testing.T) {
	db := setupTestDB(t)
	db.SetMaxOpenConns(1)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	runner := NewSceneRunner(sceneRepo, NewActionRegistry(), eventbus.New(), 5)
	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:        "scene-oob",
		Name:      "Out of Bounds",
		Actions:   []Action{{Type: ActionTypeDelay, DurationSec: 1}},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)
	_ = sceneRepo.SetRunningState(context.Background(), scene.ID, true, 99, &now)
	_ = sceneRepo.SetRuntimeState(context.Background(), scene.ID, SceneRuntimeState{IsPaused: true})

	if err := runner.ResumeRunningScenes(context.Background()); err != nil {
		t.Fatalf("ResumeRunningScenes: %v", err)
	}
	if runner.IsRunning(scene.ID) {
		t.Fatalf("expected out-of-bounds scene not to run")
	}
	dbSc, err := sceneRepo.GetByID(context.Background(), scene.ID)
	if err != nil || dbSc.IsRunning || dbSc.IsPaused {
		t.Fatalf("expected out-of-bounds scene reset in DB, got %+v", dbSc)
	}
}
