package zone

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

var (
	ErrInvalidInput   = errors.New("invalid input data")
	ErrCycleDetected  = errors.New("cycle detected in zone hierarchy")
	ErrTypeNotFound   = errors.New("zone type not found")
	ErrParentNotFound = errors.New("parent zone not found")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// --- Zone Types ---

func (s *Service) ListZoneTypes(ctx context.Context, cursor string, limit int, search string) ([]*ZoneType, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.ListZoneTypes(ctx, cursor, limit, search)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(zt *ZoneType) string { return response.FormatOrderCursor(zt.DisplayOrder, zt.ID) })
	return items, meta, nil
}

func (s *Service) GetZoneTypeByID(ctx context.Context, id string) (*ZoneType, error) {
	return s.repo.GetZoneTypeByID(ctx, id)
}

func (s *Service) UpdateZoneTypeOrder(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return ErrInvalidOrderIDs
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateZoneTypeOrder(ctx, ids, now)
}

func (s *Service) CreateZoneType(ctx context.Context, input CreateZoneTypeInput) (*ZoneType, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
	}

	existing, err := s.repo.GetZoneTypeByName(ctx, name)
	if err == nil && existing != nil {
		return nil, ErrConflict
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	nextOrder, err := s.repo.NextZoneTypeDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}
	var desc *string
	if input.Description != nil {
		d := strings.TrimSpace(*input.Description)
		desc = &d
	}

	zt := &ZoneType{
		ID:           id.String(),
		Name:         name,
		Description:  desc,
		DisplayOrder: nextOrder,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateZoneType(ctx, zt); err != nil {
		return nil, err
	}
	return zt, nil
}

func (s *Service) UpdateZoneType(ctx context.Context, id string, input UpdateZoneTypeInput) (*ZoneType, error) {
	existing, err := s.repo.GetZoneTypeByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
		}
		if !strings.EqualFold(name, existing.Name) {
			byName, err := s.repo.GetZoneTypeByName(ctx, name)
			if err == nil && byName != nil && byName.ID != id {
				return nil, ErrConflict
			} else if err != nil && !errors.Is(err, ErrNotFound) {
				return nil, err
			}
		}
		existing.Name = name
	}

	if input.Description.Set {
		existing.Description = input.Description.TrimmedPtr()
	}

	existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateZoneType(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteZoneType(ctx context.Context, id string) error {
	return s.repo.DeleteZoneType(ctx, id)
}

// --- Zones ---

func (s *Service) ListZones(ctx context.Context, cursor string, limit int, search, typeID, parentID string) ([]*Zone, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.ListZones(ctx, cursor, limit, search, typeID, parentID)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(z *Zone) string {
		return response.FormatOrderCursor(z.DisplayOrder, z.ID)
	})
	return items, meta, nil
}

func (s *Service) ListZoneOrder(ctx context.Context, parentID string) ([]*ZoneOrderItem, error) {
	return s.repo.ListZoneOrder(ctx, parentID)
}

func (s *Service) UpdateZoneOrder(ctx context.Context, items []ZoneOrderInputItem) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateZoneOrder(ctx, items, now)
}

func (s *Service) GetZoneByID(ctx context.Context, id string) (*Zone, error) {
	return s.repo.GetZoneByID(ctx, id)
}

func (s *Service) ListAvailableParents(ctx context.Context, excludeID, search, cursor string, limit int) ([]*ParentZoneItem, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.ListAvailableParents(ctx, excludeID, search, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(p *ParentZoneItem) string { return p.ID })
	return items, meta, nil
}

func (s *Service) CreateZone(ctx context.Context, input CreateZoneInput) (*Zone, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
	}

	var typeID *string
	if input.TypeID != nil && strings.TrimSpace(*input.TypeID) != "" {
		tid := strings.TrimSpace(*input.TypeID)
		if _, err := s.repo.GetZoneTypeByID(ctx, tid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, ErrTypeNotFound
			}
			return nil, err
		}
		typeID = &tid
	}

	var parentID *string
	if input.ParentID != nil && strings.TrimSpace(*input.ParentID) != "" {
		pid := strings.TrimSpace(*input.ParentID)
		if _, err := s.repo.GetZoneByID(ctx, pid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, ErrParentNotFound
			}
			return nil, err
		}
		parentID = &pid
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	var desc *string
	if input.Description != nil {
		d := strings.TrimSpace(*input.Description)
		desc = &d
	}

	z := &Zone{
		ID:          id.String(),
		Name:        name,
		Description: desc,
		TypeID:      typeID,
		ParentID:    parentID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateZone(ctx, z); err != nil {
		return nil, err
	}

	return s.repo.GetZoneByID(ctx, z.ID)
}

func (s *Service) UpdateZone(ctx context.Context, id string, input UpdateZoneInput) (*Zone, error) {
	existing, err := s.repo.GetZoneByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
		}
		existing.Name = name
	}

	if input.Description.Set {
		existing.Description = input.Description.TrimmedPtr()
	}

	if input.TypeID.Set {
		if input.TypeID.Value == nil || strings.TrimSpace(*input.TypeID.Value) == "" {
			existing.TypeID = nil
		} else {
			tid := strings.TrimSpace(*input.TypeID.Value)
			if _, err := s.repo.GetZoneTypeByID(ctx, tid); err != nil {
				if errors.Is(err, ErrNotFound) {
					return nil, ErrTypeNotFound
				}
				return nil, err
			}
			existing.TypeID = &tid
		}
	}

	if input.ParentID.Set {
		if input.ParentID.Value == nil || strings.TrimSpace(*input.ParentID.Value) == "" {
			existing.ParentID = nil
		} else {
			pid := strings.TrimSpace(*input.ParentID.Value)
			if pid == id {
				return nil, ErrCycleDetected
			}
			isDescendant, err := s.repo.IsDescendant(ctx, id, pid)
			if err != nil {
				return nil, err
			}
			if isDescendant {
				return nil, ErrCycleDetected
			}
			if _, err := s.repo.GetZoneByID(ctx, pid); err != nil {
				if errors.Is(err, ErrNotFound) {
					return nil, ErrParentNotFound
				}
				return nil, err
			}
			existing.ParentID = &pid
		}
	}

	existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateZone(ctx, existing); err != nil {
		return nil, err
	}

	return s.repo.GetZoneByID(ctx, id)
}

func (s *Service) DeleteZone(ctx context.Context, id string) error {
	return s.repo.DeleteZone(ctx, id)
}
