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
	List(ctx context.Context) ([]*Rule, error)
	ListCursor(ctx context.Context, cursor string, limit int) ([]*Rule, error)
	ListOrder(ctx context.Context) ([]*Rule, error)
	NextDisplayOrder(ctx context.Context) (int, error)
	UpdateOrder(ctx context.Context, ruleIDs []string, updatedAt string) error
	ListEnabled(ctx context.Context) ([]*Rule, error)
	GetByID(ctx context.Context, id string) (*Rule, error)
	Create(ctx context.Context, rule *Rule) error
	Update(ctx context.Context, rule *Rule) error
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

func (r *sqliteRepository) List(ctx context.Context) ([]*Rule, error) {
	query := `
		SELECT id, name, is_enabled, priority, cooldown_sec, display_order,
		       condition_logic, conditions_json, actions_json, schedule_states_json, created_at, updated_at
		FROM rules
		ORDER BY priority DESC, created_at DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", err)
	}
	defer rows.Close()

	var rules []*Rule
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rules: %w", err)
	}
	if rules == nil {
		rules = []*Rule{}
	}
	_ = r.populateRelations(ctx, rules...)
	return rules, nil
}

func (r *sqliteRepository) ListCursor(ctx context.Context, cursor string, limit int) ([]*Rule, error) {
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
		SELECT id, name, is_enabled, priority, cooldown_sec, display_order,
		       condition_logic, conditions_json, actions_json, schedule_states_json, created_at, updated_at
		FROM rules
		%s
		ORDER BY display_order ASC, id DESC
		LIMIT ?;
	`, whereSQL)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list rules cursor: %w", err)
	}
	defer rows.Close()

	var rules []*Rule
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rules cursor: %w", err)
	}
	if rules == nil {
		rules = []*Rule{}
	}
	_ = r.populateRelations(ctx, rules...)
	return rules, nil
}

func (r *sqliteRepository) ListOrder(ctx context.Context) ([]*Rule, error) {
	query := `
		SELECT id, name, is_enabled, priority, cooldown_sec, display_order,
		       condition_logic, conditions_json, actions_json, schedule_states_json, created_at, updated_at
		FROM rules
		ORDER BY display_order ASC, id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list rules order: %w", err)
	}
	defer rows.Close()

	var rules []*Rule
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rules order: %w", err)
	}
	if rules == nil {
		rules = []*Rule{}
	}
	_ = r.populateRelations(ctx, rules...)
	return rules, nil
}

func (r *sqliteRepository) NextDisplayOrder(ctx context.Context) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM rules").Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (r *sqliteRepository) UpdateOrder(ctx context.Context, ruleIDs []string, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id FROM rules ORDER BY display_order ASC, id DESC")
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

	seen := make(map[string]bool, len(ruleIDs))
	for _, id := range ruleIDs {
		if id == "" || seen[id] || !existingSet[id] {
			return ErrInvalidRuleOrderIDs
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE rules SET display_order = ?, updated_at = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range ruleIDs {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id); err != nil {
			return err
		}
	}

	nextIdx := len(ruleIDs)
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

func (r *sqliteRepository) ListEnabled(ctx context.Context) ([]*Rule, error) {
	query := `
		SELECT id, name, is_enabled, priority, cooldown_sec, display_order,
		       condition_logic, conditions_json, actions_json, schedule_states_json, created_at, updated_at
		FROM rules
		WHERE is_enabled = 1
		ORDER BY priority DESC, created_at DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list enabled rules: %w", err)
	}
	defer rows.Close()

	var rules []*Rule
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate enabled rules: %w", err)
	}
	if rules == nil {
		rules = []*Rule{}
	}
	_ = r.populateRelations(ctx, rules...)
	return rules, nil
}

func (r *sqliteRepository) GetByID(ctx context.Context, id string) (*Rule, error) {
	query := `
		SELECT id, name, is_enabled, priority, cooldown_sec, display_order,
		       condition_logic, conditions_json, actions_json, schedule_states_json, created_at, updated_at
		FROM rules
		WHERE id = ?;
	`
	row := r.db.QueryRowContext(ctx, query, id)
	rule, err := scanRule(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, fmt.Errorf("get rule by id: %w", err)
	}
	_ = r.populateRelations(ctx, rule)
	return rule, nil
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

func (r *sqliteRepository) Create(ctx context.Context, rule *Rule) error {
	conditionsJSON, err := json.Marshal(rule.Conditions)
	if err != nil {
		return fmt.Errorf("marshal conditions: %w", err)
	}
	actionsJSON, err := json.Marshal(rule.Actions)
	if err != nil {
		return fmt.Errorf("marshal actions: %w", err)
	}
	statesJSON, err := marshalScheduleStates(rule.ScheduleStates)
	if err != nil {
		return fmt.Errorf("marshal schedule states: %w", err)
	}
	logic := rule.ConditionLogic
	if logic == "" {
		logic = ConditionLogicAnd
	}

	query := `
		INSERT INTO rules (
			id, name, is_enabled, priority, cooldown_sec, display_order,
			condition_logic, conditions_json, actions_json, schedule_states_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`
	isEnabled := 0
	if rule.IsEnabled {
		isEnabled = 1
	}

	_, err = r.db.ExecContext(ctx, query,
		rule.ID, rule.Name, isEnabled, rule.Priority, rule.CooldownSec, rule.DisplayOrder,
		logic, string(conditionsJSON), string(actionsJSON), statesJSON,
		rule.CreatedAt, rule.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert rule: %w", err)
	}
	return nil
}

func (r *sqliteRepository) Update(ctx context.Context, rule *Rule) error {
	conditionsJSON, err := json.Marshal(rule.Conditions)
	if err != nil {
		return fmt.Errorf("marshal conditions: %w", err)
	}
	actionsJSON, err := json.Marshal(rule.Actions)
	if err != nil {
		return fmt.Errorf("marshal actions: %w", err)
	}
	statesJSON, err := marshalScheduleStates(rule.ScheduleStates)
	if err != nil {
		return fmt.Errorf("marshal schedule states: %w", err)
	}
	logic := rule.ConditionLogic
	if logic == "" {
		logic = ConditionLogicAnd
	}

	query := `
		UPDATE rules
		SET name = ?, is_enabled = ?, priority = ?, cooldown_sec = ?,
		    condition_logic = ?, conditions_json = ?, actions_json = ?, schedule_states_json = ?, updated_at = ?
		WHERE id = ?;
	`
	isEnabled := 0
	if rule.IsEnabled {
		isEnabled = 1
	}

	res, err := r.db.ExecContext(ctx, query,
		rule.Name, isEnabled, rule.Priority, rule.CooldownSec,
		logic, string(conditionsJSON), string(actionsJSON), statesJSON,
		rule.UpdatedAt, rule.ID,
	)
	if err != nil {
		return fmt.Errorf("update rule: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrRuleNotFound
	}
	return nil
}

func (r *sqliteRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM rules WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete rule: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrRuleNotFound
	}
	return nil
}

func (r *sqliteRepository) SetEnabled(ctx context.Context, id string, enabled bool) error {
	query := `UPDATE rules SET is_enabled = ?, updated_at = ? WHERE id = ?;`
	isEnabled := 0
	if enabled {
		isEnabled = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, query, isEnabled, now, id)
	if err != nil {
		return fmt.Errorf("set rule enabled: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrRuleNotFound
	}
	return nil
}

func (r *sqliteRepository) UpdateScheduleStates(ctx context.Context, id string, states map[string]string) error {
	statesJSON, err := marshalScheduleStates(states)
	if err != nil {
		return fmt.Errorf("marshal schedule states: %w", err)
	}
	res, err := r.db.ExecContext(ctx, `UPDATE rules SET schedule_states_json = ? WHERE id = ?;`, statesJSON, id)
	if err != nil {
		return fmt.Errorf("update schedule states: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrRuleNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRule(scanner rowScanner) (*Rule, error) {
	var (
		rule               Rule
		isEnabledInt       int
		conditionLogic     string
		conditionsJSON     string
		actionsJSON        string
		scheduleStatesJSON string
	)

	err := scanner.Scan(
		&rule.ID,
		&rule.Name,
		&isEnabledInt,
		&rule.Priority,
		&rule.CooldownSec,
		&rule.DisplayOrder,
		&conditionLogic,
		&conditionsJSON,
		&actionsJSON,
		&scheduleStatesJSON,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	rule.IsEnabled = isEnabledInt == 1
	if conditionLogic == "" {
		conditionLogic = ConditionLogicAnd
	}
	rule.ConditionLogic = conditionLogic

	if err := json.Unmarshal([]byte(conditionsJSON), &rule.Conditions); err != nil {
		return nil, fmt.Errorf("unmarshal conditions_json for rule %s: %w", rule.ID, err)
	}
	for i := range rule.Conditions {
		if rule.Conditions[i].Type == ConditionTypeSchedule {
			if rule.Conditions[i].Schedule != nil && rule.Conditions[i].Value == nil {
				rule.Conditions[i].Value = *rule.Conditions[i].Schedule
			} else if rule.Conditions[i].Value != nil && rule.Conditions[i].Schedule == nil {
				if spec, err := ParseScheduleSpec(rule.Conditions[i].Value); err == nil {
					rule.Conditions[i].Schedule = &spec
				}
			}
		}
	}
	if err := json.Unmarshal([]byte(actionsJSON), &rule.Actions); err != nil {
		return nil, fmt.Errorf("unmarshal actions_json for rule %s: %w", rule.ID, err)
	}

	rule.ScheduleStates = make(map[string]string)
	if scheduleStatesJSON != "" && scheduleStatesJSON != "{}" {
		_ = json.Unmarshal([]byte(scheduleStatesJSON), &rule.ScheduleStates)
		if rule.ScheduleStates == nil {
			rule.ScheduleStates = make(map[string]string)
		}
	}

	if rule.Conditions == nil {
		rule.Conditions = []Condition{}
	}
	if rule.Actions == nil {
		rule.Actions = []Action{}
	}

	return &rule, nil
}

func (r *sqliteRepository) populateRelations(ctx context.Context, rules ...*Rule) error {
	return enrichAutomationRelations(ctx, r.db, rules, nil)
}
