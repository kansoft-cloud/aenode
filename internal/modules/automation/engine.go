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
	RuleID          string
	PointID         string
	ScheduleIndices []int
	Value           any
	ReportedAt      string
	TraceID         string
	Depth           int
	IsManual        bool
}

type RuleRuntimeState struct {
	lastConditionMet  bool
	lastFiredAt       time.Time
	scheduleLastFired map[int]time.Time
	lastStatefulMet   []bool
	isRunning         bool
	activeStep        int
	steps             []SceneStepState
}

type EngineConfig struct {
	MaxWorkers int
	QueueSize  int
	MaxDepth   int
}

type Engine struct {
	snapshot         atomic.Pointer[RuleSnapshot]
	stateMu          sync.Mutex
	ruleStates       map[string]*RuleRuntimeState
	stateReader      StateReader
	deviceResolver   DeviceResolver
	actions          *ActionRegistry
	logs             *RingBuffer
	queue            chan TriggerEvent
	bus              *eventbus.Bus
	sub              eventbus.Subscription
	scheduler           *Scheduler
	onDisableRule       func(ruleID string)
	onSaveScheduleState func(ruleID string, states map[string]string)
	activityRecorder    ActivityRecorder
	valueLabelResolver  func(configStr string, val any) string
	startupGate      *StartupGate
	maxWorkers       int
	maxDepth         int
	workerWg         sync.WaitGroup
	ctx              context.Context
	cancel           context.CancelFunc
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
		ruleStates:  make(map[string]*RuleRuntimeState),
		stateReader: reader,
		actions:     actions,
		logs:        NewRingBuffer(200),
		queue:       make(chan TriggerEvent, cfg.QueueSize),
		bus:         bus,
		maxWorkers:  cfg.MaxWorkers,
		maxDepth:    cfg.MaxDepth,
	}

	eng.scheduler = NewScheduler(eng)
	eng.snapshot.Store(NewRuleSnapshot())
	return eng
}

func (e *Engine) SetDisableRuleCallback(cb func(ruleID string)) {
	e.onDisableRule = cb
}

func (e *Engine) SetSaveScheduleStateCallback(cb func(ruleID string, states map[string]string)) {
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

func (e *Engine) GetLastFired(ruleID string) time.Time {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	if st, ok := e.ruleStates[ruleID]; ok {
		return st.lastFiredAt
	}
	return time.Time{}
}

func (e *Engine) Start(ctx context.Context) {
	e.ctx, e.cancel = context.WithCancel(ctx)

	// Subscribe to iopoint.state events from eventbus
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
		// Queue is full, drop to protect system memory
		return false
	}
}

func (e *Engine) TriggerRule(ruleID string) bool {
	return e.Enqueue(TriggerEvent{
		RuleID:     ruleID,
		TraceID:    newUUID(),
		ReportedAt: time.Now().UTC().Format(time.RFC3339),
		Depth:      0,
		IsManual:   true,
	})
}

func (e *Engine) UpdateSnapshot(rules []*Rule) {
	e.stateMu.Lock()
	for _, rule := range rules {
		if rule == nil {
			continue
		}
		if _, ok := e.ruleStates[rule.ID]; !ok && len(rule.ScheduleStates) > 0 {
			e.ruleStates[rule.ID] = &RuleRuntimeState{
				scheduleLastFired: parseScheduleStatesMap(rule.ScheduleStates),
			}
		}
	}
	e.stateMu.Unlock()

	newSnap := BuildSnapshotWithResolver(context.Background(), rules, e.deviceResolver)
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

	if ev.RuleID != "" {
		if rule, ok := snap.GetRule(ev.RuleID); ok && rule.IsEnabled {
			e.processRule(rule, ev)
		}
		return
	}

	candidateRules := snap.GetRulesByIOPoint(ev.PointID)
	if len(candidateRules) == 0 {
		return
	}

	for _, rule := range candidateRules {
		e.processRule(rule, ev)
	}
}

func (e *Engine) processRule(rule *Rule, ev TriggerEvent) {
	start := time.Now()

	isScheduleEvent := len(ev.ScheduleIndices) > 0 && ev.RuleID == rule.ID && ev.PointID == ""

	if e.startupGate != nil && e.startupGate.IsActive() {
		ctrls := e.startupGate.CollectRuleControllers(e.ctx, rule)
		if missing := e.startupGate.MissingControllers(ctrls); len(missing) > 0 {
			if isScheduleEvent {
				states := e.recordScheduleFired(rule.ID, ev.ScheduleIndices, start)
				if e.onSaveScheduleState != nil {
					go e.onSaveScheduleState(rule.ID, states)
				}
				e.logs.Add(ExecutionLog{
					ID:          newUUID(),
					RuleID:      rule.ID,
					RuleName:    rule.Name,
					Status:      "skipped",
					Reason:      "controller_not_ready",
					Depth:       ev.Depth,
					DurationMs:  time.Since(start).Milliseconds(),
					TriggeredAt: time.Now().UTC().Format(time.RFC3339),
				})
				if ruleHasOnceInIndices(rule, ev.ScheduleIndices) && shouldAutoDisableRuleAfterOnce(rule, states) && e.onDisableRule != nil {
					go e.onDisableRule(rule.ID)
				}
				return
			}
			if !e.startupGate.IsRuleWaiting(rule.ID) {
				e.workerWg.Add(1)
				go e.waitAndRequeueRule(rule, ev, ctrls)
			}
			return
		}
	}

	// 1. Check Loop Guard (max depth)
	if ev.Depth >= e.maxDepth {
		e.logs.Add(ExecutionLog{
			ID:          newUUID(),
			RuleID:      rule.ID,
			RuleName:    rule.Name,
			Status:      "error",
			Reason:      "loop_guard_exceeded",
			Depth:       ev.Depth,
			DurationMs:  time.Since(start).Milliseconds(),
			TriggeredAt: time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	isManual := ev.IsManual

	// 2. Evaluate Conditions (AND / OR logic)
	logic := rule.ConditionLogic
	if logic == "" {
		logic = ConditionLogicAnd
	}
	dueSet := make(map[int]bool, len(ev.ScheduleIndices))
	for _, idx := range ev.ScheduleIndices {
		dueSet[idx] = true
	}

	conditionsMet := logic == ConditionLogicAnd
	matchedChangedCond := false
	var conditionsSnap []activitylog.ConditionSnapshot
	if !isManual {
		if len(rule.Conditions) == 0 {
			conditionsMet = false
		}
		for idx, cond := range rule.Conditions {
			var cMet bool
			var actualVal any

			switch cond.Type {
			case ConditionTypeTimeRange:
				cMet = EvaluateTimeRange(cond, time.Now())
				actualVal = time.Now().Format("15:04")
			case ConditionTypeSchedule:
				if isScheduleEvent && dueSet[idx] {
					cMet = true
					actualVal = time.Now().Format(time.RFC3339)
				} else {
					cMet = false
					actualVal = time.Now().Format("15:04")
				}
			case ConditionTypeDevice:
				pointID, disabled, err := ResolveConditionPoint(e.ctx, e.deviceResolver, cond)
				if disabled || err != nil || pointID == "" {
					cMet = false
				} else if ev.PointID == pointID {
					actualVal = ev.Value
					if cond.Operator == OpChanged {
						cMet = true
						matchedChangedCond = true
					} else {
						cMet = compareValues(actualVal, cond.Operator, cond.Value)
					}
				} else if cond.Operator == OpChanged {
					cMet = false
				} else if e.stateReader != nil {
					val, ok := e.stateReader.Get(pointID)
					if ok && val != nil {
						actualVal = val
						cMet = compareValues(actualVal, cond.Operator, cond.Value)
					} else {
						cMet = false
					}
				} else {
					cMet = false
				}
			default: // ConditionTypeIOPoint
				if ev.PointID == cond.TargetID {
					actualVal = ev.Value
					if cond.Operator == OpChanged {
						cMet = true
						matchedChangedCond = true
					} else {
						cMet = compareValues(actualVal, cond.Operator, cond.Value)
					}
				} else {
					if cond.Operator == OpChanged {
						cMet = false
					} else if e.stateReader != nil {
						val, ok := e.stateReader.Get(cond.TargetID)
						if ok && val != nil {
							actualVal = val
							cMet = compareValues(actualVal, cond.Operator, cond.Value)
						} else {
							cMet = false
						}
					} else {
						cMet = false
					}
				}
			}

			targetName := ""
			if cond.Type == ConditionTypeDevice {
				targetName = FormatDeviceTargetName(cond.Device, cond.Target, cond.TargetID)
			} else if cond.Target != nil {
				targetName = cond.Target.Name
			}
			conditionsSnap = append(conditionsSnap, activitylog.ConditionSnapshot{
				Type:          cond.Type,
				TargetID:      cond.TargetID,
				TargetName:    targetName,
				Operator:      cond.Operator,
				ExpectedValue: cond.Value,
				ActualValue:   actualVal,
				StartTime:     cond.StartTime,
				EndTime:       cond.EndTime,
				Days:          cond.Days,
				Met:           cMet,
			})
			if logic == ConditionLogicOr {
				if cMet {
					conditionsMet = true
				}
			} else if !cMet {
				conditionsMet = false
			}
		}
	}

	allMet := conditionsMet
	var statefulMet []bool
	var pulseIndices []int
	if isManual {
		statefulMet, allMet = e.computeStatefulMet(e.ctx, rule, time.Now())
	} else {
		statefulMet = make([]bool, len(rule.Conditions))
		for idx, snap := range conditionsSnap {
			if !snap.Met {
				continue
			}
			if idx < len(rule.Conditions) && isInstantaneousCondition(rule.Conditions[idx]) {
				pulseIndices = append(pulseIndices, idx)
			} else {
				statefulMet[idx] = true
			}
		}
	}

	if isScheduleEvent {
		states := e.recordScheduleFired(rule.ID, ev.ScheduleIndices, start)
		if e.onSaveScheduleState != nil {
			go e.onSaveScheduleState(rule.ID, states)
		}
		if !allMet && ruleHasOnceInIndices(rule, ev.ScheduleIndices) && shouldAutoDisableRuleAfterOnce(rule, states) && e.onDisableRule != nil {
			go e.onDisableRule(rule.ID)
		}
	}

	// 3. Edge Tracking & Cooldown Check
	var shouldFire bool
	var skipReason string
	if isManual {
		shouldFire = true
	} else {
		shouldFire, skipReason = e.checkEdgeAndCooldown(rule, allMet, isScheduleEvent || matchedChangedCond)
	}
	if !shouldFire {
		if !isManual {
			e.recordAndEmitEvaluation(rule, statefulMet, pulseIndices, allMet, skipReason == "cooldown_active")
		}
		if skipReason != "" {
			e.logs.Add(ExecutionLog{
				ID:          newUUID(),
				RuleID:      rule.ID,
				RuleName:    rule.Name,
				Status:      "skipped",
				Reason:      skipReason,
				Depth:       ev.Depth,
				DurationMs:  time.Since(start).Milliseconds(),
				TriggeredAt: time.Now().UTC().Format(time.RFC3339),
			})
		}
		return
	}

	if !isManual {
		e.setStatefulMetState(rule.ID, statefulMet)
	}

	// 4. Fire Actions
	e.fireActions(rule, ev, conditionsSnap, start, ruleEvalMeta{
		statefulMet:  statefulMet,
		pulseIndices: pulseIndices,
		allMet:       allMet,
	})
}

func (e *Engine) checkEdgeAndCooldown(rule *Rule, allMet bool, isDiscreteTrigger bool) (bool, string) {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()

	state, ok := e.ruleStates[rule.ID]
	if !ok {
		state = &RuleRuntimeState{}
		e.ruleStates[rule.ID] = state
	}

	if !allMet {
		state.lastConditionMet = false
		return false, ""
	}

	// Edge check for continuous level conditions (e.g. analog sensor > threshold)
	if !isDiscreteTrigger && state.lastConditionMet {
		return false, ""
	}

	// Cooldown check
	if rule.CooldownSec > 0 && !state.lastFiredAt.IsZero() {
		elapsed := time.Since(state.lastFiredAt)
		cooldownDur := time.Duration(rule.CooldownSec) * time.Second
		if elapsed < cooldownDur {
			return false, "cooldown_active"
		}
	}

	state.lastConditionMet = true
	state.lastFiredAt = time.Now()
	return true, ""
}

func (e *Engine) waitAndRequeueRule(rule *Rule, ev TriggerEvent, controllerIDs []string) {
	defer e.workerWg.Done()

	start := time.Now()
	err := e.startupGate.WaitForControllers(e.ctx, "rule", rule.ID, rule.Name, controllerIDs)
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
		ID:          newUUID(),
		RuleID:      rule.ID,
		RuleName:    rule.Name,
		Status:      "error",
		Reason:      errCode,
		Depth:       ev.Depth,
		DurationMs:  durationMs,
		TriggeredAt: nowStr,
	})

	if e.activityRecorder != nil {
		ruleID := rule.ID
		_ = e.activityRecorder.Record(context.Background(), &activitylog.ActivityLog{
			SourceType:   activitylog.SourceTypeAutomationRule,
			SourceID:     &ruleID,
			SourceName:   rule.Name,
			ActionType:   activitylog.ActionTypeRuleFire,
			TargetType:   activitylog.TargetTypeRule,
			TargetID:     &ruleID,
			TargetName:   &rule.Name,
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
