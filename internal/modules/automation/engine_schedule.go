package automation

import (
	"strconv"
	"strings"
	"time"
)

func parseScheduleStatesMap(raw map[string]string) map[int]time.Time {
	out := make(map[int]time.Time)
	for k, v := range raw {
		idx, err := strconv.Atoi(k)
		if err != nil || idx < 0 {
			continue
		}
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			out[idx] = t
		}
	}
	return out
}

func exportScheduleStatesMap(m map[int]time.Time) map[string]string {
	out := make(map[string]string, len(m))
	for idx, t := range m {
		if !t.IsZero() {
			out[strconv.Itoa(idx)] = t.UTC().Format(time.RFC3339)
		}
	}
	return out
}

func (e *Engine) GetScheduleLastFired(ruleID string, idx int) time.Time {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	st, ok := e.ruleStates[ruleID]
	if !ok || st.scheduleLastFired == nil {
		return time.Time{}
	}
	return st.scheduleLastFired[idx]
}

func (e *Engine) ResetScheduleState(ruleID string, states map[string]string) {
	if ruleID == "" {
		return
	}
	e.stateMu.Lock()
	st, ok := e.ruleStates[ruleID]
	if !ok {
		st = &RuleRuntimeState{}
		e.ruleStates[ruleID] = st
	}
	st.scheduleLastFired = parseScheduleStatesMap(states)
	e.stateMu.Unlock()

	if e.scheduler != nil {
		e.scheduler.ResetRule(ruleID)
	}
}

func (e *Engine) ClearRuleState(ruleID string) {
	if ruleID == "" {
		return
	}
	e.stateMu.Lock()
	delete(e.ruleStates, ruleID)
	e.stateMu.Unlock()

	if e.scheduler != nil {
		e.scheduler.ResetRule(ruleID)
	}
}

func (e *Engine) recordScheduleFired(ruleID string, indices []int, firedAt time.Time) map[string]string {
	if len(indices) == 0 {
		return nil
	}
	e.stateMu.Lock()
	st, ok := e.ruleStates[ruleID]
	if !ok {
		st = &RuleRuntimeState{}
		e.ruleStates[ruleID] = st
	}
	if st.scheduleLastFired == nil {
		st.scheduleLastFired = make(map[int]time.Time)
	}
	for _, idx := range indices {
		st.scheduleLastFired[idx] = firedAt
	}
	exported := exportScheduleStatesMap(st.scheduleLastFired)
	e.stateMu.Unlock()
	return exported
}

func (e *Engine) exportRuleScheduleStates(ruleID string) map[string]string {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	st, ok := e.ruleStates[ruleID]
	if !ok || st.scheduleLastFired == nil {
		return map[string]string{}
	}
	return exportScheduleStatesMap(st.scheduleLastFired)
}

func shouldAutoDisableRuleAfterOnce(rule *Rule, states map[string]string) bool {
	if rule == nil || len(rule.Conditions) == 0 {
		return false
	}
	logic := strings.ToLower(strings.TrimSpace(rule.ConditionLogic))
	if logic == "" {
		logic = ConditionLogicAnd
	}

	if logic == ConditionLogicAnd {
		for idx, cond := range rule.Conditions {
			if cond.Type != ConditionTypeSchedule {
				continue
			}
			spec, err := getConditionScheduleSpec(cond)
			if err == nil && strings.ToLower(strings.TrimSpace(spec.Mode)) == ScheduleModeOnce {
				if states[strconv.Itoa(idx)] != "" {
					return true
				}
			}
		}
		return false
	}

	// ConditionLogicOr: only disable the rule when every condition is a once schedule and all have fired/passed.
	for idx, cond := range rule.Conditions {
		if cond.Type != ConditionTypeSchedule {
			return false
		}
		spec, err := getConditionScheduleSpec(cond)
		if err != nil || strings.ToLower(strings.TrimSpace(spec.Mode)) != ScheduleModeOnce {
			return false
		}
		if states[strconv.Itoa(idx)] == "" {
			return false
		}
	}
	return true
}

func ruleHasOnceInIndices(rule *Rule, indices []int) bool {
	if rule == nil {
		return false
	}
	for _, idx := range indices {
		if idx < 0 || idx >= len(rule.Conditions) {
			continue
		}
		cond := rule.Conditions[idx]
		if cond.Type != ConditionTypeSchedule {
			continue
		}
		if spec, err := getConditionScheduleSpec(cond); err == nil && strings.ToLower(strings.TrimSpace(spec.Mode)) == ScheduleModeOnce {
			return true
		}
	}
	return false
}

func (e *Engine) handleMissedOnce(rule *Rule, idx int, now time.Time, reason string) {
	if rule == nil {
		return
	}
	states := e.recordScheduleFired(rule.ID, []int{idx}, now)
	if e.onSaveScheduleState != nil {
		go e.onSaveScheduleState(rule.ID, states)
	}
	e.logs.Add(ExecutionLog{
		ID:          newUUID(),
		RuleID:      rule.ID,
		RuleName:    rule.Name,
		Status:      "skipped",
		Reason:      reason,
		Depth:       0,
		DurationMs:  0,
		TriggeredAt: now.UTC().Format(time.RFC3339),
	})
	if shouldAutoDisableRuleAfterOnce(rule, states) && e.onDisableRule != nil {
		go e.onDisableRule(rule.ID)
	}
}

func (e *Engine) ReconcileSchedulesOnBoot(now time.Time) (map[string]map[string]string, []string) {
	if now.Year() < 2024 {
		return nil, nil
	}
	snap := e.snapshot.Load()
	if snap == nil {
		return nil, nil
	}

	updatedStates := make(map[string]map[string]string)
	var toDisable []string

	for _, rule := range snap.GetScheduleRules() {
		if rule == nil || !rule.IsEnabled {
			continue
		}

		e.stateMu.Lock()
		st, ok := e.ruleStates[rule.ID]
		if !ok {
			st = &RuleRuntimeState{
				scheduleLastFired: parseScheduleStatesMap(rule.ScheduleStates),
			}
			e.ruleStates[rule.ID] = st
		} else if st.scheduleLastFired == nil {
			st.scheduleLastFired = make(map[int]time.Time)
		}

		changed := false
		for idx, cond := range rule.Conditions {
			if cond.Type != ConditionTypeSchedule {
				continue
			}
			spec, err := getConditionScheduleSpec(cond)
			if err != nil {
				continue
			}
			mode := strings.ToLower(strings.TrimSpace(spec.Mode))
			lastFired := st.scheduleLastFired[idx]

			switch mode {
			case ScheduleModeOnce:
				if lastFired.IsZero() && strings.TrimSpace(spec.At) != "" {
					if atTime, err := time.Parse(time.RFC3339, spec.At); err == nil && atTime.Before(now) {
						st.scheduleLastFired[idx] = now
						changed = true
						e.logs.Add(ExecutionLog{
							ID:          newUUID(),
							RuleID:      rule.ID,
							RuleName:    rule.Name,
							Status:      "skipped",
							Reason:      "missed_schedule_on_boot",
							Depth:       0,
							DurationMs:  0,
							TriggeredAt: now.UTC().Format(time.RFC3339),
						})
					}
				}
			case ScheduleModeInterval:
				if spec.IntervalSec > 0 && (lastFired.IsZero() || now.Sub(lastFired) >= time.Duration(spec.IntervalSec)*time.Second) {
					st.scheduleLastFired[idx] = now
					changed = true
				}
			}
		}

		var exported map[string]string
		if changed {
			exported = exportScheduleStatesMap(st.scheduleLastFired)
		}
		e.stateMu.Unlock()

		if changed {
			updatedStates[rule.ID] = exported
			if shouldAutoDisableRuleAfterOnce(rule, exported) {
				toDisable = append(toDisable, rule.ID)
			}
		}
	}

	return updatedStates, toDisable
}
