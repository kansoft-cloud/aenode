import {
  apiAction,
  apiCursorRequest,
  apiRequest,
  DEFAULT_PAGE_LIMIT,
  type CursorPage,
} from "@/shared/lib/api-client"
import type {
  ActionItem,
  AutomationDeviceOption,
  ConditionItem,
  ConditionLogic,
  ExecutionLogItem,
  RuleItem,
  SceneItem,
  ServerTimeInfo,
  SimpleIOPoint,
  StartupStatusSnapshot,
} from "./types"

export function getStartupStatus(): Promise<StartupStatusSnapshot> {
  return apiRequest<StartupStatusSnapshot>("/api/v1/automation/startup-status")
}

export function getServerTime(signal?: AbortSignal): Promise<ServerTimeInfo> {
  return apiRequest<ServerTimeInfo>("/api/v1/automation/server-time", { signal })
}

export function listRules(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<RuleItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  return apiCursorRequest<RuleItem>(`/api/v1/automation/rules?${qs.toString()}`, { signal })
}

export function getRule(id: string, signal?: AbortSignal): Promise<RuleItem> {
  return apiRequest<RuleItem>(`/api/v1/automation/rules/${id}`, { signal })
}

export function createRule(input: {
  name: string
  is_enabled?: boolean
  priority?: number
  cooldown_sec?: number
  condition_logic?: ConditionLogic
  conditions: ConditionItem[]
  actions: ActionItem[]
}) {
  return apiRequest<RuleItem>("/api/v1/automation/rules", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateRule(
  id: string,
  input: {
    name?: string
    is_enabled?: boolean
    priority?: number
    cooldown_sec?: number
    condition_logic?: ConditionLogic
    conditions?: ConditionItem[]
    actions?: ActionItem[]
  }
) {
  return apiRequest<RuleItem>(`/api/v1/automation/rules/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function toggleRule(id: string, isEnabled: boolean) {
  return apiRequest<RuleItem>(`/api/v1/automation/rules/${id}/toggle`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ is_enabled: isEnabled }),
  })
}

export function triggerRule(id: string) {
  return apiAction(`/api/v1/automation/rules/${id}/trigger`, { method: "POST" })
}

export function deleteRule(id: string) {
  return apiAction(`/api/v1/automation/rules/${id}`, { method: "DELETE" })
}

export function listRuleOrder() {
  return apiRequest<RuleItem[]>("/api/v1/automation/rules/order")
}

export function updateRuleOrder(ruleIds: string[]) {
  return apiAction("/api/v1/automation/rules/order", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ rule_ids: ruleIds }),
  })
}

export function listScenes(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<SceneItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  return apiCursorRequest<SceneItem>(`/api/v1/automation/scenes?${qs.toString()}`, { signal })
}

export function getScene(id: string, signal?: AbortSignal): Promise<SceneItem> {
  return apiRequest<SceneItem>(`/api/v1/automation/scenes/${id}`, { signal })
}

export function listSceneOrder() {
  return apiRequest<SceneItem[]>("/api/v1/automation/scenes/order")
}

export function updateSceneOrder(sceneIds: string[]) {
  return apiAction("/api/v1/automation/scenes/order", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ scene_ids: sceneIds }),
  })
}

export function listAvailableScenes(params: {
  ruleId?: string
  sceneId?: string
  search?: string
  cursor?: string
  limit?: number
  signal?: AbortSignal
}): Promise<CursorPage<SceneItem>> {
  const qs = new URLSearchParams()
  if (params.ruleId) qs.set("rule_id", params.ruleId)
  if (params.sceneId) qs.set("scene_id", params.sceneId)
  if (params.search?.trim()) qs.set("search", params.search.trim())
  if (params.cursor) qs.set("cursor", params.cursor)
  qs.set("limit", String(params.limit && params.limit > 0 ? params.limit : DEFAULT_PAGE_LIMIT))
  return apiCursorRequest<SceneItem>(
    `/api/v1/automation/options/scenes?${qs.toString()}`,
    { signal: params.signal }
  )
}

export function createScene(input: {
  name: string
  actions: ActionItem[]
  resume_on_reboot?: boolean
  resume_delay_sec?: number
}) {
  return apiRequest<SceneItem>("/api/v1/automation/scenes", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateScene(
  id: string,
  input: {
    name?: string
    actions?: ActionItem[]
    resume_on_reboot?: boolean
    resume_delay_sec?: number
  }
) {
  return apiRequest<SceneItem>(`/api/v1/automation/scenes/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteScene(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}`, { method: "DELETE" })
}

export function triggerScene(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}/trigger`, { method: "POST" })
}

export function pauseScene(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}/pause`, { method: "POST" })
}

export function resumeScene(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}/resume`, { method: "POST" })
}

export function stopScene(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}/stop`, { method: "POST" })
}

export function skipSceneStep(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}/skip-step`, { method: "POST" })
}

export interface AutomationLogFilter {
  status?: string
  search?: string
}

export function listAutomationLogs(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  filter?: AutomationLogFilter
): Promise<CursorPage<ExecutionLogItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  if (filter?.status) qs.set("status", filter.status)
  if (filter?.search) qs.set("search", filter.search)
  return apiCursorRequest<ExecutionLogItem>(`/api/v1/automation/logs?${qs.toString()}`)
}

export function clearAutomationLogs() {
  return apiAction("/api/v1/automation/logs", { method: "DELETE" })
}

export function searchIOPoints(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal,
  accessMode?: string
): Promise<CursorPage<SimpleIOPoint>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) qs.set("search", search.trim())
  if (cursor) qs.set("cursor", cursor)
  if (accessMode) qs.set("access_mode", accessMode)
  return apiCursorRequest<SimpleIOPoint>(
    `/api/v1/automation/options/io-points?${qs.toString()}`,
    { signal }
  )
}

export function getIOPoint(id: string): Promise<SimpleIOPoint> {
  return apiRequest<SimpleIOPoint>(`/api/v1/automation/options/io-points/${id}`)
}

export function listAllIOPoints(signal?: AbortSignal): Promise<SimpleIOPoint[]> {
  return searchIOPoints("", undefined, DEFAULT_PAGE_LIMIT, signal).then((r) => r.items)
}

export function searchAutomationDevices(
  purpose: "condition" | "action",
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<AutomationDeviceOption>> {
  const qs = new URLSearchParams({ purpose, limit: String(limit) })
  if (search.trim()) qs.set("search", search.trim())
  if (cursor) qs.set("cursor", cursor)
  return apiCursorRequest<AutomationDeviceOption>(
    `/api/v1/automation/options/devices?${qs.toString()}`,
    { signal }
  )
}

export function getAutomationDevice(
  id: string,
  purpose: "condition" | "action"
): Promise<AutomationDeviceOption> {
  const qs = new URLSearchParams({ purpose })
  return apiRequest<AutomationDeviceOption>(
    `/api/v1/automation/options/devices/${id}?${qs.toString()}`
  )
}
