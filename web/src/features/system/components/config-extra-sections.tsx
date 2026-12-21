import * as React from "react"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useI18n } from "@/i18n"
import type { ControllerUIConfig } from "../lib/controller-config-schema"
import { AnalogOutputsConfigSection } from "./config-analog-out-section"
import { AnalogInputsConfigSection } from "./config-analog-sections"
import { ConfigExtraProtocols } from "./config-extra-protocols"
import { ExpandersConfigSection } from "./config-expanders-section"
import {
  DigitalInputsConfigSection,
  RelaysConfigSection,
  type PointRequestTarget,
} from "./config-io-sections"
import { OneWireConfigSection, PulseCountersConfigSection } from "./config-pcnt-onewire-sections"
import { ShiftRegistersConfigSection } from "./config-shift-reg-section"

type ModuleKey =
  | "relays"
  | "di"
  | "rs485"
  | "can"
  | "expanders"
  | "shiftReg"
  | "ai"
  | "ao"
  | "pcnt"
  | "onewire"

const INITIAL_ENABLED: Record<ModuleKey, boolean> = {
  relays: false,
  di: false,
  rs485: false,
  can: false,
  expanders: false,
  shiftReg: false,
  ai: false,
  ao: false,
  pcnt: false,
  onewire: false,
}

interface ConfigExtraSectionsProps {
  isCustom: boolean
  showRs485Profile: boolean
  showCanProfile: boolean
  uiConfig: ControllerUIConfig
  controllerId: string
  pointsVersion?: number
  onPatchConfig: (patch: Partial<ControllerUIConfig>) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
}

export function ConfigExtraSections({
  isCustom,
  showRs485Profile,
  showCanProfile,
  uiConfig,
  controllerId,
  pointsVersion,
  onPatchConfig,
  onRequestCreatePoint,
}: ConfigExtraSectionsProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [enabled, setEnabled] = React.useState<Record<ModuleKey, boolean>>(INITIAL_ENABLED)
  const [confirmRemove, setConfirmRemove] = React.useState<ModuleKey | null>(null)
  const [confirmRemoveBus2, setConfirmRemoveBus2] = React.useState(false)

  const hasRs485 =
    uiConfig.rs485_slaves.length > 0 || uiConfig.adapters.some((a) => a.type === "rs485")
  const hasCan =
    uiConfig.can_signals.length > 0 || uiConfig.adapters.some((a) => a.type === "can")
  const hasI2cAnalog =
    (uiConfig.analog_inputs ?? []).some((a) => a.driver === "ads1115") ||
    (uiConfig.analog_outputs ?? []).some((a) => a.driver === "gp8403" || a.driver === "mcp4725")

  const vis: Record<ModuleKey, boolean> = {
    relays: isCustom
      ? enabled.relays || uiConfig.relays.channels.length > 0
      : uiConfig.relays.channels.length > 0,
    di: isCustom
      ? enabled.di || uiConfig.digital_inputs.channels.length > 0
      : uiConfig.digital_inputs.channels.length > 0,
    rs485: isCustom ? enabled.rs485 || hasRs485 : showRs485Profile,
    can: isCustom ? enabled.can || hasCan : showCanProfile,
    expanders:
      isCustom &&
      (enabled.expanders || (uiConfig.i2c_expanders?.length ?? 0) > 0 || hasI2cAnalog),
    shiftReg: isCustom && (enabled.shiftReg || (uiConfig.shift_registers?.length ?? 0) > 0),
    ai: enabled.ai || (uiConfig.analog_inputs?.length ?? 0) > 0,
    ao: enabled.ao || (uiConfig.analog_outputs?.length ?? 0) > 0,
    pcnt: enabled.pcnt || (uiConfig.pulse_counters?.length ?? 0) > 0,
    onewire: enabled.onewire || (uiConfig.onewire_sensors?.length ?? 0) > 0,
  }

  const labels: Record<ModuleKey, string> = {
    relays: cfgT.relaysTitle,
    di: cfgT.diTitle,
    rs485: cfgT.rs485Title,
    can: cfgT.canTitle,
    expanders: cfgT.expandersTitle,
    shiftReg: cfgT.shiftRegTitle,
    ai: cfgT.analogInTitle,
    ao: cfgT.analogOutTitle,
    pcnt: cfgT.pcntTitle,
    onewire: cfgT.onewireTitle,
  }

  const itemCount: Record<ModuleKey, number> = {
    relays: uiConfig.relays.channels.length,
    di: uiConfig.digital_inputs.channels.length,
    rs485: uiConfig.rs485_slaves.length,
    can: uiConfig.can_signals.length,
    expanders: uiConfig.i2c_expanders?.length ?? 0,
    shiftReg: uiConfig.shift_registers?.length ?? 0,
    ai: uiConfig.analog_inputs?.length ?? 0,
    ao: uiConfig.analog_outputs?.length ?? 0,
    pcnt: uiConfig.pulse_counters?.length ?? 0,
    onewire: uiConfig.onewire_sensors?.length ?? 0,
  }

  const handleAddModule = (key: ModuleKey) => {
    setEnabled((prev) => ({ ...prev, [key]: true }))
    if (key === "rs485" && !uiConfig.adapters.some((a) => a.type === "rs485")) {
      onPatchConfig({
        adapters: [
          ...uiConfig.adapters,
          {
            id: "rs485_main",
            type: "rs485",
            enabled: true,
            baud: 9600,
            framing: "8N1",
            poll_interval_ms: 1000,
            tx_pin: 17,
            rx_pin: 18,
          },
        ],
      })
    } else if (key === "can" && !uiConfig.adapters.some((a) => a.type === "can")) {
      onPatchConfig({
        adapters: [
          ...uiConfig.adapters,
          {
            id: "can_1",
            name: "CAN 1",
            type: "can",
            driver: "can_twai",
            enabled: true,
            baud: 500000,
            mode: "normal",
            tx_pin: 20,
            rx_pin: 21,
          },
        ],
      })
    }
  }

  const removeModule = (key: ModuleKey) => {
    setEnabled((prev) => ({ ...prev, [key]: false }))
    if (key === "relays") {
      onPatchConfig({ relays: { ...uiConfig.relays, count: 0, channels: [] } })
    } else if (key === "di") {
      onPatchConfig({ digital_inputs: { count: 0, channels: [] } })
    } else if (key === "rs485") {
      onPatchConfig({
        adapters: uiConfig.adapters.filter((a) => a.type !== "rs485"),
        rs485_slaves: [],
      })
    } else if (key === "can") {
      onPatchConfig({
        adapters: uiConfig.adapters.filter((a) => a.type !== "can"),
        can_signals: [],
      })
    } else if (key === "expanders") {
      const removedIds = new Set((uiConfig.i2c_expanders ?? []).map((e) => e.id))
      onPatchConfig({
        i2c_expanders: [],
        relays: {
          ...uiConfig.relays,
          channels: uiConfig.relays.channels.map((ch) =>
            ch.source && removedIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
          ),
        },
        digital_inputs: {
          ...uiConfig.digital_inputs,
          channels: uiConfig.digital_inputs.channels.map((ch) =>
            ch.source && removedIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
          ),
        },
      })
    } else if (key === "shiftReg") {
      const removedIds = new Set((uiConfig.shift_registers ?? []).map((s) => s.id))
      onPatchConfig({
        shift_registers: [],
        relays: {
          ...uiConfig.relays,
          channels: uiConfig.relays.channels.map((ch) =>
            ch.source && removedIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
          ),
        },
      })
    } else if (key === "ai") {
      onPatchConfig({ analog_inputs: [] })
    } else if (key === "ao") {
      onPatchConfig({ analog_outputs: [] })
    } else if (key === "pcnt") {
      onPatchConfig({ pulse_counters: [] })
    } else if (key === "onewire") {
      onPatchConfig({ onewire_sensors: [] })
    }
  }

  const removeBus2 = () => {
    const buses = uiConfig.i2c_buses ?? []
    const bus2Id = buses[1]?.id || "i2c_2"
    const bus1Id = buses[0]?.id || "i2c_1"
    const removedExpIds = new Set(
      (uiConfig.i2c_expanders ?? [])
        .filter((e) => e.i2c_bus_id === bus2Id)
        .map((e) => e.id)
    )
    onPatchConfig({
      i2c_buses: buses.slice(0, 1),
      i2c_expanders: (uiConfig.i2c_expanders ?? []).filter((e) => e.i2c_bus_id !== bus2Id),
      relays: {
        ...uiConfig.relays,
        channels: uiConfig.relays.channels.map((ch) =>
          ch.source && removedExpIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
        ),
      },
      digital_inputs: {
        ...uiConfig.digital_inputs,
        channels: uiConfig.digital_inputs.channels.map((ch) =>
          ch.source && removedExpIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
        ),
      },
      analog_inputs: (uiConfig.analog_inputs ?? []).map((ai) =>
        (ai.expander_id && removedExpIds.has(ai.expander_id)) || ai.i2c_bus_id === bus2Id
          ? { ...ai, expander_id: undefined, i2c_bus_id: bus1Id }
          : ai
      ),
      analog_outputs: (uiConfig.analog_outputs ?? []).map((ao) =>
        (ao.expander_id && removedExpIds.has(ao.expander_id)) || ao.i2c_bus_id === bus2Id
          ? { ...ao, expander_id: undefined, i2c_bus_id: bus1Id }
          : ao
      ),
    })
  }

  const requestRemoveBus2 = () => {
    const buses = uiConfig.i2c_buses ?? []
    const bus2Id = buses[1]?.id || "i2c_2"
    const hasBus2Exp = (uiConfig.i2c_expanders ?? []).some((e) => e.i2c_bus_id === bus2Id)
    if (!hasBus2Exp) {
      removeBus2()
    } else {
      setConfirmRemoveBus2(true)
    }
  }

  const requestRemove = (key: ModuleKey) => {
    if (!isCustom) return
    if (itemCount[key] === 0) {
      removeModule(key)
    } else {
      setConfirmRemove(key)
    }
  }

  const rm = (key: ModuleKey) => (isCustom ? () => requestRemove(key) : undefined)
  const missingKeys = (Object.keys(vis) as ModuleKey[]).filter((k) => !vis[k])
  const anyVisible = (Object.keys(vis) as ModuleKey[]).some((k) => vis[k])

  return (
    <>
      {isCustom && !anyVisible && (
        <div className="rounded-xl border border-dashed bg-muted/20 px-4 py-6 text-center text-xs text-muted-foreground">
          {cfgT.emptyCustomModules}
        </div>
      )}

      {vis.relays && (
        <RelaysConfigSection
          visible
          defaultOpen={enabled.relays}
          relays={uiConfig.relays}
          isCustom={isCustom}
          expanders={(uiConfig.i2c_expanders ?? []).filter(
            (e) => e.chip !== "ads1115" && e.chip !== "gp8403" && e.chip !== "mcp4725"
          )}
          shiftRegisters={uiConfig.shift_registers ?? []}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChange={(relays) => onPatchConfig({ relays })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={rm("relays")}
        />
      )}

      {vis.di && (
        <DigitalInputsConfigSection
          visible
          defaultOpen={enabled.di}
          digitalInputs={uiConfig.digital_inputs}
          relays={uiConfig.relays.channels}
          isCustom={isCustom}
          expanders={(uiConfig.i2c_expanders ?? []).filter(
            (e) => e.chip !== "ads1115" && e.chip !== "gp8403" && e.chip !== "mcp4725"
          )}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChange={(digital_inputs) => onPatchConfig({ digital_inputs })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={rm("di")}
        />
      )}

      {vis.expanders && (
        <ExpandersConfigSection
          visible
          defaultOpen={enabled.expanders}
          isCustom={isCustom}
          i2cBuses={
            uiConfig.i2c_buses?.length
              ? uiConfig.i2c_buses
              : [{ id: "i2c_1", ...(uiConfig.i2c_bus ?? { sda_pin: 42, scl_pin: 41 }) }]
          }
          expanders={uiConfig.i2c_expanders ?? []}
          onChangeBuses={(i2c_buses) =>
            onPatchConfig({
              i2c_buses,
              i2c_bus: i2c_buses[0]
                ? { sda_pin: i2c_buses[0].sda_pin, scl_pin: i2c_buses[0].scl_pin }
                : undefined,
            })
          }
          onChangeExpanders={(i2c_expanders) => {
            const nextIds = new Set(i2c_expanders.map((e) => e.id))
            const removedIds = new Set(
              (uiConfig.i2c_expanders ?? []).map((e) => e.id).filter((id) => !nextIds.has(id))
            )
            if (removedIds.size === 0) {
              onPatchConfig({ i2c_expanders })
              return
            }
            onPatchConfig({
              i2c_expanders,
              relays: {
                ...uiConfig.relays,
                channels: uiConfig.relays.channels.map((ch) =>
                  ch.source && removedIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
                ),
              },
              digital_inputs: {
                ...uiConfig.digital_inputs,
                channels: uiConfig.digital_inputs.channels.map((ch) =>
                  ch.source && removedIds.has(ch.source) ? { ...ch, source: "gpio" } : ch
                ),
              },
              analog_inputs: (uiConfig.analog_inputs ?? []).map((ai) =>
                ai.expander_id && removedIds.has(ai.expander_id)
                  ? { ...ai, driver: "esp_adc", expander_id: undefined, i2c_address: undefined, i2c_bus_id: undefined }
                  : ai
              ),
              analog_outputs: (uiConfig.analog_outputs ?? []).map((ao) =>
                ao.expander_id && removedIds.has(ao.expander_id)
                  ? { ...ao, driver: "ledc_pwm", expander_id: undefined, i2c_address: undefined, i2c_bus_id: undefined }
                  : ao
              ),
            })
          }}
          onRemoveBus2={requestRemoveBus2}
          onRemove={hasI2cAnalog ? undefined : rm("expanders")}
        />
      )}

      {vis.shiftReg && (
        <ShiftRegistersConfigSection
          visible
          defaultOpen={enabled.shiftReg}
          isCustom={isCustom}
          items={uiConfig.shift_registers ?? []}
          onChange={(shift_registers) => onPatchConfig({ shift_registers })}
          onRemove={rm("shiftReg")}
        />
      )}

      {vis.ai && (
        <AnalogInputsConfigSection
          visible
          defaultOpen={enabled.ai}
          isCustom={isCustom}
          expanders={uiConfig.i2c_expanders ?? []}
          items={uiConfig.analog_inputs ?? []}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChange={(analog_inputs) => onPatchConfig({ analog_inputs })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={rm("ai")}
        />
      )}

      {vis.ao && (
        <AnalogOutputsConfigSection
          visible
          defaultOpen={enabled.ao}
          isCustom={isCustom}
          expanders={uiConfig.i2c_expanders ?? []}
          items={uiConfig.analog_outputs ?? []}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChange={(analog_outputs) => onPatchConfig({ analog_outputs })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={rm("ao")}
        />
      )}

      {vis.pcnt && (
        <PulseCountersConfigSection
          visible
          defaultOpen={enabled.pcnt}
          isCustom={isCustom}
          items={uiConfig.pulse_counters ?? []}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChange={(pulse_counters) => onPatchConfig({ pulse_counters })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={rm("pcnt")}
        />
      )}

      {vis.onewire && (
        <OneWireConfigSection
          visible
          defaultOpen={enabled.onewire}
          isCustom={isCustom}
          items={uiConfig.onewire_sensors ?? []}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChange={(onewire_sensors) => onPatchConfig({ onewire_sensors })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={rm("onewire")}
        />
      )}

      <ConfigExtraProtocols
        showRs485={vis.rs485}
        openRs485={enabled.rs485}
        showCan={vis.can}
        openCan={enabled.can}
        isCustom={isCustom}
        uiConfig={uiConfig}
        controllerId={controllerId}
        pointsVersion={pointsVersion}
        onPatchConfig={onPatchConfig}
        onRequestCreatePoint={onRequestCreatePoint}
        onRemoveRs485={rm("rs485")}
        onRemoveCan={rm("can")}
        confirmRemoveTitle={
          confirmRemove !== null
            ? cfgT.removeModuleTitle.replace("{{name}}", labels[confirmRemove])
            : null
        }
        onCloseConfirmRemove={() => setConfirmRemove(null)}
        onConfirmRemove={() => {
          if (confirmRemove) {
            removeModule(confirmRemove)
            setConfirmRemove(null)
          }
        }}
        confirmRemoveBus2={confirmRemoveBus2}
        onCloseConfirmRemoveBus2={() => setConfirmRemoveBus2(false)}
        onConfirmRemoveBus2={() => {
          removeBus2()
          setConfirmRemoveBus2(false)
        }}
      />

      {isCustom && missingKeys.length > 0 && (
        <div className="flex justify-start pt-1">
          <Select value="" onValueChange={(val) => handleAddModule(val as ModuleKey)}>
            <SelectTrigger className="w-auto min-w-44 bg-background">
              <SelectValue placeholder={`+ ${cfgT.addProtocolOrIo}`} />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {missingKeys.map((key) => (
                  <SelectItem key={key} value={key}>
                    {labels[key]}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
      )}
    </>
  )
}
