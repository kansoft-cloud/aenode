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

func (e *Engine) GetScheduleLastFired(automationID string, idx int) time.Time {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	st, ok := e.autoStates[automationID]
	if !ok || st.scheduleLastFired == nil {
		return time.Time{}
	}
	return st.scheduleLastFired[idx]
}

func (e *Engine) ResetScheduleState(automationID string, states map[string]string) {
	if automationID == "" {
		return
	}
	e.stateMu.Lock()
	st, ok := e.autoStates[automationID]
	if !ok {
		st = &AutomationRuntimeState{}
		e.autoStates[automationID] = st
	}
	st.scheduleLastFired = parseScheduleStatesMap(states)
	e.stateMu.Unlock()

	if e.scheduler != nil {
		e.scheduler.ResetAutomation(automationID)
	}
}

func (e *Engine) ClearAutomationState(automationID string) {
	if automationID == "" {
		return
	}
	e.stateMu.Lock()
	if st, ok := e.autoStates[automationID]; ok && st.runCancel != nil {
		st.runCancel()
	}
	delete(e.autoStates, automationID)
	e.stateMu.Unlock()

	if e.scheduler != nil {
		e.scheduler.ResetAutomation(automationID)
	}
}

func (e *Engine) recordScheduleFired(automationID string, indices []int, firedAt time.Time) map[string]string {
	if len(indices) == 0 {
		return nil
	}
	e.stateMu.Lock()
	st, ok := e.autoStates[automationID]
	if !ok {
		st = &AutomationRuntimeState{}
		e.autoStates[automationID] = st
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

func (e *Engine) exportAutomationScheduleStates(automationID string) map[string]string {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	st, ok := e.autoStates[automationID]
	if !ok || st.scheduleLastFired == nil {
		return map[string]string{}
	}
	return exportScheduleStatesMap(st.scheduleLastFired)
}

// shouldAutoDisableAutomationAfterOnce returns true only when every trigger is a once-like schedule
// and all of them have fired or passed.
func shouldAutoDisableAutomationAfterOnce(auto *Automation, states map[string]string) bool {
	if auto == nil || len(auto.Triggers) == 0 {
		return false
	}
	for idx, trig := range auto.Triggers {
		if trig.Type != TriggerTypeSchedule {
			return false
		}
		spec, err := getTriggerScheduleSpec(trig)
		if err != nil || !isOnceLikeSchedule(spec) {
			return false
		}
		if states[strconv.Itoa(idx)] == "" {
			return false
		}
	}
	return true
}

func automationHasOnceInIndices(auto *Automation, indices []int) bool {
	if auto == nil {
		return false
	}
	for _, idx := range indices {
		if idx < 0 || idx >= len(auto.Triggers) {
			continue
		}
		trig := auto.Triggers[idx]
		if trig.Type != TriggerTypeSchedule {
			continue
		}
		if spec, err := getTriggerScheduleSpec(trig); err == nil && isOnceLikeSchedule(spec) {
			return true
		}
	}
	return false
}

func (e *Engine) handleMissedOnce(auto *Automation, idx int, now time.Time, reason string) {
	if auto == nil {
		return
	}
	states := e.recordScheduleFired(auto.ID, []int{idx}, now)
	if e.onSaveScheduleState != nil {
		go e.onSaveScheduleState(auto.ID, states)
	}
	e.logs.Add(ExecutionLog{
		ID:             newUUID(),
		AutomationID:   auto.ID,
		AutomationName: auto.Name,
		Status:         "skipped",
		Reason:         reason,
		Depth:          0,
		DurationMs:     0,
		TriggeredAt:    now.UTC().Format(time.RFC3339),
	})
	if shouldAutoDisableAutomationAfterOnce(auto, states) && e.onDisableAutomation != nil {
		go e.onDisableAutomation(auto.ID)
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

	for _, auto := range snap.GetScheduleAutomations() {
		if auto == nil || !auto.IsEnabled {
			continue
		}

		e.stateMu.Lock()
		st, ok := e.autoStates[auto.ID]
		if !ok {
			st = &AutomationRuntimeState{
				scheduleLastFired: parseScheduleStatesMap(auto.ScheduleStates),
			}
			e.autoStates[auto.ID] = st
		} else if st.scheduleLastFired == nil {
			st.scheduleLastFired = make(map[int]time.Time)
		}

		changed := false
		for idx, trig := range auto.Triggers {
			if trig.Type != TriggerTypeSchedule {
				continue
			}
			spec, err := getTriggerScheduleSpec(trig)
			if err != nil {
				continue
			}
			mode := strings.ToLower(strings.TrimSpace(spec.Mode))
			lastFired := st.scheduleLastFired[idx]

			if isOnceLikeSchedule(spec) {
				if lastFired.IsZero() && strings.TrimSpace(spec.At) != "" {
					if atTime, err := time.Parse(time.RFC3339, spec.At); err == nil && atTime.Before(now) {
						st.scheduleLastFired[idx] = now
						changed = true
						e.logs.Add(ExecutionLog{
							ID:             newUUID(),
							AutomationID:   auto.ID,
							AutomationName: auto.Name,
							Status:         "skipped",
							Reason:         "missed_schedule_on_boot",
							Depth:          0,
							DurationMs:     0,
							TriggeredAt:    now.UTC().Format(time.RFC3339),
						})
					}
				}
			} else if mode == ScheduleModeInterval {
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
			updatedStates[auto.ID] = exported
			if shouldAutoDisableAutomationAfterOnce(auto, exported) {
				toDisable = append(toDisable, auto.ID)
			}
		}
	}

	return updatedStates, toDisable
}
