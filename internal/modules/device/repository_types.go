package device

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/dbutil"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

func (r *sqlRepository) ListDeviceTypes(ctx context.Context, cursor string, limit int, search string) ([]*DeviceType, error) {
	if limit < 1 || limit > response.MaxCursorLimit {
		limit = response.DefaultCursorLimit
	}

	whereClause := "1=1"
	args := []any{}
	if search != "" {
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
		FROM device_types
		WHERE %s
		ORDER BY display_order ASC, id DESC
		LIMIT ?
	`, whereClause)
	queryArgs := append(args, limit+1)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*DeviceType, 0)
	for rows.Next() {
		var dt DeviceType
		var desc sql.NullString
		if err := rows.Scan(&dt.ID, &dt.Name, &desc, &dt.DisplayOrder, &dt.CreatedAt, &dt.UpdatedAt); err != nil {
			return nil, err
		}
		if desc.Valid {
			dt.Description = &desc.String
		}
		list = append(list, &dt)
	}
	return list, rows.Err()
}

func (r *sqlRepository) GetDeviceTypeByID(ctx context.Context, id string) (*DeviceType, error) {
	var dt DeviceType
	var desc sql.NullString
	query := "SELECT id, name, description, display_order, created_at, updated_at FROM device_types WHERE id = ?"
	err := r.db.QueryRowContext(ctx, query, id).Scan(&dt.ID, &dt.Name, &desc, &dt.DisplayOrder, &dt.CreatedAt, &dt.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desc.Valid {
		dt.Description = &desc.String
	}
	return &dt, nil
}

func (r *sqlRepository) GetDeviceTypeByName(ctx context.Context, name string) (*DeviceType, error) {
	var dt DeviceType
	var desc sql.NullString
	query := "SELECT id, name, description, display_order, created_at, updated_at FROM device_types WHERE LOWER(name) = LOWER(?)"
	err := r.db.QueryRowContext(ctx, query, name).Scan(&dt.ID, &dt.Name, &desc, &dt.DisplayOrder, &dt.CreatedAt, &dt.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desc.Valid {
		dt.Description = &desc.String
	}
	return &dt, nil
}

func (r *sqlRepository) CreateDeviceType(ctx context.Context, dt *DeviceType) error {
	query := "INSERT INTO device_types (id, name, description, display_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)"
	_, err := r.db.ExecContext(ctx, query, dt.ID, dt.Name, dt.Description, dt.DisplayOrder, dt.CreatedAt, dt.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (r *sqlRepository) NextDeviceTypeDisplayOrder(ctx context.Context) (int, error) {
	return dbutil.NextDisplayOrder(ctx, r.db, "device_types")
}

func (r *sqlRepository) UpdateDeviceTypeOrder(ctx context.Context, ids []string, updatedAt string) error {
	return dbutil.UpdateDisplayOrder(ctx, r.db, "device_types", ids, updatedAt, ErrInvalidOrderIDs)
}

func (r *sqlRepository) UpdateDeviceType(ctx context.Context, dt *DeviceType) error {
	query := "UPDATE device_types SET name = ?, description = ?, updated_at = ? WHERE id = ?"
	res, err := r.db.ExecContext(ctx, query, dt.Name, dt.Description, dt.UpdatedAt, dt.ID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrConflict
		}
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) DeleteDeviceType(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM device_types WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
