package iopoint

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

var (
	ErrNotFound        = errors.New("io point not found")
	ErrConflict        = errors.New("io point code already exists in controller")
	ErrInvalidOrderIDs = errors.New("invalid io point order ids")
)

type PointValueUpdate struct {
	ID         string
	LastValue  string
	LastSeenAt string
}

type ControllerIOPointOption struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	DisplayOrder int    `json:"-"`
}

type Repository interface {
	List(ctx context.Context, search, cursor string, limit int) ([]*IOPoint, error)
	ListByController(ctx context.Context, controllerID, role, search string, unassigned bool, cursor string, limit int) ([]*IOPoint, error)
	ListOptionsByController(ctx context.Context, controllerID, search, cursor string, limit int) ([]*ControllerIOPointOption, error)
	NextDisplayOrderByController(ctx context.Context, controllerID string) (int, error)
	ListOrderByController(ctx context.Context, controllerID string) ([]*IOPointOrderItem, error)
	UpdateOrderByController(ctx context.Context, controllerID string, pointIDs []string, updatedAt string) error
	GetByID(ctx context.Context, id string) (*IOPoint, error)
	GetByControllerAndCode(ctx context.Context, controllerID, code string) (*IOPoint, error)
	Create(ctx context.Context, p *IOPoint) error
	Update(ctx context.Context, p *IOPoint) error
	UpdateValue(ctx context.Context, id, lastValue, lastSeenAt string) error
	BatchUpdateValues(ctx context.Context, updates []PointValueUpdate) error
	Delete(ctx context.Context, id string) error
	GetNextCode(ctx context.Context, controllerID string) (string, error)
	ListByDeviceID(ctx context.Context, deviceID string) ([]*IOPoint, error)
	ListAvailable(ctx context.Context, controllerID, role, search, cursor string, limit int) ([]*IOPoint, error)
	AssignToDevice(ctx context.Context, pointIDs []string, deviceID string) error
	DetachFromDevice(ctx context.Context, pointID, deviceID string) error
	ClearDeviceAssignments(ctx context.Context, deviceID string) error
}

type sqlRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

const baseSelect = `
	SELECT p.id, p.controller_id, p.device_id, p.code, p.name, p.role,
	       p.data_type, p.access_mode, p.unit, p.last_value, p.last_seen_at,
	       p.config, p.display_order, p.created_at, p.updated_at,
	       c.name AS controller_name, c.code AS controller_code,
	       d.name AS device_name
	FROM io_points p
	JOIN controllers c ON p.controller_id = c.id
	LEFT JOIN devices d ON p.device_id = d.id
`

func scanPoint(scanner interface{ Scan(...any) error }) (*IOPoint, error) {
	var p IOPoint
	var deviceID, unit, lastValue, lastSeenAt, config sql.NullString
	var ctrlName, ctrlCode, devName sql.NullString

	err := scanner.Scan(
		&p.ID, &p.ControllerID, &deviceID, &p.Code, &p.Name, &p.Role,
		&p.DataType, &p.AccessMode, &unit, &lastValue, &lastSeenAt,
		&config, &p.DisplayOrder, &p.CreatedAt, &p.UpdatedAt,
		&ctrlName, &ctrlCode, &devName,
	)
	if err != nil {
		return nil, err
	}

	if deviceID.Valid {
		p.DeviceID = &deviceID.String
	}
	if unit.Valid {
		p.Unit = &unit.String
	}
	if lastValue.Valid && lastValue.String != "" && lastValue.String != "<nil>" {
		p.LastValue = &lastValue.String
	}
	if lastSeenAt.Valid {
		p.LastSeenAt = &lastSeenAt.String
	}
	if config.Valid {
		p.Config = config.String
	}
	if ctrlName.Valid {
		var cCode *string
		if ctrlCode.Valid {
			cCode = &ctrlCode.String
		}
		p.Controller = &ControllerRef{
			ID:   p.ControllerID,
			Name: ctrlName.String,
			Code: cCode,
		}
	}
	if devName.Valid && p.DeviceID != nil {
		p.Device = &DeviceRef{
			ID:   *p.DeviceID,
			Name: devName.String,
		}
	}
	return &p, nil
}

func (r *sqlRepository) List(ctx context.Context, search, cursor string, limit int) ([]*IOPoint, error) {
	query := baseSelect + ` WHERE 1=1`
	var args []any

	if s := strings.TrimSpace(search); s != "" {
		like := "%" + s + "%"
		query += ` AND (LOWER(p.name) LIKE LOWER(?) OR LOWER(p.code) LIKE LOWER(?))`
		args = append(args, like, like)
	}
	if cursor != "" {
		query += ` AND p.id < ?`
		args = append(args, cursor)
	}
	query += ` ORDER BY p.id DESC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit+1)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*IOPoint, 0)
	for rows.Next() {
		p, err := scanPoint(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *sqlRepository) ListByController(ctx context.Context, controllerID, role, search string, unassigned bool, cursor string, limit int) ([]*IOPoint, error) {
	query := baseSelect + ` WHERE p.controller_id = ?`
	args := []any{controllerID}

	if role != "" {
		query += ` AND p.role = ?`
		args = append(args, role)
	}
	if search = strings.TrimSpace(search); search != "" {
		query += ` AND (p.name LIKE ? OR p.code LIKE ?)`
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if unassigned {
		query += ` AND p.device_id IS NULL`
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			query += ` AND (p.display_order > ? OR (p.display_order = ? AND p.id < ?))`
			args = append(args, order, order, id)
		} else {
			query += ` AND p.id < ?`
			args = append(args, cursor)
		}
	}
	query += ` ORDER BY p.display_order ASC, p.id DESC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit+1)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*IOPoint, 0)
	for rows.Next() {
		p, err := scanPoint(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *sqlRepository) ListOptionsByController(ctx context.Context, controllerID, search, cursor string, limit int) ([]*ControllerIOPointOption, error) {
	query := `SELECT id, name, code, display_order FROM io_points WHERE controller_id = ?`
	args := []any{controllerID}

	if search = strings.TrimSpace(search); search != "" {
		query += ` AND (LOWER(name) LIKE LOWER(?) OR LOWER(code) LIKE LOWER(?))`
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			query += ` AND (display_order > ? OR (display_order = ? AND id < ?))`
			args = append(args, order, order, id)
		} else {
			query += ` AND id < ?`
			args = append(args, cursor)
		}
	}
	query += ` ORDER BY display_order ASC, id DESC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit+1)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*ControllerIOPointOption, 0)
	for rows.Next() {
		var opt ControllerIOPointOption
		if err := rows.Scan(&opt.ID, &opt.Name, &opt.Code, &opt.DisplayOrder); err != nil {
			return nil, err
		}
		list = append(list, &opt)
	}
	return list, rows.Err()
}

func (r *sqlRepository) GetByID(ctx context.Context, id string) (*IOPoint, error) {
	query := baseSelect + ` WHERE p.id = ?`
	p, err := scanPoint(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (r *sqlRepository) GetByControllerAndCode(ctx context.Context, controllerID, code string) (*IOPoint, error) {
	query := baseSelect + ` WHERE p.controller_id = ? AND LOWER(p.code) = LOWER(?)`
	p, err := scanPoint(r.db.QueryRowContext(ctx, query, controllerID, code))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (r *sqlRepository) Create(ctx context.Context, p *IOPoint) error {
	query := `
		INSERT INTO io_points (id, controller_id, device_id, code, name, role, data_type, access_mode, unit, last_value, last_seen_at, config, display_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.ControllerID, p.DeviceID, p.Code, p.Name, p.Role,
		p.DataType, p.AccessMode, p.Unit, p.LastValue, p.LastSeenAt,
		p.Config, p.DisplayOrder, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (r *sqlRepository) Update(ctx context.Context, p *IOPoint) error {
	query := `
		UPDATE io_points
		SET name = ?, role = ?, data_type = ?, access_mode = ?, unit = ?, device_id = ?, config = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query,
		p.Name, p.Role, p.DataType, p.AccessMode, p.Unit, p.DeviceID, p.Config, p.UpdatedAt, p.ID,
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

func (r *sqlRepository) UpdateValue(ctx context.Context, id, lastValue, lastSeenAt string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE io_points SET last_value = ?, last_seen_at = ? WHERE id = ?`, lastValue, lastSeenAt, id)
	return err
}

func (r *sqlRepository) BatchUpdateValues(ctx context.Context, updates []PointValueUpdate) error {
	if len(updates) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `UPDATE io_points SET last_value = ?, last_seen_at = ? WHERE id = ?`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, u := range updates {
		if _, err := stmt.ExecContext(ctx, u.LastValue, u.LastSeenAt, u.ID); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *sqlRepository) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM io_points WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

var codeDigitsRegex = regexp.MustCompile(`^IO-(\d+)$`)

func (r *sqlRepository) GetNextCode(ctx context.Context, controllerID string) (string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT code FROM io_points WHERE controller_id = ? AND code LIKE 'IO-%'`, controllerID)
	if err != nil {
		return "IO-001", nil
	}
	defer rows.Close()

	maxNum := 0
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			continue
		}
		matches := codeDigitsRegex.FindStringSubmatch(code)
		if len(matches) == 2 {
			if num, err := strconv.Atoi(matches[1]); err == nil && num > maxNum {
				maxNum = num
			}
		}
	}
	return fmt.Sprintf("IO-%03d", maxNum+1), nil
}

func (r *sqlRepository) ListByDeviceID(ctx context.Context, deviceID string) ([]*IOPoint, error) {
	query := baseSelect + ` WHERE p.device_id = ? ORDER BY p.code ASC`
	rows, err := r.db.QueryContext(ctx, query, deviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*IOPoint, 0)
	for rows.Next() {
		p, err := scanPoint(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *sqlRepository) ListAvailable(ctx context.Context, controllerID, role, search, cursor string, limit int) ([]*IOPoint, error) {
	query := baseSelect + ` WHERE p.device_id IS NULL`
	var args []any

	if controllerID != "" {
		query += ` AND p.controller_id = ?`
		args = append(args, controllerID)
	}
	if role != "" {
		query += ` AND p.role = ?`
		args = append(args, role)
	}
	if search != "" {
		query += ` AND (p.name LIKE ? OR p.code LIKE ?)`
		term := "%" + search + "%"
		args = append(args, term, term)
	}
	if cursor != "" {
		query += ` AND p.id < ?`
		args = append(args, cursor)
	}
	query += ` ORDER BY p.id DESC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit+1)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*IOPoint, 0)
	for rows.Next() {
		p, err := scanPoint(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *sqlRepository) AssignToDevice(ctx context.Context, pointIDs []string, deviceID string) error {
	if len(pointIDs) == 0 {
		return nil
	}
	placeholders := make([]string, len(pointIDs))
	args := []any{deviceID}
	for i, id := range pointIDs {
		placeholders[i] = "?"
		args = append(args, id)
	}
	query := fmt.Sprintf(`UPDATE io_points SET device_id = ? WHERE id IN (%s)`, strings.Join(placeholders, ","))
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *sqlRepository) DetachFromDevice(ctx context.Context, pointID, deviceID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE io_points SET device_id = NULL WHERE id = ? AND device_id = ?`, pointID, deviceID)
	return err
}

func (r *sqlRepository) ClearDeviceAssignments(ctx context.Context, deviceID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE io_points SET device_id = NULL WHERE device_id = ?`, deviceID)
	return err
}
