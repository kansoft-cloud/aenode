import * as React from "react"
import type { PairingRequestItem } from "@/features/system/types"
import { apiCursorRequest } from "./api-client"

type Listener = () => void

class PairingsStore {
  private items: PairingRequestItem[] = []
  private loaded = false
  private inFlight: Promise<PairingRequestItem[]> | null = null
  private listeners = new Set<Listener>()

  getPending = (): PairingRequestItem[] => this.items

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener)
    return () => {
      this.listeners.delete(listener)
    }
  }

  private emit() {
    for (const fn of this.listeners) fn()
  }

  ensureLoaded(): Promise<PairingRequestItem[]> {
    if (this.loaded) return Promise.resolve(this.items)
    if (this.inFlight) return this.inFlight
    return this.refresh()
  }

  refresh(): Promise<PairingRequestItem[]> {
    if (this.inFlight) return this.inFlight
    const promise = apiCursorRequest<PairingRequestItem>("/api/v1/controllers/pairings")
      .then((page) => {
        const pending = page.items.filter((p) => p.status === "pending")
        this.items = pending
        this.loaded = true
        this.emit()
        return pending
      })
      .catch(() => this.items)
      .finally(() => {
        if (this.inFlight === promise) {
          this.inFlight = null
        }
      })
    this.inFlight = promise
    return promise
  }

  applyWsEvent(payload: { action?: string; pairing?: PairingRequestItem } | null | undefined) {
    const pairing = payload?.pairing
    if (!pairing?.id) return
    if (payload?.action === "created" && pairing.status === "pending") {
      this.items = [
        pairing,
        ...this.items.filter((p) => p.id !== pairing.id && p.device_id !== pairing.device_id),
      ]
    } else {
      this.items = this.items.filter((p) => p.id !== pairing.id)
    }
    this.loaded = true
    this.emit()
  }

  reset() {
    if (this.items.length === 0 && !this.loaded && !this.inFlight) return
    this.items = []
    this.loaded = false
    this.inFlight = null
    this.emit()
  }
}

export const pairingsStore = new PairingsStore()

export function usePendingPairings(): PairingRequestItem[] {
  return React.useSyncExternalStore(
    pairingsStore.subscribe,
    pairingsStore.getPending,
    pairingsStore.getPending
  )
}
