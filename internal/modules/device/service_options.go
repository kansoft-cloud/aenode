package device

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

func (s *Service) ListDeviceTypes(ctx context.Context, cursor string, limit int, search string) ([]*DeviceType, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.ListDeviceTypes(ctx, cursor, limit, search)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(dt *DeviceType) string { return response.FormatOrderCursor(dt.DisplayOrder, dt.ID) })
	return items, meta, nil
}

func (s *Service) GetDeviceTypeByID(ctx context.Context, id string) (*DeviceType, error) {
	return s.repo.GetDeviceTypeByID(ctx, id)
}

func (s *Service) UpdateDeviceTypeOrder(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return ErrInvalidOrderIDs
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateDeviceTypeOrder(ctx, ids, now)
}

func (s *Service) CreateDeviceType(ctx context.Context, input CreateDeviceTypeInput) (*DeviceType, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrDeviceTypeNameRequired
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	nextOrder, err := s.repo.NextDeviceTypeDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}
	dt := &DeviceType{
		ID:           id.String(),
		Name:         name,
		Description:  input.Description,
		DisplayOrder: nextOrder,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateDeviceType(ctx, dt); err != nil {
		return nil, err
	}
	return dt, nil
}

func (s *Service) UpdateDeviceType(ctx context.Context, id string, input UpdateDeviceTypeInput) (*DeviceType, error) {
	dt, err := s.repo.GetDeviceTypeByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrDeviceTypeNameRequired
		}
		dt.Name = name
	}
	if input.Description.Set {
		dt.Description = input.Description.TrimmedPtr()
	}

	dt.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateDeviceType(ctx, dt); err != nil {
		return nil, err
	}
	return dt, nil
}

func (s *Service) DeleteDeviceType(ctx context.Context, id string) error {
	return s.repo.DeleteDeviceType(ctx, id)
}

func (s *Service) ListDeviceOrder(ctx context.Context) ([]*DeviceOrderItem, error) {
	return s.repo.ListDeviceOrder(ctx)
}

func (s *Service) UpdateDeviceOrder(ctx context.Context, deviceIDs []string) error {
	if len(deviceIDs) == 0 {
		return ErrInvalidDeviceOrder
	}
	seen := make(map[string]bool, len(deviceIDs))
	for _, id := range deviceIDs {
		if id == "" || seen[id] {
			return ErrInvalidDeviceOrder
		}
		seen[id] = true
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateDeviceOrder(ctx, deviceIDs, now); err != nil {
		if errors.Is(err, ErrInvalidOrderIDs) {
			return ErrInvalidDeviceOrder
		}
		return err
	}
	return nil
}

func (s *Service) ListAutomationOptions(ctx context.Context, purpose, search, cursor string, limit int) ([]AutomationDeviceOption, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	devices, err := s.repo.ListDevices(ctx, cursor, limit, search, "", "")
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	paged, meta := response.SliceCursor(devices, limit, func(d *Device) string {
		return response.FormatOrderCursor(d.DisplayOrder, d.ID)
	})
	opts := make([]AutomationDeviceOption, 0, len(paged))
	for _, d := range paged {
		opt, ok, err := s.buildAutomationDeviceOption(ctx, d, purpose)
		if err != nil {
			return nil, response.CursorMeta{}, err
		}
		if ok {
			opts = append(opts, opt)
		}
	}
	return opts, meta, nil
}

func (s *Service) GetAutomationOption(ctx context.Context, id, purpose string) (*AutomationDeviceOption, error) {
	d, err := s.repo.GetDeviceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	opt, _, err := s.buildAutomationDeviceOption(ctx, d, purpose)
	if err != nil {
		return nil, err
	}
	return &opt, nil
}

func (s *Service) buildAutomationDeviceOption(ctx context.Context, d *Device, purpose string) (AutomationDeviceOption, bool, error) {
	opt := AutomationDeviceOption{
		ID:                       d.ID,
		Name:                     d.Name,
		IsEnabled:                d.IsEnabled,
		PrimaryFeedbackIOPointID: d.PrimaryFeedbackIOPointID,
		PrimaryCommandIOPointID:  d.PrimaryCommandIOPointID,
		Points:                   make([]AutomationDevicePointOption, 0),
	}
	if s.pointRepo == nil {
		return opt, false, nil
	}
	attached, err := s.pointRepo.ListByDeviceID(ctx, d.ID)
	if err != nil {
		return opt, false, err
	}
	seen := make(map[string]bool, len(attached)+2)
	allPoints := make([]*iopoint.IOPoint, 0, len(attached)+2)
	for _, p := range attached {
		if p != nil && !seen[p.ID] {
			seen[p.ID] = true
			allPoints = append(allPoints, p)
		}
	}
	for _, pid := range []*string{d.PrimaryFeedbackIOPointID, d.PrimaryCommandIOPointID} {
		if pid != nil && *pid != "" && !seen[*pid] {
			if p, err := s.pointRepo.GetByID(ctx, *pid); err == nil && p != nil {
				seen[p.ID] = true
				allPoints = append(allPoints, p)
			}
		}
	}
	for _, p := range allPoints {
		if purpose == "action" && p.AccessMode != iopoint.AccessModeReadWrite {
			continue
		}
		opt.Points = append(opt.Points, AutomationDevicePointOption{
			ID:         p.ID,
			Name:       p.Name,
			Code:       p.Code,
			Role:       p.Role,
			DataType:   p.DataType,
			AccessMode: p.AccessMode,
			Unit:       p.Unit,
			Config:     p.Config,
		})
	}
	return opt, len(opt.Points) > 0, nil
}
