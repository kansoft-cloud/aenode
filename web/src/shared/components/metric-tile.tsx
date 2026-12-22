import { cn } from "@/lib/utils"

function getProgressBarColor(percent: number): string {
  if (percent >= 90) return "bg-red-500"
  if (percent >= 70) return "bg-amber-500"
  return "bg-emerald-600 dark:bg-emerald-500"
}

export function MetricTile({
  label,
  valueText,
  percent,
  online,
}: {
  label: string
  valueText: string
  percent: number | null
  online: boolean
}) {
  const clamped =
    online && percent != null ? Math.max(0, Math.min(100, percent)) : 0
  const barColor =
    online && percent != null ? getProgressBarColor(clamped) : "bg-muted"

  return (
    <div className="flex flex-col gap-1.5 rounded-lg bg-muted/50 px-2.5 py-2">
      <div className="flex items-center justify-between gap-1 text-xs">
        <span className="text-muted-foreground">{label}</span>
        <span
          className={cn(
            "font-mono tabular-nums",
            online && percent != null
              ? "font-medium text-foreground"
              : "text-muted-foreground"
          )}
        >
          {online && percent != null ? valueText : "--"}
        </span>
      </div>
      <div className="h-1.5 w-full overflow-hidden rounded-full bg-background/80">
        <div
          className={cn("h-full rounded-full transition-all duration-300", barColor)}
          style={{ width: `${clamped}%` }}
        />
      </div>
    </div>
  )
}
