package automation

import (
	"context"
	"sync"
	"time"
)

type contextKey string

const (
	pauseControllerKey       contextKey = "pause_controller"
	stepRemainingOverrideKey contextKey = "step_remaining_override"
)

func withStepRemainingOverride(ctx context.Context, d time.Duration) context.Context {
	return context.WithValue(ctx, stepRemainingOverrideKey, d)
}

func getStepRemainingOverride(ctx context.Context) (time.Duration, bool) {
	d, ok := ctx.Value(stepRemainingOverrideKey).(time.Duration)
	return d, ok && d > 0
}

type PauseController struct {
	mu           sync.Mutex
	isPaused     bool
	resumeCh     chan struct{}
	pauseCh      chan struct{}
	currentStep  int
	totalSteps   int
	remainingSec int
	pausedAt     time.Time
	pausedTotal  time.Duration
	onTick       func(step int, remaining int)
}

func NewPauseController() *PauseController {
	return &PauseController{
		pauseCh: make(chan struct{}),
	}
}

func (c *PauseController) Pause() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.isPaused {
		return false
	}
	c.isPaused = true
	c.pausedAt = time.Now()
	c.resumeCh = make(chan struct{})
	if c.pauseCh != nil {
		close(c.pauseCh)
	}
	return true
}

func (c *PauseController) Resume() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.isPaused {
		return false
	}
	c.isPaused = false
	if !c.pausedAt.IsZero() {
		c.pausedTotal += time.Since(c.pausedAt)
		c.pausedAt = time.Time{}
	}
	c.pauseCh = make(chan struct{})
	if c.resumeCh != nil {
		close(c.resumeCh)
		c.resumeCh = nil
	}
	return true
}

func (c *PauseController) PauseNotify() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pauseCh == nil {
		c.pauseCh = make(chan struct{})
		if c.isPaused {
			close(c.pauseCh)
		}
	}
	return c.pauseCh
}

func (c *PauseController) IsPaused() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.isPaused
}

func (c *PauseController) WaitIfPaused(ctx context.Context) error {
	c.mu.Lock()
	for c.isPaused {
		ch := c.resumeCh
		c.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ch:
		}

		c.mu.Lock()
	}
	c.mu.Unlock()
	return nil
}

func (c *PauseController) SetRemainingSec(sec int) {
	c.mu.Lock()
	c.remainingSec = sec
	onTick := c.onTick
	step := c.currentStep
	c.mu.Unlock()

	if onTick != nil {
		onTick(step, sec)
	}
}

func (c *PauseController) GetRemainingSec() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.remainingSec
}

func (c *PauseController) PausedDuration() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	total := c.pausedTotal
	if c.isPaused && !c.pausedAt.IsZero() {
		total += time.Since(c.pausedAt)
	}
	return total
}

func (c *PauseController) SetStep(step int, total int, remSec ...int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.currentStep = step
	c.totalSteps = total
	if len(remSec) > 0 {
		c.remainingSec = remSec[0]
	} else {
		c.remainingSec = 0
	}
}

func (c *PauseController) GetStep() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.currentStep, c.totalSteps
}
