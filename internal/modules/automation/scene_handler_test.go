package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestSceneHandler_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	runner := NewSceneRunner(sceneRepo, NewActionRegistry(), nil, 5)
	service := NewSceneService(sceneRepo, runner)
	handler := NewSceneHandler(service)

	r := chi.NewRouter()
	r.Get("/scenes", handler.ListScenes)
	r.Post("/scenes", handler.CreateScene)
	r.Get("/scenes/{id}", handler.GetScene)
	r.Put("/scenes/{id}", handler.UpdateScene)
	r.Delete("/scenes/{id}", handler.DeleteScene)

	// 1. Create Scene
	createBody, _ := json.Marshal(CreateSceneInput{
		Name: "Morning SOP",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "valve_1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 10},
		},
	})
	req := httptest.NewRequest("POST", "/scenes", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var createResp struct {
		Success bool  `json:"success"`
		Data    Scene `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal create response: %v", err)
	}
	sceneID := createResp.Data.ID
	if sceneID == "" || createResp.Data.Name != "Morning SOP" {
		t.Fatalf("unexpected scene returned: %+v", createResp.Data)
	}

	// 2. Get Scene
	req = httptest.NewRequest("GET", "/scenes/"+sceneID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	// 3. Update Scene
	updateName := "Morning Routine Updated"
	updateBody, _ := json.Marshal(UpdateSceneInput{
		Name: &updateName,
	})
	req = httptest.NewRequest("PUT", "/scenes/"+sceneID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	// 4. List Scenes
	req = httptest.NewRequest("GET", "/scenes", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	// 5. Delete Scene
	req = httptest.NewRequest("DELETE", "/scenes/"+sceneID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSceneHandler_InUsePrevention(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	autoRepo := NewRepository(db)
	service := NewSceneService(sceneRepo, nil)
	handler := NewSceneHandler(service)

	r := chi.NewRouter()
	r.Delete("/scenes/{id}", handler.DeleteScene)

	// Create scene
	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:        "scene-locked",
		Name:      "Protected Scene",
		Actions:   []Action{},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)

	// Create automation referencing scene
	auto := &Automation{
		ID:        "auto-referencing",
		Name:      "Daily Automation",
		IsEnabled: true,
		Triggers: []AutomationTrigger{
			{ID: "t1", Type: TriggerTypeSchedule},
		},
		Steps: []FlowStep{
			{ID: "s1", Type: ActionTypeRunScene, TargetID: "scene-locked"},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = autoRepo.Create(context.Background(), auto)

	// Try to delete scene -> should fail with 400
	req := httptest.NewRequest("DELETE", "/scenes/scene-locked", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request when scene is in use, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSceneHandler_TriggerAndStop(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)
	actions.Register(NewDelayActionHandler())

	runner := NewSceneRunner(sceneRepo, actions, nil, 5)
	service := NewSceneService(sceneRepo, runner)
	handler := NewSceneHandler(service)

	r := chi.NewRouter()
	r.Post("/scenes/{id}/trigger", handler.TriggerScene)
	r.Post("/scenes/{id}/stop", handler.StopScene)

	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-run-stop",
		Name: "Run and Stop",
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "v1", Value: true},
			{Type: ActionTypeDelay, DurationSec: 5},
			{Type: ActionTypeIOWrite, TargetID: "v2", Value: true},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)

	// 1. Trigger scene
	req := httptest.NewRequest("POST", "/scenes/scene-run-stop/trigger", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	time.Sleep(50 * time.Millisecond)

	// Parallel trigger should return 409 Conflict
	req2 := httptest.NewRequest("POST", "/scenes/scene-run-stop/trigger", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for already running scene, got %d: %s", w2.Code, w2.Body.String())
	}

	// 2. Emergency stop
	reqStop := httptest.NewRequest("POST", "/scenes/scene-run-stop/stop", nil)
	wStop := httptest.NewRecorder()
	r.ServeHTTP(wStop, reqStop)

	if wStop.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", wStop.Code, wStop.Body.String())
	}

	time.Sleep(50 * time.Millisecond)

	if runner.IsRunning("scene-run-stop") {
		t.Fatalf("expected scene to be stopped")
	}
}

func TestSceneHandler_PauseAndResume(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)
	actions.Register(NewDelayActionHandler())

	runner := NewSceneRunner(sceneRepo, actions, nil, 5)
	service := NewSceneService(sceneRepo, runner)
	handler := NewSceneHandler(service)

	r := chi.NewRouter()
	r.Post("/scenes/{id}/trigger", handler.TriggerScene)
	r.Post("/scenes/{id}/pause", handler.PauseScene)
	r.Post("/scenes/{id}/resume", handler.ResumeScene)
	r.Post("/scenes/{id}/stop", handler.StopScene)

	now := time.Now().UTC().Format(time.RFC3339)
	scene := &Scene{
		ID:   "scene-pause-resume-handler",
		Name: "Pause Resume Handler Test",
		Actions: []Action{
			{Type: ActionTypeDelay, DurationSec: 3},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = sceneRepo.Create(context.Background(), scene)

	// Pause when not running -> 400
	reqPauseNotRunning := httptest.NewRequest("POST", "/scenes/scene-pause-resume-handler/pause", nil)
	wPauseNotRunning := httptest.NewRecorder()
	r.ServeHTTP(wPauseNotRunning, reqPauseNotRunning)
	if wPauseNotRunning.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request when pausing idle scene, got %d", wPauseNotRunning.Code)
	}

	// Trigger
	reqTrigger := httptest.NewRequest("POST", "/scenes/scene-pause-resume-handler/trigger", nil)
	wTrigger := httptest.NewRecorder()
	r.ServeHTTP(wTrigger, reqTrigger)
	if wTrigger.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", wTrigger.Code)
	}

	time.Sleep(50 * time.Millisecond)

	// Pause running scene -> 200
	reqPause := httptest.NewRequest("POST", "/scenes/scene-pause-resume-handler/pause", nil)
	wPause := httptest.NewRecorder()
	r.ServeHTTP(wPause, reqPause)
	if wPause.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", wPause.Code)
	}

	// Resume scene -> 200
	reqResume := httptest.NewRequest("POST", "/scenes/scene-pause-resume-handler/resume", nil)
	wResume := httptest.NewRecorder()
	r.ServeHTTP(wResume, reqResume)
	if wResume.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", wResume.Code)
	}

	// Stop
	reqStop := httptest.NewRequest("POST", "/scenes/scene-pause-resume-handler/stop", nil)
	wStop := httptest.NewRecorder()
	r.ServeHTTP(wStop, reqStop)
	if wStop.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", wStop.Code)
	}
}

func TestSceneHandler_ListAvailableScenes(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	sceneRepo := NewSceneRepository(db)
	autoRepo := NewRepository(db)
	service := NewSceneService(sceneRepo, nil)
	handler := NewSceneHandler(service)

	r := chi.NewRouter()
	r.Get("/scenes/available", handler.ListAvailableScenes)

	now := time.Now().UTC().Format(time.RFC3339)

	// Create scenes: Scene A, Scene B (calls Scene A), Scene C
	sceneA := &Scene{ID: "scene-a", Name: "Scene A", Actions: []Action{}, CreatedAt: now, UpdatedAt: now}
	sceneB := &Scene{
		ID:   "scene-b",
		Name: "Scene B",
		Actions: []Action{
			{Type: ActionTypeRunScene, TargetID: "scene-a"},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	sceneC := &Scene{ID: "scene-c", Name: "Scene C", Actions: []Action{}, CreatedAt: now, UpdatedAt: now}

	_ = sceneRepo.Create(context.Background(), sceneA)
	_ = sceneRepo.Create(context.Background(), sceneB)
	_ = sceneRepo.Create(context.Background(), sceneC)

	// Create Automation 1 which runs scene-a
	auto1 := &Automation{
		ID:        "auto-1",
		Name:      "Automation 1",
		IsEnabled: true,
		Triggers:  []AutomationTrigger{},
		Steps:     []FlowStep{{ID: "s1", Type: ActionTypeRunScene, TargetID: "scene-a"}},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = autoRepo.Create(context.Background(), auto1)

	// 1. Without filters: should return all 3 scenes
	req1 := httptest.NewRequest("GET", "/scenes/available", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w1.Code)
	}
	var res1 struct {
		Success bool    `json:"success"`
		Data    []Scene `json:"data"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &res1)
	if len(res1.Data) != 3 {
		t.Fatalf("expected 3 scenes, got %d", len(res1.Data))
	}

	// 2. Filter by automation_id=auto-1: should exclude scene-a (already used in auto-1)
	req2 := httptest.NewRequest("GET", "/scenes/available?automation_id=auto-1", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	var res2 struct {
		Success bool    `json:"success"`
		Data    []Scene `json:"data"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &res2)
	if len(res2.Data) != 2 {
		t.Fatalf("expected 2 scenes, got %d", len(res2.Data))
	}
	for _, sc := range res2.Data {
		if sc.ID == "scene-a" {
			t.Fatalf("scene-a should have been excluded for auto-1")
		}
	}

	// 3. Filter by exclude_ids=scene-c: should exclude scene-c
	req3 := httptest.NewRequest("GET", "/scenes/available?exclude_ids=scene-c", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	var res3 struct {
		Success bool    `json:"success"`
		Data    []Scene `json:"data"`
	}
	_ = json.Unmarshal(w3.Body.Bytes(), &res3)
	if len(res3.Data) != 2 {
		t.Fatalf("expected 2 scenes, got %d", len(res3.Data))
	}
	for _, sc := range res3.Data {
		if sc.ID == "scene-c" {
			t.Fatalf("scene-c should have been excluded")
		}
	}

	// 4. Filter by scene_id=scene-a (loop-guard):
	// scene-b calls scene-a. If scene-a calls scene-b, it forms a loop scene-a -> scene-b -> scene-a.
	// So scene-a itself and scene-b must be excluded!
	req4 := httptest.NewRequest("GET", "/scenes/available?scene_id=scene-a", nil)
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	var res4 struct {
		Success bool    `json:"success"`
		Data    []Scene `json:"data"`
	}
	_ = json.Unmarshal(w4.Body.Bytes(), &res4)
	if len(res4.Data) != 1 || res4.Data[0].ID != "scene-c" {
		t.Fatalf("expected only scene-c available for scene-a, got %+v", res4.Data)
	}
}
