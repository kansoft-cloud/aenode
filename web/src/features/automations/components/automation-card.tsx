import * as React from "react"
import {
  Activity,
  CalendarClock,
  Cpu,
  GripVertical,
  Layers,
  Play,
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
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import {
  formatConditionSummary,
  formatCountdownSec,
  formatDurationHuman,
} from "../lib/scene-status"
import type {
  AutomationItem,
  AutomationLiveState,
  AutomationTriggerItem,
  FlowStepItem,
  FlowStepType,
  StartupErrorStatus,
} from "../types"
import type { AutomationFlashStatus } from "../hooks/use-automation-live-states"

function TriggerIcon({
  type,
  className = "size-4 shrink-0",
}: {
  type?: AutomationTriggerItem["type"]
  className?: string
}) {
  if (type === "schedule") return <CalendarClock className={className} />
  if (type === "device") return <Cpu className={className} />
  if (type === "io_point") return <Activity className={className} />
  return <Zap className={className} />
}

function StepIcon({
  type,
  className,
}: {
  type?: FlowStepType | ""
  className?: string
}) {
  const cls = cn("size-4 shrink-0", className)
  if (type === "delay" || type === "wait_for_condition") return <Timer className={cls} />
  if (type === "run_scene" || type === "stop_scene") return <Layers className={cls} />
  if (type === "device_control") return <Cpu className={cls} />
  if (type === "iopoint_write") return <Activity className={cls} />
  return <Zap className={cls} />
}

function findStepById(steps: FlowStepItem[], id: string): FlowStepItem | undefined {
  for (const step of steps) {
    if (step.id === id) return step
    if (step.branches) {
      for (const branch of step.branches) {
        const found = findStepById(branch.steps, id)
        if (found) return found
      }
    }
    if (step.else_steps) {
      const found = findStepById(step.else_steps, id)
      if (found) return found
    }
  }
  return undefined
}

interface AutomationCardProps {
  automation: AutomationItem
  toggling?: boolean
  reorderMode?: boolean
  isDragging?: boolean
  startupWaiting?: boolean
  startupError?: StartupErrorStatus
  liveState?: AutomationLiveState | null
  flashStatus?: AutomationFlashStatus | null
  className?: string
  onEdit?: (item: AutomationItem) => void
  onToggle?: (item: AutomationItem, isEnabled: boolean) => void
  onTrigger?: (item: AutomationItem) => void
  onStop?: (item: AutomationItem) => void
  onDelete?: (item: AutomationItem) => void
}

export function AutomationCard({
  automation,
  toggling = false,
  reorderMode = false,
  isDragging = false,
  startupWaiting = false,
  startupError,
  liveState,
  flashStatus,
  className,
  onEdit,
  onToggle,
  onTrigger,
  onStop,
  onDelete,
}: AutomationCardProps) {
  const { t } = useI18n()
  const stopProp = (e: React.SyntheticEvent) => e.stopPropagation()

  const showLive = automation.is_enabled && !reorderMode
  const isRunning = showLive && liveState?.status === "running"
  const activeFlash = showLive ? flashStatus : null

  const firstTrigger = automation.triggers[0]
  const rawTriggerSummary = firstTrigger
    ? formatConditionSummary(
        {
          type: firstTrigger.type,
          target_id: firstTrigger.target_id,
          point_id: firstTrigger.point_id,
          target: firstTrigger.target,
          device: firstTrigger.device,
          operator: firstTrigger.operator,
          value: firstTrigger.value,
          schedule: firstTrigger.schedule,
        },
        t
      )
    : ""
  const triggerSummary =
    rawTriggerSummary && rawTriggerSummary !== "-"
      ? automation.triggers.length > 1
        ? `${rawTriggerSummary} (+${automation.triggers.length - 1})`
        : rawTriggerSummary
      : ""

  const totalSteps = automation.steps.length
  const stepsSummary = `${totalSteps} ${t.automations.scenes.step.toLowerCase()}`
  const subtitleText = [triggerSummary, stepsSummary].filter(Boolean).join(" · ")
  const runningTotalSteps =
    liveState?.total_steps && liveState.total_steps > 0 ? liveState.total_steps : totalSteps
  const completed = liveState?.completed_steps ?? 0
  const currentStepNum =
    runningTotalSteps > 0 ? Math.min(completed + 1, runningTotalSteps) : 0
  const activeStep =
    isRunning && liveState?.active_step_id
      ? findStepById(automation.steps, liveState.active_step_id)
      : undefined
  const remainingSec = liveState?.remaining_sec
  const hasCountdown =
    isRunning && typeof remainingSec === "number" && remainingSec > 0
  const failedStepsCount =
    isRunning && liveState?.step_states
      ? Object.values(liveState.step_states).filter((s) => s.status === "failed").length
      : 0
  const activeStepLabel = liveState?.active_step_label || t.automations.scenes.running

  return (
    <Card
      size="sm"
      onClick={!reorderMode && onEdit ? () => onEdit(automation) : undefined}
      className={cn(
        "justify-between transition-colors",
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : "cursor-pointer hover:bg-muted/30",
        !automation.is_enabled && "opacity-65",
        isDragging && "opacity-40",
        isRunning && "ring-2 ring-primary/70",
        activeFlash === "success" && "ring-2 ring-(--status-good)/70",
        activeFlash === "failed" && "ring-2 ring-(--status-danger)/70",
        className
      )}
    >
      <CardHeader className="items-center">
        <div className="flex min-w-0 items-center gap-3">
          <div
            className={cn(
              "relative flex size-10 shrink-0 items-center justify-center rounded-lg transition-colors",
              isRunning
                ? "bg-primary/15 text-primary"
                : activeFlash === "failed"
                  ? "bg-(--status-danger)/15 text-(--status-danger)"
                  : activeFlash === "stopped"
                    ? "bg-secondary text-secondary-foreground"
                    : automation.is_enabled
                      ? "bg-primary/12 text-primary"
                      : "bg-muted text-muted-foreground"
            )}
          >
            {isRunning ? (
              <>
                <span aria-hidden className="step-icon-ring" />
                <StepIcon type={activeStep?.type} className="relative z-10 size-4" />
              </>
            ) : (
              <TriggerIcon type={firstTrigger?.type} className="relative z-10 size-4 shrink-0" />
            )}
          </div>

          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <CardTitle className="truncate">{automation.name}</CardTitle>
            <div className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
              {isRunning ? (
                <>
                  {activeStep?.type === "delay" &&
                  hasCountdown &&
                  typeof remainingSec === "number" ? (
                    <span
                      title={activeStepLabel}
                      className="inline-flex min-w-0 items-center gap-1 font-medium text-foreground/80 tabular-nums"
                    >
                      <Timer className="size-3 shrink-0" />
                      <span className="truncate">
                        {t.automations.rules.actionTypes.delay}{" "}
                        {formatCountdownSec(remainingSec)}
                      </span>
                    </span>
                  ) : (
                    <>
                      <span
                        title={activeStepLabel}
                        className="min-w-0 truncate font-medium text-foreground/80"
                      >
                        {activeStepLabel}
                      </span>
                      {hasCountdown && typeof remainingSec === "number" && (
                        <span className="inline-flex shrink-0 items-center gap-1 font-medium text-foreground/80 tabular-nums">
                          <Timer className="size-3 shrink-0" />
                          <span>{formatCountdownSec(remainingSec)}</span>
                        </span>
                      )}
                    </>
                  )}
                  {runningTotalSteps > 0 && (
                    <span className="shrink-0 font-medium text-foreground/80 tabular-nums">
                      · {currentStepNum}/{runningTotalSteps}
                    </span>
                  )}
                  {failedStepsCount > 0 && (
                    <span className="shrink-0 font-medium text-destructive tabular-nums">
                      · {failedStepsCount} {t.automations.scenes.stepStatus.failed}
                    </span>
                  )}
                </>
              ) : !reorderMode && startupWaiting ? (
                <span className="inline-flex min-w-0 items-center gap-1.5 font-medium text-amber-700 dark:text-amber-400">
                  <span className="size-1.5 shrink-0 animate-pulse rounded-full bg-amber-500" />
                  <span className="truncate">
                    {t.automations.scenes.checkingControllers}
                  </span>
                </span>
              ) : !reorderMode && startupError ? (
                <span className="inline-flex min-w-0 items-center gap-1.5 font-medium text-destructive">
                  <span className="size-1.5 shrink-0 rounded-full bg-destructive" />
                  <span className="truncate">
                    {t.automations.scenes.startupTimeoutError}
                  </span>
                </span>
              ) : (
                <>
                  <span className="truncate" title={subtitleText}>
                    {subtitleText}
                  </span>
                  {automation.cooldown_sec > 0 && (
                    <span
                      title={t.automations.rules.cooldown}
                      className={cn(
                        "inline-flex shrink-0 items-center gap-0.5 transition-colors",
                        activeFlash === "cooldown"
                          ? "animate-pulse font-medium text-foreground"
                          : "text-muted-foreground"
                      )}
                    >
                      <Timer className="size-3" />
                      <span>{formatDurationHuman(automation.cooldown_sec, t)}</span>
                    </span>
                  )}
                  {automation.mode === "restart" && (
                    <Badge
                      variant="outline"
                      className="h-4 shrink-0 px-1 text-[10px] text-muted-foreground"
                    >
                      Restart
                    </Badge>
                  )}
                  {activeFlash === "success" && (
                    <Badge variant="secondary" className="h-4 shrink-0 px-1.5 text-[10px]">
                      {t.automations.scenes.stepStatus.success}
                    </Badge>
                  )}
                  {activeFlash === "failed" && (
                    <Badge variant="destructive" className="h-4 shrink-0 px-1.5 text-[10px]">
                      {t.automations.scenes.stepStatus.failed}
                    </Badge>
                  )}
                  {activeFlash === "stopped" && (
                    <Badge variant="outline" className="h-4 shrink-0 px-1.5 text-[10px]">
                      {t.automations.scenes.stepStatus.stopped}
                    </Badge>
                  )}
                </>
              )}
            </div>
          </div>
        </div>
        <CardAction className="self-center" onClick={stopProp}>
          {reorderMode ? (
            <GripVertical className="size-4 text-muted-foreground" />
          ) : (
            <Switch
              checked={automation.is_enabled}
              disabled={toggling || !onToggle}
              aria-label={automation.name}
              onCheckedChange={(checked) => onToggle?.(automation, checked)}
            />
          )}
        </CardAction>
      </CardHeader>

      {!reorderMode && (onTrigger || onStop || onDelete) && (
        <CardContent
          className="flex items-center justify-between gap-2"
          onClick={stopProp}
        >
          {isRunning && onStop ? (
            <Button
              type="button"
              size="sm"
              variant="destructive"
              onClick={() => onStop(automation)}
            >
              <Square data-icon="inline-start" />
              <span>{t.automations.workflows.stop}</span>
            </Button>
          ) : onTrigger ? (
            <Button
              type="button"
              size="sm"
              variant="secondary"
              onClick={() => onTrigger(automation)}
            >
              <Play data-icon="inline-start" />
              <span>{t.automations.rules.trigger}</span>
            </Button>
          ) : (
            <span />
          )}

          {onDelete && (
            <Button
              type="button"
              size="icon-sm"
              variant="ghost"
              className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
              aria-label={t.common.delete}
              onClick={() => onDelete(automation)}
            >
              <Trash2 />
            </Button>
          )}
        </CardContent>
      )}
    </Card>
  )
}
