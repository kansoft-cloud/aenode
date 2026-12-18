package iopoint

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ErrInvalidConfig = errors.New("invalid role config")
)

const maxDelayMs = 86_400_000

func IsAllowedDataType(role, dataType string) bool {
	dt := strings.ToLower(strings.TrimSpace(dataType))
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleSensor:
		return dt == DataTypeFloat || dt == DataTypeInteger
	case RoleLevelControl:
		return dt == DataTypeInteger || dt == DataTypeFloat
	case RoleSelectControl:
		return dt == DataTypeString || dt == DataTypeInteger
	case RoleButtonControl:
		return dt == DataTypeBoolean || dt == DataTypeInteger || dt == DataTypeString
	case RoleSwitchControl, RoleStatus, RoleAlarm:
		return dt == DataTypeBoolean || dt == DataTypeInteger || dt == DataTypeFloat || dt == DataTypeString
	default:
		return false
	}
}

func IsAllowedAccessMode(role, accessMode string) bool {
	mode := strings.ToLower(strings.TrimSpace(accessMode))
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleSwitchControl, RoleButtonControl, RoleLevelControl, RoleSelectControl:
		return mode == AccessModeReadWrite || mode == AccessModeRead
	case RoleSensor, RoleStatus, RoleAlarm:
		return mode == AccessModeRead
	default:
		return false
	}
}

type sensorConfigJSON struct {
	Scale     *float64 `json:"scale"`
	Offset    *float64 `json:"offset"`
	Precision *int     `json:"precision"`
}

type switchControlConfigJSON struct {
	OnValue         string `json:"onValue"`
	OffValue        string `json:"offValue"`
	ConfirmRequired bool   `json:"confirmRequired"`
}

type buttonControlConfigJSON struct {
	ActionValue       string   `json:"actionValue"`
	ConfirmBeforeSend bool     `json:"confirmBeforeSend"`
	Cooldown          *int64   `json:"cooldown"`
	PulseSec          *float64 `json:"pulseSec"`
	ResetValue        *string  `json:"resetValue"`
}

type levelControlConfigJSON struct {
	MinValue  float64  `json:"minValue"`
	MaxValue  float64  `json:"maxValue"`
	Step      float64  `json:"step"`
	Precision *int     `json:"precision"`
}

type selectOptionJSON struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type selectControlConfigJSON struct {
	Options []selectOptionJSON `json:"options"`
}

type statusMappingItemJSON struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Color string `json:"color"`
}

type statusConfigJSON struct {
	Mapping []statusMappingItemJSON `json:"mapping"`
}

type alarmMappingItemJSON struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	Severity string `json:"severity"`
}

type alarmConditionJSON struct {
	ActiveWhen bool                   `json:"activeWhen"`
	Operator   string                 `json:"operator"`
	Threshold  string                 `json:"threshold"`
	RangeMode  string                 `json:"rangeMode"`
	Min        string                 `json:"min"`
	Max        string                 `json:"max"`
	Mapping    []alarmMappingItemJSON `json:"mapping"`
}

type alarmConfigJSON struct {
	Mode            string             `json:"mode"`
	Severity        string             `json:"severity"`
	ActivateDelayMs *int64             `json:"activateDelayMs"`
	ClearDelayMs    *int64             `json:"clearDelayMs"`
	ActiveLabel     *string            `json:"activeLabel"`
	InactiveLabel   *string            `json:"inactiveLabel"`
	Condition       alarmConditionJSON `json:"condition"`
}

func ValidateRoleConfig(role, dataType, cfgStr string) error {
	trimmed := strings.TrimSpace(cfgStr)
	if trimmed == "" || trimmed == "{}" {
		// Empty is allowed only if the role doesn't have strictly required dynamic items
		if role == RoleSelectControl {
			return fmt.Errorf("%w: select_control requires at least 2 options", ErrInvalidConfig)
		}
		return nil
	}

	switch role {
	case RoleSensor:
		var c sensorConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		if c.Scale != nil && *c.Scale <= 0 {
			return fmt.Errorf("%w: scale must be greater than 0", ErrInvalidConfig)
		}
		if c.Precision != nil && (*c.Precision < 0 || *c.Precision > 15) {
			return fmt.Errorf("%w: precision must be between 0 and 15", ErrInvalidConfig)
		}

	case RoleSwitchControl:
		var c switchControlConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		on := strings.TrimSpace(c.OnValue)
		off := strings.TrimSpace(c.OffValue)
		if on == "" || !IsValidPrimitive(on, dataType) {
			return fmt.Errorf("%w: onValue is invalid for data type %s", ErrInvalidConfig, dataType)
		}
		if off == "" || !IsValidPrimitive(off, dataType) {
			return fmt.Errorf("%w: offValue is invalid for data type %s", ErrInvalidConfig, dataType)
		}
		if NormalizeComparable(on, dataType) == NormalizeComparable(off, dataType) {
			return fmt.Errorf("%w: onValue and offValue cannot be equal", ErrInvalidConfig)
		}

	case RoleButtonControl:
		var c buttonControlConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		act := strings.TrimSpace(c.ActionValue)
		if act == "" || !IsValidPrimitive(act, dataType) {
			return fmt.Errorf("%w: actionValue is invalid for data type %s", ErrInvalidConfig, dataType)
		}
		if c.Cooldown != nil && *c.Cooldown < 0 {
			return fmt.Errorf("%w: cooldown must be non-negative", ErrInvalidConfig)
		}
		if c.PulseSec != nil && *c.PulseSec < 0 {
			return fmt.Errorf("%w: pulseSec must be non-negative", ErrInvalidConfig)
		}
		if dataType != DataTypeBoolean && c.ResetValue != nil {
			reset := strings.TrimSpace(*c.ResetValue)
			if reset != "" {
				if !IsValidPrimitive(reset, dataType) {
					return fmt.Errorf("%w: resetValue is invalid for data type %s", ErrInvalidConfig, dataType)
				}
				if NormalizeComparable(act, dataType) == NormalizeComparable(reset, dataType) {
					return fmt.Errorf("%w: actionValue and resetValue cannot be equal", ErrInvalidConfig)
				}
			}
		}

	case RoleLevelControl:
		var c levelControlConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		if c.MinValue >= c.MaxValue {
			return fmt.Errorf("%w: minValue must be less than maxValue", ErrInvalidConfig)
		}
		if c.Step <= 0 {
			return fmt.Errorf("%w: step must be greater than 0", ErrInvalidConfig)
		}
		if dataType == DataTypeInteger {
			if !isWhole(c.MinValue) || !isWhole(c.MaxValue) || !isWhole(c.Step) {
				return fmt.Errorf("%w: minValue, maxValue and step must be integers", ErrInvalidConfig)
			}
		}
		if c.Precision != nil && (*c.Precision < 0 || *c.Precision > 15) {
			return fmt.Errorf("%w: precision must be between 0 and 15", ErrInvalidConfig)
		}

	case RoleSelectControl:
		var c selectControlConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		if len(c.Options) < 2 {
			return fmt.Errorf("%w: select_control requires at least 2 options", ErrInvalidConfig)
		}
		seen := make(map[string]bool)
		for _, opt := range c.Options {
			v := strings.TrimSpace(opt.Value)
			if v == "" || !IsValidPrimitive(v, dataType) {
				return fmt.Errorf("%w: option value %q is invalid for data type %s", ErrInvalidConfig, v, dataType)
			}
			norm := NormalizeComparable(v, dataType)
			if seen[norm] {
				return fmt.Errorf("%w: duplicate option value %q", ErrInvalidConfig, v)
			}
			seen[norm] = true
			if strings.TrimSpace(opt.Label) == "" {
				return fmt.Errorf("%w: option label is required", ErrInvalidConfig)
			}
		}

	case RoleStatus:
		var c statusConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		if len(c.Mapping) == 0 {
			return fmt.Errorf("%w: status requires at least 1 mapping item", ErrInvalidConfig)
		}
		if dataType == DataTypeBoolean && len(c.Mapping) > 2 {
			return fmt.Errorf("%w: boolean status can have at most 2 mapping items", ErrInvalidConfig)
		}
		seen := make(map[string]bool)
		for _, item := range c.Mapping {
			v := strings.TrimSpace(item.Value)
			if v == "" || !IsValidPrimitive(v, dataType) {
				return fmt.Errorf("%w: mapping value %q is invalid for data type %s", ErrInvalidConfig, v, dataType)
			}
			norm := NormalizeComparable(v, dataType)
			if seen[norm] {
				return fmt.Errorf("%w: duplicate mapping value %q", ErrInvalidConfig, v)
			}
			seen[norm] = true
			if strings.TrimSpace(item.Label) == "" {
				return fmt.Errorf("%w: mapping label is required", ErrInvalidConfig)
			}
		}

	case RoleAlarm:
		var c alarmConfigJSON
		if err := json.Unmarshal([]byte(trimmed), &c); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		if c.ActivateDelayMs != nil && (*c.ActivateDelayMs < 0 || *c.ActivateDelayMs > maxDelayMs) {
			return fmt.Errorf("%w: activateDelayMs must be between 0 and %d", ErrInvalidConfig, maxDelayMs)
		}
		if c.ClearDelayMs != nil && (*c.ClearDelayMs < 0 || *c.ClearDelayMs > maxDelayMs) {
			return fmt.Errorf("%w: clearDelayMs must be between 0 and %d", ErrInvalidConfig, maxDelayMs)
		}

		mode := strings.ToLower(strings.TrimSpace(c.Mode))
		if mode == "" {
			mode = "boolean"
		}
		if dataType == DataTypeBoolean && mode != "boolean" {
			return fmt.Errorf("%w: boolean data type only supports boolean alarm mode", ErrInvalidConfig)
		}

		switch mode {
		case "threshold":
			t := strings.TrimSpace(c.Condition.Threshold)
			if t == "" {
				return fmt.Errorf("%w: threshold is required", ErrInvalidConfig)
			}
			if _, err := strconv.ParseFloat(t, 64); err != nil {
				return fmt.Errorf("%w: threshold must be a number", ErrInvalidConfig)
			}
		case "range":
			minStr := strings.TrimSpace(c.Condition.Min)
			maxStr := strings.TrimSpace(c.Condition.Max)
			minNum, errMin := strconv.ParseFloat(minStr, 64)
			maxNum, errMax := strconv.ParseFloat(maxStr, 64)
			if errMin != nil || errMax != nil {
				return fmt.Errorf("%w: range min and max must be numbers", ErrInvalidConfig)
			}
			if minNum >= maxNum {
				return fmt.Errorf("%w: min must be less than max", ErrInvalidConfig)
			}
		case "enum":
			if len(c.Condition.Mapping) == 0 {
				return fmt.Errorf("%w: enum alarm requires at least 1 mapping item", ErrInvalidConfig)
			}
			seen := make(map[string]bool)
			for _, m := range c.Condition.Mapping {
				v := strings.TrimSpace(m.Value)
				if v == "" || !IsValidPrimitive(v, dataType) {
					return fmt.Errorf("%w: alarm enum value %q is invalid for data type %s", ErrInvalidConfig, v, dataType)
				}
				norm := NormalizeComparable(v, dataType)
				if seen[norm] {
					return fmt.Errorf("%w: duplicate alarm enum value %q", ErrInvalidConfig, v)
				}
				seen[norm] = true
				if strings.TrimSpace(m.Label) == "" {
					return fmt.Errorf("%w: alarm enum label is required", ErrInvalidConfig)
				}
			}
		}
	}

	return nil
}

func IsValidPrimitive(raw, dataType string) bool {
	s := strings.TrimSpace(raw)
	switch dataType {
	case DataTypeBoolean:
		return strings.EqualFold(s, "true") || strings.EqualFold(s, "false") || s == "1" || s == "0"
	case DataTypeInteger:
		_, err := strconv.ParseInt(s, 10, 64)
		return err == nil
	case DataTypeFloat:
		_, err := strconv.ParseFloat(s, 64)
		return err == nil
	default:
		return s != ""
	}
}

func NormalizeComparable(raw, dataType string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch dataType {
	case DataTypeBoolean:
		if s == "true" || s == "1" {
			return "true"
		}
		return "false"
	case DataTypeInteger:
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			return strconv.FormatInt(v, 10)
		}
		return s
	case DataTypeFloat:
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
		return s
	default:
		return s
	}
}

func isWhole(v float64) bool {
	return math.Abs(v-math.Round(v)) < 0.000001
}

// ResolveValueLabel tìm label tương ứng với giá trị từ cấu hình select_control hoặc status mapping.
func ResolveValueLabel(configStr string, val any) string {
	if val == nil || strings.TrimSpace(configStr) == "" {
		return ""
	}
	valStr := strings.TrimSpace(fmt.Sprintf("%v", val))
	if valStr == "" {
		return ""
	}

	var selCfg selectControlConfigJSON
	if err := json.Unmarshal([]byte(configStr), &selCfg); err == nil && len(selCfg.Options) > 0 {
		for _, opt := range selCfg.Options {
			if strings.EqualFold(strings.TrimSpace(opt.Value), valStr) {
				return opt.Label
			}
		}
	}

	var statCfg statusConfigJSON
	if err := json.Unmarshal([]byte(configStr), &statCfg); err == nil && len(statCfg.Mapping) > 0 {
		for _, m := range statCfg.Mapping {
			if strings.EqualFold(strings.TrimSpace(m.Value), valStr) {
				return m.Label
			}
		}
	}

	return ""
}
