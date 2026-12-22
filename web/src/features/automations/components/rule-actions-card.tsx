import * as React from "react"
import { AlertCircle, Cpu, GripVertical, Layers, Timer, Trash2, Zap } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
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
import { formatActionSummary, formatCountdownSec, formatStepError } from "../lib/scene-status"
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
import { SortableStepCardList } from "./sortable-step-list"
import { getDefaultValueForPoint, StepValueInput } from "./step-value-input"

interface RuleActionsCardProps {
  actions: ActionItem[]
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  scenes: SceneItem[]
  ruleId?: string
  sceneId?: string
  headerTabs?: React.ReactNode
  disabled?: boolean
  stepStates?: Array<SceneStepState | undefined>
  remainingSec?: number
  onChange: React.Dispatch<React.SetStateAction<ActionItem[]>>
}

const STEP_ROW_STYLES: Record<string, string> = {
  pending: "opacity-75",
}

const STEP_BADGE_STYLES: Record<string, string> = {
  running: "bg-primary/15 text-foreground border-primary/40",
  paused: "bg-secondary text-secondary-foreground border-border",
  success: "bg-primary/15 text-foreground border-primary/40",
  failed: "bg-destructive/15 text-destructive border-destructive/30",
  stopped: "bg-secondary text-secondary-foreground border-border",
  pending: "bg-muted text-muted-foreground border-border",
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

export function RuleActionsCard({
  actions,
  ioPoints,
  devices,
  scenes,
  ruleId,
  sceneId,
  headerTabs,
  disabled = false,
  stepStates,
  remainingSec,
  onChange,
}: RuleActionsCardProps) {
  const { t } = useI18n()
  const { ioMap, handleHydratePoint } = useHydratedIOPointMap(ioPoints)
  const { deviceMap, handleHydrateDevice } = useHydratedDeviceMap(devices)
  const [dialogOpen, setDialogOpen] = React.useState(false)
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [draft, setDraft] = React.useState<ActionItem | null>(null)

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
    setDraft({ type: "device_control", target_id: "", value: true })
    setDialogOpen(true)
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
      onChange((prev) => [...prev, draft])
    } else {
      onChange((prev) => prev.map((item, i) => (i === editingIdx ? draft : item)))
    }
    setDialogOpen(false)
  }

  return (
    <>
      <SortableStepCardList<ActionItem>
        title={t.automations.rules.actions}
        headerTabs={headerTabs}
        addLabel={t.automations.rules.addAction}
        emptyLabel={t.automations.rules.emptyActions}
        disabled={disabled}
        getRowClassName={(idx) => {
          const st = stepStates?.[idx]?.status
          const incomplete = actions[idx] ? isSceneActionIncomplete(actions[idx]) : false
          return cn(
            st ? STEP_ROW_STYLES[st] : undefined,
            incomplete && "border-destructive/50 bg-destructive/5"
          )
        }}
        items={actions}
        onChange={onChange}
        onAddClick={openAddDialog}
        renderItem={(act, idx, onRemove) => {
          const stepState = stepStates?.[idx]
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
            <>
              <div className="order-1 flex shrink-0 items-center gap-1.5">
                {!disabled && (
                  <GripVertical className="size-3.5 shrink-0 text-muted-foreground" />
                )}
                <div
                  className={cn(
                    "relative flex size-7 shrink-0 items-center justify-center rounded-md",
                    act.type === "delay"
                      ? "bg-(--status-warning)/15 text-(--status-warning)"
                      : "bg-primary/12 text-primary",
                    stepStatus === "failed" && "bg-destructive/15 text-destructive",
                    (stepStatus === "paused" || stepStatus === "stopped") &&
                      "bg-secondary text-secondary-foreground"
                  )}
                >
                  {stepStatus === "running" && <span aria-hidden className="step-icon-ring" />}
                  <span className="absolute -top-1.5 -right-1.5 z-20 flex size-4 items-center justify-center rounded-full bg-primary text-[10px] font-bold text-primary-foreground tabular-nums ring-2 ring-background">
                    {idx + 1}
                  </span>
                  {act.type === "delay" ? (
                    <Timer className="relative z-10 size-3.5" />
                  ) : act.type === "run_scene" ? (
                    <Layers className="relative z-10 size-3.5" />
                  ) : isDevice ? (
                    <Cpu className="relative z-10 size-3.5" />
                  ) : (
                    <Zap className="relative z-10 size-3.5" />
                  )}
                </div>
              </div>

              <button
                type="button"
                disabled={disabled}
                onClick={() => openEditDialog(idx)}
                className="order-2 flex min-w-0 flex-1 items-center gap-1.5 text-left text-sm disabled:cursor-default"
              >
                <span className={cn("truncate", incomplete && "text-destructive")}>
                  {summary}
                </span>
              </button>

              <div className="order-3 flex shrink-0 items-center gap-1">
                {stepStatus && (
                  <Badge
                    variant="outline"
                    className={cn(
                      "h-5 gap-1 text-[11px] font-medium",
                      STEP_BADGE_STYLES[stepStatus]
                    )}
                  >
                    <span>
                      {t.automations.scenes.stepStatus[
                        stepStatus as keyof typeof t.automations.scenes.stepStatus
                      ] ?? stepStatus}
                    </span>
                    {(stepStatus === "running" || stepStatus === "paused") &&
                      typeof remainingSec === "number" &&
                      remainingSec > 0 && (
                        <span className="tabular-nums">· {formatCountdownSec(remainingSec)}</span>
                      )}
                  </Badge>
                )}

                {!disabled && (
                  <Button
                    type="button"
                    size="icon-xs"
                    variant="ghost"
                    className="shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                    aria-label={t.common.delete}
                    onClick={onRemove}
                  >
                    <Trash2 className="size-3.5" />
                  </Button>
                )}
              </div>

              {stepError && (
                <div className="order-4 col-span-full flex w-full basis-full items-start gap-2 rounded-md border border-destructive/30 bg-destructive/10 px-2.5 py-1.5 text-xs text-destructive">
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
            </>
          )
        }}
      />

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
            <FieldLabel>{t.automations.rules.selectActionType}</FieldLabel>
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
              <FieldLabel>{t.automations.rules.actionTypes.delay}</FieldLabel>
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
              <FieldLabel>{t.automations.rules.sceneLabel}</FieldLabel>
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
                <FieldLabel>
                  {isDevice
                    ? t.automations.rules.conditionTypes.device
                    : t.automations.rules.conditionTypes.io_point}
                </FieldLabel>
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
                <FieldLabel>{t.automations.rules.actions}</FieldLabel>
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
