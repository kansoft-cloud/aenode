import * as React from "react"
import { Plus, Sliders, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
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
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import type { AnalogOutputConfig, I2CExpanderConfig } from "../lib/controller-config-schema"
import type { PointRequestTarget } from "./config-io-sections"
import { ConfigPointPicker } from "./config-point-picker"
import { ChannelTile, ConfigSectionCard, FloatInput } from "./config-section-card"

interface AnalogOutputsSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  expanders?: I2CExpanderConfig[]
  items: AnalogOutputConfig[]
  controllerId: string
  pointsVersion?: number
  onChange: (next: AnalogOutputConfig[]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function AnalogOutputsConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  expanders = [],
  items,
  controllerId,
  pointsVersion,
  onChange,
  onRequestCreatePoint,
  onRemove,
}: AnalogOutputsSectionProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [open, setOpen] = React.useState(defaultOpen)
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)

  if (!visible) return null

  const addItem = () => {
    const idx = items.length
    onChange([
      ...items,
      {
        id: `ao_${Date.now()}`,
        name: `${cfgT.analogOutPrefix} ${idx + 1}`,
        driver: "ledc_pwm",
        pin: 12 + idx,
        frequency_hz: 5000,
        min_value: 0,
        max_value: 100,
        auto_create_point: true,
      },
    ])
    setEditingIdx(items.length)
    setOpen(true)
  }

  const updateItem = (idx: number, patch: Partial<AnalogOutputConfig>) => {
    onChange(items.map((item, i) => (i === idx ? { ...item, ...patch } : item)))
  }

  const editing = editingIdx !== null ? items[editingIdx] : undefined

  return (
    <>
      <ConfigSectionCard
        icon={<Sliders className="size-4" />}
        tone="violet"
        title={cfgT.analogOutTitle}
        countLabel={String(items.length)}
        collapsible={items.length > 0 || isCustom}
        open={open}
        onOpenChange={setOpen}
        onRemove={onRemove}
        removeLabel={cfgT.removeModule}
        headerRight={
          isCustom ? (
            <Button type="button" size="sm" variant="outline" onClick={addItem}>
              <Plus data-icon="inline-start" />
              <span>{cfgT.addAnalogOut}</span>
            </Button>
          ) : undefined
        }
      >
        {items.length === 0 ? (
          <button
            type="button"
            onClick={addItem}
            className="w-full rounded-lg border border-dashed bg-muted/20 px-3 py-3 text-center text-xs text-muted-foreground transition-colors hover:bg-muted/40"
          >
            {cfgT.noAnalogOut}
          </button>
        ) : (
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {items.map((item, idx) => (
              <ChannelTile
                key={item.id || idx}
                tone="violet"
                badge={
                  item.driver === "ledc_pwm"
                    ? `PWM ${item.pin}`
                    : `${item.driver.toUpperCase()} CH${item.pin}`
                }
                isBound={Boolean(item.point_id)}
                isAuto={!item.point_id && Boolean(item.auto_create_point)}
                autoLabel={cfgT.autoCreateShort}
                label={item.name}
                deleteLabel={t.common.delete}
                onEdit={() => setEditingIdx(idx)}
                onDelete={
                  isCustom ? () => onChange(items.filter((_, i) => i !== idx)) : undefined
                }
              />
            ))}
          </div>
        )}
      </ConfigSectionCard>

      <ResponsiveSheet
        open={editingIdx !== null && Boolean(editing)}
        onClose={() => setEditingIdx(null)}
        title={editing?.name?.trim() || cfgT.analogOutTitle}
        size="md"
        footer={
          <div className="flex w-full items-center justify-between gap-2">
            {isCustom && editingIdx !== null ? (
              <Button
                type="button"
                size="sm"
                variant="destructive"
                onClick={() => {
                  onChange(items.filter((_, i) => i !== editingIdx))
                  setEditingIdx(null)
                }}
              >
                <Trash2 data-icon="inline-start" />
                <span>{t.common.delete}</span>
              </Button>
            ) : (
              <span />
            )}
            <Button type="button" size="sm" onClick={() => setEditingIdx(null)}>
              {t.common.close}
            </Button>
          </div>
        }
      >
        {editing && editingIdx !== null && (
          <FieldGroup>
            <Field>
              <FieldLabel>{cfgT.signalName}</FieldLabel>
              <Input
                value={editing.name}
                onChange={(e) => updateItem(editingIdx, { name: e.target.value })}
              />
            </Field>
            <Field>
              <FieldLabel>{cfgT.ioPointLabel}</FieldLabel>
              <ConfigPointPicker
                binding={editing}
                controllerId={controllerId}
                pointsVersion={pointsVersion}
                defaultAutoName={editing.name || `${cfgT.analogOutPrefix} ${editingIdx + 1}`}
                onChange={(binding) => updateItem(editingIdx, binding)}
                onRequestCreatePoint={() =>
                  onRequestCreatePoint({ kind: "ao", index: editingIdx })
                }
              />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field>
                <FieldLabel>{cfgT.driverLabel}</FieldLabel>
                <Select
                  value={editing.driver !== "ledc_pwm" && editing.driver ? "i2c" : "ledc_pwm"}
                  onValueChange={(mode) => {
                    if (mode === "i2c") {
                      const matched = expanders.find(
                        (e) => e.chip === "gp8403" || e.chip === "mcp4725"
                      )
                      updateItem(editingIdx, {
                        driver: matched?.chip ?? "gp8403",
                        expander_id: matched?.id,
                        i2c_address: matched?.address ?? 0x58,
                        i2c_bus_id: matched?.i2c_bus_id,
                      })
                    } else {
                      updateItem(editingIdx, {
                        driver: "ledc_pwm",
                        expander_id: undefined,
                        i2c_address: undefined,
                        i2c_bus_id: undefined,
                      })
                    }
                  }}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value="ledc_pwm">LEDC PWM</SelectItem>
                      <SelectItem value="i2c">{cfgT.i2cChipDriverOption}</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>
              <Field>
                <FieldLabel>
                  {editing.driver === "ledc_pwm" ? cfgT.pin : cfgT.expanderPin}
                </FieldLabel>
                <Input
                  type="number"
                  value={editing.pin}
                  onChange={(e) => updateItem(editingIdx, { pin: Number(e.target.value) || 0 })}
                  className="tabular-nums"
                />
              </Field>
            </div>
            {editing.driver !== "ledc_pwm" && (
              <Field>
                <FieldLabel>{cfgT.i2cChipSelect}</FieldLabel>
                {expanders.some((e) => e.chip === "gp8403" || e.chip === "mcp4725") ? (
                  <Select
                    value={editing.expander_id || ""}
                    onValueChange={(val) => {
                      const exp = expanders.find((e) => e.id === val)
                      if (exp) {
                        updateItem(editingIdx, {
                          expander_id: exp.id,
                          driver: exp.chip,
                          i2c_address: exp.address,
                          i2c_bus_id: exp.i2c_bus_id,
                        })
                      }
                    }}
                  >
                    <SelectTrigger className="w-full">
                      <SelectValue placeholder={cfgT.i2cChipSelect} />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {expanders
                          .filter((e) => e.chip === "gp8403" || e.chip === "mcp4725")
                          .map((e) => (
                            <SelectItem key={e.id} value={e.id}>
                              {e.name} (0x{e.address.toString(16).toUpperCase()})
                            </SelectItem>
                          ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                ) : (
                  <p className="rounded-md border border-dashed px-3 py-2 text-xs text-muted-foreground">
                    {cfgT.noMatchingI2cChip}
                  </p>
                )}
              </Field>
            )}
            <div className="grid grid-cols-2 gap-3">
              {editing.driver === "ledc_pwm" && (
                <Field>
                  <FieldLabel>{cfgT.pwmFreqHz}</FieldLabel>
                  <Input
                    type="number"
                    value={editing.frequency_hz ?? 5000}
                    onChange={(e) =>
                      updateItem(editingIdx, { frequency_hz: Number(e.target.value) || 5000 })
                    }
                    className="tabular-nums"
                  />
                </Field>
              )}
              <Field>
                <FieldLabel>{cfgT.minValue}</FieldLabel>
                <FloatInput
                  value={editing.min_value}
                  defaultValue={0}
                  onValueChange={(min_value) => updateItem(editingIdx, { min_value })}
                  className="tabular-nums"
                />
              </Field>
              <Field>
                <FieldLabel>{cfgT.maxValue}</FieldLabel>
                <FloatInput
                  value={editing.max_value}
                  defaultValue={100}
                  onValueChange={(max_value) => updateItem(editingIdx, { max_value })}
                  className="tabular-nums"
                />
              </Field>
            </div>
          </FieldGroup>
        )}
      </ResponsiveSheet>
    </>
  )
}
