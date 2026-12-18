package operation

type DeviceControllerRef struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Code      *string `json:"code,omitempty"`
	IsEnabled bool    `json:"is_enabled"`
	IsOnline  bool    `json:"is_online"`
}

type DeviceZoneRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DeviceTypeRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PointRef struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Code       string  `json:"code,omitempty"`
	Role       string  `json:"role,omitempty"`
	DataType   string  `json:"data_type,omitempty"`
	Unit       *string `json:"unit,omitempty"`
	Value      any     `json:"value,omitempty"`
	ReportedAt string  `json:"reported_at,omitempty"`
	Config     *string `json:"config,omitempty"`
}

type OperationDeviceItem struct {
	ID             string               `json:"id"`
	Name           string               `json:"name"`
	Description    *string              `json:"description,omitempty"`
	IsEnabled      bool                 `json:"is_enabled"`
	IsOnline       bool                 `json:"is_online"`
	DisplayOrder   int                  `json:"display_order"`
	Type           *DeviceTypeRef       `json:"type,omitempty"`
	Zone           *DeviceZoneRef       `json:"zone,omitempty"`
	Controller     *DeviceControllerRef `json:"controller,omitempty"`
	PrimaryControl *PointRef            `json:"primary_control,omitempty"`
	PrimaryState   *PointRef            `json:"primary_state,omitempty"`
	OtherPoints    []*PointRef          `json:"other_points"`
}
