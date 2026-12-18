import type { PointRequestTarget } from "../components/config-io-sections"
import { createIOPoint } from "../system-api"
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

export async function resolveAutoCreatedPoints(
  controllerId: string,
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
): Promise<{ config: ControllerUIConfig; created: IOPointItem[] }> {
  const created: IOPointItem[] = []
  const ensureBinding = async <T extends ChannelPointBinding>(
    item: T,
    role: string,
    data_type: string,
    access_mode: string,
    fallbackName?: string
  ): Promise<T> => {
    if (!item.auto_create_point || item.point_id) {
      return item
    }
    const name = item.point_name?.trim() || fallbackName?.trim()
    if (!name) {
      return item
    }
    const pt = await createIOPoint(controllerId, {
      code: "",
      name,
      role,
      data_type,
      access_mode,
    })
    created.push(pt)
    return {
      ...item,
      point_id: pt.id,
      point_code: pt.code,
      point_name: pt.name,
      auto_create_point: false,
    }
  }

  const nextRelays = await Promise.all(
    cfg.relays.channels.map((ch, i) =>
      ensureBinding(ch, "switch_control", "boolean", "read_write", `${defaults.relayPrefix} ${i + 1}`)
    )
  )
  const nextDIs = await Promise.all(
    cfg.digital_inputs.channels.map((ch, i) =>
      ensureBinding(ch, "status", "boolean", "read", `${defaults.diPrefix} ${i + 1}`)
    )
  )
  const nextSlaves = await Promise.all(
    cfg.rs485_slaves.map(async (s) => ({
      ...s,
      registers: await Promise.all(
        s.registers.map((r) => {
          const isWrite = r.function_code === 5 || r.function_code === 6 || r.function_code === 16
          const dt = r.data_type === "bool" ? "boolean" : r.data_type.includes("float") ? "float" : "integer"
          const role = dt === "boolean" ? (isWrite ? "switch_control" : "status") : "sensor"
          return ensureBinding(r, role, dt, isWrite ? "read_write" : "read", `${s.name} ${r.address}`)
        })
      ),
    }))
  )
  const nextSignals = await Promise.all(
    cfg.can_signals.map((sig, i) =>
      ensureBinding(
        sig,
        sig.direction === "tx" ? "level_control" : "sensor",
        "float",
        sig.direction === "tx" ? "read_write" : "read",
        sig.name?.trim() || `${defaults.canSignalPrefix} ${i + 1}`
      )
    )
  )
  const nextAI = await Promise.all(
    (cfg.analog_inputs ?? []).map((ai, i) =>
      ensureBinding(
        ai,
        "sensor",
        "float",
        "read",
        ai.name?.trim() || `${defaults.analogInPrefix || "AI"} ${i + 1}`
      )
    )
  )
  const nextAO = await Promise.all(
    (cfg.analog_outputs ?? []).map((ao, i) =>
      ensureBinding(
        ao,
        "level_control",
        "float",
        "read_write",
        ao.name?.trim() || `${defaults.analogOutPrefix || "AO"} ${i + 1}`
      )
    )
  )
  const nextPcnt = await Promise.all(
    (cfg.pulse_counters ?? []).map((pc, i) =>
      ensureBinding(
        pc,
        "sensor",
        "float",
        "read",
        pc.name?.trim() || `${defaults.pcntPrefix || "PCNT"} ${i + 1}`
      )
    )
  )
  const nextOw = await Promise.all(
    (cfg.onewire_sensors ?? []).map((ow, i) =>
      ensureBinding(
        ow,
        "sensor",
        "float",
        "read",
        ow.name?.trim() || `${defaults.onewirePrefix || "DS18B20"} ${i + 1}`
      )
    )
  )

  return {
    created,
    config: {
      ...cfg,
      relays: { ...cfg.relays, count: nextRelays.length, channels: nextRelays },
      digital_inputs: { count: nextDIs.length, channels: nextDIs },
      analog_inputs: nextAI,
      analog_outputs: nextAO,
      pulse_counters: nextPcnt,
      onewire_sensors: nextOw,
      rs485_slaves: nextSlaves,
      can_signals: nextSignals,
    },
  }
}
