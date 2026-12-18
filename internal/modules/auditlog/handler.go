package auditlog

import (
	"errors"
	"net/http"
	"strings"
	"time"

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
	r.Get("/{id}", h.Get)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)

	resourceType := strings.TrimSpace(r.URL.Query().Get("resource_type"))
	action := strings.TrimSpace(r.URL.Query().Get("action"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	actorID := strings.TrimSpace(r.URL.Query().Get("actor_id"))

	var fromDate *time.Time
	if fromStr := strings.TrimSpace(r.URL.Query().Get("from_date")); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			fromDate = &t
		}
	}

	var toDate *time.Time
	if toStr := strings.TrimSpace(r.URL.Query().Get("to_date")); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			toDate = &t
		}
	}

	filter := ListFilter{
		ResourceType: resourceType,
		Action:       action,
		Status:       status,
		ActorID:      actorID,
		FromDate:     fromDate,
		ToDate:       toDate,
		Cursor:       cursor,
		Limit:        limit,
	}

	logs, meta, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.CursorSuccess(w, http.StatusOK, logs, meta)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	log, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "audit_log_not_found", "audit log not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, log)
}
