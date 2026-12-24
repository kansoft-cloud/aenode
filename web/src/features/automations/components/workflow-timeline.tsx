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
  Cpu,
  GitBranch,
  Hourglass,
  Layers,
  Plus,
  Square,
  Timer,
  Zap,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import {
  newLocalId,
  useWorkflowDndSensors,
  type ValidationFocus,
} from "../lib/workflow-helpers"
import type {
  AutomationDeviceOption,
  AutomationTriggerItem,
  FlowStepItem,
  FlowStepType,
  SceneItem,
  SceneStepState,
  SimpleIOPoint,
} from "../types"
import {
  isCompactFlowStepType,
  WorkflowStepEditDialog,
  WorkflowStepNode,
} from "./workflow-step-node"

const MAX_NESTING_DEPTH = 3

function createStepByType(type: FlowStepType, scenes: SceneItem[]): FlowStepItem {
  const id = newLocalId()
  switch (type) {
    case "device_control":
      return { id, type, target_id: "", value: true }
    case "iopoint_write":
      return { id, type, target_id: "", value: true }
    case "run_scene":
    case "stop_scene":
      return { id, type, target_id: scenes[0]?.id ?? "" }
    case "delay":
      return { id, type, duration_sec: 5 }
    case "wait_for_condition":
      return {
        id,
        type,
        duration_sec: 30,
        condition_logic: "and",
        timeout_action: "stop",
        conditions: [{ type: "" }],
      }
    case "if":
      return {
        id,
        type,
        branches: [
          {
            id: newLocalId(),
            condition_logic: "and",
            conditions: [],
            steps: [],
          },
        ],
      }
  }
}

export function AddActionButton({
  depth,
  automationId,
  ioPoints,
  devices,
  conditionDevices,
  scenes,
  fullWidthFooter = false,
  onAdd,
}: {
  depth: number
  automationId?: string
  triggers?: AutomationTriggerItem[]
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  conditionDevices?: AutomationDeviceOption[]
  scenes: SceneItem[]
  fullWidthFooter?: boolean
  onAdd: (step: FlowStepItem) => void
}) {
  const { t } = useI18n()
  const [open, setOpen] = React.useState(false)
  const [dialogOpen, setDialogOpen] = React.useState(false)
  const [draft, setDraft] = React.useState<FlowStepItem | null>(null)
  const resolvedConditionDevices = conditionDevices ?? devices

  const options: Array<{ type: FlowStepType; icon: React.ReactNode; disabled?: boolean }> = [
    { type: "device_control", icon: <Cpu /> },
    { type: "iopoint_write", icon: <Zap /> },
    { type: "run_scene", icon: <Layers /> },
    { type: "stop_scene", icon: <Square /> },
    { type: "delay", icon: <Timer /> },
    { type: "wait_for_condition", icon: <Hourglass /> },
    {
      type: "if",
      icon: <GitBranch />,
      disabled: depth >= MAX_NESTING_DEPTH,
    },
  ]

  return (
    <>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          {fullWidthFooter ? (
            <Button
              type="button"
              variant="outline"
              className="w-full border-dashed text-muted-foreground hover:text-foreground"
            >
              <Plus data-icon="inline-start" />
              <span>{t.automations.workflows.addStep}</span>
            </Button>
          ) : (
            <Button type="button" variant="outline">
              <Plus data-icon="inline-start" />
              <span>{t.automations.workflows.addActionShort}</span>
            </Button>
          )}
        </PopoverTrigger>
        <PopoverContent align="end" className="w-56">
          <div className="flex flex-col gap-1">
            {options.map((opt) => (
              <Button
                key={opt.type}
                type="button"
                variant="ghost"
                disabled={opt.disabled}
                className="justify-start gap-2"
                onClick={() => {
                  setOpen(false)
                  const created = createStepByType(opt.type, scenes)
                  if (isCompactFlowStepType(opt.type)) {
                    setDraft(created)
                    setDialogOpen(true)
                  } else {
                    onAdd(created)
                  }
                }}
              >
                {opt.icon}
                <span>{t.automations.workflows.stepTypes[opt.type]}</span>
              </Button>
            ))}
          </div>
        </PopoverContent>
      </Popover>

      <WorkflowStepEditDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        draft={draft}
        onDraftChange={setDraft}
        onSave={() => {
          if (!draft) return
          onAdd(draft)
          setDialogOpen(false)
        }}
        automationId={automationId}
        ioPoints={ioPoints}
        devices={devices}
        conditionDevices={resolvedConditionDevices}
        scenes={scenes}
      />
    </>
  )
}

function SortableStepItem({
  step,
  depth,
  automationId,
  triggers,
  ioPoints,
  devices,
  conditionDevices,
  scenes,
  disabled,
  collapsed,
  onCollapsedChange,
  activeStepId,
  remainingSec,
  stepStates,
  validationFocus,
  highlightedTargetKey,
  onUpdate,
  onRemove,
}: {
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
  validationFocus?: ValidationFocus | null
  highlightedTargetKey?: string | null
  onUpdate: (next: FlowStepItem) => void
  onRemove: () => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: step.id,
    disabled,
  })
  const style: React.CSSProperties = {
    transform: CSS.Translate.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style}>
      <WorkflowStepNode
        step={step}
        depth={depth}
        automationId={automationId}
        triggers={triggers}
        ioPoints={ioPoints}
        devices={devices}
        conditionDevices={conditionDevices}
        scenes={scenes}
        disabled={disabled}
        collapsed={collapsed}
        onCollapsedChange={onCollapsedChange}
        activeStepId={activeStepId}
        remainingSec={remainingSec}
        stepStates={stepStates}
        isDragging={isDragging}
        validationFocus={validationFocus}
        highlightedTargetKey={highlightedTargetKey}
        dragHandleProps={{ ...attributes, ...listeners }}
        onUpdate={onUpdate}
        onRemove={onRemove}
      />
    </div>
  )
}

interface WorkflowTimelineProps {
  steps: FlowStepItem[]
  depth?: number
  automationId?: string
  triggers?: AutomationTriggerItem[]
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  conditionDevices?: AutomationDeviceOption[]
  scenes: SceneItem[]
  disabled?: boolean
  isOverlay?: boolean
  activeStepId?: string
  remainingSec?: number
  stepStates?: Record<string, SceneStepState>
  validationFocus?: ValidationFocus | null
  highlightedTargetKey?: string | null
  headerLeading?: React.ReactNode
  addButtonPlacement?: "header" | "footer" | "none"
  onChange: (next: FlowStepItem[]) => void
}

export function WorkflowTimeline({
  steps,
  depth = 0,
  automationId,
  triggers,
  ioPoints,
  devices,
  conditionDevices,
  scenes,
  disabled = false,
  isOverlay = false,
  activeStepId,
  remainingSec,
  stepStates,
  validationFocus,
  highlightedTargetKey,
  headerLeading,
  addButtonPlacement = "footer",
  onChange,
}: WorkflowTimelineProps) {
  const { t } = useI18n()
  const sensors = useWorkflowDndSensors()
  const [activeDragStepId, setActiveDragStepId] = React.useState<string | null>(null)
  const [collapsedSteps, setCollapsedSteps] = React.useState<Record<string, boolean>>({})

  const handleAppend = (newStep: FlowStepItem) => {
    onChange([...steps, newStep])
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveDragStepId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveDragStepId(null)
    if (!over || active.id === over.id) return
    const oldIndex = steps.findIndex((s) => s.id === active.id)
    const newIndex = steps.findIndex((s) => s.id === over.id)
    if (oldIndex < 0 || newIndex < 0) return
    onChange(arrayMove(steps, oldIndex, newIndex))
  }

  const activeDragStep = activeDragStepId
    ? steps.find((s) => s.id === activeDragStepId) ?? null
    : null
  const showHeaderAdd = addButtonPlacement === "header" && !disabled

  return (
    <div className="flex flex-col gap-2">
      {(headerLeading || showHeaderAdd) && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex min-w-0 flex-wrap items-center gap-2">{headerLeading}</div>
          {showHeaderAdd && (
            <AddActionButton
              depth={depth}
              automationId={automationId}
              triggers={triggers}
              ioPoints={ioPoints}
              devices={devices}
              conditionDevices={conditionDevices}
              scenes={scenes}
              onAdd={handleAppend}
            />
          )}
        </div>
      )}

      {steps.length === 0 ? (
        <div className="rounded-lg border border-dashed p-3 text-center text-sm text-muted-foreground">
          {t.automations.workflows.emptySteps}
        </div>
      ) : isOverlay ? (
        <div className={cn("flex flex-col", depth === 0 ? "gap-3" : "gap-2")}>
          {steps.map((step) => (
            <WorkflowStepNode
              key={step.id}
              step={step}
              depth={depth}
              automationId={automationId}
              triggers={triggers}
              ioPoints={ioPoints}
              devices={devices}
              conditionDevices={conditionDevices}
              scenes={scenes}
              disabled={disabled}
              collapsed={Boolean(collapsedSteps[step.id])}
              activeStepId={activeStepId}
              remainingSec={remainingSec}
              stepStates={stepStates}
              onUpdate={() => {}}
              onRemove={() => {}}
            />
          ))}
        </div>
      ) : (
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragStart={handleDragStart}
          onDragEnd={handleDragEnd}
          onDragCancel={() => setActiveDragStepId(null)}
        >
          <SortableContext items={steps.map((s) => s.id)} strategy={verticalListSortingStrategy}>
            <div className={cn("flex flex-col", depth === 0 ? "gap-3" : "gap-2")}>
              {steps.map((step, idx) => (
                <SortableStepItem
                  key={step.id}
                  step={step}
                  depth={depth}
                  automationId={automationId}
                  triggers={triggers}
                  ioPoints={ioPoints}
                  devices={devices}
                  conditionDevices={conditionDevices}
                  scenes={scenes}
                  disabled={disabled}
                  collapsed={Boolean(collapsedSteps[step.id])}
                  onCollapsedChange={(next) =>
                    setCollapsedSteps((prev) => ({ ...prev, [step.id]: next }))
                  }
                  activeStepId={activeStepId}
                  remainingSec={remainingSec}
                  stepStates={stepStates}
                  validationFocus={validationFocus}
                  highlightedTargetKey={highlightedTargetKey}
                  onUpdate={(next) =>
                    onChange(steps.map((item, i) => (i === idx ? next : item)))
                  }
                  onRemove={() => onChange(steps.filter((_, i) => i !== idx))}
                />
              ))}
            </div>
          </SortableContext>

          {typeof document !== "undefined" &&
            createPortal(
              <DragOverlay>
                {activeDragStep ? (
                  <WorkflowStepNode
                    step={activeDragStep}
                    depth={depth}
                    automationId={automationId}
                    triggers={triggers}
                    ioPoints={ioPoints}
                    devices={devices}
                    conditionDevices={conditionDevices}
                    scenes={scenes}
                    disabled={disabled}
                    collapsed={Boolean(collapsedSteps[activeDragStep.id])}
                    isOverlay
                    onUpdate={() => {}}
                    onRemove={() => {}}
                  />
                ) : null}
              </DragOverlay>,
              document.body
            )}
        </DndContext>
      )}

      {!disabled && addButtonPlacement === "footer" && (
        <AddActionButton
          depth={depth}
          automationId={automationId}
          triggers={triggers}
          ioPoints={ioPoints}
          devices={devices}
          conditionDevices={conditionDevices}
          scenes={scenes}
          fullWidthFooter={depth === 0}
          onAdd={handleAppend}
        />
      )}
    </div>
  )
}
