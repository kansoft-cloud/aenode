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
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
  CardFooter,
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
  countTextSize,
  formatActionSummary,
  formatCountdownSec,
  formatRelativeTime,
  getSceneDisplayStatus,
} from "../lib/scene-status"
import type { ActionItem, SceneItem } from "../types"
import { SingleLineBadges } from "./single-line-badges"

function ActionIcon({ type, className }: { type: ActionItem["type"]; className?: string }) {
  const cls = cn("size-3 shrink-0", className)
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
  const progressPct =
    isActive && totalSteps > 0
      ? Math.min(100, Math.round(((activeStepIdx + 1) / totalSteps) * 100))
      : 0

  const stepErrors = scene.last_run?.steps?.filter((s) => s.status === "failed") ?? []
  const finishedAt = scene.last_run?.finished_at
  const relTime = !isActive ? formatRelativeTime(finishedAt, t) : ""
  const exactTime = finishedAt ? new Date(finishedAt).toLocaleString() : undefined

  return (
    <Card
      size="sm"
      onClick={!reorderMode && onEdit ? () => onEdit(scene) : undefined}
      className={cn(
        "justify-between transition-colors",
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : "cursor-pointer hover:bg-muted/30",
        scene.is_running && !scene.is_paused && "border-emerald-700/60 dark:border-emerald-400/55",
        isDragging && "opacity-40",
        className
      )}
    >
      <CardHeader>
        <CardTitle className="truncate">{scene.name}</CardTitle>
        <CardAction>
          {reorderMode ? (
            <GripVertical className="size-4 text-muted-foreground" />
          ) : (
            <StatusBadge
              tone={displayStatus.tone}
              label={displayStatus.label}
              pulse={displayStatus.pulse}
            />
          )}
        </CardAction>
      </CardHeader>

      <CardContent>
        {isActive && totalSteps > 0 ? (
          <div
            className={cn(
              "flex h-16 items-center gap-3 rounded-lg px-3 py-2.5",
              scene.is_paused ? "bg-amber-500/8" : "bg-emerald-600/16 dark:bg-emerald-500/14"
            )}
          >
            {activeAction && (
              <div
                className={cn(
                  "relative flex size-11 shrink-0 items-center justify-center rounded-lg",
                  scene.is_paused
                    ? "bg-amber-500/15 text-amber-600 dark:text-amber-400"
                    : "bg-emerald-600/20 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300"
                )}
              >
                {scene.is_running && !scene.is_paused && (
                  <span aria-hidden className="step-icon-ring" />
                )}
                <ActionIcon type={activeAction.type} className="relative z-10 size-5" />
              </div>
            )}

            <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <span className="min-w-0 flex-1 truncate text-xs font-medium">
                  {activeAction ? formatActionSummary(activeAction, t) : ""}
                </span>

                <div className="flex shrink-0 items-center gap-1.5">
                  {stepErrors.length > 0 && (
                    <Badge variant="destructive">
                      {stepErrors.length} {t.automations.scenes.stepStatus.failed}
                    </Badge>
                  )}
                  {typeof scene.remaining_sec === "number" && scene.remaining_sec > 0 && (
                    <Badge variant="outline" className="gap-1 bg-background tabular-nums">
                      <Timer />
                      <span>{formatCountdownSec(scene.remaining_sec)}</span>
                    </Badge>
                  )}
                  <span
                    className={cn(
                      "text-xs font-semibold tabular-nums",
                      scene.is_paused ? "text-amber-600 dark:text-amber-400" : "text-emerald-700 dark:text-emerald-300"
                    )}
                  >
                    {activeStepIdx + 1}/{totalSteps}
                  </span>
                </div>
              </div>

              <div
                className={cn(
                  "mb-0.5 h-1.5 w-full overflow-hidden rounded-full",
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
          </div>
        ) : (
          <div className="flex h-16 items-center gap-3 rounded-lg bg-emerald-600/10 px-3 py-2.5 dark:bg-emerald-500/8">
            <div
              className={cn(
                "flex size-11 shrink-0 items-center justify-center rounded-lg bg-emerald-600/15 font-bold text-emerald-700 tabular-nums dark:bg-emerald-500/15 dark:text-emerald-400",
                countTextSize(totalSteps)
              )}
            >
              {totalSteps}
            </div>

            <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <span className="truncate text-xs font-medium text-foreground">
                  {t.automations.rules.actions}
                </span>
                {relTime && (
                  <span
                    title={exactTime}
                    className="inline-flex shrink-0 items-center gap-1 text-xs text-muted-foreground"
                  >
                    <Clock className="size-3" />
                    <span>{relTime}</span>
                  </span>
                )}
              </div>
              <SingleLineBadges
                items={scene.actions.map((a) => ({
                  icon: <ActionIcon type={a.type} className="text-emerald-700 dark:text-emerald-300" />,
                  label: formatActionSummary(a, t),
                }))}
              />
            </div>
          </div>
        )}
      </CardContent>

      {!reorderMode && (onTrigger || onPause || onResume || onStop || onSkipStep || onDelete) && (
        <CardFooter className="justify-between" onClick={stop}>
          <div className="flex items-center gap-1.5">
            {!scene.is_running && !scene.is_paused && onTrigger && (
              <Button type="button" size="sm" onClick={() => onTrigger(scene)}>
                <Play data-icon="inline-start" />
                <span>{t.automations.scenes.trigger}</span>
              </Button>
            )}
            {scene.is_running && !scene.is_paused && !isChecking && onPause && (
              <Button
                type="button"
                size="sm"
                variant="outline"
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
              variant="destructive"
              aria-label={t.common.delete}
              onClick={() => onDelete(scene)}
            >
              <Trash2 />
            </Button>
          )}
        </CardFooter>
      )}
    </Card>
  )
}
