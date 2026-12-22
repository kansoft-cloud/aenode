import * as React from "react"
import { ChevronRight, Clock, Cpu, Database, HardDrive, MemoryStick } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { formatBytesMinKB, formatUptime } from "@/shared/lib/format"
import type { OverviewCloud, OverviewHealth } from "../types"
import { CloudTunnelSection } from "./cloud-tunnel-card"
import { getResourceDotClass } from "./hardware-card"

interface HealthCardProps {
  health: OverviewHealth
  cloud: OverviewCloud
  canManageCloud: boolean
  onCloudExpired?: () => void | Promise<void>
  onOpenDetails: () => void
}

function getStatusStyle(status: string, score: number): { ring: string; tone: StatusTone } {
  if (status === "critical" || score < 50) {
    return { ring: "text-(--status-danger)", tone: "danger" }
  }
  if (status === "warning" || status === "degraded" || score < 80) {
    return { ring: "text-(--status-warning)", tone: "warning" }
  }
  return { ring: "text-(--status-good)", tone: "success" }
}

export function useLiveUptime(uptimeSec: number): number {
  const [state, setState] = React.useState({ baseSec: uptimeSec, extraSec: 0 })

  React.useEffect(() => {
    const id = window.setInterval(() => {
      setState((prev) =>
        prev.baseSec === uptimeSec
          ? { baseSec: uptimeSec, extraSec: prev.extraSec + 1 }
          : { baseSec: uptimeSec, extraSec: 1 }
      )
    }, 1000)
    return () => window.clearInterval(id)
  }, [uptimeSec])

  if (!Number.isFinite(uptimeSec) || uptimeSec <= 0) return 0
  return state.baseSec === uptimeSec ? uptimeSec + state.extraSec : uptimeSec
}

export function HealthCard({
  health,
  cloud,
  canManageCloud,
  onCloudExpired,
  onOpenDetails,
}: HealthCardProps) {
  const { t } = useI18n()
  const liveUptimeSec = useLiveUptime(health.uptime_sec)
  const score = Math.max(0, Math.min(100, Math.round(health.score)))
  const colors = getStatusStyle(health.status, score)

  const statusLabel =
    health.status === "critical"
      ? t.overview.status.critical
      : health.status === "warning" || health.status === "degraded"
        ? t.overview.status.warning
        : t.overview.status.good

  const radius = 26
  const circumference = 2 * Math.PI * radius
  const strokeDashoffset = circumference - (score / 100) * circumference

  return (
    <Card className="flex h-full flex-col">
      <CardContent className="flex flex-1 flex-col justify-between gap-4">
        {/* Mobile: interactive Health summary + independent Cloud Tunnel */}
        <div className="flex flex-1 flex-col gap-3 lg:hidden">
          <Button
            type="button"
            variant="ghost"
            onClick={onOpenDetails}
            className="h-auto w-full flex-col items-stretch gap-3 p-0 text-left font-normal hover:bg-transparent"
          >
            <div className="flex w-full items-center gap-4">
              <div className="relative flex size-16 shrink-0 items-center justify-center">
                <svg className="size-16 -rotate-90" viewBox="0 0 64 64">
                  <circle
                    cx="32"
                    cy="32"
                    r={radius}
                    fill="none"
                    strokeWidth="6"
                    className="stroke-muted"
                  />
                  <circle
                    cx="32"
                    cy="32"
                    r={radius}
                    fill="none"
                    strokeWidth="6"
                    strokeLinecap="round"
                    strokeDasharray={circumference}
                    strokeDashoffset={strokeDashoffset}
                    className={`stroke-current transition-all duration-500 ${colors.ring}`}
                  />
                </svg>
                <span className="absolute text-sm font-bold tabular-nums">
                  {score}
                </span>
              </div>

              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="truncate text-base font-semibold">
                    {t.overview.nodeHealth}
                  </h2>
                  <StatusBadge tone={colors.tone} label={statusLabel} />
                </div>
                <p className="mt-1 text-xs text-muted-foreground">
                  {t.overview.uptime}:{" "}
                  <span className="font-medium text-foreground tabular-nums">
                    {formatUptime(liveUptimeSec)}
                  </span>
                </p>
                <p className="mt-1 text-xs text-muted-foreground">
                  {t.overview.hardware.tapHint}
                </p>
              </div>

              <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
            </div>

            <div className="grid w-full grid-cols-2 gap-x-4 gap-y-2 border-t pt-3 text-xs">
              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 text-muted-foreground">
                  <span
                    className={`size-2 shrink-0 rounded-full ${getResourceDotClass(health.cpu_percent)}`}
                  />
                  <Cpu className="size-3.5 shrink-0" />
                  <span>{t.overview.hardware.cpu}</span>
                </span>
                <span className="font-semibold tabular-nums">
                  {health.cpu_percent.toFixed(0)}%
                </span>
              </div>

              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 text-muted-foreground">
                  <span
                    className={`size-2 shrink-0 rounded-full ${getResourceDotClass(health.memory_percent)}`}
                  />
                  <MemoryStick className="size-3.5 shrink-0" />
                  <span>{t.overview.hardware.memory}</span>
                </span>
                <span className="font-semibold tabular-nums">
                  {health.memory_percent.toFixed(0)}%
                </span>
              </div>

              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 text-muted-foreground">
                  <span
                    className={`size-2 shrink-0 rounded-full ${getResourceDotClass(health.disk_percent)}`}
                  />
                  <HardDrive className="size-3.5 shrink-0" />
                  <span>{t.overview.hardware.disk}</span>
                </span>
                <span className="font-semibold tabular-nums">
                  {health.disk_percent.toFixed(0)}%
                </span>
              </div>

              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 text-muted-foreground">
                  <Database className="size-3.5 shrink-0" />
                  <span>{t.overview.hardware.database}</span>
                </span>
                <span className="font-semibold tabular-nums">
                  {formatBytesMinKB(health.db_size_bytes)}
                </span>
              </div>
            </div>
          </Button>

          <CloudTunnelSection
            cloud={cloud}
            canManage={canManageCloud}
            onExpired={onCloudExpired}
          />
        </div>

        {/* Desktop: Health Summary + merged Cloud Tunnel */}
        <div className="hidden flex-1 flex-col justify-between gap-3 lg:flex">
          <div className="flex items-center gap-4">
            <div className="relative flex size-16 shrink-0 items-center justify-center">
              <svg className="size-16 -rotate-90" viewBox="0 0 64 64">
                <circle
                  cx="32"
                  cy="32"
                  r={radius}
                  fill="none"
                  strokeWidth="6"
                  className="stroke-muted"
                />
                <circle
                  cx="32"
                  cy="32"
                  r={radius}
                  fill="none"
                  strokeWidth="6"
                  strokeLinecap="round"
                  strokeDasharray={circumference}
                  strokeDashoffset={strokeDashoffset}
                  className={`stroke-current transition-all duration-500 ${colors.ring}`}
                />
              </svg>
              <span className="absolute text-base font-bold tabular-nums">
                {score}
              </span>
            </div>

            <div className="flex min-w-0 flex-1 flex-col gap-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="text-sm font-semibold leading-tight">
                  {t.overview.nodeHealth}
                </h2>
                <StatusBadge tone={colors.tone} label={statusLabel} />
              </div>
              <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <Clock className="size-3.5 shrink-0" />
                <span>{t.overview.uptime}:</span>
                <span className="font-semibold text-foreground tabular-nums">
                  {formatUptime(liveUptimeSec)}
                </span>
              </div>
            </div>
          </div>

          <CloudTunnelSection
            cloud={cloud}
            canManage={canManageCloud}
            onExpired={onCloudExpired}
          />
        </div>
      </CardContent>
    </Card>
  )
}
