import {
  AlertCircle,
  Clock,
  Pause,
  Play,
  RotateCcw,
  SkipForward,
  Square,
  Timer,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { StatusBadge } from "@/shared/components/status-badge"
import {
  formatCountdownSec,
  formatRelativeTime,
  formatStepError,
  getSceneDisplayStatus,
} from "../lib/scene-status"
import type { SceneItem, SceneRunState } from "../types"

interface SceneRunBannerProps {
  scene: SceneItem
  lastRun: SceneRunState | null | undefined
  canRun: boolean
  resetting?: boolean
  className?: string
  onTrigger: () => void
  onReset?: () => void
  onPause: () => void
  onResume: () => void
  onSkipStep: () => void
  onStop: () => void
}

export function SceneRunBanner({
  scene,
  lastRun,
  canRun,
  resetting = false,
  className,
  onTrigger,
  onReset,
  onPause,
  onResume,
  onSkipStep,
  onStop,
}: SceneRunBannerProps) {
  const { t } = useI18n()
  const isActive = scene.is_running || scene.is_paused
  const totalSteps = scene.actions.length
  const activeIdx = Math.min(Math.max(0, scene.current_step), Math.max(0, totalSteps - 1))
  const progressPct =
    totalSteps > 0 ? Math.min(100, Math.round(((activeIdx + 1) / totalSteps) * 100)) : 0

  const displayStatus = getSceneDisplayStatus(scene, t)
  const isChecking = displayStatus.status === "checking_controllers"
  const badgeLabel = isChecking
    ? displayStatus.label
    : isActive
      ? `${scene.is_paused ? t.automations.scenes.paused : t.automations.scenes.running} · ${activeIdx + 1}/${totalSteps}`
      : displayStatus.label

  const relTime = !isActive ? formatRelativeTime(lastRun?.finished_at, t) : ""
  const exactTime = lastRun?.finished_at ? new Date(lastRun.finished_at).toLocaleString() : undefined
  const steps = lastRun?.steps ?? []
  const firstFailedStep = steps.find((s) => s.status === "failed")
  const hasCountdown =
    isActive && typeof scene.remaining_sec === "number" && scene.remaining_sec > 0

  return (
    <Card
      size="sm"
      className={cn(
        "shrink-0",
        scene.is_running && !scene.is_paused && "ring-2 ring-primary/70",
        scene.is_paused && "ring-2 ring-amber-500/60",
        className
      )}
    >
      <CardContent className="flex flex-col gap-3">
        {isActive ? (
          <>
            <div className="flex items-center justify-between gap-2">
              <StatusBadge
                tone={displayStatus.tone}
                label={badgeLabel}
                pulse={displayStatus.pulse}
              />
            </div>

            <div
              className={cn(
                "flex flex-col gap-1.5 rounded-lg px-2.5 py-2",
                scene.is_paused ? "bg-amber-500/8" : "bg-primary/8"
              )}
            >
              <div className="flex min-h-5 items-center">
                {hasCountdown && typeof scene.remaining_sec === "number" && (
                  <span className="inline-flex items-center gap-1.5 text-xs font-medium text-foreground tabular-nums">
                    <Timer className="size-3.5 shrink-0" />
                    <span>
                      {t.automations.rules.actionTypes.delay}{" "}
                      {formatCountdownSec(scene.remaining_sec)}
                    </span>
                  </span>
                )}
              </div>
              <div
                className={cn(
                  "h-1.5 w-full overflow-hidden rounded-full",
                  scene.is_paused ? "bg-amber-500/20" : "bg-primary/15"
                )}
              >
                <div
                  className={cn(
                    "h-full rounded-full transition-all",
                    scene.is_paused ? "bg-amber-500" : "bg-primary"
                  )}
                  style={{ width: `${progressPct}%` }}
                />
              </div>
            </div>

            <TooltipProvider>
              <div className="flex items-center gap-1.5">
                {scene.is_running && !scene.is_paused && !isChecking && (
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    className="min-w-0 flex-1 border-amber-500/40 bg-amber-500/12 text-amber-700 hover:bg-amber-500/20 dark:text-amber-400"
                    onClick={onPause}
                  >
                    <Pause data-icon="inline-start" />
                    <span className="truncate">{t.automations.scenes.pause}</span>
                  </Button>
                )}
                {scene.is_paused && (
                  <Button type="button" size="sm" className="min-w-0 flex-1" onClick={onResume}>
                    <Play data-icon="inline-start" />
                    <span className="truncate">{t.automations.scenes.resume}</span>
                  </Button>
                )}
                <Button
                  type="button"
                  size="sm"
                  variant="destructive"
                  className="min-w-0 flex-1"
                  onClick={onStop}
                >
                  <Square data-icon="inline-start" />
                  <span className="truncate">{t.automations.scenes.stop}</span>
                </Button>
                {!isChecking && (
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button
                        type="button"
                        size="icon-sm"
                        variant="outline"
                        className="shrink-0"
                        aria-label={t.automations.scenes.nextStep}
                        onClick={onSkipStep}
                      >
                        <SkipForward />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>{t.automations.scenes.nextStep}</TooltipContent>
                  </Tooltip>
                )}
              </div>
            </TooltipProvider>
          </>
        ) : (
          <>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex min-w-0 flex-wrap items-center gap-2">
                <StatusBadge
                  tone={displayStatus.tone}
                  label={badgeLabel}
                  pulse={displayStatus.pulse}
                />
                {relTime && (
                  <span
                    title={exactTime}
                    className="inline-flex items-center gap-1 text-xs text-muted-foreground"
                  >
                    <Clock className="size-3" />
                    <span>{relTime}</span>
                  </span>
                )}
              </div>

              <div className="flex shrink-0 items-center gap-2">
                {lastRun && onReset && (
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    disabled={resetting}
                    onClick={onReset}
                  >
                    <RotateCcw data-icon="inline-start" />
                    <span>{t.automations.scenes.reset}</span>
                  </Button>
                )}
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  disabled={!canRun}
                  onClick={onTrigger}
                >
                  <Play data-icon="inline-start" />
                  <span>{t.automations.scenes.trigger}</span>
                </Button>
              </div>
            </div>

            {lastRun?.status === "error" && (firstFailedStep || lastRun.error) && (
              <div className="flex items-start gap-1.5 rounded-md border border-destructive/30 bg-destructive/10 px-2.5 py-1.5 text-xs text-destructive">
                <AlertCircle className="mt-0.5 size-3.5 shrink-0" />
                <span className="line-clamp-2">
                  {firstFailedStep
                    ? t.automations.scenes.stepErrorAt
                        .replace("{{step}}", String(firstFailedStep.step + 1))
                        .replace("{{reason}}", formatStepError(firstFailedStep, t).title)
                    : t.automations.scenes.startupTimeoutError}
                </span>
              </div>
            )}
          </>
        )}
      </CardContent>
    </Card>
  )
}
