import * as React from "react"
import { Cpu, Plus, Trash2, X } from "lucide-react"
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
import type { I2CBusConfig, I2CExpanderConfig } from "../lib/controller-config-schema"
import { ChannelTile, ConfigSectionCard } from "./config-section-card"

interface ExpandersConfigSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  i2cBuses: I2CBusConfig[]
  expanders: I2CExpanderConfig[]
  onChangeBuses: (next: I2CBusConfig[]) => void
  onChangeExpanders: (next: I2CExpanderConfig[]) => void
  onRemoveBus2?: () => void
  onRemove?: () => void
}

const EXPANDER_CHIPS = [
  { value: "tca9554", labelKey: "expanderChipTca9554", defaultAddr: 0x20, addrs: [0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27] },
  { value: "pcf8574", labelKey: "expanderChipPcf8574", defaultAddr: 0x20, addrs: [0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27] },
  { value: "pcf8575", labelKey: "expanderChipPcf8575", defaultAddr: 0x20, addrs: [0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27] },
  { value: "mcp23017", labelKey: "expanderChipMcp23017", defaultAddr: 0x20, addrs: [0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27] },
  { value: "ads1115", labelKey: "expanderChipAds1115", defaultAddr: 0x48, addrs: [0x48, 0x49, 0x4a, 0x4b] },
  { value: "gp8403", labelKey: "expanderChipGp8403", defaultAddr: 0x58, addrs: [0x58, 0x59, 0x5a, 0x5b, 0x5c, 0x5d, 0x5e, 0x5f] },
  { value: "mcp4725", labelKey: "expanderChipMcp4725", defaultAddr: 0x60, addrs: [0x60, 0x61] },
] as const

const AUTO_CHIP_NAME_RE = /^(?:Chip |Expander )?[A-Z0-9]+ #(\d+)$/i

export function ExpandersConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  i2cBuses,
  expanders,
  onChangeBuses,
  onChangeExpanders,
  onRemoveBus2,
  onRemove,
}: ExpandersConfigSectionProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [open, setOpen] = React.useState(defaultOpen)
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)

  if (!visible) return null

  const buses =
    i2cBuses.length > 0 ? i2cBuses : [{ id: "i2c_1", sda_pin: 42, scl_pin: 41 }]

  const formatChipName = (chip: string, num: number) =>
    `${cfgT.expanderPrefix} ${chip.toUpperCase()} #${num}`

  const addExpander = (chip = "tca9554") => {
    const nextIdx = expanders.length
    let n = nextIdx + 1
    while (expanders.some((e) => e.id === `exp_${n}`)) n++
    const chipMeta = EXPANDER_CHIPS.find((c) => c.value === chip)
    const addr = chipMeta ? chipMeta.defaultAddr : 0x20 + (nextIdx % 8)
    const nextExp: I2CExpanderConfig = {
      id: `exp_${n}`,
      name: formatChipName(chip, n),
      chip,
      address: addr,
      i2c_bus_id: buses[0]?.id || "i2c_1",
    }
    onChangeExpanders([...expanders, nextExp])
    setEditingIdx(expanders.length)
    setOpen(true)
  }

  const updateBus = (idx: number, patch: Partial<I2CBusConfig>) => {
    onChangeBuses(buses.map((b, i) => (i === idx ? { ...b, ...patch } : b)))
  }

  const addBus2 = () => {
    if (buses.length >= 2) return
    onChangeBuses([...buses, { id: "i2c_2", sda_pin: 8, scl_pin: 9 }])
    setOpen(true)
  }

  const updateExpander = (idx: number, patch: Partial<I2CExpanderConfig>) => {
    onChangeExpanders(expanders.map((e, i) => (i === idx ? { ...e, ...patch } : e)))
  }

  const editing = editingIdx !== null ? expanders[editingIdx] : undefined

  return (
    <>
      <ConfigSectionCard
        icon={<Cpu className="size-4" />}
        tone="primary"
        title={cfgT.expandersTitle}
        countLabel={String(expanders.length)}
        collapsible={expanders.length > 0 || isCustom}
        open={open}
        onOpenChange={setOpen}
        onRemove={onRemove}
        removeLabel={cfgT.removeModule}
        headerRight={
          isCustom ? (
            <Button type="button" size="sm" variant="outline" onClick={() => addExpander("tca9554")}>
              <Plus data-icon="inline-start" />
              <span>{cfgT.addExpander}</span>
            </Button>
          ) : undefined
        }
      >
        <div className="flex flex-wrap items-center gap-2.5 rounded-lg bg-muted/40 px-2.5 py-2">
          {buses.map((bus, bIdx) => (
            <div key={bus.id || bIdx} className="flex flex-wrap items-center gap-2 rounded-md bg-background/70 px-2 py-1">
              {buses.length > 1 && (
                <span className="text-[11px] font-medium text-muted-foreground">
                  {bIdx === 0 ? cfgT.i2cBus1 : cfgT.i2cBus2}
                </span>
              )}
              <div className="flex items-center gap-1.5">
                <span className="text-xs text-muted-foreground">{cfgT.i2cSda}</span>
                <Input
                  type="number"
                  disabled={!isCustom}
                  value={bus.sda_pin}
                  onChange={(e) => updateBus(bIdx, { sda_pin: Number(e.target.value) || 0 })}
                  className="h-8 w-16 bg-background tabular-nums"
                />
              </div>
              <div className="flex items-center gap-1.5">
                <span className="text-xs text-muted-foreground">{cfgT.i2cScl}</span>
                <Input
                  type="number"
                  disabled={!isCustom}
                  value={bus.scl_pin}
                  onChange={(e) => updateBus(bIdx, { scl_pin: Number(e.target.value) || 0 })}
                  className="h-8 w-16 bg-background tabular-nums"
                />
              </div>
              {isCustom && bIdx > 0 && (
                <Button
                  type="button"
                  size="icon-xs"
                  variant="ghost"
                  className="text-muted-foreground hover:text-destructive"
                  onClick={() =>
                    onRemoveBus2 ? onRemoveBus2() : onChangeBuses(buses.slice(0, 1))
                  }
                  title={t.common.delete}
                >
                  <X className="size-3.5" />
                </Button>
              )}
            </div>
          ))}
          {isCustom && buses.length < 2 && (
            <Button type="button" size="xs" variant="ghost" onClick={addBus2} className="ml-auto text-muted-foreground">
              <Plus data-icon="inline-start" />
              <span>{cfgT.addI2cBus2}</span>
            </Button>
          )}
        </div>

        <div className="mt-2.5">
          {expanders.length === 0 ? (
            <button
              type="button"
              onClick={() => addExpander("tca9554")}
              className="w-full rounded-lg border border-dashed bg-muted/20 px-3 py-3 text-center text-xs text-muted-foreground transition-colors hover:bg-muted/40"
            >
              {cfgT.noExpanders}
            </button>
          ) : (
            <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
              {expanders.map((exp, idx) => (
                <ChannelTile
                  key={exp.id || idx}
                  tone="primary"
                  badge={`0x${exp.address.toString(16).toUpperCase()}`}
                  metaText={exp.chip.toUpperCase()}
                  label={exp.name}
                  deleteLabel={t.common.delete}
                  onEdit={() => setEditingIdx(idx)}
                  onDelete={
                    isCustom
                      ? () => onChangeExpanders(expanders.filter((_, i) => i !== idx))
                      : undefined
                  }
                />
              ))}
            </div>
          )}
        </div>
      </ConfigSectionCard>

      <ResponsiveSheet
        open={editingIdx !== null && Boolean(editing)}
        onClose={() => setEditingIdx(null)}
        title={editing?.name?.trim() || cfgT.expandersTitle}
        size="sm"
        footer={
          <div className="flex w-full items-center justify-between gap-2">
            {isCustom && editingIdx !== null ? (
              <Button
                type="button"
                size="sm"
                variant="destructive"
                onClick={() => {
                  onChangeExpanders(expanders.filter((_, i) => i !== editingIdx))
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
              <FieldLabel>{cfgT.expanderName}</FieldLabel>
              <Input
                value={editing.name}
                disabled={!isCustom}
                onChange={(e) => updateExpander(editingIdx, { name: e.target.value })}
              />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field>
                <FieldLabel>{cfgT.expanderChip}</FieldLabel>
                <Select
                  disabled={!isCustom}
                  value={editing.chip || "tca9554"}
                  onValueChange={(chip) => {
                    const meta = EXPANDER_CHIPS.find((c) => c.value === chip)
                    const autoMatch = AUTO_CHIP_NAME_RE.exec(editing.name.trim())
                    const nextName =
                      !editing.name.trim() || autoMatch
                        ? formatChipName(chip, Number(autoMatch?.[1] ?? editingIdx + 1))
                        : editing.name
                    updateExpander(editingIdx, {
                      chip,
                      name: nextName,
                      address: meta ? meta.defaultAddr : editing.address,
                    })
                  }}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {EXPANDER_CHIPS.map((c) => (
                        <SelectItem key={c.value} value={c.value}>
                          {cfgT[c.labelKey]}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>
              <Field>
                <FieldLabel>{cfgT.i2cAddress}</FieldLabel>
                <Select
                  disabled={!isCustom}
                  value={String(editing.address)}
                  onValueChange={(v) =>
                    updateExpander(editingIdx, { address: Number(v) || 0x20 })
                  }
                >
                  <SelectTrigger className="w-full font-mono">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {(
                        EXPANDER_CHIPS.find((c) => c.value === editing.chip)?.addrs ??
                        EXPANDER_CHIPS[0].addrs
                      ).map((addr) => (
                        <SelectItem key={addr} value={String(addr)}>
                          0x{addr.toString(16).toUpperCase()}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>
            </div>
            {buses.length > 1 && (
              <Field>
                <FieldLabel>{cfgT.i2cBusLabel}</FieldLabel>
                <Select
                  disabled={!isCustom}
                  value={editing.i2c_bus_id || buses[0]?.id || "i2c_1"}
                  onValueChange={(i2c_bus_id) => updateExpander(editingIdx, { i2c_bus_id })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {buses.map((b, bIdx) => (
                        <SelectItem key={b.id || bIdx} value={b.id || `i2c_${bIdx + 1}`}>
                          {bIdx === 0 ? cfgT.i2cBus1 : cfgT.i2cBus2} (SDA {b.sda_pin} / SCL {b.scl_pin})
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>
            )}
          </FieldGroup>
        )}
      </ResponsiveSheet>
    </>
  )
}
