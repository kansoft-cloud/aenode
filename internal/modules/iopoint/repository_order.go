package iopoint

import (
	"context"
)

func (r *sqlRepository) NextDisplayOrderByController(ctx context.Context, controllerID string) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM io_points WHERE controller_id = ?", controllerID).Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (r *sqlRepository) ListOrderByController(ctx context.Context, controllerID string) ([]*IOPointOrderItem, error) {
	query := `
		SELECT id, controller_id, code, name, role, display_order
		FROM io_points
		WHERE controller_id = ?
		ORDER BY display_order ASC, id DESC
	`
	rows, err := r.db.QueryContext(ctx, query, controllerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*IOPointOrderItem, 0)
	for rows.Next() {
		var item IOPointOrderItem
		if err := rows.Scan(&item.ID, &item.ControllerID, &item.Code, &item.Name, &item.Role, &item.DisplayOrder); err != nil {
			return nil, err
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

func (r *sqlRepository) UpdateOrderByController(ctx context.Context, controllerID string, pointIDs []string, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id FROM io_points WHERE controller_id = ? ORDER BY display_order ASC, id DESC", controllerID)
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

	seen := make(map[string]bool, len(pointIDs))
	for _, id := range pointIDs {
		if id == "" || seen[id] || !existingSet[id] {
			return ErrInvalidOrderIDs
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE io_points SET display_order = ?, updated_at = ? WHERE id = ? AND controller_id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range pointIDs {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id, controllerID); err != nil {
			return err
		}
	}

	nextIdx := len(pointIDs)
	for _, id := range existingOrder {
		if seen[id] {
			continue
		}
		if _, err := stmt.ExecContext(ctx, nextIdx, updatedAt, id, controllerID); err != nil {
			return err
		}
		nextIdx++
	}

	return tx.Commit()
}
