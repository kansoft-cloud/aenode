import * as React from "react"
import { ChevronDown, Plus, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"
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
import type { RS485RegisterConfig, RS485SlaveConfig } from "../lib/controller-config-schema"
import type { PointRequestTarget } from "./config-io-sections"
import { ConfigPointPicker } from "./config-point-picker"
import { FloatInput } from "./config-section-card"

interface RS485SlaveSheetProps {
  open: boolean
  slaveIndex: number
  slave: RS485SlaveConfig | undefined
  controllerId: string
  pointsVersion?: number
  onClose: () => void
  onUpdateSlave: (patch: Partial<RS485SlaveConfig>) => void
  onDeleteSlave: () => void
  onAddRegister: () => void
  onUpdateRegister: (rIdx: number, patch: Partial<RS485RegisterConfig>) => void
  onDeleteRegister: (rIdx: number) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
}

export function RS485SlaveSheet({
  open,
  slaveIndex,
  slave,
  controllerId,
  pointsVersion,
  onClose,
  onUpdateSlave,
  onDeleteSlave,
  onAddRegister,
  onUpdateRegister,
  onDeleteRegister,
  onRequestCreatePoint,
}: RS485SlaveSheetProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [expandedAdv, setExpandedAdv] = React.useState<Record<string, boolean>>({})

  return (
    <ResponsiveSheet
      open={open && Boolean(slave)}
      onClose={onClose}
      title={slave?.name?.trim() || cfgT.slavesTitle}
      size="lg"
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          <Button
            type="button"
            size="sm"
            variant="destructive"
            onClick={() => {
              onDeleteSlave()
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
      {slave && (
        <div className="flex flex-col gap-4">
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_7rem]">
            <div className="flex flex-col gap-1">
              <span className="text-xs font-medium text-muted-foreground">{cfgT.slaveName}</span>
              <Input
                value={slave.name}
                onChange={(e) => onUpdateSlave({ name: e.target.value })}
                placeholder={cfgT.slaveName}
                className="h-8"
              />
            </div>
            <div className="flex flex-col gap-1">
              <span className="text-xs font-medium text-muted-foreground">{cfgT.slaveIdLabel}</span>
              <Input
                type="number"
                value={slave.slave_id}
                onChange={(e) => onUpdateSlave({ slave_id: Number(e.target.value) || 1 })}
                className="h-8 tabular-nums"
              />
            </div>
          </div>

          <div className="flex items-center justify-between gap-2 border-t pt-3">
            <span className="text-sm font-medium">
              {cfgT.registersTitle} ({slave.registers.length})
            </span>
            <Button type="button" size="sm" variant="outline" onClick={onAddRegister}>
              <Plus data-icon="inline-start" />
              <span>{cfgT.addRegister}</span>
            </Button>
          </div>

          {slave.registers.length === 0 ? (
            <p className="rounded-lg border border-dashed py-6 text-center text-sm text-muted-foreground">
              {cfgT.noRegisters}
            </p>
          ) : (
            <div className="flex flex-col gap-2.5">
              {slave.registers.map((reg, rIdx) => {
                const regKey = reg.id || String(rIdx)
                const isAdvOpen = Boolean(expandedAdv[regKey])
                return (
                  <div
                    key={regKey}
                    className="flex flex-col gap-2.5 rounded-lg border bg-muted/20 p-3"
                  >
                    <div className="flex items-end gap-2">
                      <div className="grid flex-1 grid-cols-2 gap-2 sm:grid-cols-4">
                        <div className="flex flex-col gap-1">
                          <span className="text-[11px] font-medium text-muted-foreground">
                            {cfgT.address}
                          </span>
                          <Input
                            type="number"
                            value={reg.address}
                            onChange={(e) =>
                              onUpdateRegister(rIdx, { address: Number(e.target.value) || 0 })
                            }
                            className="h-8 bg-background tabular-nums"
                          />
                        </div>

                        <div className="flex flex-col gap-1">
                          <span className="text-[11px] font-medium text-muted-foreground">
                            {cfgT.functionCode}
                          </span>
                          <Select
                            value={String(reg.function_code)}
                            onValueChange={(v) =>
                              onUpdateRegister(rIdx, { function_code: Number(v) || 3 })
                            }
                          >
                            <SelectTrigger className="w-full bg-background">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectGroup>
                                <SelectItem value="1">FC1</SelectItem>
                                <SelectItem value="2">FC2</SelectItem>
                                <SelectItem value="3">FC3</SelectItem>
                                <SelectItem value="4">FC4</SelectItem>
                                <SelectItem value="5">FC5</SelectItem>
                                <SelectItem value="6">FC6</SelectItem>
                                <SelectItem value="16">FC16</SelectItem>
                              </SelectGroup>
                            </SelectContent>
                          </Select>
                        </div>

                        <div className="flex flex-col gap-1">
                          <span className="text-[11px] font-medium text-muted-foreground">
                            {cfgT.dataType}
                          </span>
                          <Select
                            value={reg.data_type || "uint16"}
                            onValueChange={(data_type) => onUpdateRegister(rIdx, { data_type })}
                          >
                            <SelectTrigger className="w-full bg-background">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectGroup>
                                <SelectItem value="bool">bool</SelectItem>
                                <SelectItem value="uint16">uint16</SelectItem>
                                <SelectItem value="int16">int16</SelectItem>
                                <SelectItem value="uint32">uint32</SelectItem>
                                <SelectItem value="int32">int32</SelectItem>
                                <SelectItem value="float32">float32</SelectItem>
                              </SelectGroup>
                            </SelectContent>
                          </Select>
                        </div>

                        <div className="flex flex-col gap-1">
                          <span className="text-[11px] font-medium text-muted-foreground">
                            {cfgT.scale}
                          </span>
                          <FloatInput
                            value={reg.scale}
                            defaultValue={1}
                            onValueChange={(scale) => onUpdateRegister(rIdx, { scale })}
                            className="h-8 bg-background tabular-nums"
                          />
                        </div>
                      </div>

                      <Button
                        type="button"
                        size="icon-sm"
                        variant="destructive"
                        className="shrink-0"
                        aria-label={t.common.delete}
                        onClick={() => onDeleteRegister(rIdx)}
                      >
                        <Trash2 />
                      </Button>
                    </div>
                    <p className="text-[11px] text-muted-foreground">{cfgT.scaleDesc}</p>

                    <div className="flex flex-col gap-1">
                      <span className="text-[11px] font-medium text-muted-foreground">
                        {cfgT.ioPointLabel}
                      </span>
                      <ConfigPointPicker
                        binding={reg}
                        controllerId={controllerId}
                        pointsVersion={pointsVersion}
                        defaultAutoName={`${slave.name} ${reg.address}`}
                        onChange={(binding) => onUpdateRegister(rIdx, binding)}
                        onRequestCreatePoint={() =>
                          onRequestCreatePoint({
                            kind: "rs485",
                            slaveIndex,
                            regIndex: rIdx,
                          })
                        }
                      />
                    </div>

                    <Collapsible
                      open={isAdvOpen}
                      onOpenChange={(next) =>
                        setExpandedAdv((prev) => ({ ...prev, [regKey]: next }))
                      }
                    >
                      <CollapsibleTrigger asChild>
                        <Button
                          type="button"
                          variant="ghost"
                          size="xs"
                          className="px-0 text-[11px] text-muted-foreground hover:bg-transparent hover:text-foreground"
                        >
                          <ChevronDown
                            className={`size-3 transition-transform ${isAdvOpen ? "rotate-180" : ""}`}
                          />
                          <span>{cfgT.advancedOptions}</span>
                        </Button>
                      </CollapsibleTrigger>
                      <CollapsibleContent className="pt-2">
                        <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                          <div className="flex flex-col gap-1">
                            <span className="text-[11px] text-muted-foreground">{cfgT.offset}</span>
                            <FloatInput
                              value={reg.offset}
                              defaultValue={0}
                              onValueChange={(offset) => onUpdateRegister(rIdx, { offset })}
                              className="h-8 bg-background tabular-nums"
                            />
                          </div>
                          <div className="flex flex-col gap-1">
                            <span className="text-[11px] text-muted-foreground">
                              {cfgT.byteOrder}
                            </span>
                            <Select
                              value={reg.byte_order || "ABCD"}
                              onValueChange={(byte_order) =>
                                onUpdateRegister(rIdx, { byte_order })
                              }
                            >
                              <SelectTrigger className="w-full bg-background">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent>
                                <SelectGroup>
                                  <SelectItem value="ABCD">ABCD</SelectItem>
                                  <SelectItem value="CDAB">CDAB</SelectItem>
                                  <SelectItem value="BADC">BADC</SelectItem>
                                  <SelectItem value="DCBA">DCBA</SelectItem>
                                </SelectGroup>
                              </SelectContent>
                            </Select>
                          </div>
                          <div className="flex flex-col gap-1">
                            <span className="text-[11px] text-muted-foreground">
                              {cfgT.readFunctionCode}
                            </span>
                            <Select
                              value={String(reg.read_function_code ?? 0)}
                              onValueChange={(v) =>
                                onUpdateRegister(rIdx, {
                                  read_function_code: Number(v) || undefined,
                                })
                              }
                            >
                              <SelectTrigger className="w-full bg-background">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent>
                                <SelectGroup>
                                  <SelectItem value="0">{cfgT.readFcAuto}</SelectItem>
                                  <SelectItem value="1">FC1</SelectItem>
                                  <SelectItem value="2">FC2</SelectItem>
                                  <SelectItem value="3">FC3</SelectItem>
                                  <SelectItem value="4">FC4</SelectItem>
                                </SelectGroup>
                              </SelectContent>
                            </Select>
                          </div>
                        </div>
                      </CollapsibleContent>
                    </Collapsible>
                  </div>
                )
              })}
            </div>
          )}
        </div>
      )}
    </ResponsiveSheet>
  )
}
