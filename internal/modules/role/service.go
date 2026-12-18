package role

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/optional"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

var (
	ErrSystemRoleProtected   = errors.New("cannot modify or delete system role")
	ErrRoleInUse             = errors.New("cannot delete role assigned to active users")
	ErrInvalidRoleName       = errors.New("role name cannot be empty")
)

type CreateRoleInput struct {
	Name        string            `json:"name"`
	Description *string           `json:"description"`
	Permissions map[string]string `json:"permissions"`
}

type UpdateRoleInput struct {
	Name        string            `json:"name"`
	Description optional.String   `json:"description"`
	Permissions map[string]string `json:"permissions"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, cursor string, limit int, search string) ([]*Role, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.List(ctx, cursor, limit, search)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(r *Role) string { return r.ID })
	return items, meta, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Role, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, input CreateRoleInput) (*Role, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrInvalidRoleName
	}

	existing, err := s.repo.GetByName(ctx, name)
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
	perms := input.Permissions
	if perms == nil {
		perms = make(map[string]string)
	}

	r := &Role{
		ID:          id.String(),
		Name:        name,
		Description: input.Description,
		Permissions: perms,
		IsSystem:    false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, r); err != nil {
		return nil, err
	}

	return r, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpdateRoleInput) (*Role, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrInvalidRoleName
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if existing.IsSystem {
		// Cho phép sửa mô tả của vai trò hệ thống, giữ nguyên tên và quyền
		if input.Description.Set {
			existing.Description = input.Description.TrimmedPtr()
		}
		existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		if err := s.repo.Update(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	// Check name conflict if changed
	if existing.Name != name {
		byName, err := s.repo.GetByName(ctx, name)
		if err == nil && byName != nil && byName.ID != id {
			return nil, ErrConflict
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return nil, err
		}
	}

	perms := input.Permissions
	if perms == nil {
		perms = make(map[string]string)
	}

	existing.Name = name
	if input.Description.Set {
		existing.Description = input.Description.TrimmedPtr()
	}
	existing.Permissions = perms
	existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.IsSystem {
		return ErrSystemRoleProtected
	}

	count, err := s.repo.CountUsersByRoleID(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrRoleInUse
	}

	return s.repo.Delete(ctx, id)
}
