package automation

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

// Supported Trigger Types
const (
	TriggerTypeIOPointChange = "io_point_change"
	TriggerTypeSchedule      = "schedule"
)

// Supported Action Types
const (
	ActionTypeIOWrite          = "iopoint_write"
	ActionTypeDeviceControl    = "device_control"
	ActionTypeDelay            = "delay"
	ActionTypeRunScene         = "run_scene"
	ActionTypeWaitForCondition = "wait_for_condition"
)

// Supported Condition Types
const (
	ConditionTypeIOPoint   = "io_point"
	ConditionTypeDevice    = "device"
	ConditionTypeTimeRange = "time_range"
	ConditionTypeSchedule  = "schedule"
)

// Supported Schedule Modes
const (
	ScheduleModeCron     = "cron"
	ScheduleModeInterval = "interval"
	ScheduleModeOnce     = "once"
)

// Supported Condition Logic
const (
	ConditionLogicAnd = "and"
	ConditionLogicOr  = "or"
)

// Supported Comparison Operators
const (
	OpEq      = "eq"
	OpNeq     = "neq"
	OpGt      = "gt"
	OpGte     = "gte"
	OpLt      = "lt"
	OpLte     = "lte"
	OpChanged = "changed"
)

var (
	ErrRuleNameRequired        = errors.New("rule name is required")
	ErrRuleConditionsRequired  = errors.New("at least one condition is required")
	ErrTriggerTargetRequired   = errors.New("trigger target_id is required")
	ErrTriggerOpInvalid        = errors.New("invalid trigger operator")
	ErrTriggerTypeInvalid      = errors.New("invalid trigger type")
	ErrConditionTargetRequired = errors.New("condition target_id is required")
	ErrConditionOpInvalid      = errors.New("invalid condition operator")
	ErrConditionTypeInvalid    = errors.New("invalid condition type")
	ErrTimeRangeInvalid        = errors.New("invalid time range: start_time and end_time required (HH:MM)")
	ErrActionTargetRequired    = errors.New("action target_id is required")
	ErrActionTypeInvalid       = errors.New("invalid action type")
	ErrDelayDurationInvalid    = errors.New("delay duration must be greater than zero")
	ErrWaitConditionInvalid    = errors.New("wait_for_condition requires at least one condition")
	ErrWaitTimeoutInvalid      = errors.New("wait_for_condition timeout must be greater than zero")
	ErrConditionLogicInvalid   = errors.New("condition_logic must be 'and' or 'or'")
	ErrWaitConditionTimeout    = errors.New("wait_for_condition timed out")
	ErrScheduleSpecInvalid     = errors.New("invalid schedule specification")
	ErrScheduleMultipleInAnd   = errors.New("only one schedule condition is allowed when condition_logic is 'and'")
	ErrScheduleOnceInPast      = errors.New("once schedule time must be in the future")
	ErrScheduleNotAllowedInWait = errors.New("schedule condition is not allowed in wait_for_condition")
	ErrRuleNotFound            = errors.New("rule not found")
	ErrInvalidRuleOrderIDs     = errors.New("invalid rule order ids")
	ErrSceneNameRequired       = errors.New("scene name is required")
	ErrSceneNotFound           = errors.New("scene not found")
	ErrInvalidSceneOrderIDs    = errors.New("invalid scene order ids")
	ErrSceneAlreadyRunning     = errors.New("scene is already running")
	ErrSceneNotRunning         = errors.New("scene is not running")
	ErrSceneInUse              = errors.New("scene is in use by automation rules")
	ErrDeviceDisabled          = errors.New("device is disabled")
	ErrDevicePointUnresolved   = errors.New("device has no eligible io point")
)

var validTriggerOps = map[string]bool{
	OpEq:      true,
	OpNeq:     true,
	OpGt:      true,
	OpGte:     true,
	OpLt:      true,
	OpLte:     true,
	OpChanged: true,
}

var validConditionOps = map[string]bool{
	OpEq:      true,
	OpNeq:     true,
	OpGt:      true,
	OpGte:     true,
	OpLt:      true,
	OpLte:     true,
	OpChanged: true,
}

var timeFormatRegex = regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)$`)

type ScheduleSpec struct {
	Mode        string `json:"mode"`                  // "cron" | "interval" | "once"
	Time        string `json:"time,omitempty"`         // "06:30" (for cron mode)
	Days        []int  `json:"days,omitempty"`         // 1..7 (1=Monday, 7=Sunday)
	IntervalSec int    `json:"interval_sec,omitempty"` // Seconds for interval mode
	StartTime   string `json:"start_time,omitempty"`   // "08:00"
	EndTime     string `json:"end_time,omitempty"`     // "17:00"
	At          string `json:"at,omitempty"`           // RFC3339 for once mode
}

type Trigger struct {
	Type      string        `json:"type"`                // "io_point_change" | "schedule"
	TargetID  string        `json:"target_id,omitempty"` // io_point_id
	Operator  string        `json:"operator,omitempty"`  // "eq", "gt", ...
	Value     any           `json:"value,omitempty"`     // Target threshold/value or ScheduleSpec
	Schedule  *ScheduleSpec `json:"schedule,omitempty"`
	StartTime *string       `json:"start_time,omitempty"`
	EndTime   *string       `json:"end_time,omitempty"`
}

type NamedRef struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role,omitempty"`
	DataType string `json:"data_type,omitempty"`
	Unit     string `json:"unit,omitempty"`
	Config   string `json:"config,omitempty"`
}

type Condition struct {
	Type      string        `json:"type,omitempty"`        // "io_point" (default) | "device" | "time_range" | "schedule"
	TargetID  string        `json:"target_id,omitempty"`   // io_point_id or device_id
	PointID   string        `json:"point_id,omitempty"`    // optional explicit io_point_id for type="device"
	Target    *NamedRef     `json:"target,omitempty"`      // Embedded point target object {id, name}
	Device    *NamedRef     `json:"device,omitempty"`      // Embedded device object {id, name} for type="device"
	Operator  string        `json:"operator,omitempty"`    // "eq", "gt", "changed", ...
	Value     any           `json:"value,omitempty"`       // Target threshold/value or ScheduleSpec
	Schedule  *ScheduleSpec `json:"schedule,omitempty"`    // For type="schedule"
	StartTime string        `json:"start_time,omitempty"`  // "HH:MM"
	EndTime   string        `json:"end_time,omitempty"`    // "HH:MM"
	Days      []int         `json:"days,omitempty"`        // 1..7
}

type Action struct {
	Type            string      `json:"type"`                     // "iopoint_write", "device_control", "delay", "run_scene", "wait_for_condition"
	TargetID        string      `json:"target_id,omitempty"`      // io_point_id, device_id, or scene_id
	PointID         string      `json:"point_id,omitempty"`       // optional explicit io_point_id for type="device_control"
	Target          *NamedRef   `json:"target,omitempty"`         // Embedded point target object {id, name}
	Device          *NamedRef   `json:"device,omitempty"`         // Embedded device object {id, name} for type="device_control"
	Scene           *NamedRef   `json:"scene,omitempty"`          // Embedded scene object {id, name} for run_scene
	Value           any         `json:"value,omitempty"`          // Value to write (boolean, number, string)
	DurationSec     float64     `json:"duration_sec,omitempty"`    // Delay or Timeout in seconds (supports sub-second precision, min 0.001s)
	ContinueOnError bool        `json:"continue_on_error"`        // Continue next actions if this action fails
	Conditions      []Condition `json:"conditions,omitempty"`      // Conditions for wait_for_condition
	ConditionLogic  string      `json:"condition_logic,omitempty"` // "and" | "or"
}

type ServerTimeInfo struct {
	Time     string `json:"time"`
	Timezone string `json:"timezone"`
	Offset   string `json:"offset"`
}

type RuleLiveState struct {
	Status        string            `json:"status"`
	ConditionsMet []bool            `json:"conditions_met,omitempty"`
	PulseIndices  []int             `json:"pulse_indices,omitempty"`
	AllMet        bool              `json:"all_met"`
	ActiveStep    int               `json:"active_step,omitempty"`
	Steps         []SceneStepState  `json:"steps,omitempty"`
	SceneStates   map[string]string `json:"scene_states,omitempty"`
	Timestamp     string            `json:"timestamp"`
}

type RuleStatusEvent struct {
	RuleID        string           `json:"rule_id"`
	Status        string           `json:"status"`
	ConditionsMet []bool           `json:"conditions_met,omitempty"`
	PulseIndices  []int            `json:"pulse_indices,omitempty"`
	AllMet        bool             `json:"all_met"`
	ActiveStep    int              `json:"active_step,omitempty"`
	Steps         []SceneStepState `json:"steps,omitempty"`
	Timestamp     string           `json:"timestamp"`
}

type Rule struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	IsEnabled      bool              `json:"is_enabled"`
	Priority       int               `json:"priority"`
	CooldownSec    int               `json:"cooldown_sec"`
	DisplayOrder   int               `json:"display_order"`
	ConditionLogic string            `json:"condition_logic"`
	Conditions     []Condition       `json:"conditions"`
	Actions        []Action          `json:"actions"`
	LiveState      *RuleLiveState    `json:"live_state,omitempty"`
	ScheduleStates map[string]string `json:"-"`
	CreatedAt      string            `json:"created_at"`
	UpdatedAt      string            `json:"updated_at"`
}

type UpdateRuleOrderInput struct {
	RuleIDs []string `json:"rule_ids"`
}

type CreateRuleInput struct {
	Name           string      `json:"name"`
	IsEnabled      *bool       `json:"is_enabled,omitempty"`
	Priority       *int        `json:"priority,omitempty"`
	CooldownSec    *int        `json:"cooldown_sec,omitempty"`
	ConditionLogic string      `json:"condition_logic,omitempty"`
	Conditions     []Condition `json:"conditions"`
	Actions        []Action    `json:"actions"`
}

type UpdateRuleInput struct {
	Name           *string      `json:"name,omitempty"`
	IsEnabled      *bool        `json:"is_enabled,omitempty"`
	Priority       *int         `json:"priority,omitempty"`
	CooldownSec    *int         `json:"cooldown_sec,omitempty"`
	ConditionLogic *string      `json:"condition_logic,omitempty"`
	Conditions     *[]Condition `json:"conditions,omitempty"`
	Actions        *[]Action    `json:"actions,omitempty"`
}

type Scene struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Actions        []Action       `json:"actions"`
	ResumeOnReboot bool           `json:"resume_on_reboot"`
	ResumeDelaySec int            `json:"resume_delay_sec"`
	DisplayOrder   int            `json:"display_order"`
	IsRunning      bool           `json:"is_running"`
	IsPaused       bool           `json:"is_paused"`
	CurrentStep    int            `json:"current_step"`
	RemainingSec   *int           `json:"remaining_sec,omitempty"`
	StartedAt      *string        `json:"started_at,omitempty"`
	LastRun        *SceneRunState `json:"last_run,omitempty"`
	CreatedAt      string         `json:"created_at"`
	UpdatedAt      string         `json:"updated_at"`
}

type UpdateSceneOrderInput struct {
	SceneIDs []string `json:"scene_ids"`
}

type CreateSceneInput struct {
	Name           string   `json:"name"`
	Actions        []Action `json:"actions"`
	ResumeOnReboot *bool    `json:"resume_on_reboot,omitempty"`
	ResumeDelaySec *int     `json:"resume_delay_sec,omitempty"`
}

type UpdateSceneInput struct {
	Name           *string   `json:"name,omitempty"`
	Actions        *[]Action `json:"actions,omitempty"`
	ResumeOnReboot *bool     `json:"resume_on_reboot,omitempty"`
	ResumeDelaySec *int      `json:"resume_delay_sec,omitempty"`
}

const (
	SceneStepPending = "pending"
	SceneStepRunning = "running"
	SceneStepPaused  = "paused"
	SceneStepSuccess = "success"
	SceneStepFailed  = "failed"
	SceneStepStopped = "stopped"
)

type SceneStepState struct {
	Step         int    `json:"step"`
	Status       string `json:"status"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	TargetName   string `json:"target_name,omitempty"`
}

type SceneRunState struct {
	Status       string           `json:"status"` // "running", "paused", "completed", "stopped", "error"
	CurrentStep  int              `json:"current_step"`
	TotalSteps   int              `json:"total_steps"`
	RemainingSec *int             `json:"remaining_sec,omitempty"`
	StartedAt    string           `json:"started_at,omitempty"`
	FinishedAt   string           `json:"finished_at,omitempty"`
	DurationMs   int64            `json:"duration_ms,omitempty"`
	Error        *string          `json:"error,omitempty"`
	Steps        []SceneStepState `json:"steps,omitempty"`
}

type SceneStepError struct {
	Step       int    `json:"step"`
	Code       string `json:"code,omitempty"`
	TargetName string `json:"target_name,omitempty"`
	Message    string `json:"message"`
}

type SceneStatusEvent struct {
	SceneID      string           `json:"scene_id"`
	SceneName    string           `json:"scene_name"`
	Status       string           `json:"status"` // "started", "step", "paused", "resumed", "completed", "stopped", "error"
	CurrentStep  int              `json:"current_step"`
	TotalSteps   int              `json:"total_steps"`
	RemainingSec *int             `json:"remaining_sec,omitempty"`
	Error        *string          `json:"error,omitempty"`
	StepErrors   []SceneStepError `json:"step_errors,omitempty"`
	Steps        []SceneStepState `json:"steps,omitempty"`
	StartedAt    string           `json:"started_at,omitempty"`
	FinishedAt   string           `json:"finished_at,omitempty"`
	DurationMs   int64            `json:"duration_ms,omitempty"`
	Timestamp    string           `json:"timestamp"`
}

type ExecutionLog struct {
	ID          string `json:"id"`
	RuleID      string `json:"rule_id"`
	RuleName    string `json:"rule_name"`
	Status      string `json:"status"` // "fired", "skipped", "error"
	Reason      string `json:"reason,omitempty"`
	Depth       int    `json:"depth"`
	DurationMs  int64  `json:"duration_ms"`
	TriggeredAt string `json:"triggered_at"`
}

func ParseScheduleSpec(val any) (ScheduleSpec, error) {
	var spec ScheduleSpec
	if val == nil {
		return spec, ErrScheduleSpecInvalid
	}

	switch v := val.(type) {
	case ScheduleSpec:
		return v, nil
	case *ScheduleSpec:
		if v == nil {
			return spec, ErrScheduleSpecInvalid
		}
		return *v, nil
	}

	bytes, err := json.Marshal(val)
	if err != nil {
		return spec, fmt.Errorf("%w: marshal value failed", ErrScheduleSpecInvalid)
	}

	if err := json.Unmarshal(bytes, &spec); err != nil {
		return spec, fmt.Errorf("%w: unmarshal spec failed", ErrScheduleSpecInvalid)
	}

	return spec, nil
}

func ValidateScheduleSpec(s ScheduleSpec) error {
	mode := strings.ToLower(strings.TrimSpace(s.Mode))
	switch mode {
	case ScheduleModeCron:
		if !timeFormatRegex.MatchString(s.Time) {
			return fmt.Errorf("%w: time format must be HH:MM", ErrScheduleSpecInvalid)
		}
		for _, d := range s.Days {
			if d < 1 || d > 7 {
				return fmt.Errorf("%w: day must be between 1 and 7", ErrScheduleSpecInvalid)
			}
		}
	case ScheduleModeInterval:
		if s.IntervalSec <= 0 {
			return fmt.Errorf("%w: interval_sec must be positive", ErrScheduleSpecInvalid)
		}
		if s.StartTime != "" && !timeFormatRegex.MatchString(s.StartTime) {
			return fmt.Errorf("%w: start_time format must be HH:MM", ErrScheduleSpecInvalid)
		}
		if s.EndTime != "" && !timeFormatRegex.MatchString(s.EndTime) {
			return fmt.Errorf("%w: end_time format must be HH:MM", ErrScheduleSpecInvalid)
		}
	case ScheduleModeOnce:
		if strings.TrimSpace(s.At) == "" && strings.TrimSpace(s.Time) != "" {
			if !timeFormatRegex.MatchString(s.Time) {
				return fmt.Errorf("%w: time format must be HH:MM", ErrScheduleSpecInvalid)
			}
		} else {
			if strings.TrimSpace(s.At) == "" {
				return fmt.Errorf("%w: at timestamp or time required for once mode", ErrScheduleSpecInvalid)
			}
			if _, err := time.Parse(time.RFC3339, s.At); err != nil {
				return fmt.Errorf("%w: at must be RFC3339 format: %v", ErrScheduleSpecInvalid, err)
			}
		}
	default:
		return fmt.Errorf("%w: unsupported mode %q", ErrScheduleSpecInvalid, s.Mode)
	}
	return nil
}

func ValidateTrigger(t *Trigger) error {
	if t == nil {
		return ErrTriggerTypeInvalid
	}
	tType := strings.ToLower(strings.TrimSpace(t.Type))
	switch tType {
	case TriggerTypeIOPointChange:
		if strings.TrimSpace(t.TargetID) == "" {
			return ErrTriggerTargetRequired
		}
		tOp := strings.ToLower(strings.TrimSpace(t.Operator))
		if !validTriggerOps[tOp] {
			return ErrTriggerOpInvalid
		}
	case TriggerTypeSchedule:
		val := t.Value
		if val == nil && t.Schedule != nil {
			val = t.Schedule
		}
		spec, err := ParseScheduleSpec(val)
		if err != nil {
			return err
		}
		if err := ValidateScheduleSpec(spec); err != nil {
			return err
		}
		t.Value = spec
		t.Schedule = &spec
	default:
		return ErrTriggerTypeInvalid
	}
	return nil
}

func getConditionScheduleSpec(c Condition) (ScheduleSpec, error) {
	val := c.Value
	if val == nil && c.Schedule != nil {
		val = c.Schedule
	}
	return ParseScheduleSpec(val)
}

func NormalizeConditionLogic(logic string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(logic))
	if normalized == "" {
		return ConditionLogicAnd, nil
	}
	if normalized != ConditionLogicAnd && normalized != ConditionLogicOr {
		return "", ErrConditionLogicInvalid
	}
	return normalized, nil
}

func ValidateRuleConditions(logic string, conditions []Condition) error {
	normalized, err := NormalizeConditionLogic(logic)
	if err != nil {
		return err
	}
	scheduleCount := 0
	for _, cond := range conditions {
		if err := ValidateCondition(cond); err != nil {
			return err
		}
		if strings.ToLower(strings.TrimSpace(cond.Type)) == ConditionTypeSchedule {
			scheduleCount++
		}
	}
	if normalized == ConditionLogicAnd && scheduleCount > 1 {
		return ErrScheduleMultipleInAnd
	}
	return nil
}

func ValidateOnceSchedulesNotInPast(conditions []Condition, now time.Time) error {
	for _, cond := range conditions {
		if strings.ToLower(strings.TrimSpace(cond.Type)) != ConditionTypeSchedule {
			continue
		}
		spec, err := getConditionScheduleSpec(cond)
		if err != nil {
			return err
		}
		if strings.ToLower(strings.TrimSpace(spec.Mode)) != ScheduleModeOnce {
			continue
		}
		if strings.TrimSpace(spec.At) == "" {
			continue
		}
		atTime, err := time.Parse(time.RFC3339, spec.At)
		if err != nil {
			return fmt.Errorf("%w: at must be RFC3339 format: %v", ErrScheduleSpecInvalid, err)
		}
		if !atTime.After(now) {
			return ErrScheduleOnceInPast
		}
	}
	return nil
}

func ValidateCondition(c Condition) error {
	cType := strings.ToLower(strings.TrimSpace(c.Type))
	if cType == "" || cType == ConditionTypeIOPoint || cType == ConditionTypeDevice {
		if strings.TrimSpace(c.TargetID) == "" {
			return ErrConditionTargetRequired
		}
		cOp := strings.ToLower(strings.TrimSpace(c.Operator))
		if !validConditionOps[cOp] {
			return ErrConditionOpInvalid
		}
		return nil
	}

	if cType == ConditionTypeTimeRange {
		if !timeFormatRegex.MatchString(c.StartTime) || !timeFormatRegex.MatchString(c.EndTime) {
			return ErrTimeRangeInvalid
		}
		for _, d := range c.Days {
			if d < 1 || d > 7 {
				return ErrTimeRangeInvalid
			}
		}
		return nil
	}

	if cType == ConditionTypeSchedule {
		spec, err := getConditionScheduleSpec(c)
		if err != nil {
			return err
		}
		return ValidateScheduleSpec(spec)
	}

	return ErrConditionTypeInvalid
}

func (a Action) DelayDuration() time.Duration {
	if math.IsNaN(a.DurationSec) || math.IsInf(a.DurationSec, 0) || a.DurationSec <= 0 {
		return 0
	}
	ms := int64(math.Round(a.DurationSec * 1000))
	if ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

func ValidateAction(a Action) error {
	aType := strings.ToLower(strings.TrimSpace(a.Type))
	switch aType {
	case ActionTypeIOWrite, ActionTypeDeviceControl:
		if strings.TrimSpace(a.TargetID) == "" {
			return ErrActionTargetRequired
		}
	case ActionTypeDelay:
		if a.DelayDuration() < time.Millisecond {
			return ErrDelayDurationInvalid
		}
	case ActionTypeRunScene:
		if strings.TrimSpace(a.TargetID) == "" {
			return ErrActionTargetRequired
		}
	case ActionTypeWaitForCondition:
		if math.IsNaN(a.DurationSec) || math.IsInf(a.DurationSec, 0) || a.DurationSec <= 0 {
			return ErrWaitTimeoutInvalid
		}
		if len(a.Conditions) == 0 {
			return ErrWaitConditionInvalid
		}
		logic := strings.ToLower(strings.TrimSpace(a.ConditionLogic))
		if logic != "" && logic != "and" && logic != "or" {
			return ErrConditionLogicInvalid
		}
		for _, c := range a.Conditions {
			if strings.ToLower(strings.TrimSpace(c.Type)) == ConditionTypeSchedule {
				return ErrScheduleNotAllowedInWait
			}
			if err := ValidateCondition(c); err != nil {
				return err
			}
		}
	default:
		return ErrActionTypeInvalid
	}
	return nil
}

func ValidateScene(s Scene) error {
	if strings.TrimSpace(s.Name) == "" {
		return ErrSceneNameRequired
	}
	for _, act := range s.Actions {
		if err := ValidateAction(act); err != nil {
			return err
		}
	}
	return nil
}
