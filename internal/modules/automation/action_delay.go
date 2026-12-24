package automation

import (
	"context"
	"time"
)

type DelayActionHandler struct{}

func NewDelayActionHandler() *DelayActionHandler {
	return &DelayActionHandler{}
}

func (h *DelayActionHandler) Type() string {
	return ActionTypeDelay
}

func remainingSecForWS(d time.Duration) int {
	if d < time.Second {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}

func (h *DelayActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	remaining := action.DelayDuration()
	if override, ok := getStepRemainingOverride(ctx); ok && override < remaining {
		remaining = override
	}
	if remaining <= 0 {
		return nil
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

	var deadline time.Time
	for remaining > 0 {
		if ctrl != nil {
			if err := ctrl.WaitIfPaused(ctx); err != nil {
				return err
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
		}
	}
	return nil
}
