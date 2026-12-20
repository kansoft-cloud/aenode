import { ArrowDown, ArrowUp, ChevronRight, Cpu, Database, HardDrive, MemoryStick, Network } from "lucide-react"
import { Card, CardContent } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { formatBytes, formatBytesMinKB, formatRate, formatUptime } from "@/shared/lib/format"
import type { OverviewHealth } from "../types"

interface HealthCardProps {
  userName: string
  health: OverviewHealth
  onOpenDetails: () => void
}

function getStatusStyle(status: string, score: number): { ring: string; tone: StatusTone } {
  if (status === "critical" || score < 50) {
    return { ring: "text-destructive", tone: "danger" }
  }
  if (status === "warning" || status === "degraded" || score < 80) {
    return { ring: "text-amber-500", tone: "warning" }
  }
  return { ring: "text-emerald-600 dark:text-emerald-400", tone: "success" }
}

export function HealthCard({
  userName,
  health,
  onOpenDetails,
}: HealthCardProps) {
  const { t } = useI18n()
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
    <Card>
      <CardContent className="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
        {/* Left: Greeting + Score Gauge */}
        <button
          type="button"
          onClick={onOpenDetails}
          className="flex w-full flex-col gap-3 text-left lg:w-auto lg:cursor-default"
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
                  {t.overview.greeting}, {userName}
                </h2>
                <StatusBadge tone={colors.tone} label={statusLabel} />
              </div>
              <p className="mt-1 text-xs text-muted-foreground">
                {t.overview.uptime}:{" "}
                <span className="font-medium text-foreground">
                  {formatUptime(health.uptime_sec)}
                </span>
              </p>
              <p className="mt-1 text-xs text-muted-foreground lg:hidden">
                {t.overview.hardware.tapHint}
              </p>
            </div>

            <ChevronRight className="size-4 shrink-0 text-muted-foreground lg:hidden" />
          </div>

          <div className="flex w-full items-center justify-between gap-2 border-t pt-3 text-xs lg:hidden">
            <span className="flex items-center gap-1.5 text-muted-foreground">
              <Database className="size-3.5 shrink-0" />
              <span>{t.overview.hardware.database}</span>
            </span>
            <span className="font-semibold tabular-nums">
              {formatBytesMinKB(health.db_size_bytes)}{" "}
              <span className="font-normal text-muted-foreground">
                (~{formatBytesMinKB(health.db_estimated_gzip_bytes)} .gz)
              </span>
            </span>
          </div>
        </button>

        {/* Right (Desktop): Inline Hardware Metrics */}
        <div className="hidden grid-cols-5 gap-3 border-l pl-6 lg:grid">
          <div className="min-w-[85px] space-y-1">
            <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Cpu className="size-3.5" />
              <span>{t.overview.hardware.cpu}</span>
            </div>
            <p className="text-base font-semibold tabular-nums">
              {health.cpu_percent.toFixed(0)}%
            </p>
          </div>

          <div className="min-w-[110px] space-y-1">
            <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
              <MemoryStick className="size-3.5" />
              <span>{t.overview.hardware.memory}</span>
            </div>
            <p className="text-base font-semibold tabular-nums">
              {health.memory_percent.toFixed(0)}%
            </p>
            <p className="text-[11px] text-muted-foreground tabular-nums">
              {formatBytes(health.memory_used_bytes)} /{" "}
              {formatBytes(health.memory_total_bytes)}
            </p>
          </div>

          <div className="min-w-[110px] space-y-1">
            <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
              <HardDrive className="size-3.5" />
              <span>{t.overview.hardware.disk}</span>
            </div>
            <p className="text-base font-semibold tabular-nums">
              {health.disk_percent.toFixed(0)}%
            </p>
            <p className="text-[11px] text-muted-foreground tabular-nums">
              {formatBytes(health.disk_used_bytes)} /{" "}
              {formatBytes(health.disk_total_bytes)}
            </p>
          </div>

          <div className="min-w-[110px] space-y-1">
            <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Database className="size-3.5" />
              <span>{t.overview.hardware.database}</span>
            </div>
            <p className="text-base font-semibold tabular-nums">
              {formatBytesMinKB(health.db_size_bytes)}
            </p>
            <p className="text-[11px] text-muted-foreground tabular-nums">
              ~{formatBytesMinKB(health.db_estimated_gzip_bytes)} (.gz)
            </p>
          </div>

          <div className="min-w-[110px] space-y-1">
            <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Network className="size-3.5" />
              <span>{t.overview.hardware.network}</span>
            </div>
            <div className="space-y-0.5 text-xs font-medium tabular-nums">
              <div className="flex items-center gap-1">
                <ArrowDown className="size-3 text-emerald-600 dark:text-emerald-400" />
                <span>{formatRate(health.network_rx_bytes_sec)}</span>
              </div>
              <div className="flex items-center gap-1">
                <ArrowUp className="size-3 text-muted-foreground" />
                <span>{formatRate(health.network_tx_bytes_sec)}</span>
              </div>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
