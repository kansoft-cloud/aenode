package automation

import (
	"context"
	"errors"
	"testing"
)

func TestIsOperatorAllowedForPoint(t *testing.T) {
	tests := []struct {
		name     string
		op       string
		role     string
		dataType string
		want     bool
	}{
		{"switch_control eq", OpEq, "switch_control", "boolean", true},
		{"switch_control gt", OpGt, "switch_control", "boolean", false},
		{"select_control integer neq", OpNeq, "select_control", "integer", true},
		{"select_control integer gt", OpGt, "select_control", "integer", false},
		{"button_control integer changed", OpChanged, "button_control", "integer", true},
		{"button_control integer lte", OpLte, "button_control", "integer", false},
		{"level_control gte", OpGte, "level_control", "integer", true},
		{"sensor float lt", OpLt, "sensor", "float", true},
		{"status integer gt", OpGt, "status", "integer", true},
		{"alarm boolean gt", OpGt, "alarm", "boolean", false},
		{"sensor string eq", OpEq, "sensor", "string", true},
		{"sensor string gt", OpGt, "sensor", "string", false},
		{"empty meta eq", OpEq, "", "", true},
		{"empty meta gt", OpGt, "", "", false},
		{"invalid op", "contains", "sensor", "float", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsOperatorAllowedForPoint(tc.op, tc.role, tc.dataType); got != tc.want {
				t.Fatalf("IsOperatorAllowedForPoint(%q, %q, %q) = %v, want %v", tc.op, tc.role, tc.dataType, got, tc.want)
			}
		})
	}
}

func TestValidateConditionOperatorForPoint(t *testing.T) {
	ctx := context.Background()
	devResolver := &stubDeviceResolver{
		devices: map[string]*DeviceTargetInfo{
			"dev-mode": {
				ID:                       "dev-mode",
				Name:                     "Mode Device",
				IsEnabled:                true,
				PrimaryFeedbackIOPointID: "pt-select",
			},
			"dev-temp": {
				ID:                       "dev-temp",
				Name:                     "Temp Device",
				IsEnabled:                true,
				PrimaryFeedbackIOPointID: "pt-temp",
			},
		},
	}
	pointResolver := func(_ context.Context, pointID string) (string, string, bool) {
		switch pointID {
		case "pt-select":
			return "select_control", "integer", true
		case "pt-temp":
			return "sensor", "float", true
		default:
			return "", "", false
		}
	}

	if err := ValidateConditionOperatorForPoint(ctx, devResolver, pointResolver, Condition{
		Type:     ConditionTypeIOPoint,
		TargetID: "pt-temp",
		Operator: OpGt,
	}); err != nil {
		t.Fatalf("expected nil for sensor float gt, got %v", err)
	}

	err := ValidateConditionOperatorForPoint(ctx, devResolver, pointResolver, Condition{
		Type:     ConditionTypeDevice,
		TargetID: "dev-mode",
		Operator: OpGt,
	})
	if !errors.Is(err, ErrConditionOpInvalid) {
		t.Fatalf("expected ErrConditionOpInvalid for select_control gt, got %v", err)
	}

	if err := ValidateConditionOperatorForPoint(ctx, devResolver, pointResolver, Condition{
		Type:     ConditionTypeIOPoint,
		TargetID: "pt-missing",
		Operator: OpGt,
	}); err != nil {
		t.Fatalf("expected nil for missing point metadata, got %v", err)
	}

	err = validateActionConditionOperators(ctx, devResolver, pointResolver, Action{
		Type:        ActionTypeWaitForCondition,
		DurationSec: 5,
		Conditions: []Condition{
			{Type: ConditionTypeDevice, TargetID: "dev-mode", Operator: OpLte, Value: 1},
		},
	})
	if !errors.Is(err, ErrConditionOpInvalid) {
		t.Fatalf("expected ErrConditionOpInvalid from wait_for_condition, got %v", err)
	}
}
