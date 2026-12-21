import * as React from "react"
import { Cable, ChevronDown, Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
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
import type {
  AdapterConfig,
  RS485RegisterConfig,
  RS485SlaveConfig,
} from "../lib/controller-config-schema"
import { ConfigSectionCard, type PointRequestTarget } from "./config-io-sections"
import { RS485SlaveSheet } from "./config-rs485-sheet"
import { ChannelTile } from "./config-section-card"

function upsertRS485Adapter(
  adapters: AdapterConfig[],
  defaults: AdapterConfig,
  patch: Partial<AdapterConfig>
): AdapterConfig[] {
  const idx = adapters.findIndex((a) => a.type === "rs485")
  if (idx >= 0) {
    return adapters.map((a, i) => (i === idx ? { ...a, ...patch } : a))
  }
  return [...adapters, { ...defaults, ...patch }]
}

interface RS485ConfigSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  adapters: AdapterConfig[]
  slaves: RS485SlaveConfig[]
  controllerId: string
  pointsVersion?: number
  onChangeAdapters: (next: AdapterConfig[]) => void
  onChangeSlaves: (next: RS485SlaveConfig[]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function RS485ConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  adapters,
  slaves,
  controllerId,
  pointsVersion,
  onChangeAdapters,
  onChangeSlaves,
  onRequestCreatePoint,
  onRemove,
}: RS485ConfigSectionProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [editingSlaveIdx, setEditingSlaveIdx] = React.useState<number | null>(null)
  const [open, setOpen] = React.useState(defaultOpen)
  const [showAdvanced, setShowAdvanced] = React.useState(false)

  if (!visible) return null

  const rs485Adapter = adapters.find((a) => a.type === "rs485")
  const enabled = Boolean(rs485Adapter?.enabled)
  const defaults: AdapterConfig = {
    id: "rs485_main",
    type: "rs485",
    enabled: true,
    baud: 9600,
    poll_interval_ms: 1000,
    tx_pin: 17,
    rx_pin: 18,
  }

  const patchAdapter = (patch: Partial<AdapterConfig>) => {
    onChangeAdapters(upsertRS485Adapter(adapters, defaults, patch))
  }

  const addSlave = () => {
    const nextIdx = slaves.length + 1
    onChangeSlaves([
      ...slaves,
      {
        id: `slave_${Date.now()}`,
        name: `${cfgT.slaveDefaultName} ${nextIdx}`,
        slave_id: nextIdx,
        registers: [],
      },
    ])
    setEditingSlaveIdx(slaves.length)
    setOpen(true)
  }

  const updateSlave = (sIdx: number, patch: Partial<RS485SlaveConfig>) => {
    onChangeSlaves(slaves.map((s, i) => (i === sIdx ? { ...s, ...patch } : s)))
  }

  const addRegister = (sIdx: number) => {
    const slave = slaves[sIdx]
    if (!slave) return
    const nextReg: RS485RegisterConfig = {
      id: `reg_${Date.now()}`,
      address: 0,
      function_code: 3,
      data_type: "uint16",
      point_name: `${slave.name} #${slave.registers.length + 1}`,
      auto_create_point: true,
    }
    updateSlave(sIdx, { registers: [...slave.registers, nextReg] })
  }

  const updateRegister = (
    sIdx: number,
    rIdx: number,
    patch: Partial<RS485RegisterConfig>
  ) => {
    const slave = slaves[sIdx]
    if (!slave) return
    updateSlave(sIdx, {
      registers: slave.registers.map((r, i) => (i === rIdx ? { ...r, ...patch } : r)),
    })
  }

  const editingSlave = editingSlaveIdx !== null ? slaves[editingSlaveIdx] : undefined

  return (
    <>
      <ConfigSectionCard
        icon={<Cable className="size-4" />}
        tone="amber"
        title={cfgT.rs485Title}
        countLabel={String(slaves.length)}
        collapsible={enabled}
        open={enabled && open}
        onOpenChange={setOpen}
        onRemove={onRemove}
        removeLabel={cfgT.removeModule}
        headerRight={
          <Switch
            checked={enabled}
            onCheckedChange={(val) => {
              patchAdapter({ enabled: val })
              if (val) setOpen(true)
            }}
          />
        }
      >
        {enabled && (
          <>
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-muted/40 px-2.5 py-2">
              <div className="flex flex-wrap items-center gap-3">
                <div className="flex items-center gap-1.5">
                  <span className="text-xs text-muted-foreground">{cfgT.baudRate}</span>
                  <Select
                    value={String(rs485Adapter?.baud ?? 9600)}
                    onValueChange={(v) => patchAdapter({ baud: Number(v) || 9600 })}
                  >
                    <SelectTrigger className="w-auto min-w-24 bg-background">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="9600">9600</SelectItem>
                        <SelectItem value="19200">19200</SelectItem>
                        <SelectItem value="38400">38400</SelectItem>
                        <SelectItem value="57600">57600</SelectItem>
                        <SelectItem value="115200">115200</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>

                <div className="flex items-center gap-1.5">
                  <span className="text-xs text-muted-foreground">{cfgT.pollIntervalMs}</span>
                  <Input
                    type="number"
                    value={rs485Adapter?.poll_interval_ms ?? 1000}
                    onChange={(e) =>
                      patchAdapter({ poll_interval_ms: Number(e.target.value) || 1000 })
                    }
                    className="h-8 w-20 bg-background tabular-nums"
                  />
                </div>

                {isCustom && (
                  <>
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">TX</span>
                      <Input
                        type="number"
                        value={rs485Adapter?.tx_pin ?? 17}
                        onChange={(e) => patchAdapter({ tx_pin: Number(e.target.value) || 0 })}
                        className="h-8 w-16 bg-background tabular-nums"
                      />
                    </div>
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">RX</span>
                      <Input
                        type="number"
                        value={rs485Adapter?.rx_pin ?? 18}
                        onChange={(e) => patchAdapter({ rx_pin: Number(e.target.value) || 0 })}
                        className="h-8 w-16 bg-background tabular-nums"
                      />
                    </div>
                  </>
                )}

                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  className="h-8 gap-1 px-2 text-xs text-muted-foreground"
                  onClick={() => setShowAdvanced((v) => !v)}
                >
                  <ChevronDown
                    className={`size-3.5 transition-transform ${showAdvanced ? "rotate-180" : ""}`}
                  />
                  <span>{cfgT.advancedOptions}</span>
                </Button>
              </div>

              <Button type="button" variant="outline" onClick={addSlave}>
                <Plus data-icon="inline-start" />
                <span>{cfgT.addSlave}</span>
              </Button>
            </div>

            {showAdvanced && (
              <div className="mt-2 flex flex-wrap items-center gap-3 rounded-lg bg-muted/30 px-2.5 py-2">
                <div className="flex items-center gap-1.5">
                  <span className="text-xs text-muted-foreground">{cfgT.framing}</span>
                  <Select
                    value={rs485Adapter?.framing || "8N1"}
                    onValueChange={(framing) => patchAdapter({ framing })}
                  >
                    <SelectTrigger className="w-auto min-w-20 bg-background">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="8N1">8N1</SelectItem>
                        <SelectItem value="8E1">8E1</SelectItem>
                        <SelectItem value="8O1">8O1</SelectItem>
                        <SelectItem value="8N2">8N2</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>

                {isCustom && (
                  <>
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">{cfgT.deRePin}</span>
                      <Input
                        type="number"
                        value={rs485Adapter?.de_re_pin ?? -1}
                        onChange={(e) =>
                          patchAdapter({ de_re_pin: Number(e.target.value) })
                        }
                        placeholder={cfgT.deRePinPlaceholder}
                        className="h-8 w-16 bg-background tabular-nums"
                      />
                    </div>
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">{cfgT.uartPort}</span>
                      <Select
                        value={String(rs485Adapter?.uart_port ?? 1)}
                        onValueChange={(v) => patchAdapter({ uart_port: Number(v) || 1 })}
                      >
                        <SelectTrigger className="w-auto min-w-20 bg-background">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            <SelectItem value="1">UART1</SelectItem>
                            <SelectItem value="2">UART2</SelectItem>
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                    </div>
                  </>
                )}
              </div>
            )}

            <div className="mt-2.5">
              {slaves.length === 0 ? (
                <button
                  type="button"
                  onClick={addSlave}
                  className="w-full rounded-lg border border-dashed bg-muted/20 px-3 py-3 text-center text-xs text-muted-foreground transition-colors hover:bg-muted/40"
                >
                  {cfgT.noSlaves}
                </button>
              ) : (
                <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
                  {slaves.map((slave, sIdx) => (
                    <ChannelTile
                      key={slave.id || sIdx}
                      tone="amber"
                      badge={`ID ${slave.slave_id}`}
                      metaText={String(slave.registers.length)}
                      label={slave.name}
                      deleteLabel={t.common.delete}
                      onEdit={() => setEditingSlaveIdx(sIdx)}
                      onDelete={() =>
                        onChangeSlaves(slaves.filter((_, i) => i !== sIdx))
                      }
                    />
                  ))}
                </div>
              )}
            </div>
          </>
        )}
      </ConfigSectionCard>

      <RS485SlaveSheet
        open={editingSlaveIdx !== null && Boolean(editingSlave)}
        slaveIndex={editingSlaveIdx ?? 0}
        slave={editingSlave}
        controllerId={controllerId}
        pointsVersion={pointsVersion}
        onClose={() => setEditingSlaveIdx(null)}
        onUpdateSlave={(patch) => editingSlaveIdx !== null && updateSlave(editingSlaveIdx, patch)}
        onDeleteSlave={() => {
          if (editingSlaveIdx !== null) {
            onChangeSlaves(slaves.filter((_, i) => i !== editingSlaveIdx))
            setEditingSlaveIdx(null)
          }
        }}
        onAddRegister={() => editingSlaveIdx !== null && addRegister(editingSlaveIdx)}
        onUpdateRegister={(rIdx, patch) =>
          editingSlaveIdx !== null && updateRegister(editingSlaveIdx, rIdx, patch)
        }
        onDeleteRegister={(rIdx) => {
          if (editingSlaveIdx !== null && editingSlave) {
            updateSlave(editingSlaveIdx, {
              registers: editingSlave.registers.filter((_, i) => i !== rIdx),
            })
          }
        }}
        onRequestCreatePoint={onRequestCreatePoint}
      />
    </>
  )
}
