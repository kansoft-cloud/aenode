package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) ListBoardProfiles(w http.ResponseWriter, r *http.Request) {
	profiles, err := h.svc.ListBoardProfiles()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, profiles)
}

func (h *Handler) GetConfig(w http.ResponseWriter, r *http.Request) {
	controllerID := chi.URLParam(r, "id")
	if controllerID == "" {
		controllerID = chi.URLParam(r, "controllerId")
	}

	cfg, err := h.svc.GetConfig(r.Context(), controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		if errors.Is(err, ErrConfigNotFound) {
			response.Success(w, http.StatusOK, nil)
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, cfg)
}

func (h *Handler) SaveConfig(w http.ResponseWriter, r *http.Request) {
	controllerID := chi.URLParam(r, "id")
	if controllerID == "" {
		controllerID = chi.URLParam(r, "controllerId")
	}

	var input SaveControllerConfigInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	cfg, err := h.svc.SaveConfig(r.Context(), controllerID, input)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		if errors.Is(err, ErrBoardRequired) {
			response.Error(w, http.StatusBadRequest, "board_profile_required", "board profile is required")
			return
		}
		if errors.Is(err, ErrConfigEmpty) {
			response.Error(w, http.StatusBadRequest, "config_json_required", "config json is required")
			return
		}
		if errors.Is(err, ErrInvalidConfig) {
			response.Error(w, http.StatusBadRequest, "invalid_config", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, cfg)
}

func (h *Handler) ApplyConfig(w http.ResponseWriter, r *http.Request) {
	controllerID := chi.URLParam(r, "id")
	if controllerID == "" {
		controllerID = chi.URLParam(r, "controllerId")
	}

	cfg, err := h.svc.ApplyConfig(r.Context(), controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		if errors.Is(err, ErrControllerOffline) {
			response.Error(w, http.StatusConflict, "controller_offline", "controller is offline")
			return
		}
		if errors.Is(err, ErrConfigNotFound) {
			response.Error(w, http.StatusNotFound, "config_not_found", "controller config not found")
			return
		}
		response.Error(w, http.StatusBadGateway, "apply_failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, cfg)
}
