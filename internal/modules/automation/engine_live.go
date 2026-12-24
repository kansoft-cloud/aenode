package automation

import (
	"maps"
	"time"
)

func (e *Engine) EvaluateLiveState(auto *Automation) *AutomationLiveState {
	if auto == nil || !auto.IsEnabled {
		return nil
	}

	e.stateMu.Lock()
	st, ok := e.autoStates[auto.ID]
	if !ok || !st.isRunning {
		e.stateMu.Unlock()
		return &AutomationLiveState{
			Status:     "idle",
			TotalSteps: len(auto.Steps),
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		}
	}
	live := &AutomationLiveState{
		Status:          "running",
		ActiveStepID:    st.activeStepID,
		ActiveStepLabel: st.activeStepLabel,
		CompletedSteps:  st.completedSteps,
		TotalSteps:      st.totalSteps,
		RemainingSec:    st.remainingSec,
		StepStates:      maps.Clone(st.stepStates),
		Timestamp:       time.Now().UTC().Format(time.RFC3339),
	}
	e.stateMu.Unlock()
	return live
}

func (e *Engine) emitAutomationStatus(ev AutomationStatusEvent) {
	if e.bus == nil {
		return
	}
	e.bus.Publish("automation.status", ev)
}
