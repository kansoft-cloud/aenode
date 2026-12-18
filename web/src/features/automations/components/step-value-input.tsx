import * as React from "react"
import { Input } from "@/components/ui/input"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useI18n } from "@/i18n"
import {
  getIOPointDisplayInfo,
  parseIOValue,
  type IODataType,
} from "@/shared/lib/io-point-display"
import type { ConditionItem } from "../types"

export type ConditionOperator = NonNullable<ConditionItem["operator"]>

const DISCRETE_OPERATORS: ConditionOperator[] = ["eq", "neq", "changed"]
const NUMERIC_OPERATORS: ConditionOperator[] = [
  "eq",
  "neq",
  "gt",
  "gte",
  "lt",
  "lte",
  "changed",
]

export function getAllowedOperatorsForPoint(
  pt: PointValueMeta | undefined
): ConditionOperator[] {
  if (!pt) return DISCRETE_OPERATORS
  const role = pt.role?.toLowerCase().trim()
  const dt = pt.data_type?.toLowerCase().trim()
  if (role === "switch_control" || role === "select_control" || role === "button_control") {
    return DISCRETE_OPERATORS
  }
  if (role === "level_control") {
    return NUMERIC_OPERATORS
  }
  if (dt === "integer" || dt === "float") {
    return NUMERIC_OPERATORS
  }
  return DISCRETE_OPERATORS
}

export interface PointValueMeta {
  role?: string
  data_type?: string
  unit?: string
  config?: string
}

export function parseInputValue(raw: string): unknown {
  if (raw === "true") return true
  if (raw === "false") return false
  if (raw !== "" && !Number.isNaN(Number(raw))) return Number(raw)
  return raw
}

export function getDefaultValueForPoint(
  pt: PointValueMeta | undefined,
  mode: "condition" | "action",
  labels: { on: string; off: string; alarmActive: string; alarmInactive: string }
): unknown {
  if (!pt) return true
  const info = getIOPointDisplayInfo(pt, labels)
  const dt = (pt.data_type || "boolean") as IODataType
  if (pt.role === "button_control" && mode === "action") {
    return parseIOValue(info.buttonConfig.actionRaw || "true", dt)
  }
  if (pt.role === "select_control" && info.selectOptions.length > 0) {
    return parseIOValue(info.selectOptions[0].value, dt)
  }
  if (pt.role === "level_control") {
    return info.levelConfig.min
  }
  if (pt.role === "switch_control" || dt === "boolean") {
    return parseIOValue(info.switchOnRaw || "true", dt)
  }
  if (dt === "integer" || dt === "float") {
    return 0
  }
  return ""
}

interface StepValueInputProps {
  point?: PointValueMeta
  mode: "condition" | "action"
  value: unknown
  onChange: (next: unknown) => void
}

export function StepValueInput({
  point,
  mode,
  value,
  onChange,
}: StepValueInputProps) {
  const { t } = useI18n()
  const labels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  const info = React.useMemo(
    () => (point ? getIOPointDisplayInfo(point, labels) : null),
    [labels, point]
  )
  const dataType = (point?.data_type || "boolean") as IODataType
  const role = point?.role

  if (role === "button_control" && mode === "action") {
    return (
      <div className="flex h-9 items-center truncate rounded-md border bg-muted/40 px-3 text-sm text-muted-foreground">
        {t.automations.rules.triggerActionLabel}
      </div>
    )
  }

  if (role === "select_control" && info && info.selectOptions.length > 0) {
    const currentStr = String(value ?? info.selectOptions[0].value)
    return (
      <Select
        value={currentStr}
        onValueChange={(v) => onChange(parseIOValue(v, dataType))}
      >
        <SelectTrigger className="w-full min-w-0">
          <SelectValue />
        </SelectTrigger>
        <SelectContent className="max-w-[min(22rem,90vw)]">
          <SelectGroup>
            {info.selectOptions.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label || opt.value}
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    )
  }

  if (role === "switch_control" || dataType === "boolean") {
    const onRaw = info?.switchOnRaw || "true"
    const offRaw = info?.switchOffRaw || "false"
    const strVal =
      value === false || String(value).toLowerCase() === offRaw.toLowerCase() || String(value) === "false"
        ? offRaw
        : onRaw

    return (
      <Select
        value={strVal}
        onValueChange={(v) => onChange(parseIOValue(v, dataType))}
      >
        <SelectTrigger className="w-full min-w-0">
          <SelectValue />
        </SelectTrigger>
        <SelectContent className="max-w-[min(22rem,90vw)]">
          <SelectGroup>
            <SelectItem value={onRaw}>{t.automations.rules.onLabel}</SelectItem>
            <SelectItem value={offRaw}>{t.automations.rules.offLabel}</SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>
    )
  }

  if (role === "level_control" || dataType === "integer" || dataType === "float") {
    const isLevel = role === "level_control" && info !== null
    const rawVal = value === undefined || value === null ? "" : String(value)
    return (
      <InputGroup>
        <InputGroupInput
          type="number"
          min={isLevel ? info.levelConfig.min : undefined}
          max={isLevel ? info.levelConfig.max : undefined}
          step={isLevel ? info.levelConfig.step : dataType === "float" ? "any" : 1}
          value={rawVal}
          onChange={(e) => {
            const raw = e.target.value
            onChange(raw === "" ? "" : Number(raw))
          }}
          placeholder={t.automations.rules.value}
        />
        {point?.unit && (
          <InputGroupAddon align="inline-end">{point.unit}</InputGroupAddon>
        )}
      </InputGroup>
    )
  }

  return (
    <Input
      value={String(value ?? "")}
      onChange={(e) => onChange(parseInputValue(e.target.value))}
      placeholder={t.automations.rules.value}
    />
  )
}
