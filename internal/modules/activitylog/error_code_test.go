package activitylog

import (
	"errors"
	"testing"
)

func TestClassifyErrorCode(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{nil, ""},
		{errors.New("point command already in flight"), "command_in_flight"},
		{errors.New("controller rejected point write: hardware not available (not in test mode) (hardware_not_found)"), "hardware_not_found"},
		{errors.New("controller rejected point write: hardware actuation failed (hardware_fault)"), "hardware_fault"},
		{errors.New("controller is offline"), "controller_offline"},
		{errors.New("point write command timed out waiting for controller ack"), "write_timeout"},
		{errors.New("controller connection check timed out"), "controller_startup_timeout"},
		{errors.New("wait_for_condition timed out"), "wait_condition_timeout"},
		{errors.New("device is disabled"), "device_disabled"},
		{errors.New("something unexpected"), "execute_failed"},
	}

	for _, tc := range cases {
		if got := ClassifyErrorCode(tc.err); got != tc.want {
			t.Errorf("ClassifyErrorCode(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}
