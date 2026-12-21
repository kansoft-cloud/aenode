import * as React from "react"
import { AlertCircle, Cpu, Layers, Timer, Trash2, Zap } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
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
import { formatCountdownSec, formatStepError } from "../lib/scene-status"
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
  running: "border-emerald-700/65 bg-emerald-600/14 dark:border-emerald-400/60 dark:bg-emerald-500/12",
  paused: "border-amber-500/60 bg-amber-500/5",
  success: "border-emerald-700/55 bg-emerald-600/14 dark:border-emerald-400/50 dark:bg-emerald-500/12",
  failed: "border-destructive/60 bg-destructive/5",
  stopped: "border-amber-500/40 bg-amber-500/5",
  pending: "opacity-75",
}

const STEP_BADGE_STYLES: Record<string, string> = {
  running: "bg-emerald-600/20 text-emerald-700 border-emerald-700/55 dark:bg-emerald-500/20 dark:text-emerald-300 dark:border-emerald-400/50",
  paused: "bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30",
  success: "bg-emerald-600/20 text-emerald-700 border-emerald-700/55 dark:bg-emerald-500/20 dark:text-emerald-300 dark:border-emerald-400/50",
  failed: "bg-destructive/15 text-destructive border-destructive/30",
  stopped: "bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30",
  pending: "bg-muted text-muted-foreground border-border",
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
  const ioValueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  return (
    <SortableStepCardList<ActionItem>
      title={t.automations.rules.actions}
      headerTabs={headerTabs}
      addLabel={t.automations.rules.addAction}
      emptyLabel={t.automations.rules.emptyActions}
      disabled={disabled}
      getRowClassName={(idx) => {
        const st = stepStates?.[idx]?.status
        return st ? STEP_ROW_STYLES[st] : undefined
      }}
      items={actions}
      onChange={onChange}
      onCreateItem={() => ({ type: "" })}
      renderItem={(act, idx, onRemove) => {
        const stepState = stepStates?.[idx]
        const stepStatus = stepState?.status
        const stepError = stepStatus === "failed" && stepState ? formatStepError(stepState, t) : null
        const isUnselected = act.type === ""
        const isDevice = act.type === "device_control"
        const isWrite = act.type === "iopoint_write"
        const selectedDev = isDevice && act.target_id ? deviceMap.get(act.target_id) : undefined
        const resolvedDevPoint = selectedDev
          ? (act.point_id ? selectedDev.points.find((p) => p.id === act.point_id) : undefined) ??
            getDefaultDevicePoint(selectedDev, "action")
          : undefined
        const selectedPt = isDevice
          ? resolvedDevPoint
          : act.target_id
            ? ioMap.get(act.target_id)
            : undefined
        const hasMultiPoints = Boolean(isDevice && selectedDev && selectedDev.points.length >= 2)

        const actionTypeSelect = (
          <div className="order-2 min-w-0 @md:order-none">
            <Select
              value={act.type}
              onValueChange={(nextType) => {
                onChange((prev) =>
                  prev.map((item, i) => {
                    if (i !== idx) return item
                    if (nextType === "delay") return { type: "delay", duration_sec: 5 }
                    if (nextType === "run_scene") {
                      return { type: "run_scene", target_id: scenes[0]?.id ?? "" }
                    }
                    if (nextType === "device_control") {
                      return { type: "device_control", target_id: "", value: true }
                    }
                    return { type: "iopoint_write", target_id: "", value: true }
                  })
                )
              }}
            >
              <SelectTrigger className="w-fit max-w-full min-w-0">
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
          </div>
        )

        return (
          <>
            <div
              className={cn(
                "relative order-1 flex size-9 shrink-0 items-center justify-center rounded-lg bg-emerald-600/20 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300 @md:size-11",
                stepStatus === "failed" && "bg-destructive/15 text-destructive",
                (stepStatus === "paused" || stepStatus === "stopped") && "bg-amber-500/15 text-amber-600 dark:text-amber-400"
              )}
            >
              {stepStatus === "running" && <span aria-hidden className="step-icon-ring" />}
              <span className="absolute -top-1.5 -right-1.5 z-20 flex size-4.5 items-center justify-center rounded-full bg-emerald-700 text-[10px] font-bold text-white tabular-nums ring-2 ring-background dark:bg-emerald-500">
                {idx + 1}
              </span>
              {act.type === "delay" ? (
                <Timer className="relative z-10 size-4 @md:size-5" />
              ) : act.type === "run_scene" ? (
                <Layers className="relative z-10 size-4 @md:size-5" />
              ) : isDevice ? (
                <Cpu className="relative z-10 size-4 @md:size-5" />
              ) : (
                <Zap className="relative z-10 size-4 @md:size-5" />
              )}
            </div>

            <fieldset
              disabled={disabled}
              className={
                isWrite || isDevice
                  ? "contents @md:order-2 @md:flex @md:min-w-0 @md:flex-1 @md:flex-col @md:gap-2 @xl:flex-row @xl:flex-wrap @xl:items-center"
                  : "contents @md:order-2 @md:flex @md:min-w-0 @md:flex-1 @md:flex-wrap @md:items-center @md:gap-2"
              }
            >
              {actionTypeSelect}

              {isUnselected ? null : act.type === "delay" ? (
                <div className="order-4 col-span-full @md:order-none">
                  <DelayDurationInput
                    durationSec={act.duration_sec ?? 5}
                    onChange={(nextSec) =>
                      onChange((prev) =>
                        prev.map((item, i) =>
                          i === idx ? { ...item, duration_sec: nextSec } : item
                        )
                      )
                    }
                  />
                </div>
              ) : act.type === "run_scene" ? (
                <div className="order-4 col-span-full @md:order-none @md:min-w-40 @md:flex-1 @xl:w-auto @xl:min-w-48 @xl:max-w-full @xl:flex-none">
                  <SceneCombobox
                    value={act.target_id}
                    fallbackScene={act.scene}
                    initialItems={scenes}
                    ruleId={ruleId}
                    sceneId={sceneId}
                    aria-label={t.automations.rules.sceneLabel}
                    onSelect={(sc) =>
                      onChange((prev) =>
                        prev.map((item, i) =>
                          i === idx
                            ? {
                                ...item,
                                target_id: sc.id,
                                scene: { id: sc.id, name: sc.name },
                              }
                            : item
                        )
                      )
                    }
                  />
                </div>
              ) : (
                <div className="order-4 col-span-full grid grid-cols-10 gap-2 @md:order-none @xl:contents">
                  {isDevice ? (
                    <DeviceTargetPicker
                      purpose="action"
                      deviceId={act.target_id}
                      pointId={act.point_id}
                      fallbackDevice={act.device}
                      initialDevices={devices}
                      deviceClassName={
                        hasMultiPoints
                          ? "col-span-6 min-w-0 @xl:w-auto @xl:min-w-48 @xl:max-w-full"
                          : "col-span-6 min-w-0 @xl:w-auto @xl:min-w-52 @xl:max-w-full"
                      }
                      pointClassName="col-span-4 min-w-0 @xl:w-auto @xl:min-w-40 @xl:max-w-full"
                      onHydrateDevice={handleHydrateDevice}
                      onSelect={(dev, pt, isDefaultPrimary) =>
                        onChange((prev) =>
                          prev.map((item, i) =>
                            i === idx
                              ? {
                                  ...item,
                                  target_id: dev.id,
                                  point_id: isDefaultPrimary || !pt ? undefined : pt.id,
                                  device: { id: dev.id, name: dev.name },
                                  target: pt ? { id: pt.id, name: pt.name } : undefined,
                                  value: getDefaultValueForPoint(pt, "action", ioValueLabels),
                                }
                              : item
                          )
                        )
                      }
                    />
                  ) : (
                    <div className="col-span-6 min-w-0 @xl:w-auto @xl:min-w-52 @xl:max-w-full">
                      <IOPointCombobox
                        value={act.target_id}
                        fallbackTarget={act.target}
                        initialItems={ioPoints}
                        accessMode="read_write"
                        onHydrate={handleHydratePoint}
                        onSelect={(pt) =>
                          onChange((prev) =>
                            prev.map((item, i) =>
                              i === idx
                                ? {
                                    ...item,
                                    target_id: pt.id,
                                    target: { id: pt.id, name: pt.name },
                                    value: getDefaultValueForPoint(pt, "action", ioValueLabels),
                                  }
                                : item
                            )
                          )
                        }
                      />
                    </div>
                  )}

                  <div
                    className={
                      hasMultiPoints
                        ? "col-span-10 min-w-0 @xl:w-auto @xl:min-w-36 @xl:max-w-full"
                        : "col-span-4 min-w-0 @xl:w-auto @xl:min-w-36 @xl:max-w-full"
                    }
                  >
                    <StepValueInput
                      point={selectedPt}
                      mode="action"
                      value={act.value}
                      onChange={(val) =>
                        onChange((prev) =>
                          prev.map((item, i) =>
                            i === idx ? { ...item, value: val } : item
                          )
                        )
                      }
                    />
                  </div>
                </div>
              )}
            </fieldset>

            <div className="order-3 flex shrink-0 items-center gap-1.5">
              {stepStatus && (
                <Badge
                  variant="outline"
                  className={cn("h-6 gap-1 text-[11px] font-medium", STEP_BADGE_STYLES[stepStatus])}
                >
                  <span>
                    {t.automations.scenes.stepStatus[stepStatus as keyof typeof t.automations.scenes.stepStatus] ??
                      stepStatus}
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
                  size="icon-sm"
                  variant="destructive"
                  className="shrink-0"
                  aria-label={t.common.delete}
                  onClick={onRemove}
                >
                  <Trash2 />
                </Button>
              )}
            </div>

            {stepError && (
              <div className="order-5 col-span-full flex w-full basis-full items-start gap-2 rounded-md border border-destructive/30 bg-destructive/10 px-2.5 py-2 text-xs text-destructive">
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
  )
}
