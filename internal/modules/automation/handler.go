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

func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	rules, meta, err := h.service.ListCursor(r.Context(), cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, rules, meta)
}

func (h *Handler) ListRuleOrder(w http.ResponseWriter, r *http.Request) {
	rules, err := h.service.ListOrder(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, rules)
}

func (h *Handler) UpdateRuleOrder(w http.ResponseWriter, r *http.Request) {
	var input UpdateRuleOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	if err := h.service.UpdateOrder(r.Context(), input.RuleIDs); err != nil {
		if errors.Is(err, ErrInvalidRuleOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_rule_order", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]int{"updated": len(input.RuleIDs)})
}

func (h *Handler) GetRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "rule_id_required", "rule id is required")
		return
	}

	rule, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "rule_not_found", "rule not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, rule)
}

func (h *Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var input CreateRuleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	rule, err := h.service.Create(r.Context(), input)
	if err != nil {
		handleValidationError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, rule)
}

func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "rule_id_required", "rule id is required")
		return
	}

	var input UpdateRuleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	rule, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "rule_not_found", "rule not found")
			return
		}
		handleValidationError(w, err)
		return
	}

	response.Success(w, http.StatusOK, rule)
}

func (h *Handler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "rule_id_required", "rule id is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "rule_not_found", "rule not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "database_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"deleted": true})
}

type ToggleRuleInput struct {
	IsEnabled bool `json:"is_enabled"`
}

func (h *Handler) ToggleRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "rule_id_required", "rule id is required")
		return
	}

	var input ToggleRuleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	rule, err := h.service.Toggle(r.Context(), id, input.IsEnabled)
	if err != nil {
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "rule_not_found", "rule not found")
			return
		}
		handleValidationError(w, err)
		return
	}

	response.Success(w, http.StatusOK, rule)
}

func (h *Handler) TriggerRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, http.StatusBadRequest, "rule_id_required", "rule id is required")
		return
	}

	if err := h.service.Trigger(r.Context(), id); err != nil {
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "rule_not_found", "rule not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "trigger_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]bool{"triggered": true})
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
	case errors.Is(err, ErrRuleNameRequired):
		response.Error(w, http.StatusBadRequest, "name_required", err.Error())
	case errors.Is(err, ErrTriggerTypeInvalid):
		response.Error(w, http.StatusBadRequest, "trigger_type_invalid", err.Error())
	case errors.Is(err, ErrTriggerTargetRequired):
		response.Error(w, http.StatusBadRequest, "trigger_target_required", err.Error())
	case errors.Is(err, ErrTriggerOpInvalid):
		response.Error(w, http.StatusBadRequest, "trigger_operator_invalid", err.Error())
	case errors.Is(err, ErrScheduleSpecInvalid):
		response.Error(w, http.StatusBadRequest, "schedule_spec_invalid", err.Error())
	case errors.Is(err, ErrScheduleMultipleInAnd):
		response.Error(w, http.StatusBadRequest, "schedule_multiple_in_and", err.Error())
	case errors.Is(err, ErrScheduleOnceInPast):
		response.Error(w, http.StatusBadRequest, "schedule_once_in_past", err.Error())
	case errors.Is(err, ErrScheduleNotAllowedInWait):
		response.Error(w, http.StatusBadRequest, "schedule_not_allowed_in_wait", err.Error())
	case errors.Is(err, ErrTimeRangeInvalid):
		response.Error(w, http.StatusBadRequest, "time_range_invalid", err.Error())
	case errors.Is(err, ErrConditionTargetRequired):
		response.Error(w, http.StatusBadRequest, "condition_target_required", err.Error())
	case errors.Is(err, ErrConditionOpInvalid):
		response.Error(w, http.StatusBadRequest, "condition_operator_invalid", err.Error())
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
	default:
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}
