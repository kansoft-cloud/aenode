package controller

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

func (s *Service) ListControllerTypes(ctx context.Context, cursor string, limit int, search string) ([]*ControllerType, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.ListControllerTypes(ctx, cursor, limit, search)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(ct *ControllerType) string { return response.FormatOrderCursor(ct.DisplayOrder, ct.ID) })
	return items, meta, nil
}

func (s *Service) GetControllerTypeByID(ctx context.Context, id string) (*ControllerType, error) {
	ct, err := s.repo.GetControllerTypeByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrTypeNotFound
		}
		return nil, err
	}
	return ct, nil
}

func (s *Service) CreateControllerType(ctx context.Context, input CreateControllerTypeInput) (*ControllerType, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrTypeNameRequired
	}

	existing, err := s.repo.GetControllerTypeByName(ctx, name)
	if err == nil && existing != nil {
		return nil, ErrTypeNameExists
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	nextOrder, err := s.repo.NextControllerTypeDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}
	ct := &ControllerType{
		ID:           id.String(),
		Name:         name,
		Description:  input.Description,
		DisplayOrder: nextOrder,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateControllerType(ctx, ct); err != nil {
		return nil, err
	}
	return ct, nil
}

func (s *Service) UpdateControllerType(ctx context.Context, id string, input UpdateControllerTypeInput) (*ControllerType, error) {
	ct, err := s.GetControllerTypeByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrTypeNameRequired
		}
		existing, err := s.repo.GetControllerTypeByName(ctx, name)
		if err == nil && existing != nil && existing.ID != id {
			return nil, ErrTypeNameExists
		}
		ct.Name = name
	}

	if input.Description.Set {
		ct.Description = input.Description.TrimmedPtr()
	}

	ct.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdateControllerType(ctx, ct); err != nil {
		return nil, err
	}
	return ct, nil
}

func (s *Service) DeleteControllerType(ctx context.Context, id string) error {
	return s.repo.DeleteControllerType(ctx, id)
}

func (s *Service) UpdateControllerTypeOrder(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return ErrInvalidOrderIDs
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateControllerTypeOrder(ctx, ids, now)
}
