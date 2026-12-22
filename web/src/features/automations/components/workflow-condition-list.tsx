import * as React from "react"
import { Clock2Icon, Plus, Trash2 } from "lucide-react"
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
import { cn } from "@/lib/utils"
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
  headerLeading?: React.ReactNode
  headerTrailing?: React.ReactNode
  addButtonPlacement?: "header" | "footer" | "none"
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
  headerLeading,
  headerTrailing,
  addButtonPlacement = "footer",
}: WorkflowConditionListProps) {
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

  const handleAdd = () => {
    onChange([...conditions, { type: "device", target_id: "", operator: "eq", value: true }])
  }

  const triggerLabel = (trig: AutomationTriggerItem, idx: number) =>
    trig.name?.trim() ||
    t.automations.workflows.triggerDefaultName.replace("{{n}}", String(idx + 1))

  const showHeaderAdd = addButtonPlacement === "header" && !disabled
  const hasHeader = Boolean(
    headerLeading || conditions.length >= 2 || headerTrailing || showHeaderAdd
  )

  return (
    <div className="flex flex-col gap-2">
      {hasHeader && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            {headerLeading}
            {conditions.length >= 2 && (
              <ToggleGroup
                type="single"
                variant="outline"
                size="sm"
                spacing={0}
                disabled={disabled}
                value={conditionLogic}
                onValueChange={(val) => {
                  if (val === "and" || val === "or") onLogicChange(val)
                }}
              >
                <ToggleGroupItem
                  value="and"
                  className={`h-6 px-2 text-xs ${TOGGLE_ITEM_SELECTED_CLASS}`}
                >
                  {t.automations.workflows.logicAnd}
                </ToggleGroupItem>
                <ToggleGroupItem
                  value="or"
                  className={`h-6 px-2 text-xs ${TOGGLE_ITEM_SELECTED_CLASS}`}
                >
                  {t.automations.workflows.logicOr}
                </ToggleGroupItem>
              </ToggleGroup>
            )}
          </div>

          {(showHeaderAdd || headerTrailing) && (
            <div className="flex shrink-0 items-center gap-1">
              {showHeaderAdd && (
                <Button type="button" size="xs" variant="outline" onClick={handleAdd}>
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
        <div className="rounded-md border border-dashed px-3 py-2 text-center text-xs text-muted-foreground">
          {t.automations.workflows.emptyConditions}
        </div>
      ) : (
        conditions.map((cond, idx) => {
          const condType = cond.type ?? "io_point"
          const isTime = condType === "time_range"
          const isDevice = condType === "device"
          const isTriggerCond = condType === "trigger"
          const isTriggerMissing = Boolean(
            isTriggerCond &&
              cond.target_id &&
              !triggers.some((tr) => tr.id === cond.target_id)
          )
          const selectedDev =
            isDevice && cond.target_id ? deviceMap.get(cond.target_id) : undefined
          const resolvedDevPoint = selectedDev
            ? (cond.point_id
                ? selectedDev.points.find((p) => p.id === cond.point_id)
                : undefined) ?? getDefaultDevicePoint(selectedDev, "condition")
            : undefined
          const selectedPt = isDevice
            ? resolvedDevPoint
            : cond.target_id
              ? ioMap.get(cond.target_id)
              : undefined
          const isChanged = cond.operator === "changed"
          const hasMultiPoints = Boolean(
            isDevice && selectedDev && selectedDev.points.length >= 2
          )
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

          return (
            <div
              key={idx}
              className="flex flex-col gap-2 rounded-lg border bg-background/70 p-2.5 sm:flex-row sm:flex-wrap sm:items-center"
            >
              <div className="flex items-center gap-2 sm:contents">
                <div className="min-w-0 flex-1 sm:w-auto sm:min-w-28 sm:flex-none">
                  <Select
                    disabled={disabled}
                    value={condType}
                    onValueChange={(nextType) => {
                      const next = conditions.map((item, i) => {
                        if (i !== idx) return item
                        if (nextType === "trigger") {
                          return {
                            type: "trigger" as const,
                            target_id: triggers[0]?.id ?? "",
                          }
                        }
                        if (nextType === "time_range") {
                          return {
                            type: "time_range" as const,
                            start_time: "08:00",
                            end_time: "18:00",
                            days: [...ALL_WEEKDAYS],
                          }
                        }
                        if (nextType === "device") {
                          return {
                            type: "device" as const,
                            target_id: "",
                            operator: "eq" as const,
                            value: true,
                          }
                        }
                        return {
                          type: "io_point" as const,
                          target_id: "",
                          operator: "eq" as const,
                          value: true,
                        }
                      })
                      onChange(next)
                    }}
                  >
                    <SelectTrigger className="w-full min-w-0">
                      <SelectValue />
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
                </div>

                {!disabled && (
                  <Button
                    type="button"
                    size="icon-sm"
                    variant="destructive"
                    className="shrink-0 sm:order-last sm:ml-auto"
                    aria-label={t.common.delete}
                    onClick={() => onChange(conditions.filter((_, i) => i !== idx))}
                  >
                    <Trash2 />
                  </Button>
                )}
              </div>

              {isTriggerCond ? (
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <Select
                    disabled={disabled}
                    value={isTriggerMissing ? "" : (cond.target_id ?? "")}
                    onValueChange={(val) =>
                      onChange(
                        conditions.map((item, i) =>
                          i === idx ? { ...item, target_id: val } : item
                        )
                      )
                    }
                  >
                    <SelectTrigger
                      className={cn(
                        "w-full min-w-0 sm:w-56",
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
                    <span className="text-[11px] text-destructive">
                      {t.automations.workflows.triggerMissing}
                    </span>
                  )}
                </div>
              ) : isTime ? (
                <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <InputGroup className="min-w-0 flex-1 sm:w-28 sm:flex-none">
                      <InputGroupInput
                        type="time"
                        disabled={disabled}
                        value={cond.start_time ?? "08:00"}
                        onChange={(e) =>
                          onChange(
                            conditions.map((item, i) =>
                              i === idx ? { ...item, start_time: e.target.value } : item
                            )
                          )
                        }
                        className="appearance-none text-xs [&::-webkit-calendar-picker-indicator]:hidden"
                      />
                      <InputGroupAddon>
                        <Clock2Icon className="size-3.5 text-muted-foreground" />
                      </InputGroupAddon>
                    </InputGroup>
                    <span className="text-xs text-muted-foreground">→</span>
                    <InputGroup className="min-w-0 flex-1 sm:w-28 sm:flex-none">
                      <InputGroupInput
                        type="time"
                        disabled={disabled}
                        value={cond.end_time ?? "18:00"}
                        onChange={(e) =>
                          onChange(
                            conditions.map((item, i) =>
                              i === idx ? { ...item, end_time: e.target.value } : item
                            )
                          )
                        }
                        className="appearance-none text-xs [&::-webkit-calendar-picker-indicator]:hidden"
                      />
                      <InputGroupAddon>
                        <Clock2Icon className="size-3.5 text-muted-foreground" />
                      </InputGroupAddon>
                    </InputGroup>
                  </div>
                  <WeekdayToggleGroup
                    days={cond.days}
                    onChange={(nextDays) =>
                      onChange(
                        conditions.map((item, i) =>
                          i === idx ? { ...item, days: nextDays } : item
                        )
                      )
                    }
                  />
                </div>
              ) : (
                <div className="flex min-w-0 flex-1 flex-col gap-1.5 sm:contents">
                  {isDevice ? (
                    <DeviceTargetPicker
                      purpose="condition"
                      deviceId={cond.target_id}
                      pointId={cond.point_id}
                      fallbackDevice={cond.device}
                      initialDevices={devices}
                      deviceClassName={
                        hasMultiPoints
                          ? "w-full min-w-0 sm:w-44 sm:flex-none"
                          : "w-full min-w-0 sm:w-48 sm:flex-none"
                      }
                      pointClassName="w-full min-w-0 sm:w-32 sm:flex-none"
                      onHydrateDevice={handleHydrateDevice}
                      onSelect={(dev, pt, isDefaultPrimary) =>
                        onChange(
                          conditions.map((item, i) => {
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
                    <div className="w-full min-w-0 sm:w-48 sm:flex-none">
                      <IOPointCombobox
                        value={cond.target_id}
                        fallbackTarget={cond.target}
                        initialItems={ioPoints}
                        onHydrate={handleHydratePoint}
                        onSelect={(pt) =>
                          onChange(
                            conditions.map((item, i) => {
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
                      isChanged
                        ? "grid grid-cols-1 gap-1.5 sm:contents"
                        : "grid grid-cols-2 gap-1.5 sm:contents"
                    }
                  >
                    <div className="min-w-0 sm:w-auto sm:min-w-24">
                      <Select
                        disabled={disabled}
                        value={cond.operator ?? "eq"}
                        onValueChange={(v) =>
                          onChange(
                            conditions.map((item, i) =>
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
                      <div className="min-w-0 sm:w-32 sm:flex-none">
                        <StepValueInput
                          point={selectedPt}
                          mode="condition"
                          value={cond.value}
                          onChange={(val) =>
                            onChange(
                              conditions.map((item, i) =>
                                i === idx ? { ...item, value: val } : item
                              )
                            )
                          }
                        />
                      </div>
                    )}
                  </div>
                </div>
              )}
            </div>
          )
        })
      )}

      {!disabled && addButtonPlacement === "footer" && (
        <div className="flex justify-end">
          <Button type="button" size="xs" variant="outline" onClick={handleAdd}>
            <Plus data-icon="inline-start" />
            <span>{t.automations.workflows.addConditionShort}</span>
          </Button>
        </div>
      )}
    </div>
  )
}
