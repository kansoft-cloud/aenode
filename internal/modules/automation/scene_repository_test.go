package automation

import (
	"context"
	"testing"
	"time"
)

func TestSceneRepository_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewSceneRepository(db)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:             "scene-1",
		Name:           "Morning Watering",
		ResumeOnReboot: true,
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 10},
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: false},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 1. Create
	if err := repo.Create(ctx, scene); err != nil {
		t.Fatalf("create scene failed: %v", err)
	}

	// 2. GetByID
	fetched, err := repo.GetByID(ctx, "scene-1")
	if err != nil {
		t.Fatalf("get scene failed: %v", err)
	}
	if fetched.Name != "Morning Watering" || len(fetched.Actions) != 3 || !fetched.ResumeOnReboot {
		t.Fatalf("unexpected fetched scene: %+v", fetched)
	}

	// 3. Update
	fetched.Name = "Morning Watering Updated"
	fetched.Actions = append(fetched.Actions, Action{Type: ActionTypeDelay, DurationSec: 5})
	if err := repo.Update(ctx, fetched); err != nil {
		t.Fatalf("update scene failed: %v", err)
	}
	updated, err := repo.GetByID(ctx, "scene-1")
	if err != nil || updated.Name != "Morning Watering Updated" || len(updated.Actions) != 4 {
		t.Fatalf("unexpected updated scene: %+v, err: %v", updated, err)
	}

	// 4. List
	list, err := repo.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 scene in list, got %d, err: %v", len(list), err)
	}

	// 5. Running State (should not overwrite updated_at)
	startedAt := time.Now().UTC().Format(time.RFC3339)
	if err := repo.SetRunningState(ctx, "scene-1", true, 2, &startedAt); err != nil {
		t.Fatalf("set running state failed: %v", err)
	}
	runningScenes, err := repo.ListRunningScenes(ctx)
	if err != nil || len(runningScenes) != 1 {
		t.Fatalf("expected 1 running scene, got %d, err: %v", len(runningScenes), err)
	}
	if runningScenes[0].CurrentStep != 2 || !runningScenes[0].IsRunning {
		t.Fatalf("unexpected running state: %+v", runningScenes[0])
	}
	if runningScenes[0].UpdatedAt != updated.UpdatedAt {
		t.Fatalf("expected SetRunningState not to modify updated_at: got %s want %s", runningScenes[0].UpdatedAt, updated.UpdatedAt)
	}

	// 5b. Runtime State (pause metadata)
	rem := 42
	pausedAt := time.Now().UTC().Format(time.RFC3339)
	if err := repo.SetRuntimeState(ctx, "scene-1", SceneRuntimeState{
		IsPaused:     true,
		RemainingSec: &rem,
		PausedAt:     &pausedAt,
	}); err != nil {
		t.Fatalf("set runtime state failed: %v", err)
	}
	pausedScene, err := repo.GetByID(ctx, "scene-1")
	if err != nil || !pausedScene.IsPaused || pausedScene.RemainingSec == nil || *pausedScene.RemainingSec != 42 {
		t.Fatalf("expected persisted pause state, got %+v (err=%v)", pausedScene, err)
	}
	runningScenes, err = repo.ListRunningScenes(ctx)
	if err != nil || len(runningScenes) != 1 || !runningScenes[0].IsPaused || runningScenes[0].RemainingSec == nil || *runningScenes[0].RemainingSec != 42 {
		t.Fatalf("expected ListRunningScenes to hydrate pause state, got %+v (err=%v)", runningScenes, err)
	}

	// Reset running state clears runtime_state_json
	if err := repo.SetRunningState(ctx, "scene-1", false, 0, nil); err != nil {
		t.Fatalf("reset running state failed: %v", err)
	}
	runningScenes, err = repo.ListRunningScenes(ctx)
	if err != nil || len(runningScenes) != 0 {
		t.Fatalf("expected 0 running scenes, got %d", len(runningScenes))
	}
	afterReset, err := repo.GetByID(ctx, "scene-1")
	if err != nil || afterReset.IsPaused || afterReset.RemainingSec != nil {
		t.Fatalf("expected runtime state cleared after SetRunningState(false), got %+v", afterReset)
	}

	// 6. Delete
	if err := repo.Delete(ctx, "scene-1"); err != nil {
		t.Fatalf("delete scene failed: %v", err)
	}
	_, err = repo.GetByID(ctx, "scene-1")
	if err == nil {
		t.Fatalf("expected not found error after delete")
	}
}

func TestSceneRepository_FindAutomationsReferencingScene(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	autoRepo := NewRepository(db)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)
	auto := &Automation{
		ID:        "auto-1",
		Name:      "Daily Irrigation",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{
				ID:   "t1",
				Type: TriggerTypeSchedule,
				Value: ScheduleSpec{
					Mode: ScheduleModeCron,
					Time: "06:00",
				},
			},
		},
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeRunScene, TargetID: "scene-xyz"},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := autoRepo.Create(ctx, auto); err != nil {
		t.Fatalf("create automation failed: %v", err)
	}

	referencing, err := sceneRepo.FindAutomationsReferencingScene(ctx, "scene-xyz")
	if err != nil {
		t.Fatalf("FindAutomationsReferencingScene failed: %v", err)
	}
	if len(referencing) != 1 || referencing[0] != "Daily Irrigation" {
		t.Fatalf("expected ['Daily Irrigation'], got %v", referencing)
	}

	// Non-referenced scene
	referencingEmpty, err := sceneRepo.FindAutomationsReferencingScene(ctx, "other-scene")
	if err != nil || len(referencingEmpty) != 0 {
		t.Fatalf("expected 0 referencing automations for other-scene, got %v", referencingEmpty)
	}
}

func TestSceneRepository_OrderAndCursor(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewSceneRepository(db)
	ctx := context.Background()

	for i, id := range []string{"scene-a", "scene-b", "scene-c"} {
		err := repo.Create(ctx, &Scene{
			ID:           id,
			Name:         "Scene " + id,
			DisplayOrder: i,
			Actions:      []Action{{Type: ActionTypeDelay, DurationSec: 1}},
			CreatedAt:    "2026-10-14T10:00:00Z",
			UpdatedAt:    "2026-10-14T10:00:00Z",
		})
		if err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}

	if err := repo.UpdateOrder(ctx, []string{"scene-b", "scene-c", "scene-a"}, "2026-10-14T11:00:00Z"); err != nil {
		t.Fatalf("UpdateOrder: %v", err)
	}

	list, err := repo.ListCursor(ctx, "", 10)
	if err != nil {
		t.Fatalf("ListCursor: %v", err)
	}
	if len(list) != 3 || list[0].ID != "scene-b" || list[1].ID != "scene-c" || list[2].ID != "scene-a" {
		t.Fatalf("unexpected scene order: %v", []string{list[0].ID, list[1].ID, list[2].ID})
	}
}
