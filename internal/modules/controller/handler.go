package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc            *Service
	networkMetrics *NetworkMetricsStore
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) SetNetworkMetricsStore(store *NetworkMetricsStore) {
	h.networkMetrics = store
}

// --- Controller Types ---

func (h *Handler) ListControllerTypes(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")

	list, meta, err := h.svc.ListControllerTypes(r.Context(), cursor, limit, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

func (h *Handler) UpdateControllerTypeOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateControllerTypeOrder(r.Context(), body.IDs); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_order_ids", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) GetControllerType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ct, err := h.svc.GetControllerTypeByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrTypeNotFound) {
			response.Error(w, http.StatusNotFound, "controller_type_not_found", "controller type not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, ct)
}

func (h *Handler) CreateControllerType(w http.ResponseWriter, r *http.Request) {
	var input CreateControllerTypeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	ct, err := h.svc.CreateControllerType(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrTypeNameExists) {
			response.Error(w, http.StatusConflict, "controller_type_exists", "controller type with this name already exists")
			return
		}
		if errors.Is(err, ErrTypeNameRequired) {
			response.Error(w, http.StatusBadRequest, "controller_type_name_required", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, ct)
}

func (h *Handler) UpdateControllerType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input UpdateControllerTypeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	ct, err := h.svc.UpdateControllerType(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrTypeNotFound) {
			response.Error(w, http.StatusNotFound, "controller_type_not_found", "controller type not found")
			return
		}
		if errors.Is(err, ErrTypeNameExists) {
			response.Error(w, http.StatusConflict, "controller_type_exists", "controller type with this name already exists")
			return
		}
		if errors.Is(err, ErrTypeNameRequired) {
			response.Error(w, http.StatusBadRequest, "controller_type_name_required", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, ct)
}

func (h *Handler) DeleteControllerType(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.svc.DeleteControllerType(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "controller_type_not_found", "controller type not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"deleted": true})
}

// --- Controllers ---

func (h *Handler) ListControllers(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")
	typeID := r.URL.Query().Get("type_id")
	zoneID := r.URL.Query().Get("zone_id")

	list, meta, err := h.svc.ListControllers(r.Context(), cursor, limit, search, typeID, zoneID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, list, meta)
}

func (h *Handler) ListControllerOrder(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListControllerOrder(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, list)
}

func (h *Handler) UpdateControllerOrder(w http.ResponseWriter, r *http.Request) {
	var input UpdateControllerOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if err := h.svc.UpdateControllerOrder(r.Context(), input.ControllerIDs); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			response.Error(w, http.StatusBadRequest, "invalid_controller_order", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]int{"updated": len(input.ControllerIDs)})
}

func (h *Handler) GetNextCode(w http.ResponseWriter, r *http.Request) {
	code, err := h.svc.GetNextControllerCode(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]string{"code": code})
}

func (h *Handler) GetController(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c, err := h.svc.GetControllerByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrControllerNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, c)
}

func (h *Handler) CreateController(w http.ResponseWriter, r *http.Request) {
	var input CreateControllerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	c, err := h.svc.CreateController(r.Context(), input)
	if err != nil {
		if !handleControllerValidationError(w, err) {
			response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	response.Success(w, http.StatusCreated, c)
}

func (h *Handler) UpdateController(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input UpdateControllerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	c, err := h.svc.UpdateController(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, ErrControllerNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		if !handleControllerValidationError(w, err) {
			response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, c)
}

func (h *Handler) DeleteController(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.svc.DeleteController(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"deleted": true})
}

type DisconnectRequest struct {
	DeleteController bool `json:"delete_controller"`
}

func (h *Handler) DisconnectController(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req DisconnectRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if err := h.svc.DisconnectController(r.Context(), id, req.DeleteController); err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"disconnected": true})
}

// --- Controller Pairings Management ---

func (h *Handler) ListPairings(w http.ResponseWriter, r *http.Request) {
	list := h.svc.ListPendingPairings(r.Context())
	response.CursorSuccess(w, http.StatusOK, list, response.CursorMeta{Limit: len(list), HasMore: false})
}

func (h *Handler) ApprovePairing(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input ApprovePairingInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	ctrl, err := h.svc.ApprovePairing(r.Context(), id, input)
	if err != nil {
		switch {
		case errors.Is(err, ErrPairingNotFound):
			response.Error(w, http.StatusNotFound, "pairing_not_found", "pairing request not found or expired")
		case errors.Is(err, ErrPairingExpired):
			response.Error(w, http.StatusBadRequest, "pairing_expired", err.Error())
		case errors.Is(err, ErrInvalidMode):
			response.Error(w, http.StatusBadRequest, "invalid_pairing_mode", err.Error())
		case errors.Is(err, ErrControllerNotFound):
			response.Error(w, http.StatusNotFound, "controller_not_found", "controller not found")
		case errors.Is(err, ErrControllerIDRequired):
			response.Error(w, http.StatusBadRequest, "controller_id_required", err.Error())
		case handleControllerValidationError(w, err):
		default:
			response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, ctrl)
}

func handleControllerValidationError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, ErrCodeExists):
		response.Error(w, http.StatusConflict, "controller_code_exists", "controller code already exists")
	case errors.Is(err, ErrTypeNotFound):
		response.Error(w, http.StatusBadRequest, "controller_type_not_found", "controller type not found")
	case errors.Is(err, ErrNameRequired):
		response.Error(w, http.StatusBadRequest, "controller_name_required", err.Error())
	case errors.Is(err, ErrCodeInvalid):
		response.Error(w, http.StatusBadRequest, "controller_code_invalid", err.Error())
	case errors.Is(err, ErrZoneNotFound):
		response.Error(w, http.StatusBadRequest, "zone_not_found", err.Error())
	default:
		return false
	}
	return true
}

// --- Public Pairing Endpoints (ESP32) ---

type PublicCreatePairingRequest struct {
	DeviceID        string `json:"device_id"`
	FirmwareVersion string `json:"firmware_version"`
	MACAddress      string `json:"mac_address"`
	HardwareRev     string `json:"hardware_rev"`
}

func (h *Handler) PublicCreatePairing(w http.ResponseWriter, r *http.Request) {
	var req PublicCreatePairingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}
	if strings.TrimSpace(req.DeviceID) == "" {
		response.Error(w, http.StatusBadRequest, "device_id_required", "device_id is required")
		return
	}

	clientIP := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		clientIP = strings.Split(forwarded, ",")[0]
	}

	pairing, err := h.svc.CreatePairingRequest(r.Context(), req.DeviceID, req.MACAddress, req.FirmwareVersion, req.HardwareRev, clientIP)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	response.Success(w, http.StatusCreated, map[string]string{
		"pairing_request_id": pairing.ID,
		"polling_ticket":    pairing.Ticket,
		"ticket":             pairing.Ticket,
		"status":             pairing.Status,
		"expires_at":         pairing.ExpiresAt.Format(time.RFC3339),
	})
}

func (h *Handler) PublicWaitPairing(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ticket := r.Header.Get("X-Pairing-Ticket")
	timeoutMs, _ := strconv.Atoi(r.URL.Query().Get("timeout_ms"))

	res, err := h.svc.WaitPairing(r.Context(), id, ticket, timeoutMs)
	if err != nil {
		if errors.Is(err, ErrPairingNotFound) {
			response.Error(w, http.StatusNotFound, "pairing_not_found", "pairing request not found")
			return
		}
		if errors.Is(err, ErrTicketInvalid) {
			response.Error(w, http.StatusUnauthorized, "invalid_ticket", "invalid ticket")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res)
}

type PublicIssueRequest struct {
	CSRNonce   string `json:"csr_nonce"`
	CSRPEM     string `json:"csr_pem"`
	MACAddress string `json:"mac_address"`
}

func (h *Handler) PublicIssuePairing(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ticket := r.Header.Get("X-Pairing-Ticket")

	var req PublicIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid json body")
		return
	}

	result, err := h.svc.IssuePairingCertificate(r.Context(), id, ticket, req.CSRNonce, req.CSRPEM, req.MACAddress)
	if err != nil {
		if errors.Is(err, ErrPairingNotFound) {
			response.Error(w, http.StatusNotFound, "pairing_not_found", "pairing request not found")
			return
		}
		if errors.Is(err, ErrTicketInvalid) {
			response.Error(w, http.StatusUnauthorized, "invalid_ticket", "invalid ticket")
			return
		}
		response.Error(w, http.StatusBadRequest, "issue_failed", err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]any{
		"controller_id":    result.ControllerID,
		"controller_code":  result.ControllerCode,
		"api_key":          result.APIKey,
		"client_cert_pem":  result.ClientCertPEM,
		"ca_cert_pem":      result.CACertPEM,
		"not_after":        result.NotAfter,
		"server_time_unix": result.ServerTimeUnix,
	})
}

func (h *Handler) PublicActivatePairing(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ticket := r.Header.Get("X-Pairing-Ticket")

	if err := h.svc.ActivatePairing(r.Context(), id, ticket); err != nil {
		if errors.Is(err, ErrPairingNotFound) {
			response.Error(w, http.StatusNotFound, "pairing_not_found", "pairing request not found")
			return
		}
		response.Error(w, http.StatusUnauthorized, "invalid_ticket", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"activated": true})
}

func (h *Handler) PublicCancelPairing(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ticket := r.Header.Get("X-Pairing-Ticket")

	if err := h.svc.CancelPairing(r.Context(), id, ticket); err != nil {
		if errors.Is(err, ErrPairingNotFound) {
			response.Error(w, http.StatusNotFound, "pairing_not_found", "pairing request not found")
			return
		}
		response.Error(w, http.StatusUnauthorized, "invalid_ticket", err.Error())
		return
	}
	response.Success(w, http.StatusOK, map[string]bool{"cancelled": true})
}

func (h *Handler) PublicVerifyPairingStatus(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	expectedServerID := r.URL.Query().Get("server_id")
	res := h.svc.VerifyPairingStatus(r.Context(), deviceID, expectedServerID)
	response.Success(w, http.StatusOK, res)
}

// --- Network Metrics ---

func (h *Handler) GetNetworkMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if h.networkMetrics == nil {
		response.Success(w, http.StatusOK, ControllerNetworkSnapshot{ControllerID: id, WarmingUp: true, WarmupRemainingSec: WarmupSeconds})
		return
	}
	if snap, ok := h.networkMetrics.Get(id); ok {
		response.Success(w, http.StatusOK, snap)
		return
	}
	response.Success(w, http.StatusOK, ControllerNetworkSnapshot{ControllerID: id, WarmingUp: true, WarmupRemainingSec: WarmupSeconds})
}

func (h *Handler) ResetNetworkMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if h.networkMetrics == nil {
		response.Success(w, http.StatusOK, ControllerNetworkSnapshot{ControllerID: id, WarmingUp: true, WarmupRemainingSec: WarmupSeconds})
		return
	}
	snap := h.networkMetrics.ResetController(id)
	response.Success(w, http.StatusOK, snap)
}

func (h *Handler) GetAggregateNetworkMetrics(w http.ResponseWriter, r *http.Request) {
	if h.networkMetrics == nil {
		response.Success(w, http.StatusOK, AggregateNetworkSnapshot{})
		return
	}
	response.Success(w, http.StatusOK, h.networkMetrics.GetAggregate())
}

func (h *Handler) ResetAllNetworkMetrics(w http.ResponseWriter, r *http.Request) {
	if h.networkMetrics == nil {
		response.Success(w, http.StatusOK, AggregateNetworkSnapshot{})
		return
	}
	agg := h.networkMetrics.ResetAll()
	response.Success(w, http.StatusOK, agg)
}
