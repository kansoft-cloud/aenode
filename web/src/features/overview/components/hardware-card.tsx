import { ArrowDown, ArrowUp, Database, Network } from "lucide-react"
import { Card, CardContent } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { formatBytes, formatBytesMinKB, formatRate } from "@/shared/lib/format"
import type { OverviewHealth } from "../types"

interface HardwareCardProps {
  health: OverviewHealth
}

export function getResourceDotClass(percent: number): string {
  if (percent >= 90) return "bg-(--status-danger)"
  if (percent >= 75) return "bg-(--status-warning)"
  return "bg-(--status-good)"
}

function getResourceStrokeClass(percent: number): string {
  if (percent >= 90) return "text-(--status-danger)"
  if (percent >= 75) return "text-(--status-warning)"
  return "text-(--status-good)"
}

export function ResourceRing({
  percent,
  label,
  detail,
  stacked = false,
}: {
  percent: number
  label: string
  detail?: string
  stacked?: boolean
}) {
  const clamped = Math.max(0, Math.min(100, percent))
  const radius = 22
  const circumference = 2 * Math.PI * radius
  const strokeDashoffset = circumference - (clamped / 100) * circumference

  return (
    <div
      className={
        stacked
          ? "flex min-w-0 items-center gap-3 min-[360px]:flex-col min-[360px]:gap-2 min-[360px]:text-center"
          : "flex min-w-0 items-center gap-3"
      }
    >
      <div
        className={`relative flex shrink-0 items-center justify-center ${
          stacked ? "size-14 min-[360px]:size-16" : "size-14"
        }`}
      >
        <svg className="size-full -rotate-90" viewBox="0 0 56 56">
          <circle
            cx="28"
            cy="28"
            r={radius}
            fill="none"
            strokeWidth="5"
            className="stroke-muted"
          />
          <circle
            cx="28"
            cy="28"
            r={radius}
            fill="none"
            strokeWidth="5"
            strokeLinecap="round"
            strokeDasharray={circumference}
            strokeDashoffset={strokeDashoffset}
            className={`stroke-current transition-all duration-500 ${getResourceStrokeClass(clamped)}`}
          />
        </svg>
        <span className="absolute text-xs font-bold tabular-nums">
          {Math.round(clamped)}%
        </span>
      </div>

      <div className={stacked ? "min-w-0 flex-1 min-[360px]:w-full min-[360px]:flex-none" : "min-w-0 flex-1"}>
        <p className="truncate text-sm font-semibold leading-tight">{label}</p>
        {detail && (
          <p className="mt-0.5 truncate text-[11px] text-muted-foreground tabular-nums">
            {detail}
          </p>
        )}
      </div>
    </div>
  )
}

export function HardwareCard({ health }: HardwareCardProps) {
  const { t } = useI18n()

  return (
    <Card className="flex h-full flex-col">
      <CardContent className="flex flex-1 flex-col justify-between gap-3">
        <p className="text-xs font-medium text-muted-foreground">
          {t.overview.hardware.title}
        </p>

        <div className="grid grid-cols-3 gap-3">
          <ResourceRing
            percent={health.cpu_percent}
            label={t.overview.hardware.cpu}
          />
          <ResourceRing
            percent={health.memory_percent}
            label={t.overview.hardware.memory}
            detail={`${formatBytes(health.memory_used_bytes)} / ${formatBytes(health.memory_total_bytes)}`}
          />
          <ResourceRing
            percent={health.disk_percent}
            label={t.overview.hardware.disk}
            detail={`${formatBytes(health.disk_used_bytes)} / ${formatBytes(health.disk_total_bytes)}`}
          />
        </div>

        <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-1.5 border-t pt-2.5 text-xs">
          <div className="flex items-center gap-2">
            <Database className="size-3.5 shrink-0 text-muted-foreground" />
            <span className="text-muted-foreground">
              {t.overview.hardware.database}
            </span>
            <span className="font-semibold tabular-nums">
              {formatBytesMinKB(health.db_size_bytes)}{" "}
              <span className="font-normal text-muted-foreground">
                (~{formatBytesMinKB(health.db_estimated_gzip_bytes)} .gz)
              </span>
            </span>
          </div>

          <div className="flex items-center gap-2">
            <Network className="size-3.5 shrink-0 text-muted-foreground" />
            <span className="text-muted-foreground">
              {t.overview.hardware.network}
            </span>
            <span className="flex items-center gap-1.5 font-medium tabular-nums">
              <span className="inline-flex items-center gap-0.5">
                <ArrowDown className="size-3 text-(--net-down)" strokeWidth={2.5} />
                {formatRate(health.network_rx_bytes_sec)}
              </span>
              <span className="text-muted-foreground">·</span>
              <span className="inline-flex items-center gap-0.5">
                <ArrowUp className="size-3 text-(--net-up)" strokeWidth={2.5} />
                {formatRate(health.network_tx_bytes_sec)}
              </span>
            </span>
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
