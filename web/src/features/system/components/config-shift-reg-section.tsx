import * as React from "react"
import { Cpu, Plus, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { useI18n } from "@/i18n"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import type { ShiftRegisterConfig } from "../lib/controller-config-schema"
import { ChannelTile, ConfigSectionCard } from "./config-section-card"

interface ShiftRegistersSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  items: ShiftRegisterConfig[]
  onChange: (next: ShiftRegisterConfig[]) => void
  onRemove?: () => void
}

export function ShiftRegistersConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  items,
  onChange,
  onRemove,
}: ShiftRegistersSectionProps) {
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
        id: `sr_${Date.now()}`,
        name: `74HC595 #${idx + 1}`,
        data_pin: 10,
        clock_pin: 11,
        latch_pin: 12,
        chip_count: 1,
      },
    ])
    setEditingIdx(items.length)
    setOpen(true)
  }

  const updateItem = (idx: number, patch: Partial<ShiftRegisterConfig>) => {
    onChange(items.map((item, i) => (i === idx ? { ...item, ...patch } : item)))
  }

  const editing = editingIdx !== null ? items[editingIdx] : undefined

  return (
    <>
      <ConfigSectionCard
        icon={<Cpu className="size-4" />}
        tone="primary"
        title={cfgT.shiftRegTitle}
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
              <span>{cfgT.addShiftReg}</span>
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
            {cfgT.noShiftReg}
          </button>
        ) : (
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {items.map((item, idx) => (
              <ChannelTile
                key={item.id || idx}
                tone="primary"
                badge={`${item.chip_count * 8}CH`}
                showBindingStatus={false}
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
        title={editing?.name?.trim() || cfgT.shiftRegTitle}
        size="sm"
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
              <FieldLabel>{cfgT.shiftRegName}</FieldLabel>
              <Input
                value={editing.name}
                onChange={(e) => updateItem(editingIdx, { name: e.target.value })}
              />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field>
                <FieldLabel>{cfgT.dataPin}</FieldLabel>
                <Input
                  type="number"
                  value={editing.data_pin}
                  onChange={(e) => updateItem(editingIdx, { data_pin: Number(e.target.value) || 0 })}
                  className="tabular-nums"
                />
              </Field>
              <Field>
                <FieldLabel>{cfgT.clockPin}</FieldLabel>
                <Input
                  type="number"
                  value={editing.clock_pin}
                  onChange={(e) =>
                    updateItem(editingIdx, { clock_pin: Number(e.target.value) || 0 })
                  }
                  className="tabular-nums"
                />
              </Field>
              <Field>
                <FieldLabel>{cfgT.latchPin}</FieldLabel>
                <Input
                  type="number"
                  value={editing.latch_pin}
                  onChange={(e) =>
                    updateItem(editingIdx, { latch_pin: Number(e.target.value) || 0 })
                  }
                  className="tabular-nums"
                />
              </Field>
              <Field>
                <FieldLabel>{cfgT.chipCount}</FieldLabel>
                <Input
                  type="number"
                  min={1}
                  max={8}
                  value={editing.chip_count}
                  onChange={(e) =>
                    updateItem(editingIdx, {
                      chip_count: Math.max(1, Math.min(8, Number(e.target.value) || 1)),
                    })
                  }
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
