export interface RoleItem {
  id: string
  name: string
  description?: string
  permissions: Record<string, string>
  is_system: boolean
}

export interface UserItem {
  id: string
  username: string
  display_name: string
  role_id: string
  status: string
  is_system?: boolean
  role?: RoleItem
}

export interface CatalogTypeItem {
  id: string
  name: string
  description?: string
}

export type CatalogKind = "zone" | "device" | "controller"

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
  latency_ms?: number
  last_ping_at?: string
  session_minutes?: number
  url_expires_at?: string
  server_time?: string
}

export interface CloudBackupPolicy {
  enabled: boolean
  plan_code: "free" | "pro" | "enterprise" | string
  max_size_bytes: number
  max_backups: number
  auto_interval_hours: number
  auto_leeway_minutes: number
  manual_cooldown_minutes: number
  next_auto_due_at?: string
  manual_cooldown_until?: string
  last_sha256?: string
  in_grace_period: boolean
}

export interface CloudBackupStatus {
  cloud_linked: boolean
  auto_enabled: boolean
  in_progress: boolean
  db_size_bytes: number
  policy?: CloudBackupPolicy
  policy_fetched_at?: string
  policy_error?: string
  last_pushed_at?: string
  last_pushed_sha256?: string
  last_size_bytes: number
  last_error?: string
  last_error_at?: string
}

export interface CloudBackupPushResult {
  file_name: string
  size_bytes: number
  sha256: string
  deduplicated: boolean
  created_at: string
}

export interface SystemNodeInfo {
  version: string
  commit?: string
  build_date?: string
  os: string
  arch: string
  run_mode: string
}

export interface SystemUpdateCheck {
  current_version: string
  latest_version: string
  has_update: boolean
  same_version_diff_hash: boolean
  asset_name: string
  expected_sha256: string
  current_sha256: string
  release_url: string
  checked_at: string
}

export type SystemUpdateStage =
  | "idle"
  | "checking"
  | "downloading"
  | "verifying"
  | "applying"
  | "restarting"
  | "failed"

export interface SystemUpdateProgress {
  stage: SystemUpdateStage
  downloaded_bytes: number
  total_bytes: number
  percent: number
  target_version?: string
  error?: string
}

export interface SystemUpdateStatus {
  node: SystemNodeInfo
  last_check: SystemUpdateCheck | null
  progress: SystemUpdateProgress
}
