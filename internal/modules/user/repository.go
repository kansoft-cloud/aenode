package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/role"
)

var (
	ErrNotFound = errors.New("user not found")
	ErrConflict = errors.New("username already exists")
)

type Repository interface {
	GetByID(ctx context.Context, id string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, cursor string, limit int, search string) ([]*User, error)
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error
	UpdatePassword(ctx context.Context, id string, passwordHash string, updatedAt string) error
	Delete(ctx context.Context, id string) error
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (repo *sqliteRepository) GetByID(ctx context.Context, id string) (*User, error) {
	query := `
		SELECT u.id, u.username, u.password_hash, u.display_name, u.role_id, u.status, u.created_at, u.updated_at,
		       r.id, r.name, r.description, r.permissions, r.is_system, r.created_at, r.updated_at
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		WHERE u.id = ?
	`
	row := repo.db.QueryRowContext(ctx, query, id)

	var u User
	var r role.Role
	var roleID, roleName, rolePermRaw, roleCreatedAt, roleUpdatedAt sql.NullString
	var roleDesc sql.NullString
	var roleIsSystem sql.NullInt64

	err := row.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.RoleID, &u.Status, &u.CreatedAt, &u.UpdatedAt,
		&roleID, &roleName, &roleDesc, &rolePermRaw, &roleIsSystem, &roleCreatedAt, &roleUpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan user by id: %w", err)
	}

	if roleID.Valid {
		r.ID = roleID.String
		r.Name = roleName.String
		if roleDesc.Valid {
			desc := roleDesc.String
			r.Description = &desc
		}
		r.Permissions = role.ParsePermissions(rolePermRaw.String)
		r.IsSystem = roleIsSystem.Int64 == 1
		r.CreatedAt = roleCreatedAt.String
		r.UpdatedAt = roleUpdatedAt.String
		u.Role = &r
	}

	return &u, nil
}

func (repo *sqliteRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	query := `
		SELECT u.id, u.username, u.password_hash, u.display_name, u.role_id, u.status, u.created_at, u.updated_at,
		       r.id, r.name, r.description, r.permissions, r.is_system, r.created_at, r.updated_at
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		WHERE u.username = ?
	`
	row := repo.db.QueryRowContext(ctx, query, username)

	var u User
	var r role.Role
	var roleID, roleName, rolePermRaw, roleCreatedAt, roleUpdatedAt sql.NullString
	var roleDesc sql.NullString
	var roleIsSystem sql.NullInt64

	err := row.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.RoleID, &u.Status, &u.CreatedAt, &u.UpdatedAt,
		&roleID, &roleName, &roleDesc, &rolePermRaw, &roleIsSystem, &roleCreatedAt, &roleUpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan user by username: %w", err)
	}

	if roleID.Valid {
		r.ID = roleID.String
		r.Name = roleName.String
		if roleDesc.Valid {
			desc := roleDesc.String
			r.Description = &desc
		}
		r.Permissions = role.ParsePermissions(rolePermRaw.String)
		r.IsSystem = roleIsSystem.Int64 == 1
		r.CreatedAt = roleCreatedAt.String
		r.UpdatedAt = roleUpdatedAt.String
		u.Role = &r
	}

	return &u, nil
}

func (repo *sqliteRepository) List(ctx context.Context, cursor string, limit int, search string) ([]*User, error) {
	args := []any{}
	whereClause := "1=1"
	if search = strings.TrimSpace(search); search != "" {
		whereClause += " AND (u.username LIKE ? OR u.display_name LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if cursor != "" {
		whereClause += " AND u.id < ?"
		args = append(args, cursor)
	}
	whereSQL := "WHERE " + whereClause
	limitSQL := ""
	if limit > 0 {
		limitSQL = "LIMIT ?"
		args = append(args, limit+1)
	}
	query := fmt.Sprintf(`
		SELECT u.id, u.username, u.password_hash, u.display_name, u.role_id, u.status, u.created_at, u.updated_at,
		       r.id, r.name, r.description, r.permissions, r.is_system, r.created_at, r.updated_at
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		%s
		ORDER BY u.id DESC
		%s
	`, whereSQL, limitSQL)
	rows, err := repo.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var list []*User
	for rows.Next() {
		var u User
		var r role.Role
		var roleID, roleName, rolePermRaw, roleCreatedAt, roleUpdatedAt sql.NullString
		var roleDesc sql.NullString
		var roleIsSystem sql.NullInt64

		err := rows.Scan(
			&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.RoleID, &u.Status, &u.CreatedAt, &u.UpdatedAt,
			&roleID, &roleName, &roleDesc, &rolePermRaw, &roleIsSystem, &roleCreatedAt, &roleUpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan user item: %w", err)
		}

		if roleID.Valid {
			r.ID = roleID.String
			r.Name = roleName.String
			if roleDesc.Valid {
				desc := roleDesc.String
				r.Description = &desc
			}
			r.Permissions = role.ParsePermissions(rolePermRaw.String)
			r.IsSystem = roleIsSystem.Int64 == 1
			r.CreatedAt = roleCreatedAt.String
			r.UpdatedAt = roleUpdatedAt.String
			u.Role = &r
		}

		list = append(list, &u)
	}

	return list, rows.Err()
}

func (repo *sqliteRepository) Create(ctx context.Context, u *User) error {
	query := `INSERT INTO users (id, username, password_hash, display_name, role_id, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := repo.db.ExecContext(ctx, query, u.ID, u.Username, u.PasswordHash, u.DisplayName, u.RoleID, u.Status, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (repo *sqliteRepository) Update(ctx context.Context, u *User) error {
	query := `UPDATE users SET username = ?, display_name = ?, role_id = ?, status = ?, updated_at = ? WHERE id = ?`
	res, err := repo.db.ExecContext(ctx, query, u.Username, u.DisplayName, u.RoleID, u.Status, u.UpdatedAt, u.ID)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *sqliteRepository) UpdatePassword(ctx context.Context, id string, passwordHash string, updatedAt string) error {
	query := `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`
	res, err := repo.db.ExecContext(ctx, query, passwordHash, updatedAt, id)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *sqliteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = ?`
	res, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
