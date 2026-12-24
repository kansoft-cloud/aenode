package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/go-chi/chi/v5"
)

func setupHandlerTestRouter(t *testing.T) (*chi.Mux, *Service, *Engine) {
	db := setupTestDB(t)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewRepository(db)
	bus := eventbus.New()
	actions := NewActionRegistry()
	engine := NewEngine(&mockStateReader{states: map[string]any{}}, actions, bus, EngineConfig{MaxWorkers: 1})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	engine.Start(ctx)
	t.Cleanup(engine.Stop)

	svc := NewService(repo, engine)
	h := NewHandler(svc)

	r := chi.NewRouter()
	r.Get("/automations", h.ListAutomations)
	r.Post("/automations", h.CreateAutomation)
	r.Get("/automations/{id}", h.GetAutomation)
	r.Patch("/automations/{id}", h.UpdateAutomation)
	r.Patch("/automations/{id}/toggle", h.ToggleAutomation)
	r.Post("/automations/{id}/trigger", h.TriggerAutomation)
	r.Post("/automations/{id}/stop", h.StopAutomation)
	r.Delete("/automations/{id}", h.DeleteAutomation)

	return r, svc, engine
}

func TestHandler_CreateAndStopAutomation(t *testing.T) {
	r, _, _ := setupHandlerTestRouter(t)

	body := map[string]any{
		"name":         "Test Workflow",
		"mode":         "restart",
		"cooldown_sec": 10,
		"triggers": []map[string]any{
			{"type": "io_point", "target_id": "pt-1", "operator": "gt", "value": 25},
		},
		"steps": []map[string]any{
			{"type": "delay", "duration_sec": 5},
			{"type": "stop_scene", "target_id": "sc-1", "continue_on_error": true},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/automations", bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var createResp struct {
		Success bool       `json:"success"`
		Data    Automation `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	if createResp.Data.ID == "" || createResp.Data.Mode != "restart" {
		t.Fatalf("unexpected created automation: %+v", createResp.Data)
	}

	// Stop endpoint
	reqStop := httptest.NewRequest("POST", "/automations/"+createResp.Data.ID+"/stop", nil)
	wStop := httptest.NewRecorder()
	r.ServeHTTP(wStop, reqStop)
	if wStop.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on stop, got %d: %s", wStop.Code, wStop.Body.String())
	}
}

func TestHandler_RejectsDeepNesting(t *testing.T) {
	r, _, _ := setupHandlerTestRouter(t)

	// Depth 4 nesting should fail with 400 flow_nesting_too_deep
	body := map[string]any{
		"name": "Too Deep",
		"triggers": []map[string]any{
			{"type": "io_point", "target_id": "pt-1", "operator": "changed"},
		},
		"steps": []map[string]any{
			{
				"type": "if",
				"branches": []map[string]any{{
					"conditions": []map[string]any{{"type": "io_point", "target_id": "pt-1", "operator": "eq", "value": true}},
					"steps": []map[string]any{{
						"type": "if",
						"branches": []map[string]any{{
							"conditions": []map[string]any{{"type": "io_point", "target_id": "pt-1", "operator": "eq", "value": true}},
							"steps": []map[string]any{{
								"type": "if",
								"branches": []map[string]any{{
									"conditions": []map[string]any{{"type": "io_point", "target_id": "pt-1", "operator": "eq", "value": true}},
									"steps": []map[string]any{{
										"type": "if",
										"branches": []map[string]any{{
											"conditions": []map[string]any{{"type": "io_point", "target_id": "pt-1", "operator": "eq", "value": true}},
											"steps":      []map[string]any{},
										}},
									}},
								}},
							}},
						}},
					}},
				}},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/automations", bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for depth > 3, got %d: %s", w.Code, w.Body.String())
	}
}
