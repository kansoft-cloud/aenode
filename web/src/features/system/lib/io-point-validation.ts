import {
  type IODataType,
  type IOFormState,
} from "./io-point-rules";

export interface ValidationErrorsMap {
  [key: string]: string
}

export interface IOValidationMessages {
  nameRequired: string
  valueRequired: string
  invalidNumber: string
  invalidInteger: string
  stepPositive: string
  precisionRange: string
  minGreaterThanMax: string
  valuesEqual: string
  valuesDuplicate: string
  optionsMinCount: string
  mappingMinCount: string
  delayRange: string
}

function isValidPrimitive(raw: string, dataType: IODataType): boolean {
  const s = raw.trim()
  if (!s) return false
  if (dataType === "boolean") {
    const low = s.toLowerCase()
    return low === "true" || low === "false" || s === "1" || s === "0"
  }
  if (dataType === "integer") {
    return /^-?\d+$/.test(s) && Number.isSafeInteger(Number(s))
  }
  if (dataType === "float") {
    return Number.isFinite(Number(s))
  }
  return true
}

export function normalizeComparable(raw: string, dataType: IODataType): string {
  const s = raw.trim().toLowerCase()
  if (dataType === "boolean") return s === "true" || s === "1" ? "true" : "false"
  if (dataType === "integer" || dataType === "float") return String(Number(s))
  return s
}

function parseOptionalNumber(raw: string): number | null | "invalid" {
  const t = raw.trim()
  if (!t) return null
  const n = Number(t)
  return Number.isFinite(n) ? n : "invalid"
}

function parseOptionalInt(raw: string): number | null | "invalid" {
  const t = raw.trim()
  if (!t) return null
  if (!/^-?\d+$/.test(t)) return "invalid"
  const n = Number(t)
  return Number.isSafeInteger(n) ? n : "invalid"
}

export function validateAndSerializeIO(
  form: IOFormState,
  msg: IOValidationMessages
): { valid: boolean; configJson?: string; errors: ValidationErrorsMap } {
  const errors: ValidationErrorsMap = {}
  if (!form.name.trim()) {
    errors.name = msg.nameRequired
    return { valid: false, errors }
  }

  switch (form.role) {
    case "sensor": {
      const scale = parseOptionalNumber(form.sensorScale)
      const offset = parseOptionalNumber(form.sensorOffset)
      const precision = parseOptionalInt(form.sensorPrecision)
      if (scale === "invalid") errors.scale = msg.invalidNumber
      else if (scale !== null && scale <= 0) errors.scale = msg.stepPositive
      if (offset === "invalid") errors.offset = msg.invalidNumber
      if (precision === "invalid") errors.precision = msg.invalidInteger
      else if (precision !== null && (precision < 0 || precision > 15)) errors.precision = msg.precisionRange
      if (Object.keys(errors).length > 0) return { valid: false, errors }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({ scale, offset, precision }),
      }
    }
    case "status": {
      if (form.statusMappings.length === 0) {
        errors.mapping = msg.mappingMinCount
        return { valid: false, errors }
      }
      if (form.dataType === "boolean" && form.statusMappings.length > 2) {
        errors.mapping = msg.valuesDuplicate
        return { valid: false, errors }
      }
      const seen = new Set<string>()
      for (const item of form.statusMappings) {
        if (!item.value.trim() || !isValidPrimitive(item.value, form.dataType) || !item.label.trim()) {
          errors.mapping = msg.valueRequired
          return { valid: false, errors }
        }
        const comp = normalizeComparable(item.value, form.dataType)
        if (seen.has(comp)) {
          errors.mapping = msg.valuesDuplicate
          return { valid: false, errors }
        }
        seen.add(comp)
      }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({
          mapping: form.statusMappings.map((m) => ({
            value: m.value.trim(),
            label: m.label.trim(),
            color: m.color,
          })),
        }),
      }
    }
    case "switch_control": {
      const on = form.switchOnValue.trim()
      const off = form.switchOffValue.trim()
      if (!on) errors.onValue = msg.valueRequired
      else if (!isValidPrimitive(on, form.dataType)) {
        errors.onValue = form.dataType === "integer" ? msg.invalidInteger : msg.invalidNumber
      }
      if (!off) errors.offValue = msg.valueRequired
      else if (!isValidPrimitive(off, form.dataType)) {
        errors.offValue = form.dataType === "integer" ? msg.invalidInteger : msg.invalidNumber
      }
      if (Object.keys(errors).length === 0 && normalizeComparable(on, form.dataType) === normalizeComparable(off, form.dataType)) {
        errors.offValue = msg.valuesEqual
      }
      if (Object.keys(errors).length > 0) return { valid: false, errors }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({
          onValue: on,
          offValue: off,
          confirmRequired: form.switchConfirmRequired,
        }),
      }
    }
    case "button_control": {
      const action = form.buttonActionValue.trim()
      const cd = parseOptionalInt(form.buttonCooldown)
      const pulse = parseOptionalNumber(form.buttonPulseSec)
      if (!action) errors.actionValue = msg.valueRequired
      else if (!isValidPrimitive(action, form.dataType)) {
        errors.actionValue = form.dataType === "integer" ? msg.invalidInteger : msg.invalidNumber
      }
      if (cd === "invalid") errors.cooldown = msg.invalidInteger
      else if (cd !== null && cd < 0) errors.cooldown = msg.stepPositive
      if (pulse === "invalid") errors.pulseSec = msg.invalidNumber
      else if (pulse !== null && pulse < 0) errors.pulseSec = msg.stepPositive

      const reset = form.dataType === "boolean" ? null : form.buttonResetValue.trim() || null
      if (reset) {
        if (!isValidPrimitive(reset, form.dataType)) {
          errors.resetValue = form.dataType === "integer" ? msg.invalidInteger : msg.invalidNumber
        } else if (action && isValidPrimitive(action, form.dataType) && normalizeComparable(action, form.dataType) === normalizeComparable(reset, form.dataType)) {
          errors.resetValue = msg.valuesEqual
        }
      }
      if (Object.keys(errors).length > 0) return { valid: false, errors }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({
          actionValue: action,
          confirmBeforeSend: form.buttonConfirmBeforeSend,
          cooldown: cd,
          pulseSec: pulse,
          resetValue: reset,
        }),
      }
    }
    case "level_control": {
      const min = parseOptionalNumber(form.levelMinValue)
      const max = parseOptionalNumber(form.levelMaxValue)
      const step = parseOptionalNumber(form.levelStep)
      const prec = form.dataType === "float" ? parseOptionalInt(form.levelPrecision) : null

      if (min === null) errors.minValue = msg.valueRequired
      else if (min === "invalid") errors.minValue = msg.invalidNumber
      if (max === null) errors.maxValue = msg.valueRequired
      else if (max === "invalid") errors.maxValue = msg.invalidNumber
      if (step === null) errors.step = msg.valueRequired
      else if (step === "invalid") errors.step = msg.invalidNumber
      if (prec === "invalid") errors.precision = msg.invalidInteger
      else if (prec !== null && (prec < 0 || prec > 15)) errors.precision = msg.precisionRange

      if (typeof min === "number" && typeof max === "number" && typeof step === "number") {
        if (min >= max) errors.minValue = msg.minGreaterThanMax
        if (step <= 0) errors.step = msg.stepPositive
        if (form.dataType === "integer") {
          if (!Number.isInteger(min) || !Number.isInteger(max)) errors.minValue = msg.invalidInteger
          if (!Number.isInteger(step)) errors.step = msg.invalidInteger
        }
      }
      if (Object.keys(errors).length > 0) return { valid: false, errors }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({
          minValue: min,
          maxValue: max,
          step,
          precision: prec,
        }),
      }
    }
    case "select_control": {
      if (form.selectOptions.length < 2) {
        errors.options = msg.optionsMinCount
        return { valid: false, errors }
      }
      const seen = new Set<string>()
      for (const opt of form.selectOptions) {
        if (!opt.value.trim() || !isValidPrimitive(opt.value, form.dataType) || !opt.label.trim()) {
          errors.options = msg.valueRequired
          return { valid: false, errors }
        }
        const comp = normalizeComparable(opt.value, form.dataType)
        if (seen.has(comp)) {
          errors.options = msg.valuesDuplicate
          return { valid: false, errors }
        }
        seen.add(comp)
      }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({
          options: form.selectOptions.map((o) => ({
            value: o.value.trim(),
            label: o.label.trim(),
          })),
        }),
      }
    }
    case "alarm": {
      const actDelay = parseOptionalInt(form.alarmActivateDelayMs) ?? 0
      const clrDelay = parseOptionalInt(form.alarmClearDelayMs) ?? 0
      if (actDelay === "invalid") errors.activateDelayMs = msg.invalidInteger
      else if (actDelay < 0 || actDelay > 86_400_000) errors.activateDelayMs = msg.delayRange
      if (clrDelay === "invalid") errors.clearDelayMs = msg.invalidInteger
      else if (clrDelay < 0 || clrDelay > 86_400_000) errors.clearDelayMs = msg.delayRange

      if (form.alarmMode === "threshold") {
        const t = parseOptionalNumber(form.alarmThresholdValue)
        if (t === null) errors.threshold = msg.valueRequired
        else if (t === "invalid") errors.threshold = msg.invalidNumber
      } else if (form.alarmMode === "range") {
        const minN = parseOptionalNumber(form.alarmRangeMin)
        const maxN = parseOptionalNumber(form.alarmRangeMax)
        if (minN === null) errors.min = msg.valueRequired
        else if (minN === "invalid") errors.min = msg.invalidNumber
        if (maxN === null) errors.max = msg.valueRequired
        else if (maxN === "invalid") errors.max = msg.invalidNumber
        if (typeof minN === "number" && typeof maxN === "number" && minN >= maxN) {
          errors.min = msg.minGreaterThanMax
        }
      } else if (form.alarmMode === "enum") {
        if (form.alarmEnumMappings.length === 0) {
          errors.mapping = msg.mappingMinCount
        } else {
          const seen = new Set<string>()
          for (const m of form.alarmEnumMappings) {
            if (!m.value.trim() || !isValidPrimitive(m.value, form.dataType) || seen.has(normalizeComparable(m.value, form.dataType))) {
              errors.mapping = msg.valuesDuplicate
              break
            }
            if (!m.label.trim()) {
              errors.mapping = msg.valueRequired
              break
            }
            seen.add(normalizeComparable(m.value, form.dataType))
          }
        }
      }
      if (Object.keys(errors).length > 0) return { valid: false, errors }
      return {
        valid: true,
        errors,
        configJson: JSON.stringify({
          mode: form.alarmMode,
          severity: form.alarmSeverity,
          activateDelayMs: typeof actDelay === "number" ? actDelay : 0,
          clearDelayMs: typeof clrDelay === "number" ? clrDelay : 0,
          activeLabel: form.alarmMode === "enum" || !form.alarmActiveLabel.trim() ? null : form.alarmActiveLabel.trim(),
          inactiveLabel: form.alarmInactiveLabel.trim() || null,
          condition: {
            activeWhen: form.alarmActiveWhen,
            operator: form.alarmThresholdOperator,
            threshold: form.alarmThresholdValue.trim(),
            rangeMode: form.alarmRangeMode,
            min: form.alarmRangeMin.trim(),
            max: form.alarmRangeMax.trim(),
            mapping: form.alarmEnumMappings.map((m) => ({
              value: m.value.trim(),
              label: m.label.trim(),
              severity: m.severity,
            })),
          },
        }),
      }
    }
  }
}
