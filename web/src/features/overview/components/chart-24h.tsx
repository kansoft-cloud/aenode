import * as React from "react"
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from "recharts"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import { useI18n } from "@/i18n"
import type { OverviewChartPoint } from "../types"

interface Chart24hProps {
  points: OverviewChartPoint[]
}

export function Chart24h({ points }: Chart24hProps) {
  const { t } = useI18n()
  const gradId = React.useId().replace(/:/g, "")
  const ruleGradId = `rule-grad-${gradId}`
  const ioGradId = `io-grad-${gradId}`

  const chartConfig = React.useMemo(
    () =>
      ({
        rule_runs: {
          label: t.overview.chart.ruleRuns,
          color: "var(--chart-auto)",
        },
        io_events: {
          label: t.overview.chart.ioEvents,
          color: "var(--chart-manual)",
        },
      }) satisfies ChartConfig,
    [t.overview.chart.ioEvents, t.overview.chart.ruleRuns]
  )

  const { totalRuleRuns, totalIoEvents } = React.useMemo(() => {
    let ruleSum = 0
    let ioSum = 0
    for (const p of points) {
      ruleSum += p.rule_runs
      ioSum += p.io_events
    }
    return {
      totalRuleRuns: ruleSum,
      totalIoEvents: ioSum,
    }
  }, [points])

  return (
    <Card className="flex h-full flex-col">
      <CardHeader className="flex-row flex-wrap items-center justify-between gap-2">
        <CardTitle>{t.overview.chart.title}</CardTitle>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-full bg-(--chart-auto)" />
            <span>{t.overview.chart.ruleRuns}</span>
            <span className="font-semibold text-foreground tabular-nums">
              · {totalRuleRuns}
            </span>
          </span>
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-full bg-(--chart-manual)" />
            <span>{t.overview.chart.ioEvents}</span>
            <span className="font-semibold text-foreground tabular-nums">
              · {totalIoEvents}
            </span>
          </span>
        </div>
      </CardHeader>

      <CardContent className="flex flex-1 flex-col justify-end">
        {points.length === 0 ? (
          <div className="flex h-52 items-center justify-center text-sm text-muted-foreground">
            {t.overview.chart.empty}
          </div>
        ) : (
          <ChartContainer config={chartConfig} className="h-52 w-full sm:h-56">
            <AreaChart
              accessibilityLayer
              data={points}
              margin={{ top: 10, right: 8, left: -16, bottom: 0 }}
            >
              <defs>
                <linearGradient id={ruleGradId} x1="0" y1="0" x2="0" y2="1">
                  <stop
                    offset="5%"
                    stopColor="var(--color-rule_runs)"
                    stopOpacity={0.35}
                  />
                  <stop
                    offset="95%"
                    stopColor="var(--color-rule_runs)"
                    stopOpacity={0.02}
                  />
                </linearGradient>
                <linearGradient id={ioGradId} x1="0" y1="0" x2="0" y2="1">
                  <stop
                    offset="5%"
                    stopColor="var(--color-io_events)"
                    stopOpacity={0.3}
                  />
                  <stop
                    offset="95%"
                    stopColor="var(--color-io_events)"
                    stopOpacity={0.02}
                  />
                </linearGradient>
              </defs>
              <CartesianGrid vertical={false} strokeDasharray="3 3" />
              <XAxis
                dataKey="hour"
                tickLine={false}
                axisLine={false}
                tickMargin={8}
                minTickGap={24}
                tickFormatter={(value: string) => value.slice(0, 2)}
              />
              <YAxis
                tickLine={false}
                axisLine={false}
                tickMargin={6}
                allowDecimals={false}
              />
              <ChartTooltip
                cursor={false}
                content={<ChartTooltipContent indicator="dot" />}
              />
              <Area
                dataKey="io_events"
                type="monotone"
                fill={`url(#${ioGradId})`}
                stroke="var(--color-io_events)"
                strokeWidth={2}
              />
              <Area
                dataKey="rule_runs"
                type="monotone"
                fill={`url(#${ruleGradId})`}
                stroke="var(--color-rule_runs)"
                strokeWidth={2.25}
              />
            </AreaChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  )
}
