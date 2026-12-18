package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountDisabled    = errors.New("account is disabled")
	ErrInvalidPassword    = errors.New("password must be at least 6 characters")
	ErrDisplayNameRequired = errors.New("display name is required")
)

type AuthResult struct {
	Token string     `json:"token"`
	User  *user.User `json:"user"`
}

type Service struct {
	userRepo  user.Repository
	jwtSecret string
}

func NewService(userRepo user.Repository, jwtSecret string) *Service {
	return &Service{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

func (s *Service) Login(ctx context.Context, username, password string) (*AuthResult, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	u, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	if u.Status != "active" {
		return nil, ErrAccountDisabled
	}

	// 30 days token expiry for local edge node
	expirationTime := time.Now().Add(30 * 24 * time.Hour)
	claims := &middleware.Claims{
		UserID:   u.ID,
		Username: u.Username,
		RoleID:   u.RoleID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		Token: tokenString,
		User:  u,
	}, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return ErrInvalidPassword
	}

	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(oldPassword)); err != nil {
		return ErrInvalidCredentials
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	return s.userRepo.UpdatePassword(ctx, userID, string(hashed), now)
}

func (s *Service) UpdateProfile(ctx context.Context, userID, displayName string) (*user.User, error) {
	trimmed := strings.TrimSpace(displayName)
	if trimmed == "" {
		return nil, ErrDisplayNameRequired
	}

	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	u.DisplayName = trimmed
	u.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.userRepo.Update(ctx, u); err != nil {
		return nil, err
	}

	return s.userRepo.GetByID(ctx, userID)
}
