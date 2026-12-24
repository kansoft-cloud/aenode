import * as React from "react"
import { withBasePath } from "@/shared/lib/base-path"

export interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>
}

export interface PwaState {
  canInstall: boolean
  isInstalled: boolean
  hasUpdate: boolean
  isSecureContext: boolean
  isIos: boolean
}

function detectInstalled(): boolean {
  if (typeof window === "undefined") return false
  return (
    window.matchMedia("(display-mode: standalone)").matches ||
    Boolean((navigator as Navigator & { standalone?: boolean }).standalone)
  )
}

function detectIos(): boolean {
  if (typeof navigator === "undefined") return false
  return (
    /iphone|ipad|ipod/i.test(navigator.userAgent) ||
    (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1)
  )
}

let initialized = false
let deferredPrompt: BeforeInstallPromptEvent | null = null
let registration: ServiceWorkerRegistration | null = null
const listeners = new Set<() => void>()

let state: PwaState = {
  canInstall: false,
  isInstalled: detectInstalled(),
  hasUpdate: false,
  isSecureContext: typeof window !== "undefined" ? window.isSecureContext : false,
  isIos: detectIos(),
}

function setState(patch: Partial<PwaState>) {
  state = { ...state, ...patch }
  listeners.forEach((listener) => listener())
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

function getSnapshot(): PwaState {
  return state
}

function attachRegistration(reg: ServiceWorkerRegistration) {
  registration = reg
  if (reg.waiting) {
    setState({ hasUpdate: true })
  }
  reg.addEventListener("updatefound", () => {
    const installing = reg.installing
    if (!installing) return
    installing.addEventListener("statechange", () => {
      if (installing.state === "installed" && navigator.serviceWorker.controller) {
        setState({ hasUpdate: true })
      }
    })
  })
}

function getScopeCachePrefix(): string {
  return `ae-shell:${withBasePath("/")}:`
}

export function initPwa(): void {
  if (initialized || typeof window === "undefined") return
  initialized = true

  setState({
    isInstalled: detectInstalled(),
    isSecureContext: window.isSecureContext,
    isIos: detectIos(),
  })

  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault()
    deferredPrompt = event as BeforeInstallPromptEvent
    setState({ canInstall: !detectInstalled() })
  })

  window.addEventListener("appinstalled", () => {
    deferredPrompt = null
    setState({ canInstall: false, isInstalled: true })
  })

  const standaloneMedia = window.matchMedia("(display-mode: standalone)")
  const handleDisplayChange = () => {
    const installed = detectInstalled()
    setState({
      isInstalled: installed,
      canInstall: !installed && Boolean(deferredPrompt),
    })
  }
  standaloneMedia.addEventListener("change", handleDisplayChange)

  if (import.meta.env.PROD && "serviceWorker" in navigator && window.isSecureContext) {
    let hadController = Boolean(navigator.serviceWorker.controller)
    let reloading = false
    navigator.serviceWorker.addEventListener("controllerchange", () => {
      if (!hadController) {
        hadController = true
        return
      }
      if (!reloading) {
        reloading = true
        window.location.reload()
      }
    })

    let lastUpdateCheck = 0
    const checkForUpdate = () => {
      if (document.visibilityState !== "visible" || !registration) return
      const now = Date.now()
      if (now - lastUpdateCheck < 60_000) return
      lastUpdateCheck = now
      registration.update().catch(() => {})
    }
    document.addEventListener("visibilitychange", checkForUpdate)

    const register = () => {
      navigator.serviceWorker
        .register(withBasePath("/sw.js"))
        .then((reg) => {
          lastUpdateCheck = Date.now()
          attachRegistration(reg)
        })
        .catch(() => {})
    }
    if (document.readyState === "complete") {
      register()
    } else {
      window.addEventListener("load", register, { once: true })
    }
  }
}

export function usePwa(): PwaState {
  return React.useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
}

export async function installPwa(): Promise<"accepted" | "dismissed" | "unavailable"> {
  if (!deferredPrompt) return "unavailable"
  const promptEvent = deferredPrompt
  await promptEvent.prompt()
  const { outcome } = await promptEvent.userChoice
  deferredPrompt = null
  setState({
    canInstall: false,
    isInstalled: outcome === "accepted" ? true : detectInstalled(),
  })
  return outcome
}

export async function updatePwa(): Promise<void> {
  if (registration?.waiting) {
    registration.waiting.postMessage({ type: "SKIP_WAITING" })
  } else if ("serviceWorker" in navigator && window.isSecureContext) {
    const reg =
      registration ??
      (await navigator.serviceWorker.getRegistration().catch(() => undefined))
    if (reg) {
      await reg.update().catch(() => {})
      if (reg.waiting) {
        reg.waiting.postMessage({ type: "SKIP_WAITING" })
      }
    }
  }

  if ("caches" in window) {
    try {
      const prefix = getScopeCachePrefix()
      const keys = await caches.keys()
      await Promise.all(
        keys
          .filter((key) => key.startsWith(prefix) || key === "ae-shell-v1")
          .map((key) => caches.delete(key))
      )
    } catch {
      // Ignore cache deletion errors
    }
  }

  window.location.reload()
}
