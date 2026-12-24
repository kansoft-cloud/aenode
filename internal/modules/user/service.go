package user

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/role"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrAdminUserProtected     = errors.New("cannot delete default admin user")
	ErrAdminUsernameProtected = errors.New("cannot rename default admin user")
	ErrAdminRoleProtected     = errors.New("cannot change role of default admin user")
	ErrAdminStatusProtected   = errors.New("cannot deactivate default admin user")
	ErrInvalidInput           = errors.New("invalid input data")
	ErrUsernameRequired       = errors.New("username is required")
	ErrInvalidUsername        = errors.New("username must be 3-32 characters using a-z, 0-9, ., _, or -")
	ErrDisplayNameRequired    = errors.New("display name is required")
	ErrInvalidPassword        = errors.New("password must be at least 6 characters")
	ErrRoleNotFound           = errors.New("assigned role not found")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

func normalizeAndValidateUsername(raw string) (string, error) {
	username := strings.ToLower(strings.TrimSpace(raw))
	if username == "" {
		return "", ErrUsernameRequired
	}
	if !usernamePattern.MatchString(username) {
		return "", ErrInvalidUsername
	}
	return username, nil
}

type CreateUserInput struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	RoleID      string `json:"role_id"`
	Status      string `json:"status"`
}

type UpdateUserInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	RoleID      string `json:"role_id"`
	Status      string `json:"status"`
}

type ResetPasswordInput struct {
	NewPassword string `json:"new_password"`
}

type Service struct {
	repo           Repository
	roleRepo       role.Repository
	systemUsername string
}

func NewService(repo Repository, roleRepo role.Repository, systemUsername ...string) *Service {
	sysUser := "admin"
	if len(systemUsername) > 0 {
		if trimmed := strings.ToLower(strings.TrimSpace(systemUsername[0])); trimmed != "" {
			sysUser = trimmed
		}
	}
	return &Service{
		repo:           repo,
		roleRepo:       roleRepo,
		systemUsername: sysUser,
	}
}

func (s *Service) isSystemUser(username string) bool {
	return username == s.systemUsername
}

func (s *Service) markSystem(u *User) *User {
	if u != nil {
		u.IsSystem = s.isSystemUser(u.Username)
	}
	return u
}

func (s *Service) List(ctx context.Context, cursor string, limit int, search string) ([]*User, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	list, err := s.repo.List(ctx, cursor, limit, search)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(list, limit, func(u *User) string { return u.ID })
	for _, u := range items {
		s.markSystem(u)
	}
	return items, meta, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.markSystem(u), nil
}

func (s *Service) GetByUsername(ctx context.Context, username string) (*User, error) {
	u, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	return s.markSystem(u), nil
}

func (s *Service) Create(ctx context.Context, input CreateUserInput) (*User, error) {
	username, err := normalizeAndValidateUsername(input.Username)
	if err != nil {
		return nil, err
	}
	displayName := strings.TrimSpace(input.DisplayName)

	if displayName == "" {
		return nil, ErrDisplayNameRequired
	}
	if len(input.Password) < 6 {
		return nil, ErrInvalidPassword
	}

	// Verify role exists
	_, err = s.roleRepo.GetByID(ctx, input.RoleID)
	if err != nil {
		if errors.Is(err, role.ErrNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	// Verify username not duplicated
	existing, err := s.repo.GetByUsername(ctx, username)
	if err == nil && existing != nil {
		return nil, ErrConflict
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = "active"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	u := &User{
		ID:           id.String(),
		Username:     username,
		PasswordHash: string(hashed),
		DisplayName:  displayName,
		RoleID:       input.RoleID,
		Status:       status,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, u.ID)
}

func (s *Service) Update(ctx context.Context, id string, input UpdateUserInput) (*User, error) {
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		return nil, ErrDisplayNameRequired
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.isSystemUser(existing.Username) {
		return nil, ErrAdminUserProtected
	}

	// Verify role exists
	_, err = s.roleRepo.GetByID(ctx, input.RoleID)
	if err != nil {
		if errors.Is(err, role.ErrNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = existing.Status
	}

	if existing.Username == "admin" {
		if input.RoleID != existing.RoleID {
			return nil, ErrAdminRoleProtected
		}
		if status != "active" {
			return nil, ErrAdminStatusProtected
		}
	}

	if strings.TrimSpace(input.Username) != "" {
		username, err := normalizeAndValidateUsername(input.Username)
		if err != nil {
			return nil, err
		}
		if existing.Username == "admin" && username != "admin" {
			return nil, ErrAdminUsernameProtected
		}
		if username != existing.Username {
			dup, err := s.repo.GetByUsername(ctx, username)
			if err == nil && dup != nil && dup.ID != existing.ID {
				return nil, ErrConflict
			} else if err != nil && !errors.Is(err, ErrNotFound) {
				return nil, err
			}
			existing.Username = username
		}
	}

	existing.DisplayName = displayName
	existing.RoleID = input.RoleID
	existing.Status = status
	existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, id)
}

func (s *Service) ResetPassword(ctx context.Context, id string, newPassword string) (*User, error) {
	if len(newPassword) < 6 {
		return nil, ErrInvalidPassword
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.isSystemUser(existing.Username) {
		return nil, ErrAdminUserProtected
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdatePassword(ctx, id, string(hashed), now); err != nil {
		return nil, err
	}

	return s.markSystem(existing), nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if s.isSystemUser(existing.Username) {
		return ErrAdminUserProtected
	}

	return s.repo.Delete(ctx, id)
}
