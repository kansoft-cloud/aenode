package activitylog

import "time"

const (
	SourceTypeManual         = "manual"
	SourceTypeAutomationRule = "automation_rule"
	SourceTypeScene          = "scene"

	ActionTypePointWrite    = "point_write"
	ActionTypePointSimulate = "point_simulate"
	ActionTypeRuleFire      = "rule_fire"
	ActionTypeSceneExecute = "scene_execute"

	TargetTypeIOPoint = "io_point"
	TargetTypeDevice  = "device"
	TargetTypeRule    = "rule"
	TargetTypeScene   = "scene"

	StatusSuccess = "success"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"
	StatusStopped = "stopped"
	StatusPending = "pending"
)

type UserSnapshot struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

type TriggerSnapshot struct {
	Type          string `json:"type"`
	TargetID      string `json:"target_id,omitempty"`
	TargetName    string `json:"target_name,omitempty"`
	Operator      string `json:"operator,omitempty"`
	ExpectedValue any    `json:"expected_value,omitempty"`
	ActualValue   any    `json:"actual_value,omitempty"`
	Met           bool   `json:"met"`
}

type ConditionSnapshot struct {
	Type          string `json:"type"`
	TargetID      string `json:"target_id,omitempty"`
	TargetName    string `json:"target_name,omitempty"`
	Operator      string `json:"operator,omitempty"`
	ExpectedValue any    `json:"expected_value,omitempty"`
	ExpectedLabel string `json:"expected_label,omitempty"`
	ActualValue   any    `json:"actual_value,omitempty"`
	ActualLabel   string `json:"actual_label,omitempty"`
	StartTime     string `json:"start_time,omitempty"`
	EndTime       string `json:"end_time,omitempty"`
	Days          []int  `json:"days,omitempty"`
	Met           bool   `json:"met"`
}

type ActionSnapshot struct {
	Type         string `json:"type"`
	TargetID     string `json:"target_id,omitempty"`
	TargetName   string `json:"target_name,omitempty"`
	Value        any    `json:"value,omitempty"`
	ValueLabel   string `json:"value_label,omitempty"`
	Status       string `json:"status"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	DurationMs   int64  `json:"duration_ms,omitempty"`
}

type ActivityDetails struct {
	User           *UserSnapshot       `json:"user,omitempty"`
	PreviousValue  any                 `json:"previous_value,omitempty"`
	PreviousLabel  string              `json:"previous_label,omitempty"`
	NewValue       any                 `json:"new_value,omitempty"`
	NewLabel       string              `json:"new_label,omitempty"`
	PointCode      string              `json:"point_code,omitempty"`
	ControllerName string              `json:"controller_name,omitempty"`
	DeviceID       string              `json:"device_id,omitempty"`
	DeviceName     string              `json:"device_name,omitempty"`
	Trigger        *TriggerSnapshot    `json:"trigger,omitempty"`
	Conditions     []ConditionSnapshot `json:"conditions,omitempty"`
	Actions        []ActionSnapshot    `json:"actions,omitempty"`
}

type ActivityLog struct {
	ID           string           `json:"id" db:"id"`
	SourceType   string           `json:"source_type" db:"source_type"`
	SourceID     *string          `json:"source_id,omitempty" db:"source_id"`
	SourceName   string           `json:"source_name" db:"source_name"`
	ActionType   string           `json:"action_type" db:"action_type"`
	TargetType   string           `json:"target_type" db:"target_type"`
	TargetID     *string          `json:"target_id,omitempty" db:"target_id"`
	TargetName   *string          `json:"target_name,omitempty" db:"target_name"`
	Details      *ActivityDetails `json:"details" db:"-"`
	DetailsJSON  string           `json:"-" db:"details"`
	Status       string           `json:"status" db:"status"`
	ErrorCode    *string          `json:"error_code,omitempty" db:"error_code"`
	ErrorMessage *string          `json:"error_message,omitempty" db:"error_message"`
	DurationMs   int64            `json:"duration_ms" db:"duration_ms"`
	CreatedAt    string           `json:"created_at" db:"created_at"`
}

type ListFilter struct {
	SourceType string
	Status     string
	Search     string
	FromDate   *time.Time
	ToDate     *time.Time
	Cursor     string
	Limit      int
}
