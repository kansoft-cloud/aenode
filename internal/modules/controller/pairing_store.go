package controller

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrPairingNotFound = errors.New("pairing request not found")
	ErrPairingExpired  = errors.New("pairing request has expired")
	ErrInvalidTicket   = errors.New("invalid pairing ticket")
)

const (
	PairingDefaultTTL       = 10 * time.Minute
	PairingHeartbeatTimeout = 30 * time.Second
)

type PairingStore struct {
	mu        sync.RWMutex
	requests  map[string]*PairingRequest
	byDevice  map[string]string
	onExpired func(*PairingRequest)
	stopCh    chan struct{}
}

func NewPairingStore() *PairingStore {
	store := &PairingStore{
		requests: make(map[string]*PairingRequest),
		byDevice: make(map[string]string),
		stopCh:   make(chan struct{}),
	}
	go store.cleanupLoop()
	return store
}

func (s *PairingStore) Close() {
	close(s.stopCh)
}

func (s *PairingStore) SetOnExpired(fn func(*PairingRequest)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onExpired = fn
}

func (s *PairingStore) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			now := time.Now().UTC()
			var expired []*PairingRequest
			s.mu.Lock()
			onExpired := s.onExpired
			for id, req := range s.requests {
				if now.After(req.ExpiresAt) || (req.Status == "pending" && now.Sub(req.LastSeenAt) > PairingHeartbeatTimeout) {
					delete(s.requests, id)
					if s.byDevice[req.DeviceID] == id {
						delete(s.byDevice, req.DeviceID)
					}
					expired = append(expired, req)
				}
			}
			s.mu.Unlock()

			if onExpired != nil {
				for _, req := range expired {
					onExpired(req)
				}
			}
		}
	}
}

func (s *PairingStore) Touch(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req, ok := s.requests[id]; ok {
		req.LastSeenAt = time.Now().UTC()
	}
}

func (s *PairingStore) Create(deviceID, mac, firmware, hwRev, clientIP string) (*PairingRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// If there's an existing request for this device, remove it
	if oldID, exists := s.byDevice[deviceID]; exists {
		delete(s.requests, oldID)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	ticketBytes := make([]byte, 32)
	if _, err := rand.Read(ticketBytes); err != nil {
		return nil, err
	}
	ticket := hex.EncodeToString(ticketBytes)

	now := time.Now().UTC()
	req := &PairingRequest{
		ID:              id.String(),
		DeviceID:        deviceID,
		MACAddress:      mac,
		FirmwareVersion: firmware,
		HardwareRev:     hwRev,
		ClientIP:        clientIP,
		Ticket:          ticket,
		Status:          "pending",
		CreatedAt:       now,
		LastSeenAt:      now,
		ExpiresAt:       now.Add(PairingDefaultTTL),
		NotifyCh:        make(chan struct{}, 1),
	}

	s.requests[req.ID] = req
	s.byDevice[deviceID] = req.ID

	return req, nil
}

func (s *PairingStore) Get(id string) *PairingRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	req, ok := s.requests[id]
	if !ok || time.Now().UTC().After(req.ExpiresAt) {
		return nil
	}
	return req
}

func toPairingRequestItem(req *PairingRequest) *PairingRequestItem {
	var fw *string
	if req.FirmwareVersion != "" {
		v := req.FirmwareVersion
		fw = &v
	}
	var ip *string
	if req.ClientIP != "" {
		v := req.ClientIP
		ip = &v
	}
	var ctrlID *string
	if req.ControllerID != "" {
		v := req.ControllerID
		ctrlID = &v
	}

	return &PairingRequestItem{
		ID:              req.ID,
		DeviceID:        req.DeviceID,
		FirmwareVersion: fw,
		Status:          req.Status,
		ClientIP:        ip,
		ExpiresAt:       req.ExpiresAt.Format(time.RFC3339),
		ControllerID:    ctrlID,
	}
}

func (s *PairingStore) ListPending() []*PairingRequestItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now().UTC()
	var list []*PairingRequestItem
	for _, req := range s.requests {
		if now.After(req.ExpiresAt) || (req.Status == "pending" && now.Sub(req.LastSeenAt) > PairingHeartbeatTimeout) {
			continue
		}
		list = append(list, toPairingRequestItem(req))
	}
	return list
}

func (s *PairingStore) Approve(id, controllerID, nonce string) (*PairingRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	req, ok := s.requests[id]
	if !ok || time.Now().UTC().After(req.ExpiresAt) {
		return nil, ErrPairingNotFound
	}

	req.ControllerID = controllerID
	req.CSRNonce = nonce
	req.Status = "approved_waiting_csr"

	// Notify long-pollers
	select {
	case req.NotifyCh <- struct{}{}:
	default:
	}

	return req, nil
}

func (s *PairingStore) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req, ok := s.requests[id]; ok {
		delete(s.requests, id)
		delete(s.byDevice, req.DeviceID)
	}
}
