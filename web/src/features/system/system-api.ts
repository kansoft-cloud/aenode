import {
  apiAction,
  apiCursorRequest,
  apiRequest,
  DEFAULT_PAGE_LIMIT,
  getStoredToken,
  type CursorPage,
} from "@/shared/lib/api-client"
import { withBasePath } from "@/shared/lib/base-path"
import type {
  ActivityLogItem,
  AuditLogItem,
  BoardProfileTemplate,
  CloudConfig,
  ControllerConfig,
  ControllerItem,
  ControllerNetworkMetrics,
  ControllerOrderItem,
  IOPointItem,
  IOPointOrderItem,
  PairingRequestItem,
  RefItem,
  SystemMetricsSnapshot,
} from "./types"

export function listControllers(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<ControllerItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<ControllerItem>(`/api/v1/controllers?${params.toString()}`, { signal })
}

export function getController(id: string, signal?: AbortSignal): Promise<ControllerItem> {
  return apiRequest<ControllerItem>(`/api/v1/controllers/${id}`, { signal })
}

export function listControllerOrder() {
  return apiRequest<ControllerOrderItem[]>("/api/v1/controllers/order")
}

export function updateControllerOrder(controllerIds: string[]) {
  return apiAction("/api/v1/controllers/order", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ controller_ids: controllerIds }),
  })
}

export function getNextControllerCode() {
  return apiRequest<{ code: string }>("/api/v1/controllers/next-code")
}

export function createController(input: {
  code?: string
  name: string
  type_id?: string
  zone_id?: string
  protocol?: string
  is_enabled?: boolean
  simulation_mode?: boolean
}) {
  return apiRequest<ControllerItem>("/api/v1/controllers", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateController(
  id: string,
  input: {
    name?: string
    type_id?: string | null
    zone_id?: string | null
    is_enabled?: boolean
    simulation_mode?: boolean
  }
) {
  return apiRequest<ControllerItem>(`/api/v1/controllers/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteController(id: string) {
  return apiAction(`/api/v1/controllers/${id}`, { method: "DELETE" })
}

export function disconnectController(id: string) {
  return apiAction(`/api/v1/controllers/${id}/disconnect`, { method: "POST" })
}

export function resetControllerNetworkMetrics(id: string) {
  return apiRequest<ControllerNetworkMetrics>(
    `/api/v1/controllers/${id}/network-metrics/reset`,
    { method: "POST" }
  )
}

export function resetAllControllerNetworkMetrics() {
  return apiAction(`/api/v1/controllers/network-metrics/reset`, {
    method: "POST",
  })
}

export function syncControllerRuntimeConfig(id: string) {
  return apiAction(`/api/v1/controllers/${id}/runtime-config/sync`, { method: "POST" })
}

export function uploadControllerFirmware(id: string, file: File) {
  const form = new FormData()
  form.append("file", file)
  return apiRequest<{ sha256: string; size: number }>(
    `/api/v1/controllers/${id}/firmware`,
    {
      method: "POST",
      body: form,
    }
  )
}

export function listPairings(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT
): Promise<CursorPage<PairingRequestItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<PairingRequestItem>(`/api/v1/controllers/pairings?${params.toString()}`)
}

export function approvePairing(
  id: string,
  input: {
    mode: "create" | "existing"
    controller_id?: string
    name?: string
    code?: string
    type_id?: string
    zone_id?: string
    is_enabled?: boolean
  }
) {
  return apiRequest<ControllerItem>(`/api/v1/controllers/pairings/${id}/approve`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export interface ControllerIOPointOption {
  id: string
  name: string
  code: string
}

export function listControllerIOPointOptions(
  controllerId: string,
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<ControllerIOPointOption>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (cursor) params.set("cursor", cursor)
  if (search.trim()) params.set("search", search.trim())
  return apiCursorRequest<ControllerIOPointOption>(
    `/api/v1/controllers/${controllerId}/options/io-points?${params.toString()}`,
    { signal }
  )
}

export function listControllerIOPoints(
  controllerId: string,
  cursor?: string,
  search?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<IOPointItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (cursor) params.set("cursor", cursor)
  if (search?.trim()) params.set("q", search.trim())
  return apiCursorRequest<IOPointItem>(
    `/api/v1/controllers/${controllerId}/io-points?${params.toString()}`,
    { signal }
  )
}

export function listControllerIOPointOrder(controllerId: string) {
  return apiRequest<IOPointOrderItem[]>(
    `/api/v1/controllers/${controllerId}/io-points/order`
  )
}

export function updateControllerIOPointOrder(
  controllerId: string,
  ioPointIds: string[]
) {
  return apiAction(`/api/v1/controllers/${controllerId}/io-points/order`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ io_point_ids: ioPointIds }),
  })
}

export function createIOPoint(
  controllerId: string,
  input: {
    code: string
    name: string
    role: string
    data_type: string
    access_mode: string
    unit?: string
    config?: string
  }
) {
  return apiRequest<IOPointItem>(`/api/v1/controllers/${controllerId}/io-points`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ...input, controller_id: controllerId }),
  })
}

export function updateIOPoint(
  pointId: string,
  input: {
    name?: string
    role?: string
    data_type?: string
    access_mode?: string
    unit?: string | null
    config?: string
  }
) {
  return apiRequest<IOPointItem>(`/api/v1/io-points/${pointId}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteIOPoint(pointId: string) {
  return apiAction(`/api/v1/io-points/${pointId}`, { method: "DELETE" })
}

export function writeIOPoint(pointId: string, value: unknown) {
  return apiAction(`/api/v1/io-points/${pointId}/write`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ value }),
  })
}

export function simulateIOPoint(pointId: string, value: unknown) {
  return apiAction(`/api/v1/io-points/${pointId}/simulate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ value }),
  })
}

let cachedBoardProfiles: BoardProfileTemplate[] | null = null

export function listBoardProfiles(signal?: AbortSignal) {
  if (cachedBoardProfiles) {
    return Promise.resolve(cachedBoardProfiles)
  }
  return apiRequest<BoardProfileTemplate[]>("/api/v1/controllers/board-profiles", {
    signal,
  }).then((profs) => {
    cachedBoardProfiles = profs
    return profs
  })
}

export function getControllerConfig(controllerId: string, signal?: AbortSignal) {
  return apiRequest<ControllerConfig>(`/api/v1/controllers/${controllerId}/config`, {
    signal,
  })
}

export function saveControllerConfig(
  controllerId: string,
  input: { board_profile: string; config_json: string }
) {
  return apiRequest<ControllerConfig>(`/api/v1/controllers/${controllerId}/config`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function applyControllerConfig(controllerId: string) {
  return apiRequest<ControllerConfig>(
    `/api/v1/controllers/${controllerId}/config/apply`,
    { method: "POST" }
  )
}

export function listZoneOptions(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<RefItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<RefItem>(`/api/v1/controllers/options/zones?${params.toString()}`, {
    signal,
  })
}

export function listControllerTypeOptions(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<RefItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<RefItem>(`/api/v1/controller-types?${params.toString()}`, {
    signal,
  })
}

export function createControllerType(name: string) {
  return apiRequest<RefItem>("/api/v1/controller-types", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  })
}

export function getSystemMetrics() {
  return apiRequest<SystemMetricsSnapshot>("/api/v1/system/metrics")
}

export function getCloudConfig() {
  return apiRequest<CloudConfig>("/api/v1/system/cloud-config")
}

export function saveCloudConfig(input: { cloud_url: string; node_token: string }) {
  return apiRequest<CloudConfig>("/api/v1/system/cloud-config", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function unlinkCloudConfig() {
  return apiAction("/api/v1/system/cloud-config", { method: "DELETE" })
}

export interface ActivityLogFilter {
  sourceType?: string
  status?: string
  search?: string
  fromDate?: string
}

export function listActivityLogs(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  filter?: ActivityLogFilter,
  signal?: AbortSignal
): Promise<CursorPage<ActivityLogItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (cursor) params.set("cursor", cursor)
  if (filter?.sourceType) params.set("source_type", filter.sourceType)
  if (filter?.status) params.set("status", filter.status)
  if (filter?.search) params.set("search", filter.search)
  if (filter?.fromDate) params.set("from_date", filter.fromDate)
  return apiCursorRequest<ActivityLogItem>(`/api/v1/activity-logs?${params.toString()}`, {
    signal,
  })
}

export interface AuditLogFilter {
  status?: string
  resourceType?: string
  fromDate?: string
}

export function listAuditLogs(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  filter?: AuditLogFilter,
  signal?: AbortSignal
): Promise<CursorPage<AuditLogItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (cursor) params.set("cursor", cursor)
  if (filter?.status) params.set("status", filter.status)
  if (filter?.resourceType) params.set("resource_type", filter.resourceType)
  if (filter?.fromDate) params.set("from_date", filter.fromDate)
  return apiCursorRequest<AuditLogItem>(`/api/v1/system/audit-logs?${params.toString()}`, {
    signal,
  })
}

export async function downloadBackupArchive(): Promise<void> {
  const token = getStoredToken()
  const headers = new Headers()
  if (token) headers.set("Authorization", `Bearer ${token}`)

  const res = await fetch(withBasePath("/api/v1/system/backup/export"), { headers })
  if (!res.ok) throw new Error(`Export failed (${res.status})`)

  const disposition = res.headers.get("Content-Disposition") || ""
  const match = disposition.match(/filename="?([^"]+)"?/)
  const filename = match?.[1] || `node-backup-${Date.now()}.db.gz`

  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

export function uploadBackupArchive(file: File) {
  const form = new FormData()
  form.append("file", file)
  return apiRequest<{ message: string }>("/api/v1/system/backup/import", {
    method: "POST",
    body: form,
  })
}
