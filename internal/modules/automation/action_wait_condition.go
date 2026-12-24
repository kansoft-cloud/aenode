package automation

import (
	"context"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type WaitForConditionActionHandler struct {
	reader StateReader
	bus    *eventbus.Bus
}

func NewWaitForConditionActionHandler(reader StateReader, bus *eventbus.Bus) *WaitForConditionActionHandler {
	return &WaitForConditionActionHandler{
		reader: reader,
		bus:    bus,
	}
}

func (h *WaitForConditionActionHandler) Type() string {
	return ActionTypeWaitForCondition
}

func (h *WaitForConditionActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	// 1. Fast-path check: if conditions already met, pass immediately without countdown
	if areConditionsMet(action.Conditions, action.ConditionLogic, h.reader) {
		return nil
	}

	remaining := 60 * time.Second
	if d := action.DelayDuration(); d > 0 {
		remaining = d
	}
	if override, ok := getStepRemainingOverride(ctx); ok && override < remaining {
		remaining = override
	}

	ctrl, _ := ctx.Value(pauseControllerKey).(*PauseController)
	remCb := getRemainingSecCallback(ctx)
	lastReportedSec := 0
	reportRemaining := func(sec int) {
		if ctrl != nil {
			ctrl.SetRemainingSec(sec)
		}
		if remCb != nil {
			remCb(sec)
		}
	}
	if ctrl != nil || remCb != nil {
		if sec := remainingSecForWS(remaining); sec > 0 {
			lastReportedSec = sec
			reportRemaining(sec)
		}
	}

	// 2. Prepare eventbus subscription for fast reactive condition matching
	stateCh := make(chan struct{}, 16)
	targetIDs := make(map[string]struct{}, len(action.Conditions))
	for _, cond := range action.Conditions {
		if cond.TargetID != "" {
			targetIDs[cond.TargetID] = struct{}{}
		}
	}

	if h.bus != nil {
		sub := h.bus.Subscribe("iopoint.state", func(event eventbus.Event) {
			if len(targetIDs) > 0 {
				if payloadMap, ok := event.Payload.(map[string]any); ok {
					if pointID, ok := payloadMap["point_id"].(string); ok {
						if _, match := targetIDs[pointID]; !match {
							return
						}
					}
				}
			}
			select {
			case stateCh <- struct{}{}:
			default:
			}
		})
		defer sub.Unsubscribe()
	}

	var deadline time.Time
	for remaining > 0 {
		if ctrl != nil {
			if err := ctrl.WaitIfPaused(ctx); err != nil {
				return err
			}
			if areConditionsMet(action.Conditions, action.ConditionLogic, h.reader) {
				return nil
			}
		}

		if deadline.IsZero() {
			deadline = time.Now().Add(remaining)
		}
		remaining = time.Until(deadline)
		if remaining <= 0 {
			break
		}

		step := remaining
		if (ctrl != nil || remCb != nil) && step > time.Second {
			step = time.Second
		}

		timer := time.NewTimer(step)
		var pauseCh <-chan struct{}
		if ctrl != nil {
			pauseCh = ctrl.PauseNotify()
		}

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-stateCh:
			timer.Stop()
			if ctrl != nil && ctrl.IsPaused() {
				continue
			}
			if areConditionsMet(action.Conditions, action.ConditionLogic, h.reader) {
				return nil
			}
		case <-pauseCh:
			timer.Stop()
			remaining = time.Until(deadline)
			deadline = time.Time{}
			if remaining < 0 {
				remaining = 0
			}
			if (ctrl != nil || remCb != nil) && remaining > 0 {
				if sec := remainingSecForWS(remaining); sec != lastReportedSec {
					lastReportedSec = sec
					reportRemaining(sec)
				}
			}
		case <-timer.C:
			remaining = time.Until(deadline)
			if (ctrl != nil || remCb != nil) && remaining > 0 {
				if sec := remainingSecForWS(remaining); sec > 0 && sec != lastReportedSec {
					lastReportedSec = sec
					reportRemaining(sec)
				}
			}
			if areConditionsMet(action.Conditions, action.ConditionLogic, h.reader) {
				return nil
			}
		}
	}

	// Timeout reached without condition satisfied
	if strings.EqualFold(strings.TrimSpace(action.TimeoutAction), WaitTimeoutContinue) || action.ContinueOnError {
		return nil
	}
	return ErrWaitConditionTimeout
}

func areConditionsMet(conditions []Condition, logic string, reader StateReader) bool {
	if len(conditions) == 0 {
		return true
	}
	isOr := strings.ToLower(strings.TrimSpace(logic)) == "or"
	for _, cond := range conditions {
		met := EvaluateCondition(cond, reader)
		if isOr && met {
			return true
		}
		if !isOr && !met {
			return false
		}
	}
	return !isOr
}
