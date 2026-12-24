import * as React from "react"

export interface LivePointState {
  value: unknown
  lastValue?: string
  reportedAt?: string
}

type Listener = () => void

class RealtimeStore {
  private points = new Map<string, LivePointState>()
  private pointListeners = new Map<string, Set<Listener>>()

  private telemetry = new Map<string, unknown>()
  private telemetryListeners = new Map<string, Set<Listener>>()

  getPoint = (pointId: string): LivePointState | undefined => {
    return this.points.get(pointId)
  }

  subscribePoint = (pointId: string, listener: Listener): (() => void) => {
    let set = this.pointListeners.get(pointId)
    if (!set) {
      set = new Set()
      this.pointListeners.set(pointId, set)
    }
    set.add(listener)
    return () => {
      const curr = this.pointListeners.get(pointId)
      if (!curr) return
      curr.delete(listener)
      if (curr.size === 0) {
        this.pointListeners.delete(pointId)
      }
    }
  }

  updatePoint(pointId: string, value: unknown, reportedAt?: string) {
    if (!pointId) return
    const nextLastValue =
      value === undefined || value === null ? undefined : String(value)
    const prev = this.points.get(pointId)
    if (prev?.reportedAt && reportedAt && reportedAt < prev.reportedAt) {
      return
    }
    if (
      prev &&
      prev.lastValue === nextLastValue &&
      prev.reportedAt === reportedAt
    ) {
      return
    }
    this.points.set(pointId, {
      value,
      lastValue: nextLastValue,
      reportedAt: reportedAt ?? prev?.reportedAt,
    })
    const listeners = this.pointListeners.get(pointId)
    if (listeners) {
      for (const fn of listeners) fn()
    }
  }

  syncPointFromRest(pointId: string, value: unknown, reportedAt?: string) {
    if (!pointId) return
    const prev = this.points.get(pointId)
    if (prev?.reportedAt && reportedAt && reportedAt < prev.reportedAt) {
      return
    }
    const nextLastValue =
      value === undefined || value === null ? undefined : String(value)
    if (prev && prev.lastValue === nextLastValue && prev.reportedAt === (reportedAt ?? prev.reportedAt)) {
      return
    }
    this.points.set(pointId, {
      value,
      lastValue: nextLastValue,
      reportedAt: reportedAt ?? prev?.reportedAt,
    })
    const listeners = this.pointListeners.get(pointId)
    if (listeners) {
      for (const fn of listeners) fn()
    }
  }

  clearPoint(pointId: string) {
    if (!this.points.delete(pointId)) return
    const listeners = this.pointListeners.get(pointId)
    if (listeners) {
      for (const fn of listeners) fn()
    }
  }

  getTelemetry = <T,>(controllerId: string): T | undefined => {
    return this.telemetry.get(controllerId) as T | undefined
  }

  subscribeTelemetry = (controllerId: string, listener: Listener): (() => void) => {
    let set = this.telemetryListeners.get(controllerId)
    if (!set) {
      set = new Set()
      this.telemetryListeners.set(controllerId, set)
    }
    set.add(listener)
    return () => {
      const curr = this.telemetryListeners.get(controllerId)
      if (!curr) return
      curr.delete(listener)
      if (curr.size === 0) {
        this.telemetryListeners.delete(controllerId)
      }
    }
  }

  updateTelemetry(controllerId: string, state: unknown) {
    if (!controllerId) return
    this.telemetry.set(controllerId, state)
    const listeners = this.telemetryListeners.get(controllerId)
    if (listeners) {
      for (const fn of listeners) fn()
    }
  }

  clearTelemetry(controllerId: string) {
    if (!this.telemetry.delete(controllerId)) return
    const listeners = this.telemetryListeners.get(controllerId)
    if (listeners) {
      for (const fn of listeners) fn()
    }
  }

  reset() {
    this.points.clear()
    this.telemetry.clear()
    for (const listeners of this.pointListeners.values()) {
      for (const fn of listeners) fn()
    }
    for (const listeners of this.telemetryListeners.values()) {
      for (const fn of listeners) fn()
    }
  }
}

export const realtimeStore = new RealtimeStore()

export function useLivePoint(pointId?: string): LivePointState | undefined {
  const subscribe = React.useCallback(
    (onStoreChange: () => void) => {
      if (!pointId) return () => {}
      return realtimeStore.subscribePoint(pointId, onStoreChange)
    },
    [pointId]
  )
  const getSnapshot = React.useCallback(
    () => (pointId ? realtimeStore.getPoint(pointId) : undefined),
    [pointId]
  )
  return React.useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
}

export function useLiveTelemetry<T>(controllerId?: string): T | undefined {
  const subscribe = React.useCallback(
    (onStoreChange: () => void) => {
      if (!controllerId) return () => {}
      return realtimeStore.subscribeTelemetry(controllerId, onStoreChange)
    },
    [controllerId]
  )
  const getSnapshot = React.useCallback(
    () => (controllerId ? realtimeStore.getTelemetry<T>(controllerId) : undefined),
    [controllerId]
  )
  return React.useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
}
