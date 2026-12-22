import * as React from "react"
import { createPortal } from "react-dom"
import {
  DndContext,
  DragOverlay,
  closestCenter,
  type DragEndEvent,
  type DragStartEvent,
} from "@dnd-kit/core"
import {
  SortableContext,
  arrayMove,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import {
  AlertCircle,
  ChevronDown,
  ChevronUp,
  Clock2Icon,
  Cpu,
  GitBranch,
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
  Card,
  CardAction,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { FormFieldLabel } from "@/shared/components/form-field"
import {
  formatActionSummary,
  formatConditionSummary,
  formatCountdownSec,
  formatDurationHuman,
  formatStepError,
} from "../lib/scene-status"
import {
  isDialogEnterSafe,
  newLocalId,
  useWorkflowDndSensors,
  type ValidationFocus,
} from "../lib/workflow-helpers"
import type {
  ActionItem,
  AutomationDeviceOption,
  AutomationTriggerItem,
  ConditionItem,
  ConditionLogic,
  FlowBranchItem,
  FlowStepItem,
  FlowStepType,
  SceneItem,
  SceneStepState,
  SimpleIOPoint,
  WaitTimeoutAction,
} from "../types"
import { DelayDurationInput } from "./delay-duration-input"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { useHydratedDeviceMap, useHydratedIOPointMap } from "./rule-step-cards"
import { IOPointCombobox, SceneCombobox } from "./rule-target-comboboxes"
import {
  ALL_WEEKDAYS,
  TOGGLE_ITEM_SELECTED_CLASS,
  WeekdayToggleGroup,
} from "./schedule-condition-fields"
import {
  getAllowedOperatorsForPoint,
  getDefaultValueForPoint,
  StepValueInput,
} from "./step-value-input"
import { WorkflowConditionList } from "./workflow-condition-list"
import { AddActionButton, WorkflowTimeline } from "./workflow-timeline"

const STEP_BADGE_STYLES: Record<string, string> = {
  running: "bg-primary/15 text-foreground border-primary/40",
  success: "bg-primary/15 text-foreground border-primary/40",
  failed: "bg-destructive/15 text-destructive border-destructive/30",
  stopped: "bg-secondary text-secondary-foreground border-border",
}

function getStepIconToneClass(type: FlowStepType | ""): string {
  if (type === "if") return "bg-(--chart-auto)/12 text-(--chart-auto)"
  if (type === "delay" || type === "wait_for_condition") {
    return "bg-(--status-warning)/15 text-(--status-warning)"
  }
  return "bg-primary/12 text-primary"
}

export function isCompactFlowStepType(type: FlowStepType | ""): boolean {
  return (
    type === "device_control" ||
    type === "iopoint_write" ||
    type === "run_scene" ||
    type === "stop_scene" ||
    type === "delay" ||
    type === "wait_for_condition"
  )
}

function isWaitConditionIncomplete(cond: ConditionItem): boolean {
  if (!cond.type) return true
  if (cond.type === "device" || cond.type === "io_point") return !cond.target_id
  if (cond.type === "time_range") return !cond.start_time || !cond.end_time
  return false
}

function isCompactStepIncomplete(step: FlowStepItem): boolean {
  if (
    step.type === "device_control" ||
    step.type === "iopoint_write" ||
    step.type === "run_scene" ||
    step.type === "stop_scene"
  ) {
    return !step.target_id
  }
  if (step.type === "wait_for_condition") {
    if (!step.conditions || step.conditions.length === 0) return true
    return step.conditions.some(isWaitConditionIncomplete)
  }
  return false
}

export function WorkflowStepEditDialog({
  open,
  onOpenChange,
  draft,
  onDraftChange,
  onSave,
  automationId,
  ioPoints,
  devices,
  conditionDevices,
  scenes,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  draft: FlowStepItem | null
  onDraftChange: React.Dispatch<React.SetStateAction<FlowStepItem | null>>
  onSave: () => void
  automationId?: string
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  conditionDevices?: AutomationDeviceOption[]
  scenes: SceneItem[]
}) {
  const { t } = useI18n()
  const { ioMap, handleHydratePoint } = useHydratedIOPointMap(ioPoints)
  const { deviceMap, handleHydrateDevice } = useHydratedDeviceMap(devices)
  const resolvedConditionDevices = conditionDevices ?? devices
  const { deviceMap: condDeviceMap, handleHydrateDevice: handleHydrateCondDevice } =
    useHydratedDeviceMap(resolvedConditionDevices)
  const ioValueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  if (!draft || !isCompactFlowStepType(draft.type)) return null

  const isDevice = draft.type === "device_control"
  const isWrite = draft.type === "iopoint_write"
  const isScene = draft.type === "run_scene" || draft.type === "stop_scene"
  const isWait = draft.type === "wait_for_condition"
  const isAction = isDevice || isWrite || isScene
  const selectedDev = isDevice && draft.target_id ? deviceMap.get(draft.target_id) : undefined
  const resolvedDevPoint = selectedDev
    ? (draft.point_id ? selectedDev.points.find((p) => p.id === draft.point_id) : undefined) ??
      getDefaultDevicePoint(selectedDev, "action")
    : undefined
  const selectedPt = isDevice
    ? resolvedDevPoint
    : draft.target_id
      ? ioMap.get(draft.target_id)
      : undefined
  const title =
    draft.type && draft.type in t.automations.workflows.stepTypes
      ? t.automations.workflows.stepTypes[
          draft.type as keyof typeof t.automations.workflows.stepTypes
        ]
      : t.common.edit

  const opLabels: Record<NonNullable<ConditionItem["operator"]>, string> = {
    eq: "=",
    neq: "≠",
    gt: ">",
    gte: "≥",
    lt: "<",
    lte: "≤",
    changed: t.automations.rules.operatorChanged,
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className={cn(
          isWait ? "max-h-[85dvh] overflow-y-auto sm:max-w-lg" : "sm:max-w-md"
        )}
        onKeyDown={(e) => {
          if (isDialogEnterSafe(e) && !isCompactStepIncomplete(draft)) {
            e.preventDefault()
            onSave()
          }
        }}
        onPointerDownOutside={(e) => {
          if (
            e.target instanceof Element &&
            e.target.closest('[data-slot="combobox-content"]')
          ) {
            e.preventDefault()
          }
        }}
        onInteractOutside={(e) => {
          if (
            e.target instanceof Element &&
            e.target.closest('[data-slot="combobox-content"]')
          ) {
            e.preventDefault()
          }
        }}
        onFocusOutside={(e) => {
          if (
            e.target instanceof Element &&
            e.target.closest('[data-slot="combobox-content"]')
          ) {
            e.preventDefault()
          }
        }}
      >
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>

        <FieldGroup>
          {draft.type === "delay" && (
            <Field>
              <FormFieldLabel required>
                {t.automations.workflows.stepTypes.delay}
              </FormFieldLabel>
              <DelayDurationInput
                durationSec={draft.duration_sec ?? 5}
                onChange={(nextSec) =>
                  onDraftChange((prev) => (prev ? { ...prev, duration_sec: nextSec } : prev))
                }
              />
            </Field>
          )}

          {isScene && (
            <Field>
              <FormFieldLabel required>
                {t.automations.rules.sceneLabel}
              </FormFieldLabel>
              <SceneCombobox
                value={draft.target_id}
                fallbackScene={draft.scene}
                initialItems={scenes}
                ruleId={automationId}
                aria-label={t.automations.rules.sceneLabel}
                onSelect={(sc) =>
                  onDraftChange((prev) =>
                    prev
                      ? {
                          ...prev,
                          target_id: sc.id,
                          scene: { id: sc.id, name: sc.name },
                        }
                      : prev
                  )
                }
              />
            </Field>
          )}

          {(isDevice || isWrite) && (
            <>
              <Field>
                <FormFieldLabel required>
                  {isDevice
                    ? t.automations.rules.conditionTypes.device
                    : t.automations.rules.conditionTypes.io_point}
                </FormFieldLabel>
                {isDevice ? (
                  <div className="flex flex-col gap-2 sm:flex-row">
                    <DeviceTargetPicker
                      purpose="action"
                      deviceId={draft.target_id}
                      pointId={draft.point_id}
                      fallbackDevice={draft.device}
                      initialDevices={devices}
                      deviceClassName="w-full min-w-0 flex-1"
                      pointClassName="w-full min-w-0 sm:w-36"
                      onHydrateDevice={handleHydrateDevice}
                      onSelect={(dev, pt, isDefaultPrimary) =>
                        onDraftChange((prev) =>
                          prev
                            ? {
                                ...prev,
                                target_id: dev.id,
                                point_id: isDefaultPrimary || !pt ? undefined : pt.id,
                                device: { id: dev.id, name: dev.name },
                                target: pt ? { id: pt.id, name: pt.name } : undefined,
                                value: getDefaultValueForPoint(pt, "action", ioValueLabels),
                              }
                            : prev
                        )
                      }
                    />
                  </div>
                ) : (
                  <IOPointCombobox
                    value={draft.target_id}
                    fallbackTarget={draft.target}
                    initialItems={ioPoints}
                    accessMode="read_write"
                    onHydrate={handleHydratePoint}
                    onSelect={(pt) =>
                      onDraftChange((prev) =>
                        prev
                          ? {
                              ...prev,
                              target_id: pt.id,
                              target: { id: pt.id, name: pt.name },
                              value: getDefaultValueForPoint(pt, "action", ioValueLabels),
                            }
                          : prev
                      )
                    }
                  />
                )}
              </Field>

              <Field>
                <FormFieldLabel required>
                  {t.automations.rules.actions}
                </FormFieldLabel>
                <StepValueInput
                  point={selectedPt}
                  mode="action"
                  value={draft.value}
                  onChange={(val) =>
                    onDraftChange((prev) => (prev ? { ...prev, value: val } : prev))
                  }
                />
              </Field>
            </>
          )}

          {isWait && (
            <>
              <div className="flex flex-col gap-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <FormFieldLabel required>
                      {t.automations.rules.conditions}
                    </FormFieldLabel>
                    {(draft.conditions?.length ?? 0) >= 2 && (
                      <ToggleGroup
                        type="single"
                        variant="outline"
                        spacing={0}
                        value={(draft.condition_logic as ConditionLogic) ?? "and"}
                        onValueChange={(val) => {
                          if (val === "and" || val === "or") {
                            onDraftChange((prev) =>
                              prev ? { ...prev, condition_logic: val } : prev
                            )
                          }
                        }}
                      >
                        <ToggleGroupItem value="and" className={TOGGLE_ITEM_SELECTED_CLASS}>
                          {t.automations.workflows.logicAnd}
                        </ToggleGroupItem>
                        <ToggleGroupItem value="or" className={TOGGLE_ITEM_SELECTED_CLASS}>
                          {t.automations.workflows.logicOr}
                        </ToggleGroupItem>
                      </ToggleGroup>
                    )}
                  </div>

                  <Button
                    type="button"
                    variant="outline"
                    onClick={() =>
                      onDraftChange((prev) =>
                        prev
                          ? {
                              ...prev,
                              conditions: [...(prev.conditions ?? []), { type: "" }],
                            }
                          : prev
                      )
                    }
                  >
                    <Plus data-icon="inline-start" />
                    <span>{t.automations.workflows.addConditionShort}</span>
                  </Button>
                </div>

                {!draft.conditions || draft.conditions.length === 0 ? (
                  <div className="rounded-lg border border-dashed p-3 text-center text-sm text-muted-foreground">
                    {t.automations.workflows.emptyConditions}
                  </div>
                ) : (
                  <div className="flex flex-col gap-2">
                    {draft.conditions.map((cond, cIdx) => {
                      const condType = cond.type ?? ""
                      const isCondTime = condType === "time_range"
                      const isCondDevice = condType === "device"
                      const condDev =
                        isCondDevice && cond.target_id
                          ? condDeviceMap.get(cond.target_id)
                          : undefined
                      const condDevPt = condDev
                        ? (cond.point_id
                            ? condDev.points.find((p) => p.id === cond.point_id)
                            : undefined) ?? getDefaultDevicePoint(condDev, "condition")
                        : undefined
                      const condPt = isCondDevice
                        ? condDevPt
                        : cond.target_id
                          ? ioMap.get(cond.target_id)
                          : undefined
                      const isCondChanged = cond.operator === "changed"
                      const currentOp = cond.operator ?? "eq"
                      const allowedOps = getAllowedOperatorsForPoint(condPt)
                      const displayOps = allowedOps.includes(currentOp)
                        ? allowedOps
                        : [currentOp, ...allowedOps]

                      const updateCond = (nextCond: ConditionItem) => {
                        onDraftChange((prev) =>
                          prev
                            ? {
                                ...prev,
                                conditions: (prev.conditions ?? []).map((item, i) =>
                                  i === cIdx ? nextCond : item
                                ),
                              }
                            : prev
                        )
                      }

                      return (
                        <div
                          key={cIdx}
                          className="flex flex-col gap-2 rounded-lg border bg-muted/20 p-3"
                        >
                          <div className="flex items-center justify-between gap-2">
                            <Select
                              value={condType}
                              onValueChange={(nextType) => {
                                if (nextType === "time_range") {
                                  updateCond({
                                    type: "time_range",
                                    start_time: "08:00",
                                    end_time: "18:00",
                                    days: [...ALL_WEEKDAYS],
                                  })
                                } else if (nextType === "device") {
                                  updateCond({
                                    type: "device",
                                    target_id: "",
                                    operator: "eq",
                                    value: true,
                                  })
                                } else {
                                  updateCond({
                                    type: "io_point",
                                    target_id: "",
                                    operator: "eq",
                                    value: true,
                                  })
                                }
                              }}
                            >
                              <SelectTrigger className="w-full min-w-0 flex-1">
                                <SelectValue
                                  placeholder={t.automations.rules.selectConditionType}
                                />
                              </SelectTrigger>
                              <SelectContent>
                                <SelectGroup>
                                  <SelectItem value="device">
                                    {t.automations.rules.conditionTypes.device}
                                  </SelectItem>
                                  <SelectItem value="io_point">
                                    {t.automations.rules.conditionTypes.io_point}
                                  </SelectItem>
                                  <SelectItem value="time_range">
                                    {t.automations.rules.conditionTypes.time_range}
                                  </SelectItem>
                                </SelectGroup>
                              </SelectContent>
                            </Select>

                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              className="shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                              aria-label={t.common.delete}
                              onClick={() =>
                                onDraftChange((prev) =>
                                  prev
                                    ? {
                                        ...prev,
                                        conditions: (prev.conditions ?? []).filter(
                                          (_, i) => i !== cIdx
                                        ),
                                      }
                                    : prev
                                )
                              }
                            >
                              <Trash2 />
                            </Button>
                          </div>

                          {condType !== "" &&
                            (isCondTime ? (
                              <div className="flex flex-col gap-2">
                                <div className="flex items-center gap-1.5">
                                  <InputGroup className="min-w-0 flex-1">
                                    <InputGroupInput
                                      type="time"
                                      value={cond.start_time ?? "08:00"}
                                      onChange={(e) =>
                                        updateCond({ ...cond, start_time: e.target.value })
                                      }
                                      className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden"
                                    />
                                    <InputGroupAddon>
                                      <Clock2Icon className="size-4 text-muted-foreground" />
                                    </InputGroupAddon>
                                  </InputGroup>
                                  <span className="text-sm text-muted-foreground">→</span>
                                  <InputGroup className="min-w-0 flex-1">
                                    <InputGroupInput
                                      type="time"
                                      value={cond.end_time ?? "18:00"}
                                      onChange={(e) =>
                                        updateCond({ ...cond, end_time: e.target.value })
                                      }
                                      className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden"
                                    />
                                    <InputGroupAddon>
                                      <Clock2Icon className="size-4 text-muted-foreground" />
                                    </InputGroupAddon>
                                  </InputGroup>
                                </div>
                                <WeekdayToggleGroup
                                  days={cond.days}
                                  onChange={(nextDays) =>
                                    updateCond({ ...cond, days: nextDays })
                                  }
                                />
                              </div>
                            ) : (
                              <div className="flex flex-col gap-2">
                                {isCondDevice ? (
                                  <div className="flex flex-col gap-2 sm:flex-row">
                                    <DeviceTargetPicker
                                      purpose="condition"
                                      deviceId={cond.target_id}
                                      pointId={cond.point_id}
                                      fallbackDevice={cond.device}
                                      initialDevices={resolvedConditionDevices}
                                      deviceClassName="w-full min-w-0 flex-1"
                                      pointClassName="w-full min-w-0 sm:w-36"
                                      onHydrateDevice={handleHydrateCondDevice}
                                      onSelect={(dev, pt, isDefaultPrimary) => {
                                        const nextAllowed = getAllowedOperatorsForPoint(pt)
                                        const prevOp = cond.operator ?? "eq"
                                        updateCond({
                                          ...cond,
                                          target_id: dev.id,
                                          point_id: isDefaultPrimary || !pt ? undefined : pt.id,
                                          device: { id: dev.id, name: dev.name },
                                          target: pt ? { id: pt.id, name: pt.name } : undefined,
                                          operator: nextAllowed.includes(prevOp) ? prevOp : "eq",
                                          value: getDefaultValueForPoint(
                                            pt,
                                            "condition",
                                            ioValueLabels
                                          ),
                                        })
                                      }}
                                    />
                                  </div>
                                ) : (
                                  <IOPointCombobox
                                    value={cond.target_id}
                                    fallbackTarget={cond.target}
                                    initialItems={ioPoints}
                                    onHydrate={handleHydratePoint}
                                    onSelect={(pt) => {
                                      const nextAllowed = getAllowedOperatorsForPoint(pt)
                                      const prevOp = cond.operator ?? "eq"
                                      updateCond({
                                        ...cond,
                                        target_id: pt.id,
                                        target: { id: pt.id, name: pt.name },
                                        operator: nextAllowed.includes(prevOp) ? prevOp : "eq",
                                        value: getDefaultValueForPoint(
                                          pt,
                                          "condition",
                                          ioValueLabels
                                        ),
                                      })
                                    }}
                                  />
                                )}

                                <div
                                  className={
                                    isCondChanged
                                      ? "grid grid-cols-1 gap-2"
                                      : "grid grid-cols-2 gap-2"
                                  }
                                >
                                  <Select
                                    value={cond.operator ?? "eq"}
                                    onValueChange={(v) =>
                                      updateCond({
                                        ...cond,
                                        operator: v as ConditionItem["operator"],
                                      })
                                    }
                                  >
                                    <SelectTrigger className="w-full min-w-0">
                                      <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                      <SelectGroup>
                                        {displayOps.map((op) => (
                                          <SelectItem key={op} value={op}>
                                            {opLabels[op]}
                                          </SelectItem>
                                        ))}
                                      </SelectGroup>
                                    </SelectContent>
                                  </Select>

                                  {!isCondChanged && (
                                    <StepValueInput
                                      point={condPt}
                                      mode="condition"
                                      value={cond.value}
                                      onChange={(val) => updateCond({ ...cond, value: val })}
                                    />
                                  )}
                                </div>
                              </div>
                            ))}
                        </div>
                      )
                    })}
                  </div>
                )}
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <Field>
                  <FormFieldLabel required>Timeout</FormFieldLabel>
                  <DelayDurationInput
                    durationSec={draft.duration_sec ?? 30}
                    onChange={(nextSec) =>
                      onDraftChange((prev) =>
                        prev ? { ...prev, duration_sec: nextSec } : prev
                      )
                    }
                  />
                </Field>

                <Field>
                  <FormFieldLabel required>
                    {t.automations.workflows.timeoutAction}
                  </FormFieldLabel>
                  <Select
                    value={draft.timeout_action ?? "stop"}
                    onValueChange={(v) =>
                      onDraftChange((prev) =>
                        prev ? { ...prev, timeout_action: v as WaitTimeoutAction } : prev
                      )
                    }
                  >
                    <SelectTrigger className="w-full">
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
                </Field>
              </div>
            </>
          )}

          {isAction && (
            <Field>
              <div className="flex items-center justify-between gap-3">
                <FieldLabel>{t.automations.workflows.continueOnError}</FieldLabel>
                <Switch
                  checked={Boolean(draft.continue_on_error)}
                  onCheckedChange={(checked) =>
                    onDraftChange((prev) =>
                      prev ? { ...prev, continue_on_error: checked } : prev
                    )
                  }
                  aria-label={t.automations.workflows.continueOnError}
                />
              </div>
            </Field>
          )}
        </FieldGroup>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {t.common.cancel}
          </Button>
          <Button type="button" disabled={isCompactStepIncomplete(draft)} onClick={onSave}>
            {t.common.save}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

interface WorkflowStepNodeProps {
  step: FlowStepItem
  depth: number
  automationId?: string
  triggers?: AutomationTriggerItem[]
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  conditionDevices?: AutomationDeviceOption[]
  scenes: SceneItem[]
  disabled?: boolean
  collapsed?: boolean
  onCollapsedChange?: (next: boolean) => void
  activeStepId?: string
  remainingSec?: number
  stepStates?: Record<string, SceneStepState>
  isDragging?: boolean
  isOverlay?: boolean
  validationFocus?: ValidationFocus | null
  highlightedTargetKey?: string | null
  dragHandleProps?: React.HTMLAttributes<HTMLDivElement>
  onUpdate: (next: FlowStepItem) => void
  onRemove: () => void
}

function SortableBranchItem({
  id,
  disabled,
  className,
  children,
}: {
  id: string
  disabled?: boolean
  className?: string
  children: (headerDragProps: React.HTMLAttributes<HTMLDivElement>) => React.ReactNode
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id, disabled })
  const style: React.CSSProperties = {
    transform: CSS.Translate.toString(transform),
    transition,
  }

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={cn(className, isDragging && "pointer-events-none opacity-40")}
    >
      {children({ ...attributes, ...listeners })}
    </div>
  )
}

export function WorkflowStepNode({
  step,
  depth,
  automationId,
  triggers = [],
  ioPoints,
  devices,
  conditionDevices,
  scenes,
  disabled = false,
  collapsed,
  onCollapsedChange,
  activeStepId,
  remainingSec,
  stepStates,
  isDragging = false,
  isOverlay = false,
  validationFocus,
  highlightedTargetKey,
  dragHandleProps,
  onUpdate,
  onRemove,
}: WorkflowStepNodeProps) {
  const { t } = useI18n()
  const resolvedConditionDevices = conditionDevices ?? devices
  const { ioMap } = useHydratedIOPointMap(ioPoints)
  const { deviceMap } = useHydratedDeviceMap(devices)
  const { deviceMap: condDeviceMap } = useHydratedDeviceMap(resolvedConditionDevices)
  const [localCollapsed, setLocalCollapsed] = React.useState(false)
  const ifCollapsed = collapsed ?? localCollapsed
  const setIfCollapsed = React.useCallback(
    (next: boolean | ((prev: boolean) => boolean)) => {
      const resolved = typeof next === "function" ? next(ifCollapsed) : next
      if (onCollapsedChange) {
        onCollapsedChange(resolved)
      } else {
        setLocalCollapsed(resolved)
      }
    },
    [ifCollapsed, onCollapsedChange]
  )
  const [lastExpandNonce, setLastExpandNonce] = React.useState<number | null>(null)
  const [editOpen, setEditOpen] = React.useState(false)
  const [draft, setDraft] = React.useState<FlowStepItem | null>(null)
  const [activeBranchId, setActiveBranchId] = React.useState<string | null>(null)
  const branchSensors = useWorkflowDndSensors()

  if (
    validationFocus &&
    validationFocus.nonce !== lastExpandNonce &&
    validationFocus.expandIfIds.includes(step.id)
  ) {
    setLastExpandNonce(validationFocus.nonce)
    if (ifCollapsed) {
      setIfCollapsed(false)
    }
  }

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

  const resolvePointForCondition = (cond: ConditionItem) => {
    const condIsDev = cond.type === "device"
    const dev = condIsDev && cond.target_id ? condDeviceMap.get(cond.target_id) : undefined
    const devPt = dev
      ? (cond.point_id ? dev.points.find((p) => p.id === cond.point_id) : undefined) ??
        getDefaultDevicePoint(dev, "condition")
      : undefined
    return condIsDev ? devPt : cond.target_id ? ioMap.get(cond.target_id) : undefined
  }

  const isDevice = step.type === "device_control"
  const isScene = step.type === "run_scene" || step.type === "stop_scene"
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
  const matchedScene =
    isScene && step.target_id ? scenes.find((sc) => sc.id === step.target_id) : undefined

  const enrichConditionForDisplay = (c: ConditionItem): ConditionItem => {
    const pt = resolvePointForCondition(c)
    return {
      ...c,
      target: pt
        ? {
            id: pt.id,
            name: pt.name,
            role: pt.role,
            data_type: pt.data_type,
            unit: pt.unit,
            config: pt.config,
          }
        : c.target,
    }
  }

  const formatStepBrief = (s: FlowStepItem): string => {
    if (s.type === "wait_for_condition") {
      const joiner =
        s.condition_logic === "or"
          ? ` ${t.automations.workflows.logicOr.toLowerCase()} `
          : ` ${t.automations.workflows.logicAnd.toLowerCase()} `
      const conds = (s.conditions ?? [])
        .map((c) => formatConditionSummary(enrichConditionForDisplay(c), t, triggers))
        .join(joiner)
      return conds
        ? `${t.automations.workflows.stepTypes.wait_for_condition}: ${conds}`
        : t.automations.workflows.stepTypes.wait_for_condition
    }
    if (s.type === "if") {
      const firstBr = s.branches?.[0]
      const joiner =
        firstBr?.condition_logic === "or"
          ? ` ${t.automations.workflows.logicOr.toLowerCase()} `
          : ` ${t.automations.workflows.logicAnd.toLowerCase()} `
      const conds = (firstBr?.conditions ?? [])
        .map((c) => formatConditionSummary(enrichConditionForDisplay(c), t, triggers))
        .join(joiner)
      return conds
        ? `${t.automations.workflows.ifBranch} (${conds})`
        : t.automations.workflows.ifBranch
    }
    const sIsDev = s.type === "device_control"
    const sIsScene = s.type === "run_scene" || s.type === "stop_scene"
    const sDev = sIsDev && s.target_id ? deviceMap.get(s.target_id) : undefined
    const sDevPt = sDev
      ? (s.point_id ? sDev.points.find((p) => p.id === s.point_id) : undefined) ??
        getDefaultDevicePoint(sDev, "action")
      : undefined
    const sPt = sIsDev ? sDevPt : s.target_id ? ioMap.get(s.target_id) : undefined
    const sScene = sIsScene && s.target_id ? scenes.find((sc) => sc.id === s.target_id) : undefined
    const displayStep: ActionItem = {
      type: s.type as ActionItem["type"],
      target_id: s.target_id,
      point_id: s.point_id,
      device: s.device,
      target: sPt
        ? {
            id: sPt.id,
            name: sPt.name,
            role: sPt.role,
            data_type: sPt.data_type,
            unit: sPt.unit,
            config: sPt.config,
          }
        : s.target,
      scene: sScene ? { id: sScene.id, name: sScene.name } : s.scene,
      value: s.value,
      duration_sec: s.duration_sec,
      continue_on_error: s.continue_on_error,
    }
    return formatActionSummary(displayStep, t)
  }

  const isCompactStep = isCompactFlowStepType(step.type)

  const stepIconBox = (
    <div
      title={stepTypeLabel}
      className={cn(
        "relative flex size-8 shrink-0 items-center justify-center rounded-lg",
        getStepIconToneClass(step.type),
        stepStatus === "failed" && "bg-destructive/15 text-destructive",
        stepStatus === "stopped" && "bg-secondary text-secondary-foreground"
      )}
    >
      {isStepRunning && <span aria-hidden className="step-icon-ring" />}
      {renderIcon()}
    </div>
  )

  const stepStatusBadge = stepStatus ? (
    <Badge
      variant="outline"
      className={cn("font-medium", STEP_BADGE_STYLES[stepStatus])}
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
  ) : null

  const stepErrorBanner = stepError && (
    <div className="flex items-start gap-2 rounded-md border border-destructive/30 bg-destructive/10 p-3 text-xs text-destructive">
      <AlertCircle className="mt-0.5 size-4 shrink-0" />
      <div className="min-w-0 flex-1">
        <div className="font-medium">{stepError.title}</div>
        {stepError.detail && (
          <div className="mt-0.5 break-words text-destructive/85">
            {stepError.detail}
          </div>
        )}
      </div>
    </div>
  )

  if (isCompactStep) {
    const incomplete = isCompactStepIncomplete(step)
    let summary = stepTypeLabel
    let waitTimeoutBadge: string | null = null

    if (step.type === "wait_for_condition") {
      if (!incomplete && step.conditions && step.conditions.length > 0) {
        const joiner =
          step.condition_logic === "or"
            ? ` ${t.automations.workflows.logicOr} `
            : ` ${t.automations.workflows.logicAnd} `
        const condSummary = step.conditions
          .map((c) => {
            const pt = resolvePointForCondition(c)
            const enriched: ConditionItem = {
              ...c,
              target: pt
                ? {
                    id: pt.id,
                    name: pt.name,
                    role: pt.role,
                    data_type: pt.data_type,
                    unit: pt.unit,
                    config: pt.config,
                  }
                : c.target,
            }
            return formatConditionSummary(enriched, t, triggers)
          })
          .join(joiner)
        summary = `${stepTypeLabel}: ${condSummary}`
        const timeoutText = formatDurationHuman(step.duration_sec ?? 30, t)
        const actionText =
          step.timeout_action === "continue"
            ? t.automations.workflows.timeoutContinue
            : t.automations.workflows.timeoutStop
        waitTimeoutBadge = `${timeoutText} · ${actionText}`
      }
    } else if (!incomplete) {
      const displayStep: ActionItem = {
        type: step.type as ActionItem["type"],
        target_id: step.target_id,
        point_id: step.point_id,
        device: step.device,
        target: selectedPt
          ? {
              id: selectedPt.id,
              name: selectedPt.name,
              role: selectedPt.role,
              data_type: selectedPt.data_type,
              unit: selectedPt.unit,
              config: selectedPt.config,
            }
          : step.target,
        scene: matchedScene ? { id: matchedScene.id, name: matchedScene.name } : step.scene,
        value: step.value,
        duration_sec: step.duration_sec,
        continue_on_error: step.continue_on_error,
      }
      summary = formatActionSummary(displayStep, t)
    }

    return (
      <>
        <div
          role={isOverlay || disabled ? undefined : "button"}
          tabIndex={isOverlay || disabled ? undefined : 0}
          data-validation-id={isOverlay ? undefined : `step-${step.id}`}
          onClick={
            isOverlay || disabled
              ? undefined
              : () => {
                  setDraft({ ...step })
                  setEditOpen(true)
                }
          }
          onKeyDown={
            isOverlay || disabled
              ? undefined
              : (e) => {
                  if (e.target !== e.currentTarget) return
                  if (e.key === "Enter" || e.key === " ") {
                    e.preventDefault()
                    setDraft({ ...step })
                    setEditOpen(true)
                  }
                }
          }
          {...(disabled || isOverlay ? {} : dragHandleProps)}
          className={cn(
            "flex flex-col gap-2 rounded-lg border border-border/70 bg-card p-3 text-sm transition-colors",
            isOverlay
              ? "cursor-grabbing shadow-lg ring-1 ring-primary/20 select-none"
              : isDragging
                ? "pointer-events-none opacity-40"
                : !disabled &&
                  "cursor-grab select-none hover:border-primary/40 hover:bg-muted/30 active:cursor-grabbing",
            incomplete && "border-destructive/50 bg-destructive/5",
            isStepRunning && "border-primary/50",
            stepStatus === "failed" && "border-destructive/50",
            !isOverlay &&
              highlightedTargetKey === `step-${step.id}` &&
              "ring-2 ring-inset ring-destructive/70"
          )}
        >
          <div className="flex items-center gap-3">
            {stepIconBox}

            <div className="flex min-w-0 flex-1 items-center gap-2 text-left">
              <span className={cn("min-w-0 truncate", incomplete && "text-destructive")}>
                {summary}
              </span>
              {waitTimeoutBadge && (
                <Badge
                  variant="secondary"
                  className="shrink-0 font-normal tabular-nums"
                >
                  {waitTimeoutBadge}
                </Badge>
              )}
              {step.continue_on_error && (
                <Badge
                  variant="secondary"
                  className="shrink-0 font-normal"
                >
                  {t.automations.workflows.continueOnError}
                </Badge>
              )}
            </div>

            <div className="flex shrink-0 items-center gap-1">
              {stepStatusBadge}
              {!disabled && (
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                  aria-label={t.common.delete}
                  onClick={(e) => {
                    e.stopPropagation()
                    onRemove()
                  }}
                >
                  <Trash2 />
                </Button>
              )}
            </div>
          </div>

          {stepErrorBanner}
        </div>

        {!isOverlay && (
          <WorkflowStepEditDialog
            open={editOpen}
            onOpenChange={setEditOpen}
            draft={draft}
            onDraftChange={setDraft}
            onSave={() => {
              if (!draft || isCompactStepIncomplete(draft)) return
              onUpdate(draft)
              setEditOpen(false)
            }}
            automationId={automationId}
            ioPoints={ioPoints}
            devices={devices}
            conditionDevices={resolvedConditionDevices}
            scenes={scenes}
          />
        )}
      </>
    )
  }

  const branches = step.branches ?? []
  const activeBranchIdx = activeBranchId
    ? branches.findIndex((b) => b.id === activeBranchId)
    : -1
  const activeBranch = activeBranchIdx >= 0 ? branches[activeBranchIdx] : null

  const handleBranchDragStart = (event: DragStartEvent) => {
    setActiveBranchId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleBranchDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveBranchId(null)
    if (!over || active.id === over.id) return
    const oldIndex = branches.findIndex((b) => b.id === active.id)
    const newIndex = branches.findIndex((b) => b.id === over.id)
    if (oldIndex < 0 || newIndex < 0) return
    onUpdate({ ...step, branches: arrayMove(branches, oldIndex, newIndex) })
  }

  const renderBranchBody = (
    br: FlowBranchItem,
    bIdx: number,
    headerDragProps?: React.HTMLAttributes<HTMLDivElement>,
    branchOverlay = false
  ) => {
    const branchTrailing =
      !disabled && bIdx > 0 ? (
        <Button
          type="button"
          size="icon"
          variant="ghost"
          className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
          aria-label={t.common.delete}
          onClick={() =>
            onUpdate({
              ...step,
              branches: branches.filter((_, i) => i !== bIdx),
            })
          }
        >
          <Trash2 />
        </Button>
      ) : null

    return (
      <div className="flex flex-col gap-3 border-l-2 border-(--chart-auto)/60 pl-3">
        <WorkflowConditionList
          conditions={br.conditions}
          conditionLogic={(br.condition_logic as ConditionLogic) ?? "and"}
          onLogicChange={(logic) =>
            onUpdate({
              ...step,
              branches: branches.map((item, i) =>
                i === bIdx ? { ...item, condition_logic: logic } : item
              ),
            })
          }
          onChange={(nextConds) =>
            onUpdate({
              ...step,
              branches: branches.map((item, i) =>
                i === bIdx ? { ...item, conditions: nextConds } : item
              ),
            })
          }
          triggers={triggers}
          allowTrigger
          ioPoints={ioPoints}
          devices={resolvedConditionDevices}
          allowTimeRange
          disabled={disabled}
          isOverlay={branchOverlay}
          branchId={branchOverlay ? undefined : br.id}
          highlightedTargetKey={branchOverlay ? null : highlightedTargetKey}
          headerDragProps={
            !branchOverlay && !disabled && branches.length > 1
              ? headerDragProps
              : undefined
          }
          headerLeading={
            <Badge
              variant="outline"
              className="border-(--chart-auto)/30 bg-(--chart-auto)/10 font-semibold text-(--chart-auto)"
            >
              {bIdx === 0
                ? t.automations.workflows.ifBranch
                : t.automations.workflows.elseIfBranch}
            </Badge>
          }
          headerTrailing={branchTrailing}
          addButtonPlacement="header"
        />

        <WorkflowTimeline
          steps={br.steps}
          depth={depth + 1}
          automationId={automationId}
          triggers={triggers}
          ioPoints={ioPoints}
          devices={devices}
          conditionDevices={resolvedConditionDevices}
          scenes={scenes}
          disabled={disabled}
          isOverlay={branchOverlay}
          activeStepId={activeStepId}
          remainingSec={remainingSec}
          stepStates={stepStates}
          validationFocus={branchOverlay ? null : validationFocus}
          highlightedTargetKey={branchOverlay ? null : highlightedTargetKey}
          headerLeading={
            <Badge
              variant="secondary"
              className="bg-primary/12 font-semibold text-primary"
            >
              {t.automations.workflows.thenBranch}
            </Badge>
          }
          addButtonPlacement="header"
          onChange={(nextSteps) =>
            onUpdate({
              ...step,
              branches: branches.map((item, i) =>
                i === bIdx ? { ...item, steps: nextSteps } : item
              ),
            })
          }
        />
      </div>
    )
  }

  return (
    <>
      <Card
        size="sm"
        data-validation-id={isOverlay ? undefined : `step-${step.id}`}
        className={cn(
          "transition-shadow",
          isOverlay
            ? "pointer-events-none cursor-grabbing shadow-lg ring-1 ring-primary/20 select-none"
            : isDragging && "pointer-events-none opacity-40",
          isStepRunning && "ring-2 ring-primary/60",
          stepStatus === "failed" && "ring-2 ring-destructive/60",
          !isOverlay &&
            highlightedTargetKey === `step-${step.id}` &&
            "ring-2 ring-destructive/70"
        )}
      >
        <CardHeader
          {...(disabled || isOverlay ? {} : dragHandleProps)}
          className={cn(
            "items-center",
            !disabled && !isOverlay && "cursor-grab select-none active:cursor-grabbing"
          )}
        >
          <div className="flex min-w-0 flex-wrap items-center gap-2.5">
            <CardTitle className="flex items-center gap-2.5 text-sm">
              {stepIconBox}
              <span className="truncate">{t.automations.rules.conditions}</span>
            </CardTitle>

            <Button
              type="button"
              variant="outline"
              className="border-dashed text-muted-foreground hover:text-foreground"
              onClick={() => setIfCollapsed((prev) => !prev)}
            >
              {ifCollapsed ? (
                <>
                  <ChevronDown data-icon="inline-start" />
                  <span>{t.automations.workflows.expand}</span>
                </>
              ) : (
                <>
                  <ChevronUp data-icon="inline-start" />
                  <span>{t.automations.workflows.collapse}</span>
                </>
              )}
            </Button>
          </div>

          <CardAction className="flex flex-wrap items-center justify-end gap-1 self-center">
            {stepStatusBadge}

            {!disabled && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => {
                    const newBr: FlowBranchItem = {
                      id: newLocalId(),
                      condition_logic: "and",
                      conditions: [],
                      steps: [],
                    }
                    setIfCollapsed(false)
                    onUpdate({ ...step, branches: [...branches, newBr] })
                  }}
                >
                  <Plus data-icon="inline-start" />
                  <span>{t.automations.workflows.addElseIf}</span>
                </Button>

                {step.else_steps === undefined && (
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setIfCollapsed(false)
                      onUpdate({ ...step, else_steps: [] })
                    }}
                  >
                    <Plus data-icon="inline-start" />
                    <span>{t.automations.workflows.addElse}</span>
                  </Button>
                )}

                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                  aria-label={t.common.delete}
                  onClick={onRemove}
                >
                  <Trash2 />
                </Button>
              </>
            )}
          </CardAction>
        </CardHeader>

        <CardContent className="flex flex-col gap-3">
          {ifCollapsed ? (
            <button
              type="button"
              onClick={() => setIfCollapsed(false)}
              className="flex w-full flex-col gap-2 rounded-lg bg-muted/30 p-3 text-left text-sm transition-colors hover:bg-muted/50"
            >
              {branches.map((br, bIdx) => {
                const label =
                  bIdx === 0
                    ? t.automations.workflows.ifBranch
                    : t.automations.workflows.elseIfBranch
                const joiner =
                  br.condition_logic === "or"
                    ? ` ${t.automations.workflows.logicOr.toLowerCase()} `
                    : ` ${t.automations.workflows.logicAnd.toLowerCase()} `
                const condText =
                  br.conditions.length > 0
                    ? br.conditions
                        .map((c) => formatConditionSummary(enrichConditionForDisplay(c), t, triggers))
                        .join(joiner)
                    : t.automations.workflows.emptyConditions
                const stepsText =
                  br.steps.length > 0
                    ? br.steps.map(formatStepBrief).join(", ")
                    : t.automations.workflows.emptySteps

                return (
                  <div
                    key={br.id}
                    className={cn(
                      "flex flex-col gap-1",
                      bIdx > 0 && "border-t border-border/60 pt-2"
                    )}
                  >
                    <div className="leading-relaxed">
                      <span className="mr-1.5 inline-flex rounded bg-(--chart-auto)/12 px-1.5 py-0.5 text-xs font-medium text-(--chart-auto)">
                        {label}
                      </span>
                      <span className="text-foreground">{condText}</span>
                    </div>
                    <div className="leading-relaxed">
                      <span className="mr-1.5 inline-flex rounded bg-primary/12 px-1.5 py-0.5 text-xs font-medium text-primary">
                        {t.automations.workflows.thenBranch}
                      </span>
                      <span className="text-foreground">{stepsText}</span>
                    </div>
                  </div>
                )
              })}

              {step.else_steps !== undefined && (
                <div className="border-t border-border/60 pt-2 leading-relaxed">
                  <span className="mr-1.5 inline-flex rounded bg-(--status-warning)/15 px-1.5 py-0.5 text-xs font-medium text-(--status-warning)">
                    {t.automations.workflows.elseBranch}
                  </span>
                  <span className="text-foreground">
                    {step.else_steps.length > 0
                      ? step.else_steps.map(formatStepBrief).join(", ")
                      : t.automations.workflows.emptySteps}
                  </span>
                </div>
              )}
            </button>
          ) : (
            <>
              {isOverlay ? (
                <div className="flex flex-col gap-3">
                  {branches.map((br, bIdx) => (
                    <div key={br.id} className={cn(bIdx > 0 && "border-t pt-3")}>
                      {renderBranchBody(br, bIdx, undefined, true)}
                    </div>
                  ))}
                </div>
              ) : (
                <DndContext
                  sensors={branchSensors}
                  collisionDetection={closestCenter}
                  onDragStart={handleBranchDragStart}
                  onDragEnd={handleBranchDragEnd}
                  onDragCancel={() => setActiveBranchId(null)}
                >
                  <SortableContext
                    items={branches.map((b) => b.id)}
                    strategy={verticalListSortingStrategy}
                  >
                    <div className="flex flex-col gap-3">
                      {branches.map((br, bIdx) => (
                        <SortableBranchItem
                          key={br.id}
                          id={br.id}
                          disabled={disabled || branches.length < 2}
                          className={cn(bIdx > 0 && "border-t pt-3")}
                        >
                          {(headerDragProps) => renderBranchBody(br, bIdx, headerDragProps)}
                        </SortableBranchItem>
                      ))}
                    </div>
                  </SortableContext>

                  {typeof document !== "undefined" &&
                    createPortal(
                      <DragOverlay>
                        {activeBranch && activeBranchIdx >= 0 ? (
                          <div className="pointer-events-none cursor-grabbing rounded-xl bg-card p-3 shadow-lg ring-1 ring-primary/20 select-none">
                            {renderBranchBody(activeBranch, activeBranchIdx, undefined, true)}
                          </div>
                        ) : null}
                      </DragOverlay>,
                      document.body
                    )}
                </DndContext>
              )}

              {step.else_steps !== undefined && (
                <div className="border-t pt-3">
                  <div className="flex flex-col gap-3 border-l-2 border-(--status-warning)/60 pl-3">
                    <div className="flex items-center justify-between gap-2">
                      <Badge
                        variant="outline"
                        className="border-(--status-warning)/30 bg-(--status-warning)/10 font-semibold text-(--status-warning)"
                      >
                        {t.automations.workflows.elseBranch}
                      </Badge>

                      {!disabled && (
                        <div className="flex shrink-0 items-center gap-1">
                          <AddActionButton
                            depth={depth + 1}
                            automationId={automationId}
                            triggers={triggers}
                            ioPoints={ioPoints}
                            devices={devices}
                            conditionDevices={resolvedConditionDevices}
                            scenes={scenes}
                            onAdd={(newStep) =>
                              onUpdate({
                                ...step,
                                else_steps: [...(step.else_steps ?? []), newStep],
                              })
                            }
                          />
                          <Button
                            type="button"
                            size="icon"
                            variant="ghost"
                            className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                            aria-label={t.common.delete}
                            onClick={() => onUpdate({ ...step, else_steps: undefined })}
                          >
                            <Trash2 />
                          </Button>
                        </div>
                      )}
                    </div>

                    <WorkflowTimeline
                      steps={step.else_steps}
                      depth={depth + 1}
                      automationId={automationId}
                      triggers={triggers}
                      ioPoints={ioPoints}
                      devices={devices}
                      conditionDevices={resolvedConditionDevices}
                      scenes={scenes}
                      disabled={disabled}
                      isOverlay={isOverlay}
                      activeStepId={activeStepId}
                      remainingSec={remainingSec}
                      stepStates={stepStates}
                      validationFocus={isOverlay ? null : validationFocus}
                      highlightedTargetKey={isOverlay ? null : highlightedTargetKey}
                      addButtonPlacement="none"
                      onChange={(nextSteps) => onUpdate({ ...step, else_steps: nextSteps })}
                    />
                  </div>
                </div>
              )}
            </>
          )}

          {stepErrorBanner}
        </CardContent>
      </Card>
  </>
  )
}
