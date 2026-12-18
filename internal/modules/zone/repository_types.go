package zone

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/dbutil"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

func (r *sqlRepository) ListZoneTypes(ctx context.Context, cursor string, limit int, search string) ([]*ZoneType, error) {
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
		FROM zone_types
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

	var list []*ZoneType
	for rows.Next() {
		var zt ZoneType
		if err := rows.Scan(&zt.ID, &zt.Name, &zt.Description, &zt.DisplayOrder, &zt.CreatedAt, &zt.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &zt)
	}
	if list == nil {
		list = []*ZoneType{}
	}

	return list, rows.Err()
}

func (r *sqlRepository) GetZoneTypeByID(ctx context.Context, id string) (*ZoneType, error) {
	query := `SELECT id, name, description, display_order, created_at, updated_at FROM zone_types WHERE id = ?`
	var zt ZoneType
	err := r.db.QueryRowContext(ctx, query, id).Scan(&zt.ID, &zt.Name, &zt.Description, &zt.DisplayOrder, &zt.CreatedAt, &zt.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &zt, nil
}

func (r *sqlRepository) GetZoneTypeByName(ctx context.Context, name string) (*ZoneType, error) {
	query := `SELECT id, name, description, display_order, created_at, updated_at FROM zone_types WHERE name = ? COLLATE NOCASE`
	var zt ZoneType
	err := r.db.QueryRowContext(ctx, query, name).Scan(&zt.ID, &zt.Name, &zt.Description, &zt.DisplayOrder, &zt.CreatedAt, &zt.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &zt, nil
}

func (r *sqlRepository) CreateZoneType(ctx context.Context, zt *ZoneType) error {
	query := `INSERT INTO zone_types (id, name, description, display_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, zt.ID, zt.Name, zt.Description, zt.DisplayOrder, zt.CreatedAt, zt.UpdatedAt)
	return err
}

func (r *sqlRepository) NextZoneTypeDisplayOrder(ctx context.Context) (int, error) {
	return dbutil.NextDisplayOrder(ctx, r.db, "zone_types")
}

func (r *sqlRepository) UpdateZoneTypeOrder(ctx context.Context, ids []string, updatedAt string) error {
	return dbutil.UpdateDisplayOrder(ctx, r.db, "zone_types", ids, updatedAt, ErrInvalidOrderIDs)
}

func (r *sqlRepository) UpdateZoneType(ctx context.Context, zt *ZoneType) error {
	query := `UPDATE zone_types SET name = ?, description = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, zt.Name, zt.Description, zt.UpdatedAt, zt.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) DeleteZoneType(ctx context.Context, id string) error {
	query := `DELETE FROM zone_types WHERE id = ?`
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
