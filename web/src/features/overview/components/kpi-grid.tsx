import { Cpu, Layers, SlidersHorizontal, Zap } from "lucide-react"
import { useNavigate } from "react-router"
import { Card, CardContent } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import type { OverviewKPIs } from "../types"

interface KpiGridProps {
  kpis: OverviewKPIs
}

export function KpiGrid({ kpis }: KpiGridProps) {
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
              </div>
            </CardContent>
          </Card>
        )
      })}
    </section>
  )
}
