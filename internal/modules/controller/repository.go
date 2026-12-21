package controller

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("record already exists")
)

type Repository interface {
	ListControllerTypes(ctx context.Context, cursor string, limit int, search string) ([]*ControllerType, error)
	GetControllerTypeByID(ctx context.Context, id string) (*ControllerType, error)
	GetControllerTypeByName(ctx context.Context, name string) (*ControllerType, error)
	CreateControllerType(ctx context.Context, ct *ControllerType) error
	UpdateControllerType(ctx context.Context, ct *ControllerType) error
	DeleteControllerType(ctx context.Context, id string) error
	NextControllerTypeDisplayOrder(ctx context.Context) (int, error)
	UpdateControllerTypeOrder(ctx context.Context, ids []string, updatedAt string) error

	ListControllers(ctx context.Context, cursor string, limit int, search, typeID, zoneID string) ([]*Controller, error)
	ListControllerOrder(ctx context.Context) ([]*ControllerOrderItem, error)
	UpdateControllerOrder(ctx context.Context, controllerIDs []string, updatedAt string) error
	NextControllerDisplayOrder(ctx context.Context) (int, error)
	GetControllerByID(ctx context.Context, id string) (*Controller, error)
	GetControllerByCode(ctx context.Context, code string) (*Controller, error)
	ListSimulationControllers(ctx context.Context) ([]*Controller, error)
	CreateController(ctx context.Context, c *Controller) error
	UpdateController(ctx context.Context, c *Controller) error
	UpdateOnlineStatus(ctx context.Context, id string, isOnline bool, lastSeenAt string) error
	ResetAllOnlineStatus(ctx context.Context) error
	DeleteController(ctx context.Context, id string) error
	GetNextControllerCode(ctx context.Context) (string, error)

	GetConnectionByControllerID(ctx context.Context, controllerID string) (*ControllerConnection, error)
	GetConnectionByDeviceID(ctx context.Context, deviceID string) (*ControllerConnection, error)
	CreateConnection(ctx context.Context, conn *ControllerConnection) error
	UpdateConnectionStatus(ctx context.Context, id, status string) error
	DeleteConnectionByControllerID(ctx context.Context, controllerID string) error

	GetControllerConfig(ctx context.Context, controllerID string) (*ControllerConfig, error)
	SaveControllerConfig(ctx context.Context, cfg *ControllerConfig) error
	SaveControllerConfigWithAutoPoints(ctx context.Context, cfg *ControllerConfig, compileFn func(boardProfile, configJSON string) (string, error)) error
	UpdateControllerConfigApplyStatus(ctx context.Context, controllerID, status string, requestedAt, appliedAt, applyError *string) error
	UnbindIOPoint(ctx context.Context, controllerID, pointID string) error
}

type sqlRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

// --- Controllers ---

func (r *sqlRepository) ListControllers(ctx context.Context, cursor string, limit int, search, typeID, zoneID string) ([]*Controller, error) {
	if limit < 1 || limit > response.MaxCursorLimit {
		limit = response.DefaultCursorLimit
	}

	whereClause := "1=1"
	var args []any
	if search = strings.TrimSpace(search); search != "" {
		whereClause += " AND (c.name LIKE ? OR c.code LIKE ? OR c.description LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern)
	}
	if typeID = strings.TrimSpace(typeID); typeID != "" {
		whereClause += " AND c.type_id = ?"
		args = append(args, typeID)
	}
	if zoneID = strings.TrimSpace(zoneID); zoneID != "" {
		whereClause += " AND c.zone_id = ?"
		args = append(args, zoneID)
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			whereClause += " AND (c.display_order > ? OR (c.display_order = ? AND c.id < ?))"
			args = append(args, order, order, id)
		} else {
			whereClause += " AND c.id < ?"
			args = append(args, cursor)
		}
	}

	query := fmt.Sprintf(`
		SELECT
			c.id, c.code, c.name, c.description, c.type_id, c.zone_id, c.protocol,
			c.is_enabled, c.is_online, c.simulation_mode, c.display_order, c.metadata, c.last_seen_at,
			c.created_at, c.updated_at,
			ct.name AS type_name,
			z.name AS zone_name,
			cc.id AS conn_id, cc.protocol AS conn_protocol, cc.device_id AS conn_device_id,
			cc.endpoint AS conn_endpoint, cc.credentials AS conn_credentials,
			cc.status AS conn_status, cc.paired_at AS conn_paired_at,
			cc.created_at AS conn_created_at, cc.updated_at AS conn_updated_at
		FROM controllers c
		LEFT JOIN controller_types ct ON c.type_id = ct.id
		LEFT JOIN zones z ON c.zone_id = z.id
		LEFT JOIN controller_connections cc ON c.id = cc.controller_id AND cc.status = 'active'
		WHERE %s
		ORDER BY c.display_order ASC, c.id DESC
		LIMIT ?
	`, whereClause)
	args = append(args, limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Controller
	for rows.Next() {
		var c Controller
		var desc, typeIDVal, zoneIDVal, meta, lastSeen sql.NullString
		var isEnabled, isOnline, simMode int
		var typeName, zoneName sql.NullString
		var connID, connProto, connDevice, connEndpoint, connCreds, connStatus, connPaired, connCreated, connUpdated sql.NullString

		err := rows.Scan(
			&c.ID, &c.Code, &c.Name, &desc, &typeIDVal, &zoneIDVal, &c.Protocol,
			&isEnabled, &isOnline, &simMode, &c.DisplayOrder, &meta, &lastSeen,
			&c.CreatedAt, &c.UpdatedAt,
			&typeName,
			&zoneName,
			&connID, &connProto, &connDevice, &connEndpoint, &connCreds, &connStatus, &connPaired, &connCreated, &connUpdated,
		)
		if err != nil {
			return nil, err
		}

		c.IsEnabled = isEnabled == 1
		c.IsOnline = isOnline == 1
		c.SimulationMode = simMode == 1
		if desc.Valid {
			c.Description = &desc.String
		}
		if typeIDVal.Valid {
			c.TypeID = &typeIDVal.String
		}
		if zoneIDVal.Valid {
			c.ZoneID = &zoneIDVal.String
		}
		if meta.Valid {
			c.Metadata = &meta.String
		}
		if lastSeen.Valid {
			c.LastSeenAt = &lastSeen.String
		}

		if c.TypeID != nil && typeName.Valid {
			c.Type = &ControllerTypeRef{
				ID:   *c.TypeID,
				Name: typeName.String,
			}
		}
		if c.ZoneID != nil && zoneName.Valid {
			c.Zone = &ControllerZoneRef{
				ID:   *c.ZoneID,
				Name: zoneName.String,
			}
		}
		if connID.Valid {
			c.Connection = &ControllerConnection{
				ID:           connID.String,
				ControllerID: c.ID,
				Protocol:     connProto.String,
				DeviceID:     connDevice.String,
				Endpoint:     connEndpoint.String,
				Credentials:  connCreds.String,
				Status:       connStatus.String,
				PairedAt:     connPaired.String,
				CreatedAt:    connCreated.String,
				UpdatedAt:    connUpdated.String,
			}
		}

		c.BuildRuntime()
		list = append(list, &c)
	}
	if list == nil {
		list = []*Controller{}
	}

	return list, rows.Err()
}

func (r *sqlRepository) GetControllerByID(ctx context.Context, id string) (*Controller, error) {
	query := `
		SELECT
			c.id, c.code, c.name, c.description, c.type_id, c.zone_id, c.protocol,
			c.is_enabled, c.is_online, c.simulation_mode, c.display_order, c.metadata, c.last_seen_at,
			c.created_at, c.updated_at,
			ct.name AS type_name,
			z.name AS zone_name,
			cc.id AS conn_id, cc.protocol AS conn_protocol, cc.device_id AS conn_device_id,
			cc.endpoint AS conn_endpoint, cc.credentials AS conn_credentials,
			cc.status AS conn_status, cc.paired_at AS conn_paired_at,
			cc.created_at AS conn_created_at, cc.updated_at AS conn_updated_at
		FROM controllers c
		LEFT JOIN controller_types ct ON c.type_id = ct.id
		LEFT JOIN zones z ON c.zone_id = z.id
		LEFT JOIN controller_connections cc ON c.id = cc.controller_id AND cc.status = 'active'
		WHERE c.id = ?
	`
	var c Controller
	var desc, typeIDVal, zoneIDVal, meta, lastSeen sql.NullString
	var isEnabled, isOnline, simMode int
	var typeName, zoneName sql.NullString
	var connID, connProto, connDevice, connEndpoint, connCreds, connStatus, connPaired, connCreated, connUpdated sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.Code, &c.Name, &desc, &typeIDVal, &zoneIDVal, &c.Protocol,
		&isEnabled, &isOnline, &simMode, &c.DisplayOrder, &meta, &lastSeen,
		&c.CreatedAt, &c.UpdatedAt,
		&typeName,
		&zoneName,
		&connID, &connProto, &connDevice, &connEndpoint, &connCreds, &connStatus, &connPaired, &connCreated, &connUpdated,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	c.IsEnabled = isEnabled == 1
	c.IsOnline = isOnline == 1
	c.SimulationMode = simMode == 1
	if desc.Valid {
		c.Description = &desc.String
	}
	if typeIDVal.Valid {
		c.TypeID = &typeIDVal.String
	}
	if zoneIDVal.Valid {
		c.ZoneID = &zoneIDVal.String
	}
	if meta.Valid {
		c.Metadata = &meta.String
	}
	if lastSeen.Valid {
		c.LastSeenAt = &lastSeen.String
	}

	if c.TypeID != nil && typeName.Valid {
		c.Type = &ControllerTypeRef{
			ID:   *c.TypeID,
			Name: typeName.String,
		}
	}
	if c.ZoneID != nil && zoneName.Valid {
		c.Zone = &ControllerZoneRef{
			ID:   *c.ZoneID,
			Name: zoneName.String,
		}
	}
	if connID.Valid {
		c.Connection = &ControllerConnection{
			ID:           connID.String,
			ControllerID: c.ID,
			Protocol:     connProto.String,
			DeviceID:     connDevice.String,
			Endpoint:     connEndpoint.String,
			Credentials:  connCreds.String,
			Status:       connStatus.String,
			PairedAt:     connPaired.String,
			CreatedAt:    connCreated.String,
			UpdatedAt:    connUpdated.String,
		}
	}

	c.BuildRuntime()
	return &c, nil
}

func (r *sqlRepository) GetControllerByCode(ctx context.Context, code string) (*Controller, error) {
	query := `
		SELECT
			c.id, c.code, c.name, c.description, c.type_id, c.zone_id, c.protocol,
			c.is_enabled, c.is_online, c.simulation_mode, c.metadata, c.last_seen_at,
			c.created_at, c.updated_at
		FROM controllers c
		WHERE c.code = ? COLLATE NOCASE
	`
	var c Controller
	var desc, typeIDVal, zoneIDVal, meta, lastSeen sql.NullString
	var isEnabled, isOnline, simMode int

	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&c.ID, &c.Code, &c.Name, &desc, &typeIDVal, &zoneIDVal, &c.Protocol,
		&isEnabled, &isOnline, &simMode, &meta, &lastSeen,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	c.IsEnabled = isEnabled == 1
	c.IsOnline = isOnline == 1
	c.SimulationMode = simMode == 1
	if desc.Valid {
		c.Description = &desc.String
	}
	if typeIDVal.Valid {
		c.TypeID = &typeIDVal.String
	}
	if zoneIDVal.Valid {
		c.ZoneID = &zoneIDVal.String
	}
	if meta.Valid {
		c.Metadata = &meta.String
	}
	if lastSeen.Valid {
		c.LastSeenAt = &lastSeen.String
	}

	c.BuildRuntime()
	return &c, nil
}

func (r *sqlRepository) ListSimulationControllers(ctx context.Context) ([]*Controller, error) {
	query := `
		SELECT id, code, name, is_enabled, simulation_mode
		FROM controllers
		WHERE simulation_mode = 1 AND is_enabled = 1
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Controller
	for rows.Next() {
		var c Controller
		var isEnabled, simMode int
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &isEnabled, &simMode); err != nil {
			return nil, err
		}
		c.IsEnabled = isEnabled == 1
		c.SimulationMode = simMode == 1
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *sqlRepository) CreateController(ctx context.Context, c *Controller) error {
	query := `
		INSERT INTO controllers (
			id, code, name, description, type_id, zone_id, protocol,
			is_enabled, is_online, simulation_mode, display_order, metadata, last_seen_at,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	isEnabled := 0
	if c.IsEnabled {
		isEnabled = 1
	}
	isOnline := 0
	if c.IsOnline {
		isOnline = 1
	}
	simMode := 0
	if c.SimulationMode {
		simMode = 1
	}

	_, err := r.db.ExecContext(
		ctx, query,
		c.ID, c.Code, c.Name, c.Description, c.TypeID, c.ZoneID, c.Protocol,
		isEnabled, isOnline, simMode, c.DisplayOrder, c.Metadata, c.LastSeenAt,
		c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *sqlRepository) UpdateController(ctx context.Context, c *Controller) error {
	query := `
		UPDATE controllers
		SET name = ?, description = ?, type_id = ?, zone_id = ?, is_enabled = ?, simulation_mode = ?, metadata = ?, updated_at = ?
		WHERE id = ?
	`
	isEnabled := 0
	if c.IsEnabled {
		isEnabled = 1
	}
	simMode := 0
	if c.SimulationMode {
		simMode = 1
	}
	res, err := r.db.ExecContext(ctx, query, c.Name, c.Description, c.TypeID, c.ZoneID, isEnabled, simMode, c.Metadata, c.UpdatedAt, c.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) UpdateOnlineStatus(ctx context.Context, id string, isOnline bool, lastSeenAt string) error {
	onlineInt := 0
	if isOnline {
		onlineInt = 1
	}
	query := `UPDATE controllers SET is_online = ?, last_seen_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, onlineInt, lastSeenAt, id)
	return err
}

func (r *sqlRepository) ResetAllOnlineStatus(ctx context.Context) error {
	query := `UPDATE controllers SET is_online = 0`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *sqlRepository) DeleteController(ctx context.Context, id string) error {
	query := `DELETE FROM controllers WHERE id = ?`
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

func (r *sqlRepository) GetNextControllerCode(ctx context.Context) (string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT code FROM controllers WHERE code LIKE 'CTL-%' ORDER BY code DESC LIMIT 100`)
	if err != nil {
		return "CTL-001", nil
	}
	defer rows.Close()

	maxNum := 0
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			continue
		}
		parts := strings.Split(code, "-")
		if len(parts) >= 2 {
			if num, err := strconv.Atoi(parts[1]); err == nil && num > maxNum {
				maxNum = num
			}
		}
	}
	return fmt.Sprintf("CTL-%03d", maxNum+1), nil
}
