package iopoint

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func getControllerID(r *http.Request) string {
	if id := chi.URLParam(r, "controllerId"); id != "" {
		return id
	}
	return chi.URLParam(r, "id")
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	cursor, limit := response.ParseCursorParams(r)

	points, meta, err := h.svc.List(r.Context(), search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, points, meta)
}

type IOPointOption struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Code       string  `json:"code"`
	Role       string  `json:"role"`
	DataType   string  `json:"data_type"`
	AccessMode string  `json:"access_mode"`
	Unit       *string `json:"unit,omitempty"`
	Config     string  `json:"config,omitempty"`
}

func toIOPointOption(p *IOPoint) IOPointOption {
	return IOPointOption{
		ID:         p.ID,
		Name:       p.Name,
		Code:       p.Code,
		Role:       p.Role,
		DataType:   p.DataType,
		AccessMode: p.AccessMode,
		Unit:       p.Unit,
		Config:     p.Config,
	}
}

func (h *Handler) ListOptions(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	accessMode := strings.TrimSpace(r.URL.Query().Get("access_mode"))
	cursor, limit := response.ParseCursorParams(r)

	points, meta, err := h.svc.List(r.Context(), search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	opts := make([]IOPointOption, 0, len(points))
	for _, p := range points {
		if accessMode != "" && p.AccessMode != accessMode {
			continue
		}
		opts = append(opts, toIOPointOption(p))
	}
	response.CursorSuccess(w, http.StatusOK, opts, meta)
}

func (h *Handler) GetOption(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	point, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "io_point_not_found", "io point not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, toIOPointOption(point))
}

func (h *Handler) ListByController(w http.ResponseWriter, r *http.Request) {
	controllerID := getControllerID(r)
	role := r.URL.Query().Get("role")
	search := r.URL.Query().Get("q")
	unassigned := r.URL.Query().Get("unassigned") == "true"
	cursor, limit := response.ParseCursorParams(r)

	points, meta, err := h.svc.ListByController(r.Context(), controllerID, role, search, unassigned, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, points, meta)
}

func (h *Handler) ListOptionsByController(w http.ResponseWriter, r *http.Request) {
	controllerID := getControllerID(r)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search == "" {
		search = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	cursor, limit := response.ParseCursorParams(r)

	options, meta, err := h.svc.ListOptionsByController(r.Context(), controllerID, search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, options, meta)
}

func (h *Handler) ListOrderByController(w http.ResponseWriter, r *http.Request) {
	controllerID := getControllerID(r)
	list, err := h.svc.ListOrderByController(r.Context(), controllerID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, list)
}

func (h *Handler) UpdateOrderByController(w http.ResponseWriter, r *http.Request) {
	controllerID := getControllerID(r)
	var input UpdateIOPointOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateOrderByController(r.Context(), controllerID, input.IOPointIDs); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_io_point_order", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]int{"updated": len(input.IOPointIDs)})
}

func (h *Handler) GetNextCode(w http.ResponseWriter, r *http.Request) {
	controllerID := getControllerID(r)
	code, err := h.svc.GetNextCode(r.Context(), controllerID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"code": code})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	controllerID := getControllerID(r)

	var input CreateIOPointInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if controllerID != "" {
		input.ControllerID = controllerID
	}

	point, err := h.svc.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "io_point_conflict", "code already exists on controller")
			return
		}
		if handleIOPointValidationError(w, err) {
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, point)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	point, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "io_point_not_found", "io point not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, point)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input UpdateIOPointInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	point, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "io_point_not_found", "io point not found")
			return
		}
		if handleIOPointValidationError(w, err) {
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, point)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "io_point_not_found", "io point not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"id": id})
}

func (h *Handler) Write(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input WritePointInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	if err := h.svc.Write(r.Context(), id, input.Value); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "io_point_not_found", "io point not found")
			return
		}
		if errors.Is(err, ErrNotWritable) {
			response.Error(w, http.StatusBadRequest, "not_writable", "point is read-only")
			return
		}
		if errors.Is(err, ErrControllerDisabled) {
			response.Error(w, http.StatusConflict, "controller_disabled", "controller is disabled")
			return
		}
		if errors.Is(err, ErrControllerOffline) {
			response.Error(w, http.StatusBadGateway, "controller_offline", "controller is offline")
			return
		}
		if errors.Is(err, ErrCommandInFlight) {
			response.Error(w, http.StatusConflict, "command_in_flight", "command for this point is currently in flight")
			return
		}
		if strings.Contains(err.Error(), "(hardware_not_found)") {
			response.Error(w, http.StatusUnprocessableEntity, "hardware_not_found", "hardware not available (not in test mode)")
			return
		}
		if strings.Contains(err.Error(), "(hardware_fault)") {
			response.Error(w, http.StatusBadGateway, "hardware_fault", "hardware actuation failed")
			return
		}
		if strings.Contains(err.Error(), "(point_write_rejected)") {
			response.Error(w, http.StatusUnprocessableEntity, "point_write_rejected", "controller rejected point write")
			return
		}
		if strings.Contains(err.Error(), "(unsupported_type)") {
			response.Error(w, http.StatusUnprocessableEntity, "unsupported_type", "controller does not support this command type")
			return
		}
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "timed out") {
			response.Error(w, http.StatusGatewayTimeout, "write_timeout", "command timed out")
			return
		}
		response.Error(w, http.StatusInternalServerError, "write_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]any{
		"id":    id,
		"value": input.Value,
	})
}

func (h *Handler) Simulate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input WritePointInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	if err := h.svc.SimulateValue(r.Context(), id, input.Value); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "io_point_not_found", "io point not found")
		case errors.Is(err, ErrSimulationNotEnabled):
			response.Error(w, http.StatusBadRequest, "controller_simulation_disabled", "controller simulation mode is not enabled")
		case errors.Is(err, ErrControllerDisabled):
			response.Error(w, http.StatusConflict, "controller_disabled", "controller is disabled")
		case errors.Is(err, ErrControllerOffline):
			response.Error(w, http.StatusConflict, "controller_offline", "controller is offline")
		default:
			response.Error(w, http.StatusInternalServerError, "simulate_error", err.Error())
		}
		return
	}

	response.Success(w, http.StatusOK, map[string]any{
		"ok":    true,
		"id":    id,
		"value": input.Value,
	})
}

func handleIOPointValidationError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, ErrPointNameRequired):
		response.Error(w, http.StatusBadRequest, "io_point_name_required", err.Error())
	case errors.Is(err, ErrInvalidRole):
		response.Error(w, http.StatusBadRequest, "invalid_io_role", err.Error())
	case errors.Is(err, ErrInvalidAccessMode):
		response.Error(w, http.StatusBadRequest, "invalid_access_mode", err.Error())
	case errors.Is(err, ErrInvalidDataType):
		response.Error(w, http.StatusBadRequest, "invalid_data_type", err.Error())
	case errors.Is(err, ErrInvalidConfig):
		response.Error(w, http.StatusBadRequest, "invalid_io_config", err.Error())
	default:
		return false
	}
	return true
}
