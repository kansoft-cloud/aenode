export const IO_STATUS_COLORS = [
  "green",
  "cyan",
  "blue",
  "purple",
  "yellow",
  "orange",
  "red",
  "pink",
  "gray",
] as const

export type IOStatusColor = (typeof IO_STATUS_COLORS)[number]

export interface IOStatusColorStyle {
  dot: string
  text: string
  iconBg: string
  ring: string
}

export const IO_STATUS_COLOR_STYLES: Record<string, IOStatusColorStyle> = {
  green: {
    dot: "bg-emerald-500",
    text: "text-emerald-600 dark:text-emerald-400",
    iconBg: "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400",
    ring: "ring-2 ring-emerald-500/60",
  },
  cyan: {
    dot: "bg-cyan-500",
    text: "text-cyan-600 dark:text-cyan-400",
    iconBg: "bg-cyan-500/15 text-cyan-600 dark:text-cyan-400",
    ring: "ring-2 ring-cyan-500/60",
  },
  blue: {
    dot: "bg-blue-500",
    text: "text-blue-600 dark:text-blue-400",
    iconBg: "bg-blue-500/15 text-blue-600 dark:text-blue-400",
    ring: "ring-2 ring-blue-500/60",
  },
  purple: {
    dot: "bg-purple-500",
    text: "text-purple-600 dark:text-purple-400",
    iconBg: "bg-purple-500/15 text-purple-600 dark:text-purple-400",
    ring: "ring-2 ring-purple-500/60",
  },
  yellow: {
    dot: "bg-amber-500",
    text: "text-amber-600 dark:text-amber-400",
    iconBg: "bg-amber-500/15 text-amber-600 dark:text-amber-400",
    ring: "ring-2 ring-amber-500/60",
  },
  amber: {
    dot: "bg-amber-500",
    text: "text-amber-600 dark:text-amber-400",
    iconBg: "bg-amber-500/15 text-amber-600 dark:text-amber-400",
    ring: "ring-2 ring-amber-500/60",
  },
  orange: {
    dot: "bg-orange-500",
    text: "text-orange-600 dark:text-orange-400",
    iconBg: "bg-orange-500/15 text-orange-600 dark:text-orange-400",
    ring: "ring-2 ring-orange-500/60",
  },
  red: {
    dot: "bg-red-500",
    text: "text-red-600 dark:text-red-400",
    iconBg: "bg-red-500/15 text-red-600 dark:text-red-400",
    ring: "ring-2 ring-red-500/60",
  },
  pink: {
    dot: "bg-pink-500",
    text: "text-pink-600 dark:text-pink-400",
    iconBg: "bg-pink-500/15 text-pink-600 dark:text-pink-400",
    ring: "ring-2 ring-pink-500/60",
  },
  gray: {
    dot: "bg-muted-foreground",
    text: "text-muted-foreground",
    iconBg: "bg-muted text-muted-foreground",
    ring: "",
  },
}

export function getIOStatusColorStyle(color?: string): IOStatusColorStyle {
  return IO_STATUS_COLOR_STYLES[color ?? "gray"] ?? IO_STATUS_COLOR_STYLES.gray
}

export interface IOAlarmSeverityStyle {
  dot: string
  text: string
  iconBg: string
  cardClass: string
}

const IO_ALARM_SEVERITY_STYLES: Record<string, IOAlarmSeverityStyle> = {
  info: {
    dot: "bg-blue-500",
    text: "text-blue-600 dark:text-blue-400",
    iconBg: "bg-blue-500/15 text-blue-600 dark:text-blue-400",
    cardClass: "",
  },
  warning: {
    dot: "bg-amber-500",
    text: "text-amber-600 dark:text-amber-400",
    iconBg: "bg-amber-500/15 text-amber-600 dark:text-amber-400",
    cardClass: "ring-2 ring-amber-500/70 bg-amber-500/5 alarm-pulse-warning",
  },
  critical: {
    dot: "bg-red-500",
    text: "text-red-600 dark:text-red-400",
    iconBg: "bg-red-500/15 text-red-600 dark:text-red-400",
    cardClass: "ring-2 ring-red-500/70 bg-red-500/5 alarm-pulse-danger",
  },
}

export function getIOAlarmSeverityStyle(severity?: string): IOAlarmSeverityStyle {
  return IO_ALARM_SEVERITY_STYLES[severity ?? "critical"] ?? IO_ALARM_SEVERITY_STYLES.critical
}

export type IODataType = "boolean" | "integer" | "float" | "string"

export interface IOValueLabels {
  on: string
  off: string
  alarmActive: string
  alarmInactive: string
}

export interface LevelConfig {
  min: number
  max: number
  step: number
  current: number | null
}

export interface ButtonConfig {
  actionRaw: string
  confirmBeforeSend: boolean
  cooldownSec: number
}

export interface IOPointDisplayInput {
  role?: string
  data_type?: string
  unit?: string
  value?: unknown
  last_value?: unknown
  config?: string
}

export interface IOPointDisplayInfo {
  hasValue: boolean
  display: string
  statusColor?: string
  isAlarmActive: boolean
  alarmSeverity?: string
  isSwitchOn: boolean
  switchOnRaw: string
  switchOffRaw: string
  selectOptions: { value: string; label: string }[]
  levelConfig: LevelConfig
  buttonConfig: ButtonConfig
}

function normalizeComparable(raw: string, dataType: IODataType): string {
  const trimmed = raw.trim()
  if (dataType === "boolean") {
    const low = trimmed.toLowerCase()
    if (low === "true" || low === "1") return "true"
    if (low === "false" || low === "0") return "false"
    return low
  }
  if (dataType === "integer" || dataType === "float") {
    const n = Number(trimmed)
    return Number.isFinite(n) ? String(n) : trimmed
  }
  return trimmed
}

export function parseIOValue(raw: string, dataType: IODataType): unknown {
  if (dataType === "boolean") {
    const low = raw.trim().toLowerCase()
    return low === "true" || low === "1"
  }
  if (dataType === "integer" || dataType === "float") {
    const n = Number(raw)
    return Number.isFinite(n) ? n : raw
  }
  return raw
}

export function getIOPointDisplayInfo(
  pt: IOPointDisplayInput,
  labels: IOValueLabels
): IOPointDisplayInfo {
  const role = pt.role || "switch_control"
  const dataType = (pt.data_type || "boolean") as IODataType
  const rawSource = pt.value !== undefined && pt.value !== null ? pt.value : pt.last_value
  const hasValue =
    rawSource !== undefined &&
    rawSource !== null &&
    rawSource !== "" &&
    rawSource !== "<nil>"
  const rawVal = hasValue ? String(rawSource) : ""
  const comp = (v: string) => normalizeComparable(v, dataType)

  let parsed: Record<string, unknown> = {}
  if (pt.config) {
    try {
      parsed = JSON.parse(pt.config) as Record<string, unknown>
    } catch {
      parsed = {}
    }
  }

  const switchOnRaw = parsed.onValue != null ? String(parsed.onValue) : "true"
  const switchOffRaw = parsed.offValue != null ? String(parsed.offValue) : "false"
  const isSwitchOn = hasValue && comp(rawVal) === comp(switchOnRaw)
  const isSwitchOff = hasValue && comp(rawVal) === comp(switchOffRaw)

  const selectOptions = Array.isArray(parsed.options)
    ? parsed.options.map((o: Record<string, unknown>) => ({
        value: String(o.value ?? ""),
        label: String(o.label ?? ""),
      }))
    : []

  const statusMappings = Array.isArray(parsed.mapping)
    ? parsed.mapping.map((m: Record<string, unknown>) => ({
        value: String(m.value ?? ""),
        label: String(m.label ?? ""),
        color: String(m.color ?? "gray"),
      }))
    : []

  const cond = (parsed.condition as Record<string, unknown>) ?? {}
  const alarmMode =
    typeof parsed.mode === "string"
      ? parsed.mode
      : dataType === "boolean"
        ? "boolean"
        : dataType === "string"
          ? "enum"
          : "threshold"
  const alarmSeverity = typeof parsed.severity === "string" ? parsed.severity : "warning"
  const alarmActiveLabel =
    parsed.activeLabel != null ? String(parsed.activeLabel) : labels.alarmActive
  const alarmInactiveLabel =
    parsed.inactiveLabel != null ? String(parsed.inactiveLabel) : labels.alarmInactive
  const alarmActiveWhen = cond.activeWhen !== undefined ? Boolean(cond.activeWhen) : true
  const alarmEnumMappings = Array.isArray(cond.mapping)
    ? cond.mapping.map((m: Record<string, unknown>) => ({
        value: String(m.value ?? ""),
        label: String(m.label ?? ""),
        severity: String(m.severity ?? alarmSeverity),
      }))
    : []

  let display = "-"
  let statusColor: string | undefined
  let isAlarmActive = false
  let effectiveAlarmSeverity: string | undefined = alarmSeverity

  if (hasValue) {
    switch (role) {
      case "switch_control":
        display = isSwitchOn ? labels.on : isSwitchOff ? labels.off : rawVal
        break
      case "status": {
        const match = statusMappings.find((m) => comp(m.value) === comp(rawVal))
        if (match?.color) statusColor = match.color
        if (match?.label) {
          display = match.label
        } else if (dataType === "boolean") {
          display = comp(rawVal) === "true" ? labels.on : labels.off
        } else {
          display = pt.unit ? `${rawVal} ${pt.unit}` : rawVal
        }
        break
      }
      case "select_control": {
        const match = selectOptions.find((o) => comp(o.value) === comp(rawVal))
        display = match?.label || rawVal
        break
      }
      case "alarm": {
        if (alarmMode === "boolean") {
          isAlarmActive = (comp(rawVal) === "true") === alarmActiveWhen
          display = isAlarmActive ? alarmActiveLabel : alarmInactiveLabel
        } else if (alarmMode === "enum") {
          const match = alarmEnumMappings.find((m) => comp(m.value) === comp(rawVal))
          display = match?.label || rawVal
          if (match) {
            effectiveAlarmSeverity = match.severity
            isAlarmActive = match.severity !== "normal" && match.severity !== "none"
          }
        } else if (alarmMode === "threshold" || alarmMode === "range") {
          const num = Number(rawVal)
          if (Number.isFinite(num)) {
            if (alarmMode === "threshold") {
              const th = Number(cond.threshold ?? 50)
              const op = String(cond.operator ?? "gt")
              if (Number.isFinite(th)) {
                isAlarmActive =
                  op === "gt"
                    ? num > th
                    : op === "gte"
                      ? num >= th
                      : op === "lt"
                        ? num < th
                        : num <= th
              }
            } else {
              const rMin = Number(cond.min ?? 10)
              const rMax = Number(cond.max ?? 90)
              const rMode = String(cond.rangeMode ?? "outside")
              if (Number.isFinite(rMin) && Number.isFinite(rMax)) {
                isAlarmActive =
                  rMode === "inside" ? num >= rMin && num <= rMax : num < rMin || num > rMax
              }
            }
          }
          display = pt.unit ? `${rawVal} ${pt.unit}` : rawVal
        } else {
          display = pt.unit ? `${rawVal} ${pt.unit}` : rawVal
        }
        break
      }
      case "button_control":
        if (dataType === "boolean") {
          display = comp(rawVal) === "true" ? labels.on : labels.off
        } else {
          display = rawVal
        }
        break
      default:
        display = pt.unit ? `${rawVal} ${pt.unit}` : rawVal
        break
    }
  }

  const minNum = Number(parsed.minValue ?? 0)
  const maxNum = Number(parsed.maxValue ?? 100)
  const stepNum = Number(parsed.step ?? 1)
  const min = Number.isFinite(minNum) ? minNum : 0
  const max = Number.isFinite(maxNum) && maxNum > min ? maxNum : min + 100
  const step = Number.isFinite(stepNum) && stepNum > 0 ? stepNum : 1
  const rawNum = hasValue ? Number(rawVal) : NaN

  const cooldownNum = Number(parsed.cooldown ?? 0)

  return {
    hasValue,
    display,
    statusColor,
    isAlarmActive,
    alarmSeverity: effectiveAlarmSeverity,
    isSwitchOn,
    switchOnRaw,
    switchOffRaw,
    selectOptions,
    levelConfig: {
      min,
      max,
      step,
      current: Number.isFinite(rawNum) ? rawNum : null,
    },
    buttonConfig: {
      actionRaw: parsed.actionValue != null ? String(parsed.actionValue) : "true",
      confirmBeforeSend: Boolean(parsed.confirmBeforeSend),
      cooldownSec: Number.isFinite(cooldownNum) && cooldownNum > 0 ? Math.ceil(cooldownNum) : 0,
    },
  }
}
