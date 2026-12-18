package role

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound = errors.New("role not found")
	ErrConflict = errors.New("role name already exists")
)

type Repository interface {
	GetByID(ctx context.Context, id string) (*Role, error)
	GetByName(ctx context.Context, name string) (*Role, error)
	List(ctx context.Context, cursor string, limit int, search string) ([]*Role, error)
	Create(ctx context.Context, r *Role) error
	Update(ctx context.Context, r *Role) error
	Delete(ctx context.Context, id string) error
	CountUsersByRoleID(ctx context.Context, roleID string) (int, error)
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (repo *sqliteRepository) GetByID(ctx context.Context, id string) (*Role, error) {
	query := `SELECT id, name, description, permissions, is_system, created_at, updated_at FROM roles WHERE id = ?`
	row := repo.db.QueryRowContext(ctx, query, id)

	var r Role
	var permRaw string
	var isSystemInt int
	if err := row.Scan(&r.ID, &r.Name, &r.Description, &permRaw, &isSystemInt, &r.CreatedAt, &r.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan role: %w", err)
	}

	r.Permissions = ParsePermissions(permRaw)
	r.IsSystem = isSystemInt == 1
	return &r, nil
}

func (repo *sqliteRepository) GetByName(ctx context.Context, name string) (*Role, error) {
	query := `SELECT id, name, description, permissions, is_system, created_at, updated_at FROM roles WHERE name = ?`
	row := repo.db.QueryRowContext(ctx, query, name)

	var r Role
	var permRaw string
	var isSystemInt int
	if err := row.Scan(&r.ID, &r.Name, &r.Description, &permRaw, &isSystemInt, &r.CreatedAt, &r.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan role: %w", err)
	}

	r.Permissions = ParsePermissions(permRaw)
	r.IsSystem = isSystemInt == 1
	return &r, nil
}

func (repo *sqliteRepository) List(ctx context.Context, cursor string, limit int, search string) ([]*Role, error) {
	args := []any{}
	whereClause := "1=1"
	if search = strings.TrimSpace(search); search != "" {
		whereClause += " AND (name LIKE ? OR description LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if cursor != "" {
		whereClause += " AND id < ?"
		args = append(args, cursor)
	}
	whereSQL := "WHERE " + whereClause
	limitSQL := ""
	if limit > 0 {
		limitSQL = "LIMIT ?"
		args = append(args, limit+1)
	}
	query := fmt.Sprintf(`SELECT id, name, description, permissions, is_system, created_at, updated_at FROM roles %s ORDER BY id DESC %s`, whereSQL, limitSQL)
	rows, err := repo.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	var list []*Role
	for rows.Next() {
		var r Role
		var permRaw string
		var isSystemInt int
		if err := rows.Scan(&r.ID, &r.Name, &r.Description, &permRaw, &isSystemInt, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan role item: %w", err)
		}
		r.Permissions = ParsePermissions(permRaw)
		r.IsSystem = isSystemInt == 1
		list = append(list, &r)
	}

	return list, rows.Err()
}

func (repo *sqliteRepository) Create(ctx context.Context, r *Role) error {
	query := `INSERT INTO roles (id, name, description, permissions, is_system, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	isSys := 0
	if r.IsSystem {
		isSys = 1
	}
	permStr := FormatPermissions(r.Permissions)

	_, err := repo.db.ExecContext(ctx, query, r.ID, r.Name, r.Description, permStr, isSys, r.CreatedAt, r.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert role: %w", err)
	}
	return nil
}

func (repo *sqliteRepository) Update(ctx context.Context, r *Role) error {
	query := `UPDATE roles SET name = ?, description = ?, permissions = ?, updated_at = ? WHERE id = ?`
	permStr := FormatPermissions(r.Permissions)

	res, err := repo.db.ExecContext(ctx, query, r.Name, r.Description, permStr, r.UpdatedAt, r.ID)
	if err != nil {
		return fmt.Errorf("update role: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *sqliteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM roles WHERE id = ?`
	res, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete role: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *sqliteRepository) CountUsersByRoleID(ctx context.Context, roleID string) (int, error) {
	query := `SELECT COUNT(*) FROM users WHERE role_id = ?`
	var count int
	if err := repo.db.QueryRowContext(ctx, query, roleID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count users by role: %w", err)
	}
	return count, nil
}
