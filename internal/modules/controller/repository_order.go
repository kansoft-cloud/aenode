package controller

import (
	"context"
	"database/sql"
	"errors"
)

func (r *sqlRepository) NextControllerDisplayOrder(ctx context.Context) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM controllers").Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (r *sqlRepository) ListControllerOrder(ctx context.Context) ([]*ControllerOrderItem, error) {
	query := `
		SELECT c.id, c.code, c.name, c.is_enabled, c.is_online, c.simulation_mode, c.display_order,
		       c.type_id, ct.name AS type_name,
		       c.zone_id, z.name AS zone_name
		FROM controllers c
		LEFT JOIN controller_types ct ON c.type_id = ct.id
		LEFT JOIN zones z ON c.zone_id = z.id
		ORDER BY c.display_order ASC, c.id DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*ControllerOrderItem, 0)
	for rows.Next() {
		var item ControllerOrderItem
		var isEnabledInt, isOnlineInt, simModeInt int
		var typeID, typeName, zoneID, zoneName sql.NullString
		if err := rows.Scan(
			&item.ID, &item.Code, &item.Name, &isEnabledInt, &isOnlineInt, &simModeInt, &item.DisplayOrder,
			&typeID, &typeName, &zoneID, &zoneName,
		); err != nil {
			return nil, err
		}
		item.IsEnabled = isEnabledInt == 1
		item.IsOnline = isOnlineInt == 1
		item.SimulationMode = simModeInt == 1
		if typeID.Valid && typeName.Valid {
			item.Type = &ControllerTypeRef{ID: typeID.String, Name: typeName.String}
		}
		if zoneID.Valid && zoneName.Valid {
			item.Zone = &ControllerZoneRef{ID: zoneID.String, Name: zoneName.String}
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

var ErrInvalidOrderIDs = errors.New("invalid controller order ids")

func (r *sqlRepository) UpdateControllerOrder(ctx context.Context, controllerIDs []string, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id FROM controllers ORDER BY display_order ASC, id DESC")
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

	seen := make(map[string]bool, len(controllerIDs))
	for _, id := range controllerIDs {
		if id == "" || seen[id] || !existingSet[id] {
			return ErrInvalidOrderIDs
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE controllers SET display_order = ?, updated_at = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range controllerIDs {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id); err != nil {
			return err
		}
	}

	nextIdx := len(controllerIDs)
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
