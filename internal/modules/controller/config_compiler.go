package controller

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RuntimeAdapter matches ESP32 controller_runtime_service.c adapter schema
type RuntimeAdapter struct {
	ID      string         `json:"id"`
	Driver  string         `json:"driver"`
	Enabled bool           `json:"enabled"`
	Config  map[string]any `json:"config,omitempty"`
}

// RuntimePoint matches ESP32 controller_runtime_service.c point schema
type RuntimePoint struct {
	ID               string   `json:"id"`
	AccessMode       string   `json:"access_mode"`
	Channel          *int     `json:"channel,omitempty"`
	ActiveLow        *bool    `json:"active_low,omitempty"`
	Invert           *bool    `json:"invert,omitempty"`
	DebounceMs       *int     `json:"debounce_ms,omitempty"`
	PullMode         *string  `json:"pull_mode,omitempty"`
	FunctionCode     *int     `json:"function_code,omitempty"`
	ReadFunctionCode *int     `json:"read_function_code,omitempty"`
	Address          *int     `json:"address,omitempty"`
	Length           *int     `json:"length,omitempty"`
	DataType         *string  `json:"data_type,omitempty"`
	ByteOrder        *string  `json:"byte_order,omitempty"`
	Scale            *float64 `json:"scale,omitempty"`
	Offset           *float64 `json:"offset,omitempty"`
	RawMin           *float64 `json:"raw_min,omitempty"`
	RawMax           *float64 `json:"raw_max,omitempty"`
	EngMin           *float64 `json:"eng_min,omitempty"`
	EngMax           *float64 `json:"eng_max,omitempty"`
	FrequencyHz      *int     `json:"frequency_hz,omitempty"`
	Edge             *string  `json:"edge,omitempty"`
	MeasureMode      *string  `json:"measure_mode,omitempty"`
	RomAddress       *string  `json:"rom_address,omitempty"`
	FailSafe         *string  `json:"fail_safe,omitempty"`
	LinkMode         *string  `json:"link_mode,omitempty"`
	LinkedRelayID    *string  `json:"linked_relay_id,omitempty"`
	CanID            *string  `json:"can_id,omitempty"`
	StartByte        *int     `json:"start_byte,omitempty"`
	Signed           *bool    `json:"signed,omitempty"`
	Endianness       *string  `json:"endianness,omitempty"`
	Init             any      `json:"init,omitempty"`
}

// RuntimeNode matches ESP32 controller_runtime_service.c node schema
type RuntimeNode struct {
	ID        string         `json:"id"`
	AdapterID string         `json:"adapter_id"`
	Driver    string         `json:"driver,omitempty"`
	SlaveID   *int           `json:"slave_id,omitempty"`
	CanID     *string        `json:"can_id,omitempty"`
	Enabled   bool           `json:"enabled"`
	Points    []RuntimePoint `json:"points"`
}

// RuntimeConfigPayload is the root payload delivered to ESP32
type RuntimeConfigPayload struct {
	Simulator bool             `json:"simulator"`
	TestMode  bool             `json:"test_mode"`
	Adapters  []RuntimeAdapter `json:"adapters"`
	Nodes     []RuntimeNode    `json:"nodes"`
}

type uiConfigInput struct {
	SchemaVersion string `json:"schema_version"`
	BoardProfile  string `json:"board_profile"`
	IsCustom      bool   `json:"is_custom"`
	TestMode      bool   `json:"test_mode"`
	I2CBus *struct {
		SdaPin int `json:"sda_pin"`
		SclPin int `json:"scl_pin"`
	} `json:"i2c_bus"`
	I2CBuses []struct {
		ID     string `json:"id"`
		SdaPin int    `json:"sda_pin"`
		SclPin int    `json:"scl_pin"`
	} `json:"i2c_buses"`
	I2CExpanders []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Chip     string `json:"chip"`
		Address  int    `json:"address"`
		I2CBusID string `json:"i2c_bus_id"`
	} `json:"i2c_expanders"`
	Adapters      []struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Type           string `json:"type"`
		Driver         string `json:"driver"`
		Enabled        *bool  `json:"enabled"`
		Baud           *int   `json:"baud"`
		PollIntervalMs *int   `json:"poll_interval_ms"`
		UartPort       *int   `json:"uart_port"`
		TxPin          *int   `json:"tx_pin"`
		RxPin          *int   `json:"rx_pin"`
		DeRePin        *int   `json:"de_re_pin"`
		CsPin          *int   `json:"cs_pin"`
		SckPin         *int   `json:"sck_pin"`
		MosiPin        *int   `json:"mosi_pin"`
		MisoPin        *int   `json:"miso_pin"`
		IntPin         *int   `json:"int_pin"`
		CrystalMHz     *int   `json:"crystal_mhz"`
		Framing        string `json:"framing"`
		Mode           string `json:"mode"`
	} `json:"adapters"`
	Relays struct {
		Driver     string `json:"driver"`
		SdaPin     *int   `json:"sda_pin"`
		SclPin     *int   `json:"scl_pin"`
		I2CAddress *int   `json:"i2c_address"`
		Count      int    `json:"count"`
		Channels   []struct {
			Index     int    `json:"index"`
			Source    string `json:"source"`
			PointID   string `json:"point_id"`
			PointCode string `json:"point_code"`
			Failsafe  string `json:"failsafe"`
			Pin       *int   `json:"pin"`
			ActiveLow bool   `json:"active_low"`
		} `json:"channels"`
	} `json:"relays"`
	DigitalInputs struct {
		Count    int `json:"count"`
		Channels []struct {
			Index            int    `json:"index"`
			Source           string `json:"source"`
			PointID          string `json:"point_id"`
			PointCode        string `json:"point_code"`
			Pin              int    `json:"pin"`
			Invert           bool   `json:"invert"`
			DebounceMs       *int   `json:"debounce_ms"`
			PullMode         string `json:"pull_mode"`
			LinkMode         string `json:"link_mode"`
			LinkedRelayIndex *int   `json:"linked_relay_index"`
		} `json:"channels"`
	} `json:"digital_inputs"`
	AnalogInputs []struct {
		ID             string   `json:"id"`
		Name           string   `json:"name"`
		Driver         string   `json:"driver"`
		ExpanderID     string   `json:"expander_id"`
		Pin            int      `json:"pin"`
		I2CAddress     *int     `json:"i2c_address"`
		I2CBusID       string   `json:"i2c_bus_id"`
		RawMin         *float64 `json:"raw_min"`
		RawMax         *float64 `json:"raw_max"`
		EngMin         *float64 `json:"eng_min"`
		EngMax         *float64 `json:"eng_max"`
		PollIntervalMs *int     `json:"poll_interval_ms"`
		PointID        string   `json:"point_id"`
		PointCode      string   `json:"point_code"`
	} `json:"analog_inputs"`
	AnalogOutputs []struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Driver      string   `json:"driver"`
		ExpanderID  string   `json:"expander_id"`
		Pin         int      `json:"pin"`
		I2CAddress  *int     `json:"i2c_address"`
		I2CBusID    string   `json:"i2c_bus_id"`
		FrequencyHz *int     `json:"frequency_hz"`
		MinValue    *float64 `json:"min_value"`
		MaxValue    *float64 `json:"max_value"`
		PointID     string   `json:"point_id"`
		PointCode   string   `json:"point_code"`
	} `json:"analog_outputs"`
	ShiftRegisters []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		DataPin   int    `json:"data_pin"`
		ClockPin  int    `json:"clock_pin"`
		LatchPin  int    `json:"latch_pin"`
		ChipCount int    `json:"chip_count"`
	} `json:"shift_registers"`
	PulseCounters []struct {
		ID             string   `json:"id"`
		Name           string   `json:"name"`
		Pin            int      `json:"pin"`
		Mode           string   `json:"mode"`
		Edge           string   `json:"edge"`
		Scale          *float64 `json:"scale"`
		PollIntervalMs *int     `json:"poll_interval_ms"`
		PointID        string   `json:"point_id"`
		PointCode      string   `json:"point_code"`
	} `json:"pulse_counters"`
	OneWireSensors []struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Pin            int    `json:"pin"`
		Address        string `json:"address"`
		PollIntervalMs *int   `json:"poll_interval_ms"`
		PointID        string   `json:"point_id"`
		PointCode      string   `json:"point_code"`
	} `json:"onewire_sensors"`
	RS485Slaves []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		SlaveID   int    `json:"slave_id"`
		Registers []struct {
			ID               string   `json:"id"`
			Address          int      `json:"address"`
			FunctionCode     int      `json:"function_code"`
			ReadFunctionCode *int     `json:"read_function_code"`
			DataType         string   `json:"data_type"`
			ByteOrder        string   `json:"byte_order"`
			Scale            *float64 `json:"scale"`
			Offset           *float64 `json:"offset"`
			PointID          string   `json:"point_id"`
			PointCode        string   `json:"point_code"`
		} `json:"registers"`
	} `json:"rs485_slaves"`
	CANSignals []struct {
		ID         string   `json:"id"`
		AdapterID  string   `json:"adapter_id"`
		Name       string   `json:"name"`
		CanID      string   `json:"can_id"`
		Direction  string   `json:"direction"`
		ByteOffset int      `json:"byte_offset"`
		ByteLength int      `json:"byte_length"`
		Scale      *float64 `json:"scale"`
		Offset     *float64 `json:"offset"`
		Signed     bool     `json:"signed"`
		Endianness string   `json:"endianness"`
		PointID    string   `json:"point_id"`
		PointCode  string   `json:"point_code"`
	} `json:"can_signals"`
}

// CompileRuntimeConfig compiles UI config JSON into minimal ESP32 runtime JSON
func CompileRuntimeConfig(boardProfile, configJSON string) (string, error) {
	trimmed := strings.TrimSpace(configJSON)
	if trimmed == "" {
		return "", fmt.Errorf("empty config json")
	}

	// If already in runtime format with adapters and nodes, pass through
	var checkRaw map[string]any
	if err := json.Unmarshal([]byte(trimmed), &checkRaw); err == nil {
		if _, hasAdapters := checkRaw["adapters"]; hasAdapters {
			if nodes, hasNodes := checkRaw["nodes"].([]any); hasNodes && len(nodes) > 0 {
				if n0, ok := nodes[0].(map[string]any); ok && n0["points"] != nil {
					return trimmed, nil
				}
			}
		}
	}

	var ui uiConfigInput
	if err := json.Unmarshal([]byte(trimmed), &ui); err != nil {
		return "", fmt.Errorf("unmarshal ui config: %w", err)
	}

	if ui.BoardProfile != "" {
		boardProfile = ui.BoardProfile
	}

	out := RuntimeConfigPayload{
		Simulator: false,
		TestMode:  ui.TestMode,
		Adapters:  make([]RuntimeAdapter, 0),
		Nodes:     make([]RuntimeNode, 0),
	}

	adapterMap := make(map[string]bool)

	// 0. I2C Expanders & Shift Registers
	compileExpanders(&ui, &out, adapterMap)
	compileShiftRegisters(&ui, &out, adapterMap)

	// 1. Relays
	if err := compileRelays(&ui, boardProfile, &out, adapterMap); err != nil {
		return "", err
	}

	// 2. Digital Inputs
	if err := compileDigitalInputs(&ui, boardProfile, &out, adapterMap); err != nil {
		return "", err
	}

	// 3. Analog Inputs & Outputs
	if err := compileAnalogInputs(&ui, &out, adapterMap); err != nil {
		return "", err
	}
	if err := compileAnalogOutputs(&ui, &out, adapterMap); err != nil {
		return "", err
	}

	// 4. Pulse Counters & 1-Wire
	compilePulseCounters(&ui, &out, adapterMap)
	compileOneWireSensors(&ui, &out, adapterMap)

	// 4. RS485 Slaves
	if err := compileRS485(&ui, boardProfile, &out, adapterMap); err != nil {
		return "", err
	}

	// 5. CAN Signals
	if err := compileCAN(&ui, boardProfile, &out, adapterMap); err != nil {
		return "", err
	}

	if err := validateCompiledConfig(&out); err != nil {
		return "", err
	}

	compiledBytes, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("marshal runtime config: %w", err)
	}

	return string(compiledBytes), nil
}

func getI2CPins(ui *uiConfigInput) (int, int) {
	sda, scl := 42, 41
	if ui.I2CBus != nil {
		if ui.I2CBus.SdaPin > 0 {
			sda = ui.I2CBus.SdaPin
		}
		if ui.I2CBus.SclPin > 0 {
			scl = ui.I2CBus.SclPin
		}
	} else {
		if ui.Relays.SdaPin != nil && *ui.Relays.SdaPin > 0 {
			sda = *ui.Relays.SdaPin
		}
		if ui.Relays.SclPin != nil && *ui.Relays.SclPin > 0 {
			scl = *ui.Relays.SclPin
		}
	}
	return sda, scl
}

func ensureAdapter(out *RuntimeConfigPayload, adapterMap map[string]bool, adapter RuntimeAdapter) {
	if !adapterMap[adapter.ID] {
		out.Adapters = append(out.Adapters, adapter)
		adapterMap[adapter.ID] = true
	}
}

func getI2CPinsForBus(ui *uiConfigInput, busID string) (int, int) {
	if busID != "" {
		for _, b := range ui.I2CBuses {
			if b.ID == busID {
				sda, scl := 42, 41
				if b.SdaPin > 0 {
					sda = b.SdaPin
				}
				if b.SclPin > 0 {
					scl = b.SclPin
				}
				return sda, scl
			}
		}
	}
	if len(ui.I2CBuses) > 0 {
		sda, scl := 42, 41
		if ui.I2CBuses[0].SdaPin > 0 {
			sda = ui.I2CBuses[0].SdaPin
		}
		if ui.I2CBuses[0].SclPin > 0 {
			scl = ui.I2CBuses[0].SclPin
		}
		return sda, scl
	}
	return getI2CPins(ui)
}

