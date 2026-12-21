package cloud

type Config struct {
	CloudURL       string `json:"cloud_url"`
	NodeToken      string `json:"node_token,omitempty"`
	TokenPrefix    string `json:"token_prefix,omitempty"`
	PublicURL      string `json:"public_url,omitempty"`
	NodeCode       string `json:"node_code,omitempty"`
	NodeName       string `json:"node_name,omitempty"`
	IsConfigured   bool   `json:"is_configured"`
	IsConnected    bool   `json:"is_connected"`
	AuthError      string `json:"auth_error,omitempty"`
	Status         string `json:"status"` // "configured", "unconfigured", "connected", "unauthorized"
	LatencyMs      int64  `json:"latency_ms"`
	LastPingAt     string `json:"last_ping_at,omitempty"`
	SessionMinutes int    `json:"session_minutes"`
	URLExpiresAt   string `json:"url_expires_at,omitempty"`
	ServerTime     string `json:"server_time,omitempty"`
}

// PublicStatus là tập thông tin an toàn (không chứa token/cloud_url) cho Overview và WebSocket.
type PublicStatus struct {
	Status         string `json:"status"`
	IsConfigured   bool   `json:"is_configured"`
	IsConnected    bool   `json:"is_connected"`
	PublicURL      string `json:"public_url,omitempty"`
	NodeCode       string `json:"node_code,omitempty"`
	NodeName       string `json:"node_name,omitempty"`
	AuthError      string `json:"auth_error,omitempty"`
	LatencyMs      int64  `json:"latency_ms"`
	LastPingAt     string `json:"last_ping_at,omitempty"`
	SessionMinutes int    `json:"session_minutes"`
	URLExpiresAt   string `json:"url_expires_at,omitempty"`
	ServerTime     string `json:"server_time,omitempty"`
}

type SaveConfigRequest struct {
	CloudURL  string `json:"cloud_url"`
	NodeToken string `json:"node_token"`
}
