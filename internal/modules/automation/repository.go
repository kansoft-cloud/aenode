package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type Repository interface {
	List(ctx context.Context) ([]*Automation, error)
	ListCursor(ctx context.Context, cursor string, limit int) ([]*Automation, error)
	ListOrder(ctx context.Context) ([]*Automation, error)
	NextDisplayOrder(ctx context.Context) (int, error)
	UpdateOrder(ctx context.Context, automationIDs []string, updatedAt string) error
	ListEnabled(ctx context.Context) ([]*Automation, error)
	GetByID(ctx context.Context, id string) (*Automation, error)
	Create(ctx context.Context, auto *Automation) error
	Update(ctx context.Context, auto *Automation) error
	Delete(ctx context.Context, id string) error
	SetEnabled(ctx context.Context, id string, enabled bool) error
	UpdateScheduleStates(ctx context.Context, id string, states map[string]string) error
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (r *sqliteRepository) List(ctx context.Context) ([]*Automation, error) {
	query := `
		SELECT id, name, is_enabled, mode, cooldown_sec, display_order,
		       triggers_json, steps_json, schedule_states_json, created_at, updated_at
		FROM automations
		ORDER BY display_order ASC, id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list automations: %w", err)
	}
	defer rows.Close()

	var automations []*Automation
	for rows.Next() {
		auto, err := scanAutomation(rows)
		if err != nil {
			return nil, err
		}
		automations = append(automations, auto)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate automations: %w", err)
	}
	if automations == nil {
		automations = []*Automation{}
	}
	_ = r.populateRelations(ctx, automations...)
	return automations, nil
}

func (r *sqliteRepository) ListCursor(ctx context.Context, cursor string, limit int) ([]*Automation, error) {
	args := []any{}
	whereSQL := ""
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			whereSQL = "WHERE (display_order > ? OR (display_order = ? AND id < ?))"
			args = append(args, order, order, id)
		} else {
			whereSQL = "WHERE id < ?"
			args = append(args, cursor)
		}
	}
	args = append(args, limit+1)

	query := fmt.Sprintf(`
		SELECT id, name, is_enabled, mode, cooldown_sec, display_order,
		       triggers_json, steps_json, schedule_states_json, created_at, updated_at
		FROM automations
		%s
		ORDER BY display_order ASC, id DESC
		LIMIT ?;
	`, whereSQL)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list automations cursor: %w", err)
	}
	defer rows.Close()

	var automations []*Automation
	for rows.Next() {
		auto, err := scanAutomation(rows)
		if err != nil {
			return nil, err
		}
		automations = append(automations, auto)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate automations cursor: %w", err)
	}
	if automations == nil {
		automations = []*Automation{}
	}
	_ = r.populateRelations(ctx, automations...)
	return automations, nil
}

func (r *sqliteRepository) ListOrder(ctx context.Context) ([]*Automation, error) {
	query := `
		SELECT id, name, is_enabled, mode, cooldown_sec, display_order,
		       triggers_json, steps_json, schedule_states_json, created_at, updated_at
		FROM automations
		ORDER BY display_order ASC, id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list automations order: %w", err)
	}
	defer rows.Close()

	var automations []*Automation
	for rows.Next() {
		auto, err := scanAutomation(rows)
		if err != nil {
			return nil, err
		}
		automations = append(automations, auto)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate automations order: %w", err)
	}
	if automations == nil {
		automations = []*Automation{}
	}
	_ = r.populateRelations(ctx, automations...)
	return automations, nil
}

func (r *sqliteRepository) NextDisplayOrder(ctx context.Context) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM automations").Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (r *sqliteRepository) UpdateOrder(ctx context.Context, automationIDs []string, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id FROM automations ORDER BY display_order ASC, id DESC")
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

	seen := make(map[string]bool, len(automationIDs))
	for _, id := range automationIDs {
		if id == "" || seen[id] || !existingSet[id] {
			return ErrInvalidAutomationOrderIDs
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE automations SET display_order = ?, updated_at = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range automationIDs {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id); err != nil {
			return err
		}
	}

	nextIdx := len(automationIDs)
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

func (r *sqliteRepository) ListEnabled(ctx context.Context) ([]*Automation, error) {
	query := `
		SELECT id, name, is_enabled, mode, cooldown_sec, display_order,
		       triggers_json, steps_json, schedule_states_json, created_at, updated_at
		FROM automations
		WHERE is_enabled = 1
		ORDER BY display_order ASC, id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list enabled automations: %w", err)
	}
	defer rows.Close()

	var automations []*Automation
	for rows.Next() {
		auto, err := scanAutomation(rows)
		if err != nil {
			return nil, err
		}
		automations = append(automations, auto)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate enabled automations: %w", err)
	}
	if automations == nil {
		automations = []*Automation{}
	}
	_ = r.populateRelations(ctx, automations...)
	return automations, nil
}

func (r *sqliteRepository) GetByID(ctx context.Context, id string) (*Automation, error) {
	query := `
		SELECT id, name, is_enabled, mode, cooldown_sec, display_order,
		       triggers_json, steps_json, schedule_states_json, created_at, updated_at
		FROM automations
		WHERE id = ?;
	`
	row := r.db.QueryRowContext(ctx, query, id)
	auto, err := scanAutomation(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAutomationNotFound
		}
		return nil, fmt.Errorf("get automation by id: %w", err)
	}
	_ = r.populateRelations(ctx, auto)
	return auto, nil
}

func marshalScheduleStates(states map[string]string) (string, error) {
	if len(states) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(states)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (r *sqliteRepository) Create(ctx context.Context, auto *Automation) error {
	triggersJSON, err := json.Marshal(auto.Triggers)
	if err != nil {
		return fmt.Errorf("marshal triggers: %w", err)
	}
	stepsJSON, err := json.Marshal(auto.Steps)
	if err != nil {
		return fmt.Errorf("marshal steps: %w", err)
	}
	statesJSON, err := marshalScheduleStates(auto.ScheduleStates)
	if err != nil {
		return fmt.Errorf("marshal schedule states: %w", err)
	}
	mode := auto.Mode
	if mode == "" {
		mode = ConcurrencyModeSingle
	}

	query := `
		INSERT INTO automations (
			id, name, is_enabled, mode, cooldown_sec, display_order,
			triggers_json, steps_json, schedule_states_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`
	isEnabled := 0
	if auto.IsEnabled {
		isEnabled = 1
	}

	_, err = r.db.ExecContext(ctx, query,
		auto.ID, auto.Name, isEnabled, mode, auto.CooldownSec, auto.DisplayOrder,
		string(triggersJSON), string(stepsJSON), statesJSON,
		auto.CreatedAt, auto.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert automation: %w", err)
	}
	return nil
}

func (r *sqliteRepository) Update(ctx context.Context, auto *Automation) error {
	triggersJSON, err := json.Marshal(auto.Triggers)
	if err != nil {
		return fmt.Errorf("marshal triggers: %w", err)
	}
	stepsJSON, err := json.Marshal(auto.Steps)
	if err != nil {
		return fmt.Errorf("marshal steps: %w", err)
	}
	statesJSON, err := marshalScheduleStates(auto.ScheduleStates)
	if err != nil {
		return fmt.Errorf("marshal schedule states: %w", err)
	}
	mode := auto.Mode
	if mode == "" {
		mode = ConcurrencyModeSingle
	}

	query := `
		UPDATE automations
		SET name = ?, is_enabled = ?, mode = ?, cooldown_sec = ?,
		    triggers_json = ?, steps_json = ?, schedule_states_json = ?, updated_at = ?
		WHERE id = ?;
	`
	isEnabled := 0
	if auto.IsEnabled {
		isEnabled = 1
	}

	res, err := r.db.ExecContext(ctx, query,
		auto.Name, isEnabled, mode, auto.CooldownSec,
		string(triggersJSON), string(stepsJSON), statesJSON,
		auto.UpdatedAt, auto.ID,
	)
	if err != nil {
		return fmt.Errorf("update automation: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAutomationNotFound
	}
	return nil
}

func (r *sqliteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM automations WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete automation: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAutomationNotFound
	}
	return nil
}

func (r *sqliteRepository) SetEnabled(ctx context.Context, id string, enabled bool) error {
	query := `UPDATE automations SET is_enabled = ?, updated_at = ? WHERE id = ?;`
	isEnabled := 0
	if enabled {
		isEnabled = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, query, isEnabled, now, id)
	if err != nil {
		return fmt.Errorf("set automation enabled: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAutomationNotFound
	}
	return nil
}

func (r *sqliteRepository) UpdateScheduleStates(ctx context.Context, id string, states map[string]string) error {
	statesJSON, err := marshalScheduleStates(states)
	if err != nil {
		return fmt.Errorf("marshal schedule states: %w", err)
	}
	res, err := r.db.ExecContext(ctx, `UPDATE automations SET schedule_states_json = ? WHERE id = ?;`, statesJSON, id)
	if err != nil {
		return fmt.Errorf("update schedule states: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAutomationNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAutomation(scanner rowScanner) (*Automation, error) {
	var (
		auto               Automation
		isEnabledInt       int
		mode               string
		triggersJSON       string
		stepsJSON          string
		scheduleStatesJSON string
	)

	err := scanner.Scan(
		&auto.ID,
		&auto.Name,
		&isEnabledInt,
		&mode,
		&auto.CooldownSec,
		&auto.DisplayOrder,
		&triggersJSON,
		&stepsJSON,
		&scheduleStatesJSON,
		&auto.CreatedAt,
		&auto.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	auto.IsEnabled = isEnabledInt == 1
	if mode == "" {
		mode = ConcurrencyModeSingle
	}
	auto.Mode = mode

	if err := json.Unmarshal([]byte(triggersJSON), &auto.Triggers); err != nil {
		return nil, fmt.Errorf("unmarshal triggers_json for automation %s: %w", auto.ID, err)
	}
	for i := range auto.Triggers {
		if auto.Triggers[i].Type == TriggerTypeSchedule {
			if auto.Triggers[i].Schedule != nil && auto.Triggers[i].Value == nil {
				auto.Triggers[i].Value = *auto.Triggers[i].Schedule
			} else if auto.Triggers[i].Value != nil && auto.Triggers[i].Schedule == nil {
				if spec, err := ParseScheduleSpec(auto.Triggers[i].Value); err == nil {
					auto.Triggers[i].Schedule = &spec
				}
			}
		}
	}
	if err := json.Unmarshal([]byte(stepsJSON), &auto.Steps); err != nil {
		return nil, fmt.Errorf("unmarshal steps_json for automation %s: %w", auto.ID, err)
	}

	auto.ScheduleStates = make(map[string]string)
	if scheduleStatesJSON != "" && scheduleStatesJSON != "{}" {
		_ = json.Unmarshal([]byte(scheduleStatesJSON), &auto.ScheduleStates)
		if auto.ScheduleStates == nil {
			auto.ScheduleStates = make(map[string]string)
		}
	}

	if auto.Triggers == nil {
		auto.Triggers = []AutomationTrigger{}
	}
	if auto.Steps == nil {
		auto.Steps = []FlowStep{}
	}
	EnsureWorkflowIDs(auto.Triggers, auto.Steps)

	return &auto, nil
}

func (r *sqliteRepository) populateRelations(ctx context.Context, automations ...*Automation) error {
	return enrichAutomationRelations(ctx, r.db, automations, nil)
}
