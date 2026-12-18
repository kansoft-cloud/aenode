export type IORole =
  | "switch_control"
  | "button_control"
  | "level_control"
  | "select_control"
  | "sensor"
  | "status"
  | "alarm"

export type IODataType = "boolean" | "integer" | "float" | "string"
export type IOAccessMode = "read" | "read_write"
export type AlarmMode = "boolean" | "threshold" | "range" | "enum"

export interface RoleRule {
  role: IORole
  allowedAccessModes: IOAccessMode[]
  allowedDataTypes: IODataType[]
  defaultAccessMode: IOAccessMode
  defaultDataType: IODataType
  supportsUnit: boolean
}

export const CONTROL_ROLES: IORole[] = [
  "switch_control",
  "button_control",
  "level_control",
  "select_control",
]

export const MONITORING_ROLES: IORole[] = ["sensor", "status", "alarm"]

const ALL_RULES: Record<IORole, RoleRule> = {
  sensor: {
    role: "sensor",
    allowedAccessModes: ["read"],
    allowedDataTypes: ["float", "integer"],
    defaultAccessMode: "read",
    defaultDataType: "float",
    supportsUnit: true,
  },
  status: {
    role: "status",
    allowedAccessModes: ["read"],
    allowedDataTypes: ["boolean", "integer", "float", "string"],
    defaultAccessMode: "read",
    defaultDataType: "boolean",
    supportsUnit: true,
  },
  alarm: {
    role: "alarm",
    allowedAccessModes: ["read"],
    allowedDataTypes: ["boolean", "integer", "float", "string"],
    defaultAccessMode: "read",
    defaultDataType: "boolean",
    supportsUnit: false,
  },
  switch_control: {
    role: "switch_control",
    allowedAccessModes: ["read_write", "read"],
    allowedDataTypes: ["boolean", "integer", "float", "string"],
    defaultAccessMode: "read_write",
    defaultDataType: "boolean",
    supportsUnit: false,
  },
  button_control: {
    role: "button_control",
    allowedAccessModes: ["read_write", "read"],
    allowedDataTypes: ["boolean", "integer", "string"],
    defaultAccessMode: "read_write",
    defaultDataType: "boolean",
    supportsUnit: false,
  },
  level_control: {
    role: "level_control",
    allowedAccessModes: ["read_write", "read"],
    allowedDataTypes: ["integer", "float"],
    defaultAccessMode: "read_write",
    defaultDataType: "integer",
    supportsUnit: true,
  },
  select_control: {
    role: "select_control",
    allowedAccessModes: ["read_write", "read"],
    allowedDataTypes: ["string", "integer"],
    defaultAccessMode: "read_write",
    defaultDataType: "string",
    supportsUnit: false,
  },
}

export function getRoleRule(role: string): RoleRule {
  return ALL_RULES[role as IORole] ?? ALL_RULES.switch_control
}

export function allowedAlarmModes(dataType: string): AlarmMode[] {
  if (dataType === "boolean") return ["boolean"]
  if (dataType === "integer" || dataType === "float") return ["threshold", "range", "enum"]
  return ["enum"]
}

export function normalizeRoleSelection(
  role: string,
  currentDataType: string,
  currentAccessMode: string,
  currentUnit: string
) {
  const rule = getRoleRule(role)
  const dataType = rule.allowedDataTypes.includes(currentDataType as IODataType)
    ? (currentDataType as IODataType)
    : rule.defaultDataType
  const accessMode = rule.allowedAccessModes.includes(currentAccessMode as IOAccessMode)
    ? (currentAccessMode as IOAccessMode)
    : rule.defaultAccessMode
  const unit = rule.supportsUnit ? currentUnit : ""
  return { role: rule.role, dataType, accessMode, unit }
}

export interface StatusMappingRow {
  id: string
  value: string
  label: string
  color: string
}

export interface SelectOptionRow {
  id: string
  value: string
  label: string
}

export interface AlarmMappingRow {
  id: string
  value: string
  label: string
  severity: string
}

export interface IOFormState {
  name: string
  role: IORole
  dataType: IODataType
  accessMode: IOAccessMode
  unit: string

  // Sensor
  sensorScale: string
  sensorOffset: string
  sensorPrecision: string

  // Status
  statusMappings: StatusMappingRow[]

  // Switch
  switchOnValue: string
  switchOffValue: string
  switchConfirmRequired: boolean

  // Button
  buttonActionValue: string
  buttonConfirmBeforeSend: boolean
  buttonCooldown: string
  buttonPulseSec: string
  buttonResetValue: string

  // Level
  levelMinValue: string
  levelMaxValue: string
  levelStep: string
  levelPrecision: string

  // Select
  selectOptions: SelectOptionRow[]

  // Alarm
  alarmMode: AlarmMode
  alarmSeverity: string
  alarmActivateDelayMs: string
  alarmClearDelayMs: string
  alarmActiveLabel: string
  alarmInactiveLabel: string
  alarmActiveWhen: boolean
  alarmThresholdOperator: string
  alarmThresholdValue: string
  alarmRangeMode: string
  alarmRangeMin: string
  alarmRangeMax: string
  alarmEnumMappings: AlarmMappingRow[]
}


export * from "./io-point-form-state";
export * from "./io-point-validation";
