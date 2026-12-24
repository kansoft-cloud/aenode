package overview

import (
	"context"
	"errors"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

// Handler phục vụ các yêu cầu HTTP liên quan đến màn hình Tổng quan.
type Handler struct {
	svc *Service
}

// NewHandler tạo mới Overview Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// GetOverview trả về toàn bộ dữ liệu tổng quan cho ứng dụng.
func (h *Handler) GetOverview(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetOverview(r.Context())
	if err != nil {
		if errors.Is(err, context.Canceled) {
			w.WriteHeader(499)
			return
		}
		response.Error(w, http.StatusInternalServerError, "overview_query_failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, data)
}
