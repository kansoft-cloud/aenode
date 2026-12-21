import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { cn } from "@/lib/utils"

export function StatusDot({ online, label }: { online: boolean; label: string }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span
          className="relative flex size-2.5 items-center justify-center"
          aria-label={label}
        >
          {online && (
            <span className="absolute inline-flex size-full animate-ping rounded-full bg-emerald-500 opacity-75" />
          )}
          <span
            className={cn(
              "relative inline-flex size-2 rounded-full",
              online ? "bg-emerald-600 dark:bg-emerald-500" : "bg-red-500"
            )}
          />
        </span>
      </TooltipTrigger>
      <TooltipContent side="top">{label}</TooltipContent>
    </Tooltip>
  )
}
