package automation

import (
	"context"
	"fmt"
)

type RunSceneActionHandler struct {
	repo   SceneRepository
	runner *SceneRunner
}

func NewRunSceneActionHandler(repo SceneRepository, runner *SceneRunner) *RunSceneActionHandler {
	return &RunSceneActionHandler{
		repo:   repo,
		runner: runner,
	}
}

func (h *RunSceneActionHandler) Type() string {
	return ActionTypeRunScene
}

func (h *RunSceneActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	if h.runner == nil || h.repo == nil {
		return fmt.Errorf("scene runner or repo not initialized")
	}

	scene, err := h.repo.GetByID(ctx, action.TargetID)
	if err != nil {
		return fmt.Errorf("resolve scene %s: %w", action.TargetID, err)
	}

	go func() {
		_ = h.runner.TriggerScene(context.Background(), scene, 0, execCtx)
	}()
	return nil
}
