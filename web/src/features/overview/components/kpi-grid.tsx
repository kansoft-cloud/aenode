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
        return (
          <Card
            key={item.key}
            size="sm"
            className="cursor-pointer transition-colors hover:bg-muted/50 active:scale-[0.99]"
            onClick={() => navigate(item.to)}
          >
            <CardContent className="flex flex-col justify-between gap-3">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-muted-foreground">
                  {item.label}
                </span>
                <div className="flex size-8 items-center justify-center rounded-lg bg-emerald-500/15 text-emerald-600 dark:text-emerald-400">
                  <Icon className="size-4" />
                </div>
              </div>
              <div className="flex items-baseline gap-1.5">
                <span className="text-2xl font-bold tabular-nums">
                  {item.data.active}
                </span>
                <span className="text-xs text-muted-foreground tabular-nums">
                  / {item.data.total} {item.subLabel}
                </span>
              </div>
            </CardContent>
          </Card>
        )
      })}
    </section>
  )
}
