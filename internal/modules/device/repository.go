package device

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
)

type Repository interface {
	ListDeviceTypes(ctx context.Context, cursor string, limit int, search string) ([]*DeviceType, error)
	GetDeviceTypeByID(ctx context.Context, id string) (*DeviceType, error)
	GetDeviceTypeByName(ctx context.Context, name string) (*DeviceType, error)
	CreateDeviceType(ctx context.Context, dt *DeviceType) error
	UpdateDeviceType(ctx context.Context, dt *DeviceType) error
	DeleteDeviceType(ctx context.Context, id string) error
	NextDeviceTypeDisplayOrder(ctx context.Context) (int, error)
	UpdateDeviceTypeOrder(ctx context.Context, ids []string, updatedAt string) error

	ListDevices(ctx context.Context, cursor string, limit int, search, typeID, zoneID string) ([]*Device, error)
	ListDeviceOrder(ctx context.Context) ([]*DeviceOrderItem, error)
	UpdateDeviceOrder(ctx context.Context, deviceIDs []string, updatedAt string) error
	NextDeviceDisplayOrder(ctx context.Context) (int, error)
	GetDeviceByID(ctx context.Context, id string) (*Device, error)
	CreateDevice(ctx context.Context, d *Device) error
	UpdateDevice(ctx context.Context, d *Device) error
	DeleteDevice(ctx context.Context, id string) error
}

type sqlRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

// --- Device Types ---


// --- Devices ---

const baseDeviceSelect = `
	SELECT d.id, d.name, d.description, d.type_id, d.zone_id, d.is_enabled,
	       d.display_order, d.primary_feedback_io_point_id, d.primary_command_io_point_id,
	       d.metadata, d.created_at, d.updated_at,
	       dt.name AS type_name,
	       z.name AS zone_name,
	       pf.name AS pf_name, pf.code AS pf_code, pf.role AS pf_role,
	       pc.name AS pc_name, pc.code AS pc_code, pc.role AS pc_role,
	       (SELECT COUNT(*) FROM io_points WHERE device_id = d.id) AS io_point_count
	FROM devices d
	LEFT JOIN device_types dt ON d.type_id = dt.id
	LEFT JOIN zones z ON d.zone_id = z.id
	LEFT JOIN io_points pf ON d.primary_feedback_io_point_id = pf.id
	LEFT JOIN io_points pc ON d.primary_command_io_point_id = pc.id
`

func scanDevice(scanner interface{ Scan(...any) error }) (*Device, error) {
	var d Device
	var desc, typeID, zoneID, pfID, pcID, meta sql.NullString
	var typeName, zoneName sql.NullString
	var pfName, pfCode, pfRole, pcName, pcCode, pcRole sql.NullString
	var isEnabledInt int

	err := scanner.Scan(
		&d.ID, &d.Name, &desc, &typeID, &zoneID, &isEnabledInt,
		&d.DisplayOrder, &pfID, &pcID,
		&meta, &d.CreatedAt, &d.UpdatedAt,
		&typeName, &zoneName,
		&pfName, &pfCode, &pfRole,
		&pcName, &pcCode, &pcRole,
		&d.IOPointCount,
	)
	if err != nil {
		return nil, err
	}

	d.IsEnabled = isEnabledInt == 1
	if desc.Valid {
		d.Description = &desc.String
	}
	if typeID.Valid {
		d.TypeID = &typeID.String
		if typeName.Valid {
			d.Type = &DeviceTypeRef{ID: *d.TypeID, Name: typeName.String}
		}
	}
	if zoneID.Valid {
		d.ZoneID = &zoneID.String
		if zoneName.Valid {
			d.Zone = &DeviceZoneRef{ID: *d.ZoneID, Name: zoneName.String}
		}
	}
	if pfID.Valid {
		d.PrimaryFeedbackIOPointID = &pfID.String
		if pfName.Valid {
			d.PrimaryFeedbackIOPoint = &DeviceIOPointRef{
				ID:   *d.PrimaryFeedbackIOPointID,
				Name: pfName.String,
				Code: pfCode.String,
				Role: pfRole.String,
			}
		}
	}
	if pcID.Valid {
		d.PrimaryCommandIOPointID = &pcID.String
		if pcName.Valid {
			d.PrimaryCommandIOPoint = &DeviceIOPointRef{
				ID:   *d.PrimaryCommandIOPointID,
				Name: pcName.String,
				Code: pcCode.String,
				Role: pcRole.String,
			}
		}
	}
	if meta.Valid {
		d.Metadata = &meta.String
	}

	return &d, nil
}

func (r *sqlRepository) ListDevices(ctx context.Context, cursor string, limit int, search, typeID, zoneID string) ([]*Device, error) {
	if limit < 1 || limit > response.MaxCursorLimit {
		limit = response.DefaultCursorLimit
	}

	whereClause := "1=1"
	args := []any{}
	if search != "" {
		whereClause += " AND (d.name LIKE ? OR d.description LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if typeID != "" {
		whereClause += " AND d.type_id = ?"
		args = append(args, typeID)
	}
	if zoneID != "" {
		whereClause += " AND d.zone_id = ?"
		args = append(args, zoneID)
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			whereClause += " AND (d.display_order > ? OR (d.display_order = ? AND d.id < ?))"
			args = append(args, order, order, id)
		} else {
			whereClause += " AND d.id < ?"
			args = append(args, cursor)
		}
	}

	query := fmt.Sprintf(`
		%s
		WHERE %s
		ORDER BY d.display_order ASC, d.id DESC
		LIMIT ?
	`, baseDeviceSelect, whereClause)
	queryArgs := append(args, limit+1)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*Device, 0)
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *sqlRepository) GetDeviceByID(ctx context.Context, id string) (*Device, error) {
	query := fmt.Sprintf("%s WHERE d.id = ?", baseDeviceSelect)
	d, err := scanDevice(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

func (r *sqlRepository) CreateDevice(ctx context.Context, d *Device) error {
	query := `
		INSERT INTO devices (
			id, name, description, type_id, zone_id, is_enabled,
			display_order, primary_feedback_io_point_id, primary_command_io_point_id,
			metadata, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	isEnabled := 0
	if d.IsEnabled {
		isEnabled = 1
	}
	_, err := r.db.ExecContext(ctx, query,
		d.ID, d.Name, d.Description, d.TypeID, d.ZoneID, isEnabled,
		d.DisplayOrder, d.PrimaryFeedbackIOPointID, d.PrimaryCommandIOPointID,
		d.Metadata, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (r *sqlRepository) UpdateDevice(ctx context.Context, d *Device) error {
	query := `
		UPDATE devices
		SET name = ?, description = ?, type_id = ?, zone_id = ?, is_enabled = ?,
		    display_order = ?, primary_feedback_io_point_id = ?,
		    primary_command_io_point_id = ?, metadata = ?, updated_at = ?
		WHERE id = ?
	`
	isEnabled := 0
	if d.IsEnabled {
		isEnabled = 1
	}
	res, err := r.db.ExecContext(ctx, query,
		d.Name, d.Description, d.TypeID, d.ZoneID, isEnabled,
		d.DisplayOrder, d.PrimaryFeedbackIOPointID,
		d.PrimaryCommandIOPointID, d.Metadata, d.UpdatedAt, d.ID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) DeleteDevice(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM devices WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) NextDeviceDisplayOrder(ctx context.Context) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM devices").Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (r *sqlRepository) ListDeviceOrder(ctx context.Context) ([]*DeviceOrderItem, error) {
	query := `
		SELECT d.id, d.name, d.is_enabled, d.display_order,
		       d.type_id, dt.name AS type_name,
		       d.zone_id, z.name AS zone_name,
		       (SELECT COUNT(*) FROM io_points WHERE device_id = d.id) AS io_point_count
		FROM devices d
		LEFT JOIN device_types dt ON d.type_id = dt.id
		LEFT JOIN zones z ON d.zone_id = z.id
		ORDER BY d.display_order ASC, d.id DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*DeviceOrderItem, 0)
	for rows.Next() {
		var item DeviceOrderItem
		var isEnabledInt int
		var typeID, typeName, zoneID, zoneName sql.NullString
		if err := rows.Scan(
			&item.ID, &item.Name, &isEnabledInt, &item.DisplayOrder,
			&typeID, &typeName, &zoneID, &zoneName, &item.IOPointCount,
		); err != nil {
			return nil, err
		}
		item.IsEnabled = isEnabledInt == 1
		if typeID.Valid && typeName.Valid {
			item.Type = &DeviceTypeRef{ID: typeID.String, Name: typeName.String}
		}
		if zoneID.Valid && zoneName.Valid {
			item.Zone = &DeviceZoneRef{ID: zoneID.String, Name: zoneName.String}
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

var ErrInvalidOrderIDs = errors.New("invalid device order ids")

func (r *sqlRepository) UpdateDeviceOrder(ctx context.Context, deviceIDs []string, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id FROM devices ORDER BY display_order ASC, id DESC")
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

	seen := make(map[string]bool, len(deviceIDs))
	for _, id := range deviceIDs {
		if id == "" || seen[id] || !existingSet[id] {
			return ErrInvalidOrderIDs
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE devices SET display_order = ?, updated_at = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range deviceIDs {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id); err != nil {
			return err
		}
	}

	nextOrder := len(deviceIDs)
	for _, id := range existingOrder {
		if seen[id] {
			continue
		}
		if _, err := stmt.ExecContext(ctx, nextOrder, updatedAt, id); err != nil {
			return err
		}
		nextOrder++
	}

	return tx.Commit()
}
