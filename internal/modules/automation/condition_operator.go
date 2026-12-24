package automation

import (
	"context"
	"fmt"
	"strings"
)

type PointMetaResolver func(ctx context.Context, pointID string) (role, dataType string, ok bool)

func IsOperatorAllowedForPoint(op, role, dataType string) bool {
	op = strings.ToLower(strings.TrimSpace(op))
	if !validConditionOps[op] {
		return false
	}
	if op == OpEq || op == OpNeq || op == OpChanged {
		return true
	}
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "switch_control" || role == "select_control" || role == "button_control" {
		return false
	}
	if role == "level_control" {
		return true
	}
	dt := strings.ToLower(strings.TrimSpace(dataType))
	return dt == "integer" || dt == "float"
}

func ValidateConditionOperatorForPoint(ctx context.Context, devResolver DeviceResolver, pointResolver PointMetaResolver, c Condition) error {
	if pointResolver == nil {
		return nil
	}
	cType := strings.ToLower(strings.TrimSpace(c.Type))
	if cType != "" && cType != ConditionTypeIOPoint && cType != ConditionTypeDevice {
		return nil
	}
	var pointID string
	if cType == ConditionTypeDevice {
		resolved, err := ResolveConditionPointForIndex(ctx, devResolver, c)
		if err != nil || strings.TrimSpace(resolved) == "" {
			return nil
		}
		pointID = resolved
	} else {
		pointID = strings.TrimSpace(c.TargetID)
	}
	role, dataType, ok := pointResolver(ctx, pointID)
	if !ok {
		return nil
	}
	if !IsOperatorAllowedForPoint(c.Operator, role, dataType) {
		return fmt.Errorf("%w: %s is not valid for %s/%s", ErrConditionOpInvalid, c.Operator, role, dataType)
	}
	return nil
}

func validateActionConditionOperators(ctx context.Context, devResolver DeviceResolver, pointResolver PointMetaResolver, act Action) error {
	if !strings.EqualFold(strings.TrimSpace(act.Type), ActionTypeWaitForCondition) {
		return nil
	}
	for _, c := range act.Conditions {
		if err := ValidateConditionOperatorForPoint(ctx, devResolver, pointResolver, c); err != nil {
			return err
		}
	}
	return nil
}

func ValidateTriggerOperatorForPoint(ctx context.Context, devResolver DeviceResolver, pointResolver PointMetaResolver, t AutomationTrigger) error {
	if pointResolver == nil {
		return nil
	}
	tType := strings.ToLower(strings.TrimSpace(t.Type))
	if tType == TriggerTypeSchedule {
		return nil
	}
	return ValidateConditionOperatorForPoint(ctx, devResolver, pointResolver, Condition{
		Type:     tType,
		TargetID: t.TargetID,
		PointID:  t.PointID,
		Operator: t.Operator,
		Value:    t.Value,
	})
}

func ValidateFlowStepConditionOperators(ctx context.Context, devResolver DeviceResolver, pointResolver PointMetaResolver, steps []FlowStep) error {
	for _, step := range steps {
		if strings.EqualFold(strings.TrimSpace(step.Type), StepTypeIf) {
			for _, br := range step.Branches {
				for _, c := range br.Conditions {
					if err := ValidateConditionOperatorForPoint(ctx, devResolver, pointResolver, c); err != nil {
						return err
					}
				}
				if err := ValidateFlowStepConditionOperators(ctx, devResolver, pointResolver, br.Steps); err != nil {
					return err
				}
			}
			if err := ValidateFlowStepConditionOperators(ctx, devResolver, pointResolver, step.ElseSteps); err != nil {
				return err
			}
			continue
		}
		if err := validateActionConditionOperators(ctx, devResolver, pointResolver, step.ToAction()); err != nil {
			return err
		}
	}
	return nil
}
