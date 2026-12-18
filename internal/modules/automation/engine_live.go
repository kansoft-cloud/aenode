package automation

import (
	"context"
	"slices"
	"time"
)

func isInstantaneousCondition(cond Condition) bool {
	return cond.Type == ConditionTypeSchedule || cond.Operator == OpChanged
}

func (e *Engine) computeStatefulMet(ctx context.Context, rule *Rule, now time.Time) ([]bool, bool) {
	if rule == nil || len(rule.Conditions) == 0 {
		return nil, false
	}

	logic := rule.ConditionLogic
	if logic == "" {
		logic = ConditionLogicAnd
	}

	met := make([]bool, len(rule.Conditions))
	allMet := logic == ConditionLogicAnd

	for idx, cond := range rule.Conditions {
		var cMet bool
		switch {
		case isInstantaneousCondition(cond):
			cMet = false
		case cond.Type == ConditionTypeTimeRange:
			cMet = EvaluateTimeRange(cond, now)
		case cond.Type == ConditionTypeDevice:
			pointID, disabled, err := ResolveConditionPoint(ctx, e.deviceResolver, cond)
			if !disabled && err == nil && pointID != "" && e.stateReader != nil {
				if val, ok := e.stateReader.Get(pointID); ok && val != nil {
					cMet = compareValues(val, cond.Operator, cond.Value)
				}
			}
		default: // ConditionTypeIOPoint
			if cond.TargetID != "" && e.stateReader != nil {
				if val, ok := e.stateReader.Get(cond.TargetID); ok && val != nil {
					cMet = compareValues(val, cond.Operator, cond.Value)
				}
			}
		}

		met[idx] = cMet
		if logic == ConditionLogicOr {
			if cMet {
				allMet = true
			}
		} else if !cMet {
			allMet = false
		}
	}

	return met, allMet
}

func (e *Engine) EvaluateLiveState(ctx context.Context, rule *Rule) *RuleLiveState {
	if rule == nil || !rule.IsEnabled {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	statefulMet, allMet := e.computeStatefulMet(ctx, rule, time.Now())

	e.stateMu.Lock()
	state, ok := e.ruleStates[rule.ID]
	if !ok {
		state = &RuleRuntimeState{}
		e.ruleStates[rule.ID] = state
	}
	state.lastStatefulMet = slices.Clone(statefulMet)
	isRunning := state.isRunning
	activeStep := state.activeStep
	steps := slices.Clone(state.steps)
	e.stateMu.Unlock()

	status := "idle"
	if isRunning {
		status = "running"
	}

	return &RuleLiveState{
		Status:        status,
		ConditionsMet: statefulMet,
		AllMet:        allMet,
		ActiveStep:    activeStep,
		Steps:         steps,
		SceneStates:   e.getActiveSceneStates(rule),
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	}
}

func (e *Engine) getActiveSceneStates(rule *Rule) map[string]string {
	if rule == nil || e.actions == nil {
		return nil
	}
	h, err := e.actions.Get(ActionTypeRunScene)
	if err != nil {
		return nil
	}
	rsh, ok := h.(*RunSceneActionHandler)
	if !ok || rsh.runner == nil {
		return nil
	}
	var out map[string]string
	for _, a := range rule.Actions {
		if a.Type != ActionTypeRunScene || a.TargetID == "" {
			continue
		}
		if rsh.runner.IsRunning(a.TargetID) {
			if out == nil {
				out = make(map[string]string)
			}
			if rsh.runner.IsPaused(a.TargetID) {
				out[a.TargetID] = "paused"
			} else {
				out[a.TargetID] = "running"
			}
		}
	}
	return out
}

func (e *Engine) emitRuleStatus(ev RuleStatusEvent) {
	if e.bus == nil {
		return
	}
	e.bus.Publish("rule.status", ev)
}

func (e *Engine) setStatefulMetState(ruleID string, statefulMet []bool) {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	state, ok := e.ruleStates[ruleID]
	if !ok {
		state = &RuleRuntimeState{}
		e.ruleStates[ruleID] = state
	}
	state.lastStatefulMet = slices.Clone(statefulMet)
}

func (e *Engine) recordAndEmitEvaluation(rule *Rule, statefulMet []bool, pulseIndices []int, allMet bool, cooldownBlocked bool) {
	if rule == nil {
		return
	}

	e.stateMu.Lock()
	state, ok := e.ruleStates[rule.ID]
	if !ok {
		state = &RuleRuntimeState{}
		e.ruleStates[rule.ID] = state
	}
	changed := !slices.Equal(state.lastStatefulMet, statefulMet)
	state.lastStatefulMet = slices.Clone(statefulMet)
	isRunning := state.isRunning
	activeStep := state.activeStep
	steps := slices.Clone(state.steps)
	e.stateMu.Unlock()

	if !changed && len(pulseIndices) == 0 && !cooldownBlocked {
		return
	}

	status := "idle"
	if cooldownBlocked {
		status = "cooldown"
	} else if isRunning {
		status = "running"
	}

	e.emitRuleStatus(RuleStatusEvent{
		RuleID:        rule.ID,
		Status:        status,
		ConditionsMet: statefulMet,
		PulseIndices:  pulseIndices,
		AllMet:        allMet,
		ActiveStep:    activeStep,
		Steps:         steps,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

func (e *Engine) RefreshTimeRangeStates(now time.Time) {
	snap := e.snapshot.Load()
	if snap == nil {
		return
	}
	for _, rule := range snap.GetTimeRangeRules() {
		if rule == nil || !rule.IsEnabled {
			continue
		}
		statefulMet, allMet := e.computeStatefulMet(e.ctx, rule, now)
		e.recordAndEmitEvaluation(rule, statefulMet, nil, allMet, false)
	}
}
