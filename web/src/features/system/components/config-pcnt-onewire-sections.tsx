import * as React from "react"
import { Activity, Plus, Thermometer, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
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
import type { OneWireSensorConfig, PulseCounterConfig } from "../lib/controller-config-schema"
import type { PointRequestTarget } from "./config-io-sections"
import { ConfigPointPicker } from "./config-point-picker"
import { ChannelTile, ConfigSectionCard, FloatInput } from "./config-section-card"

interface PulseCountersSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  items: PulseCounterConfig[]
  controllerId: string
  pointsVersion?: number
  onChange: (next: PulseCounterConfig[]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function PulseCountersConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  items,
  controllerId,
  pointsVersion,
  onChange,
  onRequestCreatePoint,
  onRemove,
}: PulseCountersSectionProps) {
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
        id: `pcnt_${Date.now()}`,
        name: `${cfgT.pcntPrefix} ${idx + 1}`,
        pin: 4 + idx,
        mode: "count",
        edge: "rising",
        scale: 1,
        poll_interval_ms: 1000,
        auto_create_point: true,
      },
    ])
    setEditingIdx(items.length)
    setOpen(true)
  }

  const updateItem = (idx: number, patch: Partial<PulseCounterConfig>) => {
    onChange(items.map((item, i) => (i === idx ? { ...item, ...patch } : item)))
  }

  const editing = editingIdx !== null ? items[editingIdx] : undefined

  return (
    <>
      <ConfigSectionCard
        icon={<Activity className="size-4" />}
        tone="sky"
        title={cfgT.pcntTitle}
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
              <span>{cfgT.addPcnt}</span>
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
            {cfgT.noPcnt}
          </button>
        ) : (
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {items.map((item, idx) => (
              <ChannelTile
                key={item.id || idx}
                tone="sky"
                badge={`GPIO ${item.pin}`}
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
        title={editing?.name?.trim() || cfgT.pcntTitle}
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
                defaultAutoName={editing.name || `${cfgT.pcntPrefix} ${editingIdx + 1}`}
                onChange={(binding) => updateItem(editingIdx, binding)}
                onRequestCreatePoint={() =>
                  onRequestCreatePoint({ kind: "pcnt", index: editingIdx })
                }
              />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field>
                <FieldLabel>{cfgT.pin}</FieldLabel>
                <Input
                  type="number"
                  value={editing.pin}
                  onChange={(e) => updateItem(editingIdx, { pin: Number(e.target.value) || 0 })}
                  className="tabular-nums"
                />
              </Field>
              <Field>
                <FieldLabel>{cfgT.scale}</FieldLabel>
                <FloatInput
                  value={editing.scale}
                  defaultValue={1}
                  onValueChange={(scale) => updateItem(editingIdx, { scale })}
                  className="tabular-nums"
                />
                <FieldDescription className="text-xs">{cfgT.pcntScaleDesc}</FieldDescription>
              </Field>
              <Field>
                <FieldLabel>{cfgT.pcntMode}</FieldLabel>
                <Select
                  value={editing.mode || "count"}
                  onValueChange={(mode) => updateItem(editingIdx, { mode })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value="count">{cfgT.pcntModeCount}</SelectItem>
                      <SelectItem value="frequency">{cfgT.pcntModeFreq}</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>
              <Field>
                <FieldLabel>{cfgT.pcntEdge}</FieldLabel>
                <Select
                  value={editing.edge || "rising"}
                  onValueChange={(edge) => updateItem(editingIdx, { edge })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value="rising">{cfgT.edgeRising}</SelectItem>
                      <SelectItem value="falling">{cfgT.edgeFalling}</SelectItem>
                      <SelectItem value="both">{cfgT.edgeBoth}</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>
            </div>
          </FieldGroup>
        )}
      </ResponsiveSheet>
    </>
  )
}

interface OneWireSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  items: OneWireSensorConfig[]
  controllerId: string
  pointsVersion?: number
  onChange: (next: OneWireSensorConfig[]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function OneWireConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  items,
  controllerId,
  pointsVersion,
  onChange,
  onRequestCreatePoint,
  onRemove,
}: OneWireSectionProps) {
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
        id: `ow_${Date.now()}`,
        name: `${cfgT.onewirePrefix} ${idx + 1}`,
        pin: 14,
        poll_interval_ms: 2000,
        auto_create_point: true,
      },
    ])
    setEditingIdx(items.length)
    setOpen(true)
  }

  const updateItem = (idx: number, patch: Partial<OneWireSensorConfig>) => {
    onChange(items.map((item, i) => (i === idx ? { ...item, ...patch } : item)))
  }

  const editing = editingIdx !== null ? items[editingIdx] : undefined

  return (
    <>
      <ConfigSectionCard
        icon={<Thermometer className="size-4" />}
        tone="amber"
        title={cfgT.onewireTitle}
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
              <span>{cfgT.addOneWire}</span>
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
            {cfgT.noOneWire}
          </button>
        ) : (
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {items.map((item, idx) => (
              <ChannelTile
                key={item.id || idx}
                tone="amber"
                badge={`GPIO ${item.pin}`}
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
        title={editing?.name?.trim() || cfgT.onewireTitle}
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
                defaultAutoName={editing.name || `${cfgT.onewirePrefix} ${editingIdx + 1}`}
                onChange={(binding) => updateItem(editingIdx, binding)}
                onRequestCreatePoint={() =>
                  onRequestCreatePoint({ kind: "onewire", index: editingIdx })
                }
              />
            </Field>
            <Field>
              <FieldLabel>{cfgT.pin}</FieldLabel>
              <Input
                type="number"
                value={editing.pin}
                onChange={(e) => updateItem(editingIdx, { pin: Number(e.target.value) || 0 })}
                className="tabular-nums"
              />
            </Field>
            <Field>
              <FieldLabel>{cfgT.romAddress}</FieldLabel>
              <Input
                value={editing.address ?? ""}
                onChange={(e) => updateItem(editingIdx, { address: e.target.value })}
                placeholder={cfgT.romAddressPlaceholder}
                className="font-mono"
              />
            </Field>
          </FieldGroup>
        )}
      </ResponsiveSheet>
    </>
  )
}
