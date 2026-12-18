package activitylog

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

	sourceType := strings.TrimSpace(r.URL.Query().Get("source_type"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))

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
		SourceType: sourceType,
		Status:     status,
		Search:     search,
		FromDate:   fromDate,
		ToDate:     toDate,
		Cursor:     cursor,
		Limit:      limit,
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
			response.Error(w, http.StatusNotFound, "activity_log_not_found", "activity log not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.Success(w, http.StatusOK, log)
}
