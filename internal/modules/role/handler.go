package role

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

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.Get)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")
	roles, meta, err := h.svc.List(r.Context(), cursor, limit, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, roles, meta)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rObj, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "role_not_found", "role not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, rObj)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input CreateRoleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	created, err := h.svc.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "role_exists", "role name already exists")
			return
		}
		if errors.Is(err, ErrInvalidRoleName) {
			response.Error(w, http.StatusBadRequest, "invalid_role_name", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.Success(w, http.StatusCreated, created)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input UpdateRoleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	updated, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "role_not_found", "role not found")
			return
		}
		if errors.Is(err, ErrSystemRoleProtected) {
			response.Error(w, http.StatusForbidden, "system_role_protected", "cannot modify system role")
			return
		}
		if errors.Is(err, ErrConflict) {
			response.Error(w, http.StatusConflict, "role_exists", "role name already exists")
			return
		}
		if errors.Is(err, ErrInvalidRoleName) {
			response.Error(w, http.StatusBadRequest, "invalid_role_name", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "role_not_found", "role not found")
			return
		}
		if errors.Is(err, ErrSystemRoleProtected) {
			response.Error(w, http.StatusForbidden, "system_role_protected", "cannot delete system role")
			return
		}
		if errors.Is(err, ErrRoleInUse) {
			response.Error(w, http.StatusBadRequest, "role_in_use", "cannot delete role assigned to users")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "role deleted"})
}
