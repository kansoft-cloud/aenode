import * as React from "react"
import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

export interface SingleLineBadgeItem {
  icon: React.ReactNode
  label: string
  className?: string
}

export function SingleLineBadges({
  items,
  plusClassName,
}: {
  items: SingleLineBadgeItem[]
  plusClassName?: string
}) {
  const containerRef = React.useRef<HTMLDivElement>(null)
  const measureRef = React.useRef<HTMLDivElement>(null)
  const [visibleCount, setVisibleCount] = React.useState(items.length)
  const itemsKey = items.map((i) => i.label).join("\0")

  React.useEffect(() => {
    const container = containerRef.current
    const measure = measureRef.current
    if (!container || !measure || items.length === 0) return

    const compute = () => {
      const maxW = container.clientWidth
      if (maxW <= 0) return
      const children = Array.from(measure.children) as HTMLElement[]
      const gap = 6
      const plusReserve = 42
      let used = 0
      let count = 0

      for (let i = 0; i < children.length; i++) {
        const w = children[i].offsetWidth
        const nextUsed = count === 0 ? w : used + gap + w
        const hasMore = i < children.length - 1
        if (nextUsed + (hasMore ? gap + plusReserve : 0) <= maxW) {
          used = nextUsed
          count++
        } else {
          break
        }
      }
      setVisibleCount(Math.max(1, count))
    }

    const observer = new ResizeObserver(compute)
    observer.observe(container)
    return () => observer.disconnect()
  }, [itemsKey, items.length])

  if (items.length === 0) {
    return <span className="text-xs text-muted-foreground">-</span>
  }

  const shown = Math.min(visibleCount, items.length)
  const extra = Math.max(0, items.length - shown)

  return (
    <div ref={containerRef} className="relative w-full min-w-0">
      <div
        ref={measureRef}
        aria-hidden
        className="pointer-events-none invisible absolute top-0 left-0 flex items-center gap-1.5 whitespace-nowrap"
      >
        {items.map((item, idx) => (
          <Badge key={idx} variant="outline" className="gap-1 bg-background font-normal">
            {item.icon}
            <span>{item.label}</span>
          </Badge>
        ))}
      </div>

      <div className="flex flex-nowrap items-center gap-1.5 overflow-hidden">
        {items.slice(0, shown).map((item, idx) => (
          <Badge
            key={idx}
            variant="outline"
            title={item.label}
            className={cn(
              "min-w-0 max-w-full shrink gap-1 bg-background font-normal [&>svg]:shrink-0",
              item.className
            )}
          >
            {item.icon}
            <span className="truncate">{item.label}</span>
          </Badge>
        ))}
        {extra > 0 && (
          <Badge
            variant="outline"
            className={cn(
              "shrink-0 bg-background font-semibold tabular-nums",
              plusClassName ?? "text-emerald-600 dark:text-emerald-400"
            )}
          >
            +{extra}
          </Badge>
        )}
      </div>
    </div>
  )
}
