import * as React from "react"
import { Activity, CalendarClock, Clock, Clock2Icon, Cpu, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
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
import type {
  AutomationDeviceOption,
  ConditionItem,
  ConditionLogic,
  ScheduleSpec,
  ServerTimeInfo,
  SimpleIOPoint,
} from "../types"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { IOPointCombobox } from "./rule-target-comboboxes"
import {
  ScheduleConditionFields,
  TOGGLE_ITEM_SELECTED_CLASS,
  WeekdayToggleGroup,
} from "./schedule-condition-fields"
import { SortableStepCardList } from "./sortable-step-list"
import {
  getAllowedOperatorsForPoint,
  getDefaultValueForPoint,
  StepValueInput,
} from "./step-value-input"

export { RuleActionsCard } from "./rule-actions-card"

export function useHydratedIOPointMap(ioPoints: SimpleIOPoint[]) {
  const [hydratedPoints, setHydratedPoints] = React.useState<
    Record<string, SimpleIOPoint>
  >({})
  const ioMap = React.useMemo(() => {
    const map = new Map(ioPoints.map((pt) => [pt.id, pt]))
    for (const pt of Object.values(hydratedPoints)) {
      map.set(pt.id, pt)
    }
    return map
  }, [hydratedPoints, ioPoints])
  const handleHydratePoint = React.useCallback((pt: SimpleIOPoint) => {
    setHydratedPoints((prev) =>
      prev[pt.id]?.data_type === pt.data_type && prev[pt.id]?.role === pt.role
        ? prev
        : { ...prev, [pt.id]: pt }
    )
  }, [])
  return { ioMap, handleHydratePoint }
}

export function useHydratedDeviceMap(devices: AutomationDeviceOption[]) {
  const [hydratedDevices, setHydratedDevices] = React.useState<
    Record<string, AutomationDeviceOption>
  >({})
  const deviceMap = React.useMemo(() => {
    const map = new Map(devices.map((d) => [d.id, d]))
    for (const d of Object.values(hydratedDevices)) {
      map.set(d.id, d)
    }
    return map
  }, [devices, hydratedDevices])
  const handleHydrateDevice = React.useCallback((d: AutomationDeviceOption) => {
    setHydratedDevices((prev) => (prev[d.id] ? prev : { ...prev, [d.id]: d }))
  }, [])
  return { deviceMap, handleHydrateDevice }
}

interface RuleConditionsCardProps {
  conditions: ConditionItem[]
  conditionLogic: ConditionLogic
  onConditionLogicChange: (next: ConditionLogic) => void
  serverTime?: ServerTimeInfo | null
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  headerTabs?: React.ReactNode
  conditionsMet?: boolean[]
  pulsingIndices?: Set<number>
  onChange: React.Dispatch<React.SetStateAction<ConditionItem[]>>
}

function getScheduleSpecFromCondition(cond: ConditionItem): ScheduleSpec {
  if (cond.schedule) return cond.schedule
  if (cond.value && typeof cond.value === "object") {
    return cond.value as ScheduleSpec
  }
  return { mode: "cron", time: "08:00" }
}

export function RuleConditionsCard({
  conditions,
  conditionLogic,
  onConditionLogicChange,
  serverTime,
  ioPoints,
  devices,
  headerTabs,
  conditionsMet,
  pulsingIndices,
  onChange,
}: RuleConditionsCardProps) {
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

  const scheduleCount = conditions.filter((c) => c.type === "schedule").length

  const headerExtra =
    conditions.length >= 2 ? (
      <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-muted/30 px-3 py-2">
        <div className="flex items-center gap-2">
          <span className="text-xs font-medium text-muted-foreground">
            {t.automations.rules.conditionLogic.label}
          </span>
          <ToggleGroup
            type="single"
            variant="outline"
            size="sm"
            spacing={0}
            value={conditionLogic}
            onValueChange={(val) => {
              if (val === "and" || val === "or") {
                onConditionLogicChange(val)
              }
            }}
          >
            <ToggleGroupItem
              value="and"
              className={`h-7 px-2.5 text-xs ${TOGGLE_ITEM_SELECTED_CLASS}`}
            >
              {t.automations.rules.conditionLogic.and}
            </ToggleGroupItem>
            <ToggleGroupItem
              value="or"
              className={`h-7 px-2.5 text-xs ${TOGGLE_ITEM_SELECTED_CLASS}`}
            >
              {t.automations.rules.conditionLogic.or}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>
      </div>
    ) : null

  return (
    <SortableStepCardList<ConditionItem>
      title={t.automations.rules.conditions}
      headerTabs={headerTabs}
      headerExtra={headerExtra}
      getRowClassName={(idx) => {
        const matched = Boolean(conditionsMet?.[idx])
        const pulsing = Boolean(pulsingIndices?.has(idx))
        return matched || pulsing ? "border-sky-700/65 bg-sky-600/16 dark:border-sky-400/60 dark:bg-sky-500/14" : undefined
      }}
      addLabel={t.automations.rules.addCondition}
      emptyLabel={t.automations.rules.emptyConditions}
      items={conditions}
      onChange={onChange}
      onCreateItem={() => ({ type: "" })}
      renderItem={(cond, idx, onRemove) => {
        const condType = cond.type ?? ""
        const isUnselected = condType === ""
        const isTime = condType === "time_range"
        const isSchedule = condType === "schedule"
        const isDevice = condType === "device"
        const disableScheduleOption =
          conditionLogic === "and" && !isSchedule && scheduleCount >= 1
        const selectedDev = isDevice && cond.target_id ? deviceMap.get(cond.target_id) : undefined
        const resolvedDevPoint = selectedDev
          ? (cond.point_id ? selectedDev.points.find((p) => p.id === cond.point_id) : undefined) ??
            getDefaultDevicePoint(selectedDev, "condition")
          : undefined
        const selectedPt = isDevice
          ? resolvedDevPoint
          : cond.target_id
            ? ioMap.get(cond.target_id)
            : undefined
        const isChanged = cond.operator === "changed"
        const hasMultiPoints = Boolean(isDevice && selectedDev && selectedDev.points.length >= 2)
        const currentOp = cond.operator ?? "eq"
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

        const condTypeSelect = (
          <div className="order-2 min-w-0 @md:order-none">
            <Select
              value={condType}
              onValueChange={(nextType) => {
                onChange((prev) =>
                  prev.map((item, i) => {
                    if (i !== idx) return item
                    if (nextType === "time_range") {
                      return { type: "time_range", start_time: "08:00", end_time: "18:00" }
                    }
                    if (nextType === "schedule") {
                      return { type: "schedule", schedule: { mode: "cron", time: "08:00" } }
                    }
                    if (nextType === "device") {
                      return { type: "device", target_id: "", operator: "eq", value: true }
                    }
                    return { type: "io_point", target_id: "", operator: "eq", value: true }
                  })
                )
              }}
            >
              <SelectTrigger className="w-fit max-w-full min-w-0">
                <SelectValue placeholder={t.automations.rules.selectConditionType} />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="device">
                    {t.automations.rules.conditionTypes.device}
                  </SelectItem>
                  <SelectItem value="io_point">
                    {t.automations.rules.conditionTypes.io_point}
                  </SelectItem>
                  <SelectItem value="schedule" disabled={disableScheduleOption}>
                    {t.automations.rules.conditionTypes.schedule}
                  </SelectItem>
                  <SelectItem value="time_range">
                    {t.automations.rules.conditionTypes.time_range}
                  </SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </div>
        )

        const isCondMatched = Boolean(conditionsMet?.[idx])
        const isCondPulsing = Boolean(pulsingIndices?.has(idx))
        const condHighlight = isCondMatched || isCondPulsing

        return (
          <>
            <div className="relative order-1 flex size-9 shrink-0 items-center justify-center rounded-lg bg-sky-600/22 text-sky-800 dark:bg-sky-500/22 dark:text-sky-300 @md:size-11">
              {condHighlight && (
                <span aria-hidden className="step-icon-ring step-icon-ring-sky" />
              )}
              <span className="absolute -top-1.5 -right-1.5 z-20 flex size-4.5 items-center justify-center rounded-full bg-sky-700 text-[10px] font-bold text-white tabular-nums ring-2 ring-background dark:bg-sky-500">
                {idx + 1}
              </span>
              {isSchedule ? (
                <CalendarClock className="relative z-10 size-4 @md:size-5" />
              ) : isTime ? (
                <Clock className="relative z-10 size-4 @md:size-5" />
              ) : isDevice ? (
                <Cpu className="relative z-10 size-4 @md:size-5" />
              ) : (
                <Activity className="relative z-10 size-4 @md:size-5" />
              )}
            </div>

            <div
              className={
                isUnselected || isTime || isSchedule
                  ? "contents @md:order-2 @md:flex @md:min-w-0 @md:flex-1 @md:flex-wrap @md:items-center @md:gap-2"
                  : "contents @md:order-2 @md:flex @md:min-w-0 @md:flex-1 @md:flex-col @md:gap-2 @xl:flex-row @xl:flex-wrap @xl:items-center"
              }
            >
              {condTypeSelect}

              {isUnselected ? null : isSchedule ? (
                <ScheduleConditionFields
                  schedule={getScheduleSpecFromCondition(cond)}
                  serverTime={serverTime}
                  onChange={(nextSpec) =>
                    onChange((prev) =>
                      prev.map((item, i) =>
                        i === idx
                          ? { type: "schedule", schedule: nextSpec, value: nextSpec }
                          : item
                      )
                    )
                  }
                />
              ) : isTime ? (
                <div className="order-4 col-span-full flex flex-col gap-2 @md:order-none">
                  <div className="flex items-center gap-1.5">
                    <InputGroup className="min-w-0 flex-1 @md:w-32 @md:flex-none">
                      <InputGroupInput
                        type="time"
                        aria-label={t.automations.rules.startTime}
                        value={cond.start_time ?? "08:00"}
                        onChange={(e) =>
                          onChange((prev) =>
                            prev.map((item, i) =>
                              i === idx ? { ...item, start_time: e.target.value } : item
                            )
                          )
                        }
                        className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden [&::-webkit-calendar-picker-indicator]:appearance-none"
                      />
                      <InputGroupAddon>
                        <Clock2Icon className="text-muted-foreground" />
                      </InputGroupAddon>
                    </InputGroup>
                    <span className="text-sm text-muted-foreground">→</span>
                    <InputGroup className="min-w-0 flex-1 @md:w-32 @md:flex-none">
                      <InputGroupInput
                        type="time"
                        aria-label={t.automations.rules.endTime}
                        value={cond.end_time ?? "18:00"}
                        onChange={(e) =>
                          onChange((prev) =>
                            prev.map((item, i) =>
                              i === idx ? { ...item, end_time: e.target.value } : item
                            )
                          )
                        }
                        className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden [&::-webkit-calendar-picker-indicator]:appearance-none"
                      />
                      <InputGroupAddon>
                        <Clock2Icon className="text-muted-foreground" />
                      </InputGroupAddon>
                    </InputGroup>
                  </div>
                  <WeekdayToggleGroup
                    days={cond.days}
                    onChange={(nextDays) =>
                      onChange((prev) =>
                        prev.map((item, i) =>
                          i === idx ? { ...item, days: nextDays } : item
                        )
                      )
                    }
                  />
                </div>
              ) : (
                <div className="order-4 col-span-full grid grid-cols-10 gap-2 @md:order-none @xl:contents">
                  {isDevice ? (
                    <DeviceTargetPicker
                      purpose="condition"
                      deviceId={cond.target_id}
                      pointId={cond.point_id}
                      fallbackDevice={cond.device}
                      initialDevices={devices}
                      deviceClassName={
                        hasMultiPoints
                          ? "col-span-6 min-w-0 @xl:w-auto @xl:min-w-44 @xl:max-w-full"
                          : isChanged
                            ? "col-span-6 min-w-0 @xl:w-auto @xl:min-w-52 @xl:max-w-full"
                            : "col-span-10 min-w-0 @xl:w-auto @xl:min-w-48 @xl:max-w-full"
                      }
                      pointClassName="col-span-4 min-w-0 @xl:w-auto @xl:min-w-36 @xl:max-w-full"
                      onHydrateDevice={handleHydrateDevice}
                      onSelect={(dev, pt, isDefaultPrimary) =>
                        onChange((prev) =>
                          prev.map((item, i) => {
                            if (i !== idx) return item
                            const nextAllowed = getAllowedOperatorsForPoint(pt)
                            const prevOp = item.operator ?? "eq"
                            return {
                              ...item,
                              target_id: dev.id,
                              point_id: isDefaultPrimary || !pt ? undefined : pt.id,
                              device: { id: dev.id, name: dev.name },
                              target: pt ? { id: pt.id, name: pt.name } : undefined,
                              operator: nextAllowed.includes(prevOp) ? prevOp : "eq",
                              value: getDefaultValueForPoint(pt, "condition", ioValueLabels),
                            }
                          })
                        )
                      }
                    />
                  ) : (
                    <div
                      className={
                        isChanged
                          ? "col-span-6 min-w-0 @xl:w-auto @xl:min-w-52 @xl:max-w-full"
                          : "col-span-10 min-w-0 @xl:w-auto @xl:min-w-48 @xl:max-w-full"
                      }
                    >
                      <IOPointCombobox
                        value={cond.target_id}
                        fallbackTarget={cond.target}
                        initialItems={ioPoints}
                        onHydrate={handleHydratePoint}
                        onSelect={(pt) =>
                          onChange((prev) =>
                            prev.map((item, i) => {
                              if (i !== idx) return item
                              const nextAllowed = getAllowedOperatorsForPoint(pt)
                              const prevOp = item.operator ?? "eq"
                              return {
                                ...item,
                                target_id: pt.id,
                                target: { id: pt.id, name: pt.name },
                                operator: nextAllowed.includes(prevOp) ? prevOp : "eq",
                                value: getDefaultValueForPoint(pt, "condition", ioValueLabels),
                              }
                            })
                          )
                        }
                      />
                    </div>
                  )}

                  <div
                    className={
                      isChanged && hasMultiPoints
                        ? "col-span-10 min-w-0 @xl:w-auto @xl:min-w-20 @xl:max-w-full"
                        : "col-span-4 min-w-0 @xl:w-auto @xl:min-w-20 @xl:max-w-full"
                    }
                  >
                    <Select
                      value={cond.operator ?? "eq"}
                      onValueChange={(v) =>
                        onChange((prev) =>
                          prev.map((item, i) =>
                            i === idx
                              ? { ...item, operator: v as ConditionItem["operator"] }
                              : item
                          )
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
                  </div>

                  {!isChanged && (
                    <div className="col-span-6 min-w-0 @xl:w-auto @xl:min-w-36 @xl:max-w-full">
                      <StepValueInput
                        point={selectedPt}
                        mode="condition"
                        value={cond.value}
                        onChange={(val) =>
                          onChange((prev) =>
                            prev.map((item, i) =>
                              i === idx ? { ...item, value: val } : item
                            )
                          )
                        }
                      />
                    </div>
                  )}
                </div>
              )}
            </div>

            <Button
              type="button"
              size="icon-sm"
              variant="destructive"
              className="order-3 shrink-0"
              aria-label={t.common.delete}
              onClick={onRemove}
            >
              <Trash2 />
            </Button>
          </>
        )
      }}
    />
  )
}
