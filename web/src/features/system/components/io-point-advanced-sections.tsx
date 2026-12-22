import * as React from "react"
import { Plus, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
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
  allowedAlarmModes,
  inputModeForDataType,
  makeRowId,
  sanitizeByDataType,
  sanitizeIntegerInput,
  type AlarmMode,
  type IOFormState,
} from "../lib/io-point-rules"

const STATUS_COLORS = ["green", "gray", "yellow", "red", "blue"] as const

const COLOR_DOT_CLASS: Record<string, string> = {
  green: "bg-primary",
  gray: "bg-muted-foreground",
  yellow: "bg-secondary-foreground",
  red: "bg-destructive",
  blue: "bg-foreground",
}

export function IoPointAlarmConfig({
  form,
  onChange,
}: {
  form: IOFormState
  onChange: (updater: (prev: IOFormState) => IOFormState) => void
}) {
  const { t } = useI18n()
  const ioT = t.system.controllers.io
  const modes = allowedAlarmModes(form.dataType)

  return (
    <FieldGroup className="gap-3">
      {modes.length > 1 && (
        <Field>
          <FormFieldLabel required>{ioT.alarmMode}</FormFieldLabel>
          <Select
            value={form.alarmMode}
            onValueChange={(v) => onChange((f) => ({ ...f, alarmMode: v as AlarmMode }))}
          >
            <SelectTrigger className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {modes.map((m) => (
                  <SelectItem key={m} value={m}>
                    {ioT.alarmModes[m]}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </Field>
      )}

      {form.alarmMode === "boolean" && (
        <Field>
          <FormFieldLabel required>{ioT.activeWhen}</FormFieldLabel>
          <Select
            value={form.alarmActiveWhen ? "true" : "false"}
            onValueChange={(v) => onChange((f) => ({ ...f, alarmActiveWhen: v === "true" }))}
          >
            <SelectTrigger className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                <SelectItem value="true">True</SelectItem>
                <SelectItem value="false">False</SelectItem>
              </SelectGroup>
            </SelectContent>
          </Select>
        </Field>
      )}

      {form.alarmMode === "threshold" && (
        <div className="grid grid-cols-2 gap-2.5">
          <Field>
            <FormFieldLabel required>{ioT.thresholdOperator}</FormFieldLabel>
            <Select
              value={form.alarmThresholdOperator}
              onValueChange={(v) => onChange((f) => ({ ...f, alarmThresholdOperator: v }))}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="gt">&gt;</SelectItem>
                  <SelectItem value="gte">&gt;=</SelectItem>
                  <SelectItem value="lt">&lt;</SelectItem>
                  <SelectItem value="lte">&lt;=</SelectItem>
                  <SelectItem value="eq">==</SelectItem>
                  <SelectItem value="ne">!=</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>
          <Field>
            <FormFieldLabel required>{ioT.thresholdValue}</FormFieldLabel>
            <Input
              value={form.alarmThresholdValue}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  alarmThresholdValue: sanitizeByDataType(e.target.value, f.dataType, true),
                }))
              }
              inputMode={inputModeForDataType(form.dataType)}
            />
          </Field>
        </div>
      )}

      {form.alarmMode === "range" && (
        <>
          <Field>
            <FormFieldLabel required>{ioT.rangeMode}</FormFieldLabel>
            <Select
              value={form.alarmRangeMode}
              onValueChange={(v) => onChange((f) => ({ ...f, alarmRangeMode: v }))}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="outside">{ioT.rangeOutside}</SelectItem>
                  <SelectItem value="inside">{ioT.rangeInside}</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>
          <div className="grid grid-cols-2 gap-2.5">
            <Field>
              <FormFieldLabel required>{ioT.minValue}</FormFieldLabel>
              <Input
                value={form.alarmRangeMin}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    alarmRangeMin: sanitizeByDataType(e.target.value, f.dataType, true),
                  }))
                }
                inputMode={inputModeForDataType(form.dataType)}
              />
            </Field>
            <Field>
              <FormFieldLabel required>{ioT.maxValue}</FormFieldLabel>
              <Input
                value={form.alarmRangeMax}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    alarmRangeMax: sanitizeByDataType(e.target.value, f.dataType, true),
                  }))
                }
                inputMode={inputModeForDataType(form.dataType)}
              />
            </Field>
          </div>
        </>
      )}

      {form.alarmMode !== "enum" && (
        <Field>
          <FormFieldLabel required>{ioT.alarmSeverity}</FormFieldLabel>
          <Select
            value={form.alarmSeverity}
            onValueChange={(v) => onChange((f) => ({ ...f, alarmSeverity: v }))}
          >
            <SelectTrigger className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                <SelectItem value="info">{ioT.severities.info}</SelectItem>
                <SelectItem value="warning">{ioT.severities.warning}</SelectItem>
                <SelectItem value="critical">{ioT.severities.critical}</SelectItem>
              </SelectGroup>
            </SelectContent>
          </Select>
        </Field>
      )}

      <div className="grid grid-cols-2 gap-2.5">
        <Field>
          <FieldLabel>{ioT.activateDelay}</FieldLabel>
          <Input
            value={form.alarmActivateDelayMs}
            onChange={(e) =>
              onChange((f) => ({
                ...f,
                alarmActivateDelayMs: sanitizeIntegerInput(e.target.value, false),
              }))
            }
            placeholder="0"
            inputMode="numeric"
          />
        </Field>
        <Field>
          <FieldLabel>{ioT.clearDelay}</FieldLabel>
          <Input
            value={form.alarmClearDelayMs}
            onChange={(e) =>
              onChange((f) => ({
                ...f,
                alarmClearDelayMs: sanitizeIntegerInput(e.target.value, false),
              }))
            }
            placeholder="0"
            inputMode="numeric"
          />
        </Field>
      </div>
      <p className="text-xs text-muted-foreground">{ioT.alarmDelayFooter}</p>

      <div className={form.alarmMode !== "enum" ? "grid grid-cols-2 gap-2.5" : ""}>
        {form.alarmMode !== "enum" && (
          <Field>
            <FieldLabel>{ioT.activeLabel}</FieldLabel>
            <Input
              value={form.alarmActiveLabel}
              onChange={(e) => onChange((f) => ({ ...f, alarmActiveLabel: e.target.value }))}
              placeholder={ioT.defaultAlarmActive}
            />
          </Field>
        )}
        <Field>
          <FieldLabel>{ioT.inactiveLabel}</FieldLabel>
          <Input
            value={form.alarmInactiveLabel}
            onChange={(e) => onChange((f) => ({ ...f, alarmInactiveLabel: e.target.value }))}
            placeholder={ioT.defaultAlarmInactive}
          />
        </Field>
      </div>

      {form.alarmMode === "enum" && (
        <div className="flex flex-col gap-2 pt-1">
          <FormFieldLabel required>{ioT.sectionAlarmMappings}</FormFieldLabel>
          {form.alarmEnumMappings.map((item, idx) => (
            <div key={item.id} className="flex flex-wrap items-center gap-2 sm:flex-nowrap">
              <Input
                value={item.value}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    alarmEnumMappings: f.alarmEnumMappings.map((r, i) =>
                      i === idx
                        ? { ...r, value: sanitizeByDataType(e.target.value, f.dataType, true) }
                        : r
                    ),
                  }))
                }
                placeholder={ioT.optionValue}
                inputMode={inputModeForDataType(form.dataType)}
                className="w-20 shrink-0 sm:w-24"
              />
              <Input
                value={item.label}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    alarmEnumMappings: f.alarmEnumMappings.map((r, i) =>
                      i === idx ? { ...r, label: e.target.value } : r
                    ),
                  }))
                }
                placeholder={ioT.optionLabel}
                className="min-w-0 flex-1"
              />
              <Select
                value={item.severity}
                onValueChange={(v) =>
                  onChange((f) => ({
                    ...f,
                    alarmEnumMappings: f.alarmEnumMappings.map((r, i) =>
                      i === idx ? { ...r, severity: v } : r
                    ),
                  }))
                }
              >
                <SelectTrigger className="w-[calc(100%-2.5rem)] shrink-0 sm:w-28">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem value="info">{ioT.severities.info}</SelectItem>
                    <SelectItem value="warning">{ioT.severities.warning}</SelectItem>
                    <SelectItem value="critical">{ioT.severities.critical}</SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
              <Button
                type="button"
                size="icon-sm"
                variant="destructive"
                aria-label={t.common.delete}
                onClick={() =>
                  onChange((f) => ({
                    ...f,
                    alarmEnumMappings: f.alarmEnumMappings.filter((r) => r.id !== item.id),
                  }))
                }
              >
                <Trash2 />
              </Button>
            </div>
          ))}
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() =>
              onChange((f) => {
                const count = f.alarmEnumMappings.length
                const val =
                  f.dataType === "integer"
                    ? `${count}`
                    : f.dataType === "float"
                      ? `${count}.0`
                      : `ERR_${count}`
                return {
                  ...f,
                  alarmEnumMappings: [
                    ...f.alarmEnumMappings,
                    { id: makeRowId(), value: val, label: "", severity: "warning" },
                  ],
                }
              })
            }
          >
            <Plus data-icon="inline-start" />
            {ioT.addMapping}
          </Button>
        </div>
      )}
    </FieldGroup>
  )
}

export function StatusColorPicker({
  value,
  label,
  colorNames,
  onChange,
}: {
  value: string
  label: string
  colorNames: Record<string, string>
  onChange: (color: string) => void
}) {
  const [open, setOpen] = React.useState(false)
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="outline"
          size="icon"
          className="shrink-0"
          aria-label={label}
        >
          <span
            className={`size-3.5 rounded-full ${COLOR_DOT_CLASS[value] ?? COLOR_DOT_CLASS.gray}`}
          />
        </Button>
      </PopoverTrigger>
      <PopoverContent
        align="end"
        className="pointer-events-auto w-auto p-2"
      >
        <div className="flex items-center gap-2">
          {STATUS_COLORS.map((c) => {
            const active = value === c
            return (
              <Button
                key={c}
                type="button"
                variant="ghost"
                size="icon-xs"
                aria-label={colorNames[c] ?? c}
                title={colorNames[c] ?? c}
                onClick={() => {
                  onChange(c)
                  setOpen(false)
                }}
                className={`rounded-full transition-transform hover:opacity-90 active:scale-95 ${COLOR_DOT_CLASS[c]} ${
                  active ? "ring-2 ring-foreground ring-offset-2 ring-offset-popover" : ""
                }`}
              />
            )
          })}
        </div>
      </PopoverContent>
    </Popover>
  )
}
