package automation

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
)

type sceneTriggerOptions struct {
	startPaused         bool
	initialRemainingSec *int
	preservedStartedAt  *string
	onRegistered        func()
}

func (r *SceneRunner) TriggerScene(ctx context.Context, scene *Scene, startStep int, execCtx ExecutionContext) error {
	return r.triggerSceneWithOptions(ctx, scene, startStep, execCtx, sceneTriggerOptions{})
}

func (r *SceneRunner) triggerSceneWithOptions(ctx context.Context, scene *Scene, startStep int, execCtx ExecutionContext, opts sceneTriggerOptions) error {
	var regOnce sync.Once
	notifyRegistered := func() {
		if opts.onRegistered != nil {
			regOnce.Do(opts.onRegistered)
		}
	}
	defer notifyRegistered()

	startTime := time.Now()
	if scene == nil {
		return ErrSceneNotFound
	}

	if execCtx.Depth >= r.maxDepth {
		return fmt.Errorf("loop guard: max depth %d exceeded in scene %s", r.maxDepth, scene.ID)
	}

	ctrl := NewPauseController()
	totalSteps := len(scene.Actions)
	steps := make([]SceneStepState, totalSteps)
	for idx := range steps {
		status := SceneStepPending
		if idx < startStep {
			status = SceneStepSuccess
		}
		steps[idx] = SceneStepState{
			Step:   idx,
			Status: status,
		}
	}
	if opts.startPaused && startStep >= 0 && startStep < totalSteps {
		steps[startStep].Status = SceneStepPaused
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if opts.preservedStartedAt != nil && *opts.preservedStartedAt != "" {
		now = *opts.preservedStartedAt
		if parsed, err := time.Parse(time.RFC3339, now); err == nil {
			startTime = parsed
		}
	}

	var startRemSec *int
	if opts.initialRemainingSec != nil && *opts.initialRemainingSec > 0 {
		rem := *opts.initialRemainingSec
		startRemSec = &rem
		ctrl.SetStep(startStep, totalSteps, rem)
	} else if startStep < totalSteps && (scene.Actions[startStep].Type == ActionTypeDelay || scene.Actions[startStep].Type == ActionTypeWaitForCondition) && scene.Actions[startStep].DurationSec >= 1 {
		rem := int(math.Ceil(scene.Actions[startStep].DurationSec))
		startRemSec = &rem
		ctrl.SetStep(startStep, totalSteps, rem)
	} else {
		ctrl.SetStep(startStep, totalSteps)
	}

	initialStatus := "running"
	if opts.startPaused {
		ctrl.Pause()
		initialStatus = "paused"
	}

	runState := &SceneRunState{
		Status:       initialStatus,
		CurrentStep:  startStep,
		TotalSteps:   totalSteps,
		RemainingSec: startRemSec,
		StartedAt:    now,
		Steps:        steps,
	}

	snapshotSteps := func() []SceneStepState {
		r.mu.Lock()
		defer r.mu.Unlock()
		cp := make([]SceneStepState, len(steps))
		copy(cp, steps)
		return cp
	}

	ctrl.onTick = func(step int, remaining int) {
		if remaining <= 0 {
			return
		}
		r.mu.Lock()
		runState.RemainingSec = &remaining
		cp := make([]SceneStepState, len(steps))
		copy(cp, steps)
		r.mu.Unlock()
		r.emitEvent("scene.status", SceneStatusEvent{
			SceneID:      scene.ID,
			SceneName:    scene.Name,
			Status:       "step",
			CurrentStep:  step,
			TotalSteps:   totalSteps,
			RemainingSec: &remaining,
			Steps:        cp,
			StartedAt:    now,
			Timestamp:    time.Now().UTC().Format(time.RFC3339),
		})
	}

	runCtx, cancel := context.WithCancel(ctx)
	runCtx = context.WithValue(runCtx, pauseControllerKey, ctrl)

	r.mu.Lock()
	if _, running := r.active[scene.ID]; running {
		r.mu.Unlock()
		cancel()
		return ErrSceneAlreadyRunning
	}
	delete(r.lastRuns, scene.ID)
	r.active[scene.ID] = &activeScene{
		cancel:   cancel,
		ctrl:     ctrl,
		scene:    scene,
		runState: runState,
	}
	r.mu.Unlock()
	notifyRegistered()

	defer func() {
		r.mu.Lock()
		delete(r.active, scene.ID)
		r.mu.Unlock()
		cancel()
	}()

	if opts.startPaused {
		r.emitEvent("scene.status", SceneStatusEvent{
			SceneID:      scene.ID,
			SceneName:    scene.Name,
			Status:       "paused",
			CurrentStep:  startStep,
			TotalSteps:   totalSteps,
			RemainingSec: startRemSec,
			Steps:        snapshotSteps(),
			StartedAt:    now,
			Timestamp:    time.Now().UTC().Format(time.RFC3339),
		})
	} else {
		_ = r.repo.SetRunningState(context.Background(), scene.ID, true, startStep, &now)

		r.emitEvent("scene.status", SceneStatusEvent{
			SceneID:      scene.ID,
			SceneName:    scene.Name,
			Status:       "started",
			CurrentStep:  startStep,
			TotalSteps:   totalSteps,
			RemainingSec: startRemSec,
			Steps:        snapshotSteps(),
			StartedAt:    now,
			Timestamp:    now,
		})
	}

	var runErr error
	var stepErrors []SceneStepError
	stepStatuses := make([]string, totalSteps)
	for idx := range stepStatuses {
		if idx < startStep {
			stepStatuses[idx] = activitylog.StatusSuccess
		} else {
			stepStatuses[idx] = activitylog.StatusSkipped
		}
	}
	stepErrCodes := make([]string, totalSteps)
	stepErrMsgs := make([]string, totalSteps)
	stepDurations := make([]int64, totalSteps)
	lastStep := startStep

	if opts.startPaused {
		if err := ctrl.WaitIfPaused(runCtx); err != nil {
			runErr = err
		} else {
			r.mu.Lock()
			skippedInitial := false
			if sc, ok := r.active[scene.ID]; ok {
				skippedInitial = sc.stepSkipped
				sc.stepSkipped = false
			}
			r.mu.Unlock()
			if skippedInitial && startStep < totalSteps {
				stepStatuses[startStep] = activitylog.StatusSuccess
				r.mu.Lock()
				steps[startStep].Status = SceneStepSuccess
				r.mu.Unlock()
				startStep++
				opts.initialRemainingSec = nil
			}
		}
	}

	if runErr == nil && r.startupGate != nil && r.startupGate.IsActive() {
		ctrls := r.startupGate.CollectSceneControllers(runCtx, scene)
		if missing := r.startupGate.MissingControllers(ctrls); len(missing) > 0 {
			r.mu.Lock()
			runState.Status = "checking_controllers"
			r.mu.Unlock()
			r.emitEvent("scene.status", SceneStatusEvent{
				SceneID:      scene.ID,
				SceneName:    scene.Name,
				Status:       "checking_controllers",
				CurrentStep:  startStep,
				TotalSteps:   totalSteps,
				RemainingSec: startRemSec,
				Steps:        snapshotSteps(),
				StartedAt:    now,
				Timestamp:    time.Now().UTC().Format(time.RFC3339),
			})
			if err := r.startupGate.WaitForControllers(runCtx, "scene", scene.ID, scene.Name, ctrls); err != nil {
				runErr = err
			} else {
				r.mu.Lock()
				runState.Status = "running"
				r.mu.Unlock()
				r.emitEvent("scene.status", SceneStatusEvent{
					SceneID:      scene.ID,
					SceneName:    scene.Name,
					Status:       "started",
					CurrentStep:  startStep,
					TotalSteps:   totalSteps,
					RemainingSec: startRemSec,
					Steps:        snapshotSteps(),
					StartedAt:    now,
					Timestamp:    time.Now().UTC().Format(time.RFC3339),
				})
			}
		}
	}

	for i := startStep; runErr == nil && i < totalSteps; i++ {
		if runCtx.Err() != nil {
			runErr = runCtx.Err()
			break
		}

		if err := ctrl.WaitIfPaused(runCtx); err != nil {
			runErr = err
			break
		}

		lastStep = i
		act := scene.Actions[i]
		var initialRemSec *int
		var stepRemOverride time.Duration
		if i == startStep && opts.initialRemainingSec != nil && *opts.initialRemainingSec > 0 {
			rem := *opts.initialRemainingSec
			initialRemSec = &rem
			stepRemOverride = time.Duration(rem) * time.Second
			ctrl.SetStep(i, totalSteps, rem)
			opts.initialRemainingSec = nil
		} else if (act.Type == ActionTypeDelay || act.Type == ActionTypeWaitForCondition) && act.DurationSec >= 1 {
			rem := int(math.Ceil(act.DurationSec))
			initialRemSec = &rem
			ctrl.SetStep(i, totalSteps, rem)
		} else {
			ctrl.SetStep(i, totalSteps)
		}
		stepNow := time.Now().UTC().Format(time.RFC3339)
		_ = r.repo.SetRunningState(context.Background(), scene.ID, true, i, &now)

		r.mu.Lock()
		steps[i].Status = SceneStepRunning
		runState.Status = "running"
		runState.CurrentStep = i
		runState.RemainingSec = initialRemSec
		cpSteps := make([]SceneStepState, len(steps))
		copy(cpSteps, steps)
		r.mu.Unlock()

		r.emitEvent("scene.status", SceneStatusEvent{
			SceneID:      scene.ID,
			SceneName:    scene.Name,
			Status:       "step",
			CurrentStep:  i,
			TotalSteps:   totalSteps,
			RemainingSec: initialRemSec,
			Steps:        cpSteps,
			StartedAt:    now,
			Timestamp:    stepNow,
		})
		handler, err := r.actions.Get(act.Type)
		if err != nil {
			runErr = err
			targetName := sceneActionTargetName(act)
			stepStatuses[i] = activitylog.StatusFailed
			stepErrCodes[i] = "handler_not_found"
			stepErrMsgs[i] = err.Error()
			r.mu.Lock()
			steps[i].Status = SceneStepFailed
			steps[i].ErrorCode = "handler_not_found"
			steps[i].ErrorMessage = err.Error()
			steps[i].TargetName = targetName
			r.mu.Unlock()
			stepErrors = append(stepErrors, SceneStepError{
				Step:       i,
				Code:       "handler_not_found",
				TargetName: targetName,
				Message:    err.Error(),
			})
			if !act.ContinueOnError {
				break
			}
			continue
		}

		childExec := ExecutionContext{
			AutomationID: execCtx.AutomationID,
			TraceID:      execCtx.TraceID,
			Depth:        execCtx.Depth + 1,
			TriggeredAt:  time.Now(),
		}

		stepCtx, stepCancel := context.WithCancel(runCtx)
		if stepRemOverride > 0 {
			stepCtx = withStepRemainingOverride(stepCtx, stepRemOverride)
		}
		r.mu.Lock()
		if sc, ok := r.active[scene.ID]; ok {
			sc.stepCancel = stepCancel
			sc.stepSkipped = false
		}
		r.mu.Unlock()

		stepStart := time.Now()
		stepPausedBefore := ctrl.PausedDuration()
		err = handler.Execute(stepCtx, act, childExec)
		stepCancel()
		stepElapsed := time.Since(stepStart) - (ctrl.PausedDuration() - stepPausedBefore)
		if stepElapsed < 0 {
			stepElapsed = 0
		}
		stepDurations[i] = stepElapsed.Milliseconds()

		r.mu.Lock()
		skipped := false
		if sc, ok := r.active[scene.ID]; ok {
			skipped = sc.stepSkipped
			sc.stepCancel = nil
			sc.stepSkipped = false
		}
		r.mu.Unlock()

		if err != nil {
			if runCtx.Err() != nil {
				runErr = err
				stepStatuses[i] = activitylog.StatusStopped
				r.mu.Lock()
				steps[i].Status = SceneStepStopped
				r.mu.Unlock()
				break
			}
			if skipped {
				stepStatuses[i] = activitylog.StatusSuccess
				r.mu.Lock()
				steps[i].Status = SceneStepSuccess
				r.mu.Unlock()
				continue
			}
			runErr = err
			targetName := sceneActionTargetName(act)
			code := classifySceneStepError(err)
			errStr := err.Error()
			stepStatuses[i] = activitylog.StatusFailed
			stepErrCodes[i] = code
			stepErrMsgs[i] = errStr
			r.mu.Lock()
			steps[i].Status = SceneStepFailed
			steps[i].ErrorCode = code
			steps[i].ErrorMessage = errStr
			steps[i].TargetName = targetName
			r.mu.Unlock()
			stepErrors = append(stepErrors, SceneStepError{
				Step:       i,
				Code:       code,
				TargetName: targetName,
				Message:    errStr,
			})
			if !act.ContinueOnError {
				break
			}
		} else {
			stepStatuses[i] = activitylog.StatusSuccess
			r.mu.Lock()
			steps[i].Status = SceneStepSuccess
			r.mu.Unlock()
		}
	}

	finalStatus := "completed"
	var errMsg *string
	if runErr != nil {
		if runCtx.Err() != nil {
			finalStatus = "stopped"
			r.mu.Lock()
			for idx := range steps {
				if steps[idx].Status == SceneStepRunning || steps[idx].Status == SceneStepPaused {
					steps[idx].Status = SceneStepStopped
					stepStatuses[idx] = activitylog.StatusStopped
				}
			}
			r.mu.Unlock()
		} else {
			finalStatus = "error"
			errStr := runErr.Error()
			errMsg = &errStr
		}
	}

	finishedAt := time.Now().UTC().Format(time.RFC3339)
	activeElapsed := time.Since(startTime) - ctrl.PausedDuration()
	if activeElapsed < 0 {
		activeElapsed = 0
	}
	durationMs := activeElapsed.Milliseconds()
	finalCurrentStep := totalSteps
	if finalStatus == "stopped" || finalStatus == "error" {
		finalCurrentStep = lastStep
	}

	r.mu.Lock()
	runState.Status = finalStatus
	runState.CurrentStep = finalCurrentStep
	runState.RemainingSec = nil
	runState.FinishedAt = finishedAt
	runState.DurationMs = durationMs
	runState.Error = errMsg
	finalSteps := make([]SceneStepState, len(steps))
	copy(finalSteps, steps)
	runState.Steps = finalSteps
	r.lastRuns[scene.ID] = cloneRunState(runState)
	r.mu.Unlock()

	_ = r.repo.SetRunningState(context.Background(), scene.ID, false, 0, nil)

	r.emitEvent("scene.status", SceneStatusEvent{
		SceneID:     scene.ID,
		SceneName:   scene.Name,
		Status:      finalStatus,
		CurrentStep: finalCurrentStep,
		TotalSteps:  totalSteps,
		Error:       errMsg,
		StepErrors:  stepErrors,
		Steps:       finalSteps,
		StartedAt:   now,
		FinishedAt:  finishedAt,
		DurationMs:  durationMs,
		Timestamp:   finishedAt,
	})

	if r.activityRecorder != nil {
		actStatus := activitylog.StatusSuccess
		if finalStatus == "stopped" {
			actStatus = activitylog.StatusStopped
		} else if runErr != nil {
			actStatus = activitylog.StatusFailed
		}
		var actionsSnap []activitylog.ActionSnapshot
		for idx, a := range scene.Actions {
			targetName := sceneActionTargetName(a)
			actVal := a.Value
			if a.Type == ActionTypeDelay && a.DurationSec > 0 && actVal == nil {
				actVal = a.DurationSec
			}
			var valueLabel string
			if r.valueLabelResolver != nil && a.Target != nil && a.Target.Config != "" {
				valueLabel = r.valueLabelResolver(a.Target.Config, actVal)
			}
			actionsSnap = append(actionsSnap, activitylog.ActionSnapshot{
				Type:         a.Type,
				TargetID:     a.TargetID,
				TargetName:   targetName,
				Value:        actVal,
				ValueLabel:   valueLabel,
				Status:       stepStatuses[idx],
				ErrorCode:    stepErrCodes[idx],
				ErrorMessage: stepErrMsgs[idx],
				DurationMs:   stepDurations[idx],
			})
		}
		var errCode *string
		if runErr != nil {
			code := classifySceneStepError(runErr)
			errCode = &code
		}
		_ = r.activityRecorder.Record(context.Background(), &activitylog.ActivityLog{
			SourceType: activitylog.SourceTypeScene,
			SourceID:   &scene.ID,
			SourceName: scene.Name,
			ActionType: activitylog.ActionTypeSceneExecute,
			TargetType: activitylog.TargetTypeScene,
			TargetID:   &scene.ID,
			TargetName: &scene.Name,
			Details: &activitylog.ActivityDetails{
				Actions: actionsSnap,
			},
			Status:       actStatus,
			ErrorCode:    errCode,
			ErrorMessage: errMsg,
			DurationMs:   durationMs,
			CreatedAt:    finishedAt,
		})
	}

	return runErr
}
