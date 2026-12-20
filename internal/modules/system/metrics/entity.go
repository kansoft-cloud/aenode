package metrics

// HealthMetrics chứa điểm sức khoẻ và trạng thái tổng hợp.
type HealthMetrics struct {
	Score  int    `json:"score"`  // 0 - 100
	Status string `json:"status"` // "excellent", "stable", "warning", "degraded", "critical"
}

// CPUMetrics chứa phần trăm sử dụng CPU.
type CPUMetrics struct {
	Percent float64 `json:"percent"` // 0.0 - 100.0
}

// MemoryMetrics chứa số liệu RAM hệ thống hoặc container.
type MemoryMetrics struct {
	UsedBytes  uint64  `json:"used_bytes"`
	TotalBytes uint64  `json:"total_bytes"`
	Percent    float64 `json:"percent"`
}

// DiskMetrics chứa số liệu dung lượng phân vùng data.
type DiskMetrics struct {
	UsedBytes  uint64  `json:"used_bytes"`
	TotalBytes uint64  `json:"total_bytes"`
	Percent    float64 `json:"percent"`
}

// NetworkMetrics chứa tốc độ truyền nhận mạng tức thời theo chu kỳ.
type NetworkMetrics struct {
	RxBytesPerSec uint64 `json:"rx_bytes_per_sec"`
	TxBytesPerSec uint64 `json:"tx_bytes_per_sec"`
}

// SystemInfoMetrics chứa thông tin chung hệ thống.
type SystemInfoMetrics struct {
	UptimeSec int64 `json:"uptime_sec"`
}

// DatabaseMetrics chứa dung lượng file DB (kèm WAL) và ước lượng sau khi nén .gz.
type DatabaseMetrics struct {
	SizeBytes          uint64 `json:"size_bytes"`
	EstimatedGzipBytes uint64 `json:"estimated_gzip_bytes"`
}

// Snapshot chứa toàn bộ chỉ số giám sát phục vụ API và WebSocket.
type Snapshot struct {
	GeneratedAt string            `json:"generated_at"`
	Health      HealthMetrics     `json:"health"`
	CPU         CPUMetrics        `json:"cpu"`
	Memory      MemoryMetrics     `json:"memory"`
	Disk        DiskMetrics       `json:"disk"`
	Network     NetworkMetrics    `json:"network"`
	System      SystemInfoMetrics `json:"system"`
	Database    DatabaseMetrics   `json:"database"`
}
