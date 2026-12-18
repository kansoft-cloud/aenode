package iopoint

import "github.com/kansoft-cloud/aenode/internal/platform/optional"

import "strings"

// Valid roles
const (
	RoleSensor        = "sensor"
	RoleStatus        = "status"
	RoleAlarm         = "alarm"
	RoleSwitchControl = "switch_control"
	RoleButtonControl = "button_control"
	RoleSelectControl = "select_control"
	RoleLevelControl  = "level_control"
)

// Valid access modes
const (
	AccessModeRead      = "read"
	AccessModeReadWrite = "read_write"
)

// Valid data types
const (
	DataTypeBoolean = "boolean"
	DataTypeInteger = "integer"
	DataTypeFloat   = "float"
	DataTypeString  = "string"
)

var validRoles = map[string]bool{
	RoleSensor:        true,
	RoleStatus:        true,
	RoleAlarm:         true,
	RoleSwitchControl: true,
	RoleButtonControl: true,
	RoleSelectControl: true,
	RoleLevelControl:  true,
}

var validAccessModes = map[string]bool{
	AccessModeRead:      true,
	AccessModeReadWrite: true,
}

var validDataTypes = map[string]bool{
	DataTypeBoolean: true,
	DataTypeInteger: true,
	DataTypeFloat:   true,
	DataTypeString:  true,
}

func IsValidRole(role string) bool {
	return validRoles[strings.ToLower(strings.TrimSpace(role))]
}

func IsValidAccessMode(mode string) bool {
	return validAccessModes[strings.ToLower(strings.TrimSpace(mode))]
}

func IsValidDataType(dt string) bool {
	return validDataTypes[strings.ToLower(strings.TrimSpace(dt))]
}

type ControllerRef struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code,omitempty"`
}

type DeviceRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type IOPoint struct {
	ID           string         `json:"id"`
	ControllerID string         `json:"controller_id"`
	DeviceID     *string        `json:"device_id,omitempty"`
	Code         string         `json:"code"`
	Name         string         `json:"name"`
	Role         string         `json:"role"`
	DataType     string         `json:"data_type"`
	AccessMode   string         `json:"access_mode"`
	Unit         *string        `json:"unit,omitempty"`
	LastValue    *string        `json:"last_value,omitempty"`
	LastSeenAt   *string        `json:"last_seen_at,omitempty"`
	Config       string         `json:"config,omitempty"`
	DisplayOrder int            `json:"display_order"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    string         `json:"updated_at"`
	Controller   *ControllerRef `json:"controller,omitempty"`
	Device       *DeviceRef     `json:"device,omitempty"`
	Value        any            `json:"value,omitempty"`
}

type IOPointOrderItem struct {
	ID           string `json:"id"`
	ControllerID string `json:"controller_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	DisplayOrder int    `json:"display_order"`
}

type UpdateIOPointOrderInput struct {
	IOPointIDs []string `json:"io_point_ids"`
}

type CreateIOPointInput struct {
	ControllerID string  `json:"controller_id"`
	DeviceID     *string `json:"device_id,omitempty"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Role         string  `json:"role"`
	DataType     string  `json:"data_type"`
	AccessMode   string  `json:"access_mode"`
	Unit         *string `json:"unit,omitempty"`
	Config       *string `json:"config,omitempty"`
}

type UpdateIOPointInput struct {
	Name       *string `json:"name,omitempty"`
	Role       *string `json:"role,omitempty"`
	DataType   *string `json:"data_type,omitempty"`
	AccessMode *string         `json:"access_mode,omitempty"`
	Unit       optional.String `json:"unit,omitempty"`
	DeviceID   *string `json:"device_id,omitempty"`
	ClearDevice bool   `json:"clear_device,omitempty"`
	Config     *string `json:"config,omitempty"`
}

type WritePointInput struct {
	Value any `json:"value"`
}
