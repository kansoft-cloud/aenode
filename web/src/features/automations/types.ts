export interface NamedRef {
  id: string
  name: string
  role?: string
  data_type?: string
  unit?: string
  config?: string
}

export type ConditionLogic = "and" | "or"

export interface ScheduleSpec {
  mode: "cron" | "interval" | "once"
  time?: string
  days?: number[]
  interval_sec?: number
  at?: string
}

export interface ServerTimeInfo {
  time: string
  timezone: string
  offset: string
}

export interface ConditionItem {
  type?: "" | "device" | "io_point" | "time_range" | "schedule"
  target_id?: string
  point_id?: string
  target?: NamedRef
  device?: NamedRef
  operator?: "eq" | "neq" | "gt" | "gte" | "lt" | "lte" | "changed"
  value?: unknown
  schedule?: ScheduleSpec
  start_time?: string
  end_time?: string
  days?: number[]
}

export interface ActionItem {
  type: "" | "device_control" | "iopoint_write" | "delay" | "run_scene" | "wait_for_condition"
  target_id?: string
  point_id?: string
  target?: NamedRef
  device?: NamedRef
  scene?: NamedRef
  value?: unknown
  duration_sec?: number
}

export type SceneLiveBrief = "running" | "paused"

export interface RuleLiveState {
  status: "idle" | "running" | "success" | "failed" | "cooldown" | string
  conditions_met?: boolean[]
  pulse_indices?: number[]
  all_met: boolean
  active_step?: number
  steps?: SceneStepState[]
  scene_states?: Record<string, SceneLiveBrief>
  timestamp: string
}

export interface RuleStatusEventPayload extends RuleLiveState {
  rule_id: string
}

export interface RuleItem {
  id: string
  name: string
  is_enabled: boolean
  priority: number
  cooldown_sec: number
  condition_logic?: ConditionLogic
  conditions: ConditionItem[]
  actions: ActionItem[]
  live_state?: RuleLiveState | null
  created_at: string
  updated_at: string
}

export type SceneStepStatus =
  | "pending"
  | "running"
  | "paused"
  | "success"
  | "failed"
  | "stopped"

export interface SceneStepState {
  step: number
  status: SceneStepStatus
  error_code?: string
  error_message?: string
  target_name?: string
}

export interface SceneRunState {
  status: "running" | "paused" | "completed" | "stopped" | "error" | string
  current_step: number
  total_steps: number
  remaining_sec?: number
  started_at?: string
  finished_at?: string
  duration_ms?: number
  error?: string
  steps?: SceneStepState[]
}

export interface SceneItem {
  id: string
  name: string
  actions: ActionItem[]
  resume_on_reboot: boolean
  resume_delay_sec: number
  is_running: boolean
  is_paused: boolean
  current_step: number
  remaining_sec?: number
  last_run?: SceneRunState | null
}

export interface ExecutionLogItem {
  id: string
  rule_id: string
  rule_name: string
  status: "fired" | "skipped" | "error" | string
  reason?: string
  duration_ms: number
  triggered_at: string
}

export interface SimpleIOPoint {
  id: string
  code: string
  name: string
  role?: string
  data_type: string
  access_mode?: string
  unit?: string
  config?: string
  controller_id?: string
}

export interface AutomationDevicePointOption {
  id: string
  name: string
  code: string
  role: string
  data_type: string
  access_mode: string
  unit?: string
  config?: string
}

export interface AutomationDeviceOption {
  id: string
  name: string
  is_enabled: boolean
  primary_feedback_io_point_id?: string
  primary_command_io_point_id?: string
  points: AutomationDevicePointOption[]
}

export interface WaitingItemStatus {
  id: string
  name: string
  controller_ids: string[]
  started_at: string
}

export interface StartupErrorStatus {
  id: string
  name: string
  controller_ids: string[]
  error: string
  failed_at: string
}

export interface StartupStatusSnapshot {
  active: boolean
  timeout_sec: number
  remaining_sec: number
  deadline?: string
  waiting_rules: WaitingItemStatus[]
  waiting_scenes: WaitingItemStatus[]
  rule_errors?: Record<string, StartupErrorStatus>
}
