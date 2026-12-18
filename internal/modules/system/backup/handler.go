package backup

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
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

