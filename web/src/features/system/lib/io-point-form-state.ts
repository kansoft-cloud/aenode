import {
  allowedAlarmModes,
  normalizeRoleSelection,
  type AlarmMode,
  type IODataType,
  type IOFormState,
  type IORole,
  type SelectOptionRow,
  type StatusMappingRow,
} from "./io-point-rules"
import type { IOPointItem } from "../types";

export function makeRowId(): string {
  return Math.random().toString(36).slice(2, 10)
}

export function sanitizeIntegerInput(raw: string, allowNegative = false): string {
  const neg = allowNegative && raw.startsWith("-") ? "-" : ""
  return neg + raw.replace(/\D+/g, "")
}

export function sanitizeDecimalInput(raw: string, allowNegative = false): string {
  const normalized = raw.replace(/,/g, ".")
  const neg = allowNegative && normalized.startsWith("-") ? "-" : ""
  const body = normalized.replace(/[^0-9.]/g, "")
  const dotIdx = body.indexOf(".")
  if (dotIdx === -1) return neg + body
  return neg + body.slice(0, dotIdx + 1) + body.slice(dotIdx + 1).replace(/\./g, "")
}

export function sanitizeByDataType(
  raw: string,
  dataType: IODataType,
  allowNegative = true
): string {
  if (dataType === "integer") return sanitizeIntegerInput(raw, allowNegative)
  if (dataType === "float") return sanitizeDecimalInput(raw, allowNegative)
  return raw
}

export function inputModeForDataType(
  dataType: IODataType
): "numeric" | "decimal" | "text" {
  if (dataType === "integer") return "numeric"
  if (dataType === "float") return "decimal"
  return "text"
}

function defaultStatusMappings(dataType: IODataType): StatusMappingRow[] {
  if (dataType === "boolean") {
    return [
      { id: makeRowId(), value: "true", label: "Bật", color: "green" },
      { id: makeRowId(), value: "false", label: "Tắt", color: "gray" },
    ]
  }
  if (dataType === "float") {
    return [
      { id: makeRowId(), value: "1.0", label: "Hoạt động", color: "green" },
      { id: makeRowId(), value: "0.0", label: "Dừng", color: "gray" },
    ]
  }
  if (dataType === "string") {
    return [
      { id: makeRowId(), value: "OK", label: "Bình thường", color: "green" },
      { id: makeRowId(), value: "ERR", label: "Lỗi", color: "red" },
    ]
  }
  return [
    { id: makeRowId(), value: "1", label: "Hoạt động", color: "green" },
    { id: makeRowId(), value: "0", label: "Dừng", color: "gray" },
  ]
}

function defaultSwitchValues(dataType: IODataType) {
  if (dataType === "boolean") return { on: "true", off: "false" }
  if (dataType === "float") return { on: "1.0", off: "0.0" }
  if (dataType === "string") return { on: "ON", off: "OFF" }
  return { on: "1", off: "0" }
}

function defaultButtonValues(dataType: IODataType) {
  if (dataType === "boolean") return { action: "true", reset: "" }
  if (dataType === "string") return { action: "TRIGGER", reset: "" }
  return { action: "1", reset: "0" }
}

function defaultSelectOptions(dataType: IODataType): SelectOptionRow[] {
  if (dataType === "integer") {
    return [
      { id: makeRowId(), value: "1", label: "Mức 1" },
      { id: makeRowId(), value: "2", label: "Mức 2" },
    ]
  }
  return [
    { id: makeRowId(), value: "AUTO", label: "Tự động" },
    { id: makeRowId(), value: "MANUAL", label: "Thủ công" },
  ]
}

export function buildDefaultFormState(
  alarmActiveDefault = "Cảnh báo",
  alarmInactiveDefault = "Bình thường"
): IOFormState {
  return {
    name: "",
    role: "switch_control",
    dataType: "boolean",
    accessMode: "read_write",
    unit: "",
    sensorScale: "1",
    sensorOffset: "0",
    sensorPrecision: "2",
    statusMappings: defaultStatusMappings("boolean"),
    switchOnValue: "true",
    switchOffValue: "false",
    switchConfirmRequired: false,
    buttonActionValue: "true",
    buttonConfirmBeforeSend: false,
    buttonCooldown: "0",
    buttonPulseSec: "0",
    buttonResetValue: "",
    levelMinValue: "0",
    levelMaxValue: "100",
    levelStep: "1",
    levelPrecision: "0",
    selectOptions: defaultSelectOptions("string"),
    alarmMode: "boolean",
    alarmSeverity: "warning",
    alarmActivateDelayMs: "0",
    alarmClearDelayMs: "0",
    alarmActiveLabel: alarmActiveDefault,
    alarmInactiveLabel: alarmInactiveDefault,
    alarmActiveWhen: true,
    alarmThresholdOperator: "gt",
    alarmThresholdValue: "50",
    alarmRangeMode: "outside",
    alarmRangeMin: "10",
    alarmRangeMax: "90",
    alarmEnumMappings: [{ id: makeRowId(), value: "ERROR", label: "Lỗi", severity: "critical" }],
  }
}

export function applyRoleChange(
  prev: IOFormState,
  newRole: IORole,
  alarmActiveDefault: string,
  alarmInactiveDefault: string
): IOFormState {
  const norm = normalizeRoleSelection(newRole, prev.dataType, prev.accessMode, prev.unit)
  const sw = defaultSwitchValues(norm.dataType)
  const btn = defaultButtonValues(norm.dataType)
  const modes = allowedAlarmModes(norm.dataType)
  return {
    ...prev,
    role: norm.role,
    dataType: norm.dataType,
    accessMode: norm.accessMode,
    unit: norm.unit,
    sensorScale: "1",
    sensorOffset: "0",
    sensorPrecision: "2",
    statusMappings: defaultStatusMappings(norm.dataType),
    switchOnValue: sw.on,
    switchOffValue: sw.off,
    switchConfirmRequired: false,
    buttonActionValue: btn.action,
    buttonConfirmBeforeSend: false,
    buttonCooldown: "0",
    buttonPulseSec: "0",
    buttonResetValue: btn.reset,
    levelMinValue: "0",
    levelMaxValue: "100",
    levelStep: "1",
    levelPrecision: norm.dataType === "integer" ? "0" : "2",
    selectOptions: defaultSelectOptions(norm.dataType),
    alarmMode: modes[0] ?? "boolean",
    alarmSeverity: "warning",
    alarmActivateDelayMs: "0",
    alarmClearDelayMs: "0",
    alarmActiveLabel: alarmActiveDefault,
    alarmInactiveLabel: alarmInactiveDefault,
    alarmActiveWhen: true,
    alarmThresholdOperator: "gt",
    alarmThresholdValue: "50",
    alarmRangeMode: "outside",
    alarmRangeMin: "10",
    alarmRangeMax: "90",
    alarmEnumMappings: [{ id: makeRowId(), value: "ERROR", label: "Lỗi", severity: "critical" }],
  }
}

export function applyDataTypeChange(prev: IOFormState, newDataType: IODataType): IOFormState {
  const norm = normalizeRoleSelection(prev.role, newDataType, prev.accessMode, prev.unit)
  const next: IOFormState = {
    ...prev,
    dataType: norm.dataType,
    accessMode: norm.accessMode,
    unit: norm.unit,
  }
  switch (prev.role) {
    case "switch_control": {
      const sw = defaultSwitchValues(norm.dataType)
      next.switchOnValue = sw.on
      next.switchOffValue = sw.off
      break
    }
    case "button_control": {
      const btn = defaultButtonValues(norm.dataType)
      next.buttonActionValue = btn.action
      next.buttonResetValue = btn.reset
      break
    }
    case "level_control":
      next.levelPrecision = norm.dataType === "integer" ? "0" : "2"
      break
    case "select_control":
      next.selectOptions = defaultSelectOptions(norm.dataType)
      break
    case "status":
      next.statusMappings = defaultStatusMappings(norm.dataType)
      break
    case "alarm": {
      const modes = allowedAlarmModes(norm.dataType)
      if (!modes.includes(prev.alarmMode) || norm.dataType === "boolean") {
        next.alarmMode = modes[0] ?? "boolean"
      }
      break
    }
  }
  return next
}

export function formStateFromPoint(
  point: IOPointItem,
  alarmActiveDefault: string,
  alarmInactiveDefault: string
): IOFormState {
  const base = buildDefaultFormState(alarmActiveDefault, alarmInactiveDefault)
  const norm = normalizeRoleSelection(
    point.role || "switch_control",
    point.data_type || "boolean",
    point.access_mode || "read_write",
    point.unit ?? ""
  )
  const state: IOFormState = {
    ...base,
    name: point.name,
    role: norm.role,
    dataType: norm.dataType,
    accessMode: norm.accessMode,
    unit: norm.unit,
  }
  if (!point.config) return applyRoleChange({ ...state, name: point.name }, norm.role, alarmActiveDefault, alarmInactiveDefault)

  try {
    const parsed = JSON.parse(point.config) as Record<string, unknown>
    switch (norm.role) {
      case "sensor":
        state.sensorScale = parsed.scale != null ? String(parsed.scale) : ""
        state.sensorOffset = parsed.offset != null ? String(parsed.offset) : ""
        state.sensorPrecision = parsed.precision != null ? String(parsed.precision) : ""
        break
      case "status":
        if (Array.isArray(parsed.mapping)) {
          state.statusMappings = parsed.mapping.map((m: Record<string, unknown>) => ({
            id: makeRowId(),
            value: String(m.value ?? ""),
            label: String(m.label ?? ""),
            color: String(m.color ?? "gray"),
          }))
        }
        break
      case "switch_control":
        state.switchOnValue = String(parsed.onValue ?? "true")
        state.switchOffValue = String(parsed.offValue ?? "false")
        state.switchConfirmRequired = Boolean(parsed.confirmRequired)
        break
      case "button_control":
        state.buttonActionValue = String(parsed.actionValue ?? "true")
        state.buttonConfirmBeforeSend = Boolean(parsed.confirmBeforeSend)
        state.buttonCooldown = parsed.cooldown != null ? String(parsed.cooldown) : "0"
        state.buttonPulseSec = parsed.pulseSec != null ? String(parsed.pulseSec) : "0"
        state.buttonResetValue = parsed.resetValue != null ? String(parsed.resetValue) : ""
        break
      case "level_control":
        state.levelMinValue = parsed.minValue != null ? String(parsed.minValue) : "0"
        state.levelMaxValue = parsed.maxValue != null ? String(parsed.maxValue) : "100"
        state.levelStep = parsed.step != null ? String(parsed.step) : "1"
        state.levelPrecision = parsed.precision != null ? String(parsed.precision) : ""
        break
      case "select_control":
        if (Array.isArray(parsed.options)) {
          state.selectOptions = parsed.options.map((o: Record<string, unknown>) => ({
            id: makeRowId(),
            value: String(o.value ?? ""),
            label: String(o.label ?? ""),
          }))
        }
        break
      case "alarm": {
        const cond = (parsed.condition as Record<string, unknown>) ?? {}
        state.alarmMode = (parsed.mode as AlarmMode) ?? allowedAlarmModes(norm.dataType)[0]
        state.alarmSeverity = String(parsed.severity ?? "warning")
        state.alarmActivateDelayMs = parsed.activateDelayMs != null ? String(parsed.activateDelayMs) : "0"
        state.alarmClearDelayMs = parsed.clearDelayMs != null ? String(parsed.clearDelayMs) : "0"
        state.alarmActiveLabel = parsed.activeLabel != null ? String(parsed.activeLabel) : alarmActiveDefault
        state.alarmInactiveLabel = parsed.inactiveLabel != null ? String(parsed.inactiveLabel) : alarmInactiveDefault
        state.alarmActiveWhen = cond.activeWhen !== undefined ? Boolean(cond.activeWhen) : true
        state.alarmThresholdOperator = String(cond.operator ?? "gt")
        state.alarmThresholdValue = String(cond.threshold ?? "50")
        state.alarmRangeMode = String(cond.rangeMode ?? "outside")
        state.alarmRangeMin = String(cond.min ?? "10")
        state.alarmRangeMax = String(cond.max ?? "90")
        if (Array.isArray(cond.mapping)) {
          state.alarmEnumMappings = cond.mapping.map((m: Record<string, unknown>) => ({
            id: makeRowId(),
            value: String(m.value ?? ""),
            label: String(m.label ?? ""),
            severity: String(m.severity ?? "warning"),
          }))
        }
        break
      }
    }
  } catch {
    return applyRoleChange({ ...state, name: point.name }, norm.role, alarmActiveDefault, alarmInactiveDefault)
  }
  return state
}
