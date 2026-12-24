package controller

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/apikey"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/pki"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

var (
	ErrTypeNotFound         = errors.New("controller type not found")
	ErrTypeNameExists       = errors.New("controller type name already exists")
	ErrTypeNameRequired     = errors.New("controller type name is required")
	ErrControllerNotFound   = errors.New("controller not found")
	ErrControllerIDRequired = errors.New("controller_id is required for existing mode")
	ErrZoneNotFound         = errors.New("zone not found")
	ErrCodeExists           = errors.New("controller code already exists")
	ErrNameRequired       = errors.New("controller name is required")
	ErrCodeInvalid        = errors.New("controller code is invalid")
	ErrInvalidMode        = errors.New("invalid pairing approve mode")
	ErrNonceMismatch      = errors.New("csr nonce does not match")
	ErrTicketInvalid      = errors.New("invalid pairing ticket")
)

var codeRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

type UnpairDispatcher interface {
	DispatchUnpair(ctx context.Context, controllerID, controllerCode string) error
	RemoveUnpairing(controllerID string)
}

type TestModeDispatcher interface {
	DispatchSetTestMode(ctx context.Context, controllerCode string, enabled bool) error
}

type SimulationManager interface {
	StartSimulation(ctx context.Context, ctrl *Controller) error
	StopSimulation(ctx context.Context, controllerID, controllerCode string) error
}

type Service struct {
	repo                  Repository
	zoneRepo              zone.Repository
	pairingStore          *PairingStore
	ca                    *pki.CA
	apiKeySvc             *apikey.Service
	unpairDispatcher      UnpairDispatcher
	configApplyDispatcher ConfigApplyDispatcher
	testModeDispatcher    TestModeDispatcher
	firmwareDispatcher    FirmwareDispatcher
	simManager            SimulationManager
	presence              *PresenceWorker
	bus                   *eventbus.Bus
	serverID              string
	boardProfilesDir      string
	watchdogsMu           sync.Mutex
	applyWatchdogs        map[string]*time.Timer
	firmwareMu            sync.Mutex
	firmwareUploads       map[string]*firmwareUploadEntry
}

func NewService(repo Repository, zoneRepo zone.Repository, pairingStore *PairingStore, ca *pki.CA, apiKeySvc *apikey.Service) *Service {
	return &Service{
		repo:           repo,
		zoneRepo:       zoneRepo,
		pairingStore:   pairingStore,
		ca:             ca,
		apiKeySvc:      apiKeySvc,
		applyWatchdogs: make(map[string]*time.Timer),
	}
}

func (s *Service) SetUnpairDispatcher(d UnpairDispatcher) {
	s.unpairDispatcher = d
}

func (s *Service) SetTestModeDispatcher(d TestModeDispatcher) {
	s.testModeDispatcher = d
}

func (s *Service) SetSimulationManager(m SimulationManager) {
	s.simManager = m
}

func (s *Service) SetServerID(serverID string) {
	s.serverID = strings.TrimSpace(serverID)
}

func (s *Service) SetBus(b *eventbus.Bus) {
	s.bus = b
	if s.pairingStore != nil {
		s.pairingStore.SetOnExpired(func(req *PairingRequest) {
			req.Status = "expired"
			s.publishPairingEvent("expired", req)
		})
	}
}

func (s *Service) SetPresenceWorker(w *PresenceWorker) {
	s.presence = w
}

func (s *Service) overlayLiveLastSeen(c *Controller) {
	if s.presence == nil || c == nil || !c.IsOnline {
		return
	}
	if ts, ok := s.presence.LastSeenAt(c.ID); ok {
		c.LastSeenAt = &ts
	}
}

// --- Controllers ---

func (s *Service) ListControllers(ctx context.Context, cursor string, limit int, search, typeID, zoneID string) ([]*Controller, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.ListControllers(ctx, cursor, limit, search, typeID, zoneID)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(c *Controller) string {
		return response.FormatOrderCursor(c.DisplayOrder, c.ID)
	})
	for _, c := range items {
		s.overlayLiveLastSeen(c)
	}
	return items, meta, nil
}

func (s *Service) ListControllerOrder(ctx context.Context) ([]*ControllerOrderItem, error) {
	return s.repo.ListControllerOrder(ctx)
}

func (s *Service) UpdateControllerOrder(ctx context.Context, controllerIDs []string) error {
	if len(controllerIDs) == 0 {
		return ErrInvalidOrderIDs
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateControllerOrder(ctx, controllerIDs, now)
}

func (s *Service) GetControllerByID(ctx context.Context, id string) (*Controller, error) {
	c, err := s.repo.GetControllerByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrControllerNotFound
		}
		return nil, err
	}
	s.overlayLiveLastSeen(c)
	return c, nil
}

func (s *Service) GetNextControllerCode(ctx context.Context) (string, error) {
	return s.repo.GetNextControllerCode(ctx)
}

func (s *Service) CreateController(ctx context.Context, input CreateControllerInput) (*Controller, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrNameRequired
	}

	var code string
	if input.Code != nil {
		code = strings.TrimSpace(*input.Code)
	}
	if code == "" {
		next, err := s.repo.GetNextControllerCode(ctx)
		if err != nil {
			return nil, err
		}
		code = next
	}

	if !codeRegex.MatchString(code) {
		return nil, ErrCodeInvalid
	}

	existing, err := s.repo.GetControllerByCode(ctx, code)
	if err == nil && existing != nil {
		return nil, ErrCodeExists
	}

	if input.TypeID != nil && strings.TrimSpace(*input.TypeID) != "" {
		if _, err := s.repo.GetControllerTypeByID(ctx, *input.TypeID); err != nil {
			return nil, ErrTypeNotFound
		}
	}
	if input.ZoneID != nil && strings.TrimSpace(*input.ZoneID) != "" && s.zoneRepo != nil {
		if _, err := s.zoneRepo.GetZoneByID(ctx, *input.ZoneID); err != nil {
			return nil, ErrZoneNotFound
		}
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	protocol := "mqtt"
	if input.Protocol != nil && strings.TrimSpace(*input.Protocol) != "" {
		protocol = strings.TrimSpace(*input.Protocol)
	}

	isEnabled := true
	if input.IsEnabled != nil {
		isEnabled = *input.IsEnabled
	}

	simMode := false
	if input.SimulationMode != nil {
		simMode = *input.SimulationMode
	}

	now := time.Now().UTC().Format(time.RFC3339)
	displayOrder, err := s.repo.NextControllerDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}
	c := &Controller{
		ID:             id.String(),
		Code:           code,
		Name:           name,
		Description:    input.Description,
		TypeID:         input.TypeID,
		ZoneID:         input.ZoneID,
		Protocol:       protocol,
		IsEnabled:      isEnabled,
		IsOnline:       false,
		SimulationMode: simMode,
		DisplayOrder:   displayOrder,
		Metadata:       input.Metadata,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateController(ctx, c); err != nil {
		return nil, err
	}

	if c.SimulationMode && c.IsEnabled && s.simManager != nil {
		_ = s.simManager.StartSimulation(ctx, c)
	}

	return s.GetControllerByID(ctx, c.ID)
}

func (s *Service) UpdateController(ctx context.Context, id string, input UpdateControllerInput) (*Controller, error) {
	c, err := s.GetControllerByID(ctx, id)
	if err != nil {
		return nil, err
	}
	wasActive := c.SimulationMode && c.IsEnabled

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrNameRequired
		}
		c.Name = name
	}

	if input.Description.Set {
		c.Description = input.Description.TrimmedPtr()
	}

	if input.TypeID.Set {
		if input.TypeID.Value != nil && strings.TrimSpace(*input.TypeID.Value) != "" {
			tid := strings.TrimSpace(*input.TypeID.Value)
			if _, err := s.repo.GetControllerTypeByID(ctx, tid); err != nil {
				return nil, ErrTypeNotFound
			}
			c.TypeID = &tid
		} else {
			c.TypeID = nil
		}
	}

	if input.ZoneID.Set {
		if input.ZoneID.Value != nil && strings.TrimSpace(*input.ZoneID.Value) != "" && s.zoneRepo != nil {
			zid := strings.TrimSpace(*input.ZoneID.Value)
			if _, err := s.zoneRepo.GetZoneByID(ctx, zid); err != nil {
				return nil, ErrZoneNotFound
			}
			c.ZoneID = &zid
		} else {
			c.ZoneID = nil
		}
	}

	if input.IsEnabled != nil {
		c.IsEnabled = *input.IsEnabled
	}

	if input.SimulationMode != nil {
		c.SimulationMode = *input.SimulationMode
	}

	if input.Metadata != nil {
		c.Metadata = input.Metadata
	}

	c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateController(ctx, c); err != nil {
		return nil, err
	}

	updated, err := s.GetControllerByID(ctx, id)
	if err != nil {
		return nil, err
	}

	isActive := updated.SimulationMode && updated.IsEnabled
	if !wasActive && isActive && s.simManager != nil {
		_ = s.simManager.StartSimulation(ctx, updated)
		if refreshed, err := s.GetControllerByID(ctx, id); err == nil {
			updated = refreshed
		}
	} else if wasActive && !isActive && s.simManager != nil {
		_ = s.simManager.StopSimulation(ctx, updated.ID, updated.Code)
		if refreshed, err := s.GetControllerByID(ctx, id); err == nil {
			updated = refreshed
		}
	}

	if (input.IsEnabled != nil || input.SimulationMode != nil) && s.bus != nil {
		s.bus.Publish("controller.status", map[string]any{
			"controller_id":   updated.ID,
			"is_online":       updated.IsOnline,
			"is_enabled":      updated.IsEnabled,
			"simulation_mode": updated.SimulationMode,
			"last_seen_at":    updated.LastSeenAt,
		})
	}

	return updated, nil
}

func (s *Service) DeleteController(ctx context.Context, id string) error {
	ctrl, _ := s.repo.GetControllerByID(ctx, id)
	if ctrl != nil && ctrl.SimulationMode && s.simManager != nil {
		_ = s.simManager.StopSimulation(ctx, ctrl.ID, ctrl.Code)
	}
	if ctrl != nil && s.unpairDispatcher != nil {
		_ = s.unpairDispatcher.DispatchUnpair(ctx, ctrl.ID, ctrl.Code)
	}
	return s.repo.DeleteController(ctx, id)
}

func (s *Service) DisconnectController(ctx context.Context, id string, deleteController bool) error {
	ctrl, _ := s.repo.GetControllerByID(ctx, id)
	if deleteController && ctrl != nil && ctrl.SimulationMode && s.simManager != nil {
		_ = s.simManager.StopSimulation(ctx, ctrl.ID, ctrl.Code)
	}
	if ctrl != nil && s.unpairDispatcher != nil {
		_ = s.unpairDispatcher.DispatchUnpair(ctx, ctrl.ID, ctrl.Code)
	}

	_ = s.repo.DeleteConnectionByControllerID(ctx, id)
	_ = s.repo.UpdateOnlineStatus(ctx, id, false, time.Now().UTC().Format(time.RFC3339))
	if deleteController {
		return s.repo.DeleteController(ctx, id)
	}
	return nil
}
