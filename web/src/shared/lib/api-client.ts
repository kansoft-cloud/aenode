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
  const isGet = (init.method ?? "GET").toUpperCase() === "GET"
  const run = async (signal?: AbortSignal): Promise<T> => {
    const headers = new Headers(init.headers)
    if (options.auth !== false) {
      const token = getStoredToken()
      if (token && !headers.has("Authorization")) {
        headers.set("Authorization", `Bearer ${token}`)
      }
    }

    let res: Response
    try {
      res = await fetch(withBasePath(url), { ...init, headers, signal })
    } catch (err) {
      if (isAbortError(err) || signal?.aborted) throw err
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

  if (!isGet) {
    return run(init.signal ?? undefined)
  }

  const authKey = options.auth === false ? "anon" : (getStoredToken() ?? "none")
  return dedupGetFetch(`request:${withBasePath(url)}:${authKey}`, init.signal, run)
}

interface InFlightEntry {
  promise: Promise<unknown>
  controller: AbortController
  refCount: number
}

const inFlightGets = new Map<string, InFlightEntry>()

function createAbortError(): DOMException {
  return new DOMException("The operation was aborted.", "AbortError")
}

function dedupGetFetch<T>(
  key: string,
  callerSignal: AbortSignal | null | undefined,
  executor: (signal: AbortSignal) => Promise<T>
): Promise<T> {
  if (callerSignal?.aborted) {
    return Promise.reject(createAbortError())
  }

  let entry = inFlightGets.get(key)
  if (!entry) {
    const controller = new AbortController()
    const newEntry: InFlightEntry = {
      controller,
      refCount: 0,
      promise: executor(controller.signal).finally(() => {
        if (inFlightGets.get(key) === newEntry) {
          inFlightGets.delete(key)
        }
      }),
    }
    inFlightGets.set(key, newEntry)
    entry = newEntry
  }

  const activeEntry = entry
  activeEntry.refCount += 1

  return new Promise<T>((resolve, reject) => {
    let settled = false
    const onAbort = () => {
      if (settled) return
      settled = true
      activeEntry.refCount -= 1
      if (activeEntry.refCount <= 0) {
        if (inFlightGets.get(key) === activeEntry) {
          inFlightGets.delete(key)
        }
        activeEntry.controller.abort()
      }
      reject(createAbortError())
    }

    if (callerSignal) {
      callerSignal.addEventListener("abort", onAbort, { once: true })
    }

    activeEntry.promise.then(
      (value) => {
        if (settled) return
        settled = true
        callerSignal?.removeEventListener("abort", onAbort)
        resolve(value as T)
      },
      (err) => {
        if (settled) return
        settled = true
        callerSignal?.removeEventListener("abort", onAbort)
        reject(err)
      }
    )
  })
}

export async function apiPagedRequest<T>(
  url: string,
  init: RequestInit = {}
): Promise<{ data: T[]; meta?: PaginationMeta }> {
  const isGet = (init.method ?? "GET").toUpperCase() === "GET"
  const run = async (signal?: AbortSignal): Promise<{ data: T[]; meta?: PaginationMeta }> => {
    const headers = new Headers(init.headers)
    const token = getStoredToken()
    if (token && !headers.has("Authorization")) {
      headers.set("Authorization", `Bearer ${token}`)
    }

    let res: Response
    try {
      res = await fetch(withBasePath(url), { ...init, headers, signal })
    } catch (err) {
      if (isAbortError(err) || signal?.aborted) throw err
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

  if (!isGet) {
    return run(init.signal ?? undefined)
  }

  const authKey = getStoredToken() ?? "none"
  return dedupGetFetch(`paged:${withBasePath(url)}:${authKey}`, init.signal, run)
}

export async function apiCursorRequest<T>(
  url: string,
  init: RequestInit = {}
): Promise<CursorPage<T>> {
  const isGet = (init.method ?? "GET").toUpperCase() === "GET"
  const run = async (signal?: AbortSignal): Promise<CursorPage<T>> => {
    const headers = new Headers(init.headers)
    const token = getStoredToken()
    if (token && !headers.has("Authorization")) {
      headers.set("Authorization", `Bearer ${token}`)
    }

    let res: Response
    try {
      res = await fetch(withBasePath(url), { ...init, headers, signal })
    } catch (err) {
      if (isAbortError(err) || signal?.aborted) throw err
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

  if (!isGet) {
    return run(init.signal ?? undefined)
  }

  const authKey = getStoredToken() ?? "none"
  return dedupGetFetch(`cursor:${withBasePath(url)}:${authKey}`, init.signal, run)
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
