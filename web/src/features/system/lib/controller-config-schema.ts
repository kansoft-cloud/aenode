import type { BoardProfileTemplate } from "../types"

export interface I2CBusConfig {
  id?: string
  sda_pin: number
  scl_pin: number
}

export interface I2CExpanderConfig {
  id: string
  name: string
  chip:
    | "tca9554"
    | "pcf8574"
    | "pcf8575"
    | "mcp23017"
    | "ads1115"
    | "gp8403"
    | "mcp4725"
    | string
  address: number
  i2c_bus_id?: string
}

export interface AdapterConfig {
  id: string
  name?: string
  type: "rs485" | "can" | string
  driver?: "can_twai" | "can_mcp2515" | string
  enabled?: boolean
  baud?: number
  poll_interval_ms?: number
  uart_port?: number
  tx_pin?: number
  rx_pin?: number
  de_re_pin?: number
  cs_pin?: number
  sck_pin?: number
  mosi_pin?: number
  miso_pin?: number
  int_pin?: number
  crystal_mhz?: number
  framing?: "8N1" | "8E1" | "8O1" | "8N2" | string
  mode?: "normal" | "listen_only" | string
}

export interface ChannelPointBinding {
  point_id?: string
  point_code?: string
  point_name?: string
  auto_create_point?: boolean
}

export interface RelayChannelConfig extends ChannelPointBinding {
  index: number
  source?: string
  failsafe?: "off" | "on" | "keep" | string
  pin?: number
  active_low?: boolean
}

export interface DigitalInputChannelConfig extends ChannelPointBinding {
  index: number
  source?: string
  pin: number
  pull_mode?: "pullup" | "pulldown" | "floating" | string
  invert?: boolean
  debounce_ms?: number
  link_mode?: "none" | "follow" | "toggle" | string
  linked_relay_index?: number
}

export interface AnalogInputConfig extends ChannelPointBinding {
  id: string
  name: string
  driver: "esp_adc" | "ads1115" | string
  expander_id?: string
  pin: number
  i2c_address?: number
  i2c_bus_id?: string
  raw_min?: number
  raw_max?: number
  eng_min?: number
  eng_max?: number
  poll_interval_ms?: number
}

export interface AnalogOutputConfig extends ChannelPointBinding {
  id: string
  name: string
  driver: "ledc_pwm" | "mcp4725" | "gp8403" | string
  expander_id?: string
  pin: number
  i2c_address?: number
  i2c_bus_id?: string
  frequency_hz?: number
  min_value?: number
  max_value?: number
}

export interface ShiftRegisterConfig {
  id: string
  name: string
  data_pin: number
  clock_pin: number
  latch_pin: number
  chip_count: number
}

export interface PulseCounterConfig extends ChannelPointBinding {
  id: string
  name: string
  pin: number
  mode: "count" | "frequency" | string
  edge: "rising" | "falling" | "both" | string
  scale?: number
  poll_interval_ms?: number
}

export interface OneWireSensorConfig extends ChannelPointBinding {
  id: string
  name: string
  pin: number
  address?: string
  poll_interval_ms?: number
}

export interface RS485RegisterConfig extends ChannelPointBinding {
  id: string
  address: number
  function_code: number
  read_function_code?: number
  data_type: string
  byte_order?: "ABCD" | "CDAB" | "BADC" | "DCBA" | string
  scale?: number
  offset?: number
}

export interface RS485SlaveConfig {
  id: string
  name: string
  slave_id: number
  registers: RS485RegisterConfig[]
}

export interface CANSignalConfig extends ChannelPointBinding {
  id: string
  adapter_id?: string
  name: string
  can_id: string
  direction: "rx" | "tx" | string
  byte_offset: number
  byte_length: number
  scale?: number
  offset?: number
  signed?: boolean
  endianness?: "le" | "be" | string
}

export interface ControllerUIConfig {
  schema_version: string
  board_profile: string
  is_custom: boolean
  test_mode: boolean
  i2c_bus?: I2CBusConfig
  i2c_buses?: I2CBusConfig[]
  i2c_expanders?: I2CExpanderConfig[]
  adapters: AdapterConfig[]
  relays: {
    driver?: "tca9554" | "gpio" | string
    sda_pin?: number
    scl_pin?: number
    i2c_address?: number
    count: number
    channels: RelayChannelConfig[]
  }
  digital_inputs: {
    count: number
    channels: DigitalInputChannelConfig[]
  }
  analog_inputs?: AnalogInputConfig[]
  analog_outputs?: AnalogOutputConfig[]
  shift_registers?: ShiftRegisterConfig[]
  pulse_counters?: PulseCounterConfig[]
  onewire_sensors?: OneWireSensorConfig[]
  rs485_slaves: RS485SlaveConfig[]
  can_signals: CANSignalConfig[]
}

export function createEmptyUIConfig(boardProfile = "custom"): ControllerUIConfig {
  return {
    schema_version: "3.0",
    board_profile: boardProfile,
    is_custom: boardProfile === "custom",
    test_mode: false,
    i2c_bus: { sda_pin: 42, scl_pin: 41 },
    i2c_buses: [{ id: "i2c_1", sda_pin: 42, scl_pin: 41 }],
    i2c_expanders: [],
    shift_registers: [],
    adapters: [],
    relays: { count: 0, channels: [] },
    digital_inputs: { count: 0, channels: [] },
    analog_inputs: [],
    analog_outputs: [],
    pulse_counters: [],
    onewire_sensors: [],
    rs485_slaves: [],
    can_signals: [],
  }
}

function numPin(v: unknown, fallback: number): number {
  return typeof v === "number" && Number.isFinite(v) ? v : fallback
}

export function parseControllerUIConfig(
  rawJson: string | undefined,
  boardProfile: string
): ControllerUIConfig {
  const fallback = createEmptyUIConfig(boardProfile || "custom")
  if (!rawJson || !rawJson.trim()) return fallback

  try {
    const raw = JSON.parse(rawJson) as Partial<ControllerUIConfig>
    if (!raw || typeof raw !== "object") return fallback

    const profile = (typeof raw.board_profile === "string" && raw.board_profile) || boardProfile || "custom"
    const relaysRaw = raw.relays ?? { driver: "gpio", count: 0, channels: [] }
    const diRaw = raw.digital_inputs ?? { count: 0, channels: [] }
    const relayChannels = Array.isArray(relaysRaw.channels) ? relaysRaw.channels : []
    const diChannels = Array.isArray(diRaw.channels) ? diRaw.channels : []

    return {
      schema_version: typeof raw.schema_version === "string" ? raw.schema_version : "3.0",
      board_profile: profile,
      is_custom: typeof raw.is_custom === "boolean" ? raw.is_custom : profile === "custom",
      test_mode: Boolean(raw.test_mode),
      i2c_bus: raw.i2c_bus && typeof raw.i2c_bus === "object"
        ? { sda_pin: numPin(raw.i2c_bus.sda_pin, 42), scl_pin: numPin(raw.i2c_bus.scl_pin, 41) }
        : { sda_pin: 42, scl_pin: 41 },
      i2c_buses: Array.isArray(raw.i2c_buses) && raw.i2c_buses.length > 0
        ? raw.i2c_buses.slice(0, 2).map((b, i) => ({
            id: typeof b.id === "string" && b.id ? b.id : `i2c_${i + 1}`,
            sda_pin: numPin(b.sda_pin, i === 0 ? 42 : 8),
            scl_pin: numPin(b.scl_pin, i === 0 ? 41 : 9),
          }))
        : [
            raw.i2c_bus && typeof raw.i2c_bus === "object"
              ? { id: "i2c_1", sda_pin: numPin(raw.i2c_bus.sda_pin, 42), scl_pin: numPin(raw.i2c_bus.scl_pin, 41) }
              : { id: "i2c_1", sda_pin: 42, scl_pin: 41 },
          ],
      i2c_expanders: Array.isArray(raw.i2c_expanders) ? raw.i2c_expanders : [],
      adapters: Array.isArray(raw.adapters) ? raw.adapters : [],
      relays: {
        driver: typeof relaysRaw.driver === "string" && relaysRaw.driver ? relaysRaw.driver : undefined,
        sda_pin: typeof relaysRaw.sda_pin === "number" ? relaysRaw.sda_pin : undefined,
        scl_pin: typeof relaysRaw.scl_pin === "number" ? relaysRaw.scl_pin : undefined,
        i2c_address: typeof relaysRaw.i2c_address === "number" ? relaysRaw.i2c_address : undefined,
        count: relayChannels.length,
        channels: relayChannels.map((ch, i) => ({
          ...ch,
          index: typeof ch.index === "number" ? ch.index : i,
          source: ch.source || "gpio",
          failsafe: ch.failsafe || "keep",
          active_low: Boolean(ch.active_low),
        })),
      },
      digital_inputs: {
        count: diChannels.length,
        channels: diChannels.map((ch, i) => ({
          ...ch,
          index: typeof ch.index === "number" ? ch.index : i,
          source: ch.source || "gpio",
          pin: typeof ch.pin === "number" ? ch.pin : 4 + i,
          pull_mode: ch.pull_mode || "pullup",
          invert: Boolean(ch.invert),
          debounce_ms: typeof ch.debounce_ms === "number" ? ch.debounce_ms : 50,
        })),
      },
      analog_inputs: Array.isArray(raw.analog_inputs) ? raw.analog_inputs : [],
      analog_outputs: Array.isArray(raw.analog_outputs) ? raw.analog_outputs : [],
      shift_registers: Array.isArray(raw.shift_registers) ? raw.shift_registers : [],
      pulse_counters: Array.isArray(raw.pulse_counters) ? raw.pulse_counters : [],
      onewire_sensors: Array.isArray(raw.onewire_sensors) ? raw.onewire_sensors : [],
      rs485_slaves: Array.isArray(raw.rs485_slaves)
        ? raw.rs485_slaves.map((s, si) => ({
            id: s.id || `slave_${si + 1}`,
            name: s.name || `Slave ${si + 1}`,
            slave_id: typeof s.slave_id === "number" ? s.slave_id : si + 1,
            registers: Array.isArray(s.registers) ? s.registers : [],
          }))
        : [],
      can_signals: Array.isArray(raw.can_signals) ? raw.can_signals : [],
    }
  } catch {
    return fallback
  }
}

export function serializeControllerUIConfig(cfg: ControllerUIConfig, pretty = false): string {
  const normalized: ControllerUIConfig = {
    ...cfg,
    relays: {
      ...cfg.relays,
      count: cfg.relays.channels.length,
    },
    digital_inputs: {
      ...cfg.digital_inputs,
      count: cfg.digital_inputs.channels.length,
    },
  }
  return pretty ? JSON.stringify(normalized, null, 2) : JSON.stringify(normalized)
}

export function findBoardProfile(
  profiles: BoardProfileTemplate[],
  profileId: string
): BoardProfileTemplate | undefined {
  if (!profileId) return undefined
  return profiles.find((p) => p.id === profileId || p.aliases?.includes(profileId))
}

export function applyBoardProfileTemplate(
  tpl: BoardProfileTemplate,
  currentTestMode: boolean
): ControllerUIConfig {
  const cloned = parseControllerUIConfig(JSON.stringify(tpl.default_config ?? {}), tpl.id)
  return {
    ...cloned,
    board_profile: tpl.id,
    is_custom: Boolean(tpl.is_custom),
    test_mode: currentTestMode,
  }
}
