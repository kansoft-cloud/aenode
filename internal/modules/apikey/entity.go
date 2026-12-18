package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrAPIKeyNotFound = errors.New("api key not found")
	ErrAPIKeyRevoked  = errors.New("api key is revoked or expired")
)

type APIKey struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	KeyHash     string            `json:"key_hash"`
	KeyPrefix   string            `json:"key_prefix"`
	Permissions map[string]string `json:"permissions"`
	Metadata    map[string]any    `json:"metadata"`
	ExpiresAt   *string           `json:"expires_at"`
	LastUsedAt  *string           `json:"last_used_at"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
	RevokedAt   *string           `json:"revoked_at"`
}

func (k *APIKey) IsActive() bool {
	if k.RevokedAt != nil && *k.RevokedAt != "" {
		return false
	}
	if k.ExpiresAt != nil && *k.ExpiresAt != "" {
		exp, err := time.Parse(time.RFC3339, *k.ExpiresAt)
		if err == nil && time.Now().UTC().After(exp) {
			return false
		}
	}
	return true
}

func (k *APIKey) ControllerID() string {
	if k.Metadata == nil {
		return ""
	}
	if cid, ok := k.Metadata["controller_id"].(string); ok {
		return cid
	}
	return ""
}

func GenerateKey() (rawKey string, prefix string, hash string, err error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", "", fmt.Errorf("generate random bytes: %w", err)
	}
	rawKey = "ak_" + hex.EncodeToString(bytes)
	prefix = rawKey[:8]
	hash = HashKey(rawKey)
	return rawKey, prefix, hash, nil
}

func HashKey(key string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(key)))
	return hex.EncodeToString(sum[:])
}

func ParsePermissions(raw string) map[string]string {
	perms := make(map[string]string)
	if raw == "" {
		return perms
	}
	_ = json.Unmarshal([]byte(raw), &perms)
	return perms
}

func FormatPermissions(perms map[string]string) string {
	if perms == nil || len(perms) == 0 {
		return "{}"
	}
	b, err := json.Marshal(perms)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func ParseMetadata(raw string) map[string]any {
	meta := make(map[string]any)
	if raw == "" {
		return meta
	}
	_ = json.Unmarshal([]byte(raw), &meta)
	return meta
}

func FormatMetadata(meta map[string]any) string {
	if meta == nil || len(meta) == 0 {
		return "{}"
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return "{}"
	}
	return string(b)
}
