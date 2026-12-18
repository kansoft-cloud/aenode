package cloud

type Config struct {
	CloudURL     string `json:"cloud_url"`
	NodeToken    string `json:"node_token,omitempty"`
	TokenPrefix  string `json:"token_prefix,omitempty"`
	PublicURL    string `json:"public_url,omitempty"`
	NodeCode     string `json:"node_code,omitempty"`
	NodeName     string `json:"node_name,omitempty"`
	IsConfigured bool   `json:"is_configured"`
	IsConnected  bool   `json:"is_connected"`
	AuthError    string `json:"auth_error,omitempty"`
	Status       string `json:"status"` // "configured", "unconfigured", "connected", "unauthorized"
}

type SaveConfigRequest struct {
	CloudURL  string `json:"cloud_url"`
	NodeToken string `json:"node_token"`
}
