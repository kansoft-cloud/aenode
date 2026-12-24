package automation

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type SceneHandler struct {
	service *SceneService
}

func NewSceneHandler(service *SceneService) *SceneHandler {
	return &SceneHandler{service: service}
}

func (h *SceneHandler) ListScenes(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	scenes, meta, err := h.service.ListCursor(r.Context(), cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, scenes, meta)
}

func (h *SceneHandler) ListSceneOrder(w http.ResponseWriter, r *http.Request) {
	scenes, err := h.service.ListOrder(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, scenes)
}

func (h *SceneHandler) UpdateSceneOrder(w http.ResponseWriter, r *http.Request) {
	var input UpdateSceneOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	if err := h.service.UpdateOrder(r.Context(), input.SceneIDs); err != nil {
		if errors.Is(err, ErrInvalidSceneOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_scene_order", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]int{"updated": len(input.SceneIDs)})
}

type SceneOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (h *SceneHandler) ListAvailableScenes(w http.ResponseWriter, r *http.Request) {
	automationID := r.URL.Query().Get("automation_id")
	sceneID := r.URL.Query().Get("scene_id")

	var excludeIDs []string
	if rawExcludes := r.URL.Query()["exclude_ids"]; len(rawExcludes) > 0 {
		for _, part := range rawExcludes {
			for _, id := range strings.Split(part, ",") {
				id = strings.TrimSpace(id)
				if id != "" {
					excludeIDs = append(excludeIDs, id)
				}
			}
		}
	}

	cursor, limit := response.ParseCursorParams(r)

	filter := AvailableScenesFilter{
		AutomationID: automationID,
		SceneID:      sceneID,
		ExcludeIDs: excludeIDs,
		Search:     r.URL.Query().Get("search"),
		Cursor:     cursor,
		Limit:      limit,
	}

	scenes, meta, err := h.service.ListAvailable(r.Context(), filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	opts := make([]SceneOption, 0, len(scenes))
	for _, sc := range scenes {
		opts = append(opts, SceneOption{ID: sc.ID, Name: sc.Name})
	}
	response.CursorSuccess(w, http.StatusOK, opts, meta)
}

func (h *SceneHandler) GetScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	scene, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrSceneNotFound) {
			response.Error(w, http.StatusNotFound, "scene_not_found", "scene not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, scene)
}

func (h *SceneHandler) CreateScene(w http.ResponseWriter, r *http.Request) {
	var input CreateSceneInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	scene, err := h.service.Create(r.Context(), input)
	if err != nil {
		handleSceneValidationError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, scene)
}

func (h *SceneHandler) UpdateScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	var input UpdateSceneInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	scene, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrSceneNotFound) {
			response.Error(w, http.StatusNotFound, "scene_not_found", "scene not found")
			return
		}
		if errors.Is(err, ErrSceneAlreadyRunning) {
			response.Error(w, http.StatusConflict, "scene_already_running", "cannot update scene while it is running")
			return
		}
		handleSceneValidationError(w, err)
		return
	}

	response.Success(w, http.StatusOK, scene)
}

func (h *SceneHandler) DeleteScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrSceneNotFound) {
			response.Error(w, http.StatusNotFound, "scene_not_found", "scene not found")
			return
		}
		if errors.Is(err, ErrSceneInUse) {
			response.Error(w, http.StatusBadRequest, "scene_in_use", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *SceneHandler) TriggerScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.Trigger(r.Context(), id); err != nil {
		if errors.Is(err, ErrSceneNotFound) {
			response.Error(w, http.StatusNotFound, "scene_not_found", "scene not found")
			return
		}
		if errors.Is(err, ErrSceneAlreadyRunning) {
			response.Error(w, http.StatusConflict, "scene_already_running", "scene is already running")
			return
		}
		response.Error(w, http.StatusInternalServerError, "trigger_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"triggered": true})
}

func (h *SceneHandler) PauseScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.Pause(r.Context(), id); err != nil {
		if errors.Is(err, ErrSceneNotRunning) {
			response.Error(w, http.StatusBadRequest, "scene_not_running", "scene is not running")
			return
		}
		response.Error(w, http.StatusInternalServerError, "pause_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"paused": true})
}

func (h *SceneHandler) ResumeScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.Resume(r.Context(), id); err != nil {
		if errors.Is(err, ErrSceneNotRunning) {
			response.Error(w, http.StatusBadRequest, "scene_not_running", "scene is not running")
			return
		}
		response.Error(w, http.StatusInternalServerError, "resume_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"resumed": true})
}

func (h *SceneHandler) StopScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.Stop(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "stop_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"stopped": true})
}

func (h *SceneHandler) SkipSceneStep(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.SkipStep(r.Context(), id); err != nil {
		if errors.Is(err, ErrSceneNotRunning) {
			response.Error(w, http.StatusBadRequest, "scene_not_running", "scene is not running")
			return
		}
		response.Error(w, http.StatusInternalServerError, "skip_step_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"skipped": true})
}

func (h *SceneHandler) ResetScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "scene_id_required", "scene id is required")
		return
	}

	if err := h.service.Reset(r.Context(), id); err != nil {
		if errors.Is(err, ErrSceneNotFound) {
			response.Error(w, http.StatusNotFound, "scene_not_found", "scene not found")
			return
		}
		if errors.Is(err, ErrSceneAlreadyRunning) {
			response.Error(w, http.StatusConflict, "scene_already_running", "scene is already running")
			return
		}
		response.Error(w, http.StatusInternalServerError, "reset_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"reset": true})
}

func handleSceneValidationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSceneNameRequired):
		response.Error(w, http.StatusBadRequest, "name_required", err.Error())
	case errors.Is(err, ErrActionTypeInvalid):
		response.Error(w, http.StatusBadRequest, "action_type_invalid", err.Error())
	case errors.Is(err, ErrActionTargetRequired):
		response.Error(w, http.StatusBadRequest, "action_target_required", err.Error())
	case errors.Is(err, ErrDelayDurationInvalid):
		response.Error(w, http.StatusBadRequest, "delay_duration_invalid", err.Error())
	case errors.Is(err, ErrWaitTimeoutInvalid):
		response.Error(w, http.StatusBadRequest, "wait_timeout_invalid", err.Error())
	case errors.Is(err, ErrWaitConditionInvalid):
		response.Error(w, http.StatusBadRequest, "wait_condition_invalid", err.Error())
	case errors.Is(err, ErrConditionLogicInvalid):
		response.Error(w, http.StatusBadRequest, "condition_logic_invalid", err.Error())
	case errors.Is(err, ErrConditionTargetRequired):
		response.Error(w, http.StatusBadRequest, "condition_target_required", err.Error())
	case errors.Is(err, ErrConditionOpInvalid):
		response.Error(w, http.StatusBadRequest, "condition_operator_invalid", err.Error())
	default:
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}
