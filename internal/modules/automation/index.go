package automation

import (
	"context"
	"sort"
)

type RuleSnapshot struct {
	byIOPoint     map[string][]*Rule
	scheduleRules []*Rule
	allRules      map[string]*Rule
}

func NewRuleSnapshot() *RuleSnapshot {
	return &RuleSnapshot{
		byIOPoint:     make(map[string][]*Rule),
		scheduleRules: make([]*Rule, 0),
		allRules:      make(map[string]*Rule),
	}
}

func BuildSnapshot(rules []*Rule) *RuleSnapshot {
	return BuildSnapshotWithResolver(context.Background(), rules, nil)
}

func BuildSnapshotWithResolver(ctx context.Context, rules []*Rule, resolver DeviceResolver) *RuleSnapshot {
	snap := NewRuleSnapshot()

	for _, rule := range rules {
		snap.allRules[rule.ID] = rule
		if !rule.IsEnabled {
			continue
		}

		pointSeen := make(map[string]bool)
		hasSchedule := false
		for _, cond := range rule.Conditions {
			if cond.Type == ConditionTypeSchedule {
				hasSchedule = true
				break
			}
		}

		logic := rule.ConditionLogic
		if logic == "" {
			logic = ConditionLogicAnd
		}
		skipIOPointIndex := logic == ConditionLogicAnd && hasSchedule

		for _, cond := range rule.Conditions {
			cType := cond.Type
			if cType == "" || cType == ConditionTypeIOPoint {
				if !skipIOPointIndex && cond.TargetID != "" && !pointSeen[cond.TargetID] {
					pointSeen[cond.TargetID] = true
					snap.byIOPoint[cond.TargetID] = append(snap.byIOPoint[cond.TargetID], rule)
				}
			} else if cType == ConditionTypeDevice {
				if !skipIOPointIndex {
					pointID, err := ResolveConditionPointForIndex(ctx, resolver, cond)
					if err == nil && pointID != "" && !pointSeen[pointID] {
						pointSeen[pointID] = true
						snap.byIOPoint[pointID] = append(snap.byIOPoint[pointID], rule)
					}
				}
			}
		}
		if hasSchedule {
			snap.scheduleRules = append(snap.scheduleRules, rule)
		}
	}

	// Sort rules by Priority descending (higher priority runs first)
	for _, pointRules := range snap.byIOPoint {
		sort.Slice(pointRules, func(i, j int) bool {
			return pointRules[i].Priority > pointRules[j].Priority
		})
	}

	sort.Slice(snap.scheduleRules, func(i, j int) bool {
		return snap.scheduleRules[i].Priority > snap.scheduleRules[j].Priority
	})

	return snap
}

func (s *RuleSnapshot) GetRulesByIOPoint(pointID string) []*Rule {
	if s == nil || s.byIOPoint == nil {
		return nil
	}
	return s.byIOPoint[pointID]
}

func (s *RuleSnapshot) GetScheduleRules() []*Rule {
	if s == nil || s.scheduleRules == nil {
		return nil
	}
	return s.scheduleRules
}

func (s *RuleSnapshot) GetRule(ruleID string) (*Rule, bool) {
	if s == nil || s.allRules == nil {
		return nil, false
	}
	r, ok := s.allRules[ruleID]
	return r, ok
}

func (s *RuleSnapshot) GetTimeRangeRules() []*Rule {
	if s == nil || len(s.allRules) == 0 {
		return nil
	}
	var out []*Rule
	for _, r := range s.allRules {
		if r == nil || !r.IsEnabled {
			continue
		}
		for _, c := range r.Conditions {
			if c.Type == ConditionTypeTimeRange {
				out = append(out, r)
				break
			}
		}
	}
	return out
}
