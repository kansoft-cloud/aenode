package apikey

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type CreateAPIKeyInput struct {
	Name        string
	Permissions map[string]string
	Metadata    map[string]any
	ExpiresAt   *string
}

type GeneratedAPIKey struct {
	Key    *APIKey
	RawKey string
}

func (s *Service) Create(ctx context.Context, input CreateAPIKeyInput) (*GeneratedAPIKey, error) {
	rawKey, prefix, hash, err := GenerateKey()
	if err != nil {
		return nil, err
	}

	id, _ := uuid.NewV7()
	now := time.Now().UTC().Format(time.RFC3339)

	perms := input.Permissions
	if perms == nil {
		perms = make(map[string]string)
	}

	meta := input.Metadata
	if meta == nil {
		meta = make(map[string]any)
	}

	key := &APIKey{
		ID:          id.String(),
		Name:        input.Name,
		KeyHash:     hash,
		KeyPrefix:   prefix,
		Permissions: perms,
		Metadata:    meta,
		ExpiresAt:   input.ExpiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, key); err != nil {
		return nil, err
	}

	return &GeneratedAPIKey{
		Key:    key,
		RawKey: rawKey,
	}, nil
}

func (s *Service) Validate(ctx context.Context, rawKey string) (*APIKey, error) {
	hash := HashKey(rawKey)
	key, err := s.repo.GetByHash(ctx, hash)
	if err != nil {
		return nil, err
	}
	if !key.IsActive() {
		return nil, ErrAPIKeyRevoked
	}
	_ = s.repo.UpdateLastUsed(ctx, key.ID)
	return key, nil
}

func (s *Service) List(ctx context.Context) ([]*APIKey, error) {
	return s.repo.List(ctx)
}

func (s *Service) Revoke(ctx context.Context, id string) error {
	return s.repo.Revoke(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
