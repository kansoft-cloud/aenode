import * as React from "react"
import { Activity, CalendarClock, Clock, Cpu, GripVertical, Layers, Play, Timer, Trash2, Zap } from "lucide-react"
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
  formatDurationHuman,
} from "../lib/scene-status"
import type {
  ActionItem,
  ConditionItem,
  RuleItem,
  RuleLiveState,
  SceneLiveBrief,
  StartupErrorStatus,
} from "../types"
import type { RuleFlashStatus } from "../hooks/use-rule-live-states"
import { SingleLineBadges } from "./single-line-badges"

function ConditionIcon({ type }: { type?: ConditionItem["type"] }) {
  const color = "text-sky-800 dark:text-sky-300"
  if (type === "schedule") {
    return <CalendarClock className={cn("size-3 shrink-0", color)} />
  }
  if (type === "time_range") {
    return <Clock className={cn("size-3 shrink-0", color)} />
  }
  if (type === "device") {
    return <Cpu className={cn("size-3 shrink-0", color)} />
  }
  return <Activity className={cn("size-3 shrink-0", color)} />
}

function ActionIcon({ type, paused }: { type: ActionItem["type"]; paused?: boolean }) {
  const color = paused ? "text-amber-600 dark:text-amber-400" : "text-emerald-700 dark:text-emerald-300"
  if (type === "delay") return <Timer className={cn("size-3 shrink-0", color)} />
  if (type === "run_scene") return <Layers className={cn("size-3 shrink-0", color)} />
  if (type === "device_control") return <Cpu className={cn("size-3 shrink-0", color)} />
  return <Zap className={cn("size-3 shrink-0", color)} />
}

interface RuleCardProps {
  rule: RuleItem
  toggling?: boolean
  reorderMode?: boolean
  isDragging?: boolean
  startupWaiting?: boolean
  startupError?: StartupErrorStatus
  liveState?: RuleLiveState | null
  pulsingCondIndices?: Set<number>
  flashStatus?: RuleFlashStatus | null
  sceneStates?: Record<string, SceneLiveBrief | null>
  className?: string
  onEdit?: (rule: RuleItem) => void
  onToggle?: (rule: RuleItem, isEnabled: boolean) => void
  onTrigger?: (rule: RuleItem) => void
  onDelete?: (rule: RuleItem) => void
}

export function RuleCard({
  rule,
  toggling = false,
  reorderMode = false,
  isDragging = false,
  startupWaiting = false,
  startupError,
  liveState,
  pulsingCondIndices,
  flashStatus,
  sceneStates,
  className,
  onEdit,
  onToggle,
  onTrigger,
  onDelete,
}: RuleCardProps) {
  const { t } = useI18n()
  const stop = (e: React.SyntheticEvent) => e.stopPropagation()

  const showLive = rule.is_enabled && !reorderMode
  const conditionsMet = showLive ? liveState?.conditions_met : undefined
  const isRunning = showLive && liveState?.status === "running"
  const activeFlash = showLive ? flashStatus : null

  const matchedFlags = rule.conditions.map((_, idx) =>
    Boolean(showLive && (conditionsMet?.[idx] || pulsingCondIndices?.has(idx)))
  )
  const matchedCount = matchedFlags.filter(Boolean).length
  const condItems = rule.conditions.map((c, idx) => ({
    icon: <ConditionIcon type={c.type} />,
    label: formatConditionSummary(c, t),
    className: matchedFlags[idx]
      ? "border-sky-700/60 bg-sky-600/22 text-sky-800 dark:border-sky-400/55 dark:bg-sky-500/22 dark:text-sky-300"
      : undefined,
  }))
  const anyCondMet = matchedCount > 0
  const showRatio = rule.conditions.length >= 2 && matchedCount > 0
  const condCountLabel = showRatio
    ? `${matchedCount}/${rule.conditions.length}`
    : String(rule.conditions.length)
  const condCountSize = showRatio
    ? matchedCount >= 10 || rule.conditions.length >= 10
      ? "text-xs"
      : "text-sm"
    : countTextSize(rule.conditions.length)

  const actionSceneStates = rule.actions.map((a): SceneLiveBrief | null => {
    if (!showLive || a.type !== "run_scene" || !a.target_id) return null
    return sceneStates && a.target_id in sceneStates
      ? sceneStates[a.target_id]
      : (liveState?.scene_states?.[a.target_id] ?? null)
  })
  const hasRunningScene = actionSceneStates.some((st) => st === "running")
  const hasPausedScene = actionSceneStates.some((st) => st === "paused")
  const actItems = rule.actions.map((a, idx) => {
    const sceneSt = actionSceneStates[idx]
    return {
      icon: <ActionIcon type={a.type} paused={sceneSt === "paused"} />,
      label: formatActionSummary(a, t),
      className:
        sceneSt === "running"
          ? "border-emerald-700/60 bg-emerald-600/20 text-emerald-700 dark:border-emerald-400/55 dark:bg-emerald-500/20 dark:text-emerald-300"
          : sceneSt === "paused"
            ? "border-amber-500/45 bg-amber-500/10 text-amber-700 dark:text-amber-300"
            : undefined,
    }
  })
  const isActionRunning = isRunning || hasRunningScene
  const isActionPaused = !isActionRunning && hasPausedScene

  return (
    <Card
      size="sm"
      onClick={!reorderMode && onEdit ? () => onEdit(rule) : undefined}
      className={cn(
        "justify-between transition-colors",
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : "cursor-pointer hover:bg-muted/30",
        !rule.is_enabled && "opacity-65",
        isDragging && "opacity-40",
        isActionRunning && "border-emerald-700/60 dark:border-emerald-400/55",
        activeFlash === "failed" && "border-destructive/50",
        className
      )}
    >
      <CardHeader>
        <CardTitle className="truncate">{rule.name}</CardTitle>
        <CardAction onClick={stop}>
          {reorderMode ? (
            <GripVertical className="size-4 text-muted-foreground" />
          ) : (
            <Switch
              checked={rule.is_enabled}
              disabled={toggling || !onToggle}
              aria-label={rule.name}
              onCheckedChange={(checked) => onToggle?.(rule, checked)}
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
              condCountSize
            )}
          >
            {anyCondMet && <span aria-hidden className="step-icon-ring step-icon-ring-sky" />}
            <span className="relative z-10">{condCountLabel}</span>
          </div>

          <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
            <div className="flex min-w-0 items-center justify-between gap-2">
              <div className="flex min-w-0 items-center gap-1.5">
                <span className="truncate text-xs font-medium text-foreground">
                  {t.automations.rules.conditions}
                </span>
                {rule.condition_logic === "or" && rule.conditions.length >= 2 && (
                  <Badge variant="outline" className="h-4 px-1.5 text-[10px]">
                    {t.automations.rules.conditionLogic.orShort}
                  </Badge>
                )}
              </div>
              {rule.cooldown_sec > 0 && (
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
                  <span>{formatDurationHuman(rule.cooldown_sec, t)}</span>
                </span>
              )}
            </div>
            <SingleLineBadges
              items={condItems}
              plusClassName="text-sky-800 dark:text-sky-300"
            />
          </div>
        </div>

        <div className="flex h-16 items-center gap-3 rounded-lg bg-emerald-600/16 px-3 py-2.5 dark:bg-emerald-500/14">
          <div
            className={cn(
              "relative flex size-11 shrink-0 items-center justify-center rounded-lg font-bold tabular-nums transition-colors",
              activeFlash === "failed"
                ? "bg-destructive/15 text-destructive"
                : isActionPaused
                  ? "bg-amber-500/15 text-amber-600 dark:text-amber-400"
                  : "bg-emerald-600/20 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300",
              countTextSize(rule.actions.length)
            )}
          >
            {isActionRunning && <span aria-hidden className="step-icon-ring" />}
            <span className="relative z-10">{rule.actions.length}</span>
          </div>

          <div className="flex h-11 min-w-0 flex-1 flex-col justify-between">
            <div className="flex min-w-0 items-center justify-between gap-2">
              <span className="truncate text-xs font-medium text-foreground">
                {t.automations.rules.actions}
              </span>
            </div>
            <SingleLineBadges items={actItems} />
          </div>
        </div>
      </CardContent>

      {!reorderMode && (onTrigger || onDelete) && (
        <CardFooter className="justify-between" onClick={stop}>
          {onTrigger ? (
            <Button
              type="button"
              size="sm"
              onClick={() => onTrigger(rule)}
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
              onClick={() => onDelete(rule)}
            >
              <Trash2 />
            </Button>
          )}
        </CardFooter>
      )}
    </Card>
  )
}
