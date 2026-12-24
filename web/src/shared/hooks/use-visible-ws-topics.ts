import * as React from "react"
import { wsClient, type WsMessage } from "@/shared/lib/ws-client"

const ENTER_DEBOUNCE_MS = 100
const GRACE_UNSUB_MS = 2_000
const HIDDEN_PAUSE_MS = 5_000

function parseIds(raw?: string): string[] {
  if (!raw) return []
  return raw.split(",").filter(Boolean)
}

/**
 * Subscribes to per-ID WebSocket topics only while their bound elements are visible,
 * using a grace period before unsubscribing and skipping redundant scroll snapshots.
 */
export function useVisibleWsTopics(
  topicPrefix: string,
  onMessage: (msg: WsMessage) => void,
  enabled = true,
  skipSnapshot = false
) {
  const [activeIds, setActiveIds] = React.useState<string[]>([])
  const [pageHidden, setPageHidden] = React.useState(
    () => typeof document !== "undefined" && document.visibilityState === "hidden"
  )

  const observerRef = React.useRef<IntersectionObserver | null>(null)
  const nodesRef = React.useRef<Map<string, HTMLElement>>(new Map())
  const callbackRefsRef = React.useRef<Map<string, (el: HTMLElement | null) => void>>(new Map())
  const visibleSetRef = React.useRef<Set<string>>(new Set())
  const graceTimersRef = React.useRef<Map<string, number>>(new Map())
  const enterTimerRef = React.useRef<number | null>(null)
  const subsRef = React.useRef<Map<string, () => void>>(new Map())
  const savedHandler = React.useRef(onMessage)

  React.useEffect(() => {
    savedHandler.current = onMessage
  }, [onMessage])

  const commitActiveIds = React.useCallback(() => {
    const ids = new Set<string>(visibleSetRef.current)
    for (const id of graceTimersRef.current.keys()) {
      ids.add(id)
    }
    const sorted = Array.from(ids).sort()
    setActiveIds((prev) => {
      if (prev.length === sorted.length && prev.every((v, i) => v === sorted[i])) {
        return prev
      }
      return sorted
    })
  }, [])

  const scheduleEnterFlush = React.useCallback(() => {
    if (enterTimerRef.current !== null) clearTimeout(enterTimerRef.current)
    enterTimerRef.current = window.setTimeout(() => {
      enterTimerRef.current = null
      commitActiveIds()
    }, ENTER_DEBOUNCE_MS)
  }, [commitActiveIds])

  const scheduleGraceRemove = React.useCallback(
    (id: string) => {
      if (graceTimersRef.current.has(id)) return
      const timer = window.setTimeout(() => {
        graceTimersRef.current.delete(id)
        commitActiveIds()
      }, GRACE_UNSUB_MS)
      graceTimersRef.current.set(id, timer)
    },
    [commitActiveIds]
  )

  const cancelGraceRemove = React.useCallback((id: string) => {
    const timer = graceTimersRef.current.get(id)
    if (timer !== undefined) {
      clearTimeout(timer)
      graceTimersRef.current.delete(id)
    }
  }, [])

  React.useEffect(() => {
    let hideTimer: number | null = null
    const handleVisibility = () => {
      if (document.visibilityState === "hidden") {
        hideTimer = window.setTimeout(() => {
          setPageHidden(true)
        }, HIDDEN_PAUSE_MS)
      } else {
        if (hideTimer !== null) {
          clearTimeout(hideTimer)
          hideTimer = null
        }
        setPageHidden(false)
      }
    }
    document.addEventListener("visibilitychange", handleVisibility)
    return () => {
      document.removeEventListener("visibilitychange", handleVisibility)
      if (hideTimer !== null) clearTimeout(hideTimer)
    }
  }, [])

  React.useEffect(() => {
    const graceTimers = graceTimersRef.current
    const observer = new IntersectionObserver(
      (entries) => {
        let enterChanged = false
        for (const entry of entries) {
          const ids = parseIds((entry.target as HTMLElement).dataset.wsId)
          if (ids.length === 0) continue

          if (entry.isIntersecting) {
            for (const id of ids) {
              cancelGraceRemove(id)
              if (!visibleSetRef.current.has(id)) {
                visibleSetRef.current.add(id)
                enterChanged = true
              }
            }
          } else {
            for (const id of ids) {
              if (visibleSetRef.current.delete(id)) {
                scheduleGraceRemove(id)
              }
            }
          }
        }
        if (enterChanged) scheduleEnterFlush()
      },
      { rootMargin: "150px 0px", threshold: 0.01 }
    )
    observerRef.current = observer
    for (const el of nodesRef.current.values()) {
      observer.observe(el)
    }
    return () => {
      observer.disconnect()
      observerRef.current = null
      if (enterTimerRef.current !== null) {
        clearTimeout(enterTimerRef.current)
        enterTimerRef.current = null
      }
      for (const t of graceTimers.values()) clearTimeout(t)
      graceTimers.clear()
    }
  }, [cancelGraceRemove, scheduleEnterFlush, scheduleGraceRemove])

  const bindElementRef = React.useCallback(
    (idOrIds: string | string[]) => {
      const ids = Array.isArray(idOrIds) ? idOrIds.filter(Boolean) : idOrIds ? [idOrIds] : []
      const key = ids.join(",")
      if (!key) return undefined

      let cb = callbackRefsRef.current.get(key)
      if (!cb) {
        cb = (el: HTMLElement | null) => {
          const prev = nodesRef.current.get(key)
          if (prev && prev !== el) {
            observerRef.current?.unobserve(prev)
            nodesRef.current.delete(key)
            for (const id of ids) {
              if (visibleSetRef.current.delete(id)) {
                scheduleGraceRemove(id)
              }
            }
          }
          if (el) {
            el.dataset.wsId = key
            nodesRef.current.set(key, el)
            observerRef.current?.observe(el)
          } else {
            callbackRefsRef.current.delete(key)
          }
        }
        callbackRefsRef.current.set(key, cb)
      }
      return cb
    },
    [scheduleGraceRemove]
  )

  React.useEffect(() => {
    const targetIds = enabled && !pageHidden ? activeIds : []
    const nextSet = new Set(targetIds)

    for (const [id, unsub] of subsRef.current.entries()) {
      if (!nextSet.has(id)) {
        unsub()
        subsRef.current.delete(id)
      }
    }

    for (const id of targetIds) {
      if (!subsRef.current.has(id)) {
        const unsub = wsClient.subscribe(
          `${topicPrefix}${id}`,
          (msg) => {
            savedHandler.current(msg)
          },
          { skipSnapshot }
        )
        subsRef.current.set(id, unsub)
      }
    }
  }, [enabled, pageHidden, skipSnapshot, topicPrefix, activeIds])

  React.useEffect(() => {
    const subs = subsRef.current
    return () => {
      for (const unsub of subs.values()) {
        unsub()
      }
      subs.clear()
    }
  }, [])

  return bindElementRef
}
