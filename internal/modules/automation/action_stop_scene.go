package automation

import (
	"context"
	"fmt"
)

type StopSceneActionHandler struct {
	runner *SceneRunner
}

func NewStopSceneActionHandler(runner *SceneRunner) *StopSceneActionHandler {
	return &StopSceneActionHandler{runner: runner}
}

func (h *StopSceneActionHandler) Type() string {
	return ActionTypeStopScene
}

func (h *StopSceneActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	if h.runner == nil {
		return fmt.Errorf("scene runner not initialized")
	}
	if action.TargetID == "" {
		return ErrActionTargetRequired
	}
	return h.runner.StopScene(ctx, action.TargetID)
}
