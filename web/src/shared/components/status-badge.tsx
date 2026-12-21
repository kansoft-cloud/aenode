import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

export type StatusTone = "success" | "warning" | "danger" | "info" | "neutral"

const TONE_DOT: Record<StatusTone, string> = {
  success: "bg-emerald-700 dark:bg-emerald-500",
  warning: "bg-amber-500",
  danger: "bg-destructive",
  info: "bg-sky-700 dark:bg-sky-500",
  neutral: "bg-muted-foreground/60",
}

const TONE_STYLE: Record<StatusTone, string> = {
  success:
    "border-transparent bg-emerald-600/20 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300",
  warning:
    "border-transparent bg-amber-500/12 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400",
  danger: "",
  info: "border-transparent bg-sky-600/22 text-sky-800 dark:bg-sky-500/22 dark:text-sky-300",
  neutral: "text-muted-foreground",
}

interface StatusBadgeProps {
  tone: StatusTone
  label: string
  pulse?: boolean
  className?: string
}

export function StatusBadge({
  tone,
  label,
  pulse = false,
  className,
}: StatusBadgeProps) {
  const variant =
    tone === "danger"
      ? "destructive"
      : tone === "neutral"
        ? "outline"
        : "secondary"

  return (
    <Badge variant={variant} className={cn("gap-1.5", TONE_STYLE[tone], className)}>
      <span
        className={cn(
          "size-1.5 shrink-0 rounded-full",
          TONE_DOT[tone],
          pulse && "animate-pulse"
        )}
      />
      <span>{label}</span>
    </Badge>
  )
}
