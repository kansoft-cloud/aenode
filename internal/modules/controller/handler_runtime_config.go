package controller

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) SyncRuntimeConfig(w http.ResponseWriter, r *http.Request) {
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

	var req RuntimeSyncRequest
	if r.Body != nil && r.ContentLength > 0 {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	remoteIP := extractRemoteIP(r)

	res, err := h.svc.SyncRuntimeConfig(r.Context(), controllerID, req, remoteIP)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrControllerNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) GetRuntimeConfigCurrent(w http.ResponseWriter, r *http.Request) {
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

	res, err := h.svc.GetRuntimeConfigCurrent(r.Context(), controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrControllerNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		if errors.Is(err, ErrConfigNotFound) {
			response.Error(w, http.StatusNotFound, "config_not_found", "controller config not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) ReportRuntimeConfigApplyResult(w http.ResponseWriter, r *http.Request) {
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

	var req RuntimeApplyResultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	if err := h.svc.ReportRuntimeConfigApplyResult(r.Context(), controllerID, req); err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrControllerNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		response.Error(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"success": true})
}

func extractRemoteIP(r *http.Request) net.IP {
	if r == nil {
		return nil
	}
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			if ip := net.ParseIP(strings.TrimSpace(parts[0])); ip != nil {
				return ip
			}
		}
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		if ip := net.ParseIP(realIP); ip != nil {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return net.ParseIP(host)
	}
	return net.ParseIP(r.RemoteAddr)
}
