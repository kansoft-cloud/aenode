import * as React from "react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import {
  applyDataTypeChange,
  applyRoleChange,
  buildDefaultFormState,
  CONTROL_ROLES,
  formStateFromPoint,
  getRoleRule,
  MONITORING_ROLES,
  validateAndSerializeIO,
  type IOAccessMode,
  type IODataType,
  type IOFormState,
  type IORole,
} from "../lib/io-point-rules"
import { createIOPoint, updateIOPoint } from "../system-api"
import type { IOPointItem } from "../types"
import { IoPointAdvancedConfig } from "./io-point-advanced-config"

interface IoPointUpsertSheetProps {
  open: boolean
  onClose: () => void
  controllerId: string
  point?: IOPointItem | null
  onSaved: (created?: IOPointItem) => Promise<void> | void
}

export function IoPointUpsertSheet({
  open,
  onClose,
  controllerId,
  point,
  onSaved,
}: IoPointUpsertSheetProps) {
  const { t, tError } = useI18n()
  const ioT = t.system.controllers.io
  const roleLabels = t.operations.manage.ioRoles as Record<string, string>
  const dataTypeLabels = t.operations.manage.ioDataTypes as Record<string, string>
  const accessModeLabels = t.operations.manage.ioAccessModes as Record<string, string>

  const isEditing = Boolean(point)
  const [form, setForm] = React.useState<IOFormState>(() =>
    buildDefaultFormState(ioT.defaultAlarmActive, ioT.defaultAlarmInactive)
  )
  const [submitting, setSubmitting] = React.useState(false)

  const [prevOpen, setPrevOpen] = React.useState(false)
  const [prevPoint, setPrevPoint] = React.useState(point)
  if (open !== prevOpen || point !== prevPoint) {
    setPrevOpen(open)
    setPrevPoint(point)
    if (open) {
      setForm(
        point
          ? formStateFromPoint(point, ioT.defaultAlarmActive, ioT.defaultAlarmInactive)
          : buildDefaultFormState(ioT.defaultAlarmActive, ioT.defaultAlarmInactive)
      )
    }
  }

  const rule = getRoleRule(form.role)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const result = validateAndSerializeIO(form, ioT.errors)
    if (!result.valid) {
      const firstErr = Object.values(result.errors).find(Boolean)
      if (firstErr) toast.error(firstErr)
      return
    }

    setSubmitting(true)
    try {
      const trimmedName = form.name.trim()
      const trimmedUnit = rule.supportsUnit ? form.unit.trim() || null : null
      let createdPoint: IOPointItem | undefined
      if (point) {
        await updateIOPoint(point.id, {
          name: trimmedName,
          role: form.role,
          data_type: form.dataType,
          access_mode: form.accessMode,
          unit: trimmedUnit,
          config: result.configJson,
        })
      } else {
        createdPoint = await createIOPoint(controllerId, {
          code: "",
          name: trimmedName,
          role: form.role,
          data_type: form.dataType,
          access_mode: form.accessMode,
          unit: trimmedUnit ?? undefined,
          config: result.configJson,
        })
      }
      toast.success(ioT.saveSuccess)
      await onSaved(createdPoint)
      onClose()
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={isEditing ? ioT.edit : ioT.add}
      description={point ? `${ioT.code}: ${point.code}` : undefined}
      size="md"
      footer={
        <>
          <Button type="button" variant="outline" onClick={onClose}>
            {t.common.cancel}
          </Button>
          <Button
            type="submit"
            form="io-point-upsert-form"
            disabled={submitting || !form.name.trim()}
          >
            {submitting && <Spinner data-icon="inline-start" />}
            <span>{t.common.save}</span>
          </Button>
        </>
      }
    >
      <form
        id="io-point-upsert-form"
        onSubmit={(e) => void handleSubmit(e)}
        className="flex flex-col gap-3.5"
      >
        <FieldGroup className="gap-3">
          <Field>
            <FormFieldLabel required>{ioT.name}</FormFieldLabel>
            <Input
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              placeholder={ioT.namePlaceholder}
              required
            />
          </Field>

          <Field>
            <FormFieldLabel required>{ioT.role}</FormFieldLabel>
            <Select
              value={form.role}
              onValueChange={(v) =>
                setForm((f) =>
                  applyRoleChange(
                    f,
                    v as IORole,
                    ioT.defaultAlarmActive,
                    ioT.defaultAlarmInactive
                  )
                )
              }
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectLabel>{ioT.controlRoles}</SelectLabel>
                  {CONTROL_ROLES.map((r) => (
                    <SelectItem key={r} value={r}>
                      {roleLabels[r] ?? r}
                    </SelectItem>
                  ))}
                </SelectGroup>
                <SelectSeparator />
                <SelectGroup>
                  <SelectLabel>{ioT.monitoringRoles}</SelectLabel>
                  {MONITORING_ROLES.map((r) => (
                    <SelectItem key={r} value={r}>
                      {roleLabels[r] ?? r}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>

          <div className="grid grid-cols-2 gap-2.5">
            <Field>
              <FormFieldLabel required>{ioT.dataType}</FormFieldLabel>
              <Select
                value={form.dataType}
                onValueChange={(v) =>
                  setForm((f) => applyDataTypeChange(f, v as IODataType))
                }
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {rule.allowedDataTypes.map((dt) => (
                      <SelectItem key={dt} value={dt}>
                        {dataTypeLabels[dt] ?? dt}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>

            <Field>
              <FormFieldLabel required>{ioT.accessMode}</FormFieldLabel>
              <Select
                value={form.accessMode}
                onValueChange={(v) =>
                  setForm((f) => ({ ...f, accessMode: v as IOAccessMode }))
                }
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {rule.allowedAccessModes.map((am) => (
                      <SelectItem key={am} value={am}>
                        {accessModeLabels[am] ?? am}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
          </div>

          {rule.supportsUnit && (
            <Field>
              <FieldLabel>{ioT.unit}</FieldLabel>
              <Input
                value={form.unit}
                onChange={(e) => setForm((f) => ({ ...f, unit: e.target.value }))}
                placeholder={ioT.unitPlaceholder}
              />
            </Field>
          )}
        </FieldGroup>

        <Separator />

        <IoPointAdvancedConfig form={form} onChange={setForm} />
      </form>
    </ResponsiveSheet>
  )
}
