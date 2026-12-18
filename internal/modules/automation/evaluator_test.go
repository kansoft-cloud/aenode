package automation

import (
	"testing"
	"time"
)

type mockStateReader struct {
	states map[string]any
}

func (m *mockStateReader) Get(pointID string) (any, bool) {
	val, ok := m.states[pointID]
	return val, ok
}

func TestEvaluateTrigger(t *testing.T) {
	tests := []struct {
		name       string
		trigger    Trigger
		currentVal any
		expected   bool
	}{
		{
			name: "schedule trigger always returns true on trigger event",
			trigger: Trigger{
				Type: TriggerTypeSchedule,
			},
			currentVal: nil,
			expected:   true,
		},
		{
			name: "numeric gt satisfied",
			trigger: Trigger{
				Type:     TriggerTypeIOPointChange,
				TargetID: "p1",
				Operator: OpGt,
				Value:    35.0,
			},
			currentVal: 36.5,
			expected:   true,
		},
		{
			name: "numeric gt not satisfied",
			trigger: Trigger{
				Type:     TriggerTypeIOPointChange,
				TargetID: "p1",
				Operator: OpGt,
				Value:    35.0,
			},
			currentVal: 34.0,
			expected:   false,
		},
		{
			name: "boolean eq true",
			trigger: Trigger{
				Type:     TriggerTypeIOPointChange,
				TargetID: "p2",
				Operator: OpEq,
				Value:    true,
			},
			currentVal: true,
			expected:   true,
		},
		{
			name: "boolean eq false from string 1/0",
			trigger: Trigger{
				Type:     TriggerTypeIOPointChange,
				TargetID: "p2",
				Operator: OpEq,
				Value:    "1",
			},
			currentVal: true,
			expected:   true,
		},
		{
			name: "op changed always true",
			trigger: Trigger{
				Type:     TriggerTypeIOPointChange,
				TargetID: "p3",
				Operator: OpChanged,
			},
			currentVal: "anything",
			expected:   true,
		},
		{
			name: "numeric string parsing comparison",
			trigger: Trigger{
				Type:     TriggerTypeIOPointChange,
				TargetID: "p4",
				Operator: OpLte,
				Value:    "100",
			},
			currentVal: 99.5,
			expected:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := EvaluateTrigger(tc.trigger, tc.currentVal)
			if res != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, res)
			}
		})
	}
}

func TestEvaluateCondition(t *testing.T) {
	reader := &mockStateReader{
		states: map[string]any{
			"temp_point": 38.2,
			"fan_switch": false,
			"str_status": "active",
		},
	}

	t.Run("state found and met", func(t *testing.T) {
		cond := Condition{
			TargetID: "temp_point",
			Operator: OpGte,
			Value:    38.0,
		}
		if !EvaluateCondition(cond, reader) {
			t.Errorf("expected condition to be true")
		}
	})

	t.Run("state found but not met", func(t *testing.T) {
		cond := Condition{
			TargetID: "fan_switch",
			Operator: OpEq,
			Value:    true,
		}
		if EvaluateCondition(cond, reader) {
			t.Errorf("expected condition to be false")
		}
	})

	t.Run("state not found in reader", func(t *testing.T) {
		cond := Condition{
			TargetID: "non_existent",
			Operator: OpEq,
			Value:    123,
		}
		if EvaluateCondition(cond, reader) {
			t.Errorf("expected missing state to evaluate to false")
		}
	})

	t.Run("nil reader", func(t *testing.T) {
		cond := Condition{
			TargetID: "temp_point",
			Operator: OpEq,
			Value:    38.2,
		}
		if EvaluateCondition(cond, nil) {
			t.Errorf("expected nil reader to evaluate to false")
		}
	})

	t.Run("time range condition dispatch", func(t *testing.T) {
		// 00:00 to 23:59 should always be true
		cond := Condition{
			Type:      ConditionTypeTimeRange,
			StartTime: "00:00",
			EndTime:   "23:59",
		}
		if !EvaluateCondition(cond, nil) {
			t.Errorf("expected time range condition to evaluate to true without reader")
		}
	})
}

func TestEvaluateTimeRange(t *testing.T) {
	// Thursday, Oct 15, 2026, 14:30:00
	thursday1430 := time.Date(2026, 10, 15, 14, 30, 0, 0, time.UTC)
	// Thursday is day 4 (Monday=1, Tuesday=2, Wednesday=3, Thursday=4, Friday=5, Saturday=6, Sunday=7)

	t.Run("same day window in range", func(t *testing.T) {
		cond := Condition{
			StartTime: "08:00",
			EndTime:   "17:00",
			Days:      []int{1, 2, 3, 4, 5},
		}
		if !EvaluateTimeRange(cond, thursday1430) {
			t.Errorf("expected time to be in range")
		}
	})

	t.Run("same day window outside hours", func(t *testing.T) {
		cond := Condition{
			StartTime: "08:00",
			EndTime:   "12:00",
		}
		if EvaluateTimeRange(cond, thursday1430) {
			t.Errorf("expected 14:30 to be outside 08:00-12:00")
		}
	})

	t.Run("day mismatch", func(t *testing.T) {
		cond := Condition{
			StartTime: "08:00",
			EndTime:   "17:00",
			Days:      []int{1, 2}, // Only Mon, Tue
		}
		if EvaluateTimeRange(cond, thursday1430) {
			t.Errorf("expected Thursday to not match days [1, 2]")
		}
	})

	t.Run("overnight window late night in range", func(t *testing.T) {
		lateNight := time.Date(2026, 10, 15, 23, 15, 0, 0, time.UTC)
		cond := Condition{
			StartTime: "22:00",
			EndTime:   "05:00",
		}
		if !EvaluateTimeRange(cond, lateNight) {
			t.Errorf("expected 23:15 to be in range 22:00-05:00")
		}
	})

	t.Run("overnight window early morning in range", func(t *testing.T) {
		earlyMorning := time.Date(2026, 10, 15, 4, 30, 0, 0, time.UTC)
		cond := Condition{
			StartTime: "22:00",
			EndTime:   "05:00",
		}
		if !EvaluateTimeRange(cond, earlyMorning) {
			t.Errorf("expected 04:30 to be in range 22:00-05:00")
		}
	})

	t.Run("overnight window daytime outside range", func(t *testing.T) {
		cond := Condition{
			StartTime: "22:00",
			EndTime:   "05:00",
		}
		if EvaluateTimeRange(cond, thursday1430) {
			t.Errorf("expected 14:30 to be outside overnight range 22:00-05:00")
		}
	})
}

func TestIsScheduleDue(t *testing.T) {
	// Thursday, Oct 15, 2026, 06:30:15
	thursday0630 := time.Date(2026, 10, 15, 6, 30, 15, 0, time.UTC)

	t.Run("cron mode match", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeCron,
			Time: "06:30",
			Days: []int{4}, // Thursday
		}
		if !IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected cron schedule to be due")
		}
	})

	t.Run("cron mode day mismatch", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeCron,
			Time: "06:30",
			Days: []int{1, 2, 3}, // Mon, Tue, Wed
		}
		if IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected cron schedule to not be due on day mismatch")
		}
	})

	t.Run("cron mode time mismatch", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeCron,
			Time: "07:00",
		}
		if IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected cron schedule to not be due on time mismatch")
		}
	})

	t.Run("cron mode deduplication in same minute", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeCron,
			Time: "06:30",
		}
		lastFired := time.Date(2026, 10, 15, 6, 30, 2, 0, time.UTC)
		if IsScheduleDue(spec, thursday0630, lastFired) {
			t.Errorf("expected deduplication to skip within same minute")
		}
	})

	t.Run("interval mode not due when lastFired is zero", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode:        ScheduleModeInterval,
			IntervalSec: 60,
		}
		if IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected interval schedule to wait 1 cycle when anchor is zero")
		}
	})

	t.Run("interval mode due after interval elapsed", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode:        ScheduleModeInterval,
			IntervalSec: 60,
		}
		lastFired := thursday0630.Add(-65 * time.Second)
		if !IsScheduleDue(spec, thursday0630, lastFired) {
			t.Errorf("expected interval schedule to be due after 65s")
		}
	})

	t.Run("interval mode not due before interval elapsed", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode:        ScheduleModeInterval,
			IntervalSec: 60,
		}
		lastFired := thursday0630.Add(-30 * time.Second)
		if IsScheduleDue(spec, thursday0630, lastFired) {
			t.Errorf("expected interval schedule to not be due after 30s")
		}
	})

	t.Run("interval mode restricted to window", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode:        ScheduleModeInterval,
			IntervalSec: 60,
			StartTime:   "08:00",
			EndTime:     "17:00",
		}
		if IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected interval schedule at 06:30 to be outside window 08:00-17:00")
		}
	})

	t.Run("once mode due within 60s window", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeOnce,
			At:   "2026-10-15T06:30:00Z",
		}
		if !IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected once schedule to be due within 60s window")
		}
	})

	t.Run("once mode missed after 60s window", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeOnce,
			At:   "2026-10-15T06:00:00Z",
		}
		if IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected once schedule past 60s window not to be due")
		}
		if !IsScheduleOnceMissed(spec, thursday0630, time.Time{}) {
			t.Errorf("expected IsScheduleOnceMissed to return true")
		}
	})

	t.Run("once mode not due before time reached", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeOnce,
			At:   "2026-10-15T07:00:00Z",
		}
		if IsScheduleDue(spec, thursday0630, time.Time{}) {
			t.Errorf("expected once schedule to not be due before target time")
		}
	})

	t.Run("once mode not due if already fired", func(t *testing.T) {
		spec := ScheduleSpec{
			Mode: ScheduleModeOnce,
			At:   "2026-10-15T06:00:00Z",
		}
		lastFired := thursday0630.Add(-5 * time.Minute)
		if IsScheduleDue(spec, thursday0630, lastFired) {
			t.Errorf("expected once schedule to not be due after having already fired")
		}
	})
}
