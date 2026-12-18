package controller

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) UploadFirmware(w http.ResponseWriter, r *http.Request) {
	controllerID := chi.URLParam(r, "id")
	if controllerID == "" {
		controllerID = chi.URLParam(r, "controllerId")
	}

	// Allow multipart boundary overhead above MaxFirmwareSize.
	r.Body = http.MaxBytesReader(w, r.Body, MaxFirmwareSize+1024*1024)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(w, http.StatusRequestEntityTooLarge, "firmware_too_large", "firmware binary exceeds 4MB limit")
			return
		}
		response.Error(w, http.StatusBadRequest, "invalid_multipart", "failed to parse firmware upload")
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "missing_file", "firmware file is required")
		return
	}
	defer func() { _ = file.Close() }()

	res, err := h.svc.UploadFirmware(r.Context(), controllerID, file)
	if err != nil {
		switch {
		case errors.Is(err, ErrControllerNotFound):
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
		case errors.Is(err, ErrControllerOffline):
			response.Error(w, http.StatusConflict, "controller_offline", "controller is offline")
		case errors.Is(err, ErrFirmwareUpdateInProgress):
			response.Error(w, http.StatusConflict, "firmware_update_in_progress", "firmware update already in progress")
		case errors.Is(err, ErrFirmwareTooLarge):
			response.Error(w, http.StatusRequestEntityTooLarge, "firmware_too_large", "firmware binary exceeds 4MB limit")
		case errors.Is(err, ErrFirmwareInvalid):
			response.Error(w, http.StatusBadRequest, "invalid_firmware", "invalid ESP32 firmware binary")
		default:
			response.Error(w, http.StatusInternalServerError, "firmware_upload_failed", err.Error())
		}
		return
	}

	response.Success(w, http.StatusOK, res)
}

func (h *Handler) DownloadFirmwareBinary(w http.ResponseWriter, r *http.Request) {
	controllerID := chi.URLParam(r, "id")
	if controllerID == "" {
		controllerID = chi.URLParam(r, "controllerId")
	}

	if ak := middleware.GetAPIKeyFromContext(r.Context()); ak != nil {
		if cid := ak.ControllerID(); cid != "" && cid != controllerID {
			response.Error(w, http.StatusForbidden, "forbidden", "api key cannot access this controller")
			return
		}
	}

	filePath, size, cleanup, err := h.svc.OpenFirmwareBinary(controllerID)
	if err != nil {
		if errors.Is(err, ErrFirmwareNotFound) {
			response.Error(w, http.StatusNotFound, "firmware_not_found", "firmware binary not found or expired")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	f, err := os.Open(filePath)
	if err != nil {
		cleanup(false)
		response.Error(w, http.StatusNotFound, "firmware_not_found", "firmware binary not found")
		return
	}
	defer func() { _ = f.Close() }()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.WriteHeader(http.StatusOK)

	n, copyErr := io.Copy(w, f)
	cleanup(copyErr == nil && n == size)
}
