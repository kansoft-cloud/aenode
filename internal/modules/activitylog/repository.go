package activitylog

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

var ErrNotFound = errors.New("activity log not found")

type Repository interface {
	Create(ctx context.Context, log *ActivityLog) error
	CreateBatch(ctx context.Context, logs []*ActivityLog) error
	List(ctx context.Context, filter ListFilter) ([]*ActivityLog, error)
	GetByID(ctx context.Context, id string) (*ActivityLog, error)
	GetLatestBySourceIDs(ctx context.Context, sourceType string, sourceIDs []string) (map[string]*ActivityLog, error)
	PruneOlderThan(ctx context.Context, days int) (int64, error)
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (r *sqliteRepository) Create(ctx context.Context, log *ActivityLog) error {
	detailsJSON := log.DetailsJSON
	if detailsJSON == "" && log.Details != nil {
		bytes, err := json.Marshal(log.Details)
		if err == nil {
			detailsJSON = string(bytes)
		} else {
			detailsJSON = "{}"
		}
	} else if detailsJSON == "" {
		detailsJSON = "{}"
	}

	query := `
		INSERT INTO activity_logs (
			id, source_type, source_id, source_name, action_type,
			target_type, target_id, target_name, details, status,
			error_code, error_message, duration_ms, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx, query,
		log.ID, log.SourceType, log.SourceID, log.SourceName, log.ActionType,
		log.TargetType, log.TargetID, log.TargetName, detailsJSON, log.Status,
		log.ErrorCode, log.ErrorMessage, log.DurationMs, log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert activity log: %w", err)
	}
	return nil
}

func (r *sqliteRepository) CreateBatch(ctx context.Context, logs []*ActivityLog) error {
	if len(logs) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx for activity batch: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO activity_logs (
			id, source_type, source_id, source_name, action_type,
			target_type, target_id, target_name, details, status,
			error_code, error_message, duration_ms, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare batch stmt: %w", err)
	}
	defer stmt.Close()

	for _, log := range logs {
		detailsJSON := log.DetailsJSON
		if detailsJSON == "" && log.Details != nil {
			bytes, mErr := json.Marshal(log.Details)
			if mErr == nil {
				detailsJSON = string(bytes)
			} else {
				detailsJSON = "{}"
			}
		} else if detailsJSON == "" {
			detailsJSON = "{}"
		}

		_, err := stmt.ExecContext(
			ctx,
			log.ID, log.SourceType, log.SourceID, log.SourceName, log.ActionType,
			log.TargetType, log.TargetID, log.TargetName, detailsJSON, log.Status,
			log.ErrorCode, log.ErrorMessage, log.DurationMs, log.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("exec batch item: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit activity batch: %w", err)
	}
	return nil
}

func (r *sqliteRepository) List(ctx context.Context, filter ListFilter) ([]*ActivityLog, error) {
	var whereClauses []string
	var args []any

	if filter.SourceType != "" && filter.SourceType != "all" {
		whereClauses = append(whereClauses, "source_type = ?")
		args = append(args, filter.SourceType)
	}

	if filter.Status != "" && filter.Status != "all" {
		whereClauses = append(whereClauses, "status = ?")
		args = append(args, filter.Status)
	}

	if filter.Search != "" {
		whereClauses = append(whereClauses, "(LOWER(source_name) LIKE ? OR LOWER(COALESCE(target_name, '')) LIKE ?)")
		pattern := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, pattern, pattern)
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
		SELECT id, source_type, source_id, source_name, action_type,
		       target_type, target_id, target_name, details, status,
		       error_code, error_message, duration_ms, created_at
		FROM activity_logs
		%s
		ORDER BY id DESC
		LIMIT ?
	`, whereSQL)

	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, limit+1)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("query activity logs: %w", err)
	}
	defer rows.Close()

	var logs []*ActivityLog
	for rows.Next() {
		log, err := scanLog(rows)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iterate activity logs: %w", err)
	}

	return logs, nil
}

func (r *sqliteRepository) GetByID(ctx context.Context, id string) (*ActivityLog, error) {
	query := `
		SELECT id, source_type, source_id, source_name, action_type,
		       target_type, target_id, target_name, details, status,
		       error_code, error_message, duration_ms, created_at
		FROM activity_logs
		WHERE id = ?
	`
	row := r.db.QueryRowContext(ctx, query, id)
	log, err := scanLog(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get activity log by id: %w", err)
	}
	return log, nil
}

func (r *sqliteRepository) GetLatestBySourceIDs(ctx context.Context, sourceType string, sourceIDs []string) (map[string]*ActivityLog, error) {
	result := make(map[string]*ActivityLog)
	if len(sourceIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(sourceIDs))
	args := make([]any, 0, len(sourceIDs)+1)
	args = append(args, sourceType)
	for i, id := range sourceIDs {
		placeholders[i] = "?"
		args = append(args, id)
	}

	query := fmt.Sprintf(`
		SELECT id, source_type, source_id, source_name, action_type,
		       target_type, target_id, target_name, details, status,
		       error_code, error_message, duration_ms, created_at
		FROM activity_logs
		WHERE id IN (
			SELECT MAX(id) FROM activity_logs
			WHERE source_type = ? AND source_id IN (%s)
			GROUP BY source_id
		)
	`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query latest activity logs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		log, err := scanLog(rows)
		if err != nil {
			return nil, err
		}
		if log.SourceID != nil && *log.SourceID != "" {
			result[*log.SourceID] = log
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate latest activity logs: %w", err)
	}
	return result, nil
}

func (r *sqliteRepository) PruneOlderThan(ctx context.Context, days int) (int64, error) {
	if days <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, "DELETE FROM activity_logs WHERE created_at < ?", cutoff)
	if err != nil {
		return 0, fmt.Errorf("prune activity logs: %w", err)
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

func scanLog(s rowScanner) (*ActivityLog, error) {
	var l ActivityLog
	var detailsStr string
	err := s.Scan(
		&l.ID,
		&l.SourceType,
		&l.SourceID,
		&l.SourceName,
		&l.ActionType,
		&l.TargetType,
		&l.TargetID,
		&l.TargetName,
		&detailsStr,
		&l.Status,
		&l.ErrorCode,
		&l.ErrorMessage,
		&l.DurationMs,
		&l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	l.DetailsJSON = detailsStr
	if strings.TrimSpace(detailsStr) != "" && detailsStr != "{}" {
		var d ActivityDetails
		if err := json.Unmarshal([]byte(detailsStr), &d); err == nil {
			l.Details = &d
		}
	}
	if l.Details == nil {
		l.Details = &ActivityDetails{}
	}

	return &l, nil
}
