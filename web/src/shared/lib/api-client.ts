import { getBasePath, withBasePath } from "./base-path"

export interface PaginationMeta {
  page: number
  limit: number
  total: number
  total_pages: number
}

export interface CursorMeta {
  limit: number
  next_cursor?: string
  has_more: boolean
}

export interface CursorPage<T> {
  items: T[]
  next_cursor?: string
  has_more: boolean
  limit: number
}

export const DEFAULT_PAGE_LIMIT = 50

export interface ApiResponse<T> {
  success: boolean
  data?: T
  meta?: PaginationMeta | CursorMeta
  error?: {
    code: string
    message: string
  }
}

export class ApiError extends Error {
  code: string
  status: number

  constructor(code: string, message: string, status = 0) {
    super(message)
    this.code = code
    this.status = status
  }
}

export function isAbortError(err: unknown): boolean {
  return (
    (err instanceof DOMException && err.name === "AbortError") ||
    (err instanceof Error && err.name === "AbortError")
  )
}

type UnauthorizedHandler = () => void
let unauthorizedHandler: UnauthorizedHandler | null = null

export function setUnauthorizedHandler(handler: UnauthorizedHandler | null) {
  unauthorizedHandler = handler
}

function getTokenStorageKey(): string {
  const base = getBasePath()
  return base ? `ae_auth_token:${base}` : "ae_auth_token"
}

// shortcut: token in localStorage; switch to HttpOnly cookie when backend sets it for HTTPS cloud
export function getStoredToken(): string | null {
  try {
    return localStorage.getItem(getTokenStorageKey())
  } catch {
    return null
  }
}

export function setStoredToken(token: string): void {
  try {
    localStorage.setItem(getTokenStorageKey(), token)
  } catch {
    // Ignore storage errors in restricted/incognito contexts
  }
}

export function clearStoredToken(): void {
  try {
    localStorage.removeItem(getTokenStorageKey())
  } catch {
    // Ignore storage errors in restricted/incognito contexts
  }
}

export async function apiRequest<T>(
  url: string,
  init: RequestInit = {},
  options: { auth?: boolean } = { auth: true }
): Promise<T> {
  const headers = new Headers(init.headers)
  if (options.auth !== false) {
    const token = getStoredToken()
    if (token && !headers.has("Authorization")) {
      headers.set("Authorization", `Bearer ${token}`)
    }
  }

  let res: Response
  try {
    res = await fetch(withBasePath(url), { ...init, headers })
  } catch (err) {
    if (isAbortError(err) || init.signal?.aborted) throw err
    throw new ApiError("network_error", "Network request failed", 0)
  }

  let body: ApiResponse<T> | undefined
  try {
    body = (await res.json()) as ApiResponse<T>
  } catch {
    body = undefined
  }

  if (res.status === 401 && options.auth !== false) {
    clearStoredToken()
    unauthorizedHandler?.()
  }

  if (!res.ok || !body?.success || body.data === undefined) {
    throw new ApiError(
      body?.error?.code || "unknown_error",
      body?.error?.message || `Request failed (${res.status})`,
      res.status
    )
  }

  return body.data
}

export async function apiPagedRequest<T>(
  url: string,
  init: RequestInit = {}
): Promise<{ data: T[]; meta?: PaginationMeta }> {
  const headers = new Headers(init.headers)
  const token = getStoredToken()
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`)
  }

  let res: Response
  try {
    res = await fetch(withBasePath(url), { ...init, headers })
  } catch (err) {
    if (isAbortError(err) || init.signal?.aborted) throw err
    throw new ApiError("network_error", "Network request failed", 0)
  }

  let body: ApiResponse<T[]> | undefined
  try {
    body = (await res.json()) as ApiResponse<T[]>
  } catch {
    body = undefined
  }

  if (res.status === 401) {
    clearStoredToken()
    unauthorizedHandler?.()
  }

  if (!res.ok || !body?.success) {
    throw new ApiError(
      body?.error?.code || "unknown_error",
      body?.error?.message || `Request failed (${res.status})`,
      res.status
    )
  }

  return {
    data: Array.isArray(body.data) ? body.data : [],
    meta: body.meta as PaginationMeta | undefined,
  }
}

export async function apiCursorRequest<T>(
  url: string,
  init: RequestInit = {}
): Promise<CursorPage<T>> {
  const headers = new Headers(init.headers)
  const token = getStoredToken()
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`)
  }

  let res: Response
  try {
    res = await fetch(withBasePath(url), { ...init, headers })
  } catch (err) {
    if (isAbortError(err) || init.signal?.aborted) throw err
    throw new ApiError("network_error", "Network request failed", 0)
  }

  let body: ApiResponse<T[]> | undefined
  try {
    body = (await res.json()) as ApiResponse<T[]>
  } catch {
    body = undefined
  }

  if (res.status === 401) {
    clearStoredToken()
    unauthorizedHandler?.()
  }

  if (!res.ok || !body?.success) {
    throw new ApiError(
      body?.error?.code || "unknown_error",
      body?.error?.message || `Request failed (${res.status})`,
      res.status
    )
  }

  const meta = body.meta as CursorMeta | undefined
  return {
    items: Array.isArray(body.data) ? body.data : [],
    next_cursor: meta?.next_cursor,
    has_more: Boolean(meta?.has_more),
    limit: meta?.limit ?? DEFAULT_PAGE_LIMIT,
  }
}

export async function apiAction(
  url: string,
  init: RequestInit = {}
): Promise<void> {
  const headers = new Headers(init.headers)
  const token = getStoredToken()
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`)
  }

  let res: Response
  try {
    res = await fetch(withBasePath(url), { ...init, headers })
  } catch (err) {
    if (isAbortError(err) || init.signal?.aborted) throw err
    throw new ApiError("network_error", "Network request failed", 0)
  }

  if (res.status === 204) return

  let body: ApiResponse<unknown> | undefined
  try {
    body = (await res.json()) as ApiResponse<unknown>
  } catch {
    body = undefined
  }

  if (res.status === 401) {
    clearStoredToken()
    unauthorizedHandler?.()
  }

  if (!res.ok || (body && !body.success)) {
    throw new ApiError(
      body?.error?.code || "unknown_error",
      body?.error?.message || `Request failed (${res.status})`,
      res.status
    )
  }
}
