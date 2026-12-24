import { Plus, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import {
  inputModeForDataType,
  makeRowId,
  sanitizeByDataType,
  sanitizeDecimalInput,
  sanitizeIntegerInput,
  type IOFormState,
} from "../lib/io-point-rules"
import { IoPointAlarmConfig, StatusColorPicker } from "./io-point-advanced-sections"

interface IoPointAdvancedConfigProps {
  form: IOFormState
  onChange: (updater: (prev: IOFormState) => IOFormState) => void
}

export function IoPointAdvancedConfig({
  form,
  onChange,
}: IoPointAdvancedConfigProps) {
  const { t } = useI18n()
  const ioT = t.system.controllers.io

  if (form.role === "sensor") {
    return (
      <div className="grid grid-cols-3 gap-2.5">
        <Field>
          <FieldLabel>{ioT.scale}</FieldLabel>
          <Input
            value={form.sensorScale}
            onChange={(e) =>
              onChange((f) => ({ ...f, sensorScale: sanitizeDecimalInput(e.target.value, false) }))
            }
            placeholder="1.0"
            inputMode="decimal"
          />
        </Field>
        <Field>
          <FieldLabel>{ioT.offset}</FieldLabel>
          <Input
            value={form.sensorOffset}
            onChange={(e) =>
              onChange((f) => ({ ...f, sensorOffset: sanitizeDecimalInput(e.target.value, true) }))
            }
            placeholder="0.0"
            inputMode="decimal"
          />
        </Field>
        <Field>
          <FieldLabel>{ioT.precision}</FieldLabel>
          <Input
            value={form.sensorPrecision}
            onChange={(e) =>
              onChange((f) => ({
                ...f,
                sensorPrecision: sanitizeIntegerInput(e.target.value, false),
              }))
            }
            placeholder="2"
            inputMode="numeric"
          />
        </Field>
      </div>
    )
  }

  if (form.role === "status") {
    return (
      <div className="flex flex-col gap-2">
        <FormFieldLabel required>{ioT.sectionStatusMappings}</FormFieldLabel>
        {form.statusMappings.map((item, idx) => (
          <div key={item.id} className="flex items-center gap-2">
            <Input
              value={item.value}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  statusMappings: f.statusMappings.map((r, i) =>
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
                  statusMappings: f.statusMappings.map((r, i) =>
                    i === idx ? { ...r, label: e.target.value } : r
                  ),
                }))
              }
              placeholder={ioT.optionLabel}
              className="min-w-0 flex-1"
            />
            <StatusColorPicker
              value={item.color}
              label={ioT.mappingColor}
              colorNames={ioT.colors}
              onChange={(v) =>
                onChange((f) => ({
                  ...f,
                  statusMappings: f.statusMappings.map((r, i) =>
                    i === idx ? { ...r, color: v } : r
                  ),
                }))
              }
            />
            <Button
              type="button"
              size="icon-sm"
              variant="destructive"
              aria-label={t.common.delete}
              onClick={() =>
                onChange((f) => ({
                  ...f,
                  statusMappings: f.statusMappings.filter((r) => r.id !== item.id),
                }))
              }
            >
              <Trash2 />
            </Button>
          </div>
        ))}
        {(form.dataType !== "boolean" || form.statusMappings.length < 2) && (
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() =>
              onChange((f) => {
                const count = f.statusMappings.length
                const val =
                  f.dataType === "boolean"
                    ? f.statusMappings.length === 0
                      ? "true"
                      : "false"
                    : f.dataType === "integer"
                      ? `${count}`
                      : f.dataType === "float"
                        ? `${count}.0`
                        : `STATE_${count}`
                return {
                  ...f,
                  statusMappings: [
                    ...f.statusMappings,
                    { id: makeRowId(), value: val, label: "", color: "gray" },
                  ],
                }
              })
            }
          >
            <Plus data-icon="inline-start" />
            {ioT.addMapping}
          </Button>
        )}
      </div>
    )
  }

  if (form.role === "switch_control") {
    return (
      <FieldGroup className="gap-3">
        {form.dataType === "boolean" ? (
          <Field orientation="horizontal" className="justify-between py-1">
            <div className="flex flex-col gap-0.5">
              <FieldLabel>{ioT.switchLogicMode}</FieldLabel>
              <FieldDescription>{ioT.switchLogicDescription}</FieldDescription>
            </div>
            <Switch
              checked={form.switchOnValue === "false"}
              onCheckedChange={(checked) =>
                onChange((f) => ({
                  ...f,
                  switchOnValue: checked ? "false" : "true",
                  switchOffValue: checked ? "true" : "false",
                }))
              }
            />
          </Field>
        ) : (
          <div className="grid grid-cols-2 gap-2.5">
            <Field>
              <FormFieldLabel required>{ioT.onValue}</FormFieldLabel>
              <Input
                value={form.switchOnValue}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    switchOnValue: sanitizeByDataType(e.target.value, f.dataType, true),
                  }))
                }
                placeholder={form.dataType === "integer" ? "1" : form.dataType === "float" ? "1.0" : "ON"}
                inputMode={inputModeForDataType(form.dataType)}
              />
            </Field>
            <Field>
              <FormFieldLabel required>{ioT.offValue}</FormFieldLabel>
              <Input
                value={form.switchOffValue}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    switchOffValue: sanitizeByDataType(e.target.value, f.dataType, true),
                  }))
                }
                placeholder={form.dataType === "integer" ? "0" : form.dataType === "float" ? "0.0" : "OFF"}
                inputMode={inputModeForDataType(form.dataType)}
              />
            </Field>
          </div>
        )}
        <Field orientation="horizontal" className="justify-between py-1">
          <FieldLabel>{ioT.confirmAction}</FieldLabel>
          <Switch
            checked={form.switchConfirmRequired}
            onCheckedChange={(checked) => onChange((f) => ({ ...f, switchConfirmRequired: checked }))}
          />
        </Field>
      </FieldGroup>
    )
  }

  if (form.role === "button_control") {
    return (
      <FieldGroup className="gap-3">
        {form.dataType === "boolean" ? (
          <Field>
            <FormFieldLabel required>{ioT.actionValue}</FormFieldLabel>
            <Select
              value={form.buttonActionValue}
              onValueChange={(v) => onChange((f) => ({ ...f, buttonActionValue: v }))}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="true">true</SelectItem>
                  <SelectItem value="false">false</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>
        ) : (
          <div className="grid grid-cols-2 gap-2.5">
            <Field>
              <FormFieldLabel required>{ioT.actionValue}</FormFieldLabel>
              <Input
                value={form.buttonActionValue}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    buttonActionValue: sanitizeByDataType(e.target.value, f.dataType, true),
                  }))
                }
                placeholder={form.dataType === "integer" ? "1" : "TRIGGER"}
                inputMode={inputModeForDataType(form.dataType)}
              />
            </Field>
            <Field>
              <FieldLabel>{ioT.resetValue}</FieldLabel>
              <Input
                value={form.buttonResetValue}
                onChange={(e) =>
                  onChange((f) => ({
                    ...f,
                    buttonResetValue: sanitizeByDataType(e.target.value, f.dataType, true),
                  }))
                }
                placeholder={form.dataType === "integer" ? "0" : ""}
                inputMode={inputModeForDataType(form.dataType)}
              />
            </Field>
          </div>
        )}
        <div className="grid grid-cols-2 gap-2.5">
          <Field>
            <FieldLabel>{ioT.pulseSec}</FieldLabel>
            <Input
              value={form.buttonPulseSec}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  buttonPulseSec: sanitizeDecimalInput(e.target.value, false),
                }))
              }
              placeholder={ioT.placeholderSeconds}
              inputMode="decimal"
            />
          </Field>
          <Field>
            <FieldLabel>{ioT.cooldownSec}</FieldLabel>
            <Input
              value={form.buttonCooldown}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  buttonCooldown: sanitizeIntegerInput(e.target.value, false),
                }))
              }
              placeholder="0"
              inputMode="numeric"
            />
          </Field>
        </div>
        <Field orientation="horizontal" className="justify-between py-1">
          <FieldLabel>{ioT.confirmAction}</FieldLabel>
          <Switch
            checked={form.buttonConfirmBeforeSend}
            onCheckedChange={(checked) => onChange((f) => ({ ...f, buttonConfirmBeforeSend: checked }))}
          />
        </Field>
      </FieldGroup>
    )
  }

  if (form.role === "level_control") {
    return (
      <div className="grid grid-cols-2 gap-2.5">
        <Field>
          <FormFieldLabel required>{ioT.minValue}</FormFieldLabel>
          <Input
            value={form.levelMinValue}
            onChange={(e) =>
              onChange((f) => ({
                ...f,
                levelMinValue: sanitizeByDataType(e.target.value, f.dataType, true),
              }))
            }
            placeholder="0"
            inputMode={inputModeForDataType(form.dataType)}
          />
        </Field>
        <Field>
          <FormFieldLabel required>{ioT.maxValue}</FormFieldLabel>
          <Input
            value={form.levelMaxValue}
            onChange={(e) =>
              onChange((f) => ({
                ...f,
                levelMaxValue: sanitizeByDataType(e.target.value, f.dataType, true),
              }))
            }
            placeholder="100"
            inputMode={inputModeForDataType(form.dataType)}
          />
        </Field>
        <Field>
          <FormFieldLabel required>{ioT.step}</FormFieldLabel>
          <Input
            value={form.levelStep}
            onChange={(e) =>
              onChange((f) => ({
                ...f,
                levelStep: sanitizeByDataType(e.target.value, f.dataType, false),
              }))
            }
            placeholder="1"
            inputMode={inputModeForDataType(form.dataType)}
          />
        </Field>
        {form.dataType === "float" && (
          <Field>
            <FieldLabel>{ioT.precision}</FieldLabel>
            <Input
              value={form.levelPrecision}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  levelPrecision: sanitizeIntegerInput(e.target.value, false),
                }))
              }
              placeholder="2"
              inputMode="numeric"
            />
          </Field>
        )}
      </div>
    )
  }

  if (form.role === "select_control") {
    return (
      <div className="flex flex-col gap-2">
        <FormFieldLabel required>{ioT.sectionControlOptions}</FormFieldLabel>
        {form.selectOptions.map((opt, idx) => (
          <div key={opt.id} className="flex items-center gap-2">
            <Input
              value={opt.value}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  selectOptions: f.selectOptions.map((r, i) =>
                    i === idx
                      ? { ...r, value: sanitizeByDataType(e.target.value, f.dataType, true) }
                      : r
                  ),
                }))
              }
              placeholder={ioT.optionValue}
              inputMode={inputModeForDataType(form.dataType)}
              className="w-28 shrink-0"
            />
            <Input
              value={opt.label}
              onChange={(e) =>
                onChange((f) => ({
                  ...f,
                  selectOptions: f.selectOptions.map((r, i) =>
                    i === idx ? { ...r, label: e.target.value } : r
                  ),
                }))
              }
              placeholder={ioT.optionLabel}
            />
            <Button
              type="button"
              size="icon-sm"
              variant="destructive"
              aria-label={t.common.delete}
              onClick={() =>
                onChange((f) => ({
                  ...f,
                  selectOptions: f.selectOptions.filter((r) => r.id !== opt.id),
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
              const count = f.selectOptions.length + 1
              const val = f.dataType === "integer" ? `${count}` : `OPT_${count}`
              return {
                ...f,
                selectOptions: [...f.selectOptions, { id: makeRowId(), value: val, label: "" }],
              }
            })
          }
        >
          <Plus data-icon="inline-start" />
          {ioT.addOption}
        </Button>
      </div>
    )
  }

  if (form.role === "alarm") {
    return <IoPointAlarmConfig form={form} onChange={onChange} />
  }

  return null
}
