import {
  apiAction,
  apiCursorRequest,
  apiRequest,
  DEFAULT_PAGE_LIMIT,
  type CursorPage,
} from "@/shared/lib/api-client"
import type {
  AvailableIOPoint,
  DeviceItem,
  DeviceOrderItem,
  OperationDeviceItem,
  PointRef,
  RefItem,
  ZoneItem,
  ZoneOrderInputItem,
  ZoneOrderItem,
} from "./types"

export function listOperations(
  zoneId = "",
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<OperationDeviceItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (zoneId) params.set("zone_id", zoneId)
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<OperationDeviceItem>(`/api/v1/operations?${params.toString()}`, {
    signal,
  })
}

export function writeOperationPoint(pointId: string, value: unknown) {
  return apiAction(`/api/v1/io-points/${pointId}/write`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ value }),
  })
}

export function listZones(
  search = "",
  cursor?: string,
  parentId = "",
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<ZoneItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) {
    params.set("search", search.trim())
  } else if (parentId) {
    params.set("parent_id", parentId)
  }
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<ZoneItem>(`/api/v1/zones?${params.toString()}`, { signal })
}

export function getZone(id: string, signal?: AbortSignal) {
  return apiRequest<ZoneItem>(`/api/v1/zones/${id}`, { signal })
}

export function listZoneOrder(parentId = "") {
  const params = new URLSearchParams()
  if (parentId) params.set("parent_id", parentId)
  const qs = params.toString()
  return apiRequest<ZoneOrderItem[]>(qs ? `/api/v1/zones/order?${qs}` : "/api/v1/zones/order")
}

export function updateZoneOrder(items: ZoneOrderInputItem[]) {
  return apiAction("/api/v1/zones/order", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ items }),
  })
}

export function listDeviceZoneOptions(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<ZoneItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<ZoneItem>(`/api/v1/devices/options/zones?${params.toString()}`, {
    signal,
  })
}

export function listZoneParentOptions(
  excludeId?: string,
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<RefItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (excludeId) params.set("exclude_id", excludeId)
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<RefItem>(`/api/v1/zones/options/parents?${params.toString()}`, {
    signal,
  })
}

export function listZoneTypes(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<RefItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<RefItem>(`/api/v1/zone-types?${params.toString()}`, { signal })
}

export function createZoneType(name: string) {
  return apiRequest<RefItem>("/api/v1/zone-types", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  })
}

export function createZone(input: {
  name: string
  type_id?: string
  parent_id?: string
}) {
  return apiRequest<ZoneItem>("/api/v1/zones", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateZone(
  id: string,
  input: {
    name?: string
    type_id?: string | null
    parent_id?: string | null
  }
) {
  return apiRequest<ZoneItem>(`/api/v1/zones/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteZone(id: string) {
  return apiAction(`/api/v1/zones/${id}`, { method: "DELETE" })
}

export function listDevices(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  zoneId = "",
  signal?: AbortSignal
): Promise<CursorPage<DeviceItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (zoneId) params.set("zone_id", zoneId)
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<DeviceItem>(`/api/v1/devices?${params.toString()}`, { signal })
}

export function getDevice(id: string, signal?: AbortSignal) {
  return apiRequest<DeviceItem>(`/api/v1/devices/${id}`, { signal })
}

export function listDeviceTypes(
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<RefItem>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  return apiCursorRequest<RefItem>(`/api/v1/device-types?${params.toString()}`, { signal })
}

export function createDeviceType(name: string) {
  return apiRequest<RefItem>("/api/v1/device-types", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  })
}

export function createDevice(input: {
  name: string
  zone_id?: string
  type_id?: string
  is_enabled?: boolean
}) {
  return apiRequest<DeviceItem>("/api/v1/devices", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateDevice(
  id: string,
  input: {
    name?: string
    zone_id?: string | null
    clear_zone?: boolean
    type_id?: string | null
    clear_type?: boolean
    is_enabled?: boolean
    primary_command_io_point_id?: string | null
    clear_primary_command?: boolean
    primary_feedback_io_point_id?: string | null
    clear_primary_feedback?: boolean
  }
) {
  return apiRequest<DeviceItem>(`/api/v1/devices/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteDevice(id: string) {
  return apiAction(`/api/v1/devices/${id}`, { method: "DELETE" })
}

export function listDeviceOrder() {
  return apiRequest<DeviceOrderItem[]>("/api/v1/devices/order")
}

export function updateDeviceOrder(deviceIds: string[]) {
  return apiAction("/api/v1/devices/order", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ device_ids: deviceIds }),
  })
}

export function listDeviceIOPoints(deviceId: string) {
  return apiRequest<PointRef[]>(`/api/v1/devices/${deviceId}/io-points`)
}

export function listAvailableIOPoints(
  deviceId?: string,
  search = "",
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal
): Promise<CursorPage<AvailableIOPoint>> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (search.trim()) params.set("search", search.trim())
  if (cursor) params.set("cursor", cursor)
  const base = deviceId
    ? `/api/v1/devices/${deviceId}/options/io-points`
    : "/api/v1/devices/options/io-points"
  return apiCursorRequest<AvailableIOPoint>(`${base}?${params.toString()}`, { signal })
}

export function attachIOPoints(deviceId: string, ioPointIds: string[]) {
  return apiAction(`/api/v1/devices/${deviceId}/attach-io-points`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ io_point_ids: ioPointIds }),
  })
}

export function detachIOPoint(deviceId: string, pointId: string) {
  return apiAction(`/api/v1/devices/${deviceId}/io-points/${pointId}`, {
    method: "DELETE",
  })
}
