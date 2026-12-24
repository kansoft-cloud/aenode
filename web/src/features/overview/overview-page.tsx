import * as React from "react"
import { AlertCircle, AlertTriangle, ChevronRight, RefreshCw } from "lucide-react"
import { useNavigate } from "react-router"
import { toast } from "sonner"
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Spinner } from "@/components/ui/spinner"
import { EmptyState } from "@/shared/components/empty-state"
import { OverviewSkeleton } from "@/shared/components/skeletons"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { isAbortError } from "@/shared/lib/api-client"
import { hasPermission } from "@/shared/lib/permissions"
import { useWsStatus, useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import { Chart24h } from "./components/chart-24h"
import { HardwareCard } from "./components/hardware-card"
import { HardwareDialog } from "./components/hardware-dialog"
import { HealthCard } from "./components/health-card"
import { KpiGrid } from "./components/kpi-grid"
import { RecentActivities } from "./components/recent-activities"
import { fetchOverview } from "./overview-api"
import type {
  AggregateControllerNetworkMetrics,
  OverviewCloud,
  OverviewData,
  OverviewHealth,
} from "./types"

const MemoKpiGrid = React.memo(KpiGrid)
const MemoChart24h = React.memo(Chart24h)
const MemoRecentActivities = React.memo(RecentActivities)

const FALLBACK_POLL_MS = 30_000
const EVENT_DEBOUNCE_MS = 1_500

interface MetricsSnapshotPayload {
  health?: { score?: number; status?: string }
  cpu?: { percent?: number }
  memory?: { used_bytes?: number; total_bytes?: number; percent?: number }
  disk?: { used_bytes?: number; total_bytes?: number; percent?: number }
  network?: { rx_bytes_per_sec?: number; tx_bytes_per_sec?: number }
  system?: { uptime_sec?: number }
  database?: { size_bytes?: number; estimated_gzip_bytes?: number }
}

function mapSnapshotToHealth(
  snap: MetricsSnapshotPayload,
  prev: OverviewHealth
): OverviewHealth {
  return {
    score: snap.health?.score ?? prev.score,
    status: snap.health?.status ?? prev.status,
    uptime_sec: snap.system?.uptime_sec ?? prev.uptime_sec,
    cpu_percent: snap.cpu?.percent ?? prev.cpu_percent,
    memory_percent: snap.memory?.percent ?? prev.memory_percent,
    memory_used_bytes: snap.memory?.used_bytes ?? prev.memory_used_bytes,
    memory_total_bytes: snap.memory?.total_bytes ?? prev.memory_total_bytes,
    disk_percent: snap.disk?.percent ?? prev.disk_percent,
    disk_used_bytes: snap.disk?.used_bytes ?? prev.disk_used_bytes,
    disk_total_bytes: snap.disk?.total_bytes ?? prev.disk_total_bytes,
    network_rx_bytes_sec:
      snap.network?.rx_bytes_per_sec ?? prev.network_rx_bytes_sec,
    network_tx_bytes_sec:
      snap.network?.tx_bytes_per_sec ?? prev.network_tx_bytes_sec,
    db_size_bytes: snap.database?.size_bytes ?? prev.db_size_bytes,
    db_estimated_gzip_bytes:
      snap.database?.estimated_gzip_bytes ?? prev.db_estimated_gzip_bytes,
  }
}

const EMPTY_DATA: OverviewData = {
  health: {
    score: 0,
    status: "good",
    uptime_sec: 0,
    cpu_percent: 0,
    memory_percent: 0,
    memory_used_bytes: 0,
    memory_total_bytes: 0,
    disk_percent: 0,
    disk_used_bytes: 0,
    disk_total_bytes: 0,
    network_rx_bytes_sec: 0,
    network_tx_bytes_sec: 0,
    db_size_bytes: 0,
    db_estimated_gzip_bytes: 0,
  },
  cloud: {
    status: "unconfigured",
    is_configured: false,
    is_connected: false,
    latency_ms: -1,
    session_minutes: 0,
  },
  kpis: {
    controllers: { active: 0, total: 0 },
    devices: { active: 0, total: 0 },
    rules: { active: 0, total: 0 },
    scenes: { active: 0, total: 0 },
    alerts: { active: 0, total: 0 },
  },
  chart_24h: [],
  recent_activities: [],
}

export function OverviewPage() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const navigate = useNavigate()
  const wsStatus = useWsStatus()
  const [data, setData] = React.useState<OverviewData>(EMPTY_DATA)
  const [isLoading, setIsLoading] = React.useState(true)
  const [isRefreshing, setIsRefreshing] = React.useState(false)
  const [hasLoaded, setHasLoaded] = React.useState(false)
  const [loadError, setLoadError] = React.useState<string | null>(null)
  const [hardwareOpen, setHardwareOpen] = React.useState(false)
  const debounceTimerRef = React.useRef<number | null>(null)
  const lastLoadedAtRef = React.useRef(0)
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  const handleManualRefresh = async () => {
    setIsRefreshing(true)
    try {
      const next = await fetchOverview()
      lastLoadedAtRef.current = Date.now()
      setData(next)
      setHasLoaded(true)
      setLoadError(null)
    } catch (err) {
      const msg = tErrorRef.current(err)
      toast.error(msg)
      setLoadError(msg)
    } finally {
      setIsRefreshing(false)
    }
  }

  const scheduleOverviewRefresh = React.useCallback(() => {
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current)
    }
    debounceTimerRef.current = window.setTimeout(() => {
      debounceTimerRef.current = null
      void fetchOverview()
        .then((next) => {
          lastLoadedAtRef.current = Date.now()
          setData(next)
          setHasLoaded(true)
          setLoadError(null)
        })
        .catch(() => {
          // Keep current view; WS status badge shows connection state
        })
    }, EVENT_DEBOUNCE_MS)
  }, [])

  React.useEffect(() => {
    return () => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current)
      }
    }
  }, [])

  useDeferredEffect(async (signal) => {
    try {
      const next = await fetchOverview(signal)
      if (signal.aborted) return
      lastLoadedAtRef.current = Date.now()
      setData(next)
      setHasLoaded(true)
      setLoadError(null)
    } catch (err) {
      if (isAbortError(err) || signal.aborted) return
      const msg = tErrorRef.current(err)
      toast.error(msg)
      setLoadError(msg)
    } finally {
      if (!signal.aborted) setIsLoading(false)
    }
  }, [])

  React.useEffect(() => {
    if (wsStatus === "connected") return
    let inFlight = false
    let controller: AbortController | null = null
    const timer = window.setInterval(() => {
      if (document.hidden || inFlight) return
      inFlight = true
      controller = new AbortController()
      void fetchOverview(controller.signal)
        .then((next) => {
          lastLoadedAtRef.current = Date.now()
          setData(next)
          setHasLoaded(true)
          setLoadError(null)
        })
        .catch(() => {
          // Keep current view; WS status badge shows connection state
        })
        .finally(() => {
          inFlight = false
          controller = null
        })
    }, FALLBACK_POLL_MS)

    return () => {
      window.clearInterval(timer)
      controller?.abort()
    }
  }, [wsStatus])

  useWsTopic(
    "system.metrics",
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as MetricsSnapshotPayload | undefined
      if (!payload) return
      setData((prev) => ({
        ...prev,
        health: mapSnapshotToHealth(payload, prev.health),
      }))
    },
    { skipSnapshot: true }
  )

  useWsTopic(
    "system.cloud",
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as OverviewCloud | undefined
      if (!payload) return
      setData((prev) => ({
        ...prev,
        cloud: payload,
      }))
    },
    { skipSnapshot: true }
  )

  useWsTopic(
    "controller.network",
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as AggregateControllerNetworkMetrics | undefined
      if (!payload) return
      setData((prev) => ({
        ...prev,
        controller_network: payload,
      }))
    },
    { skipSnapshot: true }
  )

  const handleDomainEvent = React.useCallback(
    (msg: WsMessage) => {
      if (msg.type !== "event") return
      if (Date.now() - lastLoadedAtRef.current < 3_000) return
      scheduleOverviewRefresh()
    },
    [scheduleOverviewRefresh]
  )

  useWsTopic("controller.status", handleDomainEvent, { skipSnapshot: true })
  useWsTopic("scene.status", handleDomainEvent, { skipSnapshot: true })
  useWsTopic("automation.status", handleDomainEvent, { skipSnapshot: true })

  const displayName = user?.display_name || user?.username || ""
  const canManageSystem = hasPermission(user?.role?.permissions, "system", "manage")

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 md:flex-none lg:gap-5">
      <div className="flex shrink-0 items-center justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-xl font-bold tracking-tight">
            {t.overview.title}
          </h1>
          {displayName && (
            <p className="truncate text-xs text-muted-foreground">
              {t.overview.greeting}, {displayName}
            </p>
          )}
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          aria-label={t.controls.refresh}
          disabled={isLoading || isRefreshing}
          className="max-sm:size-7 max-sm:gap-0 max-sm:px-0!"
          onClick={() => {
            void handleManualRefresh()
          }}
        >
          {isRefreshing ? (
            <Spinner data-icon="inline-start" className="max-sm:m-0" />
          ) : (
            <RefreshCw data-icon="inline-start" className="max-sm:m-0" />
          )}
          <span className="hidden sm:inline">{t.controls.refresh}</span>
        </Button>
      </div>

      <div className="-mx-4 -mt-1 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto overscroll-y-contain px-4 pt-1 pb-4 md:mx-0 md:mt-0 md:overflow-visible md:px-0 md:pt-0 md:pb-0 lg:gap-5">
      {isLoading || isRefreshing ? (
        <OverviewSkeleton />
      ) : !hasLoaded && loadError ? (
        <EmptyState
          icon={AlertCircle}
          title={loadError}
          action={
            <Button type="button" variant="outline" size="sm" onClick={() => void handleManualRefresh()}>
              {t.common.retry}
            </Button>
          }
        />
      ) : (
        <>

          {data.kpis.alerts.active > 0 && (
            <Alert
              className="cursor-pointer"
              onClick={() => navigate("/controllers")}
            >
              <AlertTriangle />
              <AlertDescription>
                {t.overview.alertBanner.replace(
                  "{count}",
                  String(data.kpis.alerts.active)
                )}
              </AlertDescription>
              <AlertAction>
                <ChevronRight className="size-4" />
              </AlertAction>
            </Alert>
          )}

          {/* Row 1: Health + Cloud Tunnel (left) & Hardware Resources (right) */}
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-12 lg:gap-5">
            <div className="lg:col-span-6 xl:col-span-5">
              <HealthCard
                health={data.health}
                cloud={data.cloud}
                canManageCloud={canManageSystem}
                onCloudExpired={scheduleOverviewRefresh}
                onOpenDetails={() => setHardwareOpen(true)}
              />
            </div>
            <div className="hidden lg:col-span-6 lg:block xl:col-span-7">
              <HardwareCard health={data.health} />
            </div>
          </div>

          {/* Row 2: 4 KPI Cards (2x2 mobile, 4-across desktop) */}
          <MemoKpiGrid kpis={data.kpis} controllerNetwork={data.controller_network} />

          {/* Row 3: 24h Chart + Recent Activities (stacked mobile, 2-col desktop) */}
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-12 lg:gap-5">
            <div className="lg:col-span-7">
              <MemoChart24h points={data.chart_24h} />
            </div>
            <div className="lg:col-span-5">
              <MemoRecentActivities activities={data.recent_activities} />
            </div>
          </div>

          <HardwareDialog
            open={hardwareOpen}
            health={data.health}
            onClose={() => setHardwareOpen(false)}
          />
        </>
      )}
      </div>
    </div>
  )
}
