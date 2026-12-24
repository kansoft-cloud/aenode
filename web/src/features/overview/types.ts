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
  runs_24h?: number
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
  error_code?: string
  error_message?: string
  duration_ms: number
  created_at: string
}

export interface OverviewCloud {
  status: "connected" | "configured" | "unconfigured" | "unauthorized" | string
  is_configured: boolean
  is_connected: boolean
  public_url?: string
  node_code?: string
  node_name?: string
  auth_error?: string
  latency_ms: number
  last_ping_at?: string
  session_minutes: number
  url_expires_at?: string
  server_time?: string
}

export interface AggregateControllerNetworkMetrics {
  inbound_bytes_per_sec: number
  outbound_bytes_per_sec: number
  total_inbound_bytes: number
  total_outbound_bytes: number
  total_bytes: number
  estimated_24h_bytes: number
  tracked_controllers: number
  elapsed_sec: number
  warming_up: boolean
  warmup_remaining_sec: number
}

export interface OverviewData {
  health: OverviewHealth
  cloud: OverviewCloud
  kpis: OverviewKPIs
  controller_network?: AggregateControllerNetworkMetrics
  chart_24h: OverviewChartPoint[]
  recent_activities: OverviewRecentActivity[]
}
