import { ArrowDown, ArrowUp, Cpu, Layers, SlidersHorizontal, Zap } from "lucide-react"
import { useNavigate } from "react-router"
import { Card, CardContent } from "@/components/ui/card"
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { formatBytes, formatRate, formatUptime } from "@/shared/lib/format"
import type { AggregateControllerNetworkMetrics, OverviewKPIs } from "../types"

interface KpiGridProps {
  kpis: OverviewKPIs
  controllerNetwork?: AggregateControllerNetworkMetrics
}

export function KpiGrid({ kpis, controllerNetwork }: KpiGridProps) {
  const { t } = useI18n()
  const navigate = useNavigate()

  const items = [
    {
      key: "controllers",
      label: t.overview.kpis.controllers,
      subLabel: t.overview.kpis.online,
      data: kpis.controllers,
      icon: Cpu,
      to: "/controllers",
    },
    {
      key: "devices",
      label: t.overview.kpis.devices,
      subLabel: t.overview.kpis.online,
      data: kpis.devices,
      icon: SlidersHorizontal,
      to: "/operations",
    },
    {
      key: "rules",
      label: t.overview.kpis.rules,
      subLabel: t.overview.kpis.active,
      data: kpis.rules,
      icon: Zap,
      to: "/automations",
    },
    {
      key: "scenes",
      label: t.overview.kpis.scenes,
      subLabel: t.overview.kpis.running,
      data: kpis.scenes,
      icon: Layers,
      to: "/scenes",
    },
  ]

  return (
    <TooltipProvider delayDuration={150}>
      <section className="grid grid-cols-2 gap-3 lg:grid-cols-4 lg:gap-4">
      {items.map((item) => {
        const Icon = item.icon
        const isSceneIdle = item.key === "scenes" && item.data.active === 0
        const isSceneRunning = item.key === "scenes" && item.data.active > 0
        const ratio =
          !isSceneIdle && item.data.total > 0
            ? Math.min(100, Math.max(0, (item.data.active / item.data.total) * 100))
            : 0
        const primaryValue = isSceneIdle ? item.data.total : item.data.active

        return (
          <Card
            key={item.key}
            size="sm"
            className="cursor-pointer transition-colors hover:border-primary/30 hover:bg-muted/40 active:scale-[0.99]"
            onClick={() => navigate(item.to)}
          >
            <CardContent className="flex flex-col justify-between gap-3">
              <div className="flex items-center justify-between gap-2">
                <span className="truncate text-xs font-medium text-muted-foreground">
                  {item.label}
                </span>
                <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Icon className="size-4" />
                </div>
              </div>
              <div className="flex flex-col gap-2">
                <div className="flex min-w-0 items-baseline gap-1.5">
                  <span className="shrink-0 text-2xl font-bold tabular-nums">
                    {primaryValue}
                  </span>
                  {isSceneIdle ? (
                    <span className="truncate whitespace-nowrap text-xs text-muted-foreground">
                      {item.data.total === 0
                        ? t.overview.kpis.emptyScenes
                        : t.overview.kpis.ready}
                    </span>
                  ) : (
                    <span className="inline-flex min-w-0 items-center gap-1 whitespace-nowrap text-xs text-muted-foreground tabular-nums">
                      <span className="shrink-0">/ {item.data.total}</span>
                      {isSceneRunning && (
                        <span className="size-1.5 shrink-0 animate-pulse rounded-full bg-primary" />
                      )}
                      <span className="truncate">{item.subLabel}</span>
                    </span>
                  )}
                </div>
                <div className="h-1 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full rounded-full bg-primary transition-all duration-300"
                    style={{ width: `${ratio}%` }}
                  />
                </div>
                {item.key === "controllers" && controllerNetwork && (
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <div className="flex items-center justify-between gap-1.5 pt-0.5 text-[11px] text-muted-foreground tabular-nums">
                        <span className="flex min-w-0 items-center gap-1 truncate font-mono">
                          <span className="inline-flex items-center gap-0.5">
                            <ArrowDown className="size-2.5 text-(--net-down)" strokeWidth={2.5} />
                            {formatRate(controllerNetwork.inbound_bytes_per_sec)}
                          </span>
                          <span>·</span>
                          <span className="inline-flex items-center gap-0.5">
                            <ArrowUp className="size-2.5 text-(--net-up)" strokeWidth={2.5} />
                            {formatRate(controllerNetwork.outbound_bytes_per_sec)}
                          </span>
                        </span>
                        <span className="shrink-0 font-mono font-medium text-foreground">
                          {controllerNetwork.warming_up || controllerNetwork.tracked_controllers === 0
                            ? formatBytes(controllerNetwork.total_bytes)
                            : `~${formatBytes(controllerNetwork.estimated_24h_bytes)}/24h`}
                        </span>
                      </div>
                    </TooltipTrigger>
                    <TooltipContent side="bottom" className="text-xs">
                      <div className="flex flex-col gap-0.5">
                        <span>
                          {t.overview.kpis.networkTotal}:{" "}
                          <strong className="font-mono">
                            {formatBytes(controllerNetwork.total_bytes)}
                          </strong>{" "}
                          ({formatUptime(controllerNetwork.elapsed_sec)})
                        </span>
                        {controllerNetwork.warming_up && controllerNetwork.tracked_controllers > 0 && (
                          <span className="text-muted-foreground">
                            {t.overview.kpis.networkSampling}
                          </span>
                        )}
                      </div>
                    </TooltipContent>
                  </Tooltip>
                )}
              </div>
            </CardContent>
          </Card>
        )
      })}
      </section>
    </TooltipProvider>
  )
}
