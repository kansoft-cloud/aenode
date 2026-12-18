import * as React from "react"
import { Activity, Plus, Zap } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import type {
  ChannelPointBinding,
  ControllerUIConfig,
  DigitalInputChannelConfig,
  I2CExpanderConfig,
  RelayChannelConfig,
  ShiftRegisterConfig,
} from "../lib/controller-config-schema"
import type { IOPointItem } from "../types"
import { DiDetailSheet, RelayDetailSheet } from "./config-channel-sheets"
import { ChannelTile, ConfigSectionCard, type ConfigSectionTone } from "./config-section-card"

export { ConfigSectionCard, type ConfigSectionTone }

export type PointRequestTarget =
  | { kind: "relay"; index: number }
  | { kind: "di"; index: number }
  | { kind: "rs485"; slaveIndex: number; regIndex: number }
  | { kind: "can"; index: number }
  | { kind: "ai"; index: number }
  | { kind: "ao"; index: number }
  | { kind: "pcnt"; index: number }
  | { kind: "onewire"; index: number }

function formatBindingLabel(
  binding: ChannelPointBinding,
  ioPoints: IOPointItem[],
  autoLabel: string,
  unassignedLabel: string
): { text: string; muted: boolean } {
  if (binding.point_id) {
    const found = ioPoints.find((p) => p.id === binding.point_id)
    return {
      text: found?.name || binding.point_name || binding.point_code || unassignedLabel,
      muted: false,
    }
  }
  if (binding.auto_create_point) {
    return { text: binding.point_name?.trim() || autoLabel, muted: false }
  }
  return { text: unassignedLabel, muted: true }
}

interface RelaysConfigSectionProps {
  visible?: boolean
  defaultOpen?: boolean
  relays: ControllerUIConfig["relays"]
  isCustom: boolean
  expanders: I2CExpanderConfig[]
  shiftRegisters: ShiftRegisterConfig[]
  ioPoints: IOPointItem[]
  onChange: (next: ControllerUIConfig["relays"]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function RelaysConfigSection({
  visible = true,
  defaultOpen = false,
  relays,
  isCustom,
  expanders,
  shiftRegisters,
  ioPoints,
  onChange,
  onRequestCreatePoint,
  onRemove,
}: RelaysConfigSectionProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [open, setOpen] = React.useState(defaultOpen)

  if (!visible || (!isCustom && relays.channels.length === 0)) return null

  const assignedCount = relays.channels.filter(
    (ch) => Boolean(ch.point_id || ch.auto_create_point)
  ).length
  const unbound = relays.channels.filter((ch) => !ch.point_id)
  const autoCreateMaster =
    unbound.length > 0
      ? unbound.some((ch) => Boolean(ch.auto_create_point))
      : relays.channels.length > 0

  const toggleMasterAutoCreate = (checked: boolean) => {
    onChange({
      ...relays,
      channels: relays.channels.map((ch) =>
        ch.point_id ? ch : { ...ch, auto_create_point: checked }
      ),
    })
  }

  const updateChannel = (idx: number, patch: Partial<RelayChannelConfig>) => {
    onChange({
      ...relays,
      channels: relays.channels.map((ch, i) => (i === idx ? { ...ch, ...patch } : ch)),
    })
  }

  const addChannel = () => {
    const nextIdx = relays.channels.length
    const nextCh: RelayChannelConfig = {
      index: nextIdx,
      source: "gpio",
      pin: 21 + nextIdx,
      failsafe: "keep",
      auto_create_point: true,
    }
    const channels = [...relays.channels, nextCh]
    onChange({ ...relays, count: channels.length, channels })
    setOpen(true)
  }

  const removeChannel = (idx: number) => {
    const channels = relays.channels
      .filter((_, i) => i !== idx)
      .map((ch, i) => ({ ...ch, index: i }))
    onChange({ ...relays, count: channels.length, channels })
  }

  return (
    <>
      <ConfigSectionCard
        icon={<Zap className="size-4" />}
        tone="primary"
        title={cfgT.relaysTitle}
        countLabel={`${assignedCount}/${relays.channels.length}`}
        collapsible={relays.channels.length > 0}
        open={relays.channels.length > 0 && open}
        onOpenChange={setOpen}
        onRemove={onRemove}
        removeLabel={cfgT.removeModule}
        headerRight={
          <>
            {isCustom && (
              <Button type="button" size="sm" variant="outline" onClick={addChannel}>
                <Plus data-icon="inline-start" />
                <span>{cfgT.addChannel}</span>
              </Button>
            )}
            {relays.channels.length > 0 && (
              <label className="flex cursor-pointer items-center gap-1.5 text-xs text-muted-foreground">
                <span>{cfgT.autoCreateAll}</span>
                <Switch checked={autoCreateMaster} onCheckedChange={toggleMasterAutoCreate} />
              </label>
            )}
          </>
        }
      >
        {relays.channels.length > 0 && (
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {relays.channels.map((ch, idx) => {
              const status = formatBindingLabel(
                ch,
                ioPoints,
                `${cfgT.relayPrefix} ${idx + 1}`,
                cfgT.unassignedShort
              )
              const isBound = Boolean(ch.point_id)
              const isAuto = !isBound && Boolean(ch.auto_create_point)
              return (
                <ChannelTile
                  key={idx}
                  index={idx}
                  tone="primary"
                  isBound={isBound}
                  isAuto={isAuto}
                  autoLabel={cfgT.autoCreateShort}
                  label={status.text}
                  muted={status.muted}
                  deleteLabel={t.common.delete}
                  onEdit={() => setEditingIdx(idx)}
                  onDelete={isCustom ? () => removeChannel(idx) : undefined}
                />
              )
            })}
          </div>
        )}
      </ConfigSectionCard>

      <RelayDetailSheet
        open={editingIdx !== null}
        index={editingIdx ?? 0}
        channel={editingIdx !== null ? relays.channels[editingIdx] : undefined}
        isCustom={isCustom}
        expanders={expanders}
        shiftRegisters={shiftRegisters}
        ioPoints={ioPoints}
        onClose={() => setEditingIdx(null)}
        onChange={(patch) => editingIdx !== null && updateChannel(editingIdx, patch)}
        onDelete={editingIdx !== null ? () => removeChannel(editingIdx) : undefined}
        onRequestCreatePoint={() =>
          editingIdx !== null && onRequestCreatePoint({ kind: "relay", index: editingIdx })
        }
      />
    </>
  )
}

interface DigitalInputsConfigSectionProps {
  visible?: boolean
  defaultOpen?: boolean
  digitalInputs: ControllerUIConfig["digital_inputs"]
  relays: RelayChannelConfig[]
  isCustom: boolean
  expanders: I2CExpanderConfig[]
  ioPoints: IOPointItem[]
  onChange: (next: ControllerUIConfig["digital_inputs"]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function DigitalInputsConfigSection({
  visible = true,
  defaultOpen = false,
  digitalInputs,
  relays,
  isCustom,
  expanders,
  ioPoints,
  onChange,
  onRequestCreatePoint,
  onRemove,
}: DigitalInputsConfigSectionProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [open, setOpen] = React.useState(defaultOpen)

  if (!visible || (!isCustom && digitalInputs.channels.length === 0)) return null

  const isChannelLinked = (ch: DigitalInputChannelConfig) =>
    Boolean(ch.link_mode && ch.link_mode !== "none" && ch.linked_relay_index !== undefined)

  const assignedCount = digitalInputs.channels.filter(
    (ch) => Boolean(ch.point_id || ch.auto_create_point || isChannelLinked(ch))
  ).length
  const unbound = digitalInputs.channels.filter((ch) => !ch.point_id && !isChannelLinked(ch))
  const autoCreateMaster =
    unbound.length > 0
      ? unbound.some((ch) => Boolean(ch.auto_create_point))
      : digitalInputs.channels.length > 0

  const toggleMasterAutoCreate = (checked: boolean) => {
    onChange({
      ...digitalInputs,
      channels: digitalInputs.channels.map((ch) =>
        ch.point_id || isChannelLinked(ch) ? ch : { ...ch, auto_create_point: checked }
      ),
    })
  }

  const updateChannel = (idx: number, patch: Partial<DigitalInputChannelConfig>) => {
    onChange({
      ...digitalInputs,
      channels: digitalInputs.channels.map((ch, i) => (i === idx ? { ...ch, ...patch } : ch)),
    })
  }

  const addChannel = () => {
    const nextIdx = digitalInputs.channels.length
    const nextCh: DigitalInputChannelConfig = {
      index: nextIdx,
      pin: 4 + nextIdx,
      invert: false,
      debounce_ms: 50,
      auto_create_point: true,
    }
    const channels = [...digitalInputs.channels, nextCh]
    onChange({ count: channels.length, channels })
    setOpen(true)
  }

  const removeChannel = (idx: number) => {
    const channels = digitalInputs.channels
      .filter((_, i) => i !== idx)
      .map((ch, i) => ({ ...ch, index: i }))
    onChange({ count: channels.length, channels })
  }

  return (
    <>
      <ConfigSectionCard
        icon={<Activity className="size-4" />}
        tone="sky"
        title={cfgT.diTitle}
        countLabel={`${assignedCount}/${digitalInputs.channels.length}`}
        collapsible={digitalInputs.channels.length > 0}
        open={digitalInputs.channels.length > 0 && open}
        onOpenChange={setOpen}
        onRemove={onRemove}
        removeLabel={cfgT.removeModule}
        headerRight={
          <>
            {isCustom && (
              <Button type="button" size="sm" variant="outline" onClick={addChannel}>
                <Plus data-icon="inline-start" />
                <span>{cfgT.addChannel}</span>
              </Button>
            )}
            {unbound.length > 0 && (
              <label className="flex cursor-pointer items-center gap-1.5 text-xs text-muted-foreground">
                <span>{cfgT.autoCreateAll}</span>
                <Switch checked={autoCreateMaster} onCheckedChange={toggleMasterAutoCreate} />
              </label>
            )}
          </>
        }
      >
        {digitalInputs.channels.length > 0 && (
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {digitalInputs.channels.map((ch, idx) => {
              const linked = isChannelLinked(ch)
              const status = formatBindingLabel(
                ch,
                ioPoints,
                `${cfgT.diPrefix} ${idx + 1}`,
                cfgT.unassignedShort
              )
              const isBound = Boolean(ch.point_id) || linked
              const isAuto = !ch.point_id && !linked && Boolean(ch.auto_create_point)
              const showRelayLabel = !ch.point_id && !ch.auto_create_point && linked
              const label = showRelayLabel
                ? `→ ${cfgT.relayPrefix} ${(ch.linked_relay_index ?? 0) + 1}`
                : status.text
              const muted = showRelayLabel ? false : status.muted
              const metaText = linked
                ? ch.link_mode === "toggle"
                  ? cfgT.linkModeToggleShort
                  : cfgT.linkModeFollowShort
                : undefined
              return (
                <ChannelTile
                  key={idx}
                  index={idx}
                  tone="sky"
                  isBound={isBound}
                  isAuto={isAuto}
                  autoLabel={cfgT.autoCreateShort}
                  metaText={metaText}
                  label={label}
                  muted={muted}
                  deleteLabel={t.common.delete}
                  onEdit={() => setEditingIdx(idx)}
                  onDelete={isCustom ? () => removeChannel(idx) : undefined}
                />
              )
            })}
          </div>
        )}
      </ConfigSectionCard>

      <DiDetailSheet
        open={editingIdx !== null}
        index={editingIdx ?? 0}
        channel={editingIdx !== null ? digitalInputs.channels[editingIdx] : undefined}
        relays={relays}
        isCustom={isCustom}
        expanders={expanders}
        ioPoints={ioPoints}
        onClose={() => setEditingIdx(null)}
        onChange={(patch) => editingIdx !== null && updateChannel(editingIdx, patch)}
        onDelete={editingIdx !== null ? () => removeChannel(editingIdx) : undefined}
        onRequestCreatePoint={() =>
          editingIdx !== null && onRequestCreatePoint({ kind: "di", index: editingIdx })
        }
      />
    </>
  )
}
