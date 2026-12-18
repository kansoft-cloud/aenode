package automation

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type ExecutionContext struct {
	RuleID      string
	TraceID     string
	Depth       int
	TriggeredAt time.Time
}

type ActionHandler interface {
	Type() string
	Execute(ctx context.Context, action Action, execCtx ExecutionContext) error
}

type ActionRegistry struct {
	mu       sync.RWMutex
	handlers map[string]ActionHandler
}

func NewActionRegistry() *ActionRegistry {
	return &ActionRegistry{
		handlers: make(map[string]ActionHandler),
	}
}

func (r *ActionRegistry) Register(h ActionHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[h.Type()] = h
}

func (r *ActionRegistry) Get(actionType string) (ActionHandler, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.handlers[actionType]
	if !ok {
		return nil, fmt.Errorf("no action handler registered for type %q", actionType)
	}
	return h, nil
}
