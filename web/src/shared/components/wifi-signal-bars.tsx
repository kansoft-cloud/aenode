import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { cn } from "@/lib/utils"

function getWifiSignalLevel(rssi: number | null | undefined): 0 | 1 | 2 | 3 {
  if (rssi == null || Number.isNaN(rssi) || rssi === 0) return 0
  if (rssi >= -65) return 3
  if (rssi >= -80) return 2
  return 1
}

export function WifiSignalBars({
  rssi,
  online,
}: {
  rssi: number | null | undefined
  online: boolean
}) {
  const level = online ? getWifiSignalLevel(rssi) : 0
  const activeColor =
    level === 3
      ? "bg-emerald-600 dark:bg-emerald-500"
      : level === 2
        ? "bg-amber-500"
        : level === 1
          ? "bg-red-500"
          : "bg-muted-foreground/25"

  const heights = ["h-1.5", "h-2.5", "h-3.5"]
  const title = online && rssi != null && rssi !== 0 ? `${rssi} dBm` : "--"

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <div
          className="flex items-end gap-0.5 py-0.5"
          aria-label={`Wi-Fi ${title}`}
        >
          {heights.map((hClass, idx) => (
            <span
              key={hClass}
              className={cn(
                "w-1 rounded-sm transition-colors",
                hClass,
                idx < level ? activeColor : "bg-muted-foreground/25"
              )}
            />
          ))}
        </div>
      </TooltipTrigger>
      <TooltipContent side="top">{title}</TooltipContent>
    </Tooltip>
  )
}
