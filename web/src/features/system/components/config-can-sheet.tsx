import * as React from "react"
import { ChevronDown, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"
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
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import type { CANSignalConfig } from "../lib/controller-config-schema"
import type { PointRequestTarget } from "./config-io-sections"
import { ConfigPointPicker } from "./config-point-picker"
import { FloatInput } from "./config-section-card"

interface CANSignalSheetProps {
  open: boolean
  signalIndex: number
  signal: CANSignalConfig | undefined
  controllerId: string
  pointsVersion?: number
  onClose: () => void
  onUpdate: (patch: Partial<CANSignalConfig>) => void
  onDelete: () => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
}

export function CANSignalSheet({
  open,
  signalIndex,
  signal,
  controllerId,
  pointsVersion,
  onClose,
  onUpdate,
  onDelete,
  onRequestCreatePoint,
}: CANSignalSheetProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [advOpen, setAdvOpen] = React.useState(false)

  return (
    <ResponsiveSheet
      open={open && Boolean(signal)}
      onClose={onClose}
      title={signal?.name?.trim() || cfgT.canSignalsTitle}
      size="md"
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          <Button
            type="button"
            size="sm"
            variant="destructive"
            onClick={() => {
              onDelete()
              onClose()
            }}
          >
            <Trash2 data-icon="inline-start" />
            <span>{t.common.delete}</span>
          </Button>
          <Button type="button" size="sm" onClick={onClose}>
            {t.common.close}
          </Button>
        </div>
      }
    >
      {signal && (
        <FieldGroup>
          <Field>
            <FieldLabel>{cfgT.signalName}</FieldLabel>
            <Input
              value={signal.name}
              onChange={(e) => onUpdate({ name: e.target.value })}
              placeholder={cfgT.signalName}
            />
          </Field>

          <Field>
            <FieldLabel>{cfgT.ioPointLabel}</FieldLabel>
            <ConfigPointPicker
              binding={signal}
              controllerId={controllerId}
              pointsVersion={pointsVersion}
              defaultAutoName={signal.name || `${cfgT.signalDefaultName} ${signalIndex + 1}`}
              onChange={(binding) => onUpdate(binding)}
              onRequestCreatePoint={() =>
                onRequestCreatePoint({ kind: "can", index: signalIndex })
              }
            />
          </Field>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field>
              <FieldLabel>{cfgT.canIdLabel}</FieldLabel>
              <Input
                value={signal.can_id}
                onChange={(e) => onUpdate({ can_id: e.target.value })}
                placeholder="0x100"
                className="font-mono"
              />
            </Field>

            <Field>
              <FieldLabel>{cfgT.canDirection}</FieldLabel>
              <Select
                value={signal.direction || "rx"}
                onValueChange={(direction) => onUpdate({ direction })}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem value="rx">{cfgT.canDirRx}</SelectItem>
                    <SelectItem value="tx">{cfgT.canDirTx}</SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <Field>
              <FieldLabel>{cfgT.byteOffset}</FieldLabel>
              <Input
                type="number"
                min={0}
                max={7}
                value={signal.byte_offset}
                onChange={(e) =>
                  onUpdate({ byte_offset: Number(e.target.value) || 0 })
                }
                className="tabular-nums"
              />
            </Field>

            <Field>
              <FieldLabel>{cfgT.byteLength}</FieldLabel>
              <Input
                type="number"
                min={1}
                max={8}
                value={signal.byte_length}
                onChange={(e) =>
                  onUpdate({ byte_length: Number(e.target.value) || 1 })
                }
                className="tabular-nums"
              />
            </Field>
          </div>
          <FieldDescription className="-mt-2 text-xs">{cfgT.canByteDesc}</FieldDescription>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field>
              <FieldLabel>{cfgT.scale}</FieldLabel>
              <FloatInput
                value={signal.scale}
                defaultValue={1}
                onValueChange={(scale) => onUpdate({ scale })}
                className="tabular-nums"
              />
              <FieldDescription className="text-xs">{cfgT.scaleDesc}</FieldDescription>
            </Field>

            <Field
              orientation="horizontal"
              className="items-center justify-between self-end rounded-lg border px-3 py-1.5"
            >
              <FieldLabel>{cfgT.signedValue}</FieldLabel>
              <Switch
                checked={Boolean(signal.signed)}
                onCheckedChange={(signed) => onUpdate({ signed })}
              />
            </Field>
          </div>

          <Collapsible open={advOpen} onOpenChange={setAdvOpen}>
            <CollapsibleTrigger asChild>
              <Button
                type="button"
                variant="ghost"
                size="xs"
                className="px-0 text-muted-foreground hover:bg-transparent hover:text-foreground"
              >
                <ChevronDown
                  className={`size-3.5 transition-transform ${advOpen ? "rotate-180" : ""}`}
                />
                <span>{cfgT.advancedOptions}</span>
              </Button>
            </CollapsibleTrigger>
            <CollapsibleContent className="pt-3">
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Field>
                  <FieldLabel>{cfgT.offset}</FieldLabel>
                  <FloatInput
                    value={signal.offset}
                    defaultValue={0}
                    onValueChange={(offset) => onUpdate({ offset })}
                    className="tabular-nums"
                  />
                </Field>
                <Field>
                  <FieldLabel>{cfgT.endianness}</FieldLabel>
                  <Select
                    value={signal.endianness || "le"}
                    onValueChange={(endianness) => onUpdate({ endianness })}
                  >
                    <SelectTrigger className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="le">{cfgT.endianLe}</SelectItem>
                        <SelectItem value="be">{cfgT.endianBe}</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </Field>
              </div>
            </CollapsibleContent>
          </Collapsible>
        </FieldGroup>
      )}
    </ResponsiveSheet>
  )
}
