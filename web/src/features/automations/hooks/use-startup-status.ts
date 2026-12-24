import * as React from "react"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import { getStartupStatus } from "../automations-api"
import type { StartupErrorStatus, StartupStatusSnapshot } from "../types"

type Listener = () => void

class StartupStatusStore {
  private status: StartupStatusSnapshot | null = null
  private loaded = false
  private inFlight: Promise<StartupStatusSnapshot | null> | null = null
  private listeners = new Set<Listener>()

  getStatus = (): StartupStatusSnapshot | null => this.status

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener)
    return () => {
      this.listeners.delete(listener)
    }
  }

  private emit() {
    for (const fn of this.listeners) fn()
  }

  ensureLoaded(signal?: AbortSignal): Promise<StartupStatusSnapshot | null> {
    if (this.loaded) return Promise.resolve(this.status)
    if (this.inFlight) return this.inFlight
    const promise = getStartupStatus(signal)
      .then((res) => {
        this.status = res
        this.loaded = true
        this.emit()
        return res
      })
      .catch(() => this.status)
      .finally(() => {
        if (this.inFlight === promise) {
          this.inFlight = null
        }
      })
    this.inFlight = promise
    return promise
  }

  applyWsSnapshot(payload: StartupStatusSnapshot) {
    this.status = payload
    this.loaded = true
    this.emit()
  }

  reset() {
    if (!this.status && !this.loaded && !this.inFlight) return
    this.status = null
    this.loaded = false
    this.inFlight = null
    this.emit()
  }
}

const startupStatusStore = new StartupStatusStore()

export function resetStartupStatusStore() {
  startupStatusStore.reset()
}

export function useStartupStatus() {
  const status = React.useSyncExternalStore(
    startupStatusStore.subscribe,
    startupStatusStore.getStatus,
    startupStatusStore.getStatus
  )
  const [remainingSec, setRemainingSec] = React.useState(
    () => startupStatusStore.getStatus()?.remaining_sec ?? 0
  )

  useDeferredEffect((signal) => {
    void startupStatusStore.ensureLoaded(signal).then((res) => {
      if (!signal.aborted && res) {
        setRemainingSec(res.remaining_sec ?? 0)
      }
    })
  }, [])

  useWsTopic(
    "automation.startup_status",
    React.useCallback((msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as StartupStatusSnapshot | null | undefined
      if (!payload || typeof payload.active !== "boolean") return
      startupStatusStore.applyWsSnapshot(payload)
      setRemainingSec(payload.remaining_sec ?? 0)
    }, []),
    { skipSnapshot: true }
  )

  React.useEffect(() => {
    if (!status?.active || !status.deadline) return
    const deadlineMs = Date.parse(status.deadline)
    if (Number.isNaN(deadlineMs)) return

    const update = () => {
      const rem = Math.max(0, Math.ceil((deadlineMs - Date.now()) / 1000))
      setRemainingSec(rem)
    }
    const kick = window.setTimeout(update, 0)
    const id = window.setInterval(update, 1000)
    return () => {
      window.clearTimeout(kick)
      window.clearInterval(id)
    }
  }, [status?.active, status?.deadline])

  const waitingAutomationIds = React.useMemo(
    () => new Set((status?.waiting_automations ?? []).map((r) => r.id)),
    [status?.waiting_automations]
  )
  const waitingSceneIds = React.useMemo(
    () => new Set((status?.waiting_scenes ?? []).map((s) => s.id)),
    [status?.waiting_scenes]
  )
  const automationErrors = React.useMemo<Record<string, StartupErrorStatus>>(
    () => status?.automation_errors ?? {},
    [status?.automation_errors]
  )

  return {
    status,
    remainingSec: status?.active ? remainingSec : 0,
    waitingAutomationIds,
    waitingSceneIds,
    automationErrors,
  }
}
