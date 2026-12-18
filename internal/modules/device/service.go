package device

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

var (
	ErrDeviceNameRequired     = errors.New("device name is required")
	ErrDeviceTypeNameRequired = errors.New("device type name is required")
	ErrZoneNotFound           = errors.New("zone not found")
	ErrDeviceTypeNotFound     = errors.New("device type not found")
	ErrInvalidCommandPoint    = errors.New("primary command point must have read_write access mode")
	ErrInvalidFeedbackPoint   = errors.New("primary feedback point must have read or read_write access mode")
	ErrInvalidDeviceOrder     = errors.New("invalid device order")
	ErrDeviceInUse            = errors.New("device is in use by automation rules or scenes")
	ErrDevicePointInUse       = errors.New("device io point is in use by automation rules or scenes")
)

type DeviceUsageChecker interface {
	IsDeviceInUse(ctx context.Context, deviceID string) (bool, error)
	IsDevicePointInUse(ctx context.Context, deviceID, pointID string, primaryFeedbackID, primaryCommandID *string) (bool, error)
	IsDevicePrimaryClearBlocked(ctx context.Context, deviceID string, clearFeedback, clearCommand bool, currentFeedbackID, currentCommandID *string) (bool, error)
}

type AutomationDevicePointOption struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Code       string  `json:"code"`
	Role       string  `json:"role"`
	DataType   string  `json:"data_type"`
	AccessMode string  `json:"access_mode"`
	Unit       *string `json:"unit,omitempty"`
	Config     string  `json:"config,omitempty"`
}

type AutomationDeviceOption struct {
	ID                       string                        `json:"id"`
	Name                     string                        `json:"name"`
	IsEnabled                bool                          `json:"is_enabled"`
	PrimaryFeedbackIOPointID *string                       `json:"primary_feedback_io_point_id,omitempty"`
	PrimaryCommandIOPointID  *string                       `json:"primary_command_io_point_id,omitempty"`
	Points                   []AutomationDevicePointOption `json:"points"`
}

type Service struct {
	repo            Repository
	zoneRepo        zone.Repository
	pointRepo       iopoint.Repository
	pointStore      *iopoint.RuntimeStore
	usageChecker    DeviceUsageChecker
	onDeviceChanged func(context.Context)
}

func NewService(repo Repository, zoneRepo zone.Repository, pointRepo iopoint.Repository, pointStore *iopoint.RuntimeStore) *Service {
	return &Service{
		repo:       repo,
		zoneRepo:   zoneRepo,
		pointRepo:  pointRepo,
		pointStore: pointStore,
	}
}

func (s *Service) SetUsageChecker(c DeviceUsageChecker) {
	s.usageChecker = c
}

func (s *Service) SetOnDeviceChanged(fn func(context.Context)) {
	s.onDeviceChanged = fn
}

// --- Device Types ---

func (s *Service) ListDevices(ctx context.Context, cursor string, limit int, search, typeID, zoneID string) ([]*Device, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	raw, err := s.repo.ListDevices(ctx, cursor, limit, search, typeID, zoneID)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	list, meta := response.SliceCursor(raw, limit, func(d *Device) string {
		return response.FormatOrderCursor(d.DisplayOrder, d.ID)
	})

	for _, d := range list {
		s.populateDevicePoints(ctx, d, false)
	}

	return list, meta, nil
}

func (s *Service) GetDeviceByID(ctx context.Context, id string) (*Device, error) {
	d, err := s.repo.GetDeviceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.populateDevicePoints(ctx, d, true)
	return d, nil
}

func (s *Service) populateDevicePoints(ctx context.Context, d *Device, loadAllPoints bool) {
	if s.pointStore != nil {
		if d.PrimaryFeedbackIOPoint != nil {
			if val, ok := s.pointStore.Get(d.PrimaryFeedbackIOPoint.ID); ok {
				d.PrimaryFeedbackIOPoint.Value = val
			}
		}
		if d.PrimaryCommandIOPoint != nil {
			if val, ok := s.pointStore.Get(d.PrimaryCommandIOPoint.ID); ok {
				d.PrimaryCommandIOPoint.Value = val
			}
		}
	}

	if loadAllPoints && s.pointRepo != nil {
		points, err := s.pointRepo.ListByDeviceID(ctx, d.ID)
		if err == nil {
			refs := make([]*DeviceIOPointRef, 0, len(points))
			for _, p := range points {
				ref := &DeviceIOPointRef{
					ID:   p.ID,
					Name: p.Name,
					Code: p.Code,
					Role: p.Role,
					Unit: p.Unit,
				}
				if s.pointStore != nil {
					if val, ok := s.pointStore.Get(p.ID); ok {
						ref.Value = val
					} else if p.LastValue != nil {
						ref.Value = *p.LastValue
					}
				}
				refs = append(refs, ref)
			}
			d.IOPoints = refs
			d.IOPointCount = len(refs)
		}
	}
}

func (s *Service) CreateDevice(ctx context.Context, input CreateDeviceInput) (*Device, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrDeviceNameRequired
	}

	if input.TypeID != nil && *input.TypeID != "" {
		if _, err := s.repo.GetDeviceTypeByID(ctx, *input.TypeID); err != nil {
			return nil, ErrDeviceTypeNotFound
		}
	}

	if input.ZoneID != nil && *input.ZoneID != "" {
		if _, err := s.zoneRepo.GetZoneByID(ctx, *input.ZoneID); err != nil {
			return nil, ErrZoneNotFound
		}
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	isEnabled := true
	if input.IsEnabled != nil {
		isEnabled = *input.IsEnabled
	}
	displayOrder := 0
	if input.DisplayOrder != nil {
		displayOrder = *input.DisplayOrder
	} else {
		nextOrder, err := s.repo.NextDeviceDisplayOrder(ctx)
		if err != nil {
			return nil, err
		}
		displayOrder = nextOrder
	}

	fbID := input.PrimaryFeedbackIOPointID
	if fbID == nil {
		fbID = input.PrimaryStateIOPointID
	}
	cmdID := input.PrimaryCommandIOPointID
	if cmdID == nil {
		cmdID = input.PrimaryControlIOPointID
	}

	if err := s.validatePrimaryPoints(ctx, cmdID, fbID); err != nil {
		return nil, err
	}

	d := &Device{
		ID:                       id.String(),
		Name:                     name,
		Description:              input.Description,
		TypeID:                   input.TypeID,
		ZoneID:                   input.ZoneID,
		IsEnabled:                isEnabled,
		DisplayOrder:             displayOrder,
		PrimaryFeedbackIOPointID: fbID,
		PrimaryCommandIOPointID:  cmdID,
		Metadata:                 input.Metadata,
		CreatedAt:                now,
		UpdatedAt:                now,
	}

	if err := s.repo.CreateDevice(ctx, d); err != nil {
		return nil, err
	}

	return s.GetDeviceByID(ctx, d.ID)
}

func (s *Service) validatePrimaryPoints(ctx context.Context, cmdID, fbID *string) error {
	if s.pointRepo == nil {
		return nil
	}
	if cmdID != nil && *cmdID != "" {
		pt, err := s.pointRepo.GetByID(ctx, *cmdID)
		if err != nil {
			return err
		}
		if pt.AccessMode != iopoint.AccessModeReadWrite {
			return ErrInvalidCommandPoint
		}
	}
	if fbID != nil && *fbID != "" {
		pt, err := s.pointRepo.GetByID(ctx, *fbID)
		if err != nil {
			return err
		}
		if pt.AccessMode != iopoint.AccessModeRead && pt.AccessMode != iopoint.AccessModeReadWrite {
			return ErrInvalidFeedbackPoint
		}
	}
	return nil
}

func (s *Service) UpdateDevice(ctx context.Context, id string, input UpdateDeviceInput) (*Device, error) {
	d, err := s.repo.GetDeviceByID(ctx, id)
	if err != nil {
		return nil, err
	}

	prevEnabled := d.IsEnabled
	prevFbID := d.PrimaryFeedbackIOPointID
	prevCmdID := d.PrimaryCommandIOPointID

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrDeviceNameRequired
		}
		d.Name = name
	}
	if input.Description.Set {
		d.Description = input.Description.TrimmedPtr()
	}
	if input.ClearType {
		d.TypeID = nil
	} else if input.TypeID != nil && *input.TypeID != "" {
		if _, err := s.repo.GetDeviceTypeByID(ctx, *input.TypeID); err != nil {
			return nil, ErrDeviceTypeNotFound
		}
		d.TypeID = input.TypeID
	}
	if input.ClearZone {
		d.ZoneID = nil
	} else if input.ZoneID != nil && *input.ZoneID != "" {
		if _, err := s.zoneRepo.GetZoneByID(ctx, *input.ZoneID); err != nil {
			return nil, ErrZoneNotFound
		}
		d.ZoneID = input.ZoneID
	}
	if input.IsEnabled != nil {
		d.IsEnabled = *input.IsEnabled
	}
	if input.DisplayOrder != nil {
		d.DisplayOrder = *input.DisplayOrder
	}
	fbID := input.PrimaryFeedbackIOPointID
	if fbID == nil {
		fbID = input.PrimaryStateIOPointID
	}
	cmdID := input.PrimaryCommandIOPointID
	if cmdID == nil {
		cmdID = input.PrimaryControlIOPointID
	}

	targetFbID := d.PrimaryFeedbackIOPointID
	if input.ClearPrimaryFeedback {
		targetFbID = nil
	} else if fbID != nil {
		targetFbID = fbID
	}

	targetCmdID := d.PrimaryCommandIOPointID
	if input.ClearPrimaryCommand {
		targetCmdID = nil
	} else if cmdID != nil {
		targetCmdID = cmdID
	}

	if err := s.validatePrimaryPoints(ctx, targetCmdID, targetFbID); err != nil {
		return nil, err
	}

	if s.usageChecker != nil && (input.ClearPrimaryFeedback || input.ClearPrimaryCommand) {
		blocked, err := s.usageChecker.IsDevicePrimaryClearBlocked(
			ctx,
			id,
			input.ClearPrimaryFeedback,
			input.ClearPrimaryCommand,
			prevFbID,
			prevCmdID,
		)
		if err != nil {
			return nil, err
		}
		if blocked {
			return nil, ErrDevicePointInUse
		}
	}

	d.PrimaryFeedbackIOPointID = targetFbID
	d.PrimaryCommandIOPointID = targetCmdID
	if input.Metadata != nil {
		d.Metadata = input.Metadata
	}

	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateDevice(ctx, d); err != nil {
		return nil, err
	}
	if s.onDeviceChanged != nil && (prevEnabled != d.IsEnabled || !equalStrPtr(prevFbID, d.PrimaryFeedbackIOPointID) || !equalStrPtr(prevCmdID, d.PrimaryCommandIOPointID)) {
		s.onDeviceChanged(ctx)
	}
	return s.GetDeviceByID(ctx, id)
}

func equalStrPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func (s *Service) DeleteDevice(ctx context.Context, id string) error {
	if s.usageChecker != nil {
		inUse, err := s.usageChecker.IsDeviceInUse(ctx, id)
		if err != nil {
			return err
		}
		if inUse {
			return ErrDeviceInUse
		}
	}
	if s.pointRepo != nil {
		_ = s.pointRepo.ClearDeviceAssignments(ctx, id)
		if s.pointStore != nil {
			s.pointStore.InvalidateAllMeta()
		}
	}
	return s.repo.DeleteDevice(ctx, id)
}

func (s *Service) AttachIOPoints(ctx context.Context, deviceID string, pointIDs []string) error {
	if _, err := s.repo.GetDeviceByID(ctx, deviceID); err != nil {
		return err
	}
	if s.pointRepo != nil {
		if err := s.pointRepo.AssignToDevice(ctx, pointIDs, deviceID); err != nil {
			return err
		}
		if s.pointStore != nil {
			s.pointStore.InvalidateAllMeta()
		}
	}
	return nil
}

func (s *Service) DetachIOPoint(ctx context.Context, deviceID string, pointID string) error {
	d, err := s.repo.GetDeviceByID(ctx, deviceID)
	if err != nil {
		return err
	}
	if s.usageChecker != nil {
		inUse, err := s.usageChecker.IsDevicePointInUse(ctx, deviceID, pointID, d.PrimaryFeedbackIOPointID, d.PrimaryCommandIOPointID)
		if err != nil {
			return err
		}
		if inUse {
			return ErrDevicePointInUse
		}
	}
	if s.pointRepo != nil {
		if err := s.pointRepo.DetachFromDevice(ctx, pointID, deviceID); err != nil {
			return err
		}
		if s.pointStore != nil {
			s.pointStore.InvalidateAllMeta()
		}
	}

	var clearCmd, clearFb bool
	if d.PrimaryCommandIOPointID != nil && *d.PrimaryCommandIOPointID == pointID {
		clearCmd = true
	}
	if d.PrimaryFeedbackIOPointID != nil && *d.PrimaryFeedbackIOPointID == pointID {
		clearFb = true
	}
	if clearCmd || clearFb {
		_, _ = s.UpdateDevice(ctx, deviceID, UpdateDeviceInput{
			ClearPrimaryCommand:  clearCmd,
			ClearPrimaryFeedback: clearFb,
		})
	}
	return nil
}

func (s *Service) ListDeviceIOPoints(ctx context.Context, deviceID string) ([]*iopoint.IOPoint, error) {
	if _, err := s.repo.GetDeviceByID(ctx, deviceID); err != nil {
		return nil, err
	}
	if s.pointRepo == nil {
		return []*iopoint.IOPoint{}, nil
	}
	points, err := s.pointRepo.ListByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if s.pointStore != nil {
		for _, p := range points {
			if val, ok := s.pointStore.Get(p.ID); ok {
				p.Value = val
			} else if p.LastValue != nil {
				p.Value = *p.LastValue
			}
		}
	}
	return points, nil
}

func (s *Service) ListAvailableIOPoints(ctx context.Context, controllerID, role, search, cursor string, limit int) ([]*iopoint.IOPoint, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	if s.pointRepo == nil {
		return []*iopoint.IOPoint{}, response.CursorMeta{Limit: limit, HasMore: false}, nil
	}
	raw, err := s.pointRepo.ListAvailable(ctx, controllerID, role, search, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	points, meta := response.SliceCursor(raw, limit, func(p *iopoint.IOPoint) string { return p.ID })
	if s.pointStore != nil {
		for _, p := range points {
			if val, ok := s.pointStore.Get(p.ID); ok {
				p.Value = val
			} else if p.LastValue != nil {
				p.Value = *p.LastValue
			}
		}
	}
	return points, meta, nil
}
