import * as React from "react"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import type { RuleLiveState, RuleStatusEventPayload, SceneLiveBrief } from "../types"

export type RuleFlashStatus = "success" | "failed" | "cooldown"

export interface ResolvedRuleLive {
  liveState: RuleLiveState | null
  pulsingIndices?: Set<number>
  flashStatus: RuleFlashStatus | null
}

const PULSE_DURATION_MS = 1500
const FLASH_DURATION_MS = 2000

export function useRuleLiveStates(
  filterRuleId?: string,
  initialMetByRule?: Record<string, boolean[] | undefined>
) {
  const [liveById, setLiveById] = React.useState<Record<string, RuleLiveState>>({})
  const [pulsingByRule, setPulsingByRule] = React.useState<Record<string, number[]>>({})
  const [flashByRule, setFlashByRule] = React.useState<Record<string, RuleFlashStatus>>({})
  const [sceneStates, setSceneStates] = React.useState<Record<string, SceneLiveBrief | null>>({})

  const pulseTimersRef = React.useRef<Map<string, number>>(new Map())
  const flashTimersRef = React.useRef<Map<string, number>>(new Map())
  const prevMetRef = React.useRef<Record<string, boolean[]>>({})

  React.useEffect(() => {
    if (!initialMetByRule) return
    for (const [id, met] of Object.entries(initialMetByRule)) {
      if (met && !(id in prevMetRef.current)) {
        prevMetRef.current[id] = met
      }
    }
  }, [initialMetByRule])

  React.useEffect(() => {
    const pulseMap = pulseTimersRef.current
    const flashMap = flashTimersRef.current
    return () => {
      for (const timer of pulseMap.values()) window.clearTimeout(timer)
      for (const timer of flashMap.values()) window.clearTimeout(timer)
      pulseMap.clear()
      flashMap.clear()
    }
  }, [])

  const handleMessage = React.useCallback(
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as RuleStatusEventPayload | null | undefined
      if (!payload?.rule_id) return
      const id = payload.rule_id
      if (filterRuleId && id !== filterRuleId) return

      const nextMet = payload.conditions_met ?? []
      const prevMet = prevMetRef.current[id] ?? []
      prevMetRef.current[id] = nextMet

      const pulseSet = new Set<number>(payload.pulse_indices ?? [])
      for (let i = 0; i < nextMet.length; i++) {
        if (nextMet[i] && !prevMet[i]) {
          pulseSet.add(i)
        }
      }

      if (pulseSet.size > 0) {
        const prevTimer = pulseTimersRef.current.get(id)
        if (prevTimer !== undefined) window.clearTimeout(prevTimer)
        const indices = Array.from(pulseSet)
        setPulsingByRule((prev) => ({ ...prev, [id]: indices }))
        const timer = window.setTimeout(() => {
          pulseTimersRef.current.delete(id)
          setPulsingByRule((prev) => {
            if (!(id in prev)) return prev
            const next = { ...prev }
            delete next[id]
            return next
          })
        }, PULSE_DURATION_MS)
        pulseTimersRef.current.set(id, timer)
      }

      setLiveById((prev) => ({
        ...prev,
        [id]: {
          status: payload.status,
          conditions_met: payload.conditions_met,
          pulse_indices: payload.pulse_indices,
          all_met: payload.all_met,
          active_step: payload.active_step,
          steps: payload.steps,
          timestamp: payload.timestamp,
        },
      }))

      if (
        payload.status === "success" ||
        payload.status === "failed" ||
        payload.status === "cooldown"
      ) {
        const flashVal: RuleFlashStatus = payload.status
        const prevTimer = flashTimersRef.current.get(id)
        if (prevTimer !== undefined) window.clearTimeout(prevTimer)
        setFlashByRule((prev) => ({ ...prev, [id]: flashVal }))
        const timer = window.setTimeout(() => {
          flashTimersRef.current.delete(id)
          setFlashByRule((prev) => {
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
              [id]: { ...cur, status: "idle", steps: undefined },
            }
          })
        }, FLASH_DURATION_MS)
        flashTimersRef.current.set(id, timer)
      } else if (payload.status === "running") {
        const prevTimer = flashTimersRef.current.get(id)
        if (prevTimer !== undefined) {
          window.clearTimeout(prevTimer)
          flashTimersRef.current.delete(id)
          setFlashByRule((prev) => {
            if (!(id in prev)) return prev
            const next = { ...prev }
            delete next[id]
            return next
          })
        }
      }
    },
    [filterRuleId]
  )

  useWsTopic("rule.status", handleMessage)

  const handleSceneMessage = React.useCallback((msg: WsMessage) => {
    if (msg.type !== "event" && msg.type !== "snapshot") return
    const payload = msg.payload as { scene_id?: string; status?: string } | null | undefined
    if (!payload?.scene_id) return
    const sid = payload.scene_id

    let nextState: SceneLiveBrief | null | undefined
    switch (payload.status) {
      case "started":
      case "step":
      case "resumed":
      case "checking_controllers":
        nextState = "running"
        break
      case "paused":
        nextState = "paused"
        break
      case "completed":
      case "stopped":
      case "error":
        nextState = null
        break
      default:
        return
    }

    setSceneStates((prev) => {
      if (prev[sid] === nextState) return prev
      return { ...prev, [sid]: nextState }
    })
  }, [])

  useWsTopic("scene.status", handleSceneMessage)

  const getRuleLive = React.useCallback(
    (id: string, fallback?: RuleLiveState | null): ResolvedRuleLive => {
      const pulseArr = pulsingByRule[id]
      return {
        liveState: liveById[id] ?? fallback ?? null,
        pulsingIndices: pulseArr && pulseArr.length > 0 ? new Set(pulseArr) : undefined,
        flashStatus: flashByRule[id] ?? null,
      }
    },
    [flashByRule, liveById, pulsingByRule]
  )

  return { getRuleLive, sceneStates }
}
