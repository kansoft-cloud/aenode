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
  AutomationItem,
  AutomationTriggerItem,
  ConcurrencyMode,
  ExecutionLogItem,
  FlowStepItem,
  SceneItem,
  ServerTimeInfo,
  SimpleIOPoint,
  StartupStatusSnapshot,
} from "./types"

export function getStartupStatus(signal?: AbortSignal): Promise<StartupStatusSnapshot> {
  return apiRequest<StartupStatusSnapshot>("/api/v1/automation/startup-status", { signal })
}

const SERVER_TIME_TTL_MS = 5 * 60_000
let cachedServerTime: ServerTimeInfo | null = null
let cachedServerTimeAt = 0

export function getServerTime(signal?: AbortSignal): Promise<ServerTimeInfo> {
  if (cachedServerTime && Date.now() - cachedServerTimeAt < SERVER_TIME_TTL_MS) {
    return Promise.resolve(cachedServerTime)
  }
  return apiRequest<ServerTimeInfo>("/api/v1/automation/server-time", { signal }).then(
    (info) => {
      cachedServerTime = info
      cachedServerTimeAt = Date.now()
      return info
    }
  )
}

export function listAutomations(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<AutomationItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  return apiCursorRequest<AutomationItem>(`/api/v1/automations?${qs.toString()}`, { signal })
}

export function getAutomation(id: string, signal?: AbortSignal): Promise<AutomationItem> {
  return apiRequest<AutomationItem>(`/api/v1/automations/${id}`, { signal })
}

export function createAutomation(input: {
  name: string
  is_enabled?: boolean
  mode?: ConcurrencyMode
  cooldown_sec?: number
  triggers: AutomationTriggerItem[]
  steps: FlowStepItem[]
}) {
  return apiRequest<AutomationItem>("/api/v1/automations", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateAutomation(
  id: string,
  input: {
    name?: string
    is_enabled?: boolean
    mode?: ConcurrencyMode
    cooldown_sec?: number
    triggers?: AutomationTriggerItem[]
    steps?: FlowStepItem[]
  }
) {
  return apiRequest<AutomationItem>(`/api/v1/automations/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function toggleAutomation(id: string, isEnabled: boolean) {
  return apiRequest<AutomationItem>(`/api/v1/automations/${id}/toggle`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ is_enabled: isEnabled }),
  })
}

export function triggerAutomation(id: string) {
  return apiAction(`/api/v1/automations/${id}/trigger`, { method: "POST" })
}

export function stopAutomation(id: string) {
  return apiAction(`/api/v1/automations/${id}/stop`, { method: "POST" })
}

export function deleteAutomation(id: string) {
  return apiAction(`/api/v1/automations/${id}`, { method: "DELETE" })
}

export function listAutomationOrder() {
  return apiRequest<AutomationItem[]>("/api/v1/automations/order")
}

export function updateAutomationOrder(automationIds: string[]) {
  return apiAction("/api/v1/automations/order", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ automation_ids: automationIds }),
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
  automationId?: string
  sceneId?: string
  search?: string
  cursor?: string
  limit?: number
  signal?: AbortSignal
}): Promise<CursorPage<SceneItem>> {
  const qs = new URLSearchParams()
  if (params.automationId) qs.set("automation_id", params.automationId)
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

export function resetScene(id: string) {
  return apiAction(`/api/v1/automation/scenes/${id}/reset`, { method: "POST" })
}

export interface AutomationLogFilter {
  status?: string
  search?: string
}

export function listAutomationLogs(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  filter?: AutomationLogFilter,
  signal?: AbortSignal
): Promise<CursorPage<ExecutionLogItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  if (filter?.status) qs.set("status", filter.status)
  if (filter?.search) qs.set("search", filter.search)
  return apiCursorRequest<ExecutionLogItem>(`/api/v1/automation/logs?${qs.toString()}`, {
    signal,
  })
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

export function getIOPoint(id: string, signal?: AbortSignal): Promise<SimpleIOPoint> {
  return apiRequest<SimpleIOPoint>(`/api/v1/automation/options/io-points/${id}`, { signal })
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
  purpose: "condition" | "action",
  signal?: AbortSignal
): Promise<AutomationDeviceOption> {
  const qs = new URLSearchParams({ purpose })
  return apiRequest<AutomationDeviceOption>(
    `/api/v1/automation/options/devices/${id}?${qs.toString()}`,
    { signal }
  )
}
