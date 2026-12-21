import {
  AlertCircle,
  Clock,
  Pause,
  Play,
  SkipForward,
  Square,
  Timer,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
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
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import {
  formatActionSummary,
  formatCountdownSec,
  formatRelativeTime,
  formatStepError,
  getSceneDisplayStatus,
} from "../lib/scene-status"
import type { SceneItem, SceneRunState, SceneStepState } from "../types"

function StepCountBadges({ steps }: { steps: SceneStepState[] }) {
  const { t } = useI18n()
  const okCount = steps.filter((s) => s.status === "success").length
  const failCount = steps.filter((s) => s.status === "failed").length
  const stoppedCount = steps.filter((s) => s.status === "stopped").length
  const pendingCount = steps.filter((s) => s.status === "pending").length

  const allItems: { key: string; tone: StatusTone; label: string; count: number }[] = [
    {
      key: "success",
      tone: "success",
      count: okCount,
      label: `${okCount} ${t.automations.scenes.stepStatus.success.toLowerCase()}`,
    },
    {
      key: "failed",
      tone: "danger",
      count: failCount,
      label: `${failCount} ${t.automations.scenes.stepStatus.failed.toLowerCase()}`,
    },
    {
      key: "stopped",
      tone: "warning",
      count: stoppedCount,
      label: `${stoppedCount} ${t.automations.scenes.stepStatus.stopped.toLowerCase()}`,
    },
    {
      key: "pending",
      tone: "neutral",
      count: pendingCount,
      label: `${pendingCount} ${t.automations.scenes.stepStatus.pending.toLowerCase()}`,
    },
  ]
  const items = allItems.filter((item) => item.count > 0)

  if (items.length === 0) return null

  return (
    <div className="flex flex-wrap items-center gap-1.5">
      {items.map((item) => (
        <StatusBadge key={item.key} tone={item.tone} label={item.label} />
      ))}
    </div>
  )
}

interface SceneRunBannerProps {
  scene: SceneItem
  lastRun: SceneRunState | null | undefined
  canRun: boolean
  isDirty: boolean
  onTrigger: () => void
  onPause: () => void
  onResume: () => void
  onSkipStep: () => void
  onStop: () => void
}

export function SceneRunBanner({
  scene,
  lastRun,
  canRun,
  isDirty,
  onTrigger,
  onPause,
  onResume,
  onSkipStep,
  onStop,
}: SceneRunBannerProps) {
  const { t } = useI18n()
  const isActive = scene.is_running || scene.is_paused
  const totalSteps = scene.actions.length
  const activeIdx = Math.min(Math.max(0, scene.current_step), Math.max(0, totalSteps - 1))
  const activeAction = totalSteps > 0 ? scene.actions[activeIdx] : undefined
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

  return (
    <Card
      size="sm"
      className={cn("shrink-0", scene.is_running && !scene.is_paused && "border-emerald-700/60 dark:border-emerald-400/55")}
    >
      <CardContent className="flex flex-col gap-3 py-1">
        <div className="flex items-center justify-between gap-2">
          <StatusBadge
            tone={displayStatus.tone}
            label={badgeLabel}
            pulse={displayStatus.pulse}
          />
          {!isActive && relTime && (
            <span
              title={exactTime}
              className="inline-flex items-center gap-1 text-[11px] text-muted-foreground"
            >
              <Clock className="size-3" />
              <span>{relTime}</span>
            </span>
          )}
        </div>

        {isActive && totalSteps > 0 && (
          <div className="flex flex-col gap-2">
            <div className="flex min-w-0 items-center justify-between gap-2">
              <p className="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
                {activeAction ? formatActionSummary(activeAction, t) : ""}
              </p>
              {typeof scene.remaining_sec === "number" && scene.remaining_sec > 0 && (
                <Badge variant="outline" className="shrink-0 gap-1 bg-background tabular-nums">
                  <Timer />
                  <span>{formatCountdownSec(scene.remaining_sec)}</span>
                </Badge>
              )}
            </div>
            <div
              className={cn(
                "h-1.5 w-full overflow-hidden rounded-full",
                scene.is_paused ? "bg-amber-500/20" : "bg-emerald-600/25 dark:bg-emerald-500/25"
              )}
            >
              <div
                className={cn(
                  "h-full rounded-full transition-all",
                  scene.is_paused ? "bg-amber-500" : "bg-emerald-700 dark:bg-emerald-500"
                )}
                style={{ width: `${progressPct}%` }}
              />
            </div>
          </div>
        )}

        {(isActive || lastRun) && steps.length > 0 && <StepCountBadges steps={steps} />}

        {!isActive && lastRun?.status === "error" && (firstFailedStep || lastRun.error) && (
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

        {isActive ? (
          <TooltipProvider>
            <div className="flex items-center gap-1.5">
              {scene.is_running && !scene.is_paused && !isChecking && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  className="min-w-0 flex-1"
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
        ) : (
          <div className="flex flex-col items-start gap-1">
            <Button
              type="button"
              size="sm"
              disabled={!canRun}
              onClick={onTrigger}
            >
              <Play data-icon="inline-start" />
              <span>{t.automations.scenes.trigger}</span>
            </Button>
            {isDirty && (
              <p className="text-center text-[11px] text-muted-foreground">
                {t.automations.scenes.saveBeforeRun}
              </p>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  )
}
