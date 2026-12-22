package automation

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

type Service struct {
	repo              Repository
	engine            *Engine
	startupGate       *StartupGate
	deviceResolver    DeviceResolver
	pointMetaResolver PointMetaResolver
}

func NewService(repo Repository, engine *Engine) *Service {
	return &Service{
		repo:   repo,
		engine: engine,
	}
}

func (s *Service) SetConditionPointResolvers(dev DeviceResolver, pt PointMetaResolver) {
	s.deviceResolver = dev
	s.pointMetaResolver = pt
}

func (s *Service) SetStartupGate(g *StartupGate) {
	s.startupGate = g
}

func (s *Service) GetStartupStatus() StartupStatusSnapshot {
	if s.startupGate == nil {
		return StartupStatusSnapshot{
			WaitingAutomations: []WaitingItemStatus{},
			WaitingScenes:      []WaitingItemStatus{},
		}
	}
	return s.startupGate.Status()
}

func (s *Service) ReloadSnapshot(ctx context.Context) error {
	autos, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return err
	}
	if s.engine != nil {
		s.engine.UpdateSnapshot(autos)
	}
	return nil
}

func (s *Service) attachLiveState(autos ...*Automation) {
	if s.engine == nil {
		return
	}
	for _, a := range autos {
		if a == nil {
			continue
		}
		a.LiveState = s.engine.EvaluateLiveState(a)
	}
}

func (s *Service) List(ctx context.Context) ([]*Automation, error) {
	autos, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	s.attachLiveState(autos...)
	return autos, nil
}

func (s *Service) ListCursor(ctx context.Context, cursor string, limit int) ([]*Automation, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	autos, err := s.repo.ListCursor(ctx, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(autos, limit, func(a *Automation) string {
		return response.FormatOrderCursor(a.DisplayOrder, a.ID)
	})
	s.attachLiveState(items...)
	return items, meta, nil
}

func (s *Service) ListOrder(ctx context.Context) ([]*Automation, error) {
	return s.repo.ListOrder(ctx)
}

func (s *Service) UpdateOrder(ctx context.Context, automationIDs []string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateOrder(ctx, automationIDs, now)
}

func (s *Service) GetByID(ctx context.Context, id string) (*Automation, error) {
	auto, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.attachLiveState(auto)
	return auto, nil
}

func initIntervalAnchors(triggers []AutomationTrigger, base map[string]string, now time.Time) map[string]string {
	out := make(map[string]string, len(base))
	for k, v := range base {
		out[k] = v
	}
	nowStr := now.UTC().Format(time.RFC3339)
	for i, trig := range triggers {
		if trig.Type != TriggerTypeSchedule {
			continue
		}
		if spec, err := getTriggerScheduleSpec(trig); err == nil && strings.ToLower(strings.TrimSpace(spec.Mode)) == ScheduleModeInterval {
			out[strconv.Itoa(i)] = nowStr
		}
	}
	return out
}

func resetOnceStatesOnEnable(triggers []AutomationTrigger, states map[string]string) {
	for i, trig := range triggers {
		if trig.Type != TriggerTypeSchedule {
			continue
		}
		if spec, err := getTriggerScheduleSpec(trig); err == nil && isOnceLikeSchedule(spec) {
			delete(states, strconv.Itoa(i))
		}
	}
}

func resolveOneShotCronTriggers(triggers []AutomationTrigger, now time.Time) bool {
	changed := false
	for i := range triggers {
		if triggers[i].Type != TriggerTypeSchedule {
			continue
		}
		spec, err := getTriggerScheduleSpec(triggers[i])
		if err != nil {
			continue
		}
		if strings.ToLower(strings.TrimSpace(spec.Mode)) != ScheduleModeCron {
			continue
		}
		if len(spec.Days) == 0 {
			nextAt := NextOccurrenceForTime(spec.Time, now).Format(time.RFC3339)
			if spec.At != nextAt {
				spec.At = nextAt
				changed = true
			}
		} else if spec.At != "" {
			spec.At = ""
			changed = true
		}
		triggers[i].Schedule = &spec
		triggers[i].Value = spec
	}
	return changed
}

func (s *Service) GetServerTime() ServerTimeInfo {
	now := time.Now()
	zone, offsetSec := now.Zone()
	sign := "+"
	if offsetSec < 0 {
		sign = "-"
		offsetSec = -offsetSec
	}
	h := offsetSec / 3600
	m := (offsetSec % 3600) / 60
	return ServerTimeInfo{
		Time:     now.Format(time.RFC3339),
		Timezone: zone,
		Offset:   fmt.Sprintf("%s%02d:%02d", sign, h, m),
	}
}

func (s *Service) ReconcileSchedulesOnBoot(ctx context.Context) {
	if s.engine == nil {
		return
	}
	updatedStates, toDisable := s.engine.ReconcileSchedulesOnBoot(time.Now())
	for autoID, states := range updatedStates {
		_ = s.repo.UpdateScheduleStates(ctx, autoID, states)
	}
	for _, autoID := range toDisable {
		_ = s.repo.SetEnabled(ctx, autoID, false)
	}
	if len(toDisable) > 0 {
		_ = s.ReloadSnapshot(ctx)
	}
}

func (s *Service) Create(ctx context.Context, input CreateAutomationInput) (*Automation, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrAutomationNameRequired
	}

	if len(input.Triggers) == 0 {
		return nil, ErrAutomationTriggersRequired
	}

	mode, err := NormalizeConcurrencyMode(input.Mode)
	if err != nil {
		return nil, err
	}

	for i := range input.Triggers {
		if err := ValidateAutomationTrigger(&input.Triggers[i]); err != nil {
			return nil, err
		}
		if err := ValidateTriggerOperatorForPoint(ctx, s.deviceResolver, s.pointMetaResolver, input.Triggers[i]); err != nil {
			return nil, err
		}
	}

	if err := ValidateFlowSteps(input.Steps, 0); err != nil {
		return nil, err
	}
	if err := ValidateFlowStepConditionOperators(ctx, s.deviceResolver, s.pointMetaResolver, input.Steps); err != nil {
		return nil, err
	}

	isEnabled := true
	if input.IsEnabled != nil {
		isEnabled = *input.IsEnabled
	}
	nowLocal := time.Now()
	resolveOneShotCronTriggers(input.Triggers, nowLocal)
	if isEnabled {
		if err := ValidateOnceTriggerSchedulesNotInPast(input.Triggers, nowLocal); err != nil {
			return nil, err
		}
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	now := nowLocal.UTC().Format(time.RFC3339)

	cooldownSec := 0
	if input.CooldownSec != nil && *input.CooldownSec >= 0 {
		cooldownSec = *input.CooldownSec
	}

	displayOrder, err := s.repo.NextDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}

	EnsureWorkflowIDs(input.Triggers, input.Steps)
	if err := ValidateFlowTriggerRefs(input.Triggers, input.Steps); err != nil {
		return nil, err
	}
	scheduleStates := initIntervalAnchors(input.Triggers, nil, nowLocal)

	auto := &Automation{
		ID:             id.String(),
		Name:           name,
		IsEnabled:      isEnabled,
		Mode:           mode,
		CooldownSec:    cooldownSec,
		DisplayOrder:   displayOrder,
		Triggers:       input.Triggers,
		Steps:          input.Steps,
		ScheduleStates: scheduleStates,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if auto.Triggers == nil {
		auto.Triggers = []AutomationTrigger{}
	}
	if auto.Steps == nil {
		auto.Steps = []FlowStep{}
	}

	if err := s.repo.Create(ctx, auto); err != nil {
		return nil, err
	}

	if s.engine != nil {
		s.engine.ResetScheduleState(auto.ID, auto.ScheduleStates)
	}
	_ = s.ReloadSnapshot(ctx)
	s.attachLiveState(auto)
	return auto, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpdateAutomationInput) (*Automation, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	wasEnabled := existing.IsEnabled

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrAutomationNameRequired
		}
		existing.Name = name
	}

	if input.IsEnabled != nil {
		existing.IsEnabled = *input.IsEnabled
	}

	if input.Mode != nil {
		mode, err := NormalizeConcurrencyMode(*input.Mode)
		if err != nil {
			return nil, err
		}
		existing.Mode = mode
	}
	if existing.Mode == "" {
		existing.Mode = ConcurrencyModeSingle
	}

	if input.CooldownSec != nil && *input.CooldownSec >= 0 {
		existing.CooldownSec = *input.CooldownSec
	}

	effectiveTriggers := existing.Triggers
	if input.Triggers != nil {
		if len(*input.Triggers) == 0 {
			return nil, ErrAutomationTriggersRequired
		}
		effectiveTriggers = *input.Triggers
		for i := range effectiveTriggers {
			if err := ValidateAutomationTrigger(&effectiveTriggers[i]); err != nil {
				return nil, err
			}
			if err := ValidateTriggerOperatorForPoint(ctx, s.deviceResolver, s.pointMetaResolver, effectiveTriggers[i]); err != nil {
				return nil, err
			}
		}
	}

	nowLocal := time.Now()
	if input.Triggers != nil || (!wasEnabled && existing.IsEnabled) {
		resolveOneShotCronTriggers(effectiveTriggers, nowLocal)
	}
	if existing.IsEnabled && (!wasEnabled || input.Triggers != nil) {
		if err := ValidateOnceTriggerSchedulesNotInPast(effectiveTriggers, nowLocal); err != nil {
			return nil, err
		}
	}

	if input.Triggers != nil {
		existing.Triggers = effectiveTriggers
		existing.ScheduleStates = initIntervalAnchors(existing.Triggers, nil, nowLocal)
	} else if !wasEnabled && existing.IsEnabled {
		existing.Triggers = effectiveTriggers
		existing.ScheduleStates = initIntervalAnchors(existing.Triggers, existing.ScheduleStates, nowLocal)
		resetOnceStatesOnEnable(existing.Triggers, existing.ScheduleStates)
	}

	if input.Steps != nil {
		if err := ValidateFlowSteps(*input.Steps, 0); err != nil {
			return nil, err
		}
		if err := ValidateFlowStepConditionOperators(ctx, s.deviceResolver, s.pointMetaResolver, *input.Steps); err != nil {
			return nil, err
		}
		existing.Steps = *input.Steps
	}

	EnsureWorkflowIDs(existing.Triggers, existing.Steps)
	if err := ValidateFlowTriggerRefs(existing.Triggers, existing.Steps); err != nil {
		return nil, err
	}
	existing.UpdatedAt = nowLocal.UTC().Format(time.RFC3339)

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	if s.engine != nil {
		if !existing.IsEnabled {
			s.engine.StopAutomation(existing.ID)
		}
		s.engine.ResetScheduleState(existing.ID, existing.ScheduleStates)
	}
	_ = s.ReloadSnapshot(ctx)
	s.attachLiveState(existing)
	return existing, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if s.engine != nil {
		s.engine.StopAutomation(id)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if s.engine != nil {
		s.engine.ClearAutomationState(id)
	}
	_ = s.ReloadSnapshot(ctx)
	return nil
}

func (s *Service) Toggle(ctx context.Context, id string, enabled bool) (*Automation, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if enabled && !existing.IsEnabled {
		nowLocal := time.Now()
		triggersChanged := resolveOneShotCronTriggers(existing.Triggers, nowLocal)
		if err := ValidateOnceTriggerSchedulesNotInPast(existing.Triggers, nowLocal); err != nil {
			return nil, err
		}
		states := initIntervalAnchors(existing.Triggers, existing.ScheduleStates, nowLocal)
		resetOnceStatesOnEnable(existing.Triggers, states)
		if triggersChanged {
			existing.ScheduleStates = states
			existing.UpdatedAt = nowLocal.UTC().Format(time.RFC3339)
			if err := s.repo.Update(ctx, existing); err != nil {
				return nil, err
			}
		} else if err := s.repo.UpdateScheduleStates(ctx, id, states); err != nil {
			return nil, err
		}
		if s.engine != nil {
			s.engine.ResetScheduleState(id, states)
		}
	}

	if !enabled && s.engine != nil {
		s.engine.StopAutomation(id)
	}

	if err := s.repo.SetEnabled(ctx, id, enabled); err != nil {
		return nil, err
	}
	_ = s.ReloadSnapshot(ctx)
	auto, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.attachLiveState(auto)
	return auto, nil
}

func (s *Service) Trigger(ctx context.Context, id string) error {
	auto, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if s.engine == nil {
		return ErrAutomationNotFound
	}
	if !s.engine.TriggerAutomation(auto.ID) {
		return errors.New("engine queue full")
	}
	return nil
}

func (s *Service) Stop(ctx context.Context, id string) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	if s.engine != nil {
		s.engine.StopAutomation(id)
	}
	return nil
}

func (s *Service) ListLogs(limit int) []ExecutionLog {
	if s.engine == nil || s.engine.Logs() == nil {
		return []ExecutionLog{}
	}
	return s.engine.Logs().Snapshot(limit)
}

func (s *Service) ListLogsCursor(cursor string, limit int) ([]ExecutionLog, response.CursorMeta) {
	return s.ListLogsCursorFiltered(cursor, limit, LogFilter{})
}

func (s *Service) ListLogsCursorFiltered(cursor string, limit int, filter LogFilter) ([]ExecutionLog, response.CursorMeta) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	if s.engine == nil || s.engine.Logs() == nil {
		return []ExecutionLog{}, response.CursorMeta{Limit: limit, HasMore: false}
	}
	logs := s.engine.Logs().SnapshotCursorFiltered(cursor, limit+1, filter)
	return response.SliceCursor(logs, limit, func(l ExecutionLog) string { return l.ID })
}

func (s *Service) ClearLogs() {
	if s.engine != nil && s.engine.Logs() != nil {
		s.engine.Logs().Clear()
	}
}
