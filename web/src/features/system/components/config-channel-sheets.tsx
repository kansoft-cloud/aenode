import { Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldContent, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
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
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import type {
  DigitalInputChannelConfig,
  I2CExpanderConfig,
  RelayChannelConfig,
  ShiftRegisterConfig,
} from "../lib/controller-config-schema"
import { ConfigPointPicker } from "./config-point-picker"

interface RelayDetailSheetProps {
  open: boolean
  index: number
  channel: RelayChannelConfig | undefined
  isCustom: boolean
  expanders: I2CExpanderConfig[]
  shiftRegisters: ShiftRegisterConfig[]
  controllerId: string
  pointsVersion?: number
  onClose: () => void
  onChange: (patch: Partial<RelayChannelConfig>) => void
  onDelete?: () => void
  onRequestCreatePoint: () => void
}

export function RelayDetailSheet({
  open,
  index,
  channel,
  isCustom,
  expanders,
  shiftRegisters,
  controllerId,
  pointsVersion,
  onClose,
  onChange,
  onDelete,
  onRequestCreatePoint,
}: RelayDetailSheetProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const hasExtraSource = expanders.length > 0 || shiftRegisters.length > 0
  const isExternalPin =
    expanders.some((e) => e.id === channel?.source) ||
    shiftRegisters.some((s) => s.id === channel?.source)

  return (
    <ResponsiveSheet
      open={open && Boolean(channel)}
      onClose={onClose}
      title={`${cfgT.relayPrefix} · ${cfgT.channelLabel} ${index + 1}`}
      size="sm"
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          {isCustom && onDelete ? (
            <Button
              type="button"
              variant="destructive"
              size="sm"
              onClick={() => {
                onDelete()
                onClose()
              }}
            >
              <Trash2 data-icon="inline-start" />
              <span>{t.common.delete}</span>
            </Button>
          ) : (
            <span />
          )}
          <Button type="button" size="sm" onClick={onClose}>
            {t.common.close}
          </Button>
        </div>
      }
    >
      {channel && (
        <FieldGroup>
          <Field>
            <FieldLabel>{cfgT.ioPointLabel}</FieldLabel>
            <ConfigPointPicker
              binding={channel}
              controllerId={controllerId}
              pointsVersion={pointsVersion}
              defaultAutoName={`${cfgT.relayPrefix} ${index + 1}`}
              onChange={(binding) => onChange(binding)}
              onRequestCreatePoint={onRequestCreatePoint}
            />
          </Field>

          <Field>
            <FieldLabel>{cfgT.failsafeLabel}</FieldLabel>
            <Select
              value={channel.failsafe || "keep"}
              onValueChange={(failsafe) => onChange({ failsafe })}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="keep">{cfgT.failsafeKeep}</SelectItem>
                  <SelectItem value="off">{cfgT.failsafeOff}</SelectItem>
                  <SelectItem value="on">{cfgT.failsafeOn}</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
            <FieldDescription className="text-xs">{cfgT.failsafeDesc}</FieldDescription>
          </Field>

          <Field orientation="horizontal" className="items-center justify-between rounded-lg border px-3 py-2">
            <FieldContent>
              <FieldLabel>{cfgT.activeLow}</FieldLabel>
              <FieldDescription className="text-xs">{cfgT.activeLowDesc}</FieldDescription>
            </FieldContent>
            <Switch
              checked={Boolean(channel.active_low)}
              onCheckedChange={(active_low) => onChange({ active_low })}
            />
          </Field>

          {isCustom && (
            <>
              {hasExtraSource && (
                <Field>
                  <FieldLabel>{cfgT.pinSource}</FieldLabel>
                  <Select
                    value={channel.source || "gpio"}
                    onValueChange={(source) => onChange({ source })}
                  >
                    <SelectTrigger className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="gpio">{cfgT.sourceGpio}</SelectItem>
                        {expanders.map((exp) => (
                          <SelectItem key={exp.id} value={exp.id}>
                            {exp.name} (0x{exp.address.toString(16).toUpperCase()})
                          </SelectItem>
                        ))}
                        {shiftRegisters.map((sr) => (
                          <SelectItem key={sr.id} value={sr.id}>
                            {sr.name} (74HC595)
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </Field>
              )}

              <Field>
                <FieldLabel>{isExternalPin ? cfgT.expanderPin : cfgT.pin}</FieldLabel>
                <Input
                  type="number"
                  value={channel.pin ?? ""}
                  onChange={(e) =>
                    onChange({
                      pin: e.target.value === "" ? undefined : Number(e.target.value),
                    })
                  }
                  placeholder={isExternalPin ? "0–63" : cfgT.pin}
                />
              </Field>
            </>
          )}
        </FieldGroup>
      )}
    </ResponsiveSheet>
  )
}

interface DiDetailSheetProps {
  open: boolean
  index: number
  channel: DigitalInputChannelConfig | undefined
  relays: RelayChannelConfig[]
  isCustom: boolean
  expanders: I2CExpanderConfig[]
  controllerId: string
  pointsVersion?: number
  onClose: () => void
  onChange: (patch: Partial<DigitalInputChannelConfig>) => void
  onDelete?: () => void
  onRequestCreatePoint: () => void
}

export function DiDetailSheet({
  open,
  index,
  channel,
  relays,
  isCustom,
  expanders,
  controllerId,
  pointsVersion,
  onClose,
  onChange,
  onDelete,
  onRequestCreatePoint,
}: DiDetailSheetProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const selectedExp = expanders.find((e) => e.id === channel?.source)

  return (
    <ResponsiveSheet
      open={open && Boolean(channel)}
      onClose={onClose}
      title={`${cfgT.diPrefix} · ${cfgT.channelLabel} ${index + 1}`}
      size="sm"
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          {isCustom && onDelete ? (
            <Button
              type="button"
              variant="destructive"
              size="sm"
              onClick={() => {
                onDelete()
                onClose()
              }}
            >
              <Trash2 data-icon="inline-start" />
              <span>{t.common.delete}</span>
            </Button>
          ) : (
            <span />
          )}
          <Button type="button" size="sm" onClick={onClose}>
            {t.common.close}
          </Button>
        </div>
      }
    >
      {channel && (
        <FieldGroup>
          <Field>
            <FieldLabel>{cfgT.ioPointLabel}</FieldLabel>
            <ConfigPointPicker
              binding={channel}
              controllerId={controllerId}
              pointsVersion={pointsVersion}
              defaultAutoName={`${cfgT.diPrefix} ${index + 1}`}
              onChange={(binding) => onChange(binding)}
              onRequestCreatePoint={onRequestCreatePoint}
            />
          </Field>

          {isCustom && (
            <>
              {expanders.length > 0 && (
                <Field>
                  <FieldLabel>{cfgT.pinSource}</FieldLabel>
                  <Select
                    value={channel.source || "gpio"}
                    onValueChange={(source) => onChange({ source })}
                  >
                    <SelectTrigger className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="gpio">{cfgT.sourceGpio}</SelectItem>
                        {expanders.map((exp) => (
                          <SelectItem key={exp.id} value={exp.id}>
                            {exp.name} (0x{exp.address.toString(16).toUpperCase()})
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </Field>
              )}

              <Field>
                <FieldLabel>{selectedExp ? cfgT.expanderPin : cfgT.pin}</FieldLabel>
                <Input
                  type="number"
                  value={channel.pin}
                  onChange={(e) => onChange({ pin: Number(e.target.value) || 0 })}
                />
              </Field>
            </>
          )}

          <Field>
            <FieldLabel>{cfgT.pullMode}</FieldLabel>
            <Select
              value={channel.pull_mode || "pullup"}
              onValueChange={(pull_mode) => onChange({ pull_mode })}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="pullup">{cfgT.pullUp}</SelectItem>
                  <SelectItem value="pulldown">{cfgT.pullDown}</SelectItem>
                  <SelectItem value="floating">{cfgT.pullFloating}</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>

          <Field>
            <FieldLabel>{cfgT.debounceMs}</FieldLabel>
            <Input
              type="number"
              value={channel.debounce_ms ?? 50}
              onChange={(e) => onChange({ debounce_ms: Number(e.target.value) || 0 })}
            />
            <FieldDescription className="text-xs">{cfgT.debounceDesc}</FieldDescription>
          </Field>

          <Field orientation="horizontal" className="items-center justify-between rounded-lg border px-3 py-2">
            <FieldContent>
              <FieldLabel>{cfgT.invert}</FieldLabel>
              <FieldDescription className="text-xs">{cfgT.invertDesc}</FieldDescription>
            </FieldContent>
            <Switch
              checked={Boolean(channel.invert)}
              onCheckedChange={(invert) => onChange({ invert })}
            />
          </Field>

          <Field>
            <FieldLabel>{cfgT.linkMode}</FieldLabel>
            <Select
              value={channel.link_mode || "none"}
              onValueChange={(link_mode) =>
                onChange(
                  link_mode === "none"
                    ? { link_mode, linked_relay_index: undefined }
                    : { link_mode }
                )
              }
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="none">{cfgT.linkModeNone}</SelectItem>
                  <SelectItem value="follow">{cfgT.linkModeFollow}</SelectItem>
                  <SelectItem value="toggle">{cfgT.linkModeToggle}</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
            <FieldDescription className="text-xs">{cfgT.linkModeDesc}</FieldDescription>
          </Field>

          {(channel.link_mode || "none") !== "none" && (
            <Field>
              <FieldLabel>{cfgT.linkedRelay}</FieldLabel>
              {relays.length === 0 ? (
                <p className="text-xs text-muted-foreground">{cfgT.noRelaysAvailable}</p>
              ) : (
                <Select
                  value={
                    channel.linked_relay_index !== undefined
                      ? String(channel.linked_relay_index)
                      : ""
                  }
                  onValueChange={(v) => onChange({ linked_relay_index: Number(v) })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder={cfgT.selectRelayPlaceholder} />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {relays.map((r, rIdx) => {
                        const chIndex = r.index ?? rIdx
                        const suffix = r.point_name || r.point_code
                        return (
                          <SelectItem key={chIndex} value={String(chIndex)}>
                            {`${cfgT.relayPrefix} ${chIndex + 1}${suffix ? ` (${suffix})` : ""}`}
                          </SelectItem>
                        )
                      })}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              )}
            </Field>
          )}
        </FieldGroup>
      )}
    </ResponsiveSheet>
  )
}
