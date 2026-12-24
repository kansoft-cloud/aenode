import * as React from "react"
import { ArrowDown, ArrowUp, Clock, History, Network } from "lucide-react"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Spinner } from "@/components/ui/spinner"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { MetricTile } from "@/shared/components/metric-tile"
import { formatBytes, formatDateTimeFull, formatRate, formatUptime } from "@/shared/lib/format"
import type {
  ControllerItem,
  ControllerNetworkMetrics,
  ControllerTelemetryState,
} from "../types"
import { formatControllerUptime } from "./controller-card"

interface ControllerTelemetryPanelProps {
  controller: ControllerItem
  edge?: { firmware_version?: string; ip_address?: string; mac_address?: string }
  telemetry?: ControllerTelemetryState | null
  networkMetrics?: ControllerNetworkMetrics | null
  online: boolean
  cpuText: string
  ramText: string
  firmwareWaiting: boolean
}

export function ControllerTelemetryPanel({
  controller,
  edge,
  telemetry,
  networkMetrics,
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

      <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <span className="flex min-w-0 items-center gap-1.5">
          <Clock className="size-3.5 shrink-0" />
          <span className="truncate">{t.system.controllers.uptime}</span>
        </span>
        <span className="shrink-0 font-mono font-medium whitespace-nowrap tabular-nums text-foreground">
          {uptimeText}
        </span>
      </div>

      <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <span className="flex min-w-0 items-center gap-1.5">
          <History className="size-3.5 shrink-0" />
          <span className="truncate">{t.system.controllers.lastSeen}</span>
        </span>
        <span className="shrink-0 font-mono font-medium whitespace-nowrap tabular-nums text-foreground">
          {controller.last_seen_at
            ? formatDateTimeFull(controller.last_seen_at, locale)
            : "-"}
        </span>
      </div>

      <div className="grid gap-1.5 rounded-lg border bg-muted/30 p-2.5 text-xs">
        <div className="flex items-center justify-between gap-2">
          <span className="shrink-0 whitespace-nowrap text-muted-foreground">{t.system.controllers.firmware}</span>
          <span className="truncate font-mono font-medium">
            {edge?.firmware_version || "-"}
          </span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span className="shrink-0 whitespace-nowrap text-muted-foreground">{t.system.controllers.ip}</span>
          <span className="truncate font-mono font-medium">
            {edge?.ip_address || "-"}
          </span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span className="shrink-0 whitespace-nowrap text-muted-foreground">{t.system.controllers.mac}</span>
          <span className="truncate font-mono font-medium">
            {edge?.mac_address || "-"}
          </span>
        </div>
      </div>

      {!controller.simulation_mode && (
        <div className="grid gap-1.5 rounded-lg border bg-muted/30 p-2.5 text-xs">
          <div className="flex items-center justify-between gap-2">
            <span className="flex min-w-0 items-center gap-1.5 text-muted-foreground">
              <Network className="size-3.5 shrink-0" />
              <span className="truncate">{t.system.controllers.network.speed}</span>
            </span>
            <span className="flex shrink-0 items-center gap-1.5 font-mono font-medium whitespace-nowrap tabular-nums">
              <span className="inline-flex shrink-0 items-center gap-0.5 whitespace-nowrap">
                <ArrowDown className="size-3 shrink-0 text-(--net-down)" strokeWidth={2.5} />
                {formatRate(networkMetrics?.inbound_bytes_per_sec ?? 0)}
              </span>
              <span className="text-muted-foreground">·</span>
              <span className="inline-flex shrink-0 items-center gap-0.5 whitespace-nowrap">
                <ArrowUp className="size-3 shrink-0 text-(--net-up)" strokeWidth={2.5} />
                {formatRate(networkMetrics?.outbound_bytes_per_sec ?? 0)}
              </span>
            </span>
          </div>

          <div className="flex items-center justify-between gap-2">
            <span className="min-w-0 truncate text-muted-foreground">
              {t.system.controllers.network.totalUsed}
            </span>
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="shrink-0 cursor-default font-mono font-medium whitespace-nowrap tabular-nums text-foreground">
                  {formatBytes(networkMetrics?.total_bytes ?? 0)}{" "}
                  <span className="font-normal text-muted-foreground">
                    ({formatUptime(networkMetrics?.elapsed_sec ?? 0)})
                  </span>
                </span>
              </TooltipTrigger>
              <TooltipContent side="left" className="text-xs">
                <div className="flex items-center gap-2 font-mono tabular-nums">
                  <span className="inline-flex items-center gap-0.5">
                    <ArrowDown className="size-3 text-(--net-down)" strokeWidth={2.5} />
                    {formatBytes(networkMetrics?.total_inbound_bytes ?? 0)}
                  </span>
                  <span>·</span>
                  <span className="inline-flex items-center gap-0.5">
                    <ArrowUp className="size-3 text-(--net-up)" strokeWidth={2.5} />
                    {formatBytes(networkMetrics?.total_outbound_bytes ?? 0)}
                  </span>
                </div>
              </TooltipContent>
            </Tooltip>
          </div>

          <div className="flex items-center justify-between gap-2">
            <span className="min-w-0 truncate text-muted-foreground">
              {t.system.controllers.network.estimate24h}
            </span>
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="shrink-0 cursor-default font-mono font-medium whitespace-nowrap tabular-nums text-foreground">
                  {!networkMetrics || networkMetrics.warming_up
                    ? t.system.controllers.network.sampling.replace(
                        "{sec}",
                        String(networkMetrics?.elapsed_sec ?? 0)
                      )
                    : `~${formatBytes(networkMetrics.estimated_24h_bytes)}/24h`}
                </span>
              </TooltipTrigger>
              <TooltipContent side="left" className="max-w-60 text-xs">
                {t.system.controllers.network.estimateHint}
              </TooltipContent>
            </Tooltip>
          </div>
        </div>
      )}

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
