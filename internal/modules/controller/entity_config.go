package controller

type ControllerConfig struct {
	ID               string  `json:"id"`
	ControllerID     string  `json:"controller_id"`
	BoardProfile     string  `json:"board_profile"`
	ConfigJSON       string  `json:"config_json"`
	ConfigSHA256     *string `json:"config_sha256,omitempty"`
	RuntimeJSON      *string `json:"runtime_json,omitempty"`
	ApplyStatus      string  `json:"apply_status"`
	ApplyRequestedAt *string `json:"apply_requested_at,omitempty"`
	AppliedAt        *string `json:"applied_at,omitempty"`
	ApplyError       *string `json:"apply_error,omitempty"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

type SaveControllerConfigInput struct {
	BoardProfile string `json:"board_profile"`
	ConfigJSON   string `json:"config_json"`
}
