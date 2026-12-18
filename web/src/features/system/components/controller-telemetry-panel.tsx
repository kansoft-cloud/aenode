import { Clock, History } from "lucide-react"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { MetricTile } from "@/shared/components/metric-tile"
import { formatDateTimeFull } from "@/shared/lib/format"
import type { ControllerItem, ControllerTelemetryState } from "../types"

interface ControllerTelemetryPanelProps {
  controller: ControllerItem
  edge?: { firmware_version?: string; ip_address?: string; mac_address?: string }
  telemetry?: ControllerTelemetryState | null
  online: boolean
  cpuText: string
  ramText: string
  uptimeText: string
  firmwareWaiting: boolean
}

export function ControllerTelemetryPanel({
  controller,
  edge,
  telemetry,
  online,
  cpuText,
  ramText,
  uptimeText,
  firmwareWaiting,
}: ControllerTelemetryPanelProps) {
  const { t, locale } = useI18n()
  return (
    <div className="flex flex-col gap-2.5">
      <div className="grid grid-cols-2 gap-2">
        <MetricTile
          label="CPU"
          valueText={cpuText}
          percent={telemetry?.cpu ?? null}
          online={online}
        />
        <MetricTile
          label="RAM"
          valueText={ramText}
          percent={telemetry?.ramPercent ?? null}
          online={online}
        />
      </div>

      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span className="flex items-center gap-1.5">
          <Clock className="size-3.5" />
          <span>{t.system.controllers.uptime}</span>
        </span>
        <span className="font-mono font-medium tabular-nums text-foreground">
          {uptimeText}
        </span>
      </div>

      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span className="flex items-center gap-1.5">
          <History className="size-3.5" />
          <span>{t.system.controllers.lastSeen}</span>
        </span>
        <span className="font-mono font-medium tabular-nums text-foreground">
          {controller.last_seen_at
            ? formatDateTimeFull(controller.last_seen_at, locale)
            : "-"}
        </span>
      </div>

      <div className="grid gap-1.5 rounded-lg border bg-muted/30 p-2.5 text-xs">
        <div className="flex items-center justify-between gap-2">
          <span className="text-muted-foreground">{t.system.controllers.firmware}</span>
          <span className="truncate font-mono font-medium">
            {edge?.firmware_version || "-"}
          </span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span className="text-muted-foreground">{t.system.controllers.ip}</span>
          <span className="truncate font-mono font-medium">
            {edge?.ip_address || "-"}
          </span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span className="text-muted-foreground">{t.system.controllers.mac}</span>
          <span className="truncate font-mono font-medium">
            {edge?.mac_address || "-"}
          </span>
        </div>
      </div>

      {firmwareWaiting && (
        <div className="flex items-center gap-2 rounded-lg border border-amber-500/40 bg-amber-500/10 p-2.5 text-xs text-amber-950 dark:text-amber-100">
          <Spinner className="size-3.5 shrink-0 text-amber-600 dark:text-amber-400" />
          <span>{t.system.controllers.firmwareUpdate.waitingReboot}</span>
        </div>
      )}
    </div>
  )
}
