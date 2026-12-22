package automation

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListAutomations(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	autos, meta, err := h.service.ListCursor(r.Context(), cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, autos, meta)
}

func (h *Handler) ListAutomationOrder(w http.ResponseWriter, r *http.Request) {
	autos, err := h.service.ListOrder(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, autos)
}

func (h *Handler) UpdateAutomationOrder(w http.ResponseWriter, r *http.Request) {
	var input UpdateAutomationOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	if err := h.service.UpdateOrder(r.Context(), input.AutomationIDs); err != nil {
		if errors.Is(err, ErrInvalidAutomationOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_automation_order", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]int{"updated": len(input.AutomationIDs)})
}

func (h *Handler) GetAutomation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "automation_id_required", "automation id is required")
		return
	}

	auto, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrAutomationNotFound) {
			response.Error(w, http.StatusNotFound, "automation_not_found", "automation not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, auto)
}

func (h *Handler) CreateAutomation(w http.ResponseWriter, r *http.Request) {
	var input CreateAutomationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	auto, err := h.service.Create(r.Context(), input)
	if err != nil {
		handleValidationError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, auto)
}

func (h *Handler) UpdateAutomation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "automation_id_required", "automation id is required")
		return
	}

	var input UpdateAutomationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	auto, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrAutomationNotFound) {
			response.Error(w, http.StatusNotFound, "automation_not_found", "automation not found")
			return
		}
		handleValidationError(w, err)
		return
	}

	response.Success(w, http.StatusOK, auto)
}

func (h *Handler) DeleteAutomation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "automation_id_required", "automation id is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrAutomationNotFound) {
			response.Error(w, http.StatusNotFound, "automation_not_found", "automation not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"deleted": true})
}

type ToggleAutomationInput struct {
	IsEnabled bool `json:"is_enabled"`
}

func (h *Handler) ToggleAutomation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "automation_id_required", "automation id is required")
		return
	}

	var input ToggleAutomationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	auto, err := h.service.Toggle(r.Context(), id, input.IsEnabled)
	if err != nil {
		if errors.Is(err, ErrAutomationNotFound) {
			response.Error(w, http.StatusNotFound, "automation_not_found", "automation not found")
			return
		}
		handleValidationError(w, err)
		return
	}

	response.Success(w, http.StatusOK, auto)
}

func (h *Handler) TriggerAutomation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "automation_id_required", "automation id is required")
		return
	}

	if err := h.service.Trigger(r.Context(), id); err != nil {
		if errors.Is(err, ErrAutomationNotFound) {
			response.Error(w, http.StatusNotFound, "automation_not_found", "automation not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "trigger_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"triggered": true})
}

func (h *Handler) StopAutomation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "automation_id_required", "automation id is required")
		return
	}

	if err := h.service.Stop(r.Context(), id); err != nil {
		if errors.Is(err, ErrAutomationNotFound) {
			response.Error(w, http.StatusNotFound, "automation_not_found", "automation not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "stop_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"stopped": true})
}

func (h *Handler) ListLogs(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	filter := LogFilter{
		Status: strings.TrimSpace(r.URL.Query().Get("status")),
		Search: strings.TrimSpace(r.URL.Query().Get("search")),
	}
	logs, meta := h.service.ListLogsCursorFiltered(cursor, limit, filter)
	response.CursorSuccess(w, http.StatusOK, logs, meta)
}

func (h *Handler) ClearLogs(w http.ResponseWriter, r *http.Request) {
	h.service.ClearLogs()
	response.Success(w, http.StatusOK, map[string]bool{"cleared": true})
}

func (h *Handler) GetStartupStatus(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, h.service.GetStartupStatus())
}

func (h *Handler) GetServerTime(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, h.service.GetServerTime())
}

func handleValidationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrAutomationNameRequired):
		response.Error(w, http.StatusBadRequest, "name_required", err.Error())
	case errors.Is(err, ErrAutomationTriggersRequired):
		response.Error(w, http.StatusBadRequest, "triggers_required", err.Error())
	case errors.Is(err, ErrAutomationModeInvalid):
		response.Error(w, http.StatusBadRequest, "automation_mode_invalid", err.Error())
	case errors.Is(err, ErrTriggerTypeInvalid):
		response.Error(w, http.StatusBadRequest, "trigger_type_invalid", err.Error())
	case errors.Is(err, ErrTriggerTargetRequired):
		response.Error(w, http.StatusBadRequest, "trigger_target_required", err.Error())
	case errors.Is(err, ErrTriggerOpInvalid):
		response.Error(w, http.StatusBadRequest, "trigger_operator_invalid", err.Error())
	case errors.Is(err, ErrScheduleSpecInvalid):
		response.Error(w, http.StatusBadRequest, "schedule_spec_invalid", err.Error())
	case errors.Is(err, ErrScheduleOnceInPast):
		response.Error(w, http.StatusBadRequest, "schedule_once_in_past", err.Error())
	case errors.Is(err, ErrScheduleNotAllowedInWait):
		response.Error(w, http.StatusBadRequest, "schedule_not_allowed_in_wait", err.Error())
	case errors.Is(err, ErrScheduleNotAllowedInIf):
		response.Error(w, http.StatusBadRequest, "schedule_not_allowed_in_if", err.Error())
	case errors.Is(err, ErrTimeRangeInvalid):
		response.Error(w, http.StatusBadRequest, "time_range_invalid", err.Error())
	case errors.Is(err, ErrConditionTargetRequired):
		response.Error(w, http.StatusBadRequest, "condition_target_required", err.Error())
	case errors.Is(err, ErrConditionOpInvalid):
		response.Error(w, http.StatusBadRequest, "condition_operator_invalid", err.Error())
	case errors.Is(err, ErrConditionTypeInvalid):
		response.Error(w, http.StatusBadRequest, "condition_type_invalid", err.Error())
	case errors.Is(err, ErrActionTypeInvalid):
		response.Error(w, http.StatusBadRequest, "action_type_invalid", err.Error())
	case errors.Is(err, ErrActionTargetRequired):
		response.Error(w, http.StatusBadRequest, "action_target_required", err.Error())
	case errors.Is(err, ErrDelayDurationInvalid):
		response.Error(w, http.StatusBadRequest, "delay_duration_invalid", err.Error())
	case errors.Is(err, ErrWaitTimeoutInvalid):
		response.Error(w, http.StatusBadRequest, "wait_timeout_invalid", err.Error())
	case errors.Is(err, ErrWaitTimeoutActionInvalid):
		response.Error(w, http.StatusBadRequest, "wait_timeout_action_invalid", err.Error())
	case errors.Is(err, ErrWaitConditionInvalid):
		response.Error(w, http.StatusBadRequest, "wait_condition_invalid", err.Error())
	case errors.Is(err, ErrConditionLogicInvalid):
		response.Error(w, http.StatusBadRequest, "condition_logic_invalid", err.Error())
	case errors.Is(err, ErrIfBranchRequired):
		response.Error(w, http.StatusBadRequest, "if_branch_required", err.Error())
	case errors.Is(err, ErrIfBranchConditionRequired):
		response.Error(w, http.StatusBadRequest, "if_branch_condition_required", err.Error())
	case errors.Is(err, ErrFlowNestingTooDeep):
		response.Error(w, http.StatusBadRequest, "flow_nesting_too_deep", err.Error())
	default:
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}
