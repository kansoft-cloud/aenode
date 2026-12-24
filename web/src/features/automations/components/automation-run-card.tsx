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
  const completed = liveState?.completed_steps ?? 0
  const progressPct =
    isRunning && totalSteps > 0
      ? Math.min(100, Math.round(((completed + 1) / totalSteps) * 100))
      : 0
  const canRun = isEnabled && !isRunning
  const hasCountdown =
    isRunning &&
    typeof liveState?.remaining_sec === "number" &&
    liveState.remaining_sec > 0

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
      totalSteps > 0
        ? `${t.automations.scenes.running} · ${Math.min(completed + 1, totalSteps)}/${totalSteps}`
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
      <CardContent className="flex flex-col gap-3">
        {isRunning ? (
          <>
            <div className="flex items-center justify-between gap-2">
              <StatusBadge tone={tone} label={label} pulse={pulse} />
            </div>

            <div className="flex flex-col gap-1.5 rounded-lg bg-primary/8 px-2.5 py-2">
              <div className="flex min-h-5 items-center">
                {hasCountdown && typeof liveState?.remaining_sec === "number" && (
                  <span className="inline-flex items-center gap-1.5 text-xs font-medium text-foreground tabular-nums">
                    <Timer className="size-3.5 shrink-0" />
                    <span>
                      {t.automations.rules.actionTypes.delay}{" "}
                      {formatCountdownSec(liveState.remaining_sec)}
                    </span>
                  </span>
                )}
              </div>
              <div className="h-1.5 w-full overflow-hidden rounded-full bg-primary/15">
                <div
                  className="h-full rounded-full bg-primary transition-all"
                  style={{ width: `${progressPct}%` }}
                />
              </div>
            </div>

            <Button
              type="button"
              size="sm"
              variant="destructive"
              className="w-full"
              onClick={onStop}
            >
              <Square data-icon="inline-start" />
              <span>{t.automations.workflows.stop}</span>
            </Button>
          </>
        ) : (
          <div className="flex items-center justify-between gap-2">
            <StatusBadge tone={tone} label={label} pulse={pulse} />
            <Button
              type="button"
              size="sm"
              variant="secondary"
              disabled={!canRun}
              onClick={onTrigger}
            >
              <Play data-icon="inline-start" />
              <span>{t.automations.rules.trigger}</span>
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
