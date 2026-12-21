import * as React from "react"
import { ChevronDown, Network, Plus, Trash2 } from "lucide-react"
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
import { cn } from "@/lib/utils"
import type { AdapterConfig, CANSignalConfig } from "../lib/controller-config-schema"
import { CANSignalSheet } from "./config-can-sheet"
import { ConfigSectionCard, type PointRequestTarget } from "./config-io-sections"
import { ChannelTile } from "./config-section-card"

function nextCanId() {
  return `can_${Date.now()}`
}

interface CANConfigSectionProps {
  visible: boolean
  defaultOpen?: boolean
  isCustom: boolean
  adapters: AdapterConfig[]
  signals: CANSignalConfig[]
  controllerId: string
  pointsVersion?: number
  onChangeAdapters: (next: AdapterConfig[]) => void
  onChangeSignals: (next: CANSignalConfig[]) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemove?: () => void
}

export function CANConfigSection({
  visible,
  defaultOpen = false,
  isCustom,
  adapters,
  signals,
  controllerId,
  pointsVersion,
  onChangeAdapters,
  onChangeSignals,
  onRequestCreatePoint,
  onRemove,
}: CANConfigSectionProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [editingIdx, setEditingIdx] = React.useState<number | null>(null)
  const [open, setOpen] = React.useState(defaultOpen)
  const [showAdvanced, setShowAdvanced] = React.useState(false)
  const [selectedId, setSelectedId] = React.useState<string>("")

  if (!visible) return null

  const canAdapters = adapters.filter((a) => a.type === "can")
  const fallbackAdapter: AdapterConfig = {
    id: "can_1",
    name: `${cfgT.canChannelDefault} 1`,
    type: "can",
    driver: "can_twai",
    enabled: false,
    baud: 500000,
    mode: "normal",
    tx_pin: 20,
    rx_pin: 21,
  }
  const buses = canAdapters.length > 0 ? canAdapters : [fallbackAdapter]
  const activeAdapter = buses.find((b) => b.id === selectedId) ?? buses[0]
  const activeId = activeAdapter.id
  const isMulti = buses.length >= 2
  const activeEnabled = Boolean(activeAdapter.enabled)
  const anyEnabled = buses.some((b) => Boolean(b.enabled))
  const isMcp = activeAdapter.driver === "can_mcp2515"

  const patchBus = (id: string, patch: Partial<AdapterConfig>) => {
    const exists = adapters.some((a) => a.id === id)
    if (exists) {
      onChangeAdapters(adapters.map((a) => (a.id === id ? { ...a, ...patch } : a)))
    } else {
      onChangeAdapters([...adapters, { ...fallbackAdapter, id, ...patch }])
    }
  }

  const addCanBus = () => {
    const idx = buses.length + 1
    const newId = nextCanId()
    const next: AdapterConfig = {
      id: newId,
      name: `${cfgT.canChannelDefault} ${idx}`,
      type: "can",
      driver: "can_mcp2515",
      enabled: true,
      baud: 500000,
      mode: "normal",
      cs_pin: 10,
      sck_pin: 12,
      mosi_pin: 11,
      miso_pin: 13,
      crystal_mhz: 8,
    }
    const base = canAdapters.length > 0 ? adapters : [...adapters, fallbackAdapter]
    onChangeAdapters([...base, next])
    setSelectedId(newId)
    setOpen(true)
  }

  const removeCanBus = (id: string) => {
    const remaining = adapters.filter((a) => a.id !== id)
    onChangeAdapters(remaining)
    onChangeSignals(signals.filter((s) => s.adapter_id !== id))
    const nextCan = remaining.find((a) => a.type === "can")
    setSelectedId(nextCan?.id ?? "")
  }

  const filteredSignals = signals
    .map((sig, idx) => ({ sig, idx }))
    .filter(({ sig }) => (sig.adapter_id ? sig.adapter_id === activeId : activeId === buses[0].id))

  const addSignal = () => {
    const nextIdx = filteredSignals.length + 1
    onChangeSignals([
      ...signals,
      {
        id: nextCanId(),
        adapter_id: activeId,
        name: `${cfgT.signalDefaultName} ${nextIdx}`,
        can_id: "0x100",
        direction: "rx",
        byte_offset: 0,
        byte_length: 2,
        auto_create_point: true,
      },
    ])
    setEditingIdx(signals.length)
    setOpen(true)
  }

  const updateSignal = (idx: number, patch: Partial<CANSignalConfig>) => {
    onChangeSignals(signals.map((s, i) => (i === idx ? { ...s, ...patch } : s)))
  }

  return (
    <>
      <ConfigSectionCard
        icon={<Network className="size-4" />}
        tone="violet"
        title={cfgT.canTitle}
        countLabel={String(signals.length)}
        collapsible={anyEnabled || isMulti || isCustom}
        open={(anyEnabled || isMulti) && open}
        onOpenChange={setOpen}
        onRemove={onRemove}
        removeLabel={cfgT.removeModule}
        headerRight={
          !isMulti ? (
            <Switch
              checked={activeEnabled}
              onCheckedChange={(val) => {
                patchBus(activeId, { enabled: val })
                if (val) setOpen(true)
              }}
            />
          ) : undefined
        }
      >
        {(anyEnabled || isMulti) && (
          <>
            {(isMulti || isCustom) && (
              <div className="mb-2.5 flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-center gap-1.5">
                  {buses.map((b, i) => (
                    <button
                      key={b.id}
                      type="button"
                      onClick={() => setSelectedId(b.id)}
                      className={cn(
                        "rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors",
                        b.id === activeId
                          ? "border-violet-500/40 bg-violet-500/12 text-violet-700 dark:text-violet-300"
                          : "bg-background text-muted-foreground hover:text-foreground"
                      )}
                    >
                      {b.name || `${cfgT.canChannelDefault} ${i + 1}`}
                    </button>
                  ))}
                </div>
                {isCustom && (
                  <div className="flex items-center gap-1.5">
                    <Button type="button" size="sm" variant="outline" onClick={addCanBus}>
                      <Plus data-icon="inline-start" />
                      <span>{cfgT.addCanChannel}</span>
                    </Button>
                    {isMulti && (
                      <Button
                        type="button"
                        size="icon-sm"
                        variant="destructive"
                        onClick={() => removeCanBus(activeId)}
                      >
                        <Trash2 />
                      </Button>
                    )}
                  </div>
                )}
              </div>
            )}

            <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-muted/40 px-2.5 py-2">
              <div className="flex flex-wrap items-center gap-3">
                {isMulti && (
                  <Switch
                    checked={activeEnabled}
                    onCheckedChange={(val) => patchBus(activeId, { enabled: val })}
                  />
                )}

                <div className="flex items-center gap-1.5">
                  <span className="text-xs text-muted-foreground">{cfgT.baudRate}</span>
                  <Select
                    value={String(activeAdapter.baud ?? 500000)}
                    onValueChange={(v) => patchBus(activeId, { baud: Number(v) || 500000 })}
                  >
                    <SelectTrigger className="w-auto min-w-24 bg-background">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="125000">125000</SelectItem>
                        <SelectItem value="250000">250000</SelectItem>
                        <SelectItem value="500000">500000</SelectItem>
                        <SelectItem value="1000000">1000000</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>

                {isCustom && (
                  <Select
                    value={activeAdapter.driver || "can_twai"}
                    onValueChange={(driver) => patchBus(activeId, { driver })}
                  >
                    <SelectTrigger className="w-auto min-w-32 bg-background">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="can_twai">{cfgT.canDriverTwai}</SelectItem>
                        <SelectItem value="can_mcp2515">{cfgT.canDriverMcp2515}</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                )}

                {isCustom && !isMcp && (
                  <>
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">TX</span>
                      <Input
                        type="number"
                        value={activeAdapter.tx_pin ?? 20}
                        onChange={(e) => patchBus(activeId, { tx_pin: Number(e.target.value) || 0 })}
                        className="h-8 w-16 bg-background tabular-nums"
                      />
                    </div>
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">RX</span>
                      <Input
                        type="number"
                        value={activeAdapter.rx_pin ?? 21}
                        onChange={(e) => patchBus(activeId, { rx_pin: Number(e.target.value) || 0 })}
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

              {activeEnabled && (
                <Button type="button" variant="outline" onClick={addSignal}>
                  <Plus data-icon="inline-start" />
                  <span>{cfgT.addSignal}</span>
                </Button>
              )}
            </div>

            {showAdvanced && (
              <div className="mt-2 flex flex-wrap items-center gap-3 rounded-lg bg-muted/30 px-2.5 py-2">
                <div className="flex items-center gap-1.5">
                  <span className="text-xs text-muted-foreground">{cfgT.canMode}</span>
                  <Select
                    value={activeAdapter.mode || "normal"}
                    onValueChange={(mode) => patchBus(activeId, { mode })}
                  >
                    <SelectTrigger className="w-auto min-w-36 bg-background">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="normal">{cfgT.canModeNormal}</SelectItem>
                        <SelectItem value="listen_only">{cfgT.canModeListenOnly}</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>

                {isCustom && isMcp && (
                  <>
                    {(["cs_pin", "sck_pin", "mosi_pin", "miso_pin"] as const).map((k) => (
                      <div key={k} className="flex items-center gap-1">
                        <span className="text-xs uppercase text-muted-foreground">
                          {k.replace("_pin", "")}
                        </span>
                        <Input
                          type="number"
                          value={(activeAdapter[k] as number | undefined) ?? 10}
                          onChange={(e) => patchBus(activeId, { [k]: Number(e.target.value) || 0 })}
                          className="h-8 w-14 bg-background tabular-nums"
                        />
                      </div>
                    ))}
                    <div className="flex items-center gap-1.5">
                      <span className="text-xs text-muted-foreground">{cfgT.crystalMhz}</span>
                      <Select
                        value={String(activeAdapter.crystal_mhz ?? 8)}
                        onValueChange={(v) => patchBus(activeId, { crystal_mhz: Number(v) || 8 })}
                      >
                        <SelectTrigger className="w-auto min-w-16 bg-background">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            <SelectItem value="8">8</SelectItem>
                            <SelectItem value="16">16</SelectItem>
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                    </div>
                  </>
                )}
              </div>
            )}

            {activeEnabled && (
              <div className="mt-2.5">
                {filteredSignals.length === 0 ? (
                  <button
                    type="button"
                    onClick={addSignal}
                    className="w-full rounded-lg border border-dashed bg-muted/20 px-3 py-3 text-center text-xs text-muted-foreground transition-colors hover:bg-muted/40"
                  >
                    {cfgT.noSignals}
                  </button>
                ) : (
                  <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
                    {filteredSignals.map(({ sig, idx }) => (
                      <ChannelTile
                        key={sig.id || idx}
                        tone="violet"
                        badge={`${sig.can_id} · ${(sig.direction || "rx").toUpperCase()}`}
                        isBound={Boolean(sig.point_id)}
                        isAuto={!sig.point_id && Boolean(sig.auto_create_point)}
                        autoLabel={cfgT.autoCreateShort}
                        label={sig.name}
                        deleteLabel={t.common.delete}
                        onEdit={() => setEditingIdx(idx)}
                        onDelete={() =>
                          onChangeSignals(signals.filter((_, i) => i !== idx))
                        }
                      />
                    ))}
                  </div>
                )}
              </div>
            )}
          </>
        )}
      </ConfigSectionCard>

      <CANSignalSheet
        open={editingIdx !== null}
        signalIndex={editingIdx ?? 0}
        signal={editingIdx !== null ? signals[editingIdx] : undefined}
        controllerId={controllerId}
        pointsVersion={pointsVersion}
        onClose={() => setEditingIdx(null)}
        onUpdate={(patch) => editingIdx !== null && updateSignal(editingIdx, patch)}
        onDelete={() => {
          if (editingIdx !== null) {
            onChangeSignals(signals.filter((_, i) => i !== editingIdx))
            setEditingIdx(null)
          }
        }}
        onRequestCreatePoint={onRequestCreatePoint}
      />
    </>
  )
}
