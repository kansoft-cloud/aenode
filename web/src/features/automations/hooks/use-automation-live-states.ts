import * as React from "react"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import type { AutomationLiveState, AutomationStatusEventPayload } from "../types"

export type AutomationFlashStatus = "success" | "failed" | "stopped" | "cooldown"

export interface ResolvedAutomationLive {
  liveState: AutomationLiveState | null
  flashStatus: AutomationFlashStatus | null
}

const FLASH_DURATION_MS = 1500

export function useAutomationLiveStates(filterAutomationId?: string, enabled = true) {
  const [liveById, setLiveById] = React.useState<Record<string, AutomationLiveState>>({})
  const [flashById, setFlashById] = React.useState<Record<string, AutomationFlashStatus>>({})
  const flashTimersRef = React.useRef<Map<string, number>>(new Map())

  React.useEffect(() => {
    const flashMap = flashTimersRef.current
    return () => {
      for (const timer of flashMap.values()) window.clearTimeout(timer)
      flashMap.clear()
    }
  }, [])

  const handleMessage = React.useCallback(
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as AutomationStatusEventPayload | null | undefined
      if (!payload?.automation_id) return
      const id = payload.automation_id
      if (filterAutomationId && id !== filterAutomationId) return

      setLiveById((prev) => ({
        ...prev,
        [id]: {
          status: payload.status,
          active_step_id: payload.active_step_id,
          active_step_label: payload.active_step_label,
          completed_steps: payload.completed_steps,
          total_steps: payload.total_steps,
          remaining_sec: payload.remaining_sec,
          step_states: payload.step_states,
          timestamp: payload.timestamp,
        },
      }))

      if (
        payload.status === "success" ||
        payload.status === "failed" ||
        payload.status === "stopped" ||
        payload.status === "cooldown"
      ) {
        const flashVal: AutomationFlashStatus = payload.status
        const prevTimer = flashTimersRef.current.get(id)
        if (prevTimer !== undefined) window.clearTimeout(prevTimer)
        setFlashById((prev) => ({ ...prev, [id]: flashVal }))
        const timer = window.setTimeout(() => {
          flashTimersRef.current.delete(id)
          setFlashById((prev) => {
            if (!(id in prev)) return prev
            const next = { ...prev }
            delete next[id]
            return next
          })
          setLiveById((prev) => {
            const cur = prev[id]
            if (!cur || cur.status === "running") return prev
            return {
              ...prev,
              [id]: { ...cur, status: "idle", active_step_id: undefined, remaining_sec: undefined },
            }
          })
        }, FLASH_DURATION_MS)
        flashTimersRef.current.set(id, timer)
      } else if (payload.status === "running") {
        const prevTimer = flashTimersRef.current.get(id)
        if (prevTimer !== undefined) {
          window.clearTimeout(prevTimer)
          flashTimersRef.current.delete(id)
          setFlashById((prev) => {
            if (!(id in prev)) return prev
            const next = { ...prev }
            delete next[id]
            return next
          })
        }
      }
    },
    [filterAutomationId]
  )

  useWsTopic(enabled ? "automation.status" : "", handleMessage, { skipSnapshot: true })

  const getAutomationLive = React.useCallback(
    (id: string, fallback?: AutomationLiveState | null): ResolvedAutomationLive => ({
      liveState: liveById[id] ?? fallback ?? null,
      flashStatus: flashById[id] ?? null,
    }),
    [flashById, liveById]
  )

  return { getAutomationLive }
}
