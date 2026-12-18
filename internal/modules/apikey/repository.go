package apikey

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Repository interface {
	Create(ctx context.Context, key *APIKey) error
	GetByHash(ctx context.Context, hash string) (*APIKey, error)
	GetByID(ctx context.Context, id string) (*APIKey, error)
	List(ctx context.Context) ([]*APIKey, error)
	Revoke(ctx context.Context, id string) error
	UpdateLastUsed(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (r *sqliteRepository) Create(ctx context.Context, key *APIKey) error {
	query := `
		INSERT INTO api_keys (
			id, name, key_hash, key_prefix, permissions, metadata, expires_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
	`
	_, err := r.db.ExecContext(ctx, query,
		key.ID,
		key.Name,
		key.KeyHash,
		key.KeyPrefix,
		FormatPermissions(key.Permissions),
		FormatMetadata(key.Metadata),
		key.ExpiresAt,
		key.CreatedAt,
		key.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create api key: %w", err)
	}
	return nil
}

func (r *sqliteRepository) GetByHash(ctx context.Context, hash string) (*APIKey, error) {
	query := `
		SELECT id, name, key_hash, key_prefix, permissions, metadata, expires_at, last_used_at, created_at, updated_at, revoked_at
		FROM api_keys
		WHERE key_hash = ?;
	`
	row := r.db.QueryRowContext(ctx, query, hash)
	return r.scanKey(row)
}

func (r *sqliteRepository) GetByID(ctx context.Context, id string) (*APIKey, error) {
	query := `
		SELECT id, name, key_hash, key_prefix, permissions, metadata, expires_at, last_used_at, created_at, updated_at, revoked_at
		FROM api_keys
		WHERE id = ?;
	`
	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanKey(row)
}

func (r *sqliteRepository) List(ctx context.Context) ([]*APIKey, error) {
	query := `
		SELECT id, name, key_hash, key_prefix, permissions, metadata, expires_at, last_used_at, created_at, updated_at, revoked_at
		FROM api_keys
		ORDER BY created_at DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	defer rows.Close()

	var list []*APIKey
	for rows.Next() {
		k, err := r.scanKey(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

func (r *sqliteRepository) Revoke(ctx context.Context, id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		UPDATE api_keys
		SET revoked_at = ?, updated_at = ?
		WHERE id = ?;
	`
	res, err := r.db.ExecContext(ctx, query, now, now, id)
	if err != nil {
		return fmt.Errorf("revoke api key: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAPIKeyNotFound
	}
	return nil
}

func (r *sqliteRepository) UpdateLastUsed(ctx context.Context, id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	query := `
		UPDATE api_keys
		SET last_used_at = ?
		WHERE id = ?;
	`
	_, err := r.db.ExecContext(ctx, query, now, id)
	return err
}

func (r *sqliteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM api_keys WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAPIKeyNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (r *sqliteRepository) scanKey(scanner rowScanner) (*APIKey, error) {
	var (
		k           APIKey
		rawPerms    string
		rawMetadata string
		expiresAt   sql.NullString
		lastUsedAt  sql.NullString
		revokedAt   sql.NullString
	)

	err := scanner.Scan(
		&k.ID,
		&k.Name,
		&k.KeyHash,
		&k.KeyPrefix,
		&rawPerms,
		&rawMetadata,
		&expiresAt,
		&lastUsedAt,
		&k.CreatedAt,
		&k.UpdatedAt,
		&revokedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAPIKeyNotFound
		}
		return nil, err
	}

	k.Permissions = ParsePermissions(rawPerms)
	k.Metadata = ParseMetadata(rawMetadata)
	if expiresAt.Valid {
		k.ExpiresAt = &expiresAt.String
	}
	if lastUsedAt.Valid {
		k.LastUsedAt = &lastUsedAt.String
	}
	if revokedAt.Valid {
		k.RevokedAt = &revokedAt.String
	}

	return &k, nil
}
