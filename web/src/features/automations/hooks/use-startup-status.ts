import * as React from "react"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import { getStartupStatus } from "../automations-api"
import type { StartupErrorStatus, StartupStatusSnapshot } from "../types"

export function useStartupStatus() {
  const [status, setStatus] = React.useState<StartupStatusSnapshot | null>(null)
  const [remainingSec, setRemainingSec] = React.useState(0)

  useDeferredEffect((signal) => {
    getStartupStatus()
      .then((res) => {
        if (signal.aborted) return
        setStatus(res)
        setRemainingSec(res.remaining_sec ?? 0)
      })
      .catch(() => {})
  }, [])

  useWsTopic(
    "automation.startup_status",
    React.useCallback((msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as StartupStatusSnapshot | null | undefined
      if (!payload || typeof payload.active !== "boolean") return
      setStatus(payload)
      setRemainingSec(payload.remaining_sec ?? 0)
    }, [])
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
