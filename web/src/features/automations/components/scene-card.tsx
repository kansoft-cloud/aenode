import * as React from "react"
import {
  Clock,
  Cpu,
  GripVertical,
  Layers,
  Pause,
  Play,
  SkipForward,
  Square,
  Timer,
  Trash2,
  Zap,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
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
  formatActionSummary,
  formatCountdownSec,
  formatRelativeTime,
  getSceneDisplayStatus,
} from "../lib/scene-status"
import type { ActionItem, SceneItem } from "../types"

function ActionIcon({ type, className }: { type: ActionItem["type"]; className?: string }) {
  const cls = cn("size-4 shrink-0", className)
  if (type === "delay") return <Timer className={cls} />
  if (type === "run_scene") return <Layers className={cls} />
  if (type === "device_control") return <Cpu className={cls} />
  return <Zap className={cls} />
}

interface SceneCardProps {
  scene: SceneItem
  reorderMode?: boolean
  isDragging?: boolean
  className?: string
  onEdit?: (scene: SceneItem) => void
  onTrigger?: (scene: SceneItem) => void
  onPause?: (scene: SceneItem) => void
  onResume?: (scene: SceneItem) => void
  onSkipStep?: (scene: SceneItem) => void
  onStop?: (scene: SceneItem) => void
  onDelete?: (scene: SceneItem) => void
}

export function SceneCard({
  scene,
  reorderMode = false,
  isDragging = false,
  className,
  onEdit,
  onTrigger,
  onPause,
  onResume,
  onSkipStep,
  onStop,
  onDelete,
}: SceneCardProps) {
  const { t } = useI18n()
  const stop = (e: React.SyntheticEvent) => e.stopPropagation()

  const displayStatus = getSceneDisplayStatus(scene, t)
  const isChecking = displayStatus.status === "checking_controllers"
  const isActive = scene.is_running || scene.is_paused
  const totalSteps = scene.actions.length
  const activeStepIdx = Math.min(Math.max(0, scene.current_step), Math.max(0, totalSteps - 1))
  const activeAction = totalSteps > 0 ? scene.actions[activeStepIdx] : undefined
  const showActiveProgress = isActive && !isChecking && !reorderMode && totalSteps > 0
  const hasCountdown =
    showActiveProgress && typeof scene.remaining_sec === "number" && scene.remaining_sec > 0
  const activeStepSummary = activeAction ? formatActionSummary(activeAction, t) : ""
  const badgeLabel =
    isActive && !isChecking && totalSteps > 0
      ? `${displayStatus.label} · ${activeStepIdx + 1}/${totalSteps}`
      : displayStatus.label

  const stepErrors = scene.last_run?.steps?.filter((s) => s.status === "failed") ?? []
  const finishedAt = scene.last_run?.finished_at
  const relTime = !isActive ? formatRelativeTime(finishedAt, t) : ""
  const exactTime = finishedAt ? new Date(finishedAt).toLocaleString() : undefined
  const isError = scene.last_run?.status === "error"
  const showStatusBadge = isActive || isChecking || isError

  const firstAction = scene.actions[0]
  const rawActionSummary = firstAction ? formatActionSummary(firstAction, t) : ""
  const actionSummary =
    rawActionSummary && rawActionSummary !== "-"
      ? totalSteps > 1
        ? `${rawActionSummary} (+${totalSteps - 1})`
        : rawActionSummary
      : ""
  const stepsSummary = `${totalSteps} ${t.automations.scenes.step.toLowerCase()}`
  const subtitleText = [actionSummary, stepsSummary].filter(Boolean).join(" · ")

  return (
    <Card
      size="sm"
      onClick={!reorderMode && onEdit ? () => onEdit(scene) : undefined}
      className={cn(
        "justify-between transition-colors",
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : "cursor-pointer hover:bg-muted/30",
        scene.is_running && !scene.is_paused && "ring-2 ring-primary/70",
        scene.is_paused && "ring-2 ring-amber-500/60",
        isDragging && "opacity-40",
        className
      )}
    >
      <CardHeader className="items-center">
        <div className="flex min-w-0 items-center gap-3">
          <div
            className={cn(
              "relative flex size-10 shrink-0 items-center justify-center rounded-lg transition-colors",
              scene.is_running && !scene.is_paused
                ? "bg-primary/15 text-primary"
                : scene.is_paused
                  ? "bg-amber-500/15 text-amber-600 dark:text-amber-400"
                  : isError
                    ? "bg-(--status-danger)/15 text-(--status-danger)"
                    : "bg-primary/12 text-primary"
            )}
          >
            {scene.is_running && !scene.is_paused && (
              <span aria-hidden className="step-icon-ring" />
            )}
            {showActiveProgress && activeAction ? (
              <ActionIcon type={activeAction.type} className="relative z-10 size-4" />
            ) : (
              <Layers className="relative z-10 size-4" />
            )}
          </div>

          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <CardTitle className="truncate">{scene.name}</CardTitle>
            <div className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
              {showActiveProgress ? (
                <>
                  {activeAction?.type === "delay" &&
                  hasCountdown &&
                  typeof scene.remaining_sec === "number" ? (
                    <span
                      title={activeStepSummary}
                      className="inline-flex min-w-0 items-center gap-1 font-medium text-foreground/80 tabular-nums"
                    >
                      <Timer className="size-3 shrink-0" />
                      <span className="truncate">
                        {t.automations.rules.actionTypes.delay}{" "}
                        {formatCountdownSec(scene.remaining_sec)}
                      </span>
                    </span>
                  ) : (
                    <>
                      <span
                        title={activeStepSummary}
                        className="min-w-0 truncate font-medium text-foreground/80"
                      >
                        {activeStepSummary}
                      </span>
                      {hasCountdown && typeof scene.remaining_sec === "number" && (
                        <span className="inline-flex shrink-0 items-center gap-1 font-medium text-foreground/80 tabular-nums">
                          <Timer className="size-3 shrink-0" />
                          <span>{formatCountdownSec(scene.remaining_sec)}</span>
                        </span>
                      )}
                    </>
                  )}
                  {stepErrors.length > 0 && (
                    <span className="shrink-0 font-medium text-destructive tabular-nums">
                      · {stepErrors.length} {t.automations.scenes.stepStatus.failed}
                    </span>
                  )}
                </>
              ) : (
                <>
                  <span className="truncate" title={subtitleText}>
                    {subtitleText}
                  </span>
                  {!isActive && relTime && (
                    <span
                      title={exactTime}
                      className="inline-flex shrink-0 items-center gap-1"
                    >
                      <Clock className="size-3" />
                      <span>{relTime}</span>
                    </span>
                  )}
                </>
              )}
            </div>
          </div>
        </div>

        {(reorderMode || showStatusBadge) && (
          <CardAction className="self-center">
            {reorderMode ? (
              <GripVertical className="size-4 text-muted-foreground" />
            ) : (
              <StatusBadge
                tone={displayStatus.tone}
                label={badgeLabel}
                pulse={displayStatus.pulse}
                className={isActive && !isChecking ? "tabular-nums" : undefined}
              />
            )}
          </CardAction>
        )}
      </CardHeader>

      {!reorderMode && (onTrigger || onPause || onResume || onStop || onSkipStep || onDelete) && (
        <CardContent
          className="flex items-center justify-between gap-2"
          onClick={stop}
        >
          <div className="flex items-center gap-1.5">
            {!scene.is_running && !scene.is_paused && onTrigger && (
              <Button type="button" size="sm" variant="secondary" onClick={() => onTrigger(scene)}>
                <Play data-icon="inline-start" />
                <span>{t.automations.scenes.trigger}</span>
              </Button>
            )}
            {scene.is_running && !scene.is_paused && !isChecking && onPause && (
              <Button
                type="button"
                size="sm"
                variant="outline"
                className="border-amber-500/40 bg-amber-500/12 text-amber-700 hover:bg-amber-500/20 dark:text-amber-400"
                onClick={() => onPause(scene)}
              >
                <Pause data-icon="inline-start" />
                <span>{t.automations.scenes.pause}</span>
              </Button>
            )}
            {scene.is_paused && onResume && (
              <Button type="button" size="sm" onClick={() => onResume(scene)}>
                <Play data-icon="inline-start" />
                <span>{t.automations.scenes.resume}</span>
              </Button>
            )}
            {isActive && onStop && (
              <Button
                type="button"
                size="sm"
                variant="destructive"
                onClick={() => onStop(scene)}
              >
                <Square data-icon="inline-start" />
                <span>{t.automations.scenes.stop}</span>
              </Button>
            )}
            {isActive && !isChecking && onSkipStep && (
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      type="button"
                      size="icon-sm"
                      variant="outline"
                      aria-label={t.automations.scenes.nextStep}
                      onClick={() => onSkipStep(scene)}
                    >
                      <SkipForward />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{t.automations.scenes.nextStep}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
            )}
          </div>

          {onDelete && (
            <Button
              type="button"
              size="icon-sm"
              variant="ghost"
              className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
              aria-label={t.common.delete}
              onClick={() => onDelete(scene)}
            >
              <Trash2 />
            </Button>
          )}
        </CardContent>
      )}
    </Card>
  )
}
