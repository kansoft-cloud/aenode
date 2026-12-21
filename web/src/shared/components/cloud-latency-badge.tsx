import * as React from "react"
import { cn } from "@/lib/utils"

interface CloudLatencyBadgeProps {
  latencyMs?: number | null
  isConnected?: boolean
  className?: string
  showDot?: boolean
}

export function CloudLatencyBadge({
  latencyMs,
  isConnected = true,
  className,
  showDot = true,
}: CloudLatencyBadgeProps) {
  if (!isConnected || latencyMs === undefined || latencyMs === null || latencyMs < 0) {
    return (
      <span
        className={cn(
          "inline-flex items-center gap-1.5 font-mono text-xs text-muted-foreground",
          className
        )}
      >
        {showDot && (
          <span className="size-1.5 shrink-0 rounded-full bg-muted-foreground/40" />
        )}
        <span>-- ms</span>
      </span>
    )
  }

  const val = Math.round(latencyMs)
  let colorClass = "text-emerald-700 dark:text-emerald-300"
  let dotClass = "bg-emerald-600 dark:bg-emerald-500"

  if (val > 150) {
    colorClass = "text-destructive"
    dotClass = "bg-destructive"
  } else if (val >= 50) {
    colorClass = "text-amber-600 dark:text-amber-400"
    dotClass = "bg-amber-500"
  }

  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 font-mono text-xs font-medium tabular-nums",
        colorClass,
        className
      )}
    >
      {showDot && <span className={cn("size-1.5 shrink-0 rounded-full", dotClass)} />}
      <span>{val} ms</span>
    </span>
  )
}

export interface TunnelCountdownState {
  isPermanent: boolean
  isRotating: boolean
  remainingSec: number | null
  formattedExpiryTime: string | null
  label: string
}

function parseTimestampMs(value?: string): number | null {
  if (!value) return null
  const parsed = Date.parse(value)
  return Number.isNaN(parsed) ? null : parsed
}

function formatDurationClock(totalSeconds: number): string {
  const s = Math.max(0, Math.floor(totalSeconds))
  const pad = (n: number) => String(n).padStart(2, "0")
  if (s >= 3600) {
    const h = Math.floor(s / 3600)
    const m = Math.floor((s % 3600) / 60)
    const rem = s % 60
    return `${pad(h)}:${pad(m)}:${pad(rem)}`
  }
  const m = Math.floor(s / 60)
  const rem = s % 60
  return `${pad(m)}:${pad(rem)}`
}

export function useTunnelCountdown(
  urlExpiresAt?: string,
  sessionMinutes?: number,
  serverTime?: string,
  onExpired?: () => void | Promise<void>
): TunnelCountdownState {
  const expMs = React.useMemo(() => parseTimestampMs(urlExpiresAt), [urlExpiresAt])
  const srvMs = React.useMemo(() => parseTimestampMs(serverTime), [serverTime])

  const [nowMs, setNowMs] = React.useState(() => Date.now())
  const [clockOffsetMs, setClockOffsetMs] = React.useState<number>(() =>
    srvMs !== null ? srvMs - Date.now() : 0
  )
  const onExpiredRef = React.useRef(onExpired)

  React.useEffect(() => {
    onExpiredRef.current = onExpired
  }, [onExpired])

  React.useEffect(() => {
    const id = window.setTimeout(() => {
      setNowMs(Date.now())
      setClockOffsetMs(srvMs !== null ? srvMs - Date.now() : 0)
    }, 0)
    return () => window.clearTimeout(id)
  }, [expMs, srvMs])

  React.useEffect(() => {
    if (expMs === null) return
    const timer = window.setInterval(() => {
      setNowMs(Date.now())
    }, 1000)
    return () => window.clearInterval(timer)
  }, [expMs])

  const deadlineMs = expMs !== null ? expMs - clockOffsetMs : null
  const isPermanent =
    sessionMinutes !== undefined && sessionMinutes <= 0 && !urlExpiresAt
  const remainingSec =
    !isPermanent && deadlineMs !== null
      ? Math.max(0, Math.floor((deadlineMs - nowMs) / 1000))
      : null
  const isRotating = !isPermanent && remainingSec === 0

  React.useEffect(() => {
    if (!isRotating || deadlineMs === null) return
    const delays = [5_000, 15_000, 30_000]
    const timers = delays.map((delay) =>
      window.setTimeout(() => {
        void onExpiredRef.current?.()
      }, delay)
    )
    return () => {
      timers.forEach((id) => window.clearTimeout(id))
    }
  }, [isRotating, deadlineMs])

  if (isPermanent) {
    return {
      isPermanent: true,
      isRotating: false,
      remainingSec: null,
      formattedExpiryTime: null,
      label: "",
    }
  }

  if (deadlineMs === null || remainingSec === null) {
    return {
      isPermanent: false,
      isRotating: false,
      remainingSec: null,
      formattedExpiryTime: null,
      label: "",
    }
  }

  const formattedExpiryTime = new Date(deadlineMs).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  })

  const label = remainingSec > 0 ? formatDurationClock(remainingSec) : ""

  return {
    isPermanent: false,
    isRotating,
    remainingSec,
    formattedExpiryTime,
    label,
  }
}
