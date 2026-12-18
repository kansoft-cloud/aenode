package device

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// --- Device Types ---

func (h *Handler) ListDeviceTypes(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")

	list, meta, err := h.svc.ListDeviceTypes(r.Context(), cursor, limit, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

func (h *Handler) UpdateDeviceTypeOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateDeviceTypeOrder(r.Context(), body.IDs); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_order_ids", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) GetDeviceType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	dt, err := h.svc.GetDeviceTypeByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_type_not_found", "device type not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, dt)
}

func (h *Handler) CreateDeviceType(w http.ResponseWriter, r *http.Request) {
	var input CreateDeviceTypeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	dt, err := h.svc.CreateDeviceType(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "device_type_conflict", "device type name already exists")
			return
		}
		if errors.Is(err, ErrDeviceTypeNameRequired) {
			response.Error(w, http.StatusBadRequest, "device_type_name_required", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, dt)
}

func (h *Handler) UpdateDeviceType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input UpdateDeviceTypeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	dt, err := h.svc.UpdateDeviceType(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_type_not_found", "device type not found")
			return
		}
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "device_type_conflict", "device type name already exists")
			return
		}
		if errors.Is(err, ErrDeviceTypeNameRequired) {
			response.Error(w, http.StatusBadRequest, "device_type_name_required", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, dt)
}

func (h *Handler) DeleteDeviceType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.DeleteDeviceType(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_type_not_found", "device type not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"id": id})
}

// --- Devices ---

func (h *Handler) ListDevices(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")
	typeID := r.URL.Query().Get("type_id")
	zoneID := r.URL.Query().Get("zone_id")

	list, meta, err := h.svc.ListDevices(r.Context(), cursor, limit, search, typeID, zoneID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

func (h *Handler) ListDeviceOrder(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListDeviceOrder(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, list)
}

func (h *Handler) UpdateDeviceOrder(w http.ResponseWriter, r *http.Request) {
	var input UpdateDeviceOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateDeviceOrder(r.Context(), input.DeviceIDs); err != nil {
		if errors.Is(err, ErrInvalidDeviceOrder) {
			response.Error(w, http.StatusBadRequest, "invalid_device_order", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]int{"updated": len(input.DeviceIDs)})
}

func (h *Handler) GetDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	d, err := h.svc.GetDeviceByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, d)
}

func (h *Handler) CreateDevice(w http.ResponseWriter, r *http.Request) {
	var input CreateDeviceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	d, err := h.svc.CreateDevice(r.Context(), input)
	if err != nil {
		if !handleDeviceValidationError(w, err) {
			response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	response.Success(w, http.StatusCreated, d)
}

func (h *Handler) UpdateDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input UpdateDeviceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	d, err := h.svc.UpdateDevice(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		if !handleDeviceValidationError(w, err) {
			response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, d)
}

func (h *Handler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.DeleteDevice(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		if errors.Is(err, ErrDeviceInUse) {
			response.Error(w, http.StatusConflict, "device_in_use", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"id": id})
}

func (h *Handler) AttachIOPoints(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input AttachIOPointsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	if err := h.svc.AttachIOPoints(r.Context(), id, input.IOPointIDs); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]any{"device_id": id, "attached": input.IOPointIDs})
}

func (h *Handler) DetachIOPoint(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pointID := chi.URLParam(r, "point_id")

	if err := h.svc.DetachIOPoint(r.Context(), id, pointID); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		if errors.Is(err, ErrDevicePointInUse) {
			response.Error(w, http.StatusConflict, "device_point_in_use", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"device_id": id, "detached_point_id": pointID})
}

func (h *Handler) ListDeviceIOPoints(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	accessMode := r.URL.Query().Get("access_mode")
	points, err := h.svc.ListDeviceIOPoints(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if accessMode != "" {
		modes := strings.Split(accessMode, ",")
		modeMap := make(map[string]bool, len(modes))
		for _, m := range modes {
			modeMap[strings.TrimSpace(m)] = true
		}
		filtered := make([]*iopoint.IOPoint, 0, len(points))
		for _, p := range points {
			if modeMap[p.AccessMode] {
				filtered = append(filtered, p)
			}
		}
		points = filtered
	}
	response.CursorSuccess(w, http.StatusOK, points, response.CursorMeta{Limit: len(points), HasMore: false})
}

type AvailableIOPointOption struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Code       string                 `json:"code"`
	Role       string                 `json:"role"`
	DataType   string                 `json:"data_type"`
	AccessMode string                 `json:"access_mode"`
	Unit       *string                `json:"unit,omitempty"`
	Controller *iopoint.ControllerRef `json:"controller,omitempty"`
}

func (h *Handler) ListAvailableIOPoints(w http.ResponseWriter, r *http.Request) {
	controllerID := r.URL.Query().Get("controller_id")
	role := r.URL.Query().Get("role")
	search := r.URL.Query().Get("search")
	cursor, limit := response.ParseCursorParams(r)

	points, meta, err := h.svc.ListAvailableIOPoints(r.Context(), controllerID, role, search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	opts := make([]AvailableIOPointOption, 0, len(points))
	for _, p := range points {
		opts = append(opts, AvailableIOPointOption{
			ID:         p.ID,
			Name:       p.Name,
			Code:       p.Code,
			Role:       p.Role,
			DataType:   p.DataType,
			AccessMode: p.AccessMode,
			Unit:       p.Unit,
			Controller: p.Controller,
		})
	}
	response.CursorSuccess(w, http.StatusOK, opts, meta)
}

func (h *Handler) ListAutomationOptions(w http.ResponseWriter, r *http.Request) {
	purpose := r.URL.Query().Get("purpose")
	search := r.URL.Query().Get("search")
	cursor, limit := response.ParseCursorParams(r)

	opts, meta, err := h.svc.ListAutomationOptions(r.Context(), purpose, search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, opts, meta)
}

func (h *Handler) GetAutomationOption(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	purpose := r.URL.Query().Get("purpose")

	opt, err := h.svc.GetAutomationOption(r.Context(), id, purpose)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "device_not_found", "device not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, opt)
}

func handleDeviceValidationError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, ErrDeviceNameRequired):
		response.Error(w, http.StatusBadRequest, "device_name_required", err.Error())
	case errors.Is(err, ErrZoneNotFound):
		response.Error(w, http.StatusBadRequest, "zone_not_found", err.Error())
	case errors.Is(err, ErrDeviceTypeNotFound):
		response.Error(w, http.StatusBadRequest, "device_type_not_found", err.Error())
	case errors.Is(err, ErrInvalidCommandPoint):
		response.Error(w, http.StatusBadRequest, "invalid_command_point", err.Error())
	case errors.Is(err, ErrInvalidFeedbackPoint):
		response.Error(w, http.StatusBadRequest, "invalid_feedback_point", err.Error())
	case errors.Is(err, ErrDevicePointInUse):
		response.Error(w, http.StatusConflict, "device_point_in_use", err.Error())
	default:
		return false
	}
	return true
}
