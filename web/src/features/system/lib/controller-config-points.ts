import type { PointRequestTarget } from "../components/config-io-sections"
import type { IOPointItem } from "../types"
import type { ChannelPointBinding, ControllerUIConfig } from "./controller-config-schema"

export function bindPointToUIConfig(
  prev: ControllerUIConfig,
  target: PointRequestTarget,
  pt: IOPointItem
): ControllerUIConfig {
  const binding: ChannelPointBinding = {
    point_id: pt.id,
    point_code: pt.code,
    point_name: pt.name,
    auto_create_point: false,
  }
  if (target.kind === "relay") {
    return {
      ...prev,
      relays: {
        ...prev.relays,
        channels: prev.relays.channels.map((ch, i) =>
          i === target.index ? { ...ch, ...binding } : ch
        ),
      },
    }
  }
  if (target.kind === "di") {
    return {
      ...prev,
      digital_inputs: {
        ...prev.digital_inputs,
        channels: prev.digital_inputs.channels.map((ch, i) =>
          i === target.index ? { ...ch, ...binding } : ch
        ),
      },
    }
  }
  if (target.kind === "rs485") {
    return {
      ...prev,
      rs485_slaves: prev.rs485_slaves.map((s, si) =>
        si === target.slaveIndex
          ? {
              ...s,
              registers: s.registers.map((r, ri) =>
                ri === target.regIndex ? { ...r, ...binding } : r
              ),
            }
          : s
      ),
    }
  }
  if (target.kind === "ai") {
    return {
      ...prev,
      analog_inputs: (prev.analog_inputs ?? []).map((item, i) =>
        i === target.index ? { ...item, ...binding } : item
      ),
    }
  }
  if (target.kind === "ao") {
    return {
      ...prev,
      analog_outputs: (prev.analog_outputs ?? []).map((item, i) =>
        i === target.index ? { ...item, ...binding } : item
      ),
    }
  }
  if (target.kind === "pcnt") {
    return {
      ...prev,
      pulse_counters: (prev.pulse_counters ?? []).map((item, i) =>
        i === target.index ? { ...item, ...binding } : item
      ),
    }
  }
  if (target.kind === "onewire") {
    return {
      ...prev,
      onewire_sensors: (prev.onewire_sensors ?? []).map((item, i) =>
        i === target.index ? { ...item, ...binding } : item
      ),
    }
  }
  return {
    ...prev,
    can_signals: prev.can_signals.map((sig, i) =>
      i === target.index ? { ...sig, ...binding } : sig
    ),
  }
}

export function prepareAutoCreatedPoints(
  cfg: ControllerUIConfig,
  defaults: {
    relayPrefix: string
    diPrefix: string
    canSignalPrefix: string
    analogInPrefix?: string
    analogOutPrefix?: string
    pcntPrefix?: string
    onewirePrefix?: string
  }
): ControllerUIConfig {
  const ensureName = <T extends ChannelPointBinding>(item: T, fallbackName?: string): T => {
    if (!item.auto_create_point || item.point_id) {
      return item
    }
    if (item.point_name?.trim()) {
      return item
    }
    const name = fallbackName?.trim()
    if (!name) {
      return item
    }
    return { ...item, point_name: name }
  }

  const nextRelays = cfg.relays.channels.map((ch, i) =>
    ensureName(ch, `${defaults.relayPrefix} ${i + 1}`)
  )
  const nextDIs = cfg.digital_inputs.channels.map((ch, i) =>
    ensureName(ch, `${defaults.diPrefix} ${i + 1}`)
  )
  const nextSlaves = cfg.rs485_slaves.map((s) => ({
    ...s,
    registers: s.registers.map((r) => ensureName(r, `${s.name} ${r.address}`)),
  }))
  const nextSignals = cfg.can_signals.map((sig, i) =>
    ensureName(sig, sig.name?.trim() || `${defaults.canSignalPrefix} ${i + 1}`)
  )
  const nextAI = (cfg.analog_inputs ?? []).map((ai, i) =>
    ensureName(ai, ai.name?.trim() || `${defaults.analogInPrefix || "AI"} ${i + 1}`)
  )
  const nextAO = (cfg.analog_outputs ?? []).map((ao, i) =>
    ensureName(ao, ao.name?.trim() || `${defaults.analogOutPrefix || "AO"} ${i + 1}`)
  )
  const nextPcnt = (cfg.pulse_counters ?? []).map((pc, i) =>
    ensureName(pc, pc.name?.trim() || `${defaults.pcntPrefix || "PCNT"} ${i + 1}`)
  )
  const nextOw = (cfg.onewire_sensors ?? []).map((ow, i) =>
    ensureName(ow, ow.name?.trim() || `${defaults.onewirePrefix || "DS18B20"} ${i + 1}`)
  )

  return {
    ...cfg,
    relays: { ...cfg.relays, count: nextRelays.length, channels: nextRelays },
    digital_inputs: { count: nextDIs.length, channels: nextDIs },
    analog_inputs: nextAI,
    analog_outputs: nextAO,
    pulse_counters: nextPcnt,
    onewire_sensors: nextOw,
    rs485_slaves: nextSlaves,
    can_signals: nextSignals,
  }
}
