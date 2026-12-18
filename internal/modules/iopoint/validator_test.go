package iopoint_test

import (
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
)

func TestRoleValidation_AllowedDataTypes(t *testing.T) {
	tests := []struct {
		role     string
		dataType string
		allowed  bool
	}{
		{iopoint.RoleSensor, iopoint.DataTypeFloat, true},
		{iopoint.RoleSensor, iopoint.DataTypeInteger, true},
		{iopoint.RoleSensor, iopoint.DataTypeBoolean, false},
		{iopoint.RoleSensor, iopoint.DataTypeString, false},

		{iopoint.RoleLevelControl, iopoint.DataTypeInteger, true},
		{iopoint.RoleLevelControl, iopoint.DataTypeFloat, true},
		{iopoint.RoleLevelControl, iopoint.DataTypeBoolean, false},
		{iopoint.RoleLevelControl, iopoint.DataTypeString, false},

		{iopoint.RoleSelectControl, iopoint.DataTypeString, true},
		{iopoint.RoleSelectControl, iopoint.DataTypeInteger, true},
		{iopoint.RoleSelectControl, iopoint.DataTypeFloat, false},
		{iopoint.RoleSelectControl, iopoint.DataTypeBoolean, false},

		{iopoint.RoleSwitchControl, iopoint.DataTypeBoolean, true},
		{iopoint.RoleSwitchControl, iopoint.DataTypeInteger, true},
		{iopoint.RoleSwitchControl, iopoint.DataTypeFloat, true},
		{iopoint.RoleSwitchControl, iopoint.DataTypeString, true},
	}

	for _, tc := range tests {
		got := iopoint.IsAllowedDataType(tc.role, tc.dataType)
		if got != tc.allowed {
			t.Errorf("IsAllowedDataType(%s, %s) = %v, expected %v", tc.role, tc.dataType, got, tc.allowed)
		}
	}
}

func TestRoleValidation_AllowedAccessModes(t *testing.T) {
	tests := []struct {
		role       string
		accessMode string
		allowed    bool
	}{
		// Controls allow read_write and read
		{iopoint.RoleSwitchControl, iopoint.AccessModeReadWrite, true},
		{iopoint.RoleSwitchControl, iopoint.AccessModeRead, true},
		{iopoint.RoleSwitchControl, "write", false},

		{iopoint.RoleButtonControl, iopoint.AccessModeReadWrite, true},
		{iopoint.RoleButtonControl, iopoint.AccessModeRead, true},
		{iopoint.RoleButtonControl, "write", false},

		// Monitoring roles allow ONLY read
		{iopoint.RoleSensor, iopoint.AccessModeRead, true},
		{iopoint.RoleSensor, iopoint.AccessModeReadWrite, false},
		{iopoint.RoleSensor, "write", false},

		{iopoint.RoleStatus, iopoint.AccessModeRead, true},
		{iopoint.RoleStatus, iopoint.AccessModeReadWrite, false},

		{iopoint.RoleAlarm, iopoint.AccessModeRead, true},
		{iopoint.RoleAlarm, iopoint.AccessModeReadWrite, false},
	}

	for _, tc := range tests {
		got := iopoint.IsAllowedAccessMode(tc.role, tc.accessMode)
		if got != tc.allowed {
			t.Errorf("IsAllowedAccessMode(%s, %s) = %v, expected %v", tc.role, tc.accessMode, got, tc.allowed)
		}
	}
}

func TestValidateRoleConfig(t *testing.T) {
	// Sensor config
	validSensor := `{"scale": 0.5, "offset": -2.0, "precision": 2}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleSensor, iopoint.DataTypeFloat, validSensor); err != nil {
		t.Errorf("expected valid sensor config, got: %v", err)
	}

	invalidSensorScale := `{"scale": -1.0}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleSensor, iopoint.DataTypeFloat, invalidSensorScale); err == nil {
		t.Errorf("expected error for scale <= 0")
	}

	// Select control requires at least 2 options
	selectOneOpt := `{"options": [{"value": "1", "label": "One"}]}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleSelectControl, iopoint.DataTypeInteger, selectOneOpt); err == nil {
		t.Errorf("expected error for select_control with < 2 options")
	}

	selectTwoOpts := `{"options": [{"value": "1", "label": "One"}, {"value": "2", "label": "Two"}]}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleSelectControl, iopoint.DataTypeInteger, selectTwoOpts); err != nil {
		t.Errorf("expected valid select config, got: %v", err)
	}

	// Switch control on/off values
	validSwitch := `{"onValue": "true", "offValue": "false"}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleSwitchControl, iopoint.DataTypeBoolean, validSwitch); err != nil {
		t.Errorf("expected valid switch config, got: %v", err)
	}

	equalSwitch := `{"onValue": "1", "offValue": "1"}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleSwitchControl, iopoint.DataTypeInteger, equalSwitch); err == nil {
		t.Errorf("expected error for switch onValue == offValue")
	}

	// Alarm boolean mode constraint
	alarmNonBool := `{"mode": "threshold", "condition": {"threshold": "50"}}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleAlarm, iopoint.DataTypeBoolean, alarmNonBool); err == nil {
		t.Errorf("expected error for boolean alarm with threshold mode")
	}

	alarmBool := `{"mode": "boolean", "condition": {"activeWhen": true}}`
	if err := iopoint.ValidateRoleConfig(iopoint.RoleAlarm, iopoint.DataTypeBoolean, alarmBool); err != nil {
		t.Errorf("expected valid boolean alarm, got: %v", err)
	}
}
