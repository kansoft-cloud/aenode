package controller

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/apikey"
	"github.com/google/uuid"
)

type IssueResult struct {
	ControllerID   string
	ControllerCode string
	APIKey         string
	ClientCertPEM  string
	CACertPEM      string
	NotAfter       string
	ServerTimeUnix int64
}

type VerifyPairingStatusResult struct {
	DeviceID       string `json:"device_id"`
	ServerID       string `json:"server_id"`
	Paired         bool   `json:"paired"`
	Status         string `json:"status"`
	ServerMismatch bool   `json:"server_mismatch,omitempty"`
}

func normalizeDeviceLookupKey(val string) string {
	v := strings.ToLower(strings.TrimSpace(val))
	v = strings.TrimPrefix(v, "esp-")
	v = strings.ReplaceAll(v, ":", "")
	v = strings.ReplaceAll(v, "-", "")
	return v
}

func (s *Service) VerifyPairingStatus(ctx context.Context, deviceID, expectedServerID string) VerifyPairingStatusResult {
	deviceID = strings.TrimSpace(deviceID)
	expectedServerID = strings.TrimSpace(expectedServerID)

	if expectedServerID != "" && s.serverID != "" && !strings.EqualFold(expectedServerID, s.serverID) {
		return VerifyPairingStatusResult{
			DeviceID:       deviceID,
			ServerID:       s.serverID,
			Paired:         true,
			Status:         "server_mismatch",
			ServerMismatch: true,
		}
	}

	targetKey := normalizeDeviceLookupKey(deviceID)
	if targetKey == "" {
		return VerifyPairingStatusResult{
			DeviceID: deviceID,
			ServerID: s.serverID,
			Paired:   false,
			Status:   "unpaired",
		}
	}

	if s.repo != nil {
		ctrls, err := s.repo.ListControllers(ctx, "", 500, "", "", "")
		if err == nil {
			for _, ctrl := range ctrls {
				if ctrl == nil {
					continue
				}
				if normalizeDeviceLookupKey(ctrl.Name) == targetKey || normalizeDeviceLookupKey(ctrl.Code) == targetKey {
					return VerifyPairingStatusResult{
						DeviceID: deviceID,
						ServerID: s.serverID,
						Paired:   true,
						Status:   "active",
					}
				}
				if ctrl.Metadata != nil && *ctrl.Metadata != "" {
					var meta map[string]any
					if json.Unmarshal([]byte(*ctrl.Metadata), &meta) == nil {
						for _, field := range []string{"mac", "device_id", "mac_address"} {
							if raw, ok := meta[field].(string); ok && normalizeDeviceLookupKey(raw) == targetKey {
								return VerifyPairingStatusResult{
									DeviceID: deviceID,
									ServerID: s.serverID,
									Paired:   true,
									Status:   "active",
								}
							}
						}
					}
				}
			}
		}
	}

	if s.pairingStore != nil {
		s.pairingStore.mu.RLock()
		for _, req := range s.pairingStore.requests {
			if req == nil || (req.Status != "approved" && req.Status != "cert_issued" && req.Status != "active") {
				continue
			}
			if normalizeDeviceLookupKey(req.DeviceID) == targetKey || normalizeDeviceLookupKey(req.MACAddress) == targetKey {
				s.pairingStore.mu.RUnlock()
				return VerifyPairingStatusResult{
					DeviceID: deviceID,
					ServerID: s.serverID,
					Paired:   true,
					Status:   req.Status,
				}
			}
		}
		s.pairingStore.mu.RUnlock()
	}

	return VerifyPairingStatusResult{
		DeviceID: deviceID,
		ServerID: s.serverID,
		Paired:   false,
		Status:   "unpaired",
	}
}

func (s *Service) publishPairingEvent(action string, req *PairingRequest) {
	if s.bus == nil || req == nil {
		return
	}
	s.bus.Publish("controller.pairing", map[string]any{
		"action":  action,
		"pairing": toPairingRequestItem(req),
	})
}

func (s *Service) CreatePairingRequest(ctx context.Context, deviceID, mac, firmware, hwRev, clientIP string) (*PairingRequest, error) {
	req, err := s.pairingStore.Create(deviceID, mac, firmware, hwRev, clientIP)
	if err != nil {
		return nil, err
	}
	s.publishPairingEvent("created", req)
	return req, nil
}

func (s *Service) ListPendingPairings(ctx context.Context) []*PairingRequestItem {
	return s.pairingStore.ListPending()
}

func (s *Service) ApprovePairing(ctx context.Context, reqID string, input ApprovePairingInput) (*Controller, error) {
	req := s.pairingStore.Get(reqID)
	if req == nil {
		return nil, ErrPairingNotFound
	}

	var ctrl *Controller
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	if mode == "existing" {
		if input.ControllerID == nil || strings.TrimSpace(*input.ControllerID) == "" {
			return nil, ErrControllerIDRequired
		}
		c, err := s.GetControllerByID(ctx, *input.ControllerID)
		if err != nil {
			return nil, err
		}
		metaMap := make(map[string]any)
		if c.Metadata != nil && *c.Metadata != "" {
			_ = json.Unmarshal([]byte(*c.Metadata), &metaMap)
		}
		if req.FirmwareVersion != "" {
			metaMap["firmware"] = req.FirmwareVersion
		}
		if req.ClientIP != "" {
			metaMap["ip"] = req.ClientIP
		}
		if req.MACAddress != "" {
			metaMap["mac"] = req.MACAddress
		}
		if req.HardwareRev != "" {
			metaMap["hardware_rev"] = req.HardwareRev
		}
		metaBytes, _ := json.Marshal(metaMap)
		metaStr := string(metaBytes)
		c.Metadata = &metaStr
		c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		_ = s.repo.UpdateController(ctx, c)
		ctrl = c
	} else if mode == "create" || mode == "" {
		name := ""
		if input.Name != nil && strings.TrimSpace(*input.Name) != "" {
			name = strings.TrimSpace(*input.Name)
		} else {
			name = req.DeviceID
		}

		code := ""
		if input.Code != nil && strings.TrimSpace(*input.Code) != "" {
			code = strings.TrimSpace(*input.Code)
		} else {
			next, err := s.repo.GetNextControllerCode(ctx)
			if err != nil {
				return nil, err
			}
			code = next
		}

		meta := map[string]any{
			"firmware":     req.FirmwareVersion,
			"ip":           req.ClientIP,
			"mac":          req.MACAddress,
			"hardware_rev": req.HardwareRev,
		}
		metaBytes, _ := json.Marshal(meta)
		metaStr := string(metaBytes)

		c, err := s.CreateController(ctx, CreateControllerInput{
			Code:      &code,
			Name:      name,
			TypeID:    input.TypeID,
			ZoneID:    input.ZoneID,
			IsEnabled: input.IsEnabled,
			Metadata:  &metaStr,
		})
		if err != nil {
			return nil, err
		}
		ctrl = c
	} else {
		return nil, ErrInvalidMode
	}

	// Generate 32-byte hex nonce for CSR verification
	nonceBytes := make([]byte, 32)
	if _, err := rand.Read(nonceBytes); err != nil {
		return nil, err
	}
	nonce := hex.EncodeToString(nonceBytes)

	approvedReq, err := s.pairingStore.Approve(reqID, ctrl.ID, nonce)
	if err != nil {
		return nil, err
	}
	s.publishPairingEvent("approved", approvedReq)

	return ctrl, nil
}

func (s *Service) WaitPairing(ctx context.Context, reqID, ticket string, timeoutMs int) (map[string]any, error) {
	s.pairingStore.Touch(reqID)
	req := s.pairingStore.Get(reqID)
	if req == nil {
		return nil, ErrPairingNotFound
	}
	if req.Ticket != ticket {
		return nil, ErrTicketInvalid
	}

	if req.Status == "approved_waiting_csr" {
		return s.buildWaitResponse(req), nil
	}

	if timeoutMs <= 0 {
		timeoutMs = 2000
	}
	timeout := time.Duration(timeoutMs) * time.Millisecond
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-req.NotifyCh:
		s.pairingStore.Touch(reqID)
		return s.buildWaitResponse(req), nil
	case <-timer.C:
		s.pairingStore.Touch(reqID)
		return s.buildWaitResponse(req), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *Service) buildWaitResponse(req *PairingRequest) map[string]any {
	res := map[string]any{
		"status":           req.Status,
		"server_time_unix": time.Now().UTC().Unix(),
	}
	if req.Status == "approved_waiting_csr" {
		res["csr_nonce"] = req.CSRNonce
		if s.ca != nil {
			res["ca_cert_pem"] = s.ca.CACertPEM()
		}
	}
	return res
}

func (s *Service) IssuePairingCertificate(ctx context.Context, reqID, ticket, csrNonce, csrPEM, mac string) (*IssueResult, error) {
	req := s.pairingStore.Get(reqID)
	if req == nil {
		return nil, ErrPairingNotFound
	}
	if req.Ticket != ticket {
		return nil, ErrTicketInvalid
	}
	if req.Status != "approved_waiting_csr" {
		return nil, errors.New("pairing request is not in approved state")
	}
	if req.CSRNonce != csrNonce {
		return nil, ErrNonceMismatch
	}
	if s.ca == nil {
		return nil, errors.New("ca service not available")
	}

	ctrl, err := s.GetControllerByID(ctx, req.ControllerID)
	if err != nil {
		return nil, err
	}

	signed, err := s.ca.SignCSR(csrPEM, ctrl.ID, 365*24*time.Hour)
	if err != nil {
		return nil, err
	}

	// Persist dynamic connection to database
	connID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	credsData := map[string]any{
		"client_cert_pem":  signed.ClientCertPEM,
		"cert_serial":      signed.Serial,
		"cert_fingerprint": signed.Fingerprint,
		"mac_address":      mac,
		"firmware_version": req.FirmwareVersion,
		"hardware_rev":     req.HardwareRev,
	}
	credsJSON, _ := json.Marshal(credsData)

	now := time.Now().UTC().Format(time.RFC3339)
	conn := &ControllerConnection{
		ID:           connID.String(),
		ControllerID: ctrl.ID,
		Protocol:     "mqtt",
		DeviceID:     req.DeviceID,
		Credentials:  string(credsJSON),
		Status:       "active",
		PairedAt:     now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// Deactivate any old active connections for this controller
	_ = s.repo.DeleteConnectionByControllerID(ctx, ctrl.ID)
	if err := s.repo.CreateConnection(ctx, conn); err != nil {
		return nil, err
	}

	if s.unpairDispatcher != nil {
		s.unpairDispatcher.RemoveUnpairing(ctrl.ID)
	}

	_ = s.repo.UpdateOnlineStatus(ctx, ctrl.ID, true, now)
	req.Status = "cert_issued"
	s.publishPairingEvent("cert_issued", req)

	var rawAPIKey string
	if s.apiKeySvc != nil {
		genKey, err := s.apiKeySvc.Create(ctx, apikey.CreateAPIKeyInput{
			Name: fmt.Sprintf("%s Controller API Key", ctrl.Code),
			Permissions: map[string]string{
				"controller": "manage",
			},
			Metadata: map[string]any{
				"controller_id": ctrl.ID,
			},
		})
		if err == nil && genKey != nil {
			rawAPIKey = genKey.RawKey
		}
	}

	return &IssueResult{
		ControllerID:   ctrl.ID,
		ControllerCode: ctrl.Code,
		APIKey:         rawAPIKey,
		ClientCertPEM:  signed.ClientCertPEM,
		CACertPEM:      signed.CACertPEM,
		NotAfter:       signed.NotAfter.Format(time.RFC3339),
		ServerTimeUnix: time.Now().UTC().Unix(),
	}, nil
}

func (s *Service) ActivatePairing(ctx context.Context, reqID, ticket string) error {
	req := s.pairingStore.Get(reqID)
	if req == nil {
		return ErrPairingNotFound
	}
	if req.Ticket != ticket {
		return ErrTicketInvalid
	}
	req.Status = "active"
	s.publishPairingEvent("activated", req)
	s.pairingStore.Remove(reqID)
	return nil
}

func (s *Service) CancelPairing(ctx context.Context, reqID, ticket string) error {
	req := s.pairingStore.Get(reqID)
	if req == nil {
		return ErrPairingNotFound
	}
	if req.Ticket != ticket {
		return ErrTicketInvalid
	}
	req.Status = "cancelled"
	s.publishPairingEvent("cancelled", req)
	s.pairingStore.Remove(reqID)
	return nil
}
