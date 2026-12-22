import { ArrowDown, ArrowUp, Clock, Database, Network } from "lucide-react"
import { useI18n } from "@/i18n"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { formatBytes, formatBytesMinKB, formatRate, formatUptime } from "@/shared/lib/format"
import type { OverviewHealth } from "../types"
import { ResourceRing } from "./hardware-card"
import { useLiveUptime } from "./health-card"

interface HardwareDialogProps {
  open: boolean
  health: OverviewHealth
  onClose: () => void
}

export function HardwareDialog({ open, health, onClose }: HardwareDialogProps) {
  const { t } = useI18n()
  const liveUptimeSec = useLiveUptime(health.uptime_sec)

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={t.overview.hardware.title}
      size="sm"
    >
      <div className="flex flex-col gap-4 text-sm">
        <div className="grid grid-cols-1 gap-3 min-[360px]:grid-cols-3 min-[360px]:gap-2">
          <ResourceRing
            stacked
            percent={health.cpu_percent}
            label={t.overview.hardware.cpu}
          />
          <ResourceRing
            stacked
            percent={health.memory_percent}
            label={t.overview.hardware.memory}
            detail={`${formatBytes(health.memory_used_bytes)} / ${formatBytes(health.memory_total_bytes)}`}
          />
          <ResourceRing
            stacked
            percent={health.disk_percent}
            label={t.overview.hardware.disk}
            detail={`${formatBytes(health.disk_used_bytes)} / ${formatBytes(health.disk_total_bytes)}`}
          />
        </div>

        <div className="flex flex-col gap-2.5 border-t pt-3 text-xs">
          <div className="flex items-center justify-between gap-2">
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

          <div className="flex items-center justify-between gap-2">
            <span className="flex items-center gap-1.5 text-muted-foreground">
              <Network className="size-3.5 shrink-0" />
              <span>{t.overview.hardware.network}</span>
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

          <div className="flex items-center justify-between gap-2">
            <span className="flex items-center gap-1.5 text-muted-foreground">
              <Clock className="size-3.5 shrink-0" />
              <span>{t.overview.uptime}</span>
            </span>
            <span className="font-semibold tabular-nums">
              {formatUptime(liveUptimeSec)}
            </span>
          </div>
        </div>
      </div>
    </ResponsiveSheet>
  )
}
