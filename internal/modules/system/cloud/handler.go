package cloud

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.svc.GetConfig(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", "Lỗi đọc cấu hình Cloud: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, cfg)
}

func (h *Handler) SaveConfig(w http.ResponseWriter, r *http.Request) {
	var req SaveConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Dữ liệu yêu cầu không hợp lệ")
		return
	}

	cfg, err := h.svc.SaveConfig(r.Context(), req)
	if err != nil {
		if errors.Is(err, ErrAlreadyConnected) {
			response.Error(w, http.StatusConflict, "cloud_already_connected", "Đang kết nối Cloud, vui lòng ngắt kết nối trước khi thay đổi")
			return
		}
		if errors.Is(err, ErrInvalidCloudURL) {
			response.Error(w, http.StatusBadRequest, "invalid_cloud_url", "Địa chỉ máy chủ Cloud không hợp lệ")
			return
		}
		if errors.Is(err, ErrInvalidNodeToken) {
			response.Error(w, http.StatusBadRequest, "invalid_node_token", "Mã Token không hợp lệ (phải bắt đầu bằng ae-)")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", "Lỗi lưu cấu hình Cloud: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, cfg)
}

func (h *Handler) UnlinkConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.svc.UnlinkConfig(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", "Lỗi hủy liên kết Cloud: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, cfg)
}
