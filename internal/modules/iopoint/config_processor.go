package iopoint

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

type ButtonConfig struct {
	ActionValue string   `json:"actionValue"`
	Cooldown    *int64   `json:"cooldown"`
	PulseSec    *float64 `json:"pulseSec"`
	ResetValue  *string  `json:"resetValue"`
}

func ParseButtonConfig(cfgStr string) *ButtonConfig {
	if cfgStr == "" || cfgStr == "{}" {
		return nil
	}
	var cfg ButtonConfig
	if err := json.Unmarshal([]byte(cfgStr), &cfg); err != nil {
		return nil
	}
	return &cfg
}

// ParseButtonPulseParams extracts pulse_ms and reset value for button_control role.
func ParseButtonPulseParams(cfgStr string, dataType string, actionVal any) (uint32, any) {
	cfg := ParseButtonConfig(cfgStr)
	if cfg == nil || cfg.PulseSec == nil || *cfg.PulseSec <= 0 {
		return 0, nil
	}

	pulseMS := uint32(math.Round(*cfg.PulseSec * 1000.0))
	if pulseMS == 0 {
		return 0, nil
	}

	if dataType == DataTypeBoolean {
		b := toBool(actionVal)
		return pulseMS, !b
	}

	if cfg.ResetValue != nil && *cfg.ResetValue != "" {
		switch dataType {
		case DataTypeInteger:
			if i, err := strconv.ParseInt(strings.TrimSpace(*cfg.ResetValue), 10, 64); err == nil {
				return pulseMS, i
			}
		default:
			return pulseMS, *cfg.ResetValue
		}
	} else if dataType == DataTypeInteger {
		return pulseMS, int64(0)
	} else {
		return pulseMS, ""
	}

	return pulseMS, nil
}

type PointConfig struct {
	Invert     bool     `json:"invert,omitempty"`
	MinRaw     *float64 `json:"min_raw,omitempty"`
	MaxRaw     *float64 `json:"max_raw,omitempty"`
	MinVal     *float64 `json:"min_val,omitempty"`
	MaxVal     *float64 `json:"max_val,omitempty"`
	Deadband   *float64 `json:"deadband,omitempty"`
	DebounceMS *int     `json:"debounce_ms,omitempty"`
	PulseMS    *int     `json:"pulse_ms,omitempty"`
}

func ParsePointConfig(cfgStr string) *PointConfig {
	if cfgStr == "" || cfgStr == "{}" {
		return nil
	}
	var cfg PointConfig
	if err := json.Unmarshal([]byte(cfgStr), &cfg); err != nil {
		return nil
	}
	return &cfg
}

// ProcessIngestValue transforms raw value from ESP hardware according to Node config.
func ProcessIngestValue(raw any, dataType string, cfgStr string) any {
	if raw == nil {
		return nil
	}
	cfg := ParsePointConfig(cfgStr)

	switch dataType {
	case DataTypeBoolean:
		b := toBool(raw)
		if cfg != nil && cfg.Invert {
			return !b
		}
		return b

	case DataTypeFloat, DataTypeInteger:
		f, ok := toFloat(raw)
		if !ok {
			return raw
		}
		if cfg != nil && cfg.MinRaw != nil && cfg.MaxRaw != nil && cfg.MinVal != nil && cfg.MaxVal != nil {
			spanRaw := *cfg.MaxRaw - *cfg.MinRaw
			if math.Abs(spanRaw) > 1e-9 {
				f = *cfg.MinVal + (f-*cfg.MinRaw)*(*cfg.MaxVal-*cfg.MinVal)/spanRaw
			}
		}
		if dataType == DataTypeInteger {
			return int64(math.Round(f))
		}
		return f

	default:
		return raw
	}
}

// ProcessWriteValue transforms logical value into raw hardware command for ESP.
func ProcessWriteValue(val any, dataType string, cfgStr string) any {
	if val == nil {
		return nil
	}
	cfg := ParsePointConfig(cfgStr)
	if cfg == nil {
		return val
	}

	if dataType == DataTypeBoolean && cfg.Invert {
		return !toBool(val)
	}

	return val
}

func toBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case int:
		return val != 0
	case int64:
		return val != 0
	case string:
		b, err := strconv.ParseBool(val)
		return err == nil && b
	default:
		return false
	}
}

func toFloat(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case string:
		f, err := strconv.ParseFloat(val, 64)
		return f, err == nil
	default:
		return 0, false
	}
}
