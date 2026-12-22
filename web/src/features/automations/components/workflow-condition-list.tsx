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
import { Activity, Clock, Clock2Icon, Cpu, Plus, Trash2, Zap } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldGroup } from "@/components/ui/field"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { FormFieldLabel } from "@/shared/components/form-field"
import { formatConditionSummary } from "../lib/scene-status"
import { isDialogEnterSafe, useWorkflowDndSensors } from "../lib/workflow-helpers"
import type {
  AutomationDeviceOption,
  AutomationTriggerItem,
  ConditionItem,
  ConditionLogic,
  SimpleIOPoint,
} from "../types"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { useHydratedDeviceMap, useHydratedIOPointMap } from "./rule-step-cards"
import { IOPointCombobox } from "./rule-target-comboboxes"
import { ALL_WEEKDAYS, TOGGLE_ITEM_SELECTED_CLASS, WeekdayToggleGroup } from "./schedule-condition-fields"
import {
  getAllowedOperatorsForPoint,
  getDefaultValueForPoint,
  StepValueInput,
} from "./step-value-input"

export function isConditionIncomplete(
  cond: ConditionItem,
  triggers: AutomationTriggerItem[]
): boolean {
  if (!cond.type) return true
  if (cond.type === "device" || cond.type === "io_point") return !cond.target_id
  if (cond.type === "trigger") {
    return !cond.target_id || !triggers.some((tr) => tr.id === cond.target_id)
  }
  if (cond.type === "time_range") {
    return !cond.start_time || !cond.end_time
  }
  return false
}

interface WorkflowConditionListProps {
  conditions: ConditionItem[]
  conditionLogic: ConditionLogic
  onLogicChange: (next: ConditionLogic) => void
  onChange: (next: ConditionItem[]) => void
  triggers?: AutomationTriggerItem[]
  allowTrigger?: boolean
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  allowTimeRange?: boolean
  disabled?: boolean
  isOverlay?: boolean
  branchId?: string
  highlightedTargetKey?: string | null
  headerDragProps?: React.HTMLAttributes<HTMLDivElement>
  headerLeading?: React.ReactNode
  headerTrailing?: React.ReactNode
  addButtonPlacement?: "header" | "footer" | "none"
}

function ConditionRow({
  condType,
  summary,
  hasError,
  validationId,
  highlighted = false,
  disabled = false,
  isDragging = false,
  isOverlay = false,
  dragProps,
  onEdit,
  onRemove,
  deleteLabel,
}: {
  condType: string
  summary: string
  hasError: boolean
  validationId?: string
  highlighted?: boolean
  disabled?: boolean
  isDragging?: boolean
  isOverlay?: boolean
  dragProps?: React.HTMLAttributes<HTMLDivElement>
  onEdit?: () => void
  onRemove?: () => void
  deleteLabel: string
}) {
  const isTime = condType === "time_range"
  const isDevice = condType === "device"
  const isTriggerCond = condType === "trigger"

  return (
    <div
      role={isOverlay || disabled ? undefined : "button"}
      tabIndex={isOverlay || disabled ? undefined : 0}
      data-validation-id={isOverlay ? undefined : validationId}
      onClick={isOverlay || disabled ? undefined : onEdit}
      onKeyDown={
        isOverlay || disabled
          ? undefined
          : (e) => {
              if (e.target !== e.currentTarget) return
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault()
                onEdit?.()
              }
            }
      }
      {...(disabled ? {} : dragProps)}
      className={cn(
        "flex items-center gap-3 rounded-lg border border-border/70 bg-card p-3 text-sm transition-colors",
        isOverlay
          ? "cursor-grabbing shadow-lg ring-1 ring-primary/20 select-none"
          : isDragging
            ? "pointer-events-none opacity-40"
            : !disabled &&
              "cursor-grab select-none hover:border-primary/40 hover:bg-muted/30 active:cursor-grabbing",
        hasError && "border-destructive/50 bg-destructive/5",
        highlighted && "ring-2 ring-inset ring-destructive/70"
      )}
    >
      <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-(--chart-auto)/12 text-(--chart-auto)">
        {isTriggerCond ? (
          <Zap className="size-4" />
        ) : isTime ? (
          <Clock className="size-4" />
        ) : isDevice ? (
          <Cpu className="size-4" />
        ) : (
          <Activity className="size-4" />
        )}
      </div>

      <span className={cn("min-w-0 flex-1 truncate text-left", hasError && "text-destructive")}>
        {summary}
      </span>

      {!disabled && !isOverlay && (
        <Button
          type="button"
          size="icon"
          variant="ghost"
          className="shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
          aria-label={deleteLabel}
          onClick={(e) => {
            e.stopPropagation()
            onRemove?.()
          }}
        >
          <Trash2 />
        </Button>
      )}
    </div>
  )
}

function SortableConditionRow({
  id,
  condType,
  summary,
  hasError,
  validationId,
  highlighted,
  disabled,
  onEdit,
  onRemove,
  deleteLabel,
}: {
  id: string
  condType: string
  summary: string
  hasError: boolean
  validationId?: string
  highlighted: boolean
  disabled: boolean
  onEdit: () => void
  onRemove: () => void
  deleteLabel: string
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id, disabled })

  const style: React.CSSProperties = {
    transform: CSS.Translate.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style}>
      <ConditionRow
        condType={condType}
        summary={summary}
        hasError={hasError}
        validationId={validationId}
        highlighted={highlighted}
        disabled={disabled}
        isDragging={isDragging}
        dragProps={{ ...attributes, ...listeners }}
        onEdit={onEdit}
        onRemove={onRemove}
        deleteLabel={deleteLabel}
      />
    </div>
  )
}

export function WorkflowConditionList({
  conditions,
  conditionLogic,
  onLogicChange,
  onChange,
  triggers = [],
  allowTrigger = false,
  ioPoints,
  devices,
  allowTimeRange = true,
  disabled = false,
  isOverlay = false,
  branchId,
  highlightedTargetKey,
  headerDragProps,
  headerLeading,
  headerTrailing,
  addButtonPlacement = "footer",
}: WorkflowConditionListProps) {
  const { t } = useI18n()
  const { ioMap, handleHydratePoint } = useHydratedIOPointMap(ioPoints)
  const { deviceMap, handleHydrateDevice } = useHydratedDeviceMap(devices)
  const [dialogOpen, setDialogOpen] = React.useState(false)
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [draft, setDraft] = React.useState<ConditionItem | null>(null)
  const [activeId, setActiveId] = React.useState<string | null>(null)
  const sensors = useWorkflowDndSensors()

  const [idState, setIdState] = React.useState(() => ({
    ids: conditions.map((_, i) => `cond-init-${i}`),
    seq: 0,
  }))
  if (idState.ids.length !== conditions.length) {
    let seq = idState.seq
    const ids = conditions.map((_, i) => idState.ids[i] ?? `cond-${++seq}`)
    setIdState({ ids, seq })
  }
  const itemIds = idState.ids

  const ioValueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  const openAddDialog = () => {
    if (disabled) return
    setEditingIdx(null)
    setDraft({ type: "" })
    setDialogOpen(true)
  }

  const openEditDialog = (idx: number) => {
    if (disabled) return
    const item = conditions[idx]
    if (!item) return
    setEditingIdx(idx)
    setDraft({ ...item })
    setDialogOpen(true)
  }

  const handleSaveDraft = () => {
    if (!draft || isConditionIncomplete(draft, triggers)) return
    if (editingIdx === null) {
      onChange([...conditions, draft])
    } else {
      onChange(conditions.map((item, i) => (i === editingIdx ? draft : item)))
    }
    setDialogOpen(false)
  }

  const resolvePointForCond = (cond: ConditionItem) => {
    const isDevice = cond.type === "device"
    const selectedDev = isDevice && cond.target_id ? deviceMap.get(cond.target_id) : undefined
    const resolvedDevPoint = selectedDev
      ? (cond.point_id ? selectedDev.points.find((p) => p.id === cond.point_id) : undefined) ??
        getDefaultDevicePoint(selectedDev, "condition")
      : undefined
    return isDevice
      ? resolvedDevPoint
      : cond.target_id
        ? ioMap.get(cond.target_id)
        : undefined
  }

  const getConditionDisplay = (cond: ConditionItem) => {
    const condType = cond.type ?? "io_point"
    const isTriggerCond = condType === "trigger"
    const isTriggerMissing = Boolean(
      isTriggerCond &&
        cond.target_id &&
        !triggers.some((tr) => tr.id === cond.target_id)
    )
    const incomplete = isConditionIncomplete(cond, triggers)
    const selectedPt = resolvePointForCond(cond)
    const displayCond: ConditionItem = {
      ...cond,
      target: selectedPt
        ? {
            id: selectedPt.id,
            name: selectedPt.name,
            role: selectedPt.role,
            data_type: selectedPt.data_type,
            unit: selectedPt.unit,
            config: selectedPt.config,
          }
        : cond.target,
    }
    const summary = isTriggerMissing
      ? t.automations.workflows.triggerMissing
      : incomplete
        ? t.automations.rules.selectConditionType
        : formatConditionSummary(displayCond, t, triggers)
    return {
      condType,
      summary,
      hasError: incomplete || isTriggerMissing,
    }
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveId(null)
    if (!over || active.id === over.id) return
    const oldIndex = itemIds.indexOf(String(active.id))
    const newIndex = itemIds.indexOf(String(over.id))
    if (oldIndex < 0 || newIndex < 0) return
    setIdState((prev) => ({ ...prev, ids: arrayMove(prev.ids, oldIndex, newIndex) }))
    onChange(arrayMove(conditions, oldIndex, newIndex))
  }

  const activeIdx = activeId ? itemIds.indexOf(activeId) : -1
  const activeCond = activeIdx >= 0 ? conditions[activeIdx] : null

  const showHeaderAdd = addButtonPlacement === "header" && !disabled
  const hasHeader = Boolean(
    headerLeading || conditions.length >= 2 || headerTrailing || showHeaderAdd
  )

  return (
    <div className="flex flex-col gap-2">
      {hasHeader && (
        <div
          {...headerDragProps}
          className={cn(
            "flex flex-wrap items-center justify-between gap-2",
            headerDragProps && "cursor-grab select-none active:cursor-grabbing"
          )}
        >
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            {headerLeading}
            {conditions.length >= 2 && (
              <ToggleGroup
                type="single"
                variant="outline"
                spacing={0}
                disabled={disabled}
                value={conditionLogic}
                onValueChange={(val) => {
                  if (val === "and" || val === "or") onLogicChange(val)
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

          {(showHeaderAdd || headerTrailing) && (
            <div className="flex shrink-0 items-center gap-1">
              {showHeaderAdd && (
                <Button type="button" variant="outline" onClick={openAddDialog}>
                  <Plus data-icon="inline-start" />
                  <span>{t.automations.workflows.addConditionShort}</span>
                </Button>
              )}
              {headerTrailing}
            </div>
          )}
        </div>
      )}

      {conditions.length === 0 ? (
        <div
          data-validation-id={branchId ? `branch-${branchId}` : undefined}
          className={cn(
            "rounded-lg border border-dashed p-3 text-center text-sm text-muted-foreground transition-shadow",
            branchId &&
              highlightedTargetKey === `branch-${branchId}` &&
              "border-destructive ring-2 ring-destructive/70"
          )}
        >
          {t.automations.workflows.emptyConditions}
        </div>
      ) : isOverlay ? (
        <div className="flex flex-col gap-2">
          {conditions.map((cond, idx) => {
            const { condType, summary, hasError } = getConditionDisplay(cond)
            return (
              <ConditionRow
                key={idx}
                condType={condType}
                summary={summary}
                hasError={hasError}
                disabled={disabled}
                deleteLabel={t.common.delete}
              />
            )
          })}
        </div>
      ) : (
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragStart={handleDragStart}
          onDragEnd={handleDragEnd}
          onDragCancel={() => setActiveId(null)}
        >
          <SortableContext items={itemIds} strategy={verticalListSortingStrategy}>
            <div className="flex flex-col gap-2">
              {conditions.map((cond, idx) => {
                const itemId = itemIds[idx] ?? `cond-fallback-${idx}`
                const condValidationId = branchId ? `cond-${branchId}-${idx}` : undefined
                const { condType, summary, hasError } = getConditionDisplay(cond)

                return (
                  <SortableConditionRow
                    key={itemId}
                    id={itemId}
                    condType={condType}
                    summary={summary}
                    hasError={hasError}
                    validationId={condValidationId}
                    highlighted={Boolean(
                      condValidationId && highlightedTargetKey === condValidationId
                    )}
                    disabled={disabled}
                    onEdit={() => openEditDialog(idx)}
                    onRemove={() => {
                      setIdState((prev) => ({
                        ...prev,
                        ids: prev.ids.filter((_, i) => i !== idx),
                      }))
                      onChange(conditions.filter((_, i) => i !== idx))
                    }}
                    deleteLabel={t.common.delete}
                  />
                )
              })}
            </div>
          </SortableContext>

          {typeof document !== "undefined" &&
            createPortal(
              <DragOverlay>
                {activeCond ? (
                  <ConditionRow
                    {...getConditionDisplay(activeCond)}
                    disabled={disabled}
                    isOverlay
                    deleteLabel={t.common.delete}
                  />
                ) : null}
              </DragOverlay>,
              document.body
            )}
        </DndContext>
      )}

      {!disabled && addButtonPlacement === "footer" && (
        <div className="flex justify-end">
          <Button type="button" variant="outline" onClick={openAddDialog}>
            <Plus data-icon="inline-start" />
            <span>{t.automations.workflows.addConditionShort}</span>
          </Button>
        </div>
      )}

      <ConditionEditDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        isEdit={editingIdx !== null}
        draft={draft}
        onDraftChange={setDraft}
        onSave={handleSaveDraft}
        triggers={triggers}
        allowTrigger={allowTrigger}
        allowTimeRange={allowTimeRange}
        ioPoints={ioPoints}
        devices={devices}
        ioMap={ioMap}
        deviceMap={deviceMap}
        onHydratePoint={handleHydratePoint}
        onHydrateDevice={handleHydrateDevice}
        ioValueLabels={ioValueLabels}
      />
    </div>
  )
}

export function ConditionEditDialog({
  open,
  onOpenChange,
  isEdit,
  draft,
  onDraftChange,
  onSave,
  triggers,
  allowTrigger,
  allowTimeRange,
  ioPoints,
  devices,
  ioMap,
  deviceMap,
  onHydratePoint,
  onHydrateDevice,
  ioValueLabels,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  isEdit: boolean
  draft: ConditionItem | null
  onDraftChange: React.Dispatch<React.SetStateAction<ConditionItem | null>>
  onSave: () => void
  triggers: AutomationTriggerItem[]
  allowTrigger: boolean
  allowTimeRange: boolean
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  ioMap: Map<string, SimpleIOPoint>
  deviceMap: Map<string, AutomationDeviceOption>
  onHydratePoint: (pt: SimpleIOPoint) => void
  onHydrateDevice: (dev: AutomationDeviceOption) => void
  ioValueLabels: {
    on: string
    off: string
    alarmActive: string
    alarmInactive: string
  }
}) {
  const { t } = useI18n()
  if (!draft) return null

  const condType = draft.type ?? ""
  const isTime = condType === "time_range"
  const isDevice = condType === "device"
  const isTriggerCond = condType === "trigger"
  const isTriggerMissing = Boolean(
    isTriggerCond &&
      draft.target_id &&
      !triggers.some((tr) => tr.id === draft.target_id)
  )
  const selectedDev = isDevice && draft.target_id ? deviceMap.get(draft.target_id) : undefined
  const resolvedDevPoint = selectedDev
    ? (draft.point_id ? selectedDev.points.find((p) => p.id === draft.point_id) : undefined) ??
      getDefaultDevicePoint(selectedDev, "condition")
    : undefined
  const selectedPt = isDevice
    ? resolvedDevPoint
    : draft.target_id
      ? ioMap.get(draft.target_id)
      : undefined
  const isChanged = draft.operator === "changed"
  const currentOp = draft.operator ?? "eq"
  const allowedOps = getAllowedOperatorsForPoint(selectedPt)
  const displayOps = allowedOps.includes(currentOp)
    ? allowedOps
    : [currentOp, ...allowedOps]
  const opLabels: Record<NonNullable<ConditionItem["operator"]>, string> = {
    eq: "=",
    neq: "≠",
    gt: ">",
    gte: "≥",
    lt: "<",
    lte: "≤",
    changed: t.automations.rules.operatorChanged,
  }
  const triggerLabel = (trig: AutomationTriggerItem, idx: number) =>
    trig.name?.trim() ||
    t.automations.workflows.triggerDefaultName.replace("{{n}}", String(idx + 1))

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="sm:max-w-md"
        onKeyDown={(e) => {
          if (isDialogEnterSafe(e) && !isConditionIncomplete(draft, triggers)) {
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
          <DialogTitle>
            {isEdit ? t.common.edit : t.automations.rules.addCondition}
          </DialogTitle>
        </DialogHeader>

        <FieldGroup>
          <Field>
            <FormFieldLabel required>
              {t.automations.rules.selectConditionType}
            </FormFieldLabel>
            <Select
              value={condType}
              onValueChange={(nextType) => {
                onDraftChange(() => {
                  if (nextType === "trigger") {
                    return { type: "trigger", target_id: triggers[0]?.id ?? "" }
                  }
                  if (nextType === "time_range") {
                    return {
                      type: "time_range",
                      start_time: "08:00",
                      end_time: "18:00",
                      days: [...ALL_WEEKDAYS],
                    }
                  }
                  if (nextType === "device") {
                    return {
                      type: "device",
                      target_id: "",
                      operator: "eq",
                      value: true,
                    }
                  }
                  return {
                    type: "io_point",
                    target_id: "",
                    operator: "eq",
                    value: true,
                  }
                })
              }}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder={t.automations.rules.selectConditionType} />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  {allowTrigger && (
                    <SelectItem value="trigger">
                      {t.automations.rules.conditionTypes.trigger}
                    </SelectItem>
                  )}
                  <SelectItem value="device">
                    {t.automations.rules.conditionTypes.device}
                  </SelectItem>
                  <SelectItem value="io_point">
                    {t.automations.rules.conditionTypes.io_point}
                  </SelectItem>
                  {allowTimeRange && (
                    <SelectItem value="time_range">
                      {t.automations.rules.conditionTypes.time_range}
                    </SelectItem>
                  )}
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>

          {condType !== "" &&
            (isTriggerCond ? (
              <Field>
                <FormFieldLabel required>
                  {t.automations.rules.conditionTypes.trigger}
                </FormFieldLabel>
                <Select
                  value={isTriggerMissing ? "" : (draft.target_id ?? "")}
                  onValueChange={(val) =>
                    onDraftChange((prev) => (prev ? { ...prev, target_id: val } : prev))
                  }
                >
                  <SelectTrigger
                    className={cn(
                      "w-full",
                      isTriggerMissing && "border-destructive text-destructive"
                    )}
                  >
                    <SelectValue placeholder={t.automations.workflows.selectTrigger} />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {triggers.map((tr, trIdx) => (
                        <SelectItem key={tr.id} value={tr.id}>
                          {triggerLabel(tr, trIdx)}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
                {isTriggerMissing && (
                  <span className="text-xs text-destructive">
                    {t.automations.workflows.triggerMissing}
                  </span>
                )}
              </Field>
            ) : isTime ? (
              <Field>
                <FormFieldLabel required>
                  {t.automations.rules.conditionTypes.time_range}
                </FormFieldLabel>
                <div className="flex flex-col gap-2">
                  <div className="flex items-center gap-1.5">
                    <InputGroup className="min-w-0 flex-1">
                      <InputGroupInput
                        type="time"
                        value={draft.start_time ?? "08:00"}
                        onChange={(e) =>
                          onDraftChange((prev) =>
                            prev ? { ...prev, start_time: e.target.value } : prev
                          )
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
                        value={draft.end_time ?? "18:00"}
                        onChange={(e) =>
                          onDraftChange((prev) =>
                            prev ? { ...prev, end_time: e.target.value } : prev
                          )
                        }
                        className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden"
                      />
                      <InputGroupAddon>
                        <Clock2Icon className="size-4 text-muted-foreground" />
                      </InputGroupAddon>
                    </InputGroup>
                  </div>
                  <WeekdayToggleGroup
                    days={draft.days}
                    onChange={(nextDays) =>
                      onDraftChange((prev) => (prev ? { ...prev, days: nextDays } : prev))
                    }
                  />
                </div>
              </Field>
            ) : (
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
                        purpose="condition"
                        deviceId={draft.target_id}
                        pointId={draft.point_id}
                        fallbackDevice={draft.device}
                        initialDevices={devices}
                        deviceClassName="w-full min-w-0 flex-1"
                        pointClassName="w-full min-w-0 sm:w-36"
                        onHydrateDevice={onHydrateDevice}
                        onSelect={(dev, pt, isDefaultPrimary) =>
                          onDraftChange((prev) => {
                            if (!prev) return prev
                            const nextAllowed = getAllowedOperatorsForPoint(pt)
                            const prevOp = prev.operator ?? "eq"
                            return {
                              ...prev,
                              target_id: dev.id,
                              point_id: isDefaultPrimary || !pt ? undefined : pt.id,
                              device: { id: dev.id, name: dev.name },
                              target: pt ? { id: pt.id, name: pt.name } : undefined,
                              operator: nextAllowed.includes(prevOp) ? prevOp : "eq",
                              value: getDefaultValueForPoint(pt, "condition", ioValueLabels),
                            }
                          })
                        }
                      />
                    </div>
                  ) : (
                    <IOPointCombobox
                      value={draft.target_id}
                      fallbackTarget={draft.target}
                      initialItems={ioPoints}
                      onHydrate={onHydratePoint}
                      onSelect={(pt) =>
                        onDraftChange((prev) => {
                          if (!prev) return prev
                          const nextAllowed = getAllowedOperatorsForPoint(pt)
                          const prevOp = prev.operator ?? "eq"
                          return {
                            ...prev,
                            target_id: pt.id,
                            target: { id: pt.id, name: pt.name },
                            operator: nextAllowed.includes(prevOp) ? prevOp : "eq",
                            value: getDefaultValueForPoint(pt, "condition", ioValueLabels),
                          }
                        })
                      }
                    />
                  )}
                </Field>

                <Field>
                  <div className={isChanged ? "grid grid-cols-1 gap-2" : "grid grid-cols-2 gap-2"}>
                    <Select
                      value={draft.operator ?? "eq"}
                      onValueChange={(v) =>
                        onDraftChange((prev) =>
                          prev
                            ? { ...prev, operator: v as ConditionItem["operator"] }
                            : prev
                        )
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

                    {!isChanged && (
                      <StepValueInput
                        point={selectedPt}
                        mode="condition"
                        value={draft.value}
                        onChange={(val) =>
                          onDraftChange((prev) => (prev ? { ...prev, value: val } : prev))
                        }
                      />
                    )}
                  </div>
                </Field>
              </>
            ))}
        </FieldGroup>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {t.common.cancel}
          </Button>
          <Button
            type="button"
            disabled={isConditionIncomplete(draft, triggers)}
            onClick={onSave}
          >
            {t.common.save}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
