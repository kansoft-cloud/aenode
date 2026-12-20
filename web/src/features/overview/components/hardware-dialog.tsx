import { useI18n } from "@/i18n"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { formatBytes, formatBytesMinKB, formatRate, formatUptime } from "@/shared/lib/format"
import type { OverviewHealth } from "../types"

interface HardwareDialogProps {
  open: boolean
  health: OverviewHealth
  onClose: () => void
}

function MeterBar({ percent }: { percent: number }) {
  const clamped = Math.max(0, Math.min(100, percent))
  const barColor =
    clamped >= 90
      ? "bg-destructive"
      : clamped >= 75
        ? "bg-amber-500"
        : "bg-primary"

  return (
    <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
      <div
        className={`h-full rounded-full transition-all ${barColor}`}
        style={{ width: `${clamped}%` }}
      />
    </div>
  )
}

export function HardwareDialog({ open, health, onClose }: HardwareDialogProps) {
  const { t } = useI18n()

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={t.overview.hardware.title}
      size="sm"
    >
      <div className="flex flex-col gap-4 text-sm">
        <div className="flex flex-col gap-1.5">
          <div className="flex justify-between">
            <span className="text-muted-foreground">
              {t.overview.hardware.cpu}
            </span>
            <span className="font-medium tabular-nums">
              {health.cpu_percent.toFixed(1)}%
            </span>
          </div>
          <MeterBar percent={health.cpu_percent} />
        </div>

        <div className="flex flex-col gap-1.5">
          <div className="flex justify-between">
            <span className="text-muted-foreground">
              {t.overview.hardware.memory}
            </span>
            <span className="font-medium tabular-nums">
              {formatBytes(health.memory_used_bytes)} /{" "}
              {formatBytes(health.memory_total_bytes)} (
              {health.memory_percent.toFixed(0)}%)
            </span>
          </div>
          <MeterBar percent={health.memory_percent} />
        </div>

        <div className="flex flex-col gap-1.5">
          <div className="flex justify-between">
            <span className="text-muted-foreground">
              {t.overview.hardware.disk}
            </span>
            <span className="font-medium tabular-nums">
              {formatBytes(health.disk_used_bytes)} /{" "}
              {formatBytes(health.disk_total_bytes)} (
              {health.disk_percent.toFixed(0)}%)
            </span>
          </div>
          <MeterBar percent={health.disk_percent} />
        </div>

        <div className="flex items-center justify-between border-t pt-3">
          <span className="text-muted-foreground">
            {t.overview.hardware.database}
          </span>
          <span className="text-xs font-medium tabular-nums">
            {formatBytesMinKB(health.db_size_bytes)}{" "}
            <span className="text-muted-foreground">
              (~{formatBytesMinKB(health.db_estimated_gzip_bytes)} .gz)
            </span>
          </span>
        </div>

        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">
            {t.overview.hardware.network}
          </span>
          <span className="text-xs font-medium tabular-nums">
            ↓ {formatRate(health.network_rx_bytes_sec)} · ↑{" "}
            {formatRate(health.network_tx_bytes_sec)}
          </span>
        </div>

        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">{t.overview.uptime}</span>
          <span className="font-medium tabular-nums">
            {formatUptime(health.uptime_sec)}
          </span>
        </div>
      </div>
    </ResponsiveSheet>
  )
}
