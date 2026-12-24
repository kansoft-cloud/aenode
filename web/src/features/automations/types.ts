export interface NamedRef {
  id: string
  name: string
  role?: string
  data_type?: string
  unit?: string
  config?: string
}

export type ConditionLogic = "and" | "or"
export type ConcurrencyMode = "single" | "restart"
export type WaitTimeoutAction = "stop" | "continue"

export interface ScheduleSpec {
  mode: "cron" | "interval" | "once"
  time?: string
  days?: number[]
  interval_sec?: number
  start_time?: string
  end_time?: string
  at?: string
}

export interface ServerTimeInfo {
  time: string
  timezone: string
  offset: string
}

export interface ConditionItem {
  type?: "" | "device" | "io_point" | "time_range" | "schedule" | "trigger"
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
  type: "" | "device_control" | "iopoint_write" | "delay" | "run_scene" | "stop_scene" | "wait_for_condition"
  target_id?: string
  point_id?: string
  target?: NamedRef
  device?: NamedRef
  scene?: NamedRef
  value?: unknown
  duration_sec?: number
  continue_on_error?: boolean
  conditions?: ConditionItem[]
  condition_logic?: ConditionLogic
  timeout_action?: WaitTimeoutAction
}

export interface AutomationTriggerItem {
  id: string
  name?: string
  type: "" | "device" | "io_point" | "schedule"
  target_id?: string
  point_id?: string
  target?: NamedRef
  device?: NamedRef
  operator?: "eq" | "neq" | "gt" | "gte" | "lt" | "lte" | "changed"
  value?: unknown
  schedule?: ScheduleSpec
}

export interface FlowBranchItem {
  id: string
  condition_logic?: ConditionLogic
  conditions: ConditionItem[]
  steps: FlowStepItem[]
}

export type FlowStepType =
  | "device_control"
  | "iopoint_write"
  | "run_scene"
  | "stop_scene"
  | "delay"
  | "wait_for_condition"
  | "if"

export interface FlowStepItem {
  id: string
  type: FlowStepType | ""
  target_id?: string
  point_id?: string
  target?: NamedRef
  device?: NamedRef
  scene?: NamedRef
  value?: unknown
  duration_sec?: number
  continue_on_error?: boolean
  conditions?: ConditionItem[]
  condition_logic?: ConditionLogic
  timeout_action?: WaitTimeoutAction
  branches?: FlowBranchItem[]
  else_steps?: FlowStepItem[]
}

export type SceneLiveBrief = "running" | "paused"

export interface AutomationLiveState {
  status: "idle" | "running" | "success" | "failed" | "stopped" | "cooldown" | string
  active_step_id?: string
  active_step_label?: string
  completed_steps?: number
  total_steps?: number
  remaining_sec?: number
  step_states?: Record<string, SceneStepState>
  timestamp: string
}

export interface AutomationStatusEventPayload extends AutomationLiveState {
  automation_id: string
}

export interface AutomationItem {
  id: string
  name: string
  is_enabled: boolean
  mode: ConcurrencyMode
  cooldown_sec: number
  display_order?: number
  triggers: AutomationTriggerItem[]
  steps: FlowStepItem[]
  live_state?: AutomationLiveState | null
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
  automation_id: string
  automation_name: string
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
  waiting_automations: WaitingItemStatus[]
  waiting_scenes: WaitingItemStatus[]
  automation_errors?: Record<string, StartupErrorStatus>
}
