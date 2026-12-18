package device

import "github.com/kansoft-cloud/aenode/internal/platform/optional"

type DeviceType struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	DisplayOrder int     `json:"display_order"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

type DeviceTypeRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DeviceZoneRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DeviceIOPointRef struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Code  string  `json:"code,omitempty"`
	Role  string  `json:"role,omitempty"`
	Value any     `json:"value,omitempty"`
	Unit  *string `json:"unit,omitempty"`
}

type Device struct {
	ID                       string              `json:"id"`
	Name                     string              `json:"name"`
	Description              *string             `json:"description,omitempty"`
	TypeID                   *string             `json:"type_id,omitempty"`
	ZoneID                   *string             `json:"zone_id,omitempty"`
	IsEnabled                bool                `json:"is_enabled"`
	DisplayOrder             int                 `json:"display_order"`
	PrimaryFeedbackIOPointID *string             `json:"primary_feedback_io_point_id,omitempty"`
	PrimaryCommandIOPointID  *string             `json:"primary_command_io_point_id,omitempty"`
	Metadata                 *string             `json:"metadata,omitempty"`
	CreatedAt                string              `json:"created_at"`
	UpdatedAt                string              `json:"updated_at"`
	Type                     *DeviceTypeRef      `json:"type,omitempty"`
	Zone                     *DeviceZoneRef      `json:"zone,omitempty"`
	PrimaryFeedbackIOPoint   *DeviceIOPointRef   `json:"primary_feedback_io_point,omitempty"`
	PrimaryCommandIOPoint    *DeviceIOPointRef   `json:"primary_command_io_point,omitempty"`
	IOPoints                 []*DeviceIOPointRef `json:"io_points,omitempty"`
	IOPointCount             int                 `json:"io_point_count"`
}

type CreateDeviceTypeInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type UpdateDeviceTypeInput struct {
	Name        *string         `json:"name,omitempty"`
	Description optional.String `json:"description,omitempty"`
}

type CreateDeviceInput struct {
	Name                     string  `json:"name"`
	Description              *string `json:"description,omitempty"`
	TypeID                   *string `json:"type_id,omitempty"`
	ZoneID                   *string `json:"zone_id,omitempty"`
	IsEnabled                *bool   `json:"is_enabled,omitempty"`
	DisplayOrder             *int    `json:"display_order,omitempty"`
	PrimaryFeedbackIOPointID *string `json:"primary_feedback_io_point_id,omitempty"`
	PrimaryStateIOPointID    *string `json:"primary_state_io_point_id,omitempty"`
	PrimaryCommandIOPointID  *string `json:"primary_command_io_point_id,omitempty"`
	PrimaryControlIOPointID  *string `json:"primary_control_io_point_id,omitempty"`
	Metadata                 *string `json:"metadata,omitempty"`
}

type UpdateDeviceInput struct {
	Name                     *string         `json:"name,omitempty"`
	Description              optional.String `json:"description,omitempty"`
	TypeID                   *string `json:"type_id,omitempty"`
	ClearType                bool    `json:"clear_type,omitempty"`
	ZoneID                   *string `json:"zone_id,omitempty"`
	ClearZone                bool    `json:"clear_zone,omitempty"`
	IsEnabled                *bool   `json:"is_enabled,omitempty"`
	DisplayOrder             *int    `json:"display_order,omitempty"`
	PrimaryFeedbackIOPointID *string `json:"primary_feedback_io_point_id,omitempty"`
	PrimaryStateIOPointID    *string `json:"primary_state_io_point_id,omitempty"`
	ClearPrimaryFeedback     bool    `json:"clear_primary_feedback,omitempty"`
	PrimaryCommandIOPointID  *string `json:"primary_command_io_point_id,omitempty"`
	PrimaryControlIOPointID  *string `json:"primary_control_io_point_id,omitempty"`
	ClearPrimaryCommand      bool    `json:"clear_primary_command,omitempty"`
	Metadata                 *string `json:"metadata,omitempty"`
}

type DeviceOrderItem struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	IsEnabled    bool           `json:"is_enabled"`
	DisplayOrder int            `json:"display_order"`
	Type         *DeviceTypeRef `json:"type,omitempty"`
	Zone         *DeviceZoneRef `json:"zone,omitempty"`
	IOPointCount int            `json:"io_point_count"`
}

type UpdateDeviceOrderInput struct {
	DeviceIDs []string `json:"device_ids"`
}

type AttachIOPointsInput struct {
	IOPointIDs []string `json:"io_point_ids"`
}
