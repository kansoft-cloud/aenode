package automation

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

var ErrControllerStartupTimeout = errors.New("controller connection check timed out")

type WaitingItemStatus struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	ControllerIDs []string `json:"controller_ids"`
	StartedAt     string   `json:"started_at"`
}

type StartupErrorStatus struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	ControllerIDs []string `json:"controller_ids"`
	Error         string   `json:"error"`
	FailedAt      string   `json:"failed_at"`
}

type StartupStatusSnapshot struct {
	Active             bool                          `json:"active"`
	TimeoutSec         int                           `json:"timeout_sec"`
	RemainingSec       int                           `json:"remaining_sec"`
	Deadline           string                        `json:"deadline,omitempty"`
	WaitingAutomations []WaitingItemStatus           `json:"waiting_automations"`
	WaitingScenes      []WaitingItemStatus           `json:"waiting_scenes"`
	AutomationErrors   map[string]StartupErrorStatus `json:"automation_errors,omitempty"`
}

type StartupGate struct {
	timeout          time.Duration
	startedAt        time.Time
	deadline         time.Time
	bus              *eventbus.Bus
	isReady          func(controllerID string) bool
	resolvePointCtrl func(pointID string) string
	deviceResolver   DeviceResolver
	sceneRepo        SceneRepository

	mu                 sync.Mutex
	notifyCh           chan struct{}
	waitingAutomations map[string]*WaitingItemStatus
	waitingScenes      map[string]*WaitingItemStatus
	automationErrors   map[string]StartupErrorStatus
	subs               []eventbus.Subscription
	stopOnce           sync.Once
	stopCh             chan struct{}
}

func NewStartupGate(
	timeout time.Duration,
	bus *eventbus.Bus,
	isReady func(controllerID string) bool,
	resolvePointCtrl func(pointID string) string,
	devResolver DeviceResolver,
	sceneRepo SceneRepository,
) *StartupGate {
	now := time.Now().UTC()
	var deadline time.Time
	if timeout > 0 {
		deadline = now.Add(timeout)
	}
	return &StartupGate{
		timeout:          timeout,
		startedAt:        now,
		deadline:         deadline,
		bus:              bus,
		isReady:          isReady,
		resolvePointCtrl: resolvePointCtrl,
		deviceResolver:   devResolver,
		sceneRepo:        sceneRepo,
		notifyCh:           make(chan struct{}),
		waitingAutomations: make(map[string]*WaitingItemStatus),
		waitingScenes:      make(map[string]*WaitingItemStatus),
		automationErrors:   make(map[string]StartupErrorStatus),
		stopCh:             make(chan struct{}),
	}
}

func (g *StartupGate) Start(ctx context.Context) {
	if g == nil || g.timeout <= 0 {
		return
	}
	if g.bus != nil {
		g.subs = append(g.subs, g.bus.Subscribe("controller.telemetry", func(_ eventbus.Event) {
			g.signal()
		}))
		g.subs = append(g.subs, g.bus.Subscribe("controller.status", func(_ eventbus.Event) {
			g.signal()
		}))
	}
	g.emitStatus()

	go func() {
		timer := time.NewTimer(time.Until(g.deadline))
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-g.stopCh:
			return
		case <-timer.C:
			g.signal()
			g.emitStatus()
		}
	}()
}

func (g *StartupGate) Stop() {
	if g == nil {
		return
	}
	g.stopOnce.Do(func() {
		close(g.stopCh)
		for _, sub := range g.subs {
			sub.Unsubscribe()
		}
		g.signal()
	})
}

func (g *StartupGate) signal() {
	g.mu.Lock()
	close(g.notifyCh)
	g.notifyCh = make(chan struct{})
	g.mu.Unlock()
}

func (g *StartupGate) IsActive() bool {
	if g == nil || g.timeout <= 0 {
		return false
	}
	return time.Now().UTC().Before(g.deadline)
}

func (g *StartupGate) Status() StartupStatusSnapshot {
	if g == nil {
		return StartupStatusSnapshot{
			WaitingAutomations: []WaitingItemStatus{},
			WaitingScenes:      []WaitingItemStatus{},
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UTC()
	active := g.timeout > 0 && now.Before(g.deadline)
	rem := 0
	if active {
		rem = int(g.deadline.Sub(now).Seconds())
		if rem < 0 {
			rem = 0
		}
	}

	autos := make([]WaitingItemStatus, 0, len(g.waitingAutomations))
	for _, item := range g.waitingAutomations {
		autos = append(autos, *item)
	}
	sort.Slice(autos, func(i, j int) bool { return autos[i].ID < autos[j].ID })

	scenes := make([]WaitingItemStatus, 0, len(g.waitingScenes))
	for _, item := range g.waitingScenes {
		scenes = append(scenes, *item)
	}
	sort.Slice(scenes, func(i, j int) bool { return scenes[i].ID < scenes[j].ID })

	var autoErrs map[string]StartupErrorStatus
	if len(g.automationErrors) > 0 {
		autoErrs = make(map[string]StartupErrorStatus, len(g.automationErrors))
		for k, v := range g.automationErrors {
			autoErrs[k] = v
		}
	}

	snap := StartupStatusSnapshot{
		Active:             active,
		TimeoutSec:         int(g.timeout.Seconds()),
		RemainingSec:       rem,
		WaitingAutomations: autos,
		WaitingScenes:      scenes,
		AutomationErrors:   autoErrs,
	}
	if !g.deadline.IsZero() {
		snap.Deadline = g.deadline.Format(time.RFC3339)
	}
	return snap
}

func (g *StartupGate) emitStatus() {
	if g == nil || g.bus == nil {
		return
	}
	g.bus.Publish("automation.startup_status", g.Status())
}

func (g *StartupGate) IsAutomationWaiting(automationID string) bool {
	if g == nil || automationID == "" {
		return false
	}
	g.mu.Lock()
	_, ok := g.waitingAutomations[automationID]
	g.mu.Unlock()
	return ok
}

func (g *StartupGate) ClearAutomationError(automationID string) {
	if g == nil || automationID == "" {
		return
	}
	g.mu.Lock()
	_, existed := g.automationErrors[automationID]
	if existed {
		delete(g.automationErrors, automationID)
	}
	g.mu.Unlock()
	if existed {
		g.emitStatus()
	}
}

func (g *StartupGate) MissingControllers(controllerIDs []string) []string {
	if g == nil || g.isReady == nil || len(controllerIDs) == 0 {
		return nil
	}
	var missing []string
	for _, cid := range controllerIDs {
		if cid != "" && !g.isReady(cid) {
			missing = append(missing, cid)
		}
	}
	return missing
}

func (g *StartupGate) CollectAutomationControllers(ctx context.Context, auto *Automation) []string {
	if g == nil || auto == nil {
		return nil
	}
	seenCtrls := make(map[string]struct{})
	visitedScenes := make(map[string]struct{})

	for _, trig := range auto.Triggers {
		if pid, _, err := ResolveConditionPoint(ctx, g.deviceResolver, Condition{
			Type:     trig.Type,
			TargetID: trig.TargetID,
			PointID:  trig.PointID,
		}); err == nil && pid != "" {
			g.addPointController(pid, seenCtrls)
		}
	}
	g.collectStepControllers(ctx, auto.Steps, seenCtrls, visitedScenes)
	return sortedKeys(seenCtrls)
}

func (g *StartupGate) collectStepControllers(
	ctx context.Context,
	steps []FlowStep,
	seenCtrls map[string]struct{},
	visitedScenes map[string]struct{},
) {
	for _, step := range steps {
		if strings.EqualFold(step.Type, StepTypeIf) {
			for _, br := range step.Branches {
				for _, cond := range br.Conditions {
					if pid, _, err := ResolveConditionPoint(ctx, g.deviceResolver, cond); err == nil && pid != "" {
						g.addPointController(pid, seenCtrls)
					}
				}
				g.collectStepControllers(ctx, br.Steps, seenCtrls, visitedScenes)
			}
			g.collectStepControllers(ctx, step.ElseSteps, seenCtrls, visitedScenes)
			continue
		}
		g.collectActionControllers(ctx, []Action{step.ToAction()}, seenCtrls, visitedScenes)
	}
}

func (g *StartupGate) CollectSceneControllers(ctx context.Context, scene *Scene) []string {
	if g == nil || scene == nil {
		return nil
	}
	seenCtrls := make(map[string]struct{})
	visitedScenes := map[string]struct{}{scene.ID: {}}
	g.collectActionControllers(ctx, scene.Actions, seenCtrls, visitedScenes)
	return sortedKeys(seenCtrls)
}

func (g *StartupGate) collectActionControllers(
	ctx context.Context,
	actions []Action,
	seenCtrls map[string]struct{},
	visitedScenes map[string]struct{},
) {
	for _, act := range actions {
		switch act.Type {
		case ActionTypeIOWrite:
			g.addPointController(act.TargetID, seenCtrls)
		case ActionTypeDeviceControl:
			if pid, err := ResolveActionPoint(ctx, g.deviceResolver, act); err == nil && pid != "" {
				g.addPointController(pid, seenCtrls)
			}
		case ActionTypeWaitForCondition:
			if pid, err := ResolveActionPoint(ctx, g.deviceResolver, act); err == nil && pid != "" {
				g.addPointController(pid, seenCtrls)
			} else if act.PointID != "" {
				g.addPointController(act.PointID, seenCtrls)
			}
		case ActionTypeRunScene, ActionTypeStopScene:
			if g.sceneRepo != nil && act.TargetID != "" {
				if _, seen := visitedScenes[act.TargetID]; !seen {
					visitedScenes[act.TargetID] = struct{}{}
					if sub, err := g.sceneRepo.GetByID(ctx, act.TargetID); err == nil && sub != nil {
						g.collectActionControllers(ctx, sub.Actions, seenCtrls, visitedScenes)
					}
				}
			}
		}
	}
}

func (g *StartupGate) addPointController(pointID string, seenCtrls map[string]struct{}) {
	if pointID == "" || g.resolvePointCtrl == nil {
		return
	}
	if cid := g.resolvePointCtrl(pointID); cid != "" {
		seenCtrls[cid] = struct{}{}
	}
}

func (g *StartupGate) WaitForControllers(
	ctx context.Context,
	kind string,
	id string,
	name string,
	controllerIDs []string,
) error {
	if !g.IsActive() || len(controllerIDs) == 0 {
		return nil
	}
	missing := g.MissingControllers(controllerIDs)
	if len(missing) == 0 {
		return nil
	}

	g.setWaiting(kind, id, name, controllerIDs)
	defer g.clearWaiting(kind, id)

	timer := time.NewTimer(time.Until(g.deadline))
	defer timer.Stop()

	for {
		missing = g.MissingControllers(controllerIDs)
		if len(missing) == 0 {
			if kind == "automation" {
				g.ClearAutomationError(id)
			}
			return nil
		}
		if !time.Now().UTC().Before(g.deadline) {
			err := fmt.Errorf("%w (%ds): %d controller(s) offline", ErrControllerStartupTimeout, int(g.timeout.Seconds()), len(missing))
			if kind == "automation" {
				g.recordAutomationError(id, name, missing, err.Error())
			}
			return err
		}

		g.mu.Lock()
		ch := g.notifyCh
		g.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-g.stopCh:
			return context.Canceled
		case <-timer.C:
			missing = g.MissingControllers(controllerIDs)
			if len(missing) == 0 {
				if kind == "automation" {
					g.ClearAutomationError(id)
				}
				return nil
			}
			err := fmt.Errorf("%w (%ds): %d controller(s) offline", ErrControllerStartupTimeout, int(g.timeout.Seconds()), len(missing))
			if kind == "automation" {
				g.recordAutomationError(id, name, missing, err.Error())
			}
			return err
		case <-ch:
		}
	}
}

func (g *StartupGate) setWaiting(kind, id, name string, controllerIDs []string) {
	item := &WaitingItemStatus{
		ID:            id,
		Name:          name,
		ControllerIDs: append([]string(nil), controllerIDs...),
		StartedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	g.mu.Lock()
	if kind == "scene" {
		g.waitingScenes[id] = item
	} else {
		g.waitingAutomations[id] = item
		delete(g.automationErrors, id)
	}
	g.mu.Unlock()
	g.emitStatus()
}

func (g *StartupGate) clearWaiting(kind, id string) {
	g.mu.Lock()
	if kind == "scene" {
		delete(g.waitingScenes, id)
	} else {
		delete(g.waitingAutomations, id)
	}
	g.mu.Unlock()
	g.emitStatus()
}

func (g *StartupGate) recordAutomationError(id, name string, controllerIDs []string, errMsg string) {
	g.mu.Lock()
	g.automationErrors[id] = StartupErrorStatus{
		ID:            id,
		Name:          name,
		ControllerIDs: append([]string(nil), controllerIDs...),
		Error:         errMsg,
		FailedAt:      time.Now().UTC().Format(time.RFC3339),
	}
	g.mu.Unlock()
	g.emitStatus()
}

func sortedKeys(m map[string]struct{}) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
