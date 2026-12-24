import * as React from "react"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import {
  clearStoredToken,
  getStoredToken,
  setUnauthorizedHandler,
} from "@/shared/lib/api-client"
import { pairingsStore } from "@/shared/lib/pairings-store"
import { wsClient } from "@/shared/lib/ws-client"
import { fetchMeRequest, loginRequest, logoutRequest } from "./auth-api"
import type { AuthUser } from "./types"

interface AuthContextValue {
  user: AuthUser | null
  isChecking: boolean
  signIn: (username: string, password: string) => Promise<void>
  signOut: () => Promise<void>
  updateUser: (user: AuthUser) => void
}

const AuthContext = React.createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = React.useState<AuthUser | null>(null)
  const [isChecking, setIsChecking] = React.useState(() =>
    Boolean(getStoredToken())
  )

  React.useEffect(() => {
    setUnauthorizedHandler(() => {
      wsClient.disconnect()
      pairingsStore.reset()
      setUser(null)
    })
    return () => setUnauthorizedHandler(null)
  }, [])

  React.useEffect(() => {
    if (user) {
      wsClient.connect()
    } else {
      wsClient.disconnect()
    }
  }, [user])

  useDeferredEffect((signal) => {
    if (!getStoredToken()) return

    fetchMeRequest()
      .then((me) => {
        if (!signal.aborted) setUser(me)
      })
      .catch(() => {
        clearStoredToken()
        if (!signal.aborted) setUser(null)
      })
      .finally(() => {
        if (!signal.aborted) setIsChecking(false)
      })
  }, [])

  const signIn = React.useCallback(
    async (username: string, password: string) => {
      const result = await loginRequest(username, password)
      setUser(result.user)
    },
    []
  )

  const signOut = React.useCallback(async () => {
    wsClient.disconnect()
    pairingsStore.reset()
    await logoutRequest()
    setUser(null)
  }, [])

  const value = React.useMemo(
    () => ({ user, isChecking, signIn, signOut, updateUser: setUser }),
    [user, isChecking, signIn, signOut]
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = React.useContext(AuthContext)
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider")
  }
  return ctx
}
