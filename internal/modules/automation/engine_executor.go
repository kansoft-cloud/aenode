package automation

import (
	"context"
	"slices"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
)

type ActivityRecorder interface {
	Record(ctx context.Context, log *activitylog.ActivityLog) error
}

type ruleEvalMeta struct {
	statefulMet  []bool
	pulseIndices []int
	allMet       bool
}

func (e *Engine) fireActions(
	rule *Rule,
	ev TriggerEvent,
	conditionsSnap []activitylog.ConditionSnapshot,
	start time.Time,
	evalMeta ruleEvalMeta,
) {
	execCtx := ExecutionContext{
		RuleID:      rule.ID,
		TraceID:     ev.TraceID,
		Depth:       ev.Depth + 1,
		TriggeredAt: time.Now(),
	}

	steps := make([]SceneStepState, len(rule.Actions))
	for i := range steps {
		steps[i] = SceneStepState{Step: i, Status: SceneStepPending}
	}

	var actionsSnap []activitylog.ActionSnapshot
	var actionErr error
	var actionErrCode string
	for idx, action := range rule.Actions {
		steps[idx].Status = SceneStepRunning
		runningSteps := slices.Clone(steps)
		e.stateMu.Lock()
		state, ok := e.ruleStates[rule.ID]
		if !ok {
			state = &RuleRuntimeState{}
			e.ruleStates[rule.ID] = state
		}
		state.isRunning = true
		state.activeStep = idx
		state.steps = runningSteps
		e.stateMu.Unlock()

		var pulse []int
		if idx == 0 {
			pulse = evalMeta.pulseIndices
		}
		e.emitRuleStatus(RuleStatusEvent{
			RuleID:        rule.ID,
			Status:        "running",
			ConditionsMet: evalMeta.statefulMet,
			PulseIndices:  pulse,
			AllMet:        evalMeta.allMet,
			ActiveStep:    idx,
			Steps:         runningSteps,
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
		})

		actStart := time.Now()
		targetName := ""
		if action.Type == ActionTypeDeviceControl {
			targetName = FormatDeviceTargetName(action.Device, action.Target, action.TargetID)
		} else if action.Target != nil {
			targetName = action.Target.Name
		} else if action.Scene != nil {
			targetName = action.Scene.Name
		}
		actVal := action.Value
		if action.Type == ActionTypeDelay && action.DurationSec > 0 && actVal == nil {
			actVal = action.DurationSec
		}
		var valueLabel string
		if e.valueLabelResolver != nil && action.Target != nil && action.Target.Config != "" {
			valueLabel = e.valueLabelResolver(action.Target.Config, actVal)
		}

		handler, err := e.actions.Get(action.Type)
		if err != nil {
			actionErr = err
			actionErrCode = "handler_not_found"
			steps[idx].Status = SceneStepFailed
			steps[idx].ErrorCode = actionErrCode
			steps[idx].ErrorMessage = err.Error()
			steps[idx].TargetName = targetName
			actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
				Type:         action.Type,
				TargetID:     action.TargetID,
				TargetName:   targetName,
				Value:        actVal,
				ValueLabel:   valueLabel,
				Status:       activitylog.StatusFailed,
				ErrorCode:    actionErrCode,
				ErrorMessage: err.Error(),
				DurationMs:   time.Since(actStart).Milliseconds(),
			})
			if !action.ContinueOnError {
				break
			}
			continue
		}

		if err := handler.Execute(e.ctx, action, execCtx); err != nil {
			actionErr = err
			actionErrCode = activitylog.ClassifyErrorCode(err)
			steps[idx].Status = SceneStepFailed
			steps[idx].ErrorCode = actionErrCode
			steps[idx].ErrorMessage = err.Error()
			steps[idx].TargetName = targetName
			actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
				Type:         action.Type,
				TargetID:     action.TargetID,
				TargetName:   targetName,
				Value:        actVal,
				ValueLabel:   valueLabel,
				Status:       activitylog.StatusFailed,
				ErrorCode:    actionErrCode,
				ErrorMessage: err.Error(),
				DurationMs:   time.Since(actStart).Milliseconds(),
			})
			if !action.ContinueOnError {
				break
			}
		} else {
			steps[idx].Status = SceneStepSuccess
			actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
				Type:       action.Type,
				TargetID:   action.TargetID,
				TargetName: targetName,
				Value:      actVal,
				ValueLabel: valueLabel,
				Status:     activitylog.StatusSuccess,
				DurationMs: time.Since(actStart).Milliseconds(),
			})
		}
	}

	e.stateMu.Lock()
	if state, ok := e.ruleStates[rule.ID]; ok {
		state.isRunning = false
		state.activeStep = 0
		state.steps = nil
	}
	e.stateMu.Unlock()

	finalStatus := "success"
	if actionErr != nil {
		finalStatus = "failed"
	}
	var finalPulse []int
	if len(rule.Actions) == 0 {
		finalPulse = evalMeta.pulseIndices
	}
	e.emitRuleStatus(RuleStatusEvent{
		RuleID:        rule.ID,
		Status:        finalStatus,
		ConditionsMet: evalMeta.statefulMet,
		PulseIndices:  finalPulse,
		AllMet:        evalMeta.allMet,
		Steps:         slices.Clone(steps),
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})

	// Record Execution Log
	status := "fired"
	reason := ""
	if actionErr != nil {
		status = "error"
		reason = actionErrCode
	}

	e.logs.Add(ExecutionLog{
		ID:          newUUID(),
		RuleID:      rule.ID,
		RuleName:    rule.Name,
		Status:      status,
		Reason:      reason,
		Depth:       ev.Depth,
		DurationMs:  time.Since(start).Milliseconds(),
		TriggeredAt: time.Now().UTC().Format(time.RFC3339),
	})

	if e.activityRecorder != nil {
		actStatus := activitylog.StatusSuccess
		var errCode *string
		var errMsg *string
		if actionErr != nil {
			actStatus = activitylog.StatusFailed
			c := actionErrCode
			errCode = &c
			m := actionErr.Error()
			errMsg = &m
		}
		_ = e.activityRecorder.Record(e.ctx, &activitylog.ActivityLog{
			SourceType: activitylog.SourceTypeAutomationRule,
			SourceID:   &rule.ID,
			SourceName: rule.Name,
			ActionType: activitylog.ActionTypeRuleFire,
			TargetType: activitylog.TargetTypeRule,
			TargetID:   &rule.ID,
			TargetName: &rule.Name,
			Details: &activitylog.ActivityDetails{
				Conditions: conditionsSnap,
				Actions:    actionsSnap,
			},
			Status:       actStatus,
			ErrorCode:    errCode,
			ErrorMessage: errMsg,
			DurationMs:   time.Since(start).Milliseconds(),
			CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		})
	}

	// Auto-disable if a once schedule condition fired and the rule has no remaining triggers
	if ruleHasOnceInIndices(rule, ev.ScheduleIndices) {
		states := e.exportRuleScheduleStates(rule.ID)
		if shouldAutoDisableRuleAfterOnce(rule, states) && e.onDisableRule != nil {
			go e.onDisableRule(rule.ID)
		}
	}
}
