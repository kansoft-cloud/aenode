import { ArrowDown, ArrowUp, Cpu, Layers, SlidersHorizontal, Zap } from "lucide-react"
import { useNavigate } from "react-router"
import { PolarAngleAxis, RadialBar, RadialBarChart } from "recharts"
import { Card, CardContent } from "@/components/ui/card"
import { ChartContainer } from "@/components/ui/chart"
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { formatBytes, formatRate, formatUptime } from "@/shared/lib/format"
import type { AggregateControllerNetworkMetrics, KPIItem, OverviewKPIs } from "../types"

interface KpiGridProps {
  kpis: OverviewKPIs
  controllerNetwork?: AggregateControllerNetworkMetrics
}

function getRingStyle(
  key: string,
  active: number,
  total: number
): { color: string; dangerZero: boolean } {
  if (key === "controllers" || key === "devices") {
    if (total === 0) return { color: "var(--muted-foreground)", dangerZero: false }
    if (active === total) return { color: "var(--status-good)", dangerZero: false }
    if (active > 0) return { color: "var(--status-warning)", dangerZero: false }
    return { color: "var(--status-danger)", dangerZero: true }
  }
  if (key === "scenes" && active === 0 && total > 0) {
    return {
      color: "color-mix(in oklab, var(--primary) 35%, transparent)",
      dangerZero: false,
    }
  }
  return { color: "var(--primary)", dangerZero: false }
}

export function KpiGrid({ kpis, controllerNetwork }: KpiGridProps) {
  const { t } = useI18n()
  const navigate = useNavigate()

  const items: {
    key: "controllers" | "devices" | "rules" | "scenes"
    label: string
    subLabel: string
    data: KPIItem
    icon: typeof Cpu
    to: string
  }[] = [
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

  const renderFooter = (item: (typeof items)[number]) => {
    const { active, total, runs_24h: runs24h } = item.data

    if (item.key === "controllers" && controllerNetwork) {
      return (
        <Tooltip>
          <TooltipTrigger asChild>
            <div className="flex w-full items-center justify-between gap-1.5">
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
      )
    }

    if (item.key === "controllers" || item.key === "devices") {
      if (total === 0) return <span>{t.overview.kpis.none}</span>
      const offline = Math.max(0, total - active)
      if (offline > 0) {
        return (
          <span className="inline-flex items-center gap-1.5 truncate">
            <span
              className={`size-1.5 shrink-0 rounded-full ${
                active === 0 ? "bg-(--status-danger)" : "bg-(--status-warning)"
              }`}
            />
            <span className="truncate">
              {t.overview.kpis.offlineCount.replace("{{count}}", String(offline))}
            </span>
          </span>
        )
      }
      return (
        <span className="inline-flex items-center gap-1.5 truncate">
          <span className="size-1.5 shrink-0 rounded-full bg-(--status-good)" />
          <span className="truncate">{t.overview.kpis.allOnline}</span>
        </span>
      )
    }

    if (item.key === "rules") {
      const disabled = Math.max(0, total - active)
      return (
        <>
          <span className="truncate">
            {t.overview.kpis.runs24h.replace("{{count}}", String(runs24h ?? 0))}
          </span>
          {total === 0 ? (
            <span className="shrink-0">{t.overview.kpis.none}</span>
          ) : disabled > 0 ? (
            <span className="shrink-0">
              {t.overview.kpis.disabledCount.replace("{{count}}", String(disabled))}
            </span>
          ) : null}
        </>
      )
    }

    return (
      <>
        <span className="truncate">
          {t.overview.kpis.runs24h.replace("{{count}}", String(runs24h ?? 0))}
        </span>
        <span className="shrink-0">
          {total === 0
            ? t.overview.kpis.none
            : active > 0
              ? t.overview.kpis.running
              : t.overview.kpis.ready}
        </span>
      </>
    )
  }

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
          const chartPercent = isSceneIdle && item.data.total > 0 ? 100 : ratio
          const primaryValue = isSceneIdle ? item.data.total : item.data.active
          const ring = getRingStyle(item.key, item.data.active, item.data.total)

          return (
            <Card
              key={item.key}
              size="sm"
              className="cursor-pointer transition-colors hover:border-primary/30 hover:bg-muted/40 active:scale-[0.99]"
              onClick={() => navigate(item.to)}
            >
              <CardContent className="flex h-full flex-col justify-between gap-2.5">
                <div className="flex items-center justify-between gap-2">
                  <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                    <div className="flex min-w-0 items-center gap-1.5">
                      <Icon className="size-3.5 shrink-0 text-primary" />
                      <span className="truncate text-xs font-medium text-muted-foreground">
                        {item.label}
                      </span>
                    </div>
                    <div className="flex min-w-0 items-baseline gap-1.5">
                      <span className="shrink-0 text-2xl leading-none font-bold tabular-nums">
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
                  </div>

                  <div className="relative size-14 shrink-0">
                    <ChartContainer
                      config={{ value: { label: item.label, color: ring.color } }}
                      className="aspect-square size-14"
                      initialDimension={{ width: 56, height: 56 }}
                    >
                      <RadialBarChart
                        data={[{ value: chartPercent, fill: ring.color }]}
                        startAngle={90}
                        endAngle={-270}
                        innerRadius={20}
                        outerRadius={27}
                      >
                        <PolarAngleAxis type="number" domain={[0, 100]} tick={false} />
                        <RadialBar
                          dataKey="value"
                          background
                          cornerRadius={6}
                          isAnimationActive={false}
                        />
                      </RadialBarChart>
                    </ChartContainer>
                    <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
                      {isSceneIdle && item.data.total > 0 ? (
                        <Layers className="size-3.5 text-primary/70" />
                      ) : (
                        <span
                          className={`text-[11px] font-semibold tabular-nums ${
                            ring.dangerZero
                              ? "text-(--status-danger)"
                              : item.data.total === 0
                                ? "text-muted-foreground"
                                : "text-foreground"
                          }`}
                        >
                          {Math.round(ratio)}%
                        </span>
                      )}
                    </div>
                  </div>
                </div>

                <div className="flex min-h-5 items-center justify-between gap-1.5 border-t border-border/60 pt-2 text-[11px] text-muted-foreground tabular-nums">
                  {renderFooter(item)}
                </div>
              </CardContent>
            </Card>
          )
        })}
      </section>
    </TooltipProvider>
  )
}
