package user

import "github.com/kansoft-cloud/aenode/internal/modules/role"

type User struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	DisplayName  string     `json:"display_name"`
	RoleID       string     `json:"role_id"`
	Status       string     `json:"status"`
	IsSystem     bool       `json:"is_system"`
	CreatedAt    string     `json:"created_at"`
	UpdatedAt    string     `json:"updated_at"`
	Role         *role.Role `json:"role,omitempty"`
}
