import * as React from "react"
import { getStoredToken } from "./api-client"
import { wsUrl } from "./base-path"

export type WsStatus =
  | "disconnected"
  | "connecting"
  | "connected"
  | "reconnecting"

export interface WsBatchEventItem<T = unknown> {
  topic: string
  payload?: T
  ts: number
}

export interface WsMessage<T = unknown> {
  type: "event" | "event_batch" | "snapshot" | "ack" | "error" | "pong"
  topic?: string
  topics?: string[]
  payload?: T
  items?: WsBatchEventItem<T>[]
  error?: { code: string; message: string }
  ts: number
}

export interface SubscribeOptions {
  skipSnapshot?: boolean
}

type MessageListener = (msg: WsMessage) => void
type StatusListener = () => void

const PING_INTERVAL_MS = 25_000
const PONG_TIMEOUT_MS = 10_000
const MAX_BACKOFF_MS = 15_000
const BATCH_FLUSH_MS = 80

class WsClient {
  private ws: WebSocket | null = null
  private status: WsStatus = "disconnected"
  private shouldConnect = false
  private reconnectAttempt = 0
  private reconnectTimer: number | null = null
  private pingTimer: number | null = null
  private pongTimer: number | null = null
  private flushTimer: number | null = null
  private topicListeners = new Map<string, Map<MessageListener, boolean>>()
  private statusListeners = new Set<StatusListener>()
  // topic -> skipSnapshot (false wins if any active subscriber wants snapshot)
  private pendingSub = new Map<string, boolean>()
  private pendingUnsub = new Set<string>()
  private onlineListenerRegistered = false

  private handleOnline = () => {
    if (!this.shouldConnect || this.ws) return
    if (this.reconnectTimer !== null) {
      window.clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    this.reconnectAttempt = 0
    this.openSocket()
  }

  private ensureOnlineListener() {
    if (this.onlineListenerRegistered || typeof window === "undefined") return
    window.addEventListener("online", this.handleOnline)
    this.onlineListenerRegistered = true
  }

  private removeOnlineListener() {
    if (!this.onlineListenerRegistered || typeof window === "undefined") return
    window.removeEventListener("online", this.handleOnline)
    this.onlineListenerRegistered = false
  }

  getStatus = (): WsStatus => this.status

  subscribeStatus = (listener: StatusListener): (() => void) => {
    this.statusListeners.add(listener)
    return () => {
      this.statusListeners.delete(listener)
    }
  }

  private setStatus(next: WsStatus) {
    if (this.status === next) return
    this.status = next
    for (const listener of this.statusListeners) {
      listener()
    }
  }

  connect() {
    this.shouldConnect = true
    this.ensureOnlineListener()
    if (this.ws || this.reconnectTimer !== null) return
    this.openSocket()
  }

  disconnect() {
    this.shouldConnect = false
    this.reconnectAttempt = 0
    this.pendingSub.clear()
    this.pendingUnsub.clear()
    this.clearTimers()
    this.removeOnlineListener()
    if (this.ws) {
      this.ws.onclose = null
      this.ws.close()
      this.ws = null
    }
    this.setStatus("disconnected")
  }

  subscribe(
    topic: string,
    listener: MessageListener,
    opts?: SubscribeOptions
  ): () => void {
    const skipSnapshot = opts?.skipSnapshot ?? false
    let map = this.topicListeners.get(topic)
    const isNewTopic = !map || map.size === 0
    let hadSnapshotSubscriber = false
    if (map) {
      for (const skip of map.values()) {
        if (!skip) {
          hadSnapshotSubscriber = true
          break
        }
      }
    } else {
      map = new Map()
      this.topicListeners.set(topic, map)
    }
    map.set(listener, skipSnapshot)

    if (this.ws?.readyState === WebSocket.OPEN) {
      const needsSnapshotUpgrade = !isNewTopic && !skipSnapshot && !hadSnapshotSubscriber
      if (this.pendingUnsub.has(topic)) {
        this.pendingUnsub.delete(topic)
        if (!skipSnapshot) {
          this.pendingSub.set(topic, false)
          this.scheduleFlush()
        }
      } else if (isNewTopic || needsSnapshotUpgrade) {
        const prev = this.pendingSub.get(topic)
        this.pendingSub.set(topic, prev === undefined ? skipSnapshot : prev && skipSnapshot)
        this.scheduleFlush()
      }
    }

    return () => {
      const current = this.topicListeners.get(topic)
      if (!current) return
      current.delete(listener)
      if (current.size === 0) {
        this.topicListeners.delete(topic)
        if (this.ws?.readyState === WebSocket.OPEN) {
          if (this.pendingSub.has(topic)) {
            this.pendingSub.delete(topic)
          } else {
            this.pendingUnsub.add(topic)
          }
          this.scheduleFlush()
        }
      }
    }
  }

  private scheduleFlush() {
    if (this.flushTimer !== null) return
    this.flushTimer = window.setTimeout(() => {
      this.flushTimer = null
      this.flushQueues()
    }, BATCH_FLUSH_MS)
  }

  private flushQueues() {
    if (this.ws?.readyState !== WebSocket.OPEN) {
      this.pendingSub.clear()
      this.pendingUnsub.clear()
      return
    }

    if (this.pendingUnsub.size > 0) {
      const topics = Array.from(this.pendingUnsub)
      this.pendingUnsub.clear()
      this.send({ op: "unsubscribe", topics })
    }

    if (this.pendingSub.size > 0) {
      const withSnap: string[] = []
      const noSnap: string[] = []
      for (const [topic, skipSnapshot] of this.pendingSub.entries()) {
        if (skipSnapshot) {
          noSnap.push(topic)
        } else {
          withSnap.push(topic)
        }
      }
      this.pendingSub.clear()

      if (withSnap.length > 0) {
        this.send({ op: "subscribe", topics: withSnap, skip_snapshot: false })
      }
      if (noSnap.length > 0) {
        this.send({ op: "subscribe", topics: noSnap, skip_snapshot: true })
      }
    }
  }

  private dispatchTopic(msg: WsMessage) {
    if (!msg.topic) return
    const listeners = this.topicListeners.get(msg.topic)
    if (!listeners) return
    for (const fn of listeners.keys()) {
      fn(msg)
    }
  }

  private openSocket() {
    const token = getStoredToken()
    if (!token || !this.shouldConnect) {
      this.setStatus("disconnected")
      return
    }

    if (typeof navigator !== "undefined" && navigator.onLine === false) {
      this.setStatus("reconnecting")
      return
    }

    this.setStatus(this.reconnectAttempt > 0 ? "reconnecting" : "connecting")
    const url = wsUrl("/api/v1/ws")
    const socket = new WebSocket(url, [`access_token.${token}`])
    this.ws = socket

    socket.onopen = () => {
      if (this.ws !== socket) return
      this.reconnectAttempt = 0
      this.pendingSub.clear()
      this.pendingUnsub.clear()
      this.setStatus("connected")

      const withSnap: string[] = []
      const noSnap: string[] = []
      for (const [topic, listeners] of this.topicListeners.entries()) {
        if (listeners.size === 0) continue
        let allSkip = true
        for (const skip of listeners.values()) {
          if (!skip) {
            allSkip = false
            break
          }
        }
        if (allSkip) {
          noSnap.push(topic)
        } else {
          withSnap.push(topic)
        }
      }
      if (withSnap.length > 0) {
        this.send({ op: "subscribe", topics: withSnap, skip_snapshot: false })
      }
      if (noSnap.length > 0) {
        this.send({ op: "subscribe", topics: noSnap, skip_snapshot: true })
      }

      this.pingTimer = window.setInterval(() => {
        this.send({ op: "ping" })
        if (this.pongTimer !== null) {
          window.clearTimeout(this.pongTimer)
        }
        this.pongTimer = window.setTimeout(() => {
          this.pongTimer = null
          if (this.ws === socket) {
            socket.close()
          }
        }, PONG_TIMEOUT_MS)
      }, PING_INTERVAL_MS)
    }

    socket.onmessage = (event) => {
      if (this.pongTimer !== null) {
        window.clearTimeout(this.pongTimer)
        this.pongTimer = null
      }
      try {
        const msg = JSON.parse(String(event.data)) as WsMessage
        if (msg.type === "event_batch" && Array.isArray(msg.items)) {
          for (const item of msg.items) {
            this.dispatchTopic({
              type: "event",
              topic: item.topic,
              payload: item.payload,
              ts: item.ts,
            })
          }
          return
        }
        if (msg.type === "snapshot" && msg.topic && Array.isArray(msg.payload)) {
          for (const el of msg.payload) {
            this.dispatchTopic({
              type: "snapshot",
              topic: msg.topic,
              payload: el,
              ts: msg.ts,
            })
          }
          return
        }
        this.dispatchTopic(msg)
      } catch {
        // Ignore malformed frames
      }
    }

    socket.onclose = () => {
      if (this.ws !== socket) return
      this.ws = null
      this.pendingSub.clear()
      this.pendingUnsub.clear()
      this.clearTimers()

      if (!this.shouldConnect) {
        this.setStatus("disconnected")
        return
      }

      if (typeof navigator !== "undefined" && navigator.onLine === false) {
        this.setStatus("reconnecting")
        return
      }

      const delay = Math.min(
        1000 * 2 ** this.reconnectAttempt,
        MAX_BACKOFF_MS
      )
      this.reconnectAttempt += 1
      this.setStatus("reconnecting")
      this.reconnectTimer = window.setTimeout(() => {
        this.reconnectTimer = null
        this.openSocket()
      }, delay)
    }
  }

  private send(payload: unknown) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(payload))
    }
  }

  private clearTimers() {
    if (this.reconnectTimer !== null) {
      window.clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    if (this.pingTimer !== null) {
      window.clearInterval(this.pingTimer)
      this.pingTimer = null
    }
    if (this.pongTimer !== null) {
      window.clearTimeout(this.pongTimer)
      this.pongTimer = null
    }
    if (this.flushTimer !== null) {
      window.clearTimeout(this.flushTimer)
      this.flushTimer = null
    }
  }
}

export const wsClient = new WsClient()

export function useWsStatus(): WsStatus {
  return React.useSyncExternalStore(
    wsClient.subscribeStatus,
    wsClient.getStatus,
    wsClient.getStatus
  )
}

export function useWsTopic(
  topic: string,
  onMessage: (msg: WsMessage) => void,
  opts?: SubscribeOptions
) {
  const savedHandler = React.useRef(onMessage)
  React.useEffect(() => {
    savedHandler.current = onMessage
  }, [onMessage])

  const skipSnapshot = opts?.skipSnapshot
  React.useEffect(() => {
    if (!topic) return
    return wsClient.subscribe(
      topic,
      (msg) => {
        savedHandler.current(msg)
      },
      skipSnapshot === undefined ? undefined : { skipSnapshot }
    )
  }, [topic, skipSnapshot])
}
