package zone

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// --- Zone Types ---

func (h *Handler) ListZoneTypes(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")

	list, meta, err := h.svc.ListZoneTypes(r.Context(), cursor, limit, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

func (h *Handler) UpdateZoneTypeOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateZoneTypeOrder(r.Context(), body.IDs); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_order_ids", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) GetZoneType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	zt, err := h.svc.GetZoneTypeByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "zone_type_not_found", "zone type not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, zt)
}

func (h *Handler) CreateZoneType(w http.ResponseWriter, r *http.Request) {
	var input CreateZoneTypeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	zt, err := h.svc.CreateZoneType(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "zone_type_name_required", err.Error())
			return
		}
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "zone_type_exists", "zone type with this name already exists")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, zt)
}

func (h *Handler) UpdateZoneType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input UpdateZoneTypeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	zt, err := h.svc.UpdateZoneType(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "zone_type_not_found", "zone type not found")
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "zone_type_name_required", err.Error())
			return
		}
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "zone_type_exists", "zone type with this name already exists")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, zt)
}

func (h *Handler) DeleteZoneType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.svc.DeleteZoneType(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "zone_type_not_found", "zone type not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"id": id})
}

// --- Zones ---

func (h *Handler) ListZones(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")
	typeID := r.URL.Query().Get("type_id")
	parentID := r.URL.Query().Get("parent_id")

	list, meta, err := h.svc.ListZones(r.Context(), cursor, limit, search, typeID, parentID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

type ZoneOption struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Parent *ZoneRelatedRef `json:"parent,omitempty"`
}

func (h *Handler) ListOptions(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")

	list, meta, err := h.svc.ListZones(r.Context(), cursor, limit, search, "", "")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	opts := make([]ZoneOption, 0, len(list))
	for _, z := range list {
		opts = append(opts, ZoneOption{ID: z.ID, Name: z.Name, Parent: z.Parent})
	}
	response.CursorSuccess(w, http.StatusOK, opts, meta)
}

func (h *Handler) ListZoneOrder(w http.ResponseWriter, r *http.Request) {
	parentID := r.URL.Query().Get("parent_id")
	list, err := h.svc.ListZoneOrder(r.Context(), parentID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, list)
}

func (h *Handler) UpdateZoneOrder(w http.ResponseWriter, r *http.Request) {
	var input UpdateZoneOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateZoneOrder(r.Context(), input.Items); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_zone_order", err.Error())
			return
		}
		if errors.Is(err, ErrCycleDetected) {
			response.Error(w, http.StatusBadRequest, "cycle_detected", "cannot set parent to self or descendant")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"updated": true})
}

func (h *Handler) ListAvailableParents(w http.ResponseWriter, r *http.Request) {
	excludeID := r.URL.Query().Get("id")
	if excludeID == "" {
		excludeID = r.URL.Query().Get("exclude_id")
	}
	search := r.URL.Query().Get("search")
	cursor, limit := response.ParseCursorParams(r)

	list, meta, err := h.svc.ListAvailableParents(r.Context(), excludeID, search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

func (h *Handler) GetZone(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	z, err := h.svc.GetZoneByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "zone_not_found", "zone not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, z)
}

func (h *Handler) CreateZone(w http.ResponseWriter, r *http.Request) {
	var input CreateZoneInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	z, err := h.svc.CreateZone(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "zone_name_required", err.Error())
			return
		}
		if errors.Is(err, ErrTypeNotFound) {
			response.Error(w, http.StatusBadRequest, "zone_type_not_found", "referenced zone type not found")
			return
		}
		if errors.Is(err, ErrParentNotFound) {
			response.Error(w, http.StatusBadRequest, "parent_zone_not_found", "referenced parent zone not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, z)
}

func (h *Handler) UpdateZone(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input UpdateZoneInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	z, err := h.svc.UpdateZone(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "zone_not_found", "zone not found")
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "zone_name_required", err.Error())
			return
		}
		if errors.Is(err, ErrCycleDetected) {
			response.Error(w, http.StatusBadRequest, "cycle_detected", "cannot set parent to self or descendant")
			return
		}
		if errors.Is(err, ErrTypeNotFound) {
			response.Error(w, http.StatusBadRequest, "zone_type_not_found", "referenced zone type not found")
			return
		}
		if errors.Is(err, ErrParentNotFound) {
			response.Error(w, http.StatusBadRequest, "parent_zone_not_found", "referenced parent zone not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, z)
}

func (h *Handler) DeleteZone(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.svc.DeleteZone(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "zone_not_found", "zone not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"id": id})
}
