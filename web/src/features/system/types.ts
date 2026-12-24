export interface RefItem {
  id: string
  name: string
  code?: string
}

export interface ControllerEdgeRuntime {
  is_online: boolean
  last_seen_at?: string
  firmware_version?: string
  mac_address?: string
  ip_address?: string
  hardware_rev?: string
}

export interface ControllerItem {
  id: string
  code: string
  name: string
  description?: string
  type_id?: string
  zone_id?: string
  protocol: string
  is_enabled: boolean
  is_online: boolean
  simulation_mode?: boolean
  display_order?: number
  last_seen_at?: string
  created_at: string
  updated_at: string
  type?: RefItem
  zone?: RefItem
  runtime?: {
    edge: ControllerEdgeRuntime
  }
}

export interface ControllerOrderItem {
  id: string
  code: string
  name: string
  is_enabled: boolean
  is_online: boolean
  simulation_mode?: boolean
  display_order: number
  type?: RefItem
  zone?: RefItem
}

export interface ControllerTelemetryMetrics {
  cpu?: number
  ru?: number
  rt?: number
  tp?: number
  up?: number
  rs?: number
  err?: number
}

export interface ControllerTelemetryState {
  cpu: number | null
  ramPercent: number | null
  ramUsedKb: number | null
  ramTotalKb: number | null
  rssi: number | null
  temp: number | null
  uptimeSec: number | null
  lastSeenAt?: string | null
  receivedAtMs: number
}

export interface ControllerNetworkMetrics {
  controller_id: string
  inbound_bytes_per_sec: number
  outbound_bytes_per_sec: number
  total_inbound_bytes: number
  total_outbound_bytes: number
  total_bytes: number
  steady_state_bytes: number
  started_at: string
  elapsed_sec: number
  estimated_24h_bytes: number
  warming_up: boolean
  warmup_remaining_sec: number
}

export interface PairingRequestItem {
  id: string
  device_id: string
  firmware_version?: string
  status: string
  client_ip?: string
  expires_at: string
  controller_id?: string
}

export interface IOPointItem {
  id: string
  controller_id: string
  device_id?: string
  code: string
  name: string
  role: string
  data_type: string
  access_mode: string
  unit?: string
  last_value?: string
  last_seen_at?: string
  config?: string
  value?: unknown
  device?: RefItem
}

export interface IOPointOrderItem {
  id: string
  controller_id: string
  code: string
  name: string
  role: string
  display_order: number
}

export interface ControllerConfig {
  id: string
  controller_id: string
  board_profile: string
  config_json: string
  apply_status: string
  applied_at?: string
  apply_error?: string
}

export interface BoardProfileTemplate {
  id: string
  aliases?: string[]
  name: string
  description?: string
  is_custom?: boolean
  has_rs485?: boolean
  has_can?: boolean
  default_config: Record<string, unknown>
}

export interface SystemMetricsSnapshot {
  health?: { score: number; status: string }
  cpu?: { percent: number }
  memory?: { used_bytes: number; total_bytes: number; percent: number }
  disk?: { used_bytes: number; total_bytes: number; percent: number }
  network?: { rx_bytes_per_sec: number; tx_bytes_per_sec: number }
  system?: { uptime_sec: number }
}

export interface CloudConfig {
  cloud_url: string
  token_prefix?: string
  public_url?: string
  node_code?: string
  node_name?: string
  is_configured: boolean
  is_connected: boolean
  auth_error?: string
  status: "connected" | "configured" | "unconfigured" | "unauthorized" | string
}

export interface ActivityConditionSnapshot {
  type: string
  target_name?: string
  operator?: string
  expected_value?: unknown
  expected_label?: string
  actual_value?: unknown
  actual_label?: string
  start_time?: string
  end_time?: string
  days?: number[]
  met: boolean
}

export interface ActivityActionSnapshot {
  type: string
  target_name?: string
  value?: unknown
  value_label?: string
  status: string
  error_code?: string
  error_message?: string
  duration_ms?: number
}

export interface ActivityDetails {
  point_code?: string
  controller_name?: string
  device_name?: string
  conditions?: ActivityConditionSnapshot[]
  actions?: ActivityActionSnapshot[]
}

export interface ActivityLogItem {
  id: string
  source_type: string
  source_name: string
  action_type: string
  target_type: string
  target_name?: string
  details?: ActivityDetails
  status: string
  error_code?: string
  error_message?: string
  duration_ms: number
  created_at: string
}

export interface AuditLogItem {
  id: string
  actor_type?: string
  actor_id?: string
  actor_name: string
  actor_identifier?: string
  action: string
  resource_type: string
  resource_id?: string
  resource_name?: string
  status: string
  error_code?: string
  reason?: string
  before_data?: unknown
  after_data?: unknown
  metadata?: unknown
  created_at: string
}
