package update

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type RequestAuditRecorder interface {
	RecordFromRequest(r *http.Request, params auditlog.RecordParams) error
}

type Handler struct {
	svc           *Service
	auditRecorder RequestAuditRecorder
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) SetAuditRecorder(r RequestAuditRecorder) {
	h.auditRecorder = r
}

// GetStatus handles GET /api/v1/system/update/status
func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, h.svc.GetStatus())
}

// Check handles POST /api/v1/system/update/check
func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Check(r.Context())
	if err != nil {
		response.Error(w, http.StatusBadGateway, "update_check_failed", "Kiểm tra cập nhật thất bại: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, res)
}

// Apply handles POST /api/v1/system/update/apply
func (h *Handler) Apply(w http.ResponseWriter, r *http.Request) {
	var req ApplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		response.Error(w, http.StatusBadRequest, "invalid_request_body", "Dữ liệu yêu cầu không hợp lệ.")
		return
	}

	progress, err := h.svc.Apply(r.Context(), req.Force)
	if err != nil {
		switch {
		case errors.Is(err, ErrUpdateInProgress):
			h.recordAudit(r, "failure", "update_in_progress", err.Error(), nil)
			response.Error(w, http.StatusConflict, "update_in_progress", "Đang có tiến trình cập nhật khác đang chạy.")
		case errors.Is(err, ErrAlreadyUpToDate):
			response.Error(w, http.StatusBadRequest, "already_up_to_date", "Node đã ở phiên bản mới nhất.")
		default:
			h.recordAudit(r, "failure", "update_apply_failed", err.Error(), nil)
			response.Error(w, http.StatusBadGateway, "update_apply_failed", "Không thể bắt đầu cập nhật: "+err.Error())
		}
		return
	}

	h.recordAudit(r, "success", "", "", map[string]any{
		"target_version": progress.TargetVersion,
		"force":          req.Force,
	})
	response.Success(w, http.StatusAccepted, progress)
}

func (h *Handler) recordAudit(r *http.Request, status, errCode, reason string, metadata map[string]any) {
	if h.auditRecorder == nil {
		return
	}
	var errCodePtr, reasonPtr *string
	if errCode != "" {
		errCodePtr = &errCode
	}
	if reason != "" {
		reasonPtr = &reason
	}
	_ = h.auditRecorder.RecordFromRequest(r, auditlog.RecordParams{
		Action:       "system_update_apply",
		ResourceType: "system",
		Status:       status,
		ErrorCode:    errCodePtr,
		Reason:       reasonPtr,
		Metadata:     metadata,
	})
}
