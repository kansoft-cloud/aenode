import {
  apiAction,
  apiCursorRequest,
  ApiError,
  apiRequest,
  DEFAULT_PAGE_LIMIT,
  getStoredToken,
  type ApiResponse,
  type CursorPage,
} from "@/shared/lib/api-client"
import { withBasePath } from "@/shared/lib/base-path"
import type {
  CatalogKind,
  CatalogTypeItem,
  CloudBackupPushResult,
  CloudBackupStatus,
  CloudConfig,
  RoleItem,
  SystemUpdateCheck,
  SystemUpdateProgress,
  SystemUpdateStatus,
  UserItem,
} from "./types"

export function listUsers(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal,
  search?: string
): Promise<CursorPage<UserItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  if (search?.trim()) qs.set("search", search.trim())
  return apiCursorRequest<UserItem>(`/api/v1/users?${qs.toString()}`, { signal })
}

export function createUser(input: {
  username: string
  password: string
  display_name: string
  role_id: string
  status: string
}) {
  return apiRequest<UserItem>("/api/v1/users", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateUser(
  id: string,
  input: {
    username?: string
    display_name: string
    role_id: string
    status: string
  }
) {
  return apiRequest<UserItem>(`/api/v1/users/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteUser(id: string) {
  return apiAction(`/api/v1/users/${id}`, { method: "DELETE" })
}

export function resetUserPassword(id: string, newPassword: string) {
  return apiAction(`/api/v1/users/${id}/password`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ new_password: newPassword }),
  })
}

export function listRoles(
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal,
  search?: string
): Promise<CursorPage<RoleItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  if (search?.trim()) qs.set("search", search.trim())
  return apiCursorRequest<RoleItem>(`/api/v1/roles?${qs.toString()}`, { signal })
}

export function createRole(input: {
  name: string
  description?: string | null
  permissions: Record<string, string>
}) {
  return apiRequest<RoleItem>("/api/v1/roles", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateRole(
  id: string,
  input: {
    name: string
    description?: string | null
    permissions: Record<string, string>
  }
) {
  return apiRequest<RoleItem>(`/api/v1/roles/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteRole(id: string) {
  return apiAction(`/api/v1/roles/${id}`, { method: "DELETE" })
}

function catalogBasePath(kind: CatalogKind): string {
  if (kind === "zone") return "/api/v1/zone-types"
  if (kind === "device") return "/api/v1/device-types"
  return "/api/v1/controller-types"
}

export function listCatalogTypes(
  kind: CatalogKind,
  cursor?: string,
  limit = DEFAULT_PAGE_LIMIT,
  signal?: AbortSignal,
  search?: string
): Promise<CursorPage<CatalogTypeItem>> {
  const qs = new URLSearchParams({ limit: String(limit) })
  if (cursor) qs.set("cursor", cursor)
  if (search?.trim()) qs.set("search", search.trim())
  return apiCursorRequest<CatalogTypeItem>(`${catalogBasePath(kind)}?${qs.toString()}`, { signal })
}

export function createCatalogType(
  kind: CatalogKind,
  input: { name: string; description?: string | null }
) {
  return apiRequest<CatalogTypeItem>(catalogBasePath(kind), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function updateCatalogType(
  kind: CatalogKind,
  id: string,
  input: { name: string; description?: string | null }
) {
  return apiRequest<CatalogTypeItem>(`${catalogBasePath(kind)}/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function deleteCatalogType(kind: CatalogKind, id: string) {
  return apiAction(`${catalogBasePath(kind)}/${id}`, { method: "DELETE" })
}

export function updateCatalogTypeOrder(kind: CatalogKind, ids: string[]) {
  return apiAction(`${catalogBasePath(kind)}/order`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ids }),
  })
}

export function getCloudConfig(signal?: AbortSignal) {
  return apiRequest<CloudConfig>("/api/v1/system/cloud-config", { signal })
}

export function saveCloudConfig(input: { node_token: string }) {
  return apiRequest<CloudConfig>("/api/v1/system/cloud-config", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  })
}

export function unlinkCloudConfig() {
  return apiRequest<CloudConfig>("/api/v1/system/cloud-config", {
    method: "DELETE",
  })
}

export function getCloudBackupStatus(refresh = false, signal?: AbortSignal) {
  const qs = refresh ? "?refresh=true" : ""
  return apiRequest<CloudBackupStatus>(`/api/v1/system/backup/cloud/status${qs}`, { signal })
}

export function updateCloudBackupSettings(autoEnabled: boolean) {
  return apiRequest<CloudBackupStatus>("/api/v1/system/backup/cloud/settings", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ auto_enabled: autoEnabled }),
  })
}

export function pushCloudBackup() {
  return apiRequest<CloudBackupPushResult>("/api/v1/system/backup/cloud/push", {
    method: "POST",
  })
}

export async function downloadBackupArchive(): Promise<void> {
  const token = getStoredToken()
  const headers = new Headers()
  if (token) headers.set("Authorization", `Bearer ${token}`)

  let res: Response
  try {
    res = await fetch(withBasePath("/api/v1/system/backup/export"), { headers })
  } catch {
    throw new ApiError("network_error", "Network request failed", 0)
  }
  if (!res.ok) {
    let body: ApiResponse<unknown> | undefined
    try {
      body = (await res.json()) as ApiResponse<unknown>
    } catch {
      body = undefined
    }
    throw new ApiError(
      body?.error?.code || "backup_export_failed",
      body?.error?.message || `Export failed (${res.status})`,
      res.status
    )
  }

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

export async function fetchHealthStartedAt(): Promise<string | null> {
  const res = await fetch(withBasePath("/api/v1/health"), { cache: "no-store" })
  if (!res.ok) throw new Error(`health ${res.status}`)
  const data = (await res.json()) as { started_at?: string }
  return data.started_at ?? null
}

export function getSystemUpdateStatus(signal?: AbortSignal) {
  return apiRequest<SystemUpdateStatus>("/api/v1/system/update/status", { signal })
}

export function checkSystemUpdate() {
  return apiRequest<SystemUpdateCheck>("/api/v1/system/update/check", {
    method: "POST",
  })
}

export function applySystemUpdate(force = false) {
  return apiRequest<SystemUpdateProgress>("/api/v1/system/update/apply", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ force }),
  })
}
