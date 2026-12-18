package activitylog

import "strings"

func ClassifyErrorCode(err error) string {
	if err == nil {
		return ""
	}
	s := strings.ToLower(strings.TrimSpace(err.Error()))
	switch {
	case strings.Contains(s, "already in flight"):
		return "command_in_flight"
	case strings.Contains(s, "(hardware_not_found)"):
		return "hardware_not_found"
	case strings.Contains(s, "(hardware_fault)"):
		return "hardware_fault"
	case strings.Contains(s, "(point_write_rejected)"):
		return "point_write_rejected"
	case strings.Contains(s, "(unsupported_type)"):
		return "unsupported_type"
	case strings.Contains(s, "controller is disabled"):
		return "controller_disabled"
	case strings.Contains(s, "offline"):
		return "controller_offline"
	case strings.Contains(s, "not writable"), strings.Contains(s, "read-only"):
		return "not_writable"
	case strings.Contains(s, "controller connection check timed out"):
		return "controller_startup_timeout"
	case strings.Contains(s, "wait_for_condition timed out"):
		return "wait_condition_timeout"
	case strings.Contains(s, "timed out"), strings.Contains(s, "timeout"):
		return "write_timeout"
	case strings.Contains(s, "device is disabled"), strings.Contains(s, "device disabled"):
		return "device_disabled"
	case strings.Contains(s, "no eligible io point"):
		return "device_point_unresolved"
	case strings.Contains(s, "handler not found"), strings.Contains(s, "no handler registered"), strings.Contains(s, "unsupported action"):
		return "handler_not_found"
	case strings.Contains(s, "loop guard"):
		return "loop_guard_exceeded"
	default:
		return "execute_failed"
	}
}
