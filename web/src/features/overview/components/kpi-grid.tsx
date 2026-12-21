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
      subLabel: t.overview.kpis.active,
      data: kpis.scenes,
      icon: Layers,
      to: "/automations",
    },
  ]

  return (
    <section className="grid grid-cols-2 gap-3 lg:grid-cols-4 lg:gap-4">
      {items.map((item) => {
        const Icon = item.icon
        const ratio =
          item.data.total > 0
            ? Math.min(100, Math.max(0, (item.data.active / item.data.total) * 100))
            : 0
        return (
          <Card
            key={item.key}
            size="sm"
            className="cursor-pointer transition-colors hover:border-primary/30 hover:bg-muted/40 active:scale-[0.99]"
            onClick={() => navigate(item.to)}
          >
            <CardContent className="flex flex-col justify-between gap-3">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-muted-foreground">
                  {item.label}
                </span>
                <div className="flex size-8 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                  <Icon className="size-4" />
                </div>
              </div>
              <div className="space-y-2">
                <div className="flex items-baseline gap-1.5">
                  <span className="text-2xl font-bold tabular-nums">
                    {item.data.active}
                  </span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    / {item.data.total} {item.subLabel}
                  </span>
                </div>
                <div className="h-1 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full rounded-full bg-primary/80 transition-all duration-300 dark:bg-emerald-400"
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
