import {
  apiRequest,
  clearStoredToken,
  getStoredToken,
  setStoredToken,
} from "@/shared/lib/api-client"
import { withBasePath } from "@/shared/lib/base-path"
import type { AuthUser } from "./types"

export async function loginRequest(
  username: string,
  password: string
): Promise<{ token: string; user: AuthUser }> {
  const data = await apiRequest<{ token: string; user: AuthUser }>(
    "/api/v1/auth/login",
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username, password }),
    },
    { auth: false }
  )
  setStoredToken(data.token)
  return data
}

export async function fetchMeRequest(signal?: AbortSignal): Promise<AuthUser> {
  return apiRequest<AuthUser>("/api/v1/auth/me", { signal })
}

export async function updateProfileRequest(
  displayName: string
): Promise<AuthUser> {
  return apiRequest<AuthUser>("/api/v1/auth/profile", {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ display_name: displayName }),
  })
}

export async function changePasswordRequest(
  oldPassword: string,
  newPassword: string
): Promise<void> {
  await apiRequest<{ message: string }>("/api/v1/auth/change-password", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      old_password: oldPassword,
      new_password: newPassword,
    }),
  })
}

export async function logoutRequest(): Promise<void> {
  const token = getStoredToken()
  clearStoredToken()
  if (!token) return
  try {
    await fetch(withBasePath("/api/v1/auth/logout"), {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    })
  } catch {
    // Best-effort server logout; local token is already cleared
  }
}
