package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type SceneRepository interface {
	List(ctx context.Context) ([]*Scene, error)
	ListCursor(ctx context.Context, cursor string, limit int) ([]*Scene, error)
	ListOrder(ctx context.Context) ([]*Scene, error)
	NextDisplayOrder(ctx context.Context) (int, error)
	UpdateOrder(ctx context.Context, sceneIDs []string, updatedAt string) error
	GetByID(ctx context.Context, id string) (*Scene, error)
	Create(ctx context.Context, scene *Scene) error
	Update(ctx context.Context, scene *Scene) error
	Delete(ctx context.Context, id string) error
	SetRunningState(ctx context.Context, id string, isRunning bool, currentStep int, startedAt *string) error
	SetRuntimeState(ctx context.Context, id string, state SceneRuntimeState) error
	ListRunningScenes(ctx context.Context) ([]*Scene, error)
	FindAutomationsReferencingScene(ctx context.Context, sceneID string) ([]string, error)
	GetAutomationSceneIDs(ctx context.Context, automationID string) ([]string, error)
}

type sqliteSceneRepository struct {
	db *sql.DB
}

func NewSceneRepository(db *sql.DB) SceneRepository {
	return &sqliteSceneRepository{db: db}
}

func (r *sqliteSceneRepository) List(ctx context.Context) ([]*Scene, error) {
	query := `
		SELECT id, name, actions_json, resume_on_reboot, resume_delay_sec, display_order,
		       is_running, current_step, started_at, runtime_state_json, created_at, updated_at
		FROM scenes
		ORDER BY created_at DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list scenes: %w", err)
	}
	defer rows.Close()

	var scenes []*Scene
	for rows.Next() {
		scene, err := scanScene(rows)
		if err != nil {
			return nil, err
		}
		scenes = append(scenes, scene)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scenes: %w", err)
	}
	if scenes == nil {
		scenes = []*Scene{}
	}
	_ = r.populateRelations(ctx, scenes...)
	return scenes, nil
}

func (r *sqliteSceneRepository) ListCursor(ctx context.Context, cursor string, limit int) ([]*Scene, error) {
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
		SELECT id, name, actions_json, resume_on_reboot, resume_delay_sec, display_order,
		       is_running, current_step, started_at, runtime_state_json, created_at, updated_at
		FROM scenes
		%s
		ORDER BY display_order ASC, id DESC
		LIMIT ?;
	`, whereSQL)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list scenes cursor: %w", err)
	}
	defer rows.Close()

	var scenes []*Scene
	for rows.Next() {
		scene, err := scanScene(rows)
		if err != nil {
			return nil, err
		}
		scenes = append(scenes, scene)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scenes cursor: %w", err)
	}
	if scenes == nil {
		scenes = []*Scene{}
	}
	_ = r.populateRelations(ctx, scenes...)
	return scenes, nil
}

func (r *sqliteSceneRepository) ListOrder(ctx context.Context) ([]*Scene, error) {
	query := `
		SELECT id, name, actions_json, resume_on_reboot, resume_delay_sec, display_order,
		       is_running, current_step, started_at, runtime_state_json, created_at, updated_at
		FROM scenes
		ORDER BY display_order ASC, id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list scenes order: %w", err)
	}
	defer rows.Close()

	var scenes []*Scene
	for rows.Next() {
		scene, err := scanScene(rows)
		if err != nil {
			return nil, err
		}
		scenes = append(scenes, scene)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scenes order: %w", err)
	}
	if scenes == nil {
		scenes = []*Scene{}
	}
	_ = r.populateRelations(ctx, scenes...)
	return scenes, nil
}

func (r *sqliteSceneRepository) NextDisplayOrder(ctx context.Context) (int, error) {
	var next int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM scenes").Scan(&next); err != nil {
		return 0, err
	}
	return next, nil
}

func (r *sqliteSceneRepository) UpdateOrder(ctx context.Context, sceneIDs []string, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id FROM scenes ORDER BY display_order ASC, id DESC")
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

	seen := make(map[string]bool, len(sceneIDs))
	for _, id := range sceneIDs {
		if id == "" || seen[id] || !existingSet[id] {
			return ErrInvalidSceneOrderIDs
		}
		seen[id] = true
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE scenes SET display_order = ?, updated_at = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, id := range sceneIDs {
		if _, err := stmt.ExecContext(ctx, idx, updatedAt, id); err != nil {
			return err
		}
	}

	nextIdx := len(sceneIDs)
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

func (r *sqliteSceneRepository) GetByID(ctx context.Context, id string) (*Scene, error) {
	query := `
		SELECT id, name, actions_json, resume_on_reboot, resume_delay_sec, display_order,
		       is_running, current_step, started_at, runtime_state_json, created_at, updated_at
		FROM scenes
		WHERE id = ?;
	`
	row := r.db.QueryRowContext(ctx, query, id)
	scene, err := scanScene(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSceneNotFound
		}
		return nil, fmt.Errorf("get scene by id: %w", err)
	}
	_ = r.populateRelations(ctx, scene)
	return scene, nil
}

func (r *sqliteSceneRepository) Create(ctx context.Context, scene *Scene) error {
	actionsJSON, err := json.Marshal(scene.Actions)
	if err != nil {
		return fmt.Errorf("marshal actions: %w", err)
	}

	runtimeJSON := "{}"
	if scene.RuntimeState != nil && (scene.RuntimeState.IsPaused || scene.RuntimeState.RemainingSec != nil || scene.RuntimeState.PausedAt != nil) {
		b, err := json.Marshal(scene.RuntimeState)
		if err != nil {
			return fmt.Errorf("marshal runtime_state: %w", err)
		}
		runtimeJSON = string(b)
	}

	query := `
		INSERT INTO scenes (
			id, name, actions_json, resume_on_reboot, resume_delay_sec, display_order,
			is_running, current_step, started_at, runtime_state_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`
	resume := 0
	if scene.ResumeOnReboot {
		resume = 1
	}
	running := 0
	if scene.IsRunning {
		running = 1
	}
	delaySec := scene.ResumeDelaySec
	if delaySec <= 0 {
		delaySec = 60
	}

	_, err = r.db.ExecContext(ctx, query,
		scene.ID, scene.Name, string(actionsJSON), resume, delaySec, scene.DisplayOrder,
		running, scene.CurrentStep, scene.StartedAt, runtimeJSON, scene.CreatedAt, scene.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert scene: %w", err)
	}
	return nil
}

func (r *sqliteSceneRepository) Update(ctx context.Context, scene *Scene) error {
	actionsJSON, err := json.Marshal(scene.Actions)
	if err != nil {
		return fmt.Errorf("marshal actions: %w", err)
	}

	query := `
		UPDATE scenes
		SET name = ?, actions_json = ?, resume_on_reboot = ?, resume_delay_sec = ?, updated_at = ?
		WHERE id = ?;
	`
	resume := 0
	if scene.ResumeOnReboot {
		resume = 1
	}
	delaySec := scene.ResumeDelaySec
	if delaySec <= 0 {
		delaySec = 60
	}

	res, err := r.db.ExecContext(ctx, query,
		scene.Name, string(actionsJSON), resume, delaySec, scene.UpdatedAt, scene.ID,
	)
	if err != nil {
		return fmt.Errorf("update scene: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrSceneNotFound
	}
	return nil
}

func (r *sqliteSceneRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM scenes WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete scene: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrSceneNotFound
	}
	return nil
}

func (r *sqliteSceneRepository) SetRunningState(ctx context.Context, id string, isRunning bool, currentStep int, startedAt *string) error {
	query := `
		UPDATE scenes
		SET is_running = ?, current_step = ?, started_at = ?, runtime_state_json = '{}'
		WHERE id = ?;
	`
	running := 0
	if isRunning {
		running = 1
	}

	res, err := r.db.ExecContext(ctx, query, running, currentStep, startedAt, id)
	if err != nil {
		return fmt.Errorf("set scene running state: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrSceneNotFound
	}
	return nil
}

func (r *sqliteSceneRepository) SetRuntimeState(ctx context.Context, id string, state SceneRuntimeState) error {
	runtimeJSON := "{}"
	if state.IsPaused || state.RemainingSec != nil || state.PausedAt != nil {
		b, err := json.Marshal(state)
		if err != nil {
			return fmt.Errorf("marshal scene runtime state: %w", err)
		}
		runtimeJSON = string(b)
	}

	res, err := r.db.ExecContext(ctx, `UPDATE scenes SET runtime_state_json = ? WHERE id = ?;`, runtimeJSON, id)
	if err != nil {
		return fmt.Errorf("set scene runtime state: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrSceneNotFound
	}
	return nil
}

func (r *sqliteSceneRepository) ListRunningScenes(ctx context.Context) ([]*Scene, error) {
	query := `
		SELECT id, name, actions_json, resume_on_reboot, resume_delay_sec, display_order,
		       is_running, current_step, started_at, runtime_state_json, created_at, updated_at
		FROM scenes
		WHERE is_running = 1;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list running scenes: %w", err)
	}
	defer rows.Close()

	var scenes []*Scene
	for rows.Next() {
		scene, err := scanScene(rows)
		if err != nil {
			return nil, err
		}
		scenes = append(scenes, scene)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate running scenes: %w", err)
	}
	if scenes == nil {
		scenes = []*Scene{}
	}
	_ = r.populateRelations(ctx, scenes...)
	return scenes, nil
}

func collectSceneIDsFromSteps(steps []FlowStep, out map[string]bool) {
	for _, step := range steps {
		if (strings.EqualFold(step.Type, ActionTypeRunScene) || strings.EqualFold(step.Type, ActionTypeStopScene)) && step.TargetID != "" {
			out[step.TargetID] = true
		}
		for _, br := range step.Branches {
			collectSceneIDsFromSteps(br.Steps, out)
		}
		collectSceneIDsFromSteps(step.ElseSteps, out)
	}
}

func (r *sqliteSceneRepository) FindAutomationsReferencingScene(ctx context.Context, sceneID string) ([]string, error) {
	query := `
		SELECT name, steps_json
		FROM automations
		WHERE steps_json LIKE '%' || ? || '%';
	`
	rows, err := r.db.QueryContext(ctx, query, sceneID)
	if err != nil {
		return nil, fmt.Errorf("find automations referencing scene: %w", err)
	}
	defer rows.Close()

	var autoNames []string
	for rows.Next() {
		var name, stepsJSON string
		if err := rows.Scan(&name, &stepsJSON); err != nil {
			return nil, err
		}

		var steps []FlowStep
		if err := json.Unmarshal([]byte(stepsJSON), &steps); err != nil {
			continue
		}
		used := make(map[string]bool)
		collectSceneIDsFromSteps(steps, used)
		if used[sceneID] {
			autoNames = append(autoNames, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate referencing automations: %w", err)
	}
	return autoNames, nil
}

func (r *sqliteSceneRepository) GetAutomationSceneIDs(ctx context.Context, automationID string) ([]string, error) {
	query := `SELECT steps_json FROM automations WHERE id = ?;`
	var stepsJSON string
	err := r.db.QueryRowContext(ctx, query, automationID).Scan(&stepsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get automation steps: %w", err)
	}

	var steps []FlowStep
	if err := json.Unmarshal([]byte(stepsJSON), &steps); err != nil {
		return nil, nil
	}

	used := make(map[string]bool)
	collectSceneIDsFromSteps(steps, used)
	sceneIDs := make([]string, 0, len(used))
	for id := range used {
		sceneIDs = append(sceneIDs, id)
	}
	return sceneIDs, nil
}

func scanScene(scanner rowScanner) (*Scene, error) {
	var (
		scene       Scene
		actionsJSON string
		runtimeJSON string
		resumeInt   int
		runningInt  int
	)

	err := scanner.Scan(
		&scene.ID,
		&scene.Name,
		&actionsJSON,
		&resumeInt,
		&scene.ResumeDelaySec,
		&scene.DisplayOrder,
		&runningInt,
		&scene.CurrentStep,
		&scene.StartedAt,
		&runtimeJSON,
		&scene.CreatedAt,
		&scene.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	scene.ResumeOnReboot = resumeInt == 1
	scene.IsRunning = runningInt == 1

	if err := json.Unmarshal([]byte(actionsJSON), &scene.Actions); err != nil {
		return nil, fmt.Errorf("unmarshal actions_json for scene %s: %w", scene.ID, err)
	}
	if scene.Actions == nil {
		scene.Actions = []Action{}
	}

	trimmedRuntime := strings.TrimSpace(runtimeJSON)
	if trimmedRuntime != "" && trimmedRuntime != "{}" {
		var rs SceneRuntimeState
		if err := json.Unmarshal([]byte(trimmedRuntime), &rs); err != nil {
			return nil, fmt.Errorf("unmarshal runtime_state_json for scene %s: %w", scene.ID, err)
		}
		scene.RuntimeState = &rs
		if scene.IsRunning {
			scene.IsPaused = rs.IsPaused
			scene.RemainingSec = rs.RemainingSec
		}
	}

	return &scene, nil
}

func (r *sqliteSceneRepository) populateRelations(ctx context.Context, scenes ...*Scene) error {
	return enrichAutomationRelations(ctx, r.db, nil, scenes)
}
