package backup

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type RequestAuditRecorder interface {
	RecordFromRequest(r *http.Request, params auditlog.RecordParams) error
}

type Handler struct {
	svc           *Service
	worker        *Worker
	auditRecorder RequestAuditRecorder
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) SetWorker(w *Worker) {
	h.worker = w
}

func (h *Handler) SetAuditRecorder(r RequestAuditRecorder) {
	h.auditRecorder = r
}

// CloudStatus handles GET /api/v1/system/backup/cloud/status
func (h *Handler) CloudStatus(w http.ResponseWriter, r *http.Request) {
	if h.worker == nil {
		response.Error(w, http.StatusServiceUnavailable, "backup_worker_unavailable", "Dịch vụ sao lưu đám mây chưa sẵn sàng.")
		return
	}
	refresh := strings.EqualFold(r.URL.Query().Get("refresh"), "true") || r.URL.Query().Get("refresh") == "1"
	status := h.worker.GetCloudStatus(r.Context(), refresh)
	response.Success(w, http.StatusOK, status)
}

// UpdateCloudSettings handles PUT /api/v1/system/backup/cloud/settings
func (h *Handler) UpdateCloudSettings(w http.ResponseWriter, r *http.Request) {
	if h.worker == nil {
		response.Error(w, http.StatusServiceUnavailable, "backup_worker_unavailable", "Dịch vụ sao lưu đám mây chưa sẵn sàng.")
		return
	}
	var req UpdateCloudSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request_body", "Dữ liệu cài đặt không hợp lệ.")
		return
	}
	if err := h.worker.SetAutoEnabled(req.AutoEnabled); err != nil {
		response.Error(w, http.StatusInternalServerError, "backup_settings_update_failed", "Không thể lưu cài đặt sao lưu: "+err.Error())
		return
	}
	status := h.worker.GetCloudStatus(r.Context(), false)
	response.Success(w, http.StatusOK, status)
}

// CloudPush handles POST /api/v1/system/backup/cloud/push
func (h *Handler) CloudPush(w http.ResponseWriter, r *http.Request) {
	if h.worker == nil {
		response.Error(w, http.StatusServiceUnavailable, "backup_worker_unavailable", "Dịch vụ sao lưu đám mây chưa sẵn sàng.")
		return
	}

	res, err := h.worker.PushManual(r.Context())
	if err != nil {
		httpStatus, errCode, errMsg, retryAfter := mapCloudPushError(err)
		if retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		}
		h.recordManualAudit(r, "failure", errCode, errMsg, map[string]any{
			"retry_after_sec": retryAfter,
		})
		response.Error(w, httpStatus, errCode, errMsg)
		return
	}

	h.recordManualAudit(r, "success", "", "", map[string]any{
		"file_name":    res.FileName,
		"size_bytes":   res.SizeBytes,
		"deduplicated": res.Deduplicated,
	})
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) recordManualAudit(r *http.Request, status, errCode, reason string, metadata map[string]any) {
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
		Action:       "cloud_backup_manual",
		ResourceType: "system",
		Status:       status,
		ErrorCode:    errCodePtr,
		Reason:       reasonPtr,
		Metadata:     metadata,
	})
}

func mapCloudPushError(err error) (status int, code, msg string, retryAfter int) {
	var cbErr *CloudBackupError
	if errors.As(err, &cbErr) {
		retryAfter = cbErr.RetryAfterSec
		switch {
		case errors.Is(cbErr.Err, ErrBackupSizeExceeded):
			return http.StatusRequestEntityTooLarge, "backup_size_exceeded", cbErr.Error(), 0
		case errors.Is(cbErr.Err, ErrBackupCooldown):
			return http.StatusTooManyRequests, "backup_cooldown_active", cbErr.Error(), retryAfter
		case errors.Is(cbErr.Err, ErrBackupTooManyUploads):
			return http.StatusTooManyRequests, "backup_too_many_uploads", cbErr.Error(), retryAfter
		case errors.Is(cbErr.Err, ErrBackupNotAllowed):
			return http.StatusForbidden, "backup_not_allowed", cbErr.Error(), 0
		case errors.Is(cbErr.Err, ErrCloudUnreachable):
			return http.StatusBadGateway, "backup_cloud_unreachable", cbErr.Error(), 0
		}
	}

	switch {
	case errors.Is(err, ErrCloudNotLinked):
		return http.StatusBadRequest, "backup_cloud_not_linked", "Node chưa ghép nối với Cloud.", 0
	case errors.Is(err, ErrUploadInProgress):
		return http.StatusConflict, "backup_upload_in_progress", "Đang có tiến trình sao lưu lên Cloud khác đang chạy.", 0
	case errors.Is(err, ErrBackupNotAllowed):
		return http.StatusForbidden, "backup_not_allowed", "Gói dịch vụ Cloud hiện tại không hỗ trợ sao lưu.", 0
	default:
		return http.StatusInternalServerError, "backup_push_failed", "Sao lưu lên Cloud thất bại: " + err.Error(), 0
	}
}

// Export handles GET /api/v1/system/backup/export
// Streams the compressed .db.gz archive directly.
func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	meta, file, cleanup, err := h.svc.CreateSnapshotArchive(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "backup_export_failed", "Lỗi tạo bản sao lưu dữ liệu: "+err.Error())
		return
	}
	defer cleanup()

	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, meta.FileName))
	w.Header().Set("Content-Length", strconv.FormatInt(meta.CompressedSizeBytes, 10))
	w.Header().Set("X-Backup-Filename", meta.FileName)
	w.Header().Set("X-Backup-SHA256", meta.SHA256)
	w.Header().Set("X-Backup-Raw-Size", strconv.FormatInt(meta.SizeBytes, 10))
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, file)
}

// Import handles POST /api/v1/system/backup/import
// Restores the SQLite database from an uploaded .db.gz archive and restarts node.
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	var reader io.Reader

	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(100 << 20); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid_multipart_form", "Lỗi đọc form dữ liệu: "+err.Error())
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			file, _, err = r.FormFile("backup")
		}
		if err != nil {
			response.Error(w, http.StatusBadRequest, "file_required", "Tệp sao lưu .db.gz không được để trống (field 'file' hoặc 'backup')")
			return
		}
		defer file.Close()
		reader = file
	} else {
		reader = r.Body
	}

	if err := h.svc.StageRestoreFromArchive(r.Context(), reader); err != nil {
		if errors.Is(err, ErrRestoreInProgress) {
			response.Error(w, http.StatusConflict, "backup_restore_in_progress", "Đang có tiến trình khôi phục dữ liệu khác.")
			return
		}
		response.Error(w, http.StatusBadRequest, "backup_restore_failed", "Khôi phục CSDL thất bại: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{
		"message": "Khôi phục cơ sở dữ liệu thành công. Node đang khởi động lại...",
	})
	_ = http.NewResponseController(w).Flush()
	h.svc.ScheduleRestart()
}
