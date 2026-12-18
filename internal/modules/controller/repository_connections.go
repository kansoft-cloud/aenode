package controller

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func (r *sqlRepository) GetConnectionByControllerID(ctx context.Context, controllerID string) (*ControllerConnection, error) {
	query := `
		SELECT id, controller_id, protocol, device_id, endpoint, credentials, status, paired_at, created_at, updated_at
		FROM controller_connections
		WHERE controller_id = ? AND status = 'active'
		LIMIT 1
	`
	var cc ControllerConnection
	var devID, endpoint, creds sql.NullString
	err := r.db.QueryRowContext(ctx, query, controllerID).Scan(
		&cc.ID, &cc.ControllerID, &cc.Protocol, &devID, &endpoint, &creds, &cc.Status, &cc.PairedAt, &cc.CreatedAt, &cc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if devID.Valid {
		cc.DeviceID = devID.String
	}
	if endpoint.Valid {
		cc.Endpoint = endpoint.String
	}
	if creds.Valid {
		cc.Credentials = creds.String
	}
	return &cc, nil
}

func (r *sqlRepository) GetConnectionByDeviceID(ctx context.Context, deviceID string) (*ControllerConnection, error) {
	query := `
		SELECT id, controller_id, protocol, device_id, endpoint, credentials, status, paired_at, created_at, updated_at
		FROM controller_connections
		WHERE device_id = ? AND status = 'active'
		LIMIT 1
	`
	var cc ControllerConnection
	var devID, endpoint, creds sql.NullString
	err := r.db.QueryRowContext(ctx, query, deviceID).Scan(
		&cc.ID, &cc.ControllerID, &cc.Protocol, &devID, &endpoint, &creds, &cc.Status, &cc.PairedAt, &cc.CreatedAt, &cc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if devID.Valid {
		cc.DeviceID = devID.String
	}
	if endpoint.Valid {
		cc.Endpoint = endpoint.String
	}
	if creds.Valid {
		cc.Credentials = creds.String
	}
	return &cc, nil
}

func (r *sqlRepository) CreateConnection(ctx context.Context, conn *ControllerConnection) error {
	query := `
		INSERT INTO controller_connections (
			id, controller_id, protocol, device_id, endpoint, credentials, status, paired_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(
		ctx, query,
		conn.ID, conn.ControllerID, conn.Protocol, conn.DeviceID, conn.Endpoint,
		conn.Credentials, conn.Status, conn.PairedAt, conn.CreatedAt, conn.UpdatedAt,
	)
	return err
}

func (r *sqlRepository) UpdateConnectionStatus(ctx context.Context, id, status string) error {
	query := `UPDATE controller_connections SET status = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, time.Now().UTC().Format(time.RFC3339), id)
	return err
}

func (r *sqlRepository) DeleteConnectionByControllerID(ctx context.Context, controllerID string) error {
	query := `DELETE FROM controller_connections WHERE controller_id = ?`
	_, err := r.db.ExecContext(ctx, query, controllerID)
	return err
}
