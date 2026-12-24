package overview

import "github.com/kansoft-cloud/aenode/internal/modules/controller"

// OverviewHealth chứa các chỉ số sức khoẻ và tài nguyên phần cứng của Edge Node.
type OverviewHealth struct {
	Score                int     `json:"score"`
	Status               string  `json:"status"` // "good", "warning", "critical"
	UptimeSec            int64   `json:"uptime_sec"`
	CPUPercent           float64 `json:"cpu_percent"`
	MemoryPercent        float64 `json:"memory_percent"`
	MemoryUsedBytes      uint64  `json:"memory_used_bytes"`
	MemoryTotalBytes     uint64  `json:"memory_total_bytes"`
	DiskPercent          float64 `json:"disk_percent"`
	DiskUsedBytes        uint64  `json:"disk_used_bytes"`
	DiskTotalBytes       uint64  `json:"disk_total_bytes"`
	NetworkRxBytesPerSec float64 `json:"network_rx_bytes_sec"`
	NetworkTxBytesPerSec float64 `json:"network_tx_bytes_sec"`
	DBSizeBytes          uint64  `json:"db_size_bytes"`
	DBEstimatedGzipBytes uint64  `json:"db_estimated_gzip_bytes"`
}

// KPIItem đếm số lượng active (hoặc online) trên tổng số.
type KPIItem struct {
	Active  int `json:"active"`
	Total   int `json:"total"`
	Runs24h int `json:"runs_24h,omitempty"`
}

// OverviewKPIs gom nhóm các thẻ KPI chính ở tầng 2.
type OverviewKPIs struct {
	Controllers KPIItem `json:"controllers"`
	Devices     KPIItem `json:"devices"`
	Rules       KPIItem `json:"rules"`
	Scenes      KPIItem `json:"scenes"`
	Alerts      KPIItem `json:"alerts"`
}

// OverviewChartPoint biểu thị một mốc giờ trong chuỗi 24 giờ của biểu đồ hoạt động.
type OverviewChartPoint struct {
	Hour     string `json:"hour"`      // Định dạng "14:00"
	RuleRuns int    `json:"rule_runs"` // Số lần thực thi kịch bản / luật tự động
	IOEvents int    `json:"io_events"` // Số sự kiện thay đổi trạng thái / ghi IO
}

// OverviewRecentActivity thông tin sự kiện gần nhất hiển thị ở tầng 4.
type OverviewRecentActivity struct {
	ID           string `json:"id"`
	SourceType   string `json:"source_type"`
	SourceName   string `json:"source_name"`
	ActionType   string `json:"action_type"`
	TargetName   string `json:"target_name"`
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle"`
	Status       string `json:"status"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	DurationMs   int64  `json:"duration_ms"`
	CreatedAt    string `json:"created_at"`
}

// OverviewCloud thông tin trạng thái Cloud Tunnel an toàn hiển thị trên Tổng quan.
type OverviewCloud struct {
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

// OverviewData toàn bộ dữ liệu trả về cho màn hình Tổng quan.
type OverviewData struct {
	Health            OverviewHealth                       `json:"health"`
	Cloud             OverviewCloud                        `json:"cloud"`
	KPIs              OverviewKPIs                         `json:"kpis"`
	ControllerNetwork *controller.AggregateNetworkSnapshot `json:"controller_network,omitempty"`
	Chart24h          []OverviewChartPoint                 `json:"chart_24h"`
	RecentActivities  []OverviewRecentActivity             `json:"recent_activities"`
}
