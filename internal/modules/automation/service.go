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
			WaitingRules:  []WaitingItemStatus{},
			WaitingScenes: []WaitingItemStatus{},
		}
	}
	return s.startupGate.Status()
}

func (s *Service) ReloadSnapshot(ctx context.Context) error {
	rules, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return err
	}
	if s.engine != nil {
		s.engine.UpdateSnapshot(rules)
	}
	return nil
}

func (s *Service) attachLiveState(ctx context.Context, rules ...*Rule) {
	if s.engine == nil {
		return
	}
	for _, r := range rules {
		if r == nil {
			continue
		}
		r.LiveState = s.engine.EvaluateLiveState(ctx, r)
	}
}

func (s *Service) List(ctx context.Context) ([]*Rule, error) {
	rules, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	s.attachLiveState(ctx, rules...)
	return rules, nil
}

func (s *Service) ListCursor(ctx context.Context, cursor string, limit int) ([]*Rule, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	rules, err := s.repo.ListCursor(ctx, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(rules, limit, func(r *Rule) string {
		return response.FormatOrderCursor(r.DisplayOrder, r.ID)
	})
	s.attachLiveState(ctx, items...)
	return items, meta, nil
}

func (s *Service) ListOrder(ctx context.Context) ([]*Rule, error) {
	return s.repo.ListOrder(ctx)
}

func (s *Service) UpdateOrder(ctx context.Context, ruleIDs []string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateOrder(ctx, ruleIDs, now)
}

func (s *Service) GetByID(ctx context.Context, id string) (*Rule, error) {
	rule, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.attachLiveState(ctx, rule)
	return rule, nil
}

func initIntervalAnchors(conditions []Condition, base map[string]string, now time.Time) map[string]string {
	out := make(map[string]string, len(base))
	for k, v := range base {
		out[k] = v
	}
	nowStr := now.UTC().Format(time.RFC3339)
	for i, cond := range conditions {
		if cond.Type != ConditionTypeSchedule {
			continue
		}
		if spec, err := getConditionScheduleSpec(cond); err == nil && strings.ToLower(strings.TrimSpace(spec.Mode)) == ScheduleModeInterval {
			out[strconv.Itoa(i)] = nowStr
		}
	}
	return out
}

func resetOnceStatesOnEnable(conditions []Condition, states map[string]string) {
	for i, cond := range conditions {
		if cond.Type != ConditionTypeSchedule {
			continue
		}
		if spec, err := getConditionScheduleSpec(cond); err == nil && strings.ToLower(strings.TrimSpace(spec.Mode)) == ScheduleModeOnce {
			delete(states, strconv.Itoa(i))
		}
	}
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
	for ruleID, states := range updatedStates {
		_ = s.repo.UpdateScheduleStates(ctx, ruleID, states)
	}
	for _, ruleID := range toDisable {
		_ = s.repo.SetEnabled(ctx, ruleID, false)
	}
	if len(toDisable) > 0 {
		_ = s.ReloadSnapshot(ctx)
	}
}

func (s *Service) Create(ctx context.Context, input CreateRuleInput) (*Rule, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrRuleNameRequired
	}

	if len(input.Conditions) == 0 {
		return nil, ErrRuleConditionsRequired
	}

	logic, err := NormalizeConditionLogic(input.ConditionLogic)
	if err != nil {
		return nil, err
	}

	if err := ValidateRuleConditions(logic, input.Conditions); err != nil {
		return nil, err
	}
	for _, cond := range input.Conditions {
		if err := ValidateConditionOperatorForPoint(ctx, s.deviceResolver, s.pointMetaResolver, cond); err != nil {
			return nil, err
		}
	}

	for _, act := range input.Actions {
		if err := ValidateAction(act); err != nil {
			return nil, err
		}
		if err := validateActionConditionOperators(ctx, s.deviceResolver, s.pointMetaResolver, act); err != nil {
			return nil, err
		}
	}

	isEnabled := true
	if input.IsEnabled != nil {
		isEnabled = *input.IsEnabled
	}
	nowLocal := time.Now()
	if isEnabled {
		if err := ValidateOnceSchedulesNotInPast(input.Conditions, nowLocal); err != nil {
			return nil, err
		}
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	now := nowLocal.UTC().Format(time.RFC3339)

	priority := 0
	if input.Priority != nil {
		priority = *input.Priority
	}

	cooldownSec := 0
	if input.CooldownSec != nil && *input.CooldownSec >= 0 {
		cooldownSec = *input.CooldownSec
	}

	displayOrder, err := s.repo.NextDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}

	scheduleStates := initIntervalAnchors(input.Conditions, nil, nowLocal)

	rule := &Rule{
		ID:             id.String(),
		Name:           name,
		IsEnabled:      isEnabled,
		Priority:       priority,
		CooldownSec:    cooldownSec,
		DisplayOrder:   displayOrder,
		ConditionLogic: logic,
		Conditions:     input.Conditions,
		Actions:        input.Actions,
		ScheduleStates: scheduleStates,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if rule.Conditions == nil {
		rule.Conditions = []Condition{}
	}
	if rule.Actions == nil {
		rule.Actions = []Action{}
	}

	if err := s.repo.Create(ctx, rule); err != nil {
		return nil, err
	}

	if s.engine != nil {
		s.engine.ResetScheduleState(rule.ID, rule.ScheduleStates)
	}
	_ = s.ReloadSnapshot(ctx)
	return rule, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpdateRuleInput) (*Rule, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	wasEnabled := existing.IsEnabled

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrRuleNameRequired
		}
		existing.Name = name
	}

	if input.IsEnabled != nil {
		existing.IsEnabled = *input.IsEnabled
	}

	if input.Priority != nil {
		existing.Priority = *input.Priority
	}

	if input.CooldownSec != nil && *input.CooldownSec >= 0 {
		existing.CooldownSec = *input.CooldownSec
	}

	effectiveLogic := existing.ConditionLogic
	if effectiveLogic == "" {
		effectiveLogic = ConditionLogicAnd
	}
	if input.ConditionLogic != nil {
		normalized, err := NormalizeConditionLogic(*input.ConditionLogic)
		if err != nil {
			return nil, err
		}
		effectiveLogic = normalized
	}

	effectiveConditions := existing.Conditions
	if input.Conditions != nil {
		if len(*input.Conditions) == 0 {
			return nil, ErrRuleConditionsRequired
		}
		effectiveConditions = *input.Conditions
	}

	if input.Conditions != nil || input.ConditionLogic != nil {
		if err := ValidateRuleConditions(effectiveLogic, effectiveConditions); err != nil {
			return nil, err
		}
		if input.Conditions != nil {
			for _, cond := range effectiveConditions {
				if err := ValidateConditionOperatorForPoint(ctx, s.deviceResolver, s.pointMetaResolver, cond); err != nil {
					return nil, err
				}
			}
		}
	}

	nowLocal := time.Now()
	if existing.IsEnabled && (!wasEnabled || input.Conditions != nil) {
		if err := ValidateOnceSchedulesNotInPast(effectiveConditions, nowLocal); err != nil {
			return nil, err
		}
	}

	existing.ConditionLogic = effectiveLogic
	if input.Conditions != nil {
		existing.Conditions = effectiveConditions
		existing.ScheduleStates = initIntervalAnchors(existing.Conditions, nil, nowLocal)
	} else if !wasEnabled && existing.IsEnabled {
		existing.ScheduleStates = initIntervalAnchors(existing.Conditions, existing.ScheduleStates, nowLocal)
		resetOnceStatesOnEnable(existing.Conditions, existing.ScheduleStates)
	}

	if input.Actions != nil {
		for _, act := range *input.Actions {
			if err := ValidateAction(act); err != nil {
				return nil, err
			}
			if err := validateActionConditionOperators(ctx, s.deviceResolver, s.pointMetaResolver, act); err != nil {
				return nil, err
			}
		}
		existing.Actions = *input.Actions
	}

	existing.UpdatedAt = nowLocal.UTC().Format(time.RFC3339)

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	if s.engine != nil {
		s.engine.ResetScheduleState(existing.ID, existing.ScheduleStates)
	}
	_ = s.ReloadSnapshot(ctx)
	s.attachLiveState(ctx, existing)
	return existing, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if s.engine != nil {
		s.engine.ClearRuleState(id)
	}
	_ = s.ReloadSnapshot(ctx)
	return nil
}

func (s *Service) Toggle(ctx context.Context, id string, enabled bool) (*Rule, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if enabled && !existing.IsEnabled {
		nowLocal := time.Now()
		if err := ValidateOnceSchedulesNotInPast(existing.Conditions, nowLocal); err != nil {
			return nil, err
		}
		states := initIntervalAnchors(existing.Conditions, existing.ScheduleStates, nowLocal)
		resetOnceStatesOnEnable(existing.Conditions, states)
		if err := s.repo.UpdateScheduleStates(ctx, id, states); err != nil {
			return nil, err
		}
		if s.engine != nil {
			s.engine.ResetScheduleState(id, states)
		}
	}

	if err := s.repo.SetEnabled(ctx, id, enabled); err != nil {
		return nil, err
	}
	_ = s.ReloadSnapshot(ctx)
	rule, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.attachLiveState(ctx, rule)
	return rule, nil
}

func (s *Service) Trigger(ctx context.Context, id string) error {
	rule, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if s.engine == nil {
		return ErrRuleNotFound
	}
	if !s.engine.TriggerRule(rule.ID) {
		return errors.New("engine queue full")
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
