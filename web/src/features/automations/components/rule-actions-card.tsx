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
import { AlertCircle, Cpu, Layers, Plus, Timer, Trash2, Zap } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldGroup } from "@/components/ui/field"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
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
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { formatActionSummary, formatCountdownSec, formatStepError } from "../lib/scene-status"
import { useWorkflowDndSensors } from "../lib/workflow-helpers"
import type {
  ActionItem,
  AutomationDeviceOption,
  SceneItem,
  SceneStepState,
  SimpleIOPoint,
} from "../types"
import { DelayDurationInput } from "./delay-duration-input"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { useHydratedDeviceMap, useHydratedIOPointMap } from "./rule-step-cards"
import { IOPointCombobox, SceneCombobox } from "./rule-target-comboboxes"
import { getDefaultValueForPoint, StepValueInput } from "./step-value-input"

interface RuleActionsCardProps {
  actions: ActionItem[]
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  scenes: SceneItem[]
  ruleId?: string
  sceneId?: string
  disabled?: boolean
  stepStates?: Array<SceneStepState | undefined>
  remainingSec?: number
  onChange: React.Dispatch<React.SetStateAction<ActionItem[]>>
}

const STEP_ROW_STYLES: Record<string, string> = {
  pending: "opacity-75",
}

function getStepStatusTone(status: string): StatusTone {
  switch (status) {
    case "running":
    case "success":
      return "success"
    case "paused":
    case "stopped":
      return "warning"
    case "failed":
      return "danger"
    default:
      return "neutral"
  }
}

function isSceneActionIncomplete(act: ActionItem): boolean {
  if (!act.type) return true
  if (
    act.type === "device_control" ||
    act.type === "iopoint_write" ||
    act.type === "run_scene"
  ) {
    return !act.target_id
  }
  return false
}

type SceneActionType = "device_control" | "iopoint_write" | "run_scene" | "delay"

function SceneActionRow({
  act,
  idx,
  disabled = false,
  isDragging = false,
  isOverlay = false,
  dragHandleProps,
  stepState,
  remainingSec,
  ioMap,
  deviceMap,
  scenes,
  onEdit,
  onRemove,
}: {
  act: ActionItem
  idx: number
  disabled?: boolean
  isDragging?: boolean
  isOverlay?: boolean
  dragHandleProps?: React.HTMLAttributes<HTMLElement>
  stepState?: SceneStepState
  remainingSec?: number
  ioMap: Map<string, SimpleIOPoint>
  deviceMap: Map<string, AutomationDeviceOption>
  scenes: SceneItem[]
  onEdit?: () => void
  onRemove: () => void
}) {
  const { t } = useI18n()
  const stepStatus = stepState?.status
  const stepError =
    stepStatus === "failed" && stepState ? formatStepError(stepState, t) : null
  const isDevice = act.type === "device_control"
  const isScene = act.type === "run_scene"
  const incomplete = isSceneActionIncomplete(act)
  const selectedDev =
    isDevice && act.target_id ? deviceMap.get(act.target_id) : undefined
  const resolvedDevPoint = selectedDev
    ? (act.point_id
        ? selectedDev.points.find((p) => p.id === act.point_id)
        : undefined) ?? getDefaultDevicePoint(selectedDev, "action")
    : undefined
  const selectedPt = isDevice
    ? resolvedDevPoint
    : act.target_id
      ? ioMap.get(act.target_id)
      : undefined
  const matchedScene =
    isScene && act.target_id ? scenes.find((sc) => sc.id === act.target_id) : undefined

  const displayAct: ActionItem = {
    ...act,
    target: selectedPt
      ? {
          id: selectedPt.id,
          name: selectedPt.name,
          role: selectedPt.role,
          data_type: selectedPt.data_type,
          unit: selectedPt.unit,
          config: selectedPt.config,
        }
      : act.target,
    scene: matchedScene
      ? { id: matchedScene.id, name: matchedScene.name }
      : act.scene,
  }
  const summary = incomplete
    ? t.automations.rules.selectActionType
    : formatActionSummary(displayAct, t)

  return (
    <div
      role={isOverlay || disabled ? undefined : "button"}
      tabIndex={isOverlay || disabled ? undefined : 0}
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
      {...(disabled || isOverlay ? {} : dragHandleProps)}
      className={cn(
        "flex flex-col gap-2 rounded-lg border border-border/70 bg-card p-3 text-sm transition-colors",
        stepStatus ? STEP_ROW_STYLES[stepStatus] : undefined,
        isOverlay
          ? "cursor-grabbing shadow-lg ring-1 ring-primary/20 select-none"
          : isDragging
            ? "pointer-events-none opacity-40"
            : !disabled &&
              "cursor-grab select-none hover:border-primary/40 hover:bg-muted/30 active:cursor-grabbing",
        incomplete && "border-destructive/50 bg-destructive/5",
        stepStatus === "running" && "border-primary/50",
        stepStatus === "failed" && "border-destructive/50"
      )}
    >
      <div className="flex items-center gap-3">
        <div
          className={cn(
            "relative flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/12 text-primary",
            stepStatus === "failed" && "bg-destructive/15 text-destructive",
            stepStatus === "paused" &&
              "bg-amber-500/15 text-amber-600 dark:text-amber-400",
            stepStatus === "stopped" && "bg-secondary text-secondary-foreground"
          )}
        >
          {stepStatus === "running" && <span aria-hidden className="step-icon-ring" />}
          <span
            className={cn(
              "absolute -top-1.5 -right-1.5 z-20 flex size-4 items-center justify-center rounded-full text-[10px] font-bold tabular-nums ring-2 ring-background",
              stepStatus === "failed"
                ? "bg-destructive text-destructive-foreground"
                : stepStatus === "paused"
                  ? "bg-amber-500 text-white"
                  : stepStatus === "stopped"
                    ? "bg-muted-foreground text-background"
                    : "bg-primary text-primary-foreground"
            )}
          >
            {idx + 1}
          </span>
          {act.type === "delay" ? (
            <Timer className="relative z-10 size-4" />
          ) : act.type === "run_scene" ? (
            <Layers className="relative z-10 size-4" />
          ) : isDevice ? (
            <Cpu className="relative z-10 size-4" />
          ) : (
            <Zap className="relative z-10 size-4" />
          )}
        </div>

        <div className="flex min-w-0 flex-1 items-center gap-2 text-left">
          <span className={cn("min-w-0 truncate", incomplete && "text-destructive")}>
            {summary}
          </span>
        </div>

        <div className="flex shrink-0 items-center gap-1">
          {stepStatus && (
            <StatusBadge
              tone={getStepStatusTone(stepStatus)}
              pulse={stepStatus === "running"}
              label={`${
                t.automations.scenes.stepStatus[
                  stepStatus as keyof typeof t.automations.scenes.stepStatus
                ] ?? stepStatus
              }${
                (stepStatus === "running" || stepStatus === "paused") &&
                typeof remainingSec === "number" &&
                remainingSec > 0
                  ? ` · ${formatCountdownSec(remainingSec)}`
                  : ""
              }`}
            />
          )}

          {!disabled && (
            <Button
              type="button"
              size="icon"
              variant="ghost"
              className="shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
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

      {stepError && (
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
      )}
    </div>
  )
}

function SortableSceneActionRow({
  id,
  disabled,
  ...props
}: {
  id: string
  disabled?: boolean
  act: ActionItem
  idx: number
  stepState?: SceneStepState
  remainingSec?: number
  ioMap: Map<string, SimpleIOPoint>
  deviceMap: Map<string, AutomationDeviceOption>
  scenes: SceneItem[]
  onEdit: () => void
  onRemove: () => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id, disabled })

  const style: React.CSSProperties = {
    transform: CSS.Translate.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style}>
      <SceneActionRow
        {...props}
        disabled={disabled}
        isDragging={isDragging}
        dragHandleProps={{ ...attributes, ...listeners }}
      />
    </div>
  )
}

export function RuleActionsCard({
  actions,
  ioPoints,
  devices,
  scenes,
  ruleId,
  sceneId,
  disabled = false,
  stepStates,
  remainingSec,
  onChange,
}: RuleActionsCardProps) {
  const { t } = useI18n()
  const { ioMap, handleHydratePoint } = useHydratedIOPointMap(ioPoints)
  const { deviceMap, handleHydrateDevice } = useHydratedDeviceMap(devices)
  const [popoverOpen, setPopoverOpen] = React.useState(false)
  const [dialogOpen, setDialogOpen] = React.useState(false)
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [draft, setDraft] = React.useState<ActionItem | null>(null)
  const [activeIdx, setActiveIdx] = React.useState<number | null>(null)

  const [idState, setIdState] = React.useState(() => ({
    ids: actions.map((_, i) => `scene-act-init-${i}`),
    seq: 0,
  }))
  if (idState.ids.length !== actions.length) {
    let seq = idState.seq
    const ids = actions.map((_, i) => idState.ids[i] ?? `scene-act-${++seq}`)
    setIdState({ ids, seq })
  }
  const itemIds = idState.ids

  const sensors = useWorkflowDndSensors()

  const ioValueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  const actionOptions: Array<{ type: SceneActionType; icon: React.ReactNode }> = [
    { type: "device_control", icon: <Cpu /> },
    { type: "iopoint_write", icon: <Zap /> },
    { type: "run_scene", icon: <Layers /> },
    { type: "delay", icon: <Timer /> },
  ]

  const createDraftByType = (type: SceneActionType): ActionItem => {
    if (type === "delay") return { type: "delay", duration_sec: 5 }
    if (type === "run_scene") return { type: "run_scene", target_id: scenes[0]?.id ?? "" }
    if (type === "device_control") return { type: "device_control", target_id: "", value: true }
    return { type: "iopoint_write", target_id: "", value: true }
  }

  const openEditDialog = (idx: number) => {
    if (disabled) return
    const item = actions[idx]
    if (!item) return
    setEditingIdx(idx)
    setDraft({ ...item })
    setDialogOpen(true)
  }

  const handleSaveDraft = () => {
    if (!draft || isSceneActionIncomplete(draft)) return
    if (editingIdx === null) {
      setIdState((prev) => ({
        ids: [...prev.ids, `scene-act-${prev.seq + 1}`],
        seq: prev.seq + 1,
      }))
      onChange((prev) => [...prev, draft])
    } else {
      onChange((prev) => prev.map((item, i) => (i === editingIdx ? draft : item)))
    }
    setDialogOpen(false)
  }

  const handleDragStart = (event: DragStartEvent) => {
    const idx = itemIds.indexOf(String(event.active.id))
    setActiveIdx(idx >= 0 ? idx : null)
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveIdx(null)
    if (!over || active.id === over.id) return
    const oldIndex = itemIds.indexOf(String(active.id))
    const newIndex = itemIds.indexOf(String(over.id))
    if (oldIndex < 0 || newIndex < 0) return
    setIdState((prev) => ({ ...prev, ids: arrayMove(prev.ids, oldIndex, newIndex) }))
    onChange((prev) => arrayMove(prev, oldIndex, newIndex))
  }

  return (
    <>
      <Card size="sm" className="flex flex-col">
        <CardHeader className="flex shrink-0 flex-row items-center justify-between gap-2">
          <CardTitle className="text-sm">{t.automations.rules.actions}</CardTitle>

          <Popover open={popoverOpen} onOpenChange={setPopoverOpen}>
            <PopoverTrigger asChild>
              <Button type="button" variant="outline" disabled={disabled}>
                <Plus data-icon="inline-start" />
                <span>{t.automations.rules.addAction}</span>
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" className="w-56">
              <div className="flex flex-col gap-1">
                {actionOptions.map((opt) => (
                  <Button
                    key={opt.type}
                    type="button"
                    variant="ghost"
                    className="justify-start gap-2"
                    onClick={() => {
                      setPopoverOpen(false)
                      setEditingIdx(null)
                      setDraft(createDraftByType(opt.type))
                      setDialogOpen(true)
                    }}
                  >
                    {opt.icon}
                    <span>{t.automations.rules.actionTypes[opt.type]}</span>
                  </Button>
                ))}
              </div>
            </PopoverContent>
          </Popover>
        </CardHeader>

        <CardContent className="flex flex-col gap-3">
          {actions.length === 0 ? (
            <p className="rounded-lg border border-dashed p-3 text-center text-sm text-muted-foreground">
              {t.automations.rules.emptyActions}
            </p>
          ) : (
            <DndContext
              sensors={sensors}
              collisionDetection={closestCenter}
              onDragStart={handleDragStart}
              onDragEnd={handleDragEnd}
              onDragCancel={() => setActiveIdx(null)}
            >
              <SortableContext items={itemIds} strategy={verticalListSortingStrategy}>
                <div className="flex flex-col gap-3">
                  {actions.map((act, idx) => {
                    const itemId = itemIds[idx] ?? `scene-act-fallback-${idx}`
                    return (
                      <SortableSceneActionRow
                        key={itemId}
                        id={itemId}
                        act={act}
                        idx={idx}
                        disabled={disabled}
                        stepState={stepStates?.[idx]}
                        remainingSec={remainingSec}
                        ioMap={ioMap}
                        deviceMap={deviceMap}
                        scenes={scenes}
                        onEdit={() => openEditDialog(idx)}
                        onRemove={() => {
                          if (disabled) return
                          setIdState((prev) => ({
                            ...prev,
                            ids: prev.ids.filter((_, i) => i !== idx),
                          }))
                          onChange((prev) => prev.filter((_, i) => i !== idx))
                        }}
                      />
                    )
                  })}
                </div>
              </SortableContext>

              {typeof document !== "undefined" &&
                createPortal(
                  <DragOverlay>
                    {activeIdx !== null && actions[activeIdx] ? (
                      <SceneActionRow
                        act={actions[activeIdx]}
                        idx={activeIdx}
                        isOverlay
                        stepState={stepStates?.[activeIdx]}
                        remainingSec={remainingSec}
                        ioMap={ioMap}
                        deviceMap={deviceMap}
                        scenes={scenes}
                        onRemove={() => {}}
                      />
                    ) : null}
                  </DragOverlay>,
                  document.body
                )}
            </DndContext>
          )}
        </CardContent>
      </Card>

      <SceneActionEditDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        isEdit={editingIdx !== null}
        draft={draft}
        onDraftChange={setDraft}
        onSave={handleSaveDraft}
        ruleId={ruleId}
        sceneId={sceneId}
        ioPoints={ioPoints}
        devices={devices}
        scenes={scenes}
        ioMap={ioMap}
        deviceMap={deviceMap}
        onHydratePoint={handleHydratePoint}
        onHydrateDevice={handleHydrateDevice}
        ioValueLabels={ioValueLabels}
      />
    </>
  )
}

function SceneActionEditDialog({
  open,
  onOpenChange,
  isEdit,
  draft,
  onDraftChange,
  onSave,
  ruleId,
  sceneId,
  ioPoints,
  devices,
  scenes,
  ioMap,
  deviceMap,
  onHydratePoint,
  onHydrateDevice,
  ioValueLabels,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  isEdit: boolean
  draft: ActionItem | null
  onDraftChange: React.Dispatch<React.SetStateAction<ActionItem | null>>
  onSave: () => void
  ruleId?: string
  sceneId?: string
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  scenes: SceneItem[]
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

  const isDevice = draft.type === "device_control"
  const isWrite = draft.type === "iopoint_write"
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

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="sm:max-w-md"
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
            {isEdit ? t.common.edit : t.automations.rules.addAction}
          </DialogTitle>
        </DialogHeader>

        <FieldGroup>
          <Field>
            <FormFieldLabel required>{t.automations.rules.selectActionType}</FormFieldLabel>
            <Select
              value={draft.type}
              onValueChange={(nextType) => {
                onDraftChange(() => {
                  if (nextType === "delay") return { type: "delay", duration_sec: 5 }
                  if (nextType === "run_scene") {
                    return { type: "run_scene", target_id: scenes[0]?.id ?? "" }
                  }
                  if (nextType === "device_control") {
                    return { type: "device_control", target_id: "", value: true }
                  }
                  return { type: "iopoint_write", target_id: "", value: true }
                })
              }}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder={t.automations.rules.selectActionType} />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="device_control">
                    {t.automations.rules.actionTypes.device_control}
                  </SelectItem>
                  <SelectItem value="iopoint_write">
                    {t.automations.rules.actionTypes.iopoint_write}
                  </SelectItem>
                  <SelectItem value="delay">
                    {t.automations.rules.actionTypes.delay}
                  </SelectItem>
                  <SelectItem value="run_scene">
                    {t.automations.rules.actionTypes.run_scene}
                  </SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>

          {draft.type === "delay" && (
            <Field>
              <FormFieldLabel required>{t.automations.rules.actionTypes.delay}</FormFieldLabel>
              <DelayDurationInput
                durationSec={draft.duration_sec ?? 5}
                onChange={(nextSec) =>
                  onDraftChange((prev) => (prev ? { ...prev, duration_sec: nextSec } : prev))
                }
              />
            </Field>
          )}

          {draft.type === "run_scene" && (
            <Field>
              <FormFieldLabel required>{t.automations.rules.sceneLabel}</FormFieldLabel>
              <SceneCombobox
                value={draft.target_id}
                fallbackScene={draft.scene}
                initialItems={scenes}
                ruleId={ruleId}
                sceneId={sceneId}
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
                      onHydrateDevice={onHydrateDevice}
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
                    onHydrate={onHydratePoint}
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
                <FormFieldLabel required>{t.automations.rules.actions}</FormFieldLabel>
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
        </FieldGroup>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {t.common.cancel}
          </Button>
          <Button
            type="button"
            disabled={isSceneActionIncomplete(draft)}
            onClick={onSave}
          >
            {t.common.save}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
