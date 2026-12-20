export interface OverviewHealth {
  score: number
  status: "good" | "warning" | "critical" | string
  uptime_sec: number
  cpu_percent: number
  memory_percent: number
  memory_used_bytes: number
  memory_total_bytes: number
  disk_percent: number
  disk_used_bytes: number
  disk_total_bytes: number
  network_rx_bytes_sec: number
  network_tx_bytes_sec: number
  db_size_bytes: number
  db_estimated_gzip_bytes: number
}

export interface KPIItem {
  active: number
  total: number
}

export interface OverviewKPIs {
  controllers: KPIItem
  devices: KPIItem
  rules: KPIItem
  scenes: KPIItem
  alerts: KPIItem
}

export interface OverviewChartPoint {
  hour: string
  rule_runs: number
  io_events: number
}

export interface OverviewRecentActivity {
  id: string
  source_type: string
  source_name: string
  action_type: string
  target_name: string
  title: string
  subtitle: string
  status: string
  created_at: string
}

export interface OverviewData {
  health: OverviewHealth
  kpis: OverviewKPIs
  chart_24h: OverviewChartPoint[]
  recent_activities: OverviewRecentActivity[]
}
