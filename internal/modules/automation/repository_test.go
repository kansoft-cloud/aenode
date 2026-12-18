package automation

import (
	"context"
	"database/sql"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/database"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return db
}

func TestRepository_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	// 1. Create
	rule := &Rule{
		ID:          "rule-1",
		Name:        "Test Rule 1",
		IsEnabled:   true,
		Priority:    10,
		CooldownSec: 5,
		Conditions: []Condition{
			{TargetID: "point-temp", Operator: OpGt, Value: 30.0},
			{TargetID: "point-fan", Operator: OpEq, Value: false},
		},
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "point-fan", Value: true},
		},
		CreatedAt: "2026-10-14T10:00:00Z",
		UpdatedAt: "2026-10-14T10:00:00Z",
	}

	if err := repo.Create(ctx, rule); err != nil {
		t.Fatalf("create rule: %v", err)
	}

	// 2. GetByID
	fetched, err := repo.GetByID(ctx, "rule-1")
	if err != nil {
		t.Fatalf("get rule by id: %v", err)
	}
	if fetched.Name != "Test Rule 1" || !fetched.IsEnabled || fetched.Priority != 10 {
		t.Errorf("mismatch on fetched rule: %+v", fetched)
	}
	if len(fetched.Conditions) != 2 || len(fetched.Actions) != 1 {
		t.Errorf("mismatch on conditions/actions length: %+v", fetched)
	}

	// 3. List & ListEnabled
	list, err := repo.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 rule in list, got %d, err: %v", len(list), err)
	}

	// 4. Update
	fetched.Name = "Updated Rule Name"
	fetched.Priority = 20
	if err := repo.Update(ctx, fetched); err != nil {
		t.Fatalf("update rule: %v", err)
	}

	updated, err := repo.GetByID(ctx, "rule-1")
	if err != nil || updated.Name != "Updated Rule Name" || updated.Priority != 20 {
		t.Fatalf("expected updated rule, got %+v", updated)
	}

	// 5. SetEnabled (toggle)
	if err := repo.SetEnabled(ctx, "rule-1", false); err != nil {
		t.Fatalf("set enabled false: %v", err)
	}

	disabled, err := repo.GetByID(ctx, "rule-1")
	if err != nil || disabled.IsEnabled {
		t.Fatalf("expected rule to be disabled")
	}

	enabledList, err := repo.ListEnabled(ctx)
	if err != nil || len(enabledList) != 0 {
		t.Fatalf("expected 0 enabled rules, got %d", len(enabledList))
	}

	// 6. Delete
	if err := repo.Delete(ctx, "rule-1"); err != nil {
		t.Fatalf("delete rule: %v", err)
	}

	_, err = repo.GetByID(ctx, "rule-1")
	if err == nil {
		t.Fatalf("expected not found error after delete")
	}
}

func TestRepository_PopulateRelations(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert test controller, IO point and scene
	_, err := db.Exec(`
		INSERT INTO controllers (id, name, code, is_enabled, created_at, updated_at)
		VALUES ('ctrl-1', 'Controller 1', 'CTRL_01', 1, '2026-10-14T00:00:00Z', '2026-10-14T00:00:00Z');
	`)
	if err != nil {
		t.Fatalf("insert controller: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO io_points (id, controller_id, name, code, role, data_type, access_mode, created_at, updated_at)
		VALUES ('pt-temp', 'ctrl-1', 'Cảm biến nhiệt độ', 'AI_01', 'sensor', 'float', 'read_only', '2026-10-14T00:00:00Z', '2026-10-14T00:00:00Z'),
		       ('pt-relay', 'ctrl-1', 'Relay Quạt', 'DO_01', 'switch_control', 'boolean', 'read_write', '2026-10-14T00:00:00Z', '2026-10-14T00:00:00Z');
	`)
	if err != nil {
		t.Fatalf("insert io points: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO scenes (id, name, actions_json, resume_on_reboot, resume_delay_sec, is_running, current_step, created_at, updated_at)
		VALUES ('scene-cool', 'Kịch bản làm mát', '[]', 0, 60, 0, 0, '2026-10-14T00:00:00Z', '2026-10-14T00:00:00Z');
	`)
	if err != nil {
		t.Fatalf("insert scene: %v", err)
	}

	repo := NewRepository(db)
	ctx := context.Background()

	rule := &Rule{
		ID:          "rule-populate",
		Name:        "Rule with Relations",
		IsEnabled:   true,
		Priority:    1,
		CooldownSec: 0,
		Conditions: []Condition{
			{TargetID: "pt-temp", Operator: OpGt, Value: 30.0},
		},
		Actions: []Action{
			{Type: ActionTypeIOWrite, TargetID: "pt-relay", Value: true},
			{Type: ActionTypeRunScene, TargetID: "scene-cool"},
		},
		CreatedAt: "2026-10-14T10:00:00Z",
		UpdatedAt: "2026-10-14T10:00:00Z",
	}

	if err := repo.Create(ctx, rule); err != nil {
		t.Fatalf("create rule: %v", err)
	}

	fetched, err := repo.GetByID(ctx, "rule-populate")
	if err != nil {
		t.Fatalf("get rule: %v", err)
	}

	if fetched.Conditions[0].Target == nil || fetched.Conditions[0].Target.Name != "Cảm biến nhiệt độ" {
		t.Fatalf("expected condition target populated with 'Cảm biến nhiệt độ', got %+v", fetched.Conditions[0].Target)
	}

	if fetched.Actions[0].Target == nil || fetched.Actions[0].Target.Name != "Relay Quạt" {
		t.Fatalf("expected action target populated with 'Relay Quạt', got %+v", fetched.Actions[0].Target)
	}

	if fetched.Actions[1].Scene == nil || fetched.Actions[1].Scene.Name != "Kịch bản làm mát" {
		t.Fatalf("expected action scene populated with 'Kịch bản làm mát', got %+v", fetched.Actions[1].Scene)
	}
}

func TestRuleRepository_OrderAndCursor(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	for i, id := range []string{"rule-a", "rule-b", "rule-c"} {
		err := repo.Create(ctx, &Rule{
			ID:           id,
			Name:         "Rule " + id,
			IsEnabled:    true,
			DisplayOrder: i,
			Conditions:   []Condition{{Type: ConditionTypeTimeRange, StartTime: "08:00", EndTime: "18:00"}},
			Actions:      []Action{},
			CreatedAt:    "2026-10-14T10:00:00Z",
			UpdatedAt:    "2026-10-14T10:00:00Z",
		})
		if err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}

	if err := repo.UpdateOrder(ctx, []string{"rule-c", "rule-a", "rule-b"}, "2026-10-14T11:00:00Z"); err != nil {
		t.Fatalf("UpdateOrder: %v", err)
	}

	list, err := repo.ListCursor(ctx, "", 10)
	if err != nil {
		t.Fatalf("ListCursor: %v", err)
	}
	if len(list) != 3 || list[0].ID != "rule-c" || list[1].ID != "rule-a" || list[2].ID != "rule-b" {
		t.Fatalf("unexpected order: %v", []string{list[0].ID, list[1].ID, list[2].ID})
	}

	if err := repo.UpdateOrder(ctx, []string{"missing"}, "2026-10-14T11:00:00Z"); err != ErrInvalidRuleOrderIDs {
		t.Fatalf("expected ErrInvalidRuleOrderIDs, got %v", err)
	}
}
