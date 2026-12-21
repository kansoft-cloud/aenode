import * as React from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import type { OverviewChartPoint } from "../types"

interface Chart24hProps {
  points: OverviewChartPoint[]
}

interface SvgPoint {
  x: number
  y: number
}

const VIEW_W = 640
const VIEW_H = 220
const PAD_LEFT = 36
const PAD_RIGHT = 12
const PAD_TOP = 14
const PAD_BOTTOM = 26
const PLOT_W = VIEW_W - PAD_LEFT - PAD_RIGHT
const PLOT_H = VIEW_H - PAD_TOP - PAD_BOTTOM
const BASELINE_Y = PAD_TOP + PLOT_H

function computeNiceMax(rawMax: number): number {
  if (rawMax <= 4) return 4
  const roughStep = rawMax / 4
  const mag = 10 ** Math.floor(Math.log10(roughStep))
  const norm = roughStep / mag
  const niceFactor = norm <= 1 ? 1 : norm <= 2 ? 2 : norm <= 5 ? 5 : 10
  return niceFactor * mag * 4
}

// Fritsch-Carlson monotone cubic spline so zero-runs never overshoot below baseline.
function buildMonotonePath(pts: SvgPoint[]): string {
  const n = pts.length
  if (n === 0) return ""
  if (n === 1) return `M ${pts[0].x.toFixed(2)},${pts[0].y.toFixed(2)}`

  const d: number[] = []
  for (let i = 0; i < n - 1; i++) {
    const dx = pts[i + 1].x - pts[i].x
    d.push(dx === 0 ? 0 : (pts[i + 1].y - pts[i].y) / dx)
  }

  const m: number[] = new Array<number>(n).fill(0)
  m[0] = d[0]
  m[n - 1] = d[n - 2]
  for (let i = 1; i < n - 1; i++) {
    if (d[i - 1] === 0 || d[i] === 0 || d[i - 1] > 0 !== d[i] > 0) {
      m[i] = 0
    } else {
      m[i] = (d[i - 1] + d[i]) / 2
    }
  }

  for (let i = 0; i < n - 1; i++) {
    if (d[i] === 0) {
      m[i] = 0
      m[i + 1] = 0
    } else {
      const a = m[i] / d[i]
      const b = m[i + 1] / d[i]
      const sq = a * a + b * b
      if (sq > 9) {
        const scale = 3 / Math.sqrt(sq)
        m[i] = scale * a * d[i]
        m[i + 1] = scale * b * d[i]
      }
    }
  }

  let path = `M ${pts[0].x.toFixed(2)},${pts[0].y.toFixed(2)}`
  for (let i = 0; i < n - 1; i++) {
    const dx = (pts[i + 1].x - pts[i].x) / 3
    const cp1x = pts[i].x + dx
    const cp1y = Math.min(BASELINE_Y, pts[i].y + m[i] * dx)
    const cp2x = pts[i + 1].x - dx
    const cp2y = Math.min(BASELINE_Y, pts[i + 1].y - m[i + 1] * dx)
    path += ` C ${cp1x.toFixed(2)},${cp1y.toFixed(2)} ${cp2x.toFixed(2)},${cp2y.toFixed(2)} ${pts[i + 1].x.toFixed(2)},${pts[i + 1].y.toFixed(2)}`
  }
  return path
}

function buildAreaPath(linePath: string, pts: SvgPoint[]): string {
  if (!linePath || pts.length === 0) return ""
  const first = pts[0]
  const last = pts[pts.length - 1]
  return `${linePath} L ${last.x.toFixed(2)},${BASELINE_Y.toFixed(2)} L ${first.x.toFixed(2)},${BASELINE_Y.toFixed(2)} Z`
}

export function Chart24h({ points }: Chart24hProps) {
  const { t } = useI18n()
  const [activeIndex, setActiveIndex] = React.useState<number | null>(null)
  const gradId = React.useId().replace(/:/g, "")
  const ruleGradId = `rule-grad-${gradId}`
  const ioGradId = `io-grad-${gradId}`

  const { totalRuleRuns, totalIoEvents, niceMax } = React.useMemo(() => {
    let maxVal = 0
    let ruleSum = 0
    let ioSum = 0
    for (const p of points) {
      ruleSum += p.rule_runs
      ioSum += p.io_events
      if (p.rule_runs > maxVal) maxVal = p.rule_runs
      if (p.io_events > maxVal) maxVal = p.io_events
    }
    return {
      totalRuleRuns: ruleSum,
      totalIoEvents: ioSum,
      niceMax: computeNiceMax(maxVal),
    }
  }, [points])

  const yTicks = React.useMemo(() => {
    const step = niceMax / 4
    return [0, step, step * 2, step * 3, niceMax]
  }, [niceMax])

  const { rulePts, ioPts, ruleLine, ruleArea, ioLine, ioArea } =
    React.useMemo(() => {
      if (points.length === 0) {
        return {
          rulePts: [] as SvgPoint[],
          ioPts: [] as SvgPoint[],
          ruleLine: "",
          ruleArea: "",
          ioLine: "",
          ioArea: "",
        }
      }
      const stepX = points.length > 1 ? PLOT_W / (points.length - 1) : 0
      const rPts: SvgPoint[] = points.map((pt, i) => ({
        x: PAD_LEFT + (points.length > 1 ? i * stepX : PLOT_W / 2),
        y: BASELINE_Y - (pt.rule_runs / niceMax) * PLOT_H,
      }))
      const iPts: SvgPoint[] = points.map((pt, i) => ({
        x: PAD_LEFT + (points.length > 1 ? i * stepX : PLOT_W / 2),
        y: BASELINE_Y - (pt.io_events / niceMax) * PLOT_H,
      }))
      const rLine = buildMonotonePath(rPts)
      const iLine = buildMonotonePath(iPts)
      return {
        rulePts: rPts,
        ioPts: iPts,
        ruleLine: rLine,
        ruleArea: buildAreaPath(rLine, rPts),
        ioLine: iLine,
        ioArea: buildAreaPath(iLine, iPts),
      }
    }, [points, niceMax])

  const activePoint =
    activeIndex !== null && points[activeIndex] ? points[activeIndex] : null
  const activeRulePt =
    activeIndex !== null && rulePts[activeIndex] ? rulePts[activeIndex] : null
  const activeIoPt =
    activeIndex !== null && ioPts[activeIndex] ? ioPts[activeIndex] : null

  const tooltipAlignClass =
    activeIndex === null
      ? "-translate-x-1/2"
      : activeIndex < 3
        ? "translate-x-0"
        : activeIndex > points.length - 4
          ? "-translate-x-full"
          : "-translate-x-1/2"

  const bandWidth = points.length > 1 ? PLOT_W / (points.length - 1) : PLOT_W

  return (
    <Card className="flex h-full flex-col">
      <CardHeader className="flex-row flex-wrap items-center justify-between gap-2">
        <CardTitle>{t.overview.chart.title}</CardTitle>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-full bg-primary dark:bg-emerald-400" />
            <span>{t.overview.chart.ruleRuns}</span>
            <span className="font-semibold text-foreground tabular-nums">
              · {totalRuleRuns}
            </span>
          </span>
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-full bg-sky-600 dark:bg-sky-400" />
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
          <div
            className="relative w-full select-none"
            onMouseLeave={() => setActiveIndex(null)}
          >
            {activePoint && activeRulePt && (
              <div
                className={`pointer-events-none absolute top-1 z-10 min-w-36 rounded-lg border bg-popover/95 px-2.5 py-2 text-xs text-popover-foreground shadow-md backdrop-blur-sm ${tooltipAlignClass}`}
                style={{ left: `${(activeRulePt.x / VIEW_W) * 100}%` }}
              >
                <p className="mb-1 font-semibold tabular-nums">
                  {activePoint.hour}
                </p>
                <div className="space-y-0.5 tabular-nums">
                  <div className="flex items-center justify-between gap-3">
                    <span className="flex items-center gap-1.5 text-muted-foreground">
                      <span className="size-2 rounded-full bg-primary dark:bg-emerald-400" />
                      {t.overview.chart.ruleRuns}
                    </span>
                    <span className="font-semibold text-foreground">
                      {activePoint.rule_runs}
                    </span>
                  </div>
                  <div className="flex items-center justify-between gap-3">
                    <span className="flex items-center gap-1.5 text-muted-foreground">
                      <span className="size-2 rounded-full bg-sky-600 dark:bg-sky-400" />
                      {t.overview.chart.ioEvents}
                    </span>
                    <span className="font-semibold text-foreground">
                      {activePoint.io_events}
                    </span>
                  </div>
                </div>
              </div>
            )}

            <svg
              viewBox={`0 0 ${VIEW_W} ${VIEW_H}`}
              className="h-52 w-full overflow-visible sm:h-56"
              role="img"
              aria-label={t.overview.chart.title}
            >
              <defs>
                <linearGradient id={ruleGradId} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="var(--primary)" stopOpacity="0.28" />
                  <stop offset="100%" stopColor="var(--primary)" stopOpacity="0.01" />
                </linearGradient>
                <linearGradient id={ioGradId} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="#0ea5e9" stopOpacity="0.22" />
                  <stop offset="100%" stopColor="#0ea5e9" stopOpacity="0.01" />
                </linearGradient>
              </defs>

              {/* Horizontal dashed gridlines + Y-axis labels */}
              {yTicks.map((tick) => {
                const y = BASELINE_Y - (tick / niceMax) * PLOT_H
                return (
                  <g key={tick}>
                    <line
                      x1={PAD_LEFT}
                      y1={y}
                      x2={VIEW_W - PAD_RIGHT}
                      y2={y}
                      className="stroke-border/70"
                      strokeWidth="1"
                      strokeDasharray={tick === 0 ? undefined : "3 3"}
                    />
                    <text
                      x={PAD_LEFT - 8}
                      y={y + 3.5}
                      textAnchor="end"
                      className="fill-muted-foreground text-[10px] tabular-nums"
                    >
                      {tick}
                    </text>
                  </g>
                )
              })}

              {/* IO Events area & line */}
              <path d={ioArea} fill={`url(#${ioGradId})`} />
              <path
                d={ioLine}
                fill="none"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="stroke-sky-600 dark:stroke-sky-400"
              />

              {/* Rule Runs area & line */}
              <path d={ruleArea} fill={`url(#${ruleGradId})`} />
              <path
                d={ruleLine}
                fill="none"
                strokeWidth="2.25"
                strokeLinecap="round"
                strokeLinejoin="round"
                className="stroke-primary"
              />

              {/* Crosshair + Active Dots */}
              {activeRulePt && activeIoPt && (
                <g className="pointer-events-none">
                  <line
                    x1={activeRulePt.x}
                    y1={PAD_TOP}
                    x2={activeRulePt.x}
                    y2={BASELINE_Y}
                    className="stroke-muted-foreground/60"
                    strokeWidth="1"
                    strokeDasharray="3 3"
                  />
                  <circle
                    cx={activeIoPt.x}
                    cy={activeIoPt.y}
                    r="4"
                    className="fill-sky-600 stroke-card dark:fill-sky-400"
                    strokeWidth="2"
                  />
                  <circle
                    cx={activeRulePt.x}
                    cy={activeRulePt.y}
                    r="4.5"
                    className="fill-primary stroke-card"
                    strokeWidth="2"
                  />
                </g>
              )}

              {/* X-axis hour labels */}
              {points.map((pt, idx) => {
                const showLabel = idx % 4 === 0 || idx === points.length - 1
                if (!showLabel) return null
                const x = rulePts[idx]?.x ?? PAD_LEFT
                return (
                  <text
                    key={pt.hour}
                    x={x}
                    y={VIEW_H - 6}
                    textAnchor={
                      idx === 0
                        ? "start"
                        : idx === points.length - 1
                          ? "end"
                          : "middle"
                    }
                    className="fill-muted-foreground text-[10px] tabular-nums"
                  >
                    {pt.hour.slice(0, 2)}
                  </text>
                )
              })}

              {/* Interactive vertical hit bands */}
              {points.map((pt, idx) => {
                const cx = rulePts[idx]?.x ?? PAD_LEFT
                const xStart = Math.max(PAD_LEFT, cx - bandWidth / 2)
                const xEnd = Math.min(VIEW_W - PAD_RIGHT, cx + bandWidth / 2)
                return (
                  <rect
                    key={`hit-${pt.hour}`}
                    x={xStart}
                    y={PAD_TOP}
                    width={Math.max(1, xEnd - xStart)}
                    height={PLOT_H}
                    fill="transparent"
                    className="cursor-crosshair"
                    onMouseEnter={() => setActiveIndex(idx)}
                    onClick={() =>
                      setActiveIndex((prev) => (prev === idx ? null : idx))
                    }
                  />
                )
              })}
            </svg>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
