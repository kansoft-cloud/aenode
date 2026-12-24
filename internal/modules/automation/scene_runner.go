package automation

import (
	"context"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type activeScene struct {
	cancel      context.CancelFunc
	stepCancel  context.CancelFunc
	stepSkipped bool
	ctrl        *PauseController
	scene       *Scene
	runState    *SceneRunState
}

type SceneRunner struct {
	repo             SceneRepository
	actions          *ActionRegistry
	bus              *eventbus.Bus
	mu               sync.Mutex
	active           map[string]*activeScene
	lastRuns         map[string]*SceneRunState
	maxDepth           int
	activityRecorder   ActivityRecorder
	startupGate        *StartupGate
	valueLabelResolver func(configStr string, val any) string
}

func NewSceneRunner(repo SceneRepository, actions *ActionRegistry, bus *eventbus.Bus, maxDepth int) *SceneRunner {
	if maxDepth <= 0 {
		maxDepth = 5
	}
	return &SceneRunner{
		repo:     repo,
		actions:  actions,
		bus:      bus,
		active:   make(map[string]*activeScene),
		lastRuns: make(map[string]*SceneRunState),
		maxDepth: maxDepth,
	}
}

func (r *SceneRunner) SetActivityRecorder(ar ActivityRecorder) {
	r.activityRecorder = ar
}

func (r *SceneRunner) SetStartupGate(g *StartupGate) {
	r.startupGate = g
}

func (r *SceneRunner) SetValueLabelResolver(fn func(configStr string, val any) string) {
	r.valueLabelResolver = fn
}

func (r *SceneRunner) IsRunning(sceneID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, running := r.active[sceneID]
	return running
}

func (r *SceneRunner) IsPaused(sceneID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if sc, ok := r.active[sceneID]; ok {
		return sc.ctrl.IsPaused()
	}
	return false
}

func (r *SceneRunner) GetExecutionProgress(sceneID string) (bool, bool, int, *int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sc, ok := r.active[sceneID]
	if !ok {
		return false, false, 0, nil
	}
	rem := sc.ctrl.GetRemainingSec()
	var remPtr *int
	if rem > 0 {
		remPtr = &rem
	}
	step, _ := sc.ctrl.GetStep()
	return true, sc.ctrl.IsPaused(), step, remPtr
}

func cloneRunState(src *SceneRunState) *SceneRunState {
	if src == nil {
		return nil
	}
	cp := *src
	if src.RemainingSec != nil {
		v := *src.RemainingSec
		cp.RemainingSec = &v
	}
	if src.Error != nil {
		v := *src.Error
		cp.Error = &v
	}
	if src.Steps != nil {
		cp.Steps = make([]SceneStepState, len(src.Steps))
		copy(cp.Steps, src.Steps)
	}
	return &cp
}

func (r *SceneRunner) GetRunState(sceneID string) *SceneRunState {
	r.mu.Lock()
	defer r.mu.Unlock()
	if sc, ok := r.active[sceneID]; ok && sc.runState != nil {
		rem := sc.ctrl.GetRemainingSec()
		cp := cloneRunState(sc.runState)
		if rem > 0 {
			cp.RemainingSec = &rem
		} else {
			cp.RemainingSec = nil
		}
		return cp
	}
	return cloneRunState(r.lastRuns[sceneID])
}

func (r *SceneRunner) ClearLastRun(sceneID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.lastRuns, sceneID)
}

func (r *SceneRunner) ResetLastRun(sceneID string) {
	r.mu.Lock()
	delete(r.lastRuns, sceneID)
	r.mu.Unlock()
	r.emitEvent("scene.status", SceneStatusEvent{
		SceneID:   sceneID,
		Status:    "reset",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

func (r *SceneRunner) PauseScene(ctx context.Context, sceneID string) error {
	r.mu.Lock()
	sc, running := r.active[sceneID]
	r.mu.Unlock()

	if !running {
		return ErrSceneNotRunning
	}

	if sc.ctrl.Pause() {
		rem := sc.ctrl.GetRemainingSec()
		var remPtr *int
		if rem > 0 {
			remPtr = &rem
		}
		currStep, totalSteps := sc.ctrl.GetStep()
		r.mu.Lock()
		var cpSteps []SceneStepState
		var startedAt string
		if sc.runState != nil {
			sc.runState.Status = "paused"
			sc.runState.RemainingSec = remPtr
			if currStep >= 0 && currStep < len(sc.runState.Steps) {
				sc.runState.Steps[currStep].Status = SceneStepPaused
			}
			cpSteps = make([]SceneStepState, len(sc.runState.Steps))
			copy(cpSteps, sc.runState.Steps)
			startedAt = sc.runState.StartedAt
		}
		r.mu.Unlock()
		r.emitEvent("scene.status", SceneStatusEvent{
			SceneID:      sceneID,
			SceneName:    sc.scene.Name,
			Status:       "paused",
			CurrentStep:  currStep,
			TotalSteps:   totalSteps,
			RemainingSec: remPtr,
			Steps:        cpSteps,
			StartedAt:    startedAt,
			Timestamp:    time.Now().UTC().Format(time.RFC3339),
		})
		pausedAt := time.Now().UTC().Format(time.RFC3339)
		_ = r.repo.SetRuntimeState(context.Background(), sceneID, SceneRuntimeState{
			IsPaused:     true,
			RemainingSec: remPtr,
			PausedAt:     &pausedAt,
		})
	}
	return nil
}

func (r *SceneRunner) ResumeScene(ctx context.Context, sceneID string) error {
	r.mu.Lock()
	sc, running := r.active[sceneID]
	r.mu.Unlock()

	if !running {
		return ErrSceneNotRunning
	}

	if sc.ctrl.Resume() {
		rem := sc.ctrl.GetRemainingSec()
		var remPtr *int
		if rem > 0 {
			remPtr = &rem
		}
		currStep, totalSteps := sc.ctrl.GetStep()
		r.mu.Lock()
		var cpSteps []SceneStepState
		var startedAt string
		if sc.runState != nil {
			sc.runState.Status = "running"
			sc.runState.RemainingSec = remPtr
			if currStep >= 0 && currStep < len(sc.runState.Steps) {
				sc.runState.Steps[currStep].Status = SceneStepRunning
			}
			cpSteps = make([]SceneStepState, len(sc.runState.Steps))
			copy(cpSteps, sc.runState.Steps)
			startedAt = sc.runState.StartedAt
		}
		r.mu.Unlock()
		r.emitEvent("scene.status", SceneStatusEvent{
			SceneID:      sceneID,
			SceneName:    sc.scene.Name,
			Status:       "resumed",
			CurrentStep:  currStep,
			TotalSteps:   totalSteps,
			RemainingSec: remPtr,
			Steps:        cpSteps,
			StartedAt:    startedAt,
			Timestamp:    time.Now().UTC().Format(time.RFC3339),
		})
		_ = r.repo.SetRuntimeState(context.Background(), sceneID, SceneRuntimeState{})
	}
	return nil
}

func (r *SceneRunner) StopScene(ctx context.Context, sceneID string) error {
	r.mu.Lock()
	sc, running := r.active[sceneID]
	r.mu.Unlock()

	if !running {
		return nil
	}

	sc.cancel()
	_ = r.repo.SetRunningState(ctx, sceneID, false, 0, nil)
	return nil
}

func (r *SceneRunner) SkipStep(_ context.Context, sceneID string) error {
	r.mu.Lock()
	sc, running := r.active[sceneID]
	if !running {
		r.mu.Unlock()
		return ErrSceneNotRunning
	}
	sc.stepSkipped = true
	cancel := sc.stepCancel
	wasPaused := false
	if sc.ctrl.IsPaused() {
		wasPaused = sc.ctrl.Resume()
		if sc.runState != nil {
			sc.runState.Status = "running"
		}
	}
	r.mu.Unlock()

	if wasPaused {
		_ = r.repo.SetRuntimeState(context.Background(), sceneID, SceneRuntimeState{})
	}
	if cancel != nil {
		cancel()
	}
	return nil
}

func (r *SceneRunner) ResumeRunningScenes(ctx context.Context) error {
	runningScenes, err := r.repo.ListRunningScenes(ctx)
	if err != nil {
		return err
	}

	for _, sc := range runningScenes {
		if sc.CurrentStep < 0 || sc.CurrentStep >= len(sc.Actions) {
			_ = r.repo.SetRunningState(ctx, sc.ID, false, 0, nil)
			continue
		}
		if sc.IsPaused {
			readyCh := make(chan struct{})
			go func(scene *Scene, ready chan struct{}) {
				_ = r.triggerSceneWithOptions(context.Background(), scene, scene.CurrentStep, ExecutionContext{
					AutomationID: "reboot-restore-paused",
					TriggeredAt:  time.Now(),
				}, sceneTriggerOptions{
					startPaused:         true,
					initialRemainingSec: scene.RemainingSec,
					preservedStartedAt:  scene.StartedAt,
					onRegistered:        func() { close(ready) },
				})
			}(sc, readyCh)
			select {
			case <-readyCh:
			case <-ctx.Done():
				return ctx.Err()
			}
			continue
		}
		if sc.ResumeOnReboot {
			go func(scene *Scene) {
				delay := time.Duration(scene.ResumeDelaySec) * time.Second
				if delay <= 0 {
					delay = 60 * time.Second
				}
				skipInitialDelay := false
				if r.startupGate != nil && r.startupGate.IsActive() {
					ctrls := r.startupGate.CollectSceneControllers(ctx, scene)
					if len(r.startupGate.MissingControllers(ctrls)) > 0 {
						// Enter TriggerScene right away so UI displays checking_controllers immediately.
						skipInitialDelay = true
					}
				}
				if !skipInitialDelay {
					select {
					case <-time.After(delay):
					case <-ctx.Done():
						return
					}
				}
				_ = r.TriggerScene(context.Background(), scene, scene.CurrentStep, ExecutionContext{
					AutomationID: "reboot-resume",
					TriggeredAt:  time.Now(),
				})
			}(sc)
		} else {
			_ = r.repo.SetRunningState(ctx, sc.ID, false, 0, nil)
		}
	}
	return nil
}

func (r *SceneRunner) emitEvent(topic string, payload any) {
	if r.bus != nil {
		r.bus.Publish(topic, payload)
	}
}

func sceneActionTargetName(act Action) string {
	if act.Type == ActionTypeDeviceControl {
		return FormatDeviceTargetName(act.Device, act.Target, act.TargetID)
	}
	if act.Target != nil && act.Target.Name != "" {
		return act.Target.Name
	}
	if act.Scene != nil && act.Scene.Name != "" {
		return act.Scene.Name
	}
	return act.TargetID
}

func classifySceneStepError(err error) string {
	return activitylog.ClassifyErrorCode(err)
}
