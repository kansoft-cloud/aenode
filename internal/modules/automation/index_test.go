package automation

import (
	"testing"
)

func TestBuildSnapshot(t *testing.T) {
	autos := []*Automation{
		{
			ID:           "a1",
			Name:         "Auto 1",
			IsEnabled:    true,
			DisplayOrder: 10,
			Triggers: []AutomationTrigger{
				{ID: "t1", Type: TriggerTypeIOPoint, TargetID: "point_temp"},
			},
		},
		{
			ID:           "a2",
			Name:         "Auto 2 (Disabled)",
			IsEnabled:    false,
			DisplayOrder: 1,
			Triggers: []AutomationTrigger{
				{ID: "t2", Type: TriggerTypeIOPoint, TargetID: "point_temp"},
			},
		},
		{
			ID:           "a3",
			Name:         "Auto 3 (Earlier Order)",
			IsEnabled:    true,
			DisplayOrder: 2,
			Triggers: []AutomationTrigger{
				{ID: "t3", Type: TriggerTypeIOPoint, TargetID: "point_temp"},
			},
		},
		{
			ID:           "a4",
			Name:         "Auto 4 Other Point",
			IsEnabled:    true,
			DisplayOrder: 5,
			Triggers: []AutomationTrigger{
				{ID: "t4", Type: TriggerTypeIOPoint, TargetID: "point_humidity"},
			},
		},
		{
			ID:           "a5_sched",
			Name:         "Auto 5 Schedule",
			IsEnabled:    true,
			DisplayOrder: 20,
			Triggers: []AutomationTrigger{
				{ID: "t5", Type: TriggerTypeSchedule},
			},
		},
		{
			ID:           "a6_sched_first",
			Name:         "Auto 6 Schedule First",
			IsEnabled:    true,
			DisplayOrder: 3,
			Triggers: []AutomationTrigger{
				{ID: "t6", Type: TriggerTypeSchedule},
			},
		},
		{
			ID:           "a7_sched_disabled",
			Name:         "Auto 7 Schedule Disabled",
			IsEnabled:    false,
			DisplayOrder: 0,
			Triggers: []AutomationTrigger{
				{ID: "t7", Type: TriggerTypeSchedule},
			},
		},
	}

	snap := BuildSnapshot(autos)

	// All automations should be indexed by ID regardless of enabled status
	if a, ok := snap.GetAutomation("a2"); !ok || a.Name != "Auto 2 (Disabled)" {
		t.Fatalf("expected a2 to be indexed in allAutomations")
	}

	// Only enabled automations should be in byIOPoint
	tempAutos := snap.GetAutomationsByIOPoint("point_temp")
	if len(tempAutos) != 2 {
		t.Fatalf("expected 2 enabled automations for point_temp, got %d", len(tempAutos))
	}

	// Verify display_order ascending: a3 (2) before a1 (10)
	if tempAutos[0].ID != "a3" || tempAutos[1].ID != "a1" {
		t.Errorf("expected order [a3, a1], got [%s, %s]", tempAutos[0].ID, tempAutos[1].ID)
	}

	// Verify other point
	humAutos := snap.GetAutomationsByIOPoint("point_humidity")
	if len(humAutos) != 1 || humAutos[0].ID != "a4" {
		t.Errorf("expected [a4] for point_humidity")
	}

	// Verify Schedule automations
	schedAutos := snap.GetScheduleAutomations()
	if len(schedAutos) != 2 {
		t.Fatalf("expected 2 enabled schedule automations, got %d", len(schedAutos))
	}
	if schedAutos[0].ID != "a6_sched_first" || schedAutos[1].ID != "a5_sched" {
		t.Errorf("expected schedule automations ordered by display_order [a6_sched_first, a5_sched], got [%s, %s]", schedAutos[0].ID, schedAutos[1].ID)
	}

	// Non-existent point
	if snap.GetAutomationsByIOPoint("unknown") != nil {
		t.Errorf("expected nil for unknown point")
	}
}
