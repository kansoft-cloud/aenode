import * as React from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import type { OverviewChartPoint } from "../types"

interface Chart24hProps {
  points: OverviewChartPoint[]
}

export function Chart24h({ points }: Chart24hProps) {
  const { t } = useI18n()
  const [activeIndex, setActiveIndex] = React.useState<number | null>(null)

  const maxValue = React.useMemo(() => {
    let max = 1
    for (const p of points) {
      if (p.rule_runs > max) max = p.rule_runs
      if (p.io_events > max) max = p.io_events
    }
    return max
  }, [points])

  const activePoint =
    activeIndex !== null && points[activeIndex] ? points[activeIndex] : null

  return (
    <Card>
      <CardHeader className="flex-row flex-wrap items-center justify-between gap-2">
        <CardTitle>{t.overview.chart.title}</CardTitle>
        <div className="flex items-center gap-4 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-primary" />
            {t.overview.chart.ruleRuns}
          </span>
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-muted-foreground/45" />
            {t.overview.chart.ioEvents}
          </span>
        </div>
      </CardHeader>
      <CardContent>

      {points.length === 0 ? (
        <div className="flex h-44 items-center justify-center text-sm text-muted-foreground">
          {t.overview.chart.empty}
        </div>
      ) : (
        <>
          <div className="mb-2 h-5 text-xs text-muted-foreground tabular-nums">
            {activePoint ? (
              <span>
                <strong className="text-foreground">{activePoint.hour}</strong>{" "}
                · {t.overview.chart.ruleRuns}:{" "}
                <strong className="text-foreground">
                  {activePoint.rule_runs}
                </strong>{" "}
                · {t.overview.chart.ioEvents}:{" "}
                <strong className="text-foreground">
                  {activePoint.io_events}
                </strong>
              </span>
            ) : (
              <span>&nbsp;</span>
            )}
          </div>

          <div
            className="flex h-40 items-end gap-1"
            onMouseLeave={() => setActiveIndex(null)}
          >
            {points.map((pt, idx) => {
              const ruleH = Math.max(
                pt.rule_runs > 0 ? 4 : 0,
                (pt.rule_runs / maxValue) * 100
              )
              const ioH = Math.max(
                pt.io_events > 0 ? 4 : 0,
                (pt.io_events / maxValue) * 100
              )
              const isSelected = activeIndex === idx
              const showLabel = idx % 4 === 0 || idx === points.length - 1

              return (
                <button
                  key={pt.hour}
                  type="button"
                  onMouseEnter={() => setActiveIndex(idx)}
                  onFocus={() => setActiveIndex(idx)}
                  onClick={() => setActiveIndex(isSelected ? null : idx)}
                  aria-label={`${pt.hour}: ${pt.rule_runs}, ${pt.io_events}`}
                  className={`group flex h-full flex-1 flex-col items-center justify-end rounded-t-sm px-px focus-visible:outline-none ${
                    isSelected ? "bg-muted/60" : ""
                  }`}
                >
                  <div className="flex h-full w-full items-end justify-center gap-0.5">
                    <div
                      className="w-1/2 rounded-t-sm bg-primary transition-all"
                      style={{ height: `${ruleH}%` }}
                    />
                    <div
                      className="w-1/2 rounded-t-sm bg-muted-foreground/40 transition-all"
                      style={{ height: `${ioH}%` }}
                    />
                  </div>
                  <span className="mt-1.5 h-3 text-[10px] leading-none text-muted-foreground tabular-nums">
                    {showLabel ? pt.hour.slice(0, 2) : ""}
                  </span>
                </button>
              )
            })}
          </div>
        </>
      )}
      </CardContent>
    </Card>
  )
}
