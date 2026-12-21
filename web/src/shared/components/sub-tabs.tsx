import { cn } from "@/lib/utils"

export interface SubTabItem<T extends string = string> {
  key: T
  label: string
  badge?: number
}

interface SubTabsProps<T extends string = string> {
  items: SubTabItem<T>[]
  value: T
  onChange: (next: T) => void
  className?: string
}

/**
 * Horizontal scrollable pills on mobile and clean segmented/tab bar on desktop.
 */
export function SubTabs<T extends string = string>({
  items,
  value,
  onChange,
  className,
}: SubTabsProps<T>) {
  return (
    <div
      role="tablist"
      className={cn(
        "-mx-1.5 -my-1 flex items-center gap-1.5 overflow-x-auto px-1.5 py-1 [scrollbar-width:none] md:mx-0 md:my-0 md:border-b md:px-0 md:py-0 [&::-webkit-scrollbar]:hidden",
        className
      )}
    >
      {items.map((item) => {
        const active = item.key === value
        return (
          <button
            key={item.key}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(item.key)}
            className={cn(
              "inline-flex min-h-9 shrink-0 items-center gap-2 rounded-full px-3.5 py-1.5 text-sm font-medium transition-colors md:rounded-none md:border-b-2 md:px-4 md:py-2.5",
              active
                ? "bg-primary text-primary-foreground md:border-primary md:bg-transparent md:text-foreground dark:md:border-emerald-400"
                : "bg-muted/70 text-muted-foreground hover:bg-muted hover:text-foreground md:border-transparent md:bg-transparent"
            )}
          >
            <span>{item.label}</span>
            {item.badge !== undefined && item.badge > 0 && (
              <span
                className={cn(
                  "inline-flex min-w-5 items-center justify-center rounded-full px-1.5 py-0.5 text-[11px] font-semibold tabular-nums",
                  active
                    ? "bg-primary-foreground/20 text-primary-foreground md:bg-primary/20 md:text-primary dark:md:bg-emerald-500/18 dark:md:text-emerald-400"
                    : "bg-amber-500/15 text-amber-600 dark:text-amber-400"
                )}
              >
                {item.badge}
              </span>
            )}
          </button>
        )
      })}
    </div>
  )
}
