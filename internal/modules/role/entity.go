package role

import (
	"encoding/json"
)

type Role struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description *string           `json:"description"`
	Permissions map[string]string `json:"permissions"`
	IsSystem    bool              `json:"is_system"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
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
	bytes, err := json.Marshal(perms)
	if err != nil {
		return "{}"
	}
	return string(bytes)
}
