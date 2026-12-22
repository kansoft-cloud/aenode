import * as React from "react"
import {
  AlertCircle,
  ChevronDown,
  ChevronRight,
  Cpu,
  GitBranch,
  GripVertical,
  Hourglass,
  Layers,
  Plus,
  Square,
  Timer,
  Trash2,
  Zap,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import {
  formatConditionSummary,
  formatCountdownSec,
  formatStepError,
} from "../lib/scene-status"
import type {
  AutomationDeviceOption,
  AutomationTriggerItem,
  ConditionLogic,
  FlowBranchItem,
  FlowStepItem,
  SceneItem,
  SceneStepState,
  SimpleIOPoint,
  WaitTimeoutAction,
} from "../types"
import { DelayDurationInput } from "./delay-duration-input"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { useHydratedDeviceMap, useHydratedIOPointMap } from "./rule-step-cards"
import { IOPointCombobox, SceneCombobox } from "./rule-target-comboboxes"
import { getDefaultValueForPoint, StepValueInput } from "./step-value-input"
import { WorkflowConditionList } from "./workflow-condition-list"
import { AddActionButton, WorkflowTimeline } from "./workflow-timeline"

function newLocalId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID()
  }
  return `id-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`
}

const STEP_BADGE_STYLES: Record<string, string> = {
  running:
    "bg-emerald-600/20 text-emerald-700 border-emerald-700/55 dark:bg-emerald-500/20 dark:text-emerald-300 dark:border-emerald-400/50",
  success:
    "bg-emerald-600/20 text-emerald-700 border-emerald-700/55 dark:bg-emerald-500/20 dark:text-emerald-300 dark:border-emerald-400/50",
  failed: "bg-destructive/15 text-destructive border-destructive/30",
  stopped: "bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30",
}

interface WorkflowStepNodeProps {
  step: FlowStepItem
  depth: number
  automationId?: string
  triggers?: AutomationTriggerItem[]
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  scenes: SceneItem[]
  disabled?: boolean
  activeStepId?: string
  remainingSec?: number
  stepStates?: Record<string, SceneStepState>
  dragHandleProps?: React.HTMLAttributes<HTMLButtonElement>
  onUpdate: (next: FlowStepItem) => void
  onRemove: () => void
}

export function WorkflowStepNode({
  step,
  depth,
  automationId,
  triggers = [],
  ioPoints,
  devices,
  scenes,
  disabled = false,
  activeStepId,
  remainingSec,
  stepStates,
  dragHandleProps,
  onUpdate,
  onRemove,
}: WorkflowStepNodeProps) {
  const { t } = useI18n()
  const { ioMap, handleHydratePoint } = useHydratedIOPointMap(ioPoints)
  const { deviceMap, handleHydrateDevice } = useHydratedDeviceMap(devices)
  const [collapsedBranches, setCollapsedBranches] = React.useState<Record<string, boolean>>({})

  const ioValueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  const stepState = stepStates?.[step.id]
  const stepStatus = stepState?.status
  const isStepRunning = stepStatus === "running" || activeStepId === step.id
  const stepError = stepStatus === "failed" && stepState ? formatStepError(stepState, t) : null

  const stepTypeLabel =
    step.type && step.type in t.automations.workflows.stepTypes
      ? t.automations.workflows.stepTypes[
          step.type as keyof typeof t.automations.workflows.stepTypes
        ]
      : ""

  const renderIcon = () => {
    switch (step.type) {
      case "delay":
        return <Timer className="relative z-10 size-4" />
      case "wait_for_condition":
        return <Hourglass className="relative z-10 size-4" />
      case "run_scene":
        return <Layers className="relative z-10 size-4" />
      case "stop_scene":
        return <Square className="relative z-10 size-4" />
      case "device_control":
        return <Cpu className="relative z-10 size-4" />
      case "if":
        return <GitBranch className="relative z-10 size-4" />
      default:
        return <Zap className="relative z-10 size-4" />
    }
  }

  const isDevice = step.type === "device_control"
  const isWrite = step.type === "iopoint_write"
  const selectedDev = isDevice && step.target_id ? deviceMap.get(step.target_id) : undefined
  const resolvedDevPoint = selectedDev
    ? (step.point_id ? selectedDev.points.find((p) => p.id === step.point_id) : undefined) ??
      getDefaultDevicePoint(selectedDev, "action")
    : undefined
  const selectedPt = isDevice
    ? resolvedDevPoint
    : step.target_id
      ? ioMap.get(step.target_id)
      : undefined
  const hasMultiPoints = Boolean(isDevice && selectedDev && selectedDev.points.length >= 2)

  const toggleBranchCollapse = (key: string) => {
    setCollapsedBranches((prev) => ({ ...prev, [key]: !prev[key] }))
  }

  const isActionStep =
    step.type === "device_control" ||
    step.type === "iopoint_write" ||
    step.type === "run_scene" ||
    step.type === "stop_scene"
  const isCompactStep = isActionStep || step.type === "delay"

  const stepIconBox = (
    <div
      title={stepTypeLabel}
      className={cn(
        "relative flex size-7 shrink-0 items-center justify-center rounded-md",
        step.type === "if"
          ? "bg-indigo-600/15 text-indigo-700 dark:bg-indigo-500/20 dark:text-indigo-300"
          : "bg-emerald-600/15 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300",
        stepStatus === "failed" && "bg-destructive/15 text-destructive",
        stepStatus === "stopped" && "bg-amber-500/15 text-amber-600 dark:text-amber-400"
      )}
    >
      {isStepRunning && <span aria-hidden className="step-icon-ring" />}
      {renderIcon()}
    </div>
  )

  const stepHeaderRight = (
    <div className={cn("flex shrink-0 items-center gap-1.5", isCompactStep && "sm:order-last sm:ml-auto")}>
      {stepStatus && (
        <Badge
          variant="outline"
          className={cn("h-6 gap-1 text-[11px] font-medium", STEP_BADGE_STYLES[stepStatus])}
        >
          <span>
            {t.automations.scenes.stepStatus[
              stepStatus as keyof typeof t.automations.scenes.stepStatus
            ] ?? stepStatus}
          </span>
          {isStepRunning && typeof remainingSec === "number" && remainingSec > 0 && (
            <span className="tabular-nums">· {formatCountdownSec(remainingSec)}</span>
          )}
        </Badge>
      )}

      {!disabled && step.type === "wait_for_condition" && (
        <Button
          type="button"
          size="xs"
          variant="outline"
          onClick={() =>
            onUpdate({
              ...step,
              conditions: [
                ...(step.conditions ?? []),
                { type: "device", target_id: "", operator: "eq", value: true },
              ],
            })
          }
        >
          <Plus data-icon="inline-start" />
          <span>{t.automations.workflows.addConditionShort}</span>
        </Button>
      )}

      {!disabled && step.type === "if" && (
        <>
          <Button
            type="button"
            size="xs"
            variant="outline"
            onClick={() => {
              const newBr: FlowBranchItem = {
                id: newLocalId(),
                condition_logic: "and",
                conditions: [
                  { type: "device", target_id: "", operator: "eq", value: true },
                ],
                steps: [],
              }
              onUpdate({ ...step, branches: [...(step.branches ?? []), newBr] })
            }}
          >
            <Plus data-icon="inline-start" />
            <span>{t.automations.workflows.addElseIf}</span>
          </Button>

          {step.else_steps === undefined && (
            <Button
              type="button"
              size="xs"
              variant="outline"
              onClick={() => onUpdate({ ...step, else_steps: [] })}
            >
              <Plus data-icon="inline-start" />
              <span>{t.automations.workflows.addElse}</span>
            </Button>
          )}
        </>
      )}

      {!disabled && (
        <Button
          type="button"
          size="icon-sm"
          variant="destructive"
          aria-label={t.common.delete}
          onClick={onRemove}
        >
          <Trash2 />
        </Button>
      )}
    </div>
  )

  const stepErrorBanner = stepError && (
    <div className="flex items-start gap-2 rounded-md border border-destructive/30 bg-destructive/10 px-2.5 py-1.5 text-xs text-destructive">
      <AlertCircle className="mt-0.5 size-3.5 shrink-0" />
      <div className="min-w-0 flex-1">
        <div className="font-medium">{stepError.title}</div>
        {stepError.detail && (
          <div className="mt-0.5 break-words text-[11px] text-destructive/85">
            {stepError.detail}
          </div>
        )}
      </div>
    </div>
  )

  if (isCompactStep) {
    return (
      <div
        className={cn(
          "flex flex-col gap-2 rounded-xl border bg-card p-3 transition-colors",
          isStepRunning && "border-emerald-600/60 dark:border-emerald-400/55",
          stepStatus === "failed" && "border-destructive/50"
        )}
      >
        <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
          <div className="flex items-center justify-between gap-1.5 sm:contents">
            <div className="flex min-w-0 items-center gap-1.5">
              {!disabled && dragHandleProps && (
                <button
                  type="button"
                  className="cursor-grab touch-none text-muted-foreground hover:text-foreground active:cursor-grabbing"
                  aria-label="Reorder step"
                  {...dragHandleProps}
                >
                  <GripVertical className="size-4" />
                </button>
              )}
              {stepIconBox}
              <span className="truncate text-sm font-medium sm:hidden">{stepTypeLabel}</span>
            </div>
            {stepHeaderRight}
          </div>

          {step.type === "delay" && (
            <div className="min-w-0 flex-1 sm:flex-none">
              <DelayDurationInput
                durationSec={step.duration_sec ?? 5}
                onChange={(nextSec) => onUpdate({ ...step, duration_sec: nextSec })}
              />
            </div>
          )}

          {(step.type === "run_scene" || step.type === "stop_scene") && (
            <div className="w-full min-w-0 sm:w-56 sm:flex-none">
              <SceneCombobox
                value={step.target_id}
                fallbackScene={step.scene}
                initialItems={scenes}
                ruleId={automationId}
                aria-label={t.automations.rules.sceneLabel}
                onSelect={(sc) =>
                  onUpdate({
                    ...step,
                    target_id: sc.id,
                    scene: { id: sc.id, name: sc.name },
                  })
                }
              />
            </div>
          )}

          {(isDevice || isWrite) && (
            <div className="flex min-w-0 flex-col gap-1.5 sm:contents">
              {isDevice ? (
                <DeviceTargetPicker
                  purpose="action"
                  deviceId={step.target_id}
                  pointId={step.point_id}
                  fallbackDevice={step.device}
                  initialDevices={devices}
                  deviceClassName={
                    hasMultiPoints
                      ? "w-full min-w-0 sm:w-44 sm:flex-none"
                      : "w-full min-w-0 sm:w-48 sm:flex-none"
                  }
                  pointClassName="w-full min-w-0 sm:w-32 sm:flex-none"
                  onHydrateDevice={handleHydrateDevice}
                  onSelect={(dev, pt, isDefaultPrimary) =>
                    onUpdate({
                      ...step,
                      target_id: dev.id,
                      point_id: isDefaultPrimary || !pt ? undefined : pt.id,
                      device: { id: dev.id, name: dev.name },
                      target: pt ? { id: pt.id, name: pt.name } : undefined,
                      value: getDefaultValueForPoint(pt, "action", ioValueLabels),
                    })
                  }
                />
              ) : (
                <div className="w-full min-w-0 sm:w-48 sm:flex-none">
                  <IOPointCombobox
                    value={step.target_id}
                    fallbackTarget={step.target}
                    initialItems={ioPoints}
                    accessMode="read_write"
                    onHydrate={handleHydratePoint}
                    onSelect={(pt) =>
                      onUpdate({
                        ...step,
                        target_id: pt.id,
                        target: { id: pt.id, name: pt.name },
                        value: getDefaultValueForPoint(pt, "action", ioValueLabels),
                      })
                    }
                  />
                </div>
              )}

              <div className="w-full min-w-0 sm:w-32 sm:flex-none">
                <StepValueInput
                  point={selectedPt}
                  mode="action"
                  value={step.value}
                  onChange={(val) => onUpdate({ ...step, value: val })}
                />
              </div>
            </div>
          )}

          {isActionStep && (
            <label className="flex shrink-0 cursor-pointer items-center justify-end gap-1.5 text-xs text-muted-foreground sm:order-2">
              <Switch
                checked={Boolean(step.continue_on_error)}
                disabled={disabled}
                onCheckedChange={(checked) =>
                  onUpdate({ ...step, continue_on_error: checked })
                }
              />
              <span className="whitespace-nowrap">{t.automations.workflows.continueOnError}</span>
            </label>
          )}
        </div>

        {stepErrorBanner}
      </div>
    )
  }

  return (
    <div
      className={cn(
        "rounded-xl border bg-card p-3 transition-colors",
        isStepRunning && "border-emerald-600/60 dark:border-emerald-400/55",
        stepStatus === "failed" && "border-destructive/50"
      )}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          {!disabled && dragHandleProps && (
            <button
              type="button"
              className="cursor-grab touch-none text-muted-foreground hover:text-foreground active:cursor-grabbing"
              aria-label="Reorder step"
              {...dragHandleProps}
            >
              <GripVertical className="size-4" />
            </button>
          )}
          {stepIconBox}
          <span className="truncate text-sm font-medium">{stepTypeLabel}</span>
        </div>

        {stepHeaderRight}
      </div>

      <div className="mt-2.5 flex flex-col gap-2.5">
        {step.type === "wait_for_condition" && (
          <div className="flex flex-col gap-1.5">
            <WorkflowConditionList
              conditions={step.conditions ?? []}
              conditionLogic={(step.condition_logic as ConditionLogic) ?? "and"}
              onLogicChange={(logic) => onUpdate({ ...step, condition_logic: logic })}
              onChange={(nextConds) => onUpdate({ ...step, conditions: nextConds })}
              ioPoints={ioPoints}
              devices={devices}
              allowTimeRange
              disabled={disabled}
              addButtonPlacement="none"
            />

            <div className="flex flex-wrap items-center gap-2 pt-0.5">
              <div className="flex items-center gap-1.5">
                <span className="text-xs text-muted-foreground">Timeout:</span>
                <DelayDurationInput
                  durationSec={step.duration_sec ?? 30}
                  onChange={(nextSec) => onUpdate({ ...step, duration_sec: nextSec })}
                />
              </div>

              <div className="flex items-center gap-1.5">
                <span className="text-xs text-muted-foreground">
                  {t.automations.workflows.timeoutAction}:
                </span>
                <Select
                  disabled={disabled}
                  value={step.timeout_action ?? "stop"}
                  onValueChange={(v) =>
                    onUpdate({ ...step, timeout_action: v as WaitTimeoutAction })
                  }
                >
                  <SelectTrigger className="w-fit">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value="stop">
                        {t.automations.workflows.timeoutStop}
                      </SelectItem>
                      <SelectItem value="continue">
                        {t.automations.workflows.timeoutContinue}
                      </SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </div>
        )}

        {step.type === "if" && (
          <div className="flex flex-col gap-2.5">
            {(step.branches ?? []).map((br, bIdx) => {
              const isCollapsed = Boolean(collapsedBranches[br.id])
              const condSummary =
                br.conditions.length > 0
                  ? br.conditions.map((c) => formatConditionSummary(c, t, triggers)).join(" · ")
                  : t.automations.workflows.emptyConditions
              const label =
                bIdx === 0
                  ? t.automations.workflows.ifBranch
                  : t.automations.workflows.elseIfBranch

              const branchTrigger = (
                <CollapsibleTrigger asChild>
                  <button
                    type="button"
                    className="flex min-w-0 items-center gap-1 text-left"
                  >
                    {isCollapsed ? (
                      <ChevronRight className="size-3.5 shrink-0 text-muted-foreground" />
                    ) : (
                      <ChevronDown className="size-3.5 shrink-0 text-muted-foreground" />
                    )}
                    <Badge
                      variant="outline"
                      className="h-5 border-indigo-500/40 bg-indigo-500/10 px-1.5 text-[10px] font-semibold text-indigo-700 dark:text-indigo-300"
                    >
                      {label}
                    </Badge>
                    {isCollapsed && (
                      <span className="truncate text-xs text-muted-foreground">
                        {condSummary}
                      </span>
                    )}
                  </button>
                </CollapsibleTrigger>
              )

              const branchDeleteBtn =
                !disabled && bIdx > 0 ? (
                  <Button
                    type="button"
                    size="icon-xs"
                    variant="ghost"
                    aria-label={t.common.delete}
                    onClick={() =>
                      onUpdate({
                        ...step,
                        branches: (step.branches ?? []).filter((_, i) => i !== bIdx),
                      })
                    }
                  >
                    <Trash2 className="size-3.5 text-destructive" />
                  </Button>
                ) : null

              return (
                <Collapsible
                  key={br.id}
                  open={!isCollapsed}
                  onOpenChange={() => toggleBranchCollapse(br.id)}
                  className="rounded-lg border border-l-2 border-l-indigo-500/70 bg-muted/20 p-2.5 sm:p-3"
                >
                  {isCollapsed && (
                    <div className="flex items-center justify-between gap-2">
                      <div className="min-w-0 flex-1">{branchTrigger}</div>
                      {branchDeleteBtn}
                    </div>
                  )}

                  <CollapsibleContent className="flex flex-col gap-2.5">
                    <WorkflowConditionList
                      conditions={br.conditions}
                      conditionLogic={(br.condition_logic as ConditionLogic) ?? "and"}
                      onLogicChange={(logic) =>
                        onUpdate({
                          ...step,
                          branches: (step.branches ?? []).map((item, i) =>
                            i === bIdx ? { ...item, condition_logic: logic } : item
                          ),
                        })
                      }
                      onChange={(nextConds) =>
                        onUpdate({
                          ...step,
                          branches: (step.branches ?? []).map((item, i) =>
                            i === bIdx ? { ...item, conditions: nextConds } : item
                          ),
                        })
                      }
                      triggers={triggers}
                      allowTrigger
                      ioPoints={ioPoints}
                      devices={devices}
                      allowTimeRange
                      disabled={disabled}
                      headerLeading={branchTrigger}
                      headerTrailing={branchDeleteBtn}
                      addButtonPlacement="header"
                    />

                    <div className="border-t border-border/70" />

                    <WorkflowTimeline
                      steps={br.steps}
                      depth={depth + 1}
                      automationId={automationId}
                      triggers={triggers}
                      ioPoints={ioPoints}
                      devices={devices}
                      scenes={scenes}
                      disabled={disabled}
                      activeStepId={activeStepId}
                      remainingSec={remainingSec}
                      stepStates={stepStates}
                      headerLeading={
                        <Badge
                          variant="outline"
                          className="h-5 border-emerald-500/40 bg-emerald-500/10 px-1.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300"
                        >
                          {t.automations.workflows.thenBranch}
                        </Badge>
                      }
                      addButtonPlacement="header"
                      onChange={(nextSteps) =>
                        onUpdate({
                          ...step,
                          branches: (step.branches ?? []).map((item, i) =>
                            i === bIdx ? { ...item, steps: nextSteps } : item
                          ),
                        })
                      }
                    />
                  </CollapsibleContent>
                </Collapsible>
              )
            })}

            {step.else_steps !== undefined && (
              <Collapsible
                open={!collapsedBranches["else"]}
                onOpenChange={() => toggleBranchCollapse("else")}
                className="rounded-lg border border-l-2 border-l-amber-500/70 bg-muted/20 p-2.5 sm:p-3"
              >
                <div className="flex items-center justify-between gap-2">
                  <CollapsibleTrigger asChild>
                    <button
                      type="button"
                      className="flex min-w-0 flex-1 items-center gap-1 text-left"
                    >
                      {collapsedBranches["else"] ? (
                        <ChevronRight className="size-3.5 shrink-0 text-muted-foreground" />
                      ) : (
                        <ChevronDown className="size-3.5 shrink-0 text-muted-foreground" />
                      )}
                      <Badge
                        variant="outline"
                        className="h-5 border-amber-500/40 bg-amber-500/10 px-1.5 text-[10px] font-semibold text-amber-700 dark:text-amber-300"
                      >
                        {t.automations.workflows.elseBranch}
                      </Badge>
                    </button>
                  </CollapsibleTrigger>

                  {!disabled && (
                    <div className="flex shrink-0 items-center gap-1">
                      {!collapsedBranches["else"] && (
                        <AddActionButton
                          depth={depth + 1}
                          scenes={scenes}
                          onAdd={(newStep) =>
                            onUpdate({
                              ...step,
                              else_steps: [...(step.else_steps ?? []), newStep],
                            })
                          }
                        />
                      )}
                      <Button
                        type="button"
                        size="icon-xs"
                        variant="ghost"
                        aria-label={t.common.delete}
                        onClick={() => onUpdate({ ...step, else_steps: undefined })}
                      >
                        <Trash2 className="size-3.5 text-destructive" />
                      </Button>
                    </div>
                  )}
                </div>

                <CollapsibleContent className="pt-2">
                  <WorkflowTimeline
                    steps={step.else_steps}
                    depth={depth + 1}
                    automationId={automationId}
                    triggers={triggers}
                    ioPoints={ioPoints}
                    devices={devices}
                    scenes={scenes}
                    disabled={disabled}
                    activeStepId={activeStepId}
                    remainingSec={remainingSec}
                    stepStates={stepStates}
                    addButtonPlacement="none"
                    onChange={(nextSteps) => onUpdate({ ...step, else_steps: nextSteps })}
                  />
                </CollapsibleContent>
              </Collapsible>
            )}
          </div>
        )}

        {stepErrorBanner}
      </div>
    </div>
  )
}
