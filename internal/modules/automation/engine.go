package automation

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/google/uuid"
)

type TriggerEvent struct {
	AutomationID    string
	PointID         string
	ScheduleIndices []int
	Value           any
	ReportedAt      string
	TraceID         string
	Depth           int
	IsManual        bool
}

type AutomationRuntimeState struct {
	triggerLastMet    map[int]bool
	lastFiredAt       time.Time
	scheduleLastFired map[int]time.Time
	isRunning         bool
	runID             string
	runCancel         context.CancelFunc
	activeStepID      string
	activeStepLabel   string
	completedSteps    int
	totalSteps        int
	remainingSec      *int
	stepStates        map[string]SceneStepState
}

type EngineConfig struct {
	MaxWorkers int
	QueueSize  int
	MaxDepth   int
}

type Engine struct {
	snapshot            atomic.Pointer[AutomationSnapshot]
	stateMu             sync.Mutex
	autoStates          map[string]*AutomationRuntimeState
	stateReader         StateReader
	deviceResolver      DeviceResolver
	actions             *ActionRegistry
	logs                *RingBuffer
	queue               chan TriggerEvent
	bus                 *eventbus.Bus
	sub                 eventbus.Subscription
	scheduler           *Scheduler
	onDisableAutomation func(automationID string)
	onSaveScheduleState func(automationID string, states map[string]string)
	activityRecorder    ActivityRecorder
	valueLabelResolver  func(configStr string, val any) string
	startupGate         *StartupGate
	maxWorkers          int
	maxDepth            int
	workerWg            sync.WaitGroup
	ctx                 context.Context
	cancel              context.CancelFunc
}

func NewEngine(
	reader StateReader,
	actions *ActionRegistry,
	bus *eventbus.Bus,
	cfg EngineConfig,
) *Engine {
	if cfg.MaxWorkers <= 0 {
		cfg.MaxWorkers = 4
	}
	if cfg.QueueSize <= 0 {
		cfg.QueueSize = 1024
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = 5
	}

	eng := &Engine{
		autoStates:  make(map[string]*AutomationRuntimeState),
		stateReader: reader,
		actions:     actions,
		logs:        NewRingBuffer(200),
		queue:       make(chan TriggerEvent, cfg.QueueSize),
		bus:         bus,
		maxWorkers:  cfg.MaxWorkers,
		maxDepth:    cfg.MaxDepth,
	}

	eng.scheduler = NewScheduler(eng)
	eng.snapshot.Store(NewAutomationSnapshot())
	return eng
}

func (e *Engine) SetDisableAutomationCallback(cb func(automationID string)) {
	e.onDisableAutomation = cb
}

func (e *Engine) SetSaveScheduleStateCallback(cb func(automationID string, states map[string]string)) {
	e.onSaveScheduleState = cb
}

func (e *Engine) SetActivityRecorder(r ActivityRecorder) {
	e.activityRecorder = r
}

func (e *Engine) SetDeviceResolver(r DeviceResolver) {
	e.deviceResolver = r
}

func (e *Engine) SetStartupGate(g *StartupGate) {
	e.startupGate = g
}

func (e *Engine) SetValueLabelResolver(fn func(configStr string, val any) string) {
	e.valueLabelResolver = fn
}

func (e *Engine) GetLastFired(automationID string) time.Time {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	if st, ok := e.autoStates[automationID]; ok {
		return st.lastFiredAt
	}
	return time.Time{}
}

func (e *Engine) Start(ctx context.Context) {
	e.ctx, e.cancel = context.WithCancel(ctx)

	if e.bus != nil {
		e.sub = e.bus.Subscribe("iopoint.state", func(ev eventbus.Event) {
			payload, ok := ev.Payload.(map[string]any)
			if !ok {
				return
			}
			pointID, _ := payload["point_id"].(string)
			if pointID == "" {
				return
			}
			val := payload["value"]
			repAt, _ := payload["reported_at"].(string)
			traceID, _ := payload["trace_id"].(string)
			if traceID == "" {
				if newID, err := uuid.NewV7(); err == nil {
					traceID = newID.String()
				}
			}
			depth, _ := payload["depth"].(int)

			e.Enqueue(TriggerEvent{
				PointID:    pointID,
				Value:      val,
				ReportedAt: repAt,
				TraceID:    traceID,
				Depth:      depth,
			})
		})
	}

	for i := 0; i < e.maxWorkers; i++ {
		e.workerWg.Add(1)
		go e.workerLoop()
	}

	if e.scheduler != nil {
		e.scheduler.Start(e.ctx)
	}
}

func (e *Engine) Stop() {
	if e.scheduler != nil {
		e.scheduler.Stop()
	}
	if e.sub != nil {
		e.sub.Unsubscribe()
	}
	if e.cancel != nil {
		e.cancel()
	}
	e.workerWg.Wait()
}

func (e *Engine) Enqueue(ev TriggerEvent) bool {
	select {
	case e.queue <- ev:
		return true
	default:
		return false
	}
}

func (e *Engine) TriggerAutomation(automationID string) bool {
	return e.Enqueue(TriggerEvent{
		AutomationID: automationID,
		TraceID:      newUUID(),
		ReportedAt:   time.Now().UTC().Format(time.RFC3339),
		Depth:        0,
		IsManual:     true,
	})
}

func (e *Engine) StopAutomation(automationID string) bool {
	if automationID == "" {
		return false
	}
	e.stateMu.Lock()
	st, ok := e.autoStates[automationID]
	if !ok || !st.isRunning || st.runCancel == nil {
		e.stateMu.Unlock()
		return false
	}
	cancel := st.runCancel
	e.stateMu.Unlock()
	cancel()
	return true
}

func (e *Engine) UpdateSnapshot(automations []*Automation) {
	e.stateMu.Lock()
	for _, auto := range automations {
		if auto == nil {
			continue
		}
		if _, ok := e.autoStates[auto.ID]; !ok && len(auto.ScheduleStates) > 0 {
			e.autoStates[auto.ID] = &AutomationRuntimeState{
				scheduleLastFired: parseScheduleStatesMap(auto.ScheduleStates),
			}
		}
	}
	e.stateMu.Unlock()

	newSnap := BuildSnapshotWithResolver(context.Background(), automations, e.deviceResolver)
	e.snapshot.Store(newSnap)
}

func (e *Engine) Logs() *RingBuffer {
	return e.logs
}

func (e *Engine) workerLoop() {
	defer e.workerWg.Done()

	for {
		select {
		case <-e.ctx.Done():
			return
		case ev := <-e.queue:
			e.processEvent(ev)
		}
	}
}

func (e *Engine) processEvent(ev TriggerEvent) {
	snap := e.snapshot.Load()
	if snap == nil {
		return
	}

	if ev.AutomationID != "" {
		if auto, ok := snap.GetAutomation(ev.AutomationID); ok && auto.IsEnabled {
			e.processAutomation(auto, ev)
		}
		return
	}

	candidates := snap.GetAutomationsByIOPoint(ev.PointID)
	if len(candidates) == 0 {
		return
	}

	for _, auto := range candidates {
		e.processAutomation(auto, ev)
	}
}

func (e *Engine) processAutomation(auto *Automation, ev TriggerEvent) {
	start := time.Now()
	isScheduleEvent := len(ev.ScheduleIndices) > 0 && ev.AutomationID == auto.ID && ev.PointID == ""

	if e.startupGate != nil && e.startupGate.IsActive() {
		ctrls := e.startupGate.CollectAutomationControllers(e.ctx, auto)
		if missing := e.startupGate.MissingControllers(ctrls); len(missing) > 0 {
			if isScheduleEvent {
				states := e.recordScheduleFired(auto.ID, ev.ScheduleIndices, start)
				if e.onSaveScheduleState != nil {
					go e.onSaveScheduleState(auto.ID, states)
				}
				e.logs.Add(ExecutionLog{
					ID:             newUUID(),
					AutomationID:   auto.ID,
					AutomationName: auto.Name,
					Status:         "skipped",
					Reason:         "controller_not_ready",
					Depth:          ev.Depth,
					DurationMs:     time.Since(start).Milliseconds(),
					TriggeredAt:    time.Now().UTC().Format(time.RFC3339),
				})
				if automationHasOnceInIndices(auto, ev.ScheduleIndices) && shouldAutoDisableAutomationAfterOnce(auto, states) && e.onDisableAutomation != nil {
					go e.onDisableAutomation(auto.ID)
				}
				return
			}
			if !e.startupGate.IsAutomationWaiting(auto.ID) {
				e.workerWg.Add(1)
				go e.waitAndRequeueAutomation(auto, ev, ctrls)
			}
			return
		}
	}

	// 1. Check Loop Guard (max depth)
	if ev.Depth >= e.maxDepth {
		e.logs.Add(ExecutionLog{
			ID:             newUUID(),
			AutomationID:   auto.ID,
			AutomationName: auto.Name,
			Status:         "error",
			Reason:         "loop_guard_exceeded",
			Depth:          ev.Depth,
			DurationMs:     time.Since(start).Milliseconds(),
			TriggeredAt:    time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	// 2. Evaluate Triggers (OR logic)
	dueSet := make(map[int]bool, len(ev.ScheduleIndices))
	for _, idx := range ev.ScheduleIndices {
		dueSet[idx] = true
	}

	triggeredIDs := make(map[string]bool)
	triggered := ev.IsManual
	if !triggered {
		for idx, trig := range auto.Triggers {
			matched := false
			switch trig.Type {
			case TriggerTypeSchedule:
				if isScheduleEvent && dueSet[idx] {
					matched = true
				}
			case TriggerTypeDevice:
				pointID, disabled, err := ResolveConditionPoint(e.ctx, e.deviceResolver, Condition{
					Type:     ConditionTypeDevice,
					TargetID: trig.TargetID,
					PointID:  trig.PointID,
				})
				if !disabled && err == nil && pointID != "" && ev.PointID == pointID {
					if e.evalPointTrigger(auto.ID, idx, trig.Operator, trig.Value, ev.Value) {
						matched = true
					}
				}
			default: // TriggerTypeIOPoint
				if trig.TargetID != "" && ev.PointID == trig.TargetID {
					if e.evalPointTrigger(auto.ID, idx, trig.Operator, trig.Value, ev.Value) {
						matched = true
					}
				}
			}
			if matched {
				triggered = true
				if trig.ID != "" {
					triggeredIDs[trig.ID] = true
				}
			}
		}
	}

	if isScheduleEvent {
		states := e.recordScheduleFired(auto.ID, ev.ScheduleIndices, start)
		if e.onSaveScheduleState != nil {
			go e.onSaveScheduleState(auto.ID, states)
		}
		if !triggered && automationHasOnceInIndices(auto, ev.ScheduleIndices) && shouldAutoDisableAutomationAfterOnce(auto, states) && e.onDisableAutomation != nil {
			go e.onDisableAutomation(auto.ID)
		}
	}

	if !triggered {
		return
	}

	// 3. Cooldown & Concurrency Mode Check
	mode := auto.Mode
	if mode == "" {
		mode = ConcurrencyModeSingle
	}

	e.stateMu.Lock()
	st, ok := e.autoStates[auto.ID]
	if !ok {
		st = &AutomationRuntimeState{}
		e.autoStates[auto.ID] = st
	}

	if !ev.IsManual && auto.CooldownSec > 0 && !st.lastFiredAt.IsZero() {
		if time.Since(st.lastFiredAt) < time.Duration(auto.CooldownSec)*time.Second {
			e.stateMu.Unlock()
			e.emitAutomationStatus(AutomationStatusEvent{
				AutomationID: auto.ID,
				Status:       "cooldown",
				Timestamp:    time.Now().UTC().Format(time.RFC3339),
			})
			e.logs.Add(ExecutionLog{
				ID:             newUUID(),
				AutomationID:   auto.ID,
				AutomationName: auto.Name,
				Status:         "skipped",
				Reason:         "cooldown_active",
				Depth:          ev.Depth,
				DurationMs:     time.Since(start).Milliseconds(),
				TriggeredAt:    time.Now().UTC().Format(time.RFC3339),
			})
			return
		}
	}

	if st.isRunning {
		if mode != ConcurrencyModeRestart {
			e.stateMu.Unlock()
			e.logs.Add(ExecutionLog{
				ID:             newUUID(),
				AutomationID:   auto.ID,
				AutomationName: auto.Name,
				Status:         "skipped",
				Reason:         "already_running",
				Depth:          ev.Depth,
				DurationMs:     time.Since(start).Milliseconds(),
				TriggeredAt:    time.Now().UTC().Format(time.RFC3339),
			})
			return
		}
		if st.runCancel != nil {
			st.runCancel()
		}
	}

	baseCtx := e.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	runCtx, runCancel := context.WithCancel(baseCtx)
	runID := newUUID()

	st.isRunning = true
	st.runID = runID
	st.runCancel = runCancel
	st.lastFiredAt = time.Now()
	st.activeStepID = ""
	st.activeStepLabel = ""
	st.completedSteps = 0
	st.totalSteps = len(auto.Steps)
	st.remainingSec = nil
	st.stepStates = make(map[string]SceneStepState)
	e.stateMu.Unlock()

	// 4. Execute Workflow
	e.executeWorkflow(auto, ev, triggeredIDs, start, runID, runCtx, runCancel)
}

func (e *Engine) evalPointTrigger(automationID string, idx int, op string, expected any, actual any) bool {
	if op == OpChanged {
		return true
	}
	met := compareValues(actual, op, expected)

	e.stateMu.Lock()
	st, ok := e.autoStates[automationID]
	if !ok {
		st = &AutomationRuntimeState{}
		e.autoStates[automationID] = st
	}
	if st.triggerLastMet == nil {
		st.triggerLastMet = make(map[int]bool)
	}
	prev := st.triggerLastMet[idx]
	st.triggerLastMet[idx] = met
	e.stateMu.Unlock()

	return met && !prev
}

func (e *Engine) waitAndRequeueAutomation(auto *Automation, ev TriggerEvent, controllerIDs []string) {
	defer e.workerWg.Done()

	start := time.Now()
	err := e.startupGate.WaitForControllers(e.ctx, "automation", auto.ID, auto.Name, controllerIDs)
	if err == nil {
		e.Enqueue(ev)
		return
	}
	if !errors.Is(err, ErrControllerStartupTimeout) {
		return
	}

	nowStr := time.Now().UTC().Format(time.RFC3339)
	durationMs := time.Since(start).Milliseconds()
	errStr := err.Error()
	errCode := "controller_startup_timeout"

	e.logs.Add(ExecutionLog{
		ID:             newUUID(),
		AutomationID:   auto.ID,
		AutomationName: auto.Name,
		Status:         "error",
		Reason:         errCode,
		Depth:          ev.Depth,
		DurationMs:     durationMs,
		TriggeredAt:    nowStr,
	})

	if e.activityRecorder != nil {
		autoID := auto.ID
		_ = e.activityRecorder.Record(context.Background(), &activitylog.ActivityLog{
			SourceType:   activitylog.SourceTypeAutomationRule,
			SourceID:     &autoID,
			SourceName:   auto.Name,
			ActionType:   activitylog.ActionTypeRuleFire,
			TargetType:   activitylog.TargetTypeRule,
			TargetID:     &autoID,
			TargetName:   &auto.Name,
			Status:       activitylog.StatusFailed,
			ErrorCode:    &errCode,
			ErrorMessage: &errStr,
			DurationMs:   durationMs,
			CreatedAt:    nowStr,
		})
	}
}

func newUUID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}
