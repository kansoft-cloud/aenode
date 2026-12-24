package automation

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
)

type ActivityRecorder interface {
	Record(ctx context.Context, log *activitylog.ActivityLog) error
}

func (e *Engine) executeWorkflow(
	auto *Automation,
	ev TriggerEvent,
	triggeredIDs map[string]bool,
	start time.Time,
	runID string,
	runCtx context.Context,
	runCancel context.CancelFunc,
) {
	defer runCancel()

	execCtx := ExecutionContext{
		AutomationID: auto.ID,
		TraceID:      ev.TraceID,
		Depth:        ev.Depth + 1,
		TriggeredAt:  time.Now(),
	}

	stepStates := make(map[string]SceneStepState)
	var actionsSnap []activitylog.ActionSnapshot
	var firstErr error
	var firstErrCode string
	completedTopSteps := 0
	totalTopSteps := len(auto.Steps)

	var execSteps func(steps []FlowStep, isTopLevel bool) error
	execSteps = func(steps []FlowStep, isTopLevel bool) error {
		for _, step := range steps {
			if runCtx.Err() != nil {
				return runCtx.Err()
			}

			if strings.EqualFold(step.Type, StepTypeIf) {
				stepStates[step.ID] = SceneStepState{Status: SceneStepRunning}
				e.updateRunProgress(auto.ID, runID, step.ID, "IF", completedTopSteps, totalTopSteps, nil, stepStates)

				var matchedSteps []FlowStep
				matched := false
				for _, br := range step.Branches {
					if e.evaluateBranchConditions(runCtx, br, triggeredIDs) {
						matchedSteps = br.Steps
						matched = true
						break
					}
				}
				if !matched && len(step.ElseSteps) > 0 {
					matchedSteps = step.ElseSteps
					matched = true
				}

				var branchErr error
				if matched && len(matchedSteps) > 0 {
					branchErr = execSteps(matchedSteps, false)
				}

				if errors.Is(branchErr, context.Canceled) || runCtx.Err() != nil {
					stepStates[step.ID] = SceneStepState{Status: SceneStepStopped}
					return context.Canceled
				}
				if branchErr != nil {
					stepStates[step.ID] = SceneStepState{Status: SceneStepFailed}
					return branchErr
				}

				stepStates[step.ID] = SceneStepState{Status: SceneStepSuccess}
				if isTopLevel {
					completedTopSteps++
				}
				continue
			}

			act := step.ToAction()
			targetName := formatStepTargetName(act)
			var valueLabel string
			if e.valueLabelResolver != nil && act.Target != nil && act.Target.Config != "" {
				valueLabel = e.valueLabelResolver(act.Target.Config, act.Value)
			}
			actVal := act.Value
			if act.Type == ActionTypeDelay && act.DurationSec > 0 && actVal == nil {
				actVal = act.DurationSec
			}

			stepStates[step.ID] = SceneStepState{
				Status:     SceneStepRunning,
				TargetName: targetName,
			}
			e.updateRunProgress(auto.ID, runID, step.ID, targetName, completedTopSteps, totalTopSteps, nil, stepStates)

			actStart := time.Now()
			handler, err := e.actions.Get(act.Type)
			if err != nil {
				errCode := "handler_not_found"
				if firstErr == nil {
					firstErr = err
					firstErrCode = errCode
				}
				stepStates[step.ID] = SceneStepState{
					Status:       SceneStepFailed,
					ErrorCode:    errCode,
					ErrorMessage: err.Error(),
					TargetName:   targetName,
				}
				actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
					Type:         act.Type,
					TargetID:     act.TargetID,
					TargetName:   targetName,
					Value:        actVal,
					ValueLabel:   valueLabel,
					Status:       activitylog.StatusFailed,
					ErrorCode:    errCode,
					ErrorMessage: err.Error(),
					DurationMs:   time.Since(actStart).Milliseconds(),
				})
				if !act.ContinueOnError {
					return err
				}
				if isTopLevel {
					completedTopSteps++
				}
				continue
			}

			stepCtx := WithRemainingSecCallback(runCtx, func(sec int) {
				rem := sec
				e.updateRunProgress(auto.ID, runID, step.ID, targetName, completedTopSteps, totalTopSteps, &rem, stepStates)
			})

			err = handler.Execute(stepCtx, act, execCtx)
			if errors.Is(err, context.Canceled) || runCtx.Err() != nil {
				stepStates[step.ID] = SceneStepState{
					Status:     SceneStepStopped,
					TargetName: targetName,
				}
				return context.Canceled
			}
			if err != nil {
				errCode := activitylog.ClassifyErrorCode(err)
				if firstErr == nil {
					firstErr = err
					firstErrCode = errCode
				}
				stepStates[step.ID] = SceneStepState{
					Status:       SceneStepFailed,
					ErrorCode:    errCode,
					ErrorMessage: err.Error(),
					TargetName:   targetName,
				}
				actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
					Type:         act.Type,
					TargetID:     act.TargetID,
					TargetName:   targetName,
					Value:        actVal,
					ValueLabel:   valueLabel,
					Status:       activitylog.StatusFailed,
					ErrorCode:    errCode,
					ErrorMessage: err.Error(),
					DurationMs:   time.Since(actStart).Milliseconds(),
				})
				if !act.ContinueOnError {
					return err
				}
			} else {
				stepStates[step.ID] = SceneStepState{
					Status:     SceneStepSuccess,
					TargetName: targetName,
				}
				actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
					Type:       act.Type,
					TargetID:   act.TargetID,
					TargetName: targetName,
					Value:      actVal,
					ValueLabel: valueLabel,
					Status:     activitylog.StatusSuccess,
					DurationMs: time.Since(actStart).Milliseconds(),
				})
			}

			if isTopLevel {
				completedTopSteps++
			}
		}
		return nil
	}

	execErr := execSteps(auto.Steps, true)
	isStopped := errors.Is(execErr, context.Canceled) || runCtx.Err() != nil

	// Check if a newer run (via Restart mode) already replaced this runID.
	e.stateMu.Lock()
	st, ok := e.autoStates[auto.ID]
	if !ok || st.runID != runID {
		e.stateMu.Unlock()
		return
	}
	st.isRunning = false
	st.runCancel = nil
	st.activeStepID = ""
	st.activeStepLabel = ""
	st.remainingSec = nil
	st.completedSteps = completedTopSteps
	st.stepStates = maps.Clone(stepStates)
	e.stateMu.Unlock()

	finalStatus := "success"
	if isStopped {
		finalStatus = "stopped"
	} else if firstErr != nil {
		finalStatus = "failed"
	}

	e.emitAutomationStatus(AutomationStatusEvent{
		AutomationID:   auto.ID,
		Status:         finalStatus,
		CompletedSteps: completedTopSteps,
		TotalSteps:     totalTopSteps,
		StepStates:     maps.Clone(stepStates),
		Timestamp:      time.Now().UTC().Format(time.RFC3339),
	})

	logStatus := "fired"
	reason := ""
	if isStopped {
		logStatus = "skipped"
		reason = "stopped"
	} else if firstErr != nil {
		logStatus = "error"
		reason = firstErrCode
	}

	e.logs.Add(ExecutionLog{
		ID:             newUUID(),
		AutomationID:   auto.ID,
		AutomationName: auto.Name,
		Status:         logStatus,
		Reason:         reason,
		Depth:          ev.Depth,
		DurationMs:     time.Since(start).Milliseconds(),
		TriggeredAt:    time.Now().UTC().Format(time.RFC3339),
	})

	if e.activityRecorder != nil && !isStopped {
		actStatus := activitylog.StatusSuccess
		var errCode *string
		var errMsg *string
		if firstErr != nil {
			actStatus = activitylog.StatusFailed
			c := firstErrCode
			errCode = &c
			m := firstErr.Error()
			errMsg = &m
		}
		_ = e.activityRecorder.Record(e.ctx, &activitylog.ActivityLog{
			SourceType: activitylog.SourceTypeAutomationRule,
			SourceID:   &auto.ID,
			SourceName: auto.Name,
			ActionType: activitylog.ActionTypeRuleFire,
			TargetType: activitylog.TargetTypeRule,
			TargetID:   &auto.ID,
			TargetName: &auto.Name,
			Details: &activitylog.ActivityDetails{
				Actions: actionsSnap,
			},
			Status:       actStatus,
			ErrorCode:    errCode,
			ErrorMessage: errMsg,
			DurationMs:   time.Since(start).Milliseconds(),
			CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		})
	}

	if !isStopped && automationHasOnceInIndices(auto, ev.ScheduleIndices) {
		states := e.exportAutomationScheduleStates(auto.ID)
		if shouldAutoDisableAutomationAfterOnce(auto, states) && e.onDisableAutomation != nil {
			go e.onDisableAutomation(auto.ID)
		}
	}
}

func (e *Engine) updateRunProgress(
	automationID string,
	runID string,
	activeStepID string,
	activeStepLabel string,
	completed int,
	total int,
	remainingSec *int,
	stepStates map[string]SceneStepState,
) {
	e.stateMu.Lock()
	st, ok := e.autoStates[automationID]
	if !ok || st.runID != runID {
		e.stateMu.Unlock()
		return
	}
	st.activeStepID = activeStepID
	st.activeStepLabel = activeStepLabel
	st.completedSteps = completed
	st.totalSteps = total
	st.remainingSec = remainingSec
	st.stepStates = maps.Clone(stepStates)
	e.stateMu.Unlock()

	e.emitAutomationStatus(AutomationStatusEvent{
		AutomationID:    automationID,
		Status:          "running",
		ActiveStepID:    activeStepID,
		ActiveStepLabel: activeStepLabel,
		CompletedSteps:  completed,
		TotalSteps:      total,
		RemainingSec:    remainingSec,
		StepStates:      maps.Clone(stepStates),
		Timestamp:       time.Now().UTC().Format(time.RFC3339),
	})
}

func (e *Engine) evaluateBranchConditions(ctx context.Context, br FlowBranch, triggeredIDs map[string]bool) bool {
	if len(br.Conditions) == 0 {
		return false
	}
	logic := strings.ToLower(strings.TrimSpace(br.ConditionLogic))
	if logic == "" {
		logic = ConditionLogicAnd
	}

	allMet := logic == ConditionLogicAnd
	now := time.Now()
	for _, cond := range br.Conditions {
		var cMet bool
		switch strings.ToLower(strings.TrimSpace(cond.Type)) {
		case ConditionTypeTrigger:
			cMet = cond.TargetID != "" && triggeredIDs[cond.TargetID]
		case ConditionTypeTimeRange:
			cMet = EvaluateTimeRange(cond, now)
		case ConditionTypeDevice:
			pointID, disabled, err := ResolveConditionPoint(ctx, e.deviceResolver, cond)
			if !disabled && err == nil && pointID != "" && e.stateReader != nil {
				if val, ok := e.stateReader.Get(pointID); ok && val != nil {
					if strings.EqualFold(cond.Operator, OpChanged) {
						cMet = true
					} else {
						cMet = compareValues(val, cond.Operator, cond.Value)
					}
				}
			}
		default: // ConditionTypeIOPoint
			if cond.TargetID != "" && e.stateReader != nil {
				if val, ok := e.stateReader.Get(cond.TargetID); ok && val != nil {
					if strings.EqualFold(cond.Operator, OpChanged) {
						cMet = true
					} else {
						cMet = compareValues(val, cond.Operator, cond.Value)
					}
				}
			}
		}

		if logic == ConditionLogicOr {
			if cMet {
				return true
			}
		} else if !cMet {
			allMet = false
		}
	}
	return allMet
}

func formatStepTargetName(act Action) string {
	switch act.Type {
	case ActionTypeDeviceControl:
		return FormatDeviceTargetName(act.Device, act.Target, act.TargetID)
	case ActionTypeDelay:
		if act.DurationSec > 0 {
			return fmt.Sprintf("Delay %gs", act.DurationSec)
		}
		return "Delay"
	case ActionTypeWaitForCondition:
		return "Wait for condition"
	case ActionTypeRunScene, ActionTypeStopScene:
		if act.Scene != nil && act.Scene.Name != "" {
			return act.Scene.Name
		}
		return act.TargetID
	default:
		if act.Target != nil && act.Target.Name != "" {
			return act.Target.Name
		}
		return act.TargetID
	}
}
