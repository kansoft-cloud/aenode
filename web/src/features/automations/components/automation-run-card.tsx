import { Play, Square, Timer } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import type { AutomationFlashStatus } from "../hooks/use-automation-live-states"
import { formatCountdownSec } from "../lib/scene-status"
import type { AutomationLiveState } from "../types"

interface AutomationRunCardProps {
  isEnabled: boolean
  totalSteps: number
  liveState?: AutomationLiveState | null
  flashStatus?: AutomationFlashStatus | null
  className?: string
  onTrigger: () => void
  onStop: () => void
}

export function AutomationRunCard({
  isEnabled,
  totalSteps,
  liveState,
  flashStatus,
  className,
  onTrigger,
  onStop,
}: AutomationRunCardProps) {
  const { t } = useI18n()
  const isRunning = isEnabled && liveState?.status === "running"
  const runningTotalSteps =
    liveState?.total_steps && liveState.total_steps > 0 ? liveState.total_steps : totalSteps
  const completed = liveState?.completed_steps ?? 0
  const canRun = isEnabled && !isRunning
  const remainingSec = liveState?.remaining_sec
  const hasCountdown =
    isRunning && typeof remainingSec === "number" && remainingSec > 0

  let tone: StatusTone = "neutral"
  let label = t.automations.scenes.idle
  let pulse = false

  if (!isEnabled) {
    tone = "neutral"
    label = t.common.disabled
  } else if (isRunning) {
    tone = "success"
    pulse = true
    label =
      runningTotalSteps > 0
        ? `${t.automations.scenes.running} · ${Math.min(completed + 1, runningTotalSteps)}/${runningTotalSteps}`
        : t.automations.scenes.running
  } else if (flashStatus === "success") {
    tone = "success"
    label = t.automations.scenes.stepStatus.success
  } else if (flashStatus === "failed") {
    tone = "danger"
    label = t.automations.scenes.stepStatus.failed
  } else if (flashStatus === "stopped") {
    tone = "warning"
    label = t.automations.scenes.stepStatus.stopped
  }

  return (
    <Card
      size="sm"
      className={cn(
        "shrink-0",
        isRunning && "ring-2 ring-primary/70",
        flashStatus === "success" && "ring-2 ring-(--status-good)/70",
        flashStatus === "failed" && "ring-2 ring-(--status-danger)/70",
        className
      )}
    >
      <CardContent className="flex items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <StatusBadge
            tone={tone}
            label={label}
            pulse={pulse}
            className={isRunning ? "tabular-nums" : undefined}
          />
          {hasCountdown && typeof remainingSec === "number" && (
            <span className="inline-flex shrink-0 items-center gap-1 text-xs font-medium text-muted-foreground tabular-nums">
              <Timer className="size-3.5 shrink-0" />
              <span>{formatCountdownSec(remainingSec)}</span>
            </span>
          )}
        </div>
        {isRunning ? (
          <Button
            type="button"
            size="sm"
            variant="destructive"
            className="shrink-0"
            onClick={onStop}
          >
            <Square data-icon="inline-start" />
            <span>{t.automations.workflows.stop}</span>
          </Button>
        ) : (
          <Button
            type="button"
            size="sm"
            variant="secondary"
            className="shrink-0"
            disabled={!canRun}
            onClick={onTrigger}
          >
            <Play data-icon="inline-start" />
            <span>{t.automations.rules.trigger}</span>
          </Button>
        )}
      </CardContent>
    </Card>
  )
}
