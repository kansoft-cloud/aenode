import * as React from "react"
import {
  DndContext,
  MouseSensor,
  TouchSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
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
import type {
  AutomationDeviceOption,
  AutomationTriggerItem,
  FlowStepItem,
  FlowStepType,
  SceneItem,
  SceneStepState,
  SimpleIOPoint,
} from "../types"
import { WorkflowStepNode } from "./workflow-step-node"

const MAX_NESTING_DEPTH = 3

function newLocalId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID()
  }
  return `id-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`
}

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
        conditions: [{ type: "device", target_id: "", operator: "eq", value: true }],
      }
    case "if":
      return {
        id,
        type,
        branches: [
          {
            id: newLocalId(),
            condition_logic: "and",
            conditions: [{ type: "device", target_id: "", operator: "eq", value: true }],
            steps: [],
          },
        ],
      }
  }
}

export function AddActionButton({
  depth,
  scenes,
  onAdd,
}: {
  depth: number
  scenes: SceneItem[]
  onAdd: (step: FlowStepItem) => void
}) {
  const { t } = useI18n()
  const [open, setOpen] = React.useState(false)

  const options: Array<{ type: FlowStepType; icon: React.ReactNode; disabled?: boolean }> = [
    { type: "device_control", icon: <Cpu className="size-3.5" /> },
    { type: "iopoint_write", icon: <Zap className="size-3.5" /> },
    { type: "run_scene", icon: <Layers className="size-3.5" /> },
    { type: "stop_scene", icon: <Square className="size-3.5" /> },
    { type: "delay", icon: <Timer className="size-3.5" /> },
    { type: "wait_for_condition", icon: <Hourglass className="size-3.5" /> },
    {
      type: "if",
      icon: <GitBranch className="size-3.5" />,
      disabled: depth >= MAX_NESTING_DEPTH,
    },
  ]

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button type="button" size="xs" variant="outline">
          <Plus data-icon="inline-start" />
          <span>{t.automations.workflows.addActionShort}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-56 p-1.5">
        <div className="flex flex-col gap-0.5">
          {options.map((opt) => (
            <Button
              key={opt.type}
              type="button"
              variant="ghost"
              size="sm"
              disabled={opt.disabled}
              className="justify-start gap-2 text-xs"
              onClick={() => {
                onAdd(createStepByType(opt.type, scenes))
                setOpen(false)
              }}
            >
              {opt.icon}
              <span>{t.automations.workflows.stepTypes[opt.type]}</span>
            </Button>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  )
}

function SortableStepItem({
  step,
  depth,
  automationId,
  triggers,
  ioPoints,
  devices,
  scenes,
  disabled,
  activeStepId,
  remainingSec,
  stepStates,
  onUpdate,
  onRemove,
}: {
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
  onUpdate: (next: FlowStepItem) => void
  onRemove: () => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: step.id,
  })
  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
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
        scenes={scenes}
        disabled={disabled}
        activeStepId={activeStepId}
        remainingSec={remainingSec}
        stepStates={stepStates}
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
  scenes: SceneItem[]
  disabled?: boolean
  activeStepId?: string
  remainingSec?: number
  stepStates?: Record<string, SceneStepState>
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
  scenes,
  disabled = false,
  activeStepId,
  remainingSec,
  stepStates,
  headerLeading,
  addButtonPlacement = "footer",
  onChange,
}: WorkflowTimelineProps) {
  const { t } = useI18n()
  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const handleAppend = (newStep: FlowStepItem) => {
    onChange([...steps, newStep])
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    if (!over || active.id === over.id) return
    const oldIndex = steps.findIndex((s) => s.id === active.id)
    const newIndex = steps.findIndex((s) => s.id === over.id)
    if (oldIndex < 0 || newIndex < 0) return
    onChange(arrayMove(steps, oldIndex, newIndex))
  }

  const showHeaderAdd = addButtonPlacement === "header" && !disabled

  return (
    <div className="flex flex-col gap-2.5">
      {(headerLeading || showHeaderAdd) && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex min-w-0 flex-wrap items-center gap-2">{headerLeading}</div>
          {showHeaderAdd && (
            <AddActionButton depth={depth} scenes={scenes} onAdd={handleAppend} />
          )}
        </div>
      )}

      {steps.length === 0 ? (
        <div className="rounded-lg border border-dashed px-3 py-3 text-center text-xs text-muted-foreground">
          {t.automations.workflows.emptySteps}
        </div>
      ) : (
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragEnd={handleDragEnd}
        >
          <SortableContext items={steps.map((s) => s.id)} strategy={verticalListSortingStrategy}>
            <div className="flex flex-col gap-2.5">
              {steps.map((step, idx) => (
                <SortableStepItem
                  key={step.id}
                  step={step}
                  depth={depth}
                  automationId={automationId}
                  triggers={triggers}
                  ioPoints={ioPoints}
                  devices={devices}
                  scenes={scenes}
                  disabled={disabled}
                  activeStepId={activeStepId}
                  remainingSec={remainingSec}
                  stepStates={stepStates}
                  onUpdate={(next) =>
                    onChange(steps.map((item, i) => (i === idx ? next : item)))
                  }
                  onRemove={() => onChange(steps.filter((_, i) => i !== idx))}
                />
              ))}
            </div>
          </SortableContext>
        </DndContext>
      )}

      {!disabled && addButtonPlacement === "footer" && (
        <div className="flex justify-end">
          <AddActionButton depth={depth} scenes={scenes} onAdd={handleAppend} />
        </div>
      )}
    </div>
  )
}
