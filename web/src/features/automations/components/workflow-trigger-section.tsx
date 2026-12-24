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
  rectSortingStrategy,
  useSortable,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { Activity, CalendarClock, ChevronDown, ChevronUp, Cpu, Plus, Trash2 } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { FormFieldLabel } from "@/shared/components/form-field"
import { formatConditionSummary } from "../lib/scene-status"
import {
  isDialogEnterSafe,
  newLocalId,
  useWorkflowDndSensors,
} from "../lib/workflow-helpers"
import type {
  AutomationDeviceOption,
  AutomationTriggerItem,
  ConditionItem,
  ScheduleSpec,
  ServerTimeInfo,
  SimpleIOPoint,
} from "../types"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { useHydratedDeviceMap, useHydratedIOPointMap } from "./rule-step-cards"
import { IOPointCombobox } from "./rule-target-comboboxes"
import { ALL_WEEKDAYS, ScheduleConditionFields } from "./schedule-condition-fields"
import {
  getAllowedOperatorsForPoint,
  getDefaultValueForPoint,
  StepValueInput,
} from "./step-value-input"

function getTriggerScheduleSpec(trig: AutomationTriggerItem): ScheduleSpec {
  if (trig.schedule) return trig.schedule
  if (trig.value && typeof trig.value === "object") {
    return trig.value as ScheduleSpec
  }
  return { mode: "cron", time: "08:00" }
}

function isTriggerIncomplete(trig: AutomationTriggerItem): boolean {
  if (!trig.type) return true
  if (trig.type === "device" || trig.type === "io_point") return !trig.target_id
  if (trig.type === "schedule") {
    const spec = getTriggerScheduleSpec(trig)
    if (!spec.mode) return true
    if (spec.mode === "cron") return !spec.time
    if (spec.mode === "interval") return !spec.interval_sec || spec.interval_sec <= 0
    if (spec.mode === "once") return !spec.at
    return true
  }
  return true
}

interface WorkflowTriggerSectionProps {
  triggers: AutomationTriggerItem[]
  serverTime?: ServerTimeInfo | null
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  highlightedTargetKey?: string | null
  onChange: React.Dispatch<React.SetStateAction<AutomationTriggerItem[]>>
}

function TriggerRow({
  trig,
  trigName,
  summary,
  incomplete,
  highlighted = false,
  isDragging = false,
  isOverlay = false,
  dragProps,
  onEdit,
  onRemove,
  deleteLabel,
}: {
  trig: AutomationTriggerItem
  trigName: string
  summary: string
  incomplete: boolean
  highlighted?: boolean
  isDragging?: boolean
  isOverlay?: boolean
  dragProps?: React.HTMLAttributes<HTMLDivElement>
  onEdit?: () => void
  onRemove?: () => void
  deleteLabel: string
}) {
  const isSchedule = trig.type === "schedule"
  const isDevice = trig.type === "device"

  return (
    <div
      role={isOverlay ? undefined : "button"}
      tabIndex={isOverlay ? undefined : 0}
      data-validation-id={isOverlay ? undefined : `trigger-${trig.id}`}
      onClick={isOverlay ? undefined : onEdit}
      onKeyDown={
        isOverlay
          ? undefined
          : (e) => {
              if (e.target !== e.currentTarget) return
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault()
                onEdit?.()
              }
            }
      }
      {...dragProps}
      className={cn(
        "flex items-center gap-3 rounded-lg border border-border/70 bg-card p-3 text-sm transition-colors",
        isOverlay
          ? "cursor-grabbing shadow-lg ring-1 ring-primary/20 select-none"
          : isDragging
            ? "pointer-events-none opacity-40"
            : "cursor-grab select-none hover:border-primary/40 hover:bg-muted/30 active:cursor-grabbing",
        incomplete && "border-destructive/50 bg-destructive/5",
        highlighted && "ring-2 ring-inset ring-destructive/70"
      )}
    >
      <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-(--chart-auto)/12 text-(--chart-auto)">
        {isSchedule ? (
          <CalendarClock className="size-4" />
        ) : isDevice ? (
          <Cpu className="size-4" />
        ) : (
          <Activity className="size-4" />
        )}
      </div>

      <div className="flex min-w-0 flex-1 items-center gap-2 text-left">
        <span
          className={cn(
            "min-w-0 truncate font-medium",
            incomplete && "text-destructive"
          )}
        >
          {summary}
        </span>
        <Badge variant="secondary" className="shrink-0 font-normal text-muted-foreground">
          {trigName}
        </Badge>
      </div>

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
    </div>
  )
}

function SortableTriggerRow({
  trig,
  trigName,
  summary,
  incomplete,
  highlighted,
  onEdit,
  onRemove,
  deleteLabel,
}: {
  trig: AutomationTriggerItem
  trigName: string
  summary: string
  incomplete: boolean
  highlighted: boolean
  onEdit: () => void
  onRemove: () => void
  deleteLabel: string
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id: trig.id })

  const style: React.CSSProperties = {
    transform: CSS.Translate.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style}>
      <TriggerRow
        trig={trig}
        trigName={trigName}
        summary={summary}
        incomplete={incomplete}
        highlighted={highlighted}
        isDragging={isDragging}
        dragProps={{ ...attributes, ...listeners }}
        onEdit={onEdit}
        onRemove={onRemove}
        deleteLabel={deleteLabel}
      />
    </div>
  )
}

export function WorkflowTriggerSection({
  triggers,
  serverTime,
  ioPoints,
  devices,
  highlightedTargetKey,
  onChange,
}: WorkflowTriggerSectionProps) {
  const { t } = useI18n()
  const { ioMap, handleHydratePoint } = useHydratedIOPointMap(ioPoints)
  const { deviceMap, handleHydrateDevice } = useHydratedDeviceMap(devices)
  const [dialogOpen, setDialogOpen] = React.useState(false)
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [draft, setDraft] = React.useState<AutomationTriggerItem | null>(null)
  const [activeId, setActiveId] = React.useState<string | null>(null)
  const [collapsed, setCollapsed] = React.useState(false)
  const [prevHighlighted, setPrevHighlighted] = React.useState(highlightedTargetKey)
  const sensors = useWorkflowDndSensors()

  if (highlightedTargetKey !== prevHighlighted) {
    setPrevHighlighted(highlightedTargetKey)
    if (highlightedTargetKey?.startsWith("trigger-")) {
      setCollapsed(false)
    }
  }

  const ioValueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  const nextDefaultTriggerName = (existing: AutomationTriggerItem[]): string => {
    const used = new Set(existing.map((tr) => (tr.name ?? "").trim().toLowerCase()))
    let n = 1
    while (true) {
      const candidate = t.automations.workflows.triggerDefaultName.replace("{{n}}", String(n))
      if (!used.has(candidate.trim().toLowerCase())) {
        return candidate
      }
      n++
    }
  }

  const openAddDialog = () => {
    setEditingIdx(null)
    setDraft({
      id: newLocalId(),
      name: nextDefaultTriggerName(triggers),
      type: "",
    })
    setDialogOpen(true)
  }

  const openEditDialog = (idx: number) => {
    const item = triggers[idx]
    if (!item) return
    setEditingIdx(idx)
    setDraft({ ...item })
    setDialogOpen(true)
  }

  const handleSaveDraft = () => {
    if (!draft || isTriggerIncomplete(draft)) return
    if (editingIdx === null) {
      onChange((prev) => [...prev, draft])
    } else {
      onChange((prev) => prev.map((item, i) => (i === editingIdx ? draft : item)))
    }
    setCollapsed(false)
    setDialogOpen(false)
  }

  const resolvePointForTrigger = (trig: AutomationTriggerItem) => {
    const isDevice = trig.type === "device"
    const selectedDev = isDevice && trig.target_id ? deviceMap.get(trig.target_id) : undefined
    const resolvedDevPoint = selectedDev
      ? (trig.point_id ? selectedDev.points.find((p) => p.id === trig.point_id) : undefined) ??
        getDefaultDevicePoint(selectedDev, "condition")
      : undefined
    return isDevice
      ? resolvedDevPoint
      : trig.target_id
        ? ioMap.get(trig.target_id)
        : undefined
  }

  const getTriggerDisplay = (trig: AutomationTriggerItem, idx: number) => {
    const incomplete = isTriggerIncomplete(trig)
    const selectedPt = resolvePointForTrigger(trig)
    const displayTrig: ConditionItem = {
      type: trig.type || undefined,
      target_id: trig.target_id,
      point_id: trig.point_id,
      device: trig.device,
      target: selectedPt
        ? {
            id: selectedPt.id,
            name: selectedPt.name,
            role: selectedPt.role,
            data_type: selectedPt.data_type,
            unit: selectedPt.unit,
            config: selectedPt.config,
          }
        : trig.target,
      operator: trig.operator,
      value: trig.value,
      schedule: trig.schedule,
    }
    const summary = incomplete
      ? t.automations.workflows.selectTriggerType
      : formatConditionSummary(displayTrig, t)
    const trigName =
      trig.name?.trim() ||
      t.automations.workflows.triggerDefaultName.replace("{{n}}", String(idx + 1))
    return { incomplete, summary, trigName }
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveId(null)
    if (!over || active.id === over.id) return
    const oldIndex = triggers.findIndex((tr) => tr.id === active.id)
    const newIndex = triggers.findIndex((tr) => tr.id === over.id)
    if (oldIndex < 0 || newIndex < 0) return
    onChange((prev) => arrayMove(prev, oldIndex, newIndex))
  }

  const activeIdx = activeId ? triggers.findIndex((tr) => tr.id === activeId) : -1
  const activeTrigger = activeIdx >= 0 ? triggers[activeIdx] : null

  return (
    <Card
      size="sm"
      data-validation-id="triggers-section"
      className={cn(
        "transition-shadow",
        highlightedTargetKey === "triggers-section" && "ring-2 ring-destructive/70"
      )}
    >
      <CardHeader className="items-center">
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <CardTitle className="flex items-center gap-2.5 text-sm">
            <span className="inline-flex size-8 items-center justify-center rounded-lg bg-(--chart-auto)/12 text-(--chart-auto)">
              <Activity className="size-4" />
            </span>
            <span>{t.automations.workflows.triggers}</span>
          </CardTitle>

          {triggers.length >= 2 && (
            <Badge
              variant="outline"
              className="border-(--chart-auto)/30 bg-(--chart-auto)/10 font-semibold text-(--chart-auto)"
            >
              {t.automations.workflows.logicOr}
            </Badge>
          )}

          {triggers.length > 0 && (
            <Button
              type="button"
              variant="outline"
              className="border-dashed text-muted-foreground hover:text-foreground"
              onClick={() => setCollapsed((prev) => !prev)}
            >
              {collapsed ? (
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
          )}
        </div>
        <CardAction className="self-center">
          <Button type="button" variant="outline" onClick={openAddDialog}>
            <Plus data-icon="inline-start" />
            <span>{t.automations.workflows.addTrigger}</span>
          </Button>
        </CardAction>
      </CardHeader>

      <CardContent className="@container">
        {triggers.length === 0 ? (
          <div className="rounded-lg border border-dashed p-3 text-center text-sm text-muted-foreground">
            {t.automations.workflows.emptyTriggers}
          </div>
        ) : collapsed ? (
          <button
            type="button"
            onClick={() => setCollapsed(false)}
            className="flex w-full flex-wrap items-center gap-2 rounded-lg bg-muted/30 p-3 text-left text-sm transition-colors hover:bg-muted/50"
          >
            {triggers.map((trig, idx) => {
              const { incomplete, summary } = getTriggerDisplay(trig, idx)
              return (
                <React.Fragment key={trig.id}>
                  {idx > 0 && (
                    <span className="text-xs font-medium text-muted-foreground">
                      {t.automations.workflows.logicOr}
                    </span>
                  )}
                  <span
                    className={cn(
                      "inline-flex items-center rounded-md border border-border/70 bg-card px-2 py-1 text-xs font-medium",
                      incomplete && "border-destructive/50 text-destructive"
                    )}
                  >
                    {summary}
                  </span>
                </React.Fragment>
              )
            })}
          </button>
        ) : (
          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
            onDragCancel={() => setActiveId(null)}
          >
            <SortableContext
              items={triggers.map((tr) => tr.id)}
              strategy={rectSortingStrategy}
            >
              <div
                className={cn(
                  "grid gap-2",
                  triggers.length >= 2 ? "grid-cols-1 @xl:grid-cols-2" : "grid-cols-1"
                )}
              >
                {triggers.map((trig, idx) => {
                  const { incomplete, summary, trigName } = getTriggerDisplay(trig, idx)
                  return (
                    <SortableTriggerRow
                      key={trig.id}
                      trig={trig}
                      trigName={trigName}
                      summary={summary}
                      incomplete={incomplete}
                      highlighted={highlightedTargetKey === `trigger-${trig.id}`}
                      onEdit={() => openEditDialog(idx)}
                      onRemove={() =>
                        onChange((prev) => prev.filter((_, i) => i !== idx))
                      }
                      deleteLabel={t.common.delete}
                    />
                  )
                })}
              </div>
            </SortableContext>

            {typeof document !== "undefined" &&
              createPortal(
                <DragOverlay>
                  {activeTrigger && activeIdx >= 0 ? (
                    <TriggerRow
                      trig={activeTrigger}
                      {...getTriggerDisplay(activeTrigger, activeIdx)}
                      isOverlay
                      deleteLabel={t.common.delete}
                    />
                  ) : null}
                </DragOverlay>,
                document.body
              )}
          </DndContext>
        )}
      </CardContent>

      <TriggerEditDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        isEdit={editingIdx !== null}
        draft={draft}
        onDraftChange={setDraft}
        onSave={handleSaveDraft}
        serverTime={serverTime}
        ioPoints={ioPoints}
        devices={devices}
        ioMap={ioMap}
        deviceMap={deviceMap}
        onHydratePoint={handleHydratePoint}
        onHydrateDevice={handleHydrateDevice}
        ioValueLabels={ioValueLabels}
      />
    </Card>
  )
}

function TriggerEditDialog({
  open,
  onOpenChange,
  isEdit,
  draft,
  onDraftChange,
  onSave,
  serverTime,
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
  draft: AutomationTriggerItem | null
  onDraftChange: React.Dispatch<React.SetStateAction<AutomationTriggerItem | null>>
  onSave: () => void
  serverTime?: ServerTimeInfo | null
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

  const trigType = draft.type ?? ""
  const isSchedule = trigType === "schedule"
  const isDevice = trigType === "device"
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
  const opLabels: Record<NonNullable<AutomationTriggerItem["operator"]>, string> = {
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
        className="sm:max-w-md"
        onKeyDown={(e) => {
          if (isDialogEnterSafe(e) && !isTriggerIncomplete(draft)) {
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
            {isEdit ? t.common.edit : t.automations.workflows.addTrigger}
          </DialogTitle>
        </DialogHeader>

        <FieldGroup>
          <Field>
            <FieldLabel>{t.automations.workflows.triggerNamePlaceholder}</FieldLabel>
            <Input
              autoFocus
              value={draft.name ?? ""}
              placeholder={t.automations.workflows.triggerNamePlaceholder}
              onChange={(e) =>
                onDraftChange((prev) => (prev ? { ...prev, name: e.target.value } : prev))
              }
            />
          </Field>

          <Field>
            <FormFieldLabel required>
              {t.automations.workflows.selectTriggerType}
            </FormFieldLabel>
            <Select
              value={trigType}
              onValueChange={(nextType) => {
                onDraftChange((prev) => {
                  if (!prev) return prev
                  if (nextType === "schedule") {
                    return {
                      id: prev.id,
                      name: prev.name,
                      type: "schedule",
                      schedule: { mode: "cron", time: "08:00", days: [...ALL_WEEKDAYS] },
                    }
                  }
                  if (nextType === "device") {
                    return {
                      id: prev.id,
                      name: prev.name,
                      type: "device",
                      target_id: "",
                      operator: "eq",
                      value: true,
                    }
                  }
                  return {
                    id: prev.id,
                    name: prev.name,
                    type: "io_point",
                    target_id: "",
                    operator: "eq",
                    value: true,
                  }
                })
              }}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder={t.automations.workflows.selectTriggerType} />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="device">
                    {t.automations.rules.conditionTypes.device}
                  </SelectItem>
                  <SelectItem value="io_point">
                    {t.automations.rules.conditionTypes.io_point}
                  </SelectItem>
                  <SelectItem value="schedule">
                    {t.automations.rules.conditionTypes.schedule}
                  </SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>

          {trigType !== "" &&
            (isSchedule ? (
              <Field>
                <ScheduleConditionFields
                  schedule={getTriggerScheduleSpec(draft)}
                  serverTime={serverTime}
                  onChange={(nextSpec) =>
                    onDraftChange((prev) =>
                      prev
                        ? {
                            id: prev.id,
                            name: prev.name,
                            type: "schedule",
                            schedule: nextSpec,
                            value: nextSpec,
                          }
                        : prev
                    )
                  }
                />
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
                            ? { ...prev, operator: v as AutomationTriggerItem["operator"] }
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
          <Button type="button" disabled={isTriggerIncomplete(draft)} onClick={onSave}>
            {t.common.save}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
