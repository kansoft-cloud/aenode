import * as React from "react"
import { Clock, History } from "lucide-react"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { MetricTile } from "@/shared/components/metric-tile"
import { formatDateTimeFull } from "@/shared/lib/format"
import type { ControllerItem, ControllerTelemetryState } from "../types"
import { formatControllerUptime } from "./controller-card"

interface ControllerTelemetryPanelProps {
  controller: ControllerItem
  edge?: { firmware_version?: string; ip_address?: string; mac_address?: string }
  telemetry?: ControllerTelemetryState | null
  online: boolean
  cpuText: string
  ramText: string
  firmwareWaiting: boolean
}

export function ControllerTelemetryPanel({
  controller,
  edge,
  telemetry,
  online,
  cpuText,
  ramText,
  firmwareWaiting,
}: ControllerTelemetryPanelProps) {
  const { t, locale } = useI18n()
  const [nowMs, setNowMs] = React.useState(() => Date.now())
  const shouldTickUptime = Boolean(online && telemetry?.uptimeSec != null)

  React.useEffect(() => {
    if (!shouldTickUptime) return
    const kick = window.setTimeout(() => setNowMs(Date.now()), 0)
    const id = window.setInterval(() => setNowMs(Date.now()), 1000)
    return () => {
      window.clearTimeout(kick)
      window.clearInterval(id)
    }
  }, [shouldTickUptime])

  const uptimeText = React.useMemo(() => {
    if (!online || telemetry?.uptimeSec == null) return "-"
    const elapsedSec = Math.max(0, Math.floor((nowMs - telemetry.receivedAtMs) / 1000))
    return formatControllerUptime(telemetry.uptimeSec + elapsedSec)
  }, [nowMs, online, telemetry])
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
        <Alert>
          <Spinner />
          <AlertDescription>
            {t.system.controllers.firmwareUpdate.waitingReboot}
          </AlertDescription>
        </Alert>
      )}
    </div>
  )
}
