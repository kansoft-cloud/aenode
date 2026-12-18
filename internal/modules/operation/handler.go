package operation

import (
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListOperations(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone_id")
	search := r.URL.Query().Get("search")
	cursor, limit := response.ParseCursorParams(r)

	list, meta, err := h.svc.ListOperations(r.Context(), zoneID, search, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}
