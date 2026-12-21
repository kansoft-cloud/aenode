import * as React from "react"
import { Clock, GripVertical } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Switch } from "@/components/ui/switch"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { MetricTile } from "@/shared/components/metric-tile"
import { StatusDot } from "@/shared/components/status-dot"
import { WifiSignalBars } from "@/shared/components/wifi-signal-bars"
import { useLiveTelemetry } from "@/shared/lib/realtime-store"
import type {
  ControllerItem,
  ControllerOrderItem,
  ControllerTelemetryMetrics,
  ControllerTelemetryState,
} from "../types"

function toFiniteNumber(val: unknown): number | null {
  return typeof val === "number" && Number.isFinite(val) ? val : null
}

export function parseTelemetryPayload(payload: unknown): {
  controllerId: string
  state: ControllerTelemetryState
} | null {
  if (!payload || typeof payload !== "object") return null
  const p = payload as Record<string, unknown>
  const controllerId = typeof p.controller_id === "string" ? p.controller_id : ""
  if (!controllerId) return null

  const rawMetrics = p.metrics as Record<string, unknown> | undefined
  const m = (rawMetrics?.m && typeof rawMetrics.m === "object"
    ? rawMetrics.m
    : rawMetrics) as ControllerTelemetryMetrics | undefined
  if (!m) return null

  const cpu = toFiniteNumber(m.cpu)
  const ru = toFiniteNumber(m.ru)
  const rt = toFiniteNumber(m.rt)
  const rs = toFiniteNumber(m.rs)
  const tp = toFiniteNumber(m.tp)
  const up = toFiniteNumber(m.up)
  const ramPercent = ru != null && rt != null && rt > 0 ? (ru / rt) * 100 : null

  return {
    controllerId,
    state: {
      cpu,
      ramPercent,
      ramUsedKb: ru,
      ramTotalKb: rt,
      rssi: rs,
      temp: tp,
      uptimeSec: up,
      lastSeenAt: typeof p.last_seen_at === "string" ? p.last_seen_at : null,
      receivedAtMs: Date.now(),
    },
  }
}

interface ControllerCardProps {
  controller: ControllerItem | ControllerOrderItem
  telemetry?: ControllerTelemetryState | null
  nowMs?: number
  reorderMode?: boolean
  isDragging?: boolean
  toggling?: boolean
  className?: string
  onSelect?: (controller: ControllerItem) => void
  onToggle?: (controller: ControllerItem, enabled: boolean) => void
}

function pad2(n: number): string {
  return String(n).padStart(2, "0")
}

export function formatControllerUptime(totalSeconds: number): string {
  const safe = Math.max(0, Math.floor(totalSeconds))
  const days = Math.floor(safe / 86400)
  const hours = Math.floor((safe % 86400) / 3600)
  const mins = Math.floor((safe % 3600) / 60)
  const secs = safe % 60

  if (days > 0) {
    return `${days}:${pad2(hours)}:${pad2(mins)}:${pad2(secs)}`
  }
  if (hours > 0) {
    return `${pad2(hours)}:${pad2(mins)}:${pad2(secs)}`
  }
  return `${pad2(mins)}:${pad2(secs)}`
}

export function ControllerCard({
  controller,
  telemetry: telemetryProp,
  nowMs,
  reorderMode = false,
  isDragging = false,
  toggling = false,
  className,
  onSelect,
  onToggle,
}: ControllerCardProps) {
  const { t } = useI18n()
  const isOnline = controller.is_online
  const storeTelemetry = useLiveTelemetry<ControllerTelemetryState>(controller.id)
  const telemetry = telemetryProp ?? storeTelemetry

  const liveUptimeSec = React.useMemo(() => {
    if (!isOnline || telemetry?.uptimeSec == null) return null
    const elapsed =
      nowMs != null ? Math.max(0, Math.floor((nowMs - telemetry.receivedAtMs) / 1000)) : 0
    return telemetry.uptimeSec + elapsed
  }, [isOnline, telemetry?.uptimeSec, telemetry?.receivedAtMs, nowMs])

  return (
    <TooltipProvider delayDuration={150}>
      <Card
        size="sm"
        onClick={
          !reorderMode && onSelect
            ? () => onSelect(controller as ControllerItem)
            : undefined
        }
        className={cn(
          "justify-between transition-colors",
          reorderMode
            ? "cursor-grab select-none active:cursor-grabbing"
            : "cursor-pointer hover:bg-muted/30",
          !controller.is_enabled && "opacity-65",
          isDragging && "opacity-40",
          className
        )}
      >
        <CardHeader className="gap-1">
          <div className="flex min-w-0 items-center gap-1.5">
            <CardTitle className="truncate">{controller.name}</CardTitle>
            {controller.simulation_mode && (
              <Badge variant="secondary" className="shrink-0 text-[10px]">
                {t.system.controllers.simulationBadge}
              </Badge>
            )}
          </div>
          <CardDescription className="truncate">
            {controller.zone?.name ?? t.system.pairing.noZone}
            {controller.type?.name ? ` · ${controller.type.name}` : ""}
          </CardDescription>
          <CardAction onClick={(e) => e.stopPropagation()}>
            {reorderMode ? (
              <GripVertical className="size-4 text-muted-foreground" />
            ) : (
              <Switch
                checked={controller.is_enabled}
                disabled={toggling || !onToggle}
                aria-label={controller.name}
                onCheckedChange={(checked) => onToggle?.(controller as ControllerItem, checked)}
              />
            )}
          </CardAction>
        </CardHeader>

        {!reorderMode && (
          <>
            <CardContent className={cn("pt-0", !isOnline && "opacity-65")}>
              <div className="grid grid-cols-2 gap-2">
                <MetricTile
                  label="CPU"
                  valueText={telemetry?.cpu != null ? `${telemetry.cpu.toFixed(2)}%` : "--"}
                  percent={telemetry?.cpu ?? null}
                  online={isOnline}
                />
                <MetricTile
                  label="RAM"
                  valueText={
                    telemetry?.ramPercent != null ? `${telemetry.ramPercent.toFixed(2)}%` : "--"
                  }
                  percent={telemetry?.ramPercent ?? null}
                  online={isOnline}
                />
              </div>
            </CardContent>

            <CardFooter className={cn("justify-between py-2.5", !isOnline && "opacity-65")}>
              <Tooltip>
                <TooltipTrigger asChild>
                  <span
                    className="inline-flex items-center gap-1.5 text-xs text-muted-foreground"
                    aria-label={t.system.controllers.uptime}
                  >
                    <Clock className="size-3.5 shrink-0" />
                    <span className="font-mono tabular-nums text-foreground">
                      {liveUptimeSec != null ? formatControllerUptime(liveUptimeSec) : "--:--"}
                    </span>
                  </span>
                </TooltipTrigger>
                <TooltipContent side="top">{t.system.controllers.uptime}</TooltipContent>
              </Tooltip>
              <div
                className="flex items-center gap-2.5"
                onClick={(e) => e.stopPropagation()}
              >
                <WifiSignalBars rssi={telemetry?.rssi} online={isOnline} />
                <StatusDot
                  online={isOnline}
                  label={isOnline ? t.common.online : t.common.offline}
                />
              </div>
            </CardFooter>
          </>
        )}
      </Card>
    </TooltipProvider>
  )
}
