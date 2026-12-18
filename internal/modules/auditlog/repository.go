package auditlog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

var ErrNotFound = errors.New("audit log not found")

type Repository interface {
	Create(ctx context.Context, log *AuditLog) error
	List(ctx context.Context, filter ListFilter) ([]*AuditLog, response.CursorMeta, error)
	GetByID(ctx context.Context, id string) (*AuditLog, error)
	PruneOlderThan(ctx context.Context, days int) (int64, error)
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

const auditLogColumns = `id, actor_type, actor_id, actor_name, actor_identifier, action, resource_type, resource_id, resource_name, status, error_code, reason, before_data, after_data, metadata, created_at`

func (r *sqliteRepository) Create(ctx context.Context, log *AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			id, actor_type, actor_id, actor_name, actor_identifier,
			action, resource_type, resource_id, resource_name,
			status, error_code, reason, before_data, after_data, metadata, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx, query,
		log.ID, log.ActorType, log.ActorID, log.ActorName, log.ActorIdentifier,
		log.Action, log.ResourceType, log.ResourceID, log.ResourceName,
		log.Status, log.ErrorCode, log.Reason, log.BeforeDataJSON, log.AfterDataJSON, log.MetadataJSON, log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *sqliteRepository) List(ctx context.Context, filter ListFilter) ([]*AuditLog, response.CursorMeta, error) {
	var whereClauses []string
	var args []any

	if filter.ResourceType != "" && filter.ResourceType != "all" {
		whereClauses = append(whereClauses, "resource_type = ?")
		args = append(args, filter.ResourceType)
	}

	if filter.Action != "" && filter.Action != "all" {
		whereClauses = append(whereClauses, "action = ?")
		args = append(args, filter.Action)
	}

	if filter.Status != "" && filter.Status != "all" {
		whereClauses = append(whereClauses, "status = ?")
		args = append(args, filter.Status)
	}

	if filter.ActorID != "" {
		whereClauses = append(whereClauses, "actor_id = ?")
		args = append(args, filter.ActorID)
	}

	if filter.FromDate != nil {
		whereClauses = append(whereClauses, "created_at >= ?")
		args = append(args, filter.FromDate.UTC().Format(time.RFC3339))
	}

	if filter.ToDate != nil {
		whereClauses = append(whereClauses, "created_at <= ?")
		args = append(args, filter.ToDate.UTC().Format(time.RFC3339))
	}

	if filter.Cursor != "" {
		whereClauses = append(whereClauses, "id < ?")
		args = append(args, filter.Cursor)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	} else if limit > response.MaxCursorLimit {
		limit = response.MaxCursorLimit
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM audit_logs
		%s
		ORDER BY id DESC
		LIMIT ?
	`, auditLogColumns, whereSQL)

	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, limit+1)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, response.CursorMeta{}, fmt.Errorf("query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log, err := scanAuditLog(rows)
		if err != nil {
			return nil, response.CursorMeta{}, err
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, response.CursorMeta{}, fmt.Errorf("rows iterate audit logs: %w", err)
	}

	items, meta := response.SliceCursor(logs, limit, func(l *AuditLog) string { return l.ID })
	return items, meta, nil
}

func (r *sqliteRepository) GetByID(ctx context.Context, id string) (*AuditLog, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM audit_logs
		WHERE id = ?
	`, auditLogColumns)

	row := r.db.QueryRowContext(ctx, query, id)
	log, err := scanAuditLog(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get audit log by id: %w", err)
	}
	return log, nil
}

func (r *sqliteRepository) PruneOlderThan(ctx context.Context, days int) (int64, error) {
	if days <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, "DELETE FROM audit_logs WHERE created_at < ?", cutoff)
	if err != nil {
		return 0, fmt.Errorf("prune audit logs: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, nil
	}
	return rowsAffected, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAuditLog(s rowScanner) (*AuditLog, error) {
	var l AuditLog
	var (
		actorID, actorIdentifier        sql.NullString
		resourceID, resourceName        sql.NullString
		errorCode, reason               sql.NullString
		beforeData, afterData, metadata sql.NullString
	)

	err := s.Scan(
		&l.ID,
		&l.ActorType,
		&actorID,
		&l.ActorName,
		&actorIdentifier,
		&l.Action,
		&l.ResourceType,
		&resourceID,
		&resourceName,
		&l.Status,
		&errorCode,
		&reason,
		&beforeData,
		&afterData,
		&metadata,
		&l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if actorID.Valid {
		l.ActorID = &actorID.String
	}
	if actorIdentifier.Valid {
		l.ActorIdentifier = &actorIdentifier.String
	}
	if resourceID.Valid {
		l.ResourceID = &resourceID.String
	}
	if resourceName.Valid {
		l.ResourceName = &resourceName.String
	}
	if errorCode.Valid {
		l.ErrorCode = &errorCode.String
	}
	if reason.Valid {
		l.Reason = &reason.String
	}

	if beforeData.Valid && strings.TrimSpace(beforeData.String) != "" {
		l.BeforeDataJSON = &beforeData.String
		l.BeforeData = json.RawMessage(beforeData.String)
	}
	if afterData.Valid && strings.TrimSpace(afterData.String) != "" {
		l.AfterDataJSON = &afterData.String
		l.AfterData = json.RawMessage(afterData.String)
	}
	if metadata.Valid && strings.TrimSpace(metadata.String) != "" {
		l.MetadataJSON = &metadata.String
		l.Metadata = json.RawMessage(metadata.String)
	}

	return &l, nil
}
