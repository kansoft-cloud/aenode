package dbutil

import (
	"context"
	"database/sql"
	"fmt"
)

var allowedOrderTables = map[string]bool{
	"zone_types":       true,
	"device_types":     true,
	"controller_types": true,
}

func NextDisplayOrder(ctx context.Context, db *sql.DB, table string) (int, error) {
	if !allowedOrderTables[table] {
		return 0, fmt.Errorf("unsupported order table: %s", table)
	}
	var next int
	query := fmt.Sprintf("SELECT COALESCE(MAX(display_order), -1) + 1 FROM %s", table)
	if err := db.QueryRowContext(ctx, query).Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func UpdateDisplayOrder(ctx context.Context, db *sql.DB, table string, ids []string, updatedAt string, invalidErr error) error {
	if !allowedOrderTables[table] {
		return fmt.Errorf("unsupported order table: %s", table)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, fmt.Sprintf("SELECT id FROM %s ORDER BY display_order ASC, id DESC", table))
	if err != nil {
		return err
	}
	existingOrder := make([]string, 0)
	existingSet := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		existingOrder = append(existingOrder, id)
		existingSet[id] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] || !existingSet[id] {
			return invalidErr
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, fmt.Sprintf("UPDATE %s SET display_order = ?, updated_at = ? WHERE id = ?", table))
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range ids {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id); err != nil {
			return err
		}
	}

	nextIdx := len(ids)
	for _, id := range existingOrder {
		if seen[id] {
			continue
		}
		if _, err := stmt.ExecContext(ctx, nextIdx, updatedAt, id); err != nil {
			return err
		}
		nextIdx++
	}

	return tx.Commit()
}
