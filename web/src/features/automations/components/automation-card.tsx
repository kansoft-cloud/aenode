import * as React from "react"
import {
  Activity,
  CalendarClock,
  Cpu,
  GitBranch,
  GripVertical,
  Hourglass,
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
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { StatusBadge } from "@/shared/components/status-badge"
import {
  countTextSize,
  formatActionSummary,
  formatConditionSummary,
  formatCountdownSec,
  formatDurationHuman,
} from "../lib/scene-status"
import type {
  AutomationItem,
  AutomationLiveState,
  AutomationTriggerItem,
  FlowStepItem,
  StartupErrorStatus,
} from "../types"
import type { AutomationFlashStatus } from "../hooks/use-automation-live-states"
import { SingleLineBadges } from "./single-line-badges"

function TriggerIcon({ type }: { type?: AutomationTriggerItem["type"] }) {
  const color = "text-sky-800 dark:text-sky-300"
  if (type === "schedule") return <CalendarClock className={cn("size-3 shrink-0", color)} />
  if (type === "device") return <Cpu className={cn("size-3 shrink-0", color)} />
  return <Activity className={cn("size-3 shrink-0", color)} />
}

function StepIcon({ type, className }: { type: FlowStepItem["type"]; className?: string }) {
  const cls = cn("size-3 shrink-0", className)
  if (type === "delay") return <Timer className={cls} />
  if (type === "wait_for_condition") return <Hourglass className={cls} />
  if (type === "run_scene" || type === "stop_scene") return <Layers className={cls} />
  if (type === "device_control") return <Cpu className={cls} />
  if (type === "if") return <GitBranch className={cls} />
  return <Zap className={cls} />
}

function formatStepSummary(step: FlowStepItem, t: ReturnType<typeof useI18n>["t"]): string {
  if (step.type === "if") {
    return t.automations.workflows.ifBranch
  }
  if (step.type === "stop_scene") {
    const name = step.scene?.name || step.target_id || ""
    return `${t.automations.workflows.stepTypes.stop_scene} ${name}`.trim()
  }
  return formatActionSummary(
    {
      type: step.type,
      target_id: step.target_id,
      point_id: step.point_id,
      target: step.target,
      device: step.device,
      scene: step.scene,
      value: step.value,
      duration_sec: step.duration_sec,
    },
    t
  )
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

  const triggerItems = automation.triggers.map((trig) => ({
    icon: <TriggerIcon type={trig.type} />,
    label: formatConditionSummary(
      {
        type: trig.type,
        target_id: trig.target_id,
        point_id: trig.point_id,
        target: trig.target,
        device: trig.device,
        operator: trig.operator,
        value: trig.value,
        schedule: trig.schedule,
      },
      t
    ),
  }))

  const stepItems = automation.steps.map((step) => ({
    icon: <StepIcon type={step.type} className="text-emerald-700 dark:text-emerald-300" />,
    label: formatStepSummary(step, t),
  }))

  const totalSteps = automation.steps.length
  const completed = liveState?.completed_steps ?? 0
  const progressPct =
    isRunning && totalSteps > 0
      ? Math.min(100, Math.round(((completed + 1) / totalSteps) * 100))
      : 0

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
        isRunning && "border-emerald-700/60 dark:border-emerald-400/55",
        activeFlash === "success" && "border-emerald-600/50",
        activeFlash === "failed" && "border-destructive/50",
        className
      )}
    >
      <CardHeader>
        <CardTitle className="truncate">{automation.name}</CardTitle>
        <CardAction onClick={stopProp}>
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

      <CardContent className="flex flex-col gap-2">
        {startupWaiting && (
          <StatusBadge
            tone="warning"
            pulse
            label={t.automations.scenes.checkingControllers}
          />
        )}
        {!startupWaiting && startupError && (
          <StatusBadge
            tone="danger"
            label={t.automations.scenes.startupTimeoutError}
          />
        )}

        <div className="flex h-16 items-center gap-3 rounded-lg bg-sky-600/18 px-3 py-2.5 dark:bg-sky-500/16">
          <div
            className={cn(
              "relative flex size-11 shrink-0 items-center justify-center rounded-lg bg-sky-600/24 font-bold text-sky-800 tabular-nums dark:bg-sky-500/22 dark:text-sky-300",
              countTextSize(automation.triggers.length)
            )}
          >
            <span className="relative z-10">{automation.triggers.length}</span>
          </div>

          <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
            <div className="flex min-w-0 items-center justify-between gap-2">
              <div className="flex min-w-0 items-center gap-1.5">
                <span className="truncate text-xs font-medium text-foreground">
                  {t.automations.workflows.triggers}
                </span>
                {automation.mode === "restart" && (
                  <Badge variant="outline" className="h-4 px-1.5 text-[10px]">
                    Restart
                  </Badge>
                )}
              </div>
              {automation.cooldown_sec > 0 && (
                <span
                  title={t.automations.rules.cooldown}
                  className={cn(
                    "inline-flex shrink-0 items-center gap-1 text-xs transition-colors",
                    activeFlash === "cooldown"
                      ? "animate-pulse font-medium text-amber-600 dark:text-amber-400"
                      : "text-muted-foreground"
                  )}
                >
                  <Timer className="size-3" />
                  <span>{formatDurationHuman(automation.cooldown_sec, t)}</span>
                </span>
              )}
            </div>
            <SingleLineBadges
              items={triggerItems}
              plusClassName="text-sky-800 dark:text-sky-300"
            />
          </div>
        </div>

        {isRunning ? (
          <div className="flex h-16 items-center gap-3 rounded-lg bg-emerald-600/16 px-3 py-2.5 dark:bg-emerald-500/14">
            <div className="relative flex size-11 shrink-0 items-center justify-center rounded-lg bg-emerald-600/20 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300">
              <span aria-hidden className="step-icon-ring" />
              <Zap className="relative z-10 size-5" />
            </div>

            <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <span className="min-w-0 flex-1 truncate text-xs font-medium">
                  {liveState?.active_step_label || t.automations.scenes.running}
                </span>

                <div className="flex shrink-0 items-center gap-1.5">
                  {typeof liveState?.remaining_sec === "number" && liveState.remaining_sec > 0 && (
                    <Badge variant="outline" className="gap-1 bg-background tabular-nums">
                      <Timer />
                      <span>{formatCountdownSec(liveState.remaining_sec)}</span>
                    </Badge>
                  )}
                  {totalSteps > 0 && (
                    <span className="text-xs font-semibold text-emerald-700 tabular-nums dark:text-emerald-300">
                      {Math.min(completed + 1, totalSteps)}/{totalSteps}
                    </span>
                  )}
                </div>
              </div>

              <div className="mb-0.5 h-1.5 w-full overflow-hidden rounded-full bg-emerald-600/25 dark:bg-emerald-500/25">
                <div
                  className="h-full rounded-full bg-emerald-700 transition-all dark:bg-emerald-500"
                  style={{ width: `${progressPct}%` }}
                />
              </div>
            </div>
          </div>
        ) : (
          <div className="flex h-16 items-center gap-3 rounded-lg bg-emerald-600/16 px-3 py-2.5 dark:bg-emerald-500/14">
            <div
              className={cn(
                "relative flex size-11 shrink-0 items-center justify-center rounded-lg font-bold tabular-nums transition-colors",
                activeFlash === "failed"
                  ? "bg-destructive/15 text-destructive"
                  : activeFlash === "stopped"
                    ? "bg-amber-500/15 text-amber-600 dark:text-amber-400"
                    : "bg-emerald-600/20 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300",
                countTextSize(totalSteps)
              )}
            >
              <span className="relative z-10">{totalSteps}</span>
            </div>

            <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
              <div className="flex min-w-0 items-center justify-between gap-2">
                <span className="truncate text-xs font-medium text-foreground">
                  {t.automations.workflows.steps}
                </span>
                {activeFlash === "success" && (
                  <Badge variant="outline" className="h-4 border-emerald-600/40 px-1.5 text-[10px] text-emerald-700 dark:text-emerald-300">
                    {t.automations.scenes.stepStatus.success}
                  </Badge>
                )}
                {activeFlash === "failed" && (
                  <Badge variant="destructive" className="h-4 px-1.5 text-[10px]">
                    {t.automations.scenes.stepStatus.failed}
                  </Badge>
                )}
                {activeFlash === "stopped" && (
                  <Badge variant="outline" className="h-4 border-amber-500/40 px-1.5 text-[10px] text-amber-700 dark:text-amber-300">
                    {t.automations.scenes.stepStatus.stopped}
                  </Badge>
                )}
              </div>
              <SingleLineBadges items={stepItems} />
            </div>
          </div>
        )}
      </CardContent>

      {!reorderMode && (onTrigger || onStop || onDelete) && (
        <CardFooter className="justify-between" onClick={stopProp}>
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
              variant="destructive"
              aria-label={t.common.delete}
              onClick={() => onDelete(automation)}
            >
              <Trash2 />
            </Button>
          )}
        </CardFooter>
      )}
    </Card>
  )
}
