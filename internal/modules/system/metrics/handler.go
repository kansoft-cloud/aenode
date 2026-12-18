package metrics

import (
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

// Handler phục vụ các REST API liên quan đến chỉ số hệ thống.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// GetMetrics trả về snapshot chỉ số hệ thống và sức khoẻ mới nhất.
func (h *Handler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	snap := h.svc.GetSnapshot()
	response.Success(w, http.StatusOK, snap)
}
