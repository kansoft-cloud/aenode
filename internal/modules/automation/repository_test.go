package automation

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("migrations failed: %v", err)
	}
	return db
}

func TestRepository_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)
	auto := &Automation{
		ID:          "auto-1",
		Name:        "High Temp Fan",
		IsEnabled:   true,
		Mode:        ConcurrencyModeRestart,
		CooldownSec: 60,
		Triggers: []AutomationTrigger{
			{ID: "t1", Type: TriggerTypeIOPoint, TargetID: "pt-temp", Operator: OpGt, Value: 30},
		},
		Steps: []FlowStep{
			{
				ID:   "s1",
				Type: StepTypeIf,
				Branches: []FlowBranch{
					{
						ID:             "b1",
						ConditionLogic: ConditionLogicAnd,
						Conditions:     []Condition{{Type: ConditionTypeIOPoint, TargetID: "pt-temp", Operator: OpGt, Value: 35}},
						Steps:          []FlowStep{{ID: "s1a", Type: ActionTypeIOWrite, TargetID: "pt-fan", Value: true}},
					},
				},
				ElseSteps: []FlowStep{{ID: "s1b", Type: ActionTypeDelay, DurationSec: 5}},
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := repo.Create(ctx, auto); err != nil {
		t.Fatalf("create automation failed: %v", err)
	}

	fetched, err := repo.GetByID(ctx, "auto-1")
	if err != nil {
		t.Fatalf("get automation failed: %v", err)
	}
	if fetched.Name != "High Temp Fan" || fetched.Mode != ConcurrencyModeRestart || !fetched.IsEnabled {
		t.Errorf("unexpected fetched automation: %+v", fetched)
	}
	if len(fetched.Triggers) != 1 || len(fetched.Steps) != 1 || len(fetched.Steps[0].Branches) != 1 || len(fetched.Steps[0].ElseSteps) != 1 {
		t.Errorf("unexpected triggers/steps: %+v", fetched)
	}

	fetched.Name = "Updated Fan"
	fetched.CooldownSec = 120
	if err := repo.Update(ctx, fetched); err != nil {
		t.Fatalf("update automation failed: %v", err)
	}

	enabledList, err := repo.ListEnabled(ctx)
	if err != nil || len(enabledList) != 1 || enabledList[0].Name != "Updated Fan" {
		t.Fatalf("unexpected enabled list: %+v, err=%v", enabledList, err)
	}

	if err := repo.SetEnabled(ctx, "auto-1", false); err != nil {
		t.Fatalf("set enabled failed: %v", err)
	}

	enabledList2, _ := repo.ListEnabled(ctx)
	if len(enabledList2) != 0 {
		t.Errorf("expected 0 enabled automations, got %d", len(enabledList2))
	}

	if err := repo.Delete(ctx, "auto-1"); err != nil {
		t.Fatalf("delete automation failed: %v", err)
	}

	_, err = repo.GetByID(ctx, "auto-1")
	if err != ErrAutomationNotFound {
		t.Errorf("expected ErrAutomationNotFound, got %v", err)
	}
}
