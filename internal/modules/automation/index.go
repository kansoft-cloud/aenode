package automation

import (
	"context"
	"sort"
	"strings"
)

type AutomationSnapshot struct {
	byIOPoint           map[string][]*Automation
	scheduleAutomations []*Automation
	allAutomations      map[string]*Automation
}

func NewAutomationSnapshot() *AutomationSnapshot {
	return &AutomationSnapshot{
		byIOPoint:           make(map[string][]*Automation),
		scheduleAutomations: make([]*Automation, 0),
		allAutomations:      make(map[string]*Automation),
	}
}

func BuildSnapshot(automations []*Automation) *AutomationSnapshot {
	return BuildSnapshotWithResolver(context.Background(), automations, nil)
}

func BuildSnapshotWithResolver(ctx context.Context, automations []*Automation, resolver DeviceResolver) *AutomationSnapshot {
	snap := NewAutomationSnapshot()

	for _, auto := range automations {
		if auto == nil {
			continue
		}
		snap.allAutomations[auto.ID] = auto
		if !auto.IsEnabled {
			continue
		}

		pointSeen := make(map[string]bool)
		hasSchedule := false

		for _, trig := range auto.Triggers {
			tType := strings.ToLower(strings.TrimSpace(trig.Type))
			switch tType {
			case TriggerTypeSchedule:
				hasSchedule = true
			case TriggerTypeIOPoint, TriggerTypeIOPointChange, "":
				if trig.TargetID != "" && !pointSeen[trig.TargetID] {
					pointSeen[trig.TargetID] = true
					snap.byIOPoint[trig.TargetID] = append(snap.byIOPoint[trig.TargetID], auto)
				}
			case TriggerTypeDevice:
				pointID, err := ResolveConditionPointForIndex(ctx, resolver, Condition{
					Type:     ConditionTypeDevice,
					TargetID: trig.TargetID,
					PointID:  trig.PointID,
				})
				if err == nil && pointID != "" && !pointSeen[pointID] {
					pointSeen[pointID] = true
					snap.byIOPoint[pointID] = append(snap.byIOPoint[pointID], auto)
				}
			}
		}

		if hasSchedule {
			snap.scheduleAutomations = append(snap.scheduleAutomations, auto)
		}
	}

	for _, list := range snap.byIOPoint {
		sort.Slice(list, func(i, j int) bool {
			return list[i].DisplayOrder < list[j].DisplayOrder
		})
	}
	sort.Slice(snap.scheduleAutomations, func(i, j int) bool {
		return snap.scheduleAutomations[i].DisplayOrder < snap.scheduleAutomations[j].DisplayOrder
	})

	return snap
}

func (s *AutomationSnapshot) GetAutomationsByIOPoint(pointID string) []*Automation {
	if s == nil || s.byIOPoint == nil {
		return nil
	}
	return s.byIOPoint[pointID]
}

func (s *AutomationSnapshot) GetScheduleAutomations() []*Automation {
	if s == nil || s.scheduleAutomations == nil {
		return nil
	}
	return s.scheduleAutomations
}

func (s *AutomationSnapshot) GetAutomation(id string) (*Automation, bool) {
	if s == nil || s.allAutomations == nil {
		return nil, false
	}
	a, ok := s.allAutomations[id]
	return a, ok
}
