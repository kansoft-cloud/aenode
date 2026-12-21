package iopoint

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

var (
	ErrInvalidRole       = errors.New("invalid role")
	ErrInvalidAccessMode = errors.New("invalid access mode")
	ErrInvalidDataType   = errors.New("invalid data type")
	ErrPointCodeRequired = errors.New("code is required")
	ErrPointNameRequired = errors.New("name is required")
	ErrNotWritable        = errors.New("point is read only")
	ErrControllerDisabled   = errors.New("controller is disabled")
	ErrControllerOffline    = errors.New("controller is offline")
	ErrSimulationNotEnabled = errors.New("controller simulation mode is not enabled")
	ErrWriteTimeout         = errors.New("point write timed out")
	ErrCommandInFlight      = errors.New("point command already in flight")
)

type CommandDispatcher interface {
	DispatchPointWrite(ctx context.Context, controllerCode, pointCode, dataType string, value any, pulseMS uint32, resetVal any) error
}

type SimulationInjector interface {
	DispatchSimulatedPointValue(ctx context.Context, controllerID, controllerCode, pointCode string, rawValue any) error
}

type ActivityRecorder interface {
	Record(ctx context.Context, log *activitylog.ActivityLog) error
}

type Service struct {
	repo             Repository
	ctrlRepo         controller.Repository
	store            *RuntimeStore
	bus              *eventbus.Bus
	dispatcher       CommandDispatcher
	simInjector      SimulationInjector
	activityRecorder ActivityRecorder
	inFlight         sync.Map
	createMu         sync.Map
}

func NewService(repo Repository, ctrlRepo controller.Repository, store *RuntimeStore, bus *eventbus.Bus) *Service {
	return &Service{
		repo:     repo,
		ctrlRepo: ctrlRepo,
		store:    store,
		bus:      bus,
	}
}

func (s *Service) SetCommandDispatcher(d CommandDispatcher) {
	s.dispatcher = d
}

func (s *Service) SetSimulationInjector(inj SimulationInjector) {
	s.simInjector = inj
}

func (s *Service) SetActivityRecorder(r ActivityRecorder) {
	s.activityRecorder = r
}

func (s *Service) Store() *RuntimeStore {
	return s.store
}

func (s *Service) hydrateValues(points []*IOPoint) {
	for _, p := range points {
		if val, ok := s.store.Get(p.ID); ok {
			p.Value = val
		} else if p.LastValue != nil {
			p.Value = *p.LastValue
		}
	}
}

func (s *Service) List(ctx context.Context, search, cursor string, limit int) ([]*IOPoint, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	points, err := s.repo.List(ctx, search, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(points, limit, func(p *IOPoint) string { return p.ID })
	s.hydrateValues(items)
	return items, meta, nil
}

func (s *Service) ListByController(ctx context.Context, controllerID, role, search string, unassigned bool, cursor string, limit int) ([]*IOPoint, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	points, err := s.repo.ListByController(ctx, controllerID, role, search, unassigned, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(points, limit, func(p *IOPoint) string {
		return response.FormatOrderCursor(p.DisplayOrder, p.ID)
	})
	s.hydrateValues(items)
	return items, meta, nil
}

func (s *Service) ListOptionsByController(ctx context.Context, controllerID, search, cursor string, limit int) ([]*ControllerIOPointOption, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	options, err := s.repo.ListOptionsByController(ctx, controllerID, search, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(options, limit, func(p *ControllerIOPointOption) string {
		return response.FormatOrderCursor(p.DisplayOrder, p.ID)
	})
	return items, meta, nil
}

func (s *Service) ListOrderByController(ctx context.Context, controllerID string) ([]*IOPointOrderItem, error) {
	return s.repo.ListOrderByController(ctx, controllerID)
}

func (s *Service) UpdateOrderByController(ctx context.Context, controllerID string, pointIDs []string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateOrderByController(ctx, controllerID, pointIDs, now)
}

func (s *Service) GetByID(ctx context.Context, id string) (*IOPoint, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if val, ok := s.store.Get(p.ID); ok {
		p.Value = val
	} else if p.LastValue != nil {
		p.Value = *p.LastValue
	}
	return p, nil
}

func (s *Service) GetNextCode(ctx context.Context, controllerID string) (string, error) {
	return s.repo.GetNextCode(ctx, controllerID)
}

func (s *Service) Create(ctx context.Context, input CreateIOPointInput) (*IOPoint, error) {
	ctrl, err := s.ctrlRepo.GetControllerByID(ctx, input.ControllerID)
	if err != nil {
		return nil, err
	}

	muAny, _ := s.createMu.LoadOrStore(ctrl.ID, &sync.Mutex{})
	mu := muAny.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrPointNameRequired
	}

	role := strings.ToLower(strings.TrimSpace(input.Role))
	if role == "" {
		role = RoleSensor
	}
	if !IsValidRole(role) {
		return nil, ErrInvalidRole
	}

	dataType := strings.ToLower(strings.TrimSpace(input.DataType))
	if dataType == "" {
		switch role {
		case RoleSensor:
			dataType = DataTypeFloat
		case RoleLevelControl:
			dataType = DataTypeInteger
		case RoleSelectControl:
			dataType = DataTypeString
		default:
			dataType = DataTypeBoolean
		}
	}
	if !IsValidDataType(dataType) || !IsAllowedDataType(role, dataType) {
		return nil, ErrInvalidDataType
	}

	accessMode := strings.ToLower(strings.TrimSpace(input.AccessMode))
	if accessMode == "" {
		if role == RoleSwitchControl || role == RoleButtonControl || role == RoleSelectControl || role == RoleLevelControl {
			accessMode = AccessModeReadWrite
		} else {
			accessMode = AccessModeRead
		}
	}
	if !IsValidAccessMode(accessMode) || !IsAllowedAccessMode(role, accessMode) {
		return nil, ErrInvalidAccessMode
	}

	code := strings.TrimSpace(input.Code)
	if code == "" {
		nextCode, err := s.repo.GetNextCode(ctx, ctrl.ID)
		if err != nil {
			return nil, err
		}
		code = nextCode
	}

	cfg := "{}"
	if input.Config != nil && strings.TrimSpace(*input.Config) != "" {
		cfg = strings.TrimSpace(*input.Config)
	}
	if err := ValidateRoleConfig(role, dataType, cfg); err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	displayOrder, err := s.repo.NextDisplayOrderByController(ctx, ctrl.ID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	point := &IOPoint{
		ID:           id.String(),
		ControllerID: ctrl.ID,
		DeviceID:     input.DeviceID,
		Code:         code,
		Name:         name,
		Role:         role,
		DataType:     dataType,
		AccessMode:   accessMode,
		Unit:         input.Unit,
		Config:       cfg,
		DisplayOrder: displayOrder,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(ctx, point); err != nil {
		return nil, err
	}
	if s.store != nil {
		s.store.InvalidateMeta(point.ControllerID, point.Code)
	}

	return s.GetByID(ctx, point.ID)
}

func (s *Service) Update(ctx context.Context, id string, input UpdateIOPointInput) (*IOPoint, error) {
	point, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrPointNameRequired
		}
		point.Name = name
	}
	if input.Role != nil {
		role := strings.ToLower(strings.TrimSpace(*input.Role))
		if !IsValidRole(role) {
			return nil, ErrInvalidRole
		}
		point.Role = role
	}
	if input.DataType != nil {
		dataType := strings.ToLower(strings.TrimSpace(*input.DataType))
		if !IsValidDataType(dataType) {
			return nil, ErrInvalidDataType
		}
		point.DataType = dataType
	}
	if input.AccessMode != nil {
		mode := strings.ToLower(strings.TrimSpace(*input.AccessMode))
		if !IsValidAccessMode(mode) {
			return nil, ErrInvalidAccessMode
		}
		point.AccessMode = mode
	}
	if input.Unit.Set {
		point.Unit = input.Unit.TrimmedPtr()
	}
	if input.ClearDevice {
		point.DeviceID = nil
	} else if input.DeviceID != nil {
		point.DeviceID = input.DeviceID
	}
	if input.Config != nil {
		point.Config = strings.TrimSpace(*input.Config)
	}

	if !IsAllowedDataType(point.Role, point.DataType) {
		return nil, ErrInvalidDataType
	}
	if !IsAllowedAccessMode(point.Role, point.AccessMode) {
		return nil, ErrInvalidAccessMode
	}
	if err := ValidateRoleConfig(point.Role, point.DataType, point.Config); err != nil {
		return nil, err
	}

	point.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.Update(ctx, point); err != nil {
		return nil, err
	}
	if s.store != nil {
		s.store.InvalidateMeta(point.ControllerID, point.Code)
	}

	return s.GetByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	point, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if s.store != nil && point != nil {
		s.store.InvalidateMeta(point.ControllerID, point.Code)
		s.store.DeletePoint(point.ID, point.ControllerID)
	}
	if point != nil && point.ControllerID != "" && s.ctrlRepo != nil {
		_ = s.ctrlRepo.UnbindIOPoint(ctx, point.ControllerID, id)
	}
	return nil
}
