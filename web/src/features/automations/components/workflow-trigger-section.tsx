import * as React from "react"
import { Activity, CalendarClock, Cpu, Plus, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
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
import type {
  AutomationDeviceOption,
  AutomationTriggerItem,
  ScheduleSpec,
  ServerTimeInfo,
  SimpleIOPoint,
} from "../types"
import { DeviceTargetPicker, getDefaultDevicePoint } from "./device-target-combobox"
import { useHydratedDeviceMap, useHydratedIOPointMap } from "./rule-step-cards"
import { IOPointCombobox } from "./rule-target-comboboxes"
import { ScheduleConditionFields, ALL_WEEKDAYS } from "./schedule-condition-fields"
import {
  getAllowedOperatorsForPoint,
  getDefaultValueForPoint,
  StepValueInput,
} from "./step-value-input"

function newLocalId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID()
  }
  return `id-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`
}

function getTriggerScheduleSpec(trig: AutomationTriggerItem): ScheduleSpec {
  if (trig.schedule) return trig.schedule
  if (trig.value && typeof trig.value === "object") {
    return trig.value as ScheduleSpec
  }
  return { mode: "cron", time: "08:00" }
}

interface WorkflowTriggerSectionProps {
  triggers: AutomationTriggerItem[]
  serverTime?: ServerTimeInfo | null
  ioPoints: SimpleIOPoint[]
  devices: AutomationDeviceOption[]
  onChange: React.Dispatch<React.SetStateAction<AutomationTriggerItem[]>>
}

export function WorkflowTriggerSection({
  triggers,
  serverTime,
  ioPoints,
  devices,
  onChange,
}: WorkflowTriggerSectionProps) {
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

  const handleAddTrigger = () => {
    onChange((prev) => [
      ...prev,
      { id: newLocalId(), name: nextDefaultTriggerName(prev), type: "" },
    ])
  }

  return (
    <Card
      size="sm"
      className="border border-sky-600/35 bg-sky-600/[0.03] ring-0 dark:border-sky-400/30"
    >
      <CardHeader>
        <div className="min-w-0">
          <CardTitle className="flex items-center gap-2 text-sm">
            <span className="inline-flex size-6 items-center justify-center rounded-md bg-sky-600/20 text-sky-800 dark:bg-sky-500/20 dark:text-sky-300">
              <Activity className="size-3.5" />
            </span>
            <span>{t.automations.workflows.triggers}</span>
          </CardTitle>
        </div>
        <CardAction>
          <Button type="button" size="sm" variant="outline" onClick={handleAddTrigger}>
            <Plus data-icon="inline-start" />
            <span>{t.automations.workflows.addTrigger}</span>
          </Button>
        </CardAction>
      </CardHeader>

      <CardContent className="flex flex-col gap-2">
        {triggers.length === 0 ? (
          <div className="rounded-lg border border-dashed border-sky-600/30 px-3 py-4 text-center text-xs text-muted-foreground">
            {t.automations.workflows.emptyTriggers}
          </div>
        ) : (
          triggers.map((trig, idx) => {
            const trigType = trig.type ?? ""
            const isUnselected = trigType === ""
            const isSchedule = trigType === "schedule"
            const isDevice = trigType === "device"
            const selectedDev =
              isDevice && trig.target_id ? deviceMap.get(trig.target_id) : undefined
            const resolvedDevPoint = selectedDev
              ? (trig.point_id
                  ? selectedDev.points.find((p) => p.id === trig.point_id)
                  : undefined) ?? getDefaultDevicePoint(selectedDev, "condition")
              : undefined
            const selectedPt = isDevice
              ? resolvedDevPoint
              : trig.target_id
                ? ioMap.get(trig.target_id)
                : undefined
            const isChanged = trig.operator === "changed"
            const hasMultiPoints = Boolean(
              isDevice && selectedDev && selectedDev.points.length >= 2
            )
            const currentOp = trig.operator ?? "eq"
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
              <div
                key={trig.id}
                className="flex flex-col gap-2 rounded-lg border bg-background p-2.5 sm:flex-row sm:flex-wrap sm:items-center"
              >
                <div className="flex items-center gap-2 sm:contents">
                  <div className="flex size-7 shrink-0 items-center justify-center rounded-md bg-sky-600/20 text-sky-800 dark:bg-sky-500/20 dark:text-sky-300">
                    {isSchedule ? (
                      <CalendarClock className="size-3.5" />
                    ) : isDevice ? (
                      <Cpu className="size-3.5" />
                    ) : (
                      <Activity className="size-3.5" />
                    )}
                  </div>

                  <Input
                    value={trig.name ?? ""}
                    placeholder={t.automations.workflows.triggerDefaultName.replace(
                      "{{n}}",
                      String(idx + 1)
                    )}
                    aria-label={t.automations.workflows.triggerNamePlaceholder}
                    className="min-w-0 flex-1 border-transparent bg-transparent px-2 text-sm font-medium shadow-none hover:border-input focus-visible:border-input focus-visible:bg-background sm:w-28 sm:flex-none md:w-32"
                    onChange={(e) =>
                      onChange((prev) =>
                        prev.map((item, i) =>
                          i === idx ? { ...item, name: e.target.value } : item
                        )
                      )
                    }
                  />

                  <Button
                    type="button"
                    size="icon-sm"
                    variant="destructive"
                    className="shrink-0 sm:order-last sm:ml-auto"
                    aria-label={t.common.delete}
                    onClick={() => onChange((prev) => prev.filter((_, i) => i !== idx))}
                  >
                    <Trash2 />
                  </Button>
                </div>

                <div className="flex flex-col gap-1.5 sm:contents">
                  <div className="w-full min-w-0 sm:w-auto sm:min-w-28">
                    <Select
                      value={trigType}
                      onValueChange={(nextType) => {
                        onChange((prev) =>
                          prev.map((item, i) => {
                            if (i !== idx) return item
                            if (nextType === "schedule") {
                              return {
                                id: item.id,
                                name: item.name,
                                type: "schedule",
                                schedule: { mode: "cron", time: "08:00", days: [...ALL_WEEKDAYS] },
                              }
                            }
                            if (nextType === "device") {
                              return {
                                id: item.id,
                                name: item.name,
                                type: "device",
                                target_id: "",
                                operator: "eq",
                                value: true,
                              }
                            }
                            return {
                              id: item.id,
                              name: item.name,
                              type: "io_point",
                              target_id: "",
                              operator: "eq",
                              value: true,
                            }
                          })
                        )
                      }}
                    >
                      <SelectTrigger className="w-full min-w-0 sm:w-auto sm:min-w-28">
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
                  </div>

                  {isUnselected ? null : isSchedule ? (
                    <div className="min-w-0 flex-1">
                      <ScheduleConditionFields
                        schedule={getTriggerScheduleSpec(trig)}
                        serverTime={serverTime}
                        onChange={(nextSpec) =>
                          onChange((prev) =>
                            prev.map((item, i) =>
                              i === idx
                                ? {
                                    id: item.id,
                                    name: item.name,
                                    type: "schedule",
                                    schedule: nextSpec,
                                    value: nextSpec,
                                  }
                                : item
                            )
                          )
                        }
                      />
                    </div>
                  ) : (
                    <>
                      {isDevice ? (
                        <DeviceTargetPicker
                          purpose="condition"
                          deviceId={trig.target_id}
                          pointId={trig.point_id}
                          fallbackDevice={trig.device}
                          initialDevices={devices}
                          deviceClassName={
                            hasMultiPoints
                              ? "w-full min-w-0 sm:w-44 sm:flex-none"
                              : "w-full min-w-0 sm:w-48 sm:flex-none"
                          }
                          pointClassName="w-full min-w-0 sm:w-32 sm:flex-none"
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
                        <div className="w-full min-w-0 sm:w-48 sm:flex-none">
                          <IOPointCombobox
                            value={trig.target_id}
                            fallbackTarget={trig.target}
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
                          isChanged
                            ? "grid grid-cols-1 gap-1.5 sm:contents"
                            : "grid grid-cols-2 gap-1.5 sm:contents"
                        }
                      >
                        <div className="min-w-0 sm:w-auto sm:min-w-24">
                          <Select
                            value={trig.operator ?? "eq"}
                            onValueChange={(v) =>
                              onChange((prev) =>
                                prev.map((item, i) =>
                                  i === idx
                                    ? { ...item, operator: v as AutomationTriggerItem["operator"] }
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
                              value={trig.value}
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
                    </>
                  )}
                </div>
              </div>
            )
          })
        )}
      </CardContent>
    </Card>
  )
}
