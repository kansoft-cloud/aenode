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
	TriggerTypeIOPoint       = "io_point"
	TriggerTypeDevice        = "device"
	TriggerTypeSchedule      = "schedule"
)

// Supported Action / Step Types
const (
	ActionTypeIOWrite          = "iopoint_write"
	ActionTypeDeviceControl    = "device_control"
	ActionTypeDelay            = "delay"
	ActionTypeRunScene         = "run_scene"
	ActionTypeStopScene        = "stop_scene"
	ActionTypeWaitForCondition = "wait_for_condition"
	StepTypeIf                 = "if"
)

// Supported Condition Types
const (
	ConditionTypeIOPoint   = "io_point"
	ConditionTypeDevice    = "device"
	ConditionTypeTimeRange = "time_range"
	ConditionTypeSchedule  = "schedule"
	ConditionTypeTrigger   = "trigger"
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

// Supported Concurrency Modes
const (
	ConcurrencyModeSingle  = "single"
	ConcurrencyModeRestart = "restart"
)

// Supported Wait Timeout Actions
const (
	WaitTimeoutStop     = "stop"
	WaitTimeoutContinue = "continue"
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

const MaxFlowNestingDepth = 3

var (
	ErrAutomationNameRequired     = errors.New("automation name is required")
	ErrAutomationTriggersRequired = errors.New("at least one trigger is required")
	ErrAutomationNotFound         = errors.New("automation not found")
	ErrAutomationModeInvalid      = errors.New("mode must be 'single' or 'restart'")
	ErrInvalidAutomationOrderIDs  = errors.New("invalid automation order ids")

	ErrTriggerTargetRequired     = errors.New("trigger target_id is required")
	ErrTriggerOpInvalid          = errors.New("invalid trigger operator")
	ErrTriggerTypeInvalid        = errors.New("invalid trigger type")
	ErrConditionTargetRequired   = errors.New("condition target_id is required")
	ErrConditionOpInvalid        = errors.New("invalid condition operator")
	ErrConditionTypeInvalid      = errors.New("invalid condition type")
	ErrTimeRangeInvalid          = errors.New("invalid time range: start_time and end_time required (HH:MM)")
	ErrActionTargetRequired      = errors.New("action target_id is required")
	ErrActionTypeInvalid         = errors.New("invalid action type")
	ErrDelayDurationInvalid      = errors.New("delay duration must be greater than zero")
	ErrWaitConditionInvalid      = errors.New("wait_for_condition requires at least one condition")
	ErrWaitTimeoutInvalid        = errors.New("wait_for_condition timeout must be greater than zero")
	ErrWaitTimeoutActionInvalid  = errors.New("wait_for_condition timeout_action must be 'stop' or 'continue'")
	ErrConditionLogicInvalid     = errors.New("condition_logic must be 'and' or 'or'")
	ErrWaitConditionTimeout      = errors.New("wait_for_condition timed out")
	ErrScheduleSpecInvalid       = errors.New("invalid schedule specification")
	ErrScheduleOnceInPast        = errors.New("once schedule time must be in the future")
	ErrScheduleNotAllowedInWait        = errors.New("schedule condition is not allowed in wait_for_condition")
	ErrScheduleNotAllowedInIf          = errors.New("schedule condition is not allowed in if branch")
	ErrTriggerConditionNotAllowedInWait = errors.New("trigger condition is not allowed in wait_for_condition")
	ErrTriggerRefNotFound              = errors.New("trigger condition references unknown trigger id")
	ErrIfBranchRequired          = errors.New("if step requires at least one branch")
	ErrIfBranchConditionRequired = errors.New("if branch requires at least one condition")
	ErrFlowNestingTooDeep        = errors.New("workflow nesting exceeds maximum depth of 3")

	ErrSceneNameRequired    = errors.New("scene name is required")
	ErrSceneNotFound        = errors.New("scene not found")
	ErrInvalidSceneOrderIDs = errors.New("invalid scene order ids")
	ErrSceneAlreadyRunning  = errors.New("scene is already running")
	ErrSceneNotRunning      = errors.New("scene is not running")
	ErrSceneInUse           = errors.New("scene is in use by automations")
	ErrDeviceDisabled       = errors.New("device is disabled")
	ErrDevicePointUnresolved = errors.New("device has no eligible io point")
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
	Mode        string `json:"mode"`                   // "cron" | "interval" | "once"
	Time        string `json:"time,omitempty"`         // "06:30" (for cron mode)
	Days        []int  `json:"days,omitempty"`         // 1..7 (1=Monday, 7=Sunday)
	IntervalSec int    `json:"interval_sec,omitempty"` // Seconds for interval mode
	StartTime   string `json:"start_time,omitempty"`   // "08:00"
	EndTime     string `json:"end_time,omitempty"`     // "17:00"
	At          string `json:"at,omitempty"`           // RFC3339 for once mode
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
	Type      string        `json:"type,omitempty"`       // "io_point" (default) | "device" | "time_range" | "schedule"
	TargetID  string        `json:"target_id,omitempty"`  // io_point_id or device_id
	PointID   string        `json:"point_id,omitempty"`   // optional explicit io_point_id for type="device"
	Target    *NamedRef     `json:"target,omitempty"`     // Embedded point target object {id, name}
	Device    *NamedRef     `json:"device,omitempty"`     // Embedded device object {id, name} for type="device"
	Operator  string        `json:"operator,omitempty"`   // "eq", "gt", "changed", ...
	Value     any           `json:"value,omitempty"`      // Target threshold/value or ScheduleSpec
	Schedule  *ScheduleSpec `json:"schedule,omitempty"`   // For type="schedule"
	StartTime string        `json:"start_time,omitempty"` // "HH:MM"
	EndTime   string        `json:"end_time,omitempty"`   // "HH:MM"
	Days      []int         `json:"days,omitempty"`       // 1..7
}

type Action struct {
	Type            string      `json:"type"`                     // "iopoint_write", "device_control", "delay", "run_scene", "stop_scene", "wait_for_condition"
	TargetID        string      `json:"target_id,omitempty"`      // io_point_id, device_id, or scene_id
	PointID         string      `json:"point_id,omitempty"`       // optional explicit io_point_id for type="device_control"
	Target          *NamedRef   `json:"target,omitempty"`         // Embedded point target object {id, name}
	Device          *NamedRef   `json:"device,omitempty"`         // Embedded device object {id, name} for type="device_control"
	Scene           *NamedRef   `json:"scene,omitempty"`          // Embedded scene object {id, name} for run_scene / stop_scene
	Value           any         `json:"value,omitempty"`          // Value to write (boolean, number, string)
	DurationSec     float64     `json:"duration_sec,omitempty"`   // Delay or Timeout in seconds (supports sub-second precision, min 0.001s)
	ContinueOnError bool        `json:"continue_on_error"`        // Continue next actions if this action fails
	Conditions      []Condition `json:"conditions,omitempty"`     // Conditions for wait_for_condition
	ConditionLogic  string      `json:"condition_logic,omitempty"` // "and" | "or"
	TimeoutAction   string      `json:"timeout_action,omitempty"`  // "stop" | "continue"
}

type AutomationTrigger struct {
	ID       string        `json:"id"`
	Name     string        `json:"name,omitempty"`
	Type     string        `json:"type"`               // "device" | "io_point" | "schedule"
	TargetID string        `json:"target_id,omitempty"`
	PointID  string        `json:"point_id,omitempty"`
	Target   *NamedRef     `json:"target,omitempty"`
	Device   *NamedRef     `json:"device,omitempty"`
	Operator string        `json:"operator,omitempty"` // "eq", "neq", "gt", "gte", "lt", "lte", "changed"
	Value    any           `json:"value,omitempty"`
	Schedule *ScheduleSpec `json:"schedule,omitempty"`
}

type FlowBranch struct {
	ID             string      `json:"id"`
	ConditionLogic string      `json:"condition_logic,omitempty"` // "and" | "or"
	Conditions     []Condition `json:"conditions"`
	Steps          []FlowStep  `json:"steps"`
}

type FlowStep struct {
	ID              string       `json:"id"`
	Type            string       `json:"type"` // "device_control" | "iopoint_write" | "run_scene" | "stop_scene" | "delay" | "wait_for_condition" | "if"
	TargetID        string       `json:"target_id,omitempty"`
	PointID         string       `json:"point_id,omitempty"`
	Target          *NamedRef    `json:"target,omitempty"`
	Device          *NamedRef    `json:"device,omitempty"`
	Scene           *NamedRef    `json:"scene,omitempty"`
	Value           any          `json:"value,omitempty"`
	DurationSec     float64      `json:"duration_sec,omitempty"`
	ContinueOnError bool         `json:"continue_on_error"`
	Conditions      []Condition  `json:"conditions,omitempty"`
	ConditionLogic  string       `json:"condition_logic,omitempty"`
	TimeoutAction   string       `json:"timeout_action,omitempty"` // "stop" (default) | "continue"
	Branches        []FlowBranch `json:"branches,omitempty"`       // For type="if": [0]=IF, [1..]=ELSE IF
	ElseSteps       []FlowStep   `json:"else_steps,omitempty"`     // For type="if": optional ELSE
}

func (s FlowStep) ToAction() Action {
	return Action{
		Type:            s.Type,
		TargetID:        s.TargetID,
		PointID:         s.PointID,
		Target:          s.Target,
		Device:          s.Device,
		Scene:           s.Scene,
		Value:           s.Value,
		DurationSec:     s.DurationSec,
		ContinueOnError: s.ContinueOnError,
		Conditions:      s.Conditions,
		ConditionLogic:  s.ConditionLogic,
		TimeoutAction:   s.TimeoutAction,
	}
}

type ServerTimeInfo struct {
	Time     string `json:"time"`
	Timezone string `json:"timezone"`
	Offset   string `json:"offset"`
}

type AutomationLiveState struct {
	Status          string                    `json:"status"` // "idle" | "running" | "success" | "failed" | "stopped" | "cooldown"
	ActiveStepID    string                    `json:"active_step_id,omitempty"`
	ActiveStepLabel string                    `json:"active_step_label,omitempty"`
	CompletedSteps  int                       `json:"completed_steps,omitempty"`
	TotalSteps      int                       `json:"total_steps,omitempty"`
	RemainingSec    *int                      `json:"remaining_sec,omitempty"`
	StepStates      map[string]SceneStepState `json:"step_states,omitempty"`
	Timestamp       string                    `json:"timestamp"`
}

type AutomationStatusEvent struct {
	AutomationID    string                    `json:"automation_id"`
	Status          string                    `json:"status"`
	ActiveStepID    string                    `json:"active_step_id,omitempty"`
	ActiveStepLabel string                    `json:"active_step_label,omitempty"`
	CompletedSteps  int                       `json:"completed_steps,omitempty"`
	TotalSteps      int                       `json:"total_steps,omitempty"`
	RemainingSec    *int                      `json:"remaining_sec,omitempty"`
	StepStates      map[string]SceneStepState `json:"step_states,omitempty"`
	Timestamp       string                    `json:"timestamp"`
}

type Automation struct {
	ID             string                `json:"id"`
	Name           string                `json:"name"`
	IsEnabled      bool                  `json:"is_enabled"`
	Mode           string                `json:"mode"` // "single" | "restart"
	CooldownSec    int                   `json:"cooldown_sec"`
	DisplayOrder   int                   `json:"display_order"`
	Triggers       []AutomationTrigger   `json:"triggers"`
	Steps          []FlowStep            `json:"steps"`
	LiveState      *AutomationLiveState  `json:"live_state,omitempty"`
	ScheduleStates map[string]string     `json:"-"`
	CreatedAt      string                `json:"created_at"`
	UpdatedAt      string                `json:"updated_at"`
}

type UpdateAutomationOrderInput struct {
	AutomationIDs []string `json:"automation_ids"`
}

type CreateAutomationInput struct {
	Name        string              `json:"name"`
	IsEnabled   *bool               `json:"is_enabled,omitempty"`
	Mode        string              `json:"mode,omitempty"`
	CooldownSec *int                `json:"cooldown_sec,omitempty"`
	Triggers    []AutomationTrigger `json:"triggers"`
	Steps       []FlowStep          `json:"steps"`
}

type UpdateAutomationInput struct {
	Name        *string              `json:"name,omitempty"`
	IsEnabled   *bool                `json:"is_enabled,omitempty"`
	Mode        *string              `json:"mode,omitempty"`
	CooldownSec *int                 `json:"cooldown_sec,omitempty"`
	Triggers    *[]AutomationTrigger `json:"triggers,omitempty"`
	Steps       *[]FlowStep          `json:"steps,omitempty"`
}

type SceneRuntimeState struct {
	IsPaused     bool    `json:"is_paused,omitempty"`
	RemainingSec *int    `json:"remaining_sec,omitempty"`
	PausedAt     *string `json:"paused_at,omitempty"`
}

type Scene struct {
	ID             string             `json:"id"`
	Name           string             `json:"name"`
	Actions        []Action           `json:"actions"`
	ResumeOnReboot bool               `json:"resume_on_reboot"`
	ResumeDelaySec int                `json:"resume_delay_sec"`
	DisplayOrder   int                `json:"display_order"`
	IsRunning      bool               `json:"is_running"`
	IsPaused       bool               `json:"is_paused"`
	CurrentStep    int                `json:"current_step"`
	RemainingSec   *int               `json:"remaining_sec,omitempty"`
	StartedAt      *string            `json:"started_at,omitempty"`
	RuntimeState   *SceneRuntimeState `json:"-"`
	LastRun        *SceneRunState     `json:"last_run,omitempty"`
	CreatedAt      string             `json:"created_at"`
	UpdatedAt      string             `json:"updated_at"`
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
	ID             string `json:"id"`
	AutomationID   string `json:"automation_id"`
	AutomationName string `json:"automation_name"`
	Status         string `json:"status"` // "fired", "skipped", "error"
	Reason         string `json:"reason,omitempty"`
	Depth          int    `json:"depth"`
	DurationMs     int64  `json:"duration_ms"`
	TriggeredAt    string `json:"triggered_at"`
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

func NormalizeConcurrencyMode(mode string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(mode))
	if normalized == "" {
		return ConcurrencyModeSingle, nil
	}
	if normalized != ConcurrencyModeSingle && normalized != ConcurrencyModeRestart {
		return "", ErrAutomationModeInvalid
	}
	return normalized, nil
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

func getTriggerScheduleSpec(t AutomationTrigger) (ScheduleSpec, error) {
	val := t.Value
	if val == nil && t.Schedule != nil {
		val = t.Schedule
	}
	return ParseScheduleSpec(val)
}

func ValidateAutomationTrigger(t *AutomationTrigger) error {
	if t == nil {
		return ErrTriggerTypeInvalid
	}
	tType := strings.ToLower(strings.TrimSpace(t.Type))
	switch tType {
	case TriggerTypeIOPoint, TriggerTypeIOPointChange, TriggerTypeDevice:
		if tType == TriggerTypeIOPointChange {
			t.Type = TriggerTypeIOPoint
		} else {
			t.Type = tType
		}
		if strings.TrimSpace(t.TargetID) == "" {
			return ErrTriggerTargetRequired
		}
		tOp := strings.ToLower(strings.TrimSpace(t.Operator))
		if !validTriggerOps[tOp] {
			return ErrTriggerOpInvalid
		}
		t.Operator = tOp
	case TriggerTypeSchedule:
		t.Type = TriggerTypeSchedule
		spec, err := getTriggerScheduleSpec(*t)
		if err != nil {
			return err
		}
		if err := ValidateScheduleSpec(spec); err != nil {
			return err
		}
		t.Schedule = &spec
		t.Value = spec
	default:
		return ErrTriggerTypeInvalid
	}
	return nil
}

func ValidateOnceTriggerSchedulesNotInPast(triggers []AutomationTrigger, now time.Time) error {
	for _, trig := range triggers {
		if strings.ToLower(strings.TrimSpace(trig.Type)) != TriggerTypeSchedule {
			continue
		}
		spec, err := getTriggerScheduleSpec(trig)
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

	if cType == ConditionTypeTrigger {
		if strings.TrimSpace(c.TargetID) == "" {
			return ErrConditionTargetRequired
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
		val := c.Value
		if val == nil && c.Schedule != nil {
			val = c.Schedule
		}
		spec, err := ParseScheduleSpec(val)
		if err != nil {
			return err
		}
		return ValidateScheduleSpec(spec)
	}

	return ErrConditionTypeInvalid
}

func durationFromSec(sec float64) time.Duration {
	if math.IsNaN(sec) || math.IsInf(sec, 0) || sec <= 0 {
		return 0
	}
	ms := int64(math.Round(sec * 1000))
	if ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

func (a Action) DelayDuration() time.Duration {
	return durationFromSec(a.DurationSec)
}

func (s FlowStep) DelayDuration() time.Duration {
	return durationFromSec(s.DurationSec)
}

func ValidateAction(a Action) error {
	aType := strings.ToLower(strings.TrimSpace(a.Type))
	switch aType {
	case ActionTypeIOWrite, ActionTypeDeviceControl, ActionTypeRunScene, ActionTypeStopScene:
		if strings.TrimSpace(a.TargetID) == "" {
			return ErrActionTargetRequired
		}
	case ActionTypeDelay:
		if a.DelayDuration() < time.Millisecond {
			return ErrDelayDurationInvalid
		}
	case ActionTypeWaitForCondition:
		if math.IsNaN(a.DurationSec) || math.IsInf(a.DurationSec, 0) || a.DurationSec <= 0 {
			return ErrWaitTimeoutInvalid
		}
		if len(a.Conditions) == 0 {
			return ErrWaitConditionInvalid
		}
		logic := strings.ToLower(strings.TrimSpace(a.ConditionLogic))
		if logic != "" && logic != ConditionLogicAnd && logic != ConditionLogicOr {
			return ErrConditionLogicInvalid
		}
		ta := strings.ToLower(strings.TrimSpace(a.TimeoutAction))
		if ta != "" && ta != WaitTimeoutStop && ta != WaitTimeoutContinue {
			return ErrWaitTimeoutActionInvalid
		}
		for _, c := range a.Conditions {
			cType := strings.ToLower(strings.TrimSpace(c.Type))
			if cType == ConditionTypeSchedule {
				return ErrScheduleNotAllowedInWait
			}
			if cType == ConditionTypeTrigger {
				return ErrTriggerConditionNotAllowedInWait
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

func ValidateFlowSteps(steps []FlowStep, depth int) error {
	if depth > MaxFlowNestingDepth {
		return ErrFlowNestingTooDeep
	}
	for i := range steps {
		if err := validateFlowStep(&steps[i], depth); err != nil {
			return err
		}
	}
	return nil
}

func ValidateFlowTriggerRefs(triggers []AutomationTrigger, steps []FlowStep) error {
	validIDs := make(map[string]bool, len(triggers))
	for _, trig := range triggers {
		if id := strings.TrimSpace(trig.ID); id != "" {
			validIDs[id] = true
		}
	}
	return validateStepsTriggerRefs(steps, validIDs)
}

func validateStepsTriggerRefs(steps []FlowStep, validIDs map[string]bool) error {
	for _, step := range steps {
		if !strings.EqualFold(strings.TrimSpace(step.Type), StepTypeIf) {
			continue
		}
		for _, br := range step.Branches {
			for _, c := range br.Conditions {
				if strings.EqualFold(strings.TrimSpace(c.Type), ConditionTypeTrigger) {
					if !validIDs[strings.TrimSpace(c.TargetID)] {
						return ErrTriggerRefNotFound
					}
				}
			}
			if err := validateStepsTriggerRefs(br.Steps, validIDs); err != nil {
				return err
			}
		}
		if err := validateStepsTriggerRefs(step.ElseSteps, validIDs); err != nil {
			return err
		}
	}
	return nil
}

func validateFlowStep(step *FlowStep, depth int) error {
	if step == nil {
		return ErrActionTypeInvalid
	}
	sType := strings.ToLower(strings.TrimSpace(step.Type))
	step.Type = sType

	if sType == StepTypeIf {
		if depth+1 > MaxFlowNestingDepth {
			return ErrFlowNestingTooDeep
		}
		if len(step.Branches) == 0 {
			return ErrIfBranchRequired
		}
		for i := range step.Branches {
			br := &step.Branches[i]
			logic, err := NormalizeConditionLogic(br.ConditionLogic)
			if err != nil {
				return err
			}
			br.ConditionLogic = logic
			if len(br.Conditions) == 0 {
				return ErrIfBranchConditionRequired
			}
			for _, c := range br.Conditions {
				if strings.ToLower(strings.TrimSpace(c.Type)) == ConditionTypeSchedule {
					return ErrScheduleNotAllowedInIf
				}
				if err := ValidateCondition(c); err != nil {
					return err
				}
			}
			if err := ValidateFlowSteps(br.Steps, depth+1); err != nil {
				return err
			}
		}
		if err := ValidateFlowSteps(step.ElseSteps, depth+1); err != nil {
			return err
		}
		return nil
	}

	return ValidateAction(step.ToAction())
}

func EnsureWorkflowIDs(triggers []AutomationTrigger, steps []FlowStep) {
	for i := range triggers {
		if strings.TrimSpace(triggers[i].ID) == "" {
			triggers[i].ID = newUUID()
		}
	}
	ensureStepIDs(steps)
}

func ensureStepIDs(steps []FlowStep) {
	for i := range steps {
		if strings.TrimSpace(steps[i].ID) == "" {
			steps[i].ID = newUUID()
		}
		for j := range steps[i].Branches {
			if strings.TrimSpace(steps[i].Branches[j].ID) == "" {
				steps[i].Branches[j].ID = newUUID()
			}
			ensureStepIDs(steps[i].Branches[j].Steps)
		}
		ensureStepIDs(steps[i].ElseSteps)
	}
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
