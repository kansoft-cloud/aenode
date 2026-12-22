package automation

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type StateReader interface {
	Get(pointID string) (any, bool)
}

func EvaluateCondition(cond Condition, reader StateReader) bool {
	cType := strings.ToLower(strings.TrimSpace(cond.Type))
	if cType == ConditionTypeTimeRange {
		return EvaluateTimeRange(cond, time.Now())
	}
	if cType == ConditionTypeSchedule {
		val := cond.Value
		if val == nil && cond.Schedule != nil {
			val = cond.Schedule
		}
		spec, err := ParseScheduleSpec(val)
		if err != nil {
			return false
		}
		return IsScheduleDue(spec, time.Now(), time.Time{})
	}

	if reader == nil {
		return false
	}
	actualVal, ok := reader.Get(cond.TargetID)
	if !ok || actualVal == nil {
		return false
	}
	op := strings.ToLower(strings.TrimSpace(cond.Operator))
	if op == OpChanged {
		return true
	}
	return compareValues(actualVal, op, cond.Value)
}

// EvaluateTimeRange checks if a given time falls within the condition's days and start/end time.
// Supports overnight ranges (e.g., 22:00 to 05:00).
func EvaluateTimeRange(cond Condition, now time.Time) bool {
	// 1. Day of week check (1=Mon, 7=Sun)
	if len(cond.Days) > 0 {
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		dayMatched := false
		for _, d := range cond.Days {
			if d == weekday {
				dayMatched = true
				break
			}
		}
		if !dayMatched {
			return false
		}
	}

	// 2. Time of day check (HH:MM)
	if cond.StartTime == "" || cond.EndTime == "" {
		return true
	}

	startMin := parseMinutes(cond.StartTime)
	endMin := parseMinutes(cond.EndTime)
	nowMin := now.Hour()*60 + now.Minute()

	if startMin <= endMin {
		// Same day window: e.g. 08:00 -> 17:00
		return nowMin >= startMin && nowMin <= endMin
	}

	// Overnight window: e.g. 22:00 -> 05:00
	return nowMin >= startMin || nowMin <= endMin
}

// isOnceLikeSchedule returns true for explicit "once" schedules or "cron" schedules
// with no weekdays selected (which execute once at the nearest future HH:MM).
func isOnceLikeSchedule(spec ScheduleSpec) bool {
	mode := strings.ToLower(strings.TrimSpace(spec.Mode))
	if mode == ScheduleModeOnce {
		return true
	}
	return mode == ScheduleModeCron && len(spec.Days) == 0 && strings.TrimSpace(spec.At) != ""
}

// NextOccurrenceForTime returns the nearest future local timestamp for HH:MM after now.
func NextOccurrenceForTime(hhmm string, now time.Time) time.Time {
	parts := strings.Split(strings.TrimSpace(hhmm), ":")
	h, m := 0, 0
	if len(parts) == 2 {
		h, _ = strconv.Atoi(parts[0])
		m, _ = strconv.Atoi(parts[1])
	}
	candidate := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
	if !candidate.After(now) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate
}

// IsScheduleDue checks if a rule schedule is due to fire at the current time.
func IsScheduleDue(spec ScheduleSpec, now time.Time, lastFired time.Time) bool {
	mode := strings.ToLower(strings.TrimSpace(spec.Mode))
	switch mode {
	case ScheduleModeCron:
		if len(spec.Days) == 0 && strings.TrimSpace(spec.At) != "" {
			if !lastFired.IsZero() {
				return false
			}
			atTime, err := time.Parse(time.RFC3339, spec.At)
			if err != nil {
				return false
			}
			return !now.Before(atTime) && now.Sub(atTime) <= 60*time.Second
		}

		// Check Day of week (1=Mon, 7=Sun)
		if len(spec.Days) > 0 {
			weekday := int(now.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			dayMatched := false
			for _, d := range spec.Days {
				if d == weekday {
					dayMatched = true
					break
				}
			}
			if !dayMatched {
				return false
			}
		}

		// Check Time
		targetMin := parseMinutes(spec.Time)
		nowMin := now.Hour()*60 + now.Minute()
		if nowMin != targetMin {
			return false
		}

		// Deduplication: do not re-fire within the same minute
		if !lastFired.IsZero() && sameMinute(now, lastFired) {
			return false
		}
		return true

	case ScheduleModeInterval:
		if spec.IntervalSec <= 0 {
			return false
		}

		// Optional window restriction
		if spec.StartTime != "" && spec.EndTime != "" {
			timeCond := Condition{StartTime: spec.StartTime, EndTime: spec.EndTime}
			if !EvaluateTimeRange(timeCond, now) {
				return false
			}
		}

		if lastFired.IsZero() {
			return false
		}
		return now.Sub(lastFired) >= time.Duration(spec.IntervalSec)*time.Second

	case ScheduleModeOnce:
		if !lastFired.IsZero() {
			return false
		}
		if strings.TrimSpace(spec.At) != "" {
			atTime, err := time.Parse(time.RFC3339, spec.At)
			if err != nil {
				return false
			}
			return !now.Before(atTime) && now.Sub(atTime) <= 60*time.Second
		}
		if strings.TrimSpace(spec.Time) != "" {
			targetMin := parseMinutes(spec.Time)
			nowMin := now.Hour()*60 + now.Minute()
			return nowMin == targetMin
		}
		return false

	default:
		return false
	}
}

// IsScheduleOnceMissed returns true when a once schedule (or one-shot cron without days)
// with an RFC3339 `at` timestamp has passed its 60s execution window without firing.
func IsScheduleOnceMissed(spec ScheduleSpec, now time.Time, lastFired time.Time) bool {
	if !lastFired.IsZero() {
		return false
	}
	if !isOnceLikeSchedule(spec) {
		return false
	}
	if strings.TrimSpace(spec.At) == "" {
		return false
	}
	atTime, err := time.Parse(time.RFC3339, spec.At)
	if err != nil {
		return false
	}
	return now.Sub(atTime) > 60*time.Second
}

func parseMinutes(hhmm string) int {
	parts := strings.Split(hhmm, ":")
	if len(parts) != 2 {
		return 0
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return h*60 + m
}

func sameMinute(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2 && t1.Hour() == t2.Hour() && t1.Minute() == t2.Minute()
}

func compareValues(actual any, op string, expected any) bool {
	if actual == nil && expected == nil {
		return op == OpEq || op == OpLte || op == OpGte
	}
	if actual == nil || expected == nil {
		return op == OpNeq
	}

	// 1. Try numeric comparison
	actNum, actIsNum := toFloat64(actual)
	expNum, expIsNum := toFloat64(expected)
	if actIsNum && expIsNum {
		const epsilon = 1e-9
		diff := actNum - expNum
		switch op {
		case OpEq:
			return math.Abs(diff) < epsilon
		case OpNeq:
			return math.Abs(diff) >= epsilon
		case OpGt:
			return diff > epsilon
		case OpGte:
			return diff > -epsilon
		case OpLt:
			return diff < -epsilon
		case OpLte:
			return diff < epsilon
		default:
			return false
		}
	}

	// 2. Try boolean comparison
	actBool, actIsBool := toBool(actual)
	expBool, expIsBool := toBool(expected)
	if actIsBool && expIsBool {
		switch op {
		case OpEq:
			return actBool == expBool
		case OpNeq:
			return actBool != expBool
		default:
			return false
		}
	}

	// 3. Fallback to string comparison
	actStr := fmt.Sprintf("%v", actual)
	expStr := fmt.Sprintf("%v", expected)
	switch op {
	case OpEq:
		return actStr == expStr
	case OpNeq:
		return actStr != expStr
	case OpGt:
		return actStr > expStr
	case OpGte:
		return actStr >= expStr
	case OpLt:
		return actStr < expStr
	case OpLte:
		return actStr <= expStr
	default:
		return false
	}
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint64:
		return float64(n), true
	case uint32:
		return float64(n), true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func toBool(v any) (bool, bool) {
	switch b := v.(type) {
	case bool:
		return b, true
	case int:
		return b != 0, true
	case float64:
		return b != 0, true
	case string:
		s := strings.ToLower(strings.TrimSpace(b))
		if s == "true" || s == "1" || s == "on" {
			return true, true
		}
		if s == "false" || s == "0" || s == "off" {
			return false, true
		}
		return false, false
	default:
		return false, false
	}
}
