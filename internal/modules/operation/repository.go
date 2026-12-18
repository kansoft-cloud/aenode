package operation

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type Repository interface {
	ListOperationDevices(ctx context.Context, zoneID, search, cursor string, limit int) ([]*OperationDeviceItem, error)
	ListPointsByDeviceIDs(ctx context.Context, deviceIDs []string) (map[string][]*PointRef, error)
}

type sqlRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

func (r *sqlRepository) ListOperationDevices(ctx context.Context, zoneID, search, cursor string, limit int) ([]*OperationDeviceItem, error) {
	query := `
		SELECT d.id, d.name, d.description, d.is_enabled, d.display_order,
		       dt.id AS type_id, dt.name AS type_name,
		       z.id AS zone_id, z.name AS zone_name,
		       c.id AS ctrl_id, c.name AS ctrl_name, c.code AS ctrl_code,
		       c.is_enabled AS ctrl_is_enabled, c.is_online AS ctrl_is_online,
		       pc.id AS pc_id, pc.name AS pc_name, pc.code AS pc_code, pc.role AS pc_role,
		       pc.data_type AS pc_data_type, pc.unit AS pc_unit, pc.last_value AS pc_last_val, pc.config AS pc_config,
		       pf.id AS pf_id, pf.name AS pf_name, pf.code AS pf_code, pf.role AS pf_role,
		       pf.data_type AS pf_data_type, pf.unit AS pf_unit, pf.last_value AS pf_last_val, pf.config AS pf_config
		FROM devices d
		LEFT JOIN device_types dt ON d.type_id = dt.id
		LEFT JOIN zones z ON d.zone_id = z.id
		LEFT JOIN io_points pc ON d.primary_command_io_point_id = pc.id
		LEFT JOIN io_points pf ON d.primary_feedback_io_point_id = pf.id
		LEFT JOIN controllers c ON c.id = COALESCE(
			pc.controller_id,
			pf.controller_id,
			(SELECT controller_id FROM io_points WHERE device_id = d.id LIMIT 1)
		)
		WHERE 1=1
	`

	var args []any
	if zoneID != "" {
		query += " AND d.zone_id = ?"
		args = append(args, zoneID)
	}
	if search != "" {
		query += " AND (d.name LIKE ? OR d.description LIKE ?)"
		pat := "%" + search + "%"
		args = append(args, pat, pat)
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			query += " AND (d.display_order > ? OR (d.display_order = ? AND d.id < ?))"
			args = append(args, order, order, id)
		} else {
			query += " AND d.id < ?"
			args = append(args, cursor)
		}
	}
	query += " ORDER BY d.display_order ASC, d.id DESC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit+1)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query operation devices: %w", err)
	}
	defer rows.Close()

	var items []*OperationDeviceItem
	for rows.Next() {
		var item OperationDeviceItem
		var desc, typeID, typeName, zoneIDStr, zoneName sql.NullString
		var ctrlID, ctrlName, ctrlCode sql.NullString
		var ctrlIsEnabled, ctrlIsOnline sql.NullInt64
		var pcID, pcName, pcCode, pcRole, pcDataType, pcUnit, pcLastVal, pcConfig sql.NullString
		var pfID, pfName, pfCode, pfRole, pfDataType, pfUnit, pfLastVal, pfConfig sql.NullString
		var isEnabledInt int

		err := rows.Scan(
			&item.ID, &item.Name, &desc, &isEnabledInt, &item.DisplayOrder,
			&typeID, &typeName,
			&zoneIDStr, &zoneName,
			&ctrlID, &ctrlName, &ctrlCode, &ctrlIsEnabled, &ctrlIsOnline,
			&pcID, &pcName, &pcCode, &pcRole, &pcDataType, &pcUnit, &pcLastVal, &pcConfig,
			&pfID, &pfName, &pfCode, &pfRole, &pfDataType, &pfUnit, &pfLastVal, &pfConfig,
		)
		if err != nil {
			return nil, fmt.Errorf("scan operation device: %w", err)
		}

		item.IsEnabled = isEnabledInt == 1
		if desc.Valid {
			item.Description = &desc.String
		}
		if typeID.Valid && typeName.Valid {
			item.Type = &DeviceTypeRef{ID: typeID.String, Name: typeName.String}
		}
		if zoneIDStr.Valid && zoneName.Valid {
			item.Zone = &DeviceZoneRef{ID: zoneIDStr.String, Name: zoneName.String}
		}

		ctrlEnabled := false
		ctrlOnline := false
		if ctrlID.Valid && ctrlName.Valid {
			ctrlEnabled = ctrlIsEnabled.Valid && ctrlIsEnabled.Int64 == 1
			ctrlOnline = ctrlIsOnline.Valid && ctrlIsOnline.Int64 == 1
			var cc *string
			if ctrlCode.Valid {
				cc = &ctrlCode.String
			}
			item.Controller = &DeviceControllerRef{
				ID:        ctrlID.String,
				Name:      ctrlName.String,
				Code:      cc,
				IsEnabled: ctrlEnabled,
				IsOnline:  ctrlOnline,
			}
		}

		item.IsOnline = item.IsEnabled && ctrlEnabled && ctrlOnline

		if pcID.Valid && pcName.Valid {
			var u, cfg *string
			if pcUnit.Valid {
				u = &pcUnit.String
			}
			if pcConfig.Valid && pcConfig.String != "" && pcConfig.String != "{}" {
				cfg = &pcConfig.String
			}
			var val any
			if pcLastVal.Valid {
				val = pcLastVal.String
			}
			item.PrimaryControl = &PointRef{
				ID:       pcID.String,
				Name:     pcName.String,
				Code:     pcCode.String,
				Role:     pcRole.String,
				DataType: pcDataType.String,
				Unit:     u,
				Value:    val,
				Config:   cfg,
			}
		}

		if pfID.Valid && pfName.Valid {
			var u, cfg *string
			if pfUnit.Valid {
				u = &pfUnit.String
			}
			if pfConfig.Valid && pfConfig.String != "" && pfConfig.String != "{}" {
				cfg = &pfConfig.String
			}
			var val any
			if pfLastVal.Valid {
				val = pfLastVal.String
			}
			item.PrimaryState = &PointRef{
				ID:       pfID.String,
				Name:     pfName.String,
				Code:     pfCode.String,
				Role:     pfRole.String,
				DataType: pfDataType.String,
				Unit:     u,
				Value:    val,
				Config:   cfg,
			}
		}

		item.OtherPoints = make([]*PointRef, 0)
		items = append(items, &item)
	}

	return items, rows.Err()
}

func (r *sqlRepository) ListPointsByDeviceIDs(ctx context.Context, deviceIDs []string) (map[string][]*PointRef, error) {
	result := make(map[string][]*PointRef)
	if len(deviceIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(deviceIDs))
	args := make([]any, len(deviceIDs))
	for i, id := range deviceIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, device_id, code, name, role, data_type, unit, last_value, config
		FROM io_points
		WHERE device_id IN (%s)
		ORDER BY code ASC
	`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query points by device ids: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pt PointRef
		var devID, unit, lastVal, cfg sql.NullString
		err := rows.Scan(&pt.ID, &devID, &pt.Code, &pt.Name, &pt.Role, &pt.DataType, &unit, &lastVal, &cfg)
		if err != nil {
			return nil, fmt.Errorf("scan point: %w", err)
		}
		if unit.Valid {
			pt.Unit = &unit.String
		}
		if lastVal.Valid {
			pt.Value = lastVal.String
		}
		if cfg.Valid && cfg.String != "" && cfg.String != "{}" {
			pt.Config = &cfg.String
		}

		if devID.Valid {
			result[devID.String] = append(result[devID.String], &pt)
		}
	}

	return result, rows.Err()
}
