package automation

import (
	"testing"
)

func TestBuildSnapshot(t *testing.T) {
	rules := []*Rule{
		{
			ID:        "r1",
			Name:      "Rule 1",
			IsEnabled: true,
			Priority:  10,
			Conditions: []Condition{
				{
					Type:     ConditionTypeIOPoint,
					TargetID: "point_temp",
				},
			},
		},
		{
			ID:        "r2",
			Name:      "Rule 2 (Disabled)",
			IsEnabled: false,
			Priority:  50,
			Conditions: []Condition{
				{
					Type:     ConditionTypeIOPoint,
					TargetID: "point_temp",
				},
			},
		},
		{
			ID:        "r3",
			Name:      "Rule 3 (High Priority)",
			IsEnabled: true,
			Priority:  100,
			Conditions: []Condition{
				{
					Type:     ConditionTypeIOPoint,
					TargetID: "point_temp",
				},
			},
		},
		{
			ID:        "r4",
			Name:      "Rule 4 Other Point",
			IsEnabled: true,
			Priority:  5,
			Conditions: []Condition{
				{
					Type:     ConditionTypeIOPoint,
					TargetID: "point_humidity",
				},
			},
		},
		{
			ID:        "r5_sched",
			Name:      "Rule 5 Schedule",
			IsEnabled: true,
			Priority:  20,
			Conditions: []Condition{
				{
					Type: ConditionTypeSchedule,
				},
			},
		},
		{
			ID:        "r6_sched_high",
			Name:      "Rule 6 Schedule High",
			IsEnabled: true,
			Priority:  80,
			Conditions: []Condition{
				{
					Type: ConditionTypeSchedule,
				},
			},
		},
		{
			ID:        "r7_sched_disabled",
			Name:      "Rule 7 Schedule Disabled",
			IsEnabled: false,
			Priority:  99,
			Conditions: []Condition{
				{
					Type: ConditionTypeSchedule,
				},
			},
		},
	}

	snap := BuildSnapshot(rules)

	// All rules should be indexed by ID regardless of enabled status
	if r, ok := snap.GetRule("r2"); !ok || r.Name != "Rule 2 (Disabled)" {
		t.Fatalf("expected r2 to be indexed in allRules")
	}

	// Only enabled rules should be in byIOPoint
	tempRules := snap.GetRulesByIOPoint("point_temp")
	if len(tempRules) != 2 {
		t.Fatalf("expected 2 enabled rules for point_temp, got %d", len(tempRules))
	}

	// Verify priority ordering: r3 (100) before r1 (10)
	if tempRules[0].ID != "r3" || tempRules[1].ID != "r1" {
		t.Errorf("expected priority order [r3, r1], got [%s, %s]", tempRules[0].ID, tempRules[1].ID)
	}

	// Verify other point
	humRules := snap.GetRulesByIOPoint("point_humidity")
	if len(humRules) != 1 || humRules[0].ID != "r4" {
		t.Errorf("expected [r4] for point_humidity")
	}

	// Verify Schedule rules
	schedRules := snap.GetScheduleRules()
	if len(schedRules) != 2 {
		t.Fatalf("expected 2 enabled schedule rules, got %d", len(schedRules))
	}
	if schedRules[0].ID != "r6_sched_high" || schedRules[1].ID != "r5_sched" {
		t.Errorf("expected schedule rules ordered by priority desc [r6_sched_high, r5_sched], got [%s, %s]", schedRules[0].ID, schedRules[1].ID)
	}

	// Non-existent point
	if snap.GetRulesByIOPoint("unknown") != nil {
		t.Errorf("expected nil for unknown point")
	}
}

func TestBuildSnapshot_ScheduleIOPointIndexing(t *testing.T) {
	rules := []*Rule{
		{
			ID:             "and-sched-rule",
			IsEnabled:      true,
			ConditionLogic: ConditionLogicAnd,
			Conditions: []Condition{
				{Type: ConditionTypeSchedule},
				{Type: ConditionTypeIOPoint, TargetID: "p1", Operator: OpGt, Value: 30},
			},
		},
		{
			ID:             "or-sched-rule",
			IsEnabled:      true,
			ConditionLogic: ConditionLogicOr,
			Conditions: []Condition{
				{Type: ConditionTypeSchedule},
				{Type: ConditionTypeIOPoint, TargetID: "p1", Operator: OpGt, Value: 30},
			},
		},
	}

	snap := BuildSnapshot(rules)
	byPoint := snap.GetRulesByIOPoint("p1")
	if len(byPoint) != 1 || byPoint[0].ID != "or-sched-rule" {
		t.Fatalf("expected only or-sched-rule in byIOPoint, got %+v", byPoint)
	}
	if len(snap.GetScheduleRules()) != 2 {
		t.Fatalf("expected 2 schedule rules, got %d", len(snap.GetScheduleRules()))
	}
}
