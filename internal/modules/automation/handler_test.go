package automation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestHandler_TriggerRule(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	ruleRepo := NewRepository(db)
	reader := &mockStateReader{states: map[string]any{}}
	actions := NewActionRegistry()
	mockHandler := &mockActionHandler{}
	actions.Register(mockHandler)

	engine := NewEngine(reader, actions, nil, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine.Start(ctx)
	defer engine.Stop()

	service := NewService(ruleRepo, engine)
	handler := NewHandler(service)

	r := chi.NewRouter()
	r.Post("/rules/{id}/trigger", handler.TriggerRule)

	now := time.Now().UTC().Format(time.RFC3339)
	rule := &Rule{
		ID:        "rule-trigger-test",
		Name:      "Test Rule",
		IsEnabled: true,
		Conditions: []Condition{
			{Type: ConditionTypeSchedule},
		},
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "light_on", Value: true},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = ruleRepo.Create(context.Background(), rule)
	_ = service.ReloadSnapshot(context.Background())

	// 1. Trigger existing rule
	req := httptest.NewRequest("POST", "/rules/rule-trigger-test/trigger", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}

	time.Sleep(50 * time.Millisecond)

	executed := mockHandler.getExecuted()
	if len(executed) != 1 || executed[0].TargetID != "light_on" {
		t.Fatalf("expected light_on executed, got: %+v", executed)
	}

	// 2. Trigger non-existent rule
	reqNotFound := httptest.NewRequest("POST", "/rules/non-existent/trigger", nil)
	wNotFound := httptest.NewRecorder()
	r.ServeHTTP(wNotFound, reqNotFound)

	if wNotFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found, got %d", wNotFound.Code)
	}
}

func TestHandler_ScheduleTrigger_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	ruleRepo := NewRepository(db)
	service := NewService(ruleRepo, nil)
	handler := NewHandler(service)

	r := chi.NewRouter()
	r.Post("/rules", handler.CreateRule)
	r.Get("/rules/{id}", handler.GetRule)
	r.Put("/rules/{id}", handler.UpdateRule)

	// 1. Create rule with schedule condition
	reqBody := `{
		"actions": [{"condition_logic":"and","conditions":[],"continue_on_error":false,"duration_sec":0,"target_id":"01a13ff1-c37c-7cc5-b2e1-1d84728dfb57","type":"run_scene","value":null}],
		"conditions": [
			{
				"type": "schedule",
				"schedule": {
					"days": [1, 2, 3, 4, 5, 6, 7],
					"mode": "cron",
					"time": "09:33"
				}
			}
		],
		"cooldown_sec": 0,
		"is_enabled": true,
		"name": "Test Schedule Rule",
		"priority": 0
	}`

	req := httptest.NewRequest("POST", "/rules", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var createResp struct {
		Success bool `json:"success"`
		Data    Rule `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if len(createResp.Data.Conditions) == 0 || createResp.Data.Conditions[0].Schedule == nil {
		t.Fatal("expected conditions[0].schedule to be non-nil")
	}
	if createResp.Data.Conditions[0].Schedule.Time != "09:33" {
		t.Fatalf("expected time 09:33, got %s", createResp.Data.Conditions[0].Schedule.Time)
	}
	if len(createResp.Data.Conditions[0].Schedule.Days) != 7 {
		t.Fatalf("expected 7 days, got %d", len(createResp.Data.Conditions[0].Schedule.Days))
	}

	ruleID := createResp.Data.ID

	// 2. Fetch the created rule by ID
	getReq := httptest.NewRequest("GET", "/rules/"+ruleID, nil)
	getW := httptest.NewRecorder()
	r.ServeHTTP(getW, getReq)

	if getW.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", getW.Code, getW.Body.String())
	}

	var getResp struct {
		Success bool `json:"success"`
		Data    Rule `json:"data"`
	}
	if err := json.Unmarshal(getW.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("unmarshal get response: %v", err)
	}
	if len(getResp.Data.Conditions) == 0 || getResp.Data.Conditions[0].Schedule == nil {
		t.Fatal("expected fetched rule conditions[0].schedule to be non-nil")
	}
	if getResp.Data.Conditions[0].Schedule.Time != "09:33" {
		t.Fatalf("expected fetched rule time 09:33, got %s", getResp.Data.Conditions[0].Schedule.Time)
	}

	// 3. Update rule with new schedule
	updateBody := `{
		"conditions": [
			{
				"type": "schedule",
				"schedule": {
					"mode": "interval",
					"interval_sec": 300
				}
			}
		]
	}`
	updateReq := httptest.NewRequest("PUT", "/rules/"+ruleID, strings.NewReader(updateBody))
	updateReq.Header.Set("Content-Type", "application/json")
	updateW := httptest.NewRecorder()
	r.ServeHTTP(updateW, updateReq)

	if updateW.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", updateW.Code, updateW.Body.String())
	}

	var updateResp struct {
		Success bool `json:"success"`
		Data    Rule `json:"data"`
	}
	if err := json.Unmarshal(updateW.Body.Bytes(), &updateResp); err != nil {
		t.Fatalf("unmarshal update response: %v", err)
	}
	if len(updateResp.Data.Conditions) == 0 || updateResp.Data.Conditions[0].Schedule == nil || updateResp.Data.Conditions[0].Schedule.IntervalSec != 300 {
		t.Fatalf("expected interval_sec 300, got: %+v", updateResp.Data.Conditions)
	}
}

func TestHandler_ScheduleValidationsAndServerTime(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	ruleRepo := NewRepository(db)
	service := NewService(ruleRepo, nil)
	handler := NewHandler(service)

	r := chi.NewRouter()
	r.Post("/rules", handler.CreateRule)
	r.Patch("/rules/{id}/toggle", handler.ToggleRule)
	r.Get("/server-time", handler.GetServerTime)

	// 1. Multiple schedules in AND mode -> 400 schedule_multiple_in_and
	multiBody := `{
		"name": "Multi And",
		"condition_logic": "and",
		"conditions": [
			{"type": "schedule", "schedule": {"mode": "cron", "time": "08:00"}},
			{"type": "schedule", "schedule": {"mode": "cron", "time": "09:00"}}
		],
		"actions": []
	}`
	req1 := httptest.NewRequest("POST", "/rules", strings.NewReader(multiBody))
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusBadRequest || !strings.Contains(w1.Body.String(), "schedule_multiple_in_and") {
		t.Fatalf("expected 400 schedule_multiple_in_and, got %d: %s", w1.Code, w1.Body.String())
	}

	// 2. Schedule in wait_for_condition -> 400 schedule_not_allowed_in_wait
	waitBody := `{
		"name": "Wait Sched",
		"conditions": [{"type": "schedule", "schedule": {"mode": "cron", "time": "08:00"}}],
		"actions": [{"type": "wait_for_condition", "duration_sec": 10, "conditions": [{"type": "schedule", "schedule": {"mode": "cron", "time": "08:05"}}]}]
	}`
	req2 := httptest.NewRequest("POST", "/rules", strings.NewReader(waitBody))
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusBadRequest || !strings.Contains(w2.Body.String(), "schedule_not_allowed_in_wait") {
		t.Fatalf("expected 400 schedule_not_allowed_in_wait, got %d: %s", w2.Code, w2.Body.String())
	}

	// 3. Past once schedule when enabled -> 400 schedule_once_in_past; disabled -> 201, toggle -> 400
	pastAt := time.Now().Add(-10 * time.Minute).UTC().Format(time.RFC3339)
	pastBody := `{
		"name": "Past Once",
		"is_enabled": false,
		"conditions": [{"type": "schedule", "schedule": {"mode": "once", "at": "` + pastAt + `"}}],
		"actions": []
	}`
	req3 := httptest.NewRequest("POST", "/rules", strings.NewReader(pastBody))
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusCreated {
		t.Fatalf("expected 201 for disabled past once, got %d: %s", w3.Code, w3.Body.String())
	}
	var created struct {
		Data Rule `json:"data"`
	}
	_ = json.Unmarshal(w3.Body.Bytes(), &created)

	toggleReq := httptest.NewRequest("PATCH", "/rules/"+created.Data.ID+"/toggle", strings.NewReader(`{"is_enabled":true}`))
	toggleW := httptest.NewRecorder()
	r.ServeHTTP(toggleW, toggleReq)
	if toggleW.Code != http.StatusBadRequest || !strings.Contains(toggleW.Body.String(), "schedule_once_in_past") {
		t.Fatalf("expected 400 schedule_once_in_past on toggle, got %d: %s", toggleW.Code, toggleW.Body.String())
	}

	// 4. GET /server-time -> 200 with time, timezone, offset
	timeReq := httptest.NewRequest("GET", "/server-time", nil)
	timeW := httptest.NewRecorder()
	r.ServeHTTP(timeW, timeReq)
	if timeW.Code != http.StatusOK || !strings.Contains(timeW.Body.String(), "timezone") {
		t.Fatalf("expected 200 server time, got %d: %s", timeW.Code, timeW.Body.String())
	}
}
