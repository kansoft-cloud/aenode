import * as React from "react"
import { ChevronDown, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"

export type ConfigSectionTone = "primary" | "sky" | "amber" | "violet"

const TONE_ICON_CLASS: Record<ConfigSectionTone, string> = {
  primary: "bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400",
  sky: "bg-sky-600/22 text-sky-800 dark:bg-sky-500/22 dark:text-sky-300",
  amber: "bg-amber-500/12 text-amber-600 dark:text-amber-400",
  violet: "bg-violet-500/12 text-violet-600 dark:text-violet-400",
}

interface ConfigSectionCardProps {
  icon: React.ReactNode
  tone: ConfigSectionTone
  title: string
  countLabel?: string
  headerRight?: React.ReactNode
  onRemove?: () => void
  removeLabel?: string
  defaultOpen?: boolean
  open?: boolean
  onOpenChange?: (open: boolean) => void
  collapsible?: boolean
  children?: React.ReactNode
}

export function ConfigSectionCard({
  icon,
  tone,
  title,
  countLabel,
  headerRight,
  onRemove,
  removeLabel,
  defaultOpen = true,
  open: openProp,
  onOpenChange,
  collapsible = true,
  children,
}: ConfigSectionCardProps) {
  const [internalOpen, setInternalOpen] = React.useState(defaultOpen)
  const isOpen = openProp ?? internalOpen
  const canToggle = collapsible && Boolean(children)
  const toggleOpen = () => {
    if (!canToggle) return
    const next = !isOpen
    setInternalOpen(next)
    onOpenChange?.(next)
  }

  return (
    <div className="rounded-xl border bg-card">
      <div
        role={canToggle ? "button" : undefined}
        tabIndex={canToggle ? 0 : undefined}
        onClick={toggleOpen}
        onKeyDown={(e) => {
          if (canToggle && (e.key === "Enter" || e.key === " ")) {
            e.preventDefault()
            toggleOpen()
          }
        }}
        className={cn(
          "flex flex-wrap items-center justify-between gap-2 px-3 py-2.5",
          canToggle && "cursor-pointer select-none"
        )}
      >
        <div className="flex min-w-0 items-center gap-2">
          <span
            className={cn(
              "flex size-7 shrink-0 items-center justify-center rounded-lg",
              TONE_ICON_CLASS[tone]
            )}
          >
            {icon}
          </span>
          <span className="truncate text-sm font-semibold">{title}</span>
          {countLabel && (
            <span className="rounded-full bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground tabular-nums">
              {countLabel}
            </span>
          )}
          {canToggle && (
            <ChevronDown
              className={cn(
                "size-4 shrink-0 text-muted-foreground transition-transform",
                !isOpen && "-rotate-90"
              )}
            />
          )}
        </div>

        {(headerRight || onRemove) && (
          <div
            className="flex flex-wrap items-center gap-2"
            onClick={(e) => e.stopPropagation()}
          >
            {headerRight}
            {onRemove && (
              <Button
                type="button"
                size="icon-sm"
                variant="destructive"
                aria-label={removeLabel}
                title={removeLabel}
                onClick={onRemove}
              >
                <Trash2 />
              </Button>
            )}
          </div>
        )}
      </div>

      {isOpen && children && <div className="border-t p-3">{children}</div>}
    </div>
  )
}

const TILE_BOUND: Record<ConfigSectionTone, string> = {
  primary: "border-primary/45 bg-primary/10 hover:border-primary/65 hover:bg-primary/16 dark:border-emerald-500/45 dark:bg-emerald-500/12 dark:hover:border-emerald-400/60 dark:hover:bg-emerald-500/18",
  sky: "border-sky-700/45 bg-sky-600/12 hover:border-sky-700/65 hover:bg-sky-600/18 dark:border-sky-400/40 dark:bg-sky-500/12 dark:hover:border-sky-400/60 dark:hover:bg-sky-500/18",
  amber: "border-amber-500/25 bg-amber-500/[0.03] hover:border-amber-500/50 hover:bg-amber-500/[0.06]",
  violet: "border-violet-500/25 bg-violet-500/[0.03] hover:border-violet-500/50 hover:bg-violet-500/[0.06]",
}

const TILE_AUTO: Record<ConfigSectionTone, string> = {
  primary: "border-border bg-card hover:border-primary/45 hover:bg-muted/40 dark:hover:border-emerald-500/45",
  sky: "border-border bg-card hover:border-sky-700/55 hover:bg-muted/40 dark:hover:border-sky-400/50",
  amber: "border-border bg-card hover:border-amber-500/40 hover:bg-muted/40",
  violet: "border-border bg-card hover:border-violet-500/40 hover:bg-muted/40",
}

const TILE_BADGE: Record<ConfigSectionTone, string> = {
  primary: "bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400",
  sky: "bg-sky-600/22 text-sky-800 dark:bg-sky-500/22 dark:text-sky-300",
  amber: "bg-amber-500/12 text-amber-600 dark:text-amber-400",
  violet: "bg-violet-500/12 text-violet-600 dark:text-violet-400",
}

const TILE_DOT: Record<ConfigSectionTone, string> = {
  primary: "bg-primary dark:bg-emerald-400",
  sky: "bg-sky-700 dark:bg-sky-500",
  amber: "bg-amber-500",
  violet: "bg-violet-500",
}

export function ChannelTile({
  index,
  badge,
  metaText,
  tone,
  isBound = true,
  isAuto = false,
  showBindingStatus = true,
  autoLabel,
  label,
  muted = false,
  deleteLabel,
  onEdit,
  onDelete,
}: {
  index?: number
  badge?: string
  metaText?: string
  tone: ConfigSectionTone
  isBound?: boolean
  isAuto?: boolean
  showBindingStatus?: boolean
  autoLabel?: string
  label: string
  muted?: boolean
  deleteLabel?: string
  onEdit: () => void
  onDelete?: () => void
}) {
  const badgeLabel = badge ?? `#${(index ?? 0) + 1}`
  return (
    <div
      role="button"
      tabIndex={0}
      onClick={onEdit}
      onKeyDown={(e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault()
          onEdit()
        }
      }}
      className={cn(
        "group flex cursor-pointer flex-col rounded-lg border p-2.5 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
        isBound && TILE_BOUND[tone],
        !isBound && isAuto && TILE_AUTO[tone],
        !isBound &&
          !isAuto &&
          "border-dashed border-border/80 bg-muted/20 hover:border-border hover:bg-muted/40"
      )}
    >
      <div className="flex items-center justify-between gap-1.5">
        <span
          className={cn(
            "truncate rounded-md px-1.5 py-0.5 text-[11px] font-semibold tabular-nums",
            TILE_BADGE[tone]
          )}
        >
          {badgeLabel}
        </span>
        {metaText ? (
          <span className="shrink-0 text-[11px] font-medium text-muted-foreground tabular-nums">
            {metaText}
          </span>
        ) : !showBindingStatus ? null : isBound ? (
          <span className={cn("size-2 shrink-0 rounded-full", TILE_DOT[tone])} />
        ) : isAuto && autoLabel ? (
          <span className="whitespace-nowrap rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
            {autoLabel}
          </span>
        ) : (
          <span className="size-2 shrink-0 rounded-full bg-muted-foreground/30" />
        )}
      </div>
      <div className="mt-1.5 flex items-center justify-between gap-1.5">
        <span
          className={cn(
            "min-w-0 truncate text-sm font-medium",
            muted && "font-normal text-muted-foreground/70"
          )}
        >
          {label}
        </span>
        {onDelete && (
          <Button
            type="button"
            size="icon-sm"
            variant="destructive"
            aria-label={deleteLabel}
            onClick={(e) => {
              e.stopPropagation()
              onDelete()
            }}
            className="shrink-0"
          >
            <Trash2 />
          </Button>
        )}
      </div>
    </div>
  )
}

interface FloatInputProps
  extends Omit<React.ComponentProps<typeof Input>, "value" | "defaultValue" | "onChange" | "type"> {
  value: number | undefined
  defaultValue?: number
  onValueChange: (next: number | undefined) => void
}

export function FloatInput({
  value,
  defaultValue,
  onValueChange,
  onFocus,
  onBlur,
  ...props
}: FloatInputProps) {
  const displayVal = value ?? defaultValue
  const externalText = displayVal !== undefined ? String(displayVal) : ""
  const [draft, setDraft] = React.useState(externalText)
  const [focused, setFocused] = React.useState(false)

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const raw = e.target.value.replace(",", ".")
    if (raw !== "" && !/^-?\d*\.?\d*$/.test(raw)) return
    setDraft(raw)
    if (raw === "" || raw === "-" || raw === "." || raw === "-.") return
    const num = Number(raw)
    if (Number.isFinite(num)) onValueChange(num)
  }

  const handleBlur = (e: React.FocusEvent<HTMLInputElement>) => {
    setFocused(false)
    const trimmed = draft.trim()
    if (trimmed === "" || trimmed === "-" || trimmed === "." || trimmed === "-.") {
      onValueChange(undefined)
    } else {
      const num = Number(trimmed)
      if (Number.isFinite(num)) onValueChange(num)
    }
    onBlur?.(e)
  }

  return (
    <Input
      {...props}
      type="text"
      inputMode="decimal"
      value={focused ? draft : externalText}
      onFocus={(e) => {
        setDraft(externalText)
        setFocused(true)
        onFocus?.(e)
      }}
      onChange={handleChange}
      onBlur={handleBlur}
    />
  )
}
