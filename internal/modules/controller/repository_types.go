package controller

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/dbutil"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

func (r *sqlRepository) ListControllerTypes(ctx context.Context, cursor string, limit int, search string) ([]*ControllerType, error) {
	if limit < 1 || limit > response.MaxCursorLimit {
		limit = response.DefaultCursorLimit
	}

	whereClause := "1=1"
	var args []any
	if search = strings.TrimSpace(search); search != "" {
		whereClause += " AND (name LIKE ? OR description LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			whereClause += " AND (display_order > ? OR (display_order = ? AND id < ?))"
			args = append(args, order, order, id)
		} else {
			whereClause += " AND id < ?"
			args = append(args, cursor)
		}
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, display_order, created_at, updated_at
		FROM controller_types
		WHERE %s
		ORDER BY display_order ASC, id DESC
		LIMIT ?
	`, whereClause)
	args = append(args, limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*ControllerType
	for rows.Next() {
		var ct ControllerType
		var desc sql.NullString
		if err := rows.Scan(&ct.ID, &ct.Name, &desc, &ct.DisplayOrder, &ct.CreatedAt, &ct.UpdatedAt); err != nil {
			return nil, err
		}
		if desc.Valid {
			ct.Description = &desc.String
		}
		list = append(list, &ct)
	}
	if list == nil {
		list = []*ControllerType{}
	}

	return list, rows.Err()
}

func (r *sqlRepository) GetControllerTypeByID(ctx context.Context, id string) (*ControllerType, error) {
	query := `SELECT id, name, description, display_order, created_at, updated_at FROM controller_types WHERE id = ?`
	var ct ControllerType
	var desc sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(&ct.ID, &ct.Name, &desc, &ct.DisplayOrder, &ct.CreatedAt, &ct.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desc.Valid {
		ct.Description = &desc.String
	}
	return &ct, nil
}

func (r *sqlRepository) GetControllerTypeByName(ctx context.Context, name string) (*ControllerType, error) {
	query := `SELECT id, name, description, display_order, created_at, updated_at FROM controller_types WHERE name = ? COLLATE NOCASE`
	var ct ControllerType
	var desc sql.NullString
	err := r.db.QueryRowContext(ctx, query, name).Scan(&ct.ID, &ct.Name, &desc, &ct.DisplayOrder, &ct.CreatedAt, &ct.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desc.Valid {
		ct.Description = &desc.String
	}
	return &ct, nil
}

func (r *sqlRepository) CreateControllerType(ctx context.Context, ct *ControllerType) error {
	query := `INSERT INTO controller_types (id, name, description, display_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, ct.ID, ct.Name, ct.Description, ct.DisplayOrder, ct.CreatedAt, ct.UpdatedAt)
	return err
}

func (r *sqlRepository) NextControllerTypeDisplayOrder(ctx context.Context) (int, error) {
	return dbutil.NextDisplayOrder(ctx, r.db, "controller_types")
}

func (r *sqlRepository) UpdateControllerTypeOrder(ctx context.Context, ids []string, updatedAt string) error {
	return dbutil.UpdateDisplayOrder(ctx, r.db, "controller_types", ids, updatedAt, ErrInvalidOrderIDs)
}

func (r *sqlRepository) UpdateControllerType(ctx context.Context, ct *ControllerType) error {
	query := `UPDATE controller_types SET name = ?, description = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, ct.Name, ct.Description, ct.UpdatedAt, ct.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) DeleteControllerType(ctx context.Context, id string) error {
	query := `DELETE FROM controller_types WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
