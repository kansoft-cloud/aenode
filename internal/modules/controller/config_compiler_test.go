package controller_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
)

func TestCompileRuntimeConfig_GPIORelayPin(t *testing.T) {
	cfgJSON := `{
		"schema_version": "2.0",
		"board_profile": "esp32s3_relay_1ch",
		"relays": {
			"driver": "gpio",
			"count": 1,
			"channels": [{"index": 0, "pin": 21, "point_code": "IO-001", "failsafe": "off"}]
		}
	}`
	compiled, err := controller.CompileRuntimeConfig("esp32s3_relay_1ch", cfgJSON)
	if err != nil {
		t.Fatalf("compile runtime config: %v", err)
	}
	var payload controller.RuntimeConfigPayload
	if err := json.Unmarshal([]byte(compiled), &payload); err != nil {
		t.Fatalf("unmarshal compiled runtime: %v", err)
	}
	if len(payload.Nodes) != 1 || len(payload.Nodes[0].Points) != 1 || payload.Nodes[0].Points[0].Channel == nil {
		t.Fatalf("unexpected compiled nodes: %+v", payload.Nodes)
	}
	if *payload.Nodes[0].Points[0].Channel != 21 {
		t.Fatalf("expected GPIO pin 21 as channel, got %d", *payload.Nodes[0].Points[0].Channel)
	}
}

func TestCompileRuntimeConfig_Batch1Fields(t *testing.T) {
	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"is_custom": true,
		"adapters": [
			{"id": "rs485_main", "type": "rs485", "enabled": true, "uart_port": 2, "baud": 19200, "framing": "8E1", "poll_interval_ms": 500, "tx_pin": 15, "rx_pin": 16, "de_re_pin": 17},
			{"id": "can_primary", "type": "can", "enabled": true, "baud": 250000, "mode": "listen_only", "tx_pin": 20, "rx_pin": 21}
		],
		"relays": {
			"driver": "tca9554",
			"sda_pin": 8,
			"scl_pin": 9,
			"i2c_address": 33,
			"channels": [
				{"index": 0, "point_code": "R1", "active_low": true}
			]
		},
		"digital_inputs": {
			"channels": [
				{"index": 0, "point_code": "DI1", "pin": 4, "invert": true, "debounce_ms": 20, "pull_mode": "pulldown"}
			]
		},
		"rs485_slaves": [
			{
				"id": "s1",
				"name": "Meter",
				"slave_id": 2,
				"registers": [
					{"id": "r1", "address": 10, "function_code": 6, "data_type": "float32", "byte_order": "CDAB", "scale": 0.1, "offset": -5, "point_code": "VOLT"}
				]
			}
		],
		"can_signals": [
			{"id": "c1", "name": "Temp", "can_id": "0x200", "direction": "rx", "byte_offset": 2, "byte_length": 2, "scale": 0.01, "offset": -40, "signed": true, "endianness": "be", "point_code": "CAN_T"}
		]
	}`

	compiled, err := controller.CompileRuntimeConfig("custom", cfgJSON)
	if err != nil {
		t.Fatalf("compile runtime config: %v", err)
	}
	var payload controller.RuntimeConfigPayload
	if err := json.Unmarshal([]byte(compiled), &payload); err != nil {
		t.Fatalf("unmarshal compiled runtime: %v", err)
	}

	// Verify adapters
	var hasI2C, hasRS485, hasCAN bool
	for _, a := range payload.Adapters {
		switch a.Driver {
		case "tca9554":
			hasI2C = true
			if a.Config["sda_pin"] != float64(8) || a.Config["scl_pin"] != float64(9) || a.Config["i2c_address"] != float64(33) {
				t.Fatalf("unexpected tca9554 config: %+v", a.Config)
			}
		case "modbus_rtu":
			hasRS485 = true
			if a.Config["de_re_pin"] != float64(17) || a.Config["framing"] != "8E1" || a.Config["uart_port"] != float64(2) {
				t.Fatalf("unexpected modbus_rtu config: %+v", a.Config)
			}
		case "can_twai":
			hasCAN = true
			if a.Config["mode"] != "listen_only" {
				t.Fatalf("unexpected can_twai config: %+v", a.Config)
			}
		}
	}
	if !hasI2C || !hasRS485 || !hasCAN {
		t.Fatalf("missing expected adapters: i2c=%v rs485=%v can=%v", hasI2C, hasRS485, hasCAN)
	}

	// Verify points
	byNode := make(map[string]controller.RuntimePoint)
	for _, n := range payload.Nodes {
		for _, p := range n.Points {
			byNode[p.ID] = p
		}
	}

	r1 := byNode["R1"]
	if r1.FailSafe == nil || *r1.FailSafe != "keep" || r1.ActiveLow == nil || !*r1.ActiveLow {
		t.Fatalf("unexpected R1: %+v", r1)
	}
	di1 := byNode["DI1"]
	if di1.Invert == nil || !*di1.Invert || di1.DebounceMs == nil || *di1.DebounceMs != 20 || di1.PullMode == nil || *di1.PullMode != "pulldown" {
		t.Fatalf("unexpected DI1: %+v", di1)
	}
	volt := byNode["VOLT"]
	if volt.ReadFunctionCode == nil || *volt.ReadFunctionCode != 3 || volt.Length == nil || *volt.Length != 2 || volt.ByteOrder == nil || *volt.ByteOrder != "CDAB" || volt.Scale == nil || *volt.Scale != 0.1 {
		t.Fatalf("unexpected VOLT: %+v", volt)
	}
	canT := byNode["CAN_T"]
	if canT.Signed == nil || !*canT.Signed || canT.Endianness == nil || *canT.Endianness != "be" || canT.Offset == nil || *canT.Offset != -40 {
		t.Fatalf("unexpected CAN_T: %+v", canT)
	}
}

func TestCompileRuntimeConfig_Batch2Modules(t *testing.T) {
	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"is_custom": true,
		"i2c_bus": {"sda_pin": 8, "scl_pin": 9},
		"i2c_expanders": [
			{"id": "exp_1", "name": "Relay 16", "chip": "pcf8575", "address": 32},
			{"id": "exp_2", "name": "DI 8", "chip": "pcf8574", "address": 33}
		],
		"relays": {
			"channels": [
				{"index": 0, "source": "gpio", "pin": 21, "point_code": "R_GPIO"},
				{"index": 1, "source": "exp_1", "pin": 12, "point_code": "R_EXP"}
			]
		},
		"digital_inputs": {
			"channels": [
				{"index": 0, "source": "exp_2", "pin": 3, "invert": true, "point_code": "DI_EXP"}
			]
		},
		"analog_inputs": [
			{"id": "ai1", "name": "Pressure", "driver": "esp_adc", "pin": 1, "raw_min": 0, "raw_max": 4095, "eng_min": 0, "eng_max": 10, "point_code": "AI_PRESS"},
			{"id": "ai2", "name": "pH", "driver": "ads1115", "pin": 2, "i2c_address": 72, "raw_min": 0, "raw_max": 32767, "eng_min": 0, "eng_max": 14, "point_code": "AI_PH"}
		],
		"analog_outputs": [
			{"id": "ao1", "name": "Fan", "driver": "ledc_pwm", "pin": 12, "frequency_hz": 2000, "min_value": 0, "max_value": 100, "point_code": "AO_FAN"},
			{"id": "ao2", "name": "Valve", "driver": "gp8403", "pin": 1, "i2c_address": 88, "min_value": 0, "max_value": 10, "point_code": "AO_VALVE"}
		]
	}`

	compiled, err := controller.CompileRuntimeConfig("custom", cfgJSON)
	if err != nil {
		t.Fatalf("compile batch 2: %v", err)
	}
	var payload controller.RuntimeConfigPayload
	if err := json.Unmarshal([]byte(compiled), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	adaptersByID := make(map[string]controller.RuntimeAdapter)
	for _, a := range payload.Adapters {
		adaptersByID[a.ID] = a
	}
	if adaptersByID["exp_1"].Driver != "i2c_expander" || adaptersByID["exp_1"].Config["chip"] != "pcf8575" {
		t.Fatalf("unexpected exp_1 adapter: %+v", adaptersByID["exp_1"])
	}
	if adaptersByID["ads1115_48"].Driver != "ads1115" || adaptersByID["ads1115_48"].Config["sda_pin"] != float64(8) {
		t.Fatalf("unexpected ads1115 adapter: %+v", adaptersByID["ads1115_48"])
	}
	if adaptersByID["dac_gp8403_58"].Driver != "gp8403" {
		t.Fatalf("unexpected gp8403 adapter: %+v", adaptersByID["dac_gp8403_58"])
	}

	pointsByID := make(map[string]controller.RuntimePoint)
	for _, n := range payload.Nodes {
		for _, p := range n.Points {
			pointsByID[p.ID] = p
		}
	}
	if pointsByID["R_EXP"].Channel == nil || *pointsByID["R_EXP"].Channel != 12 {
		t.Fatalf("unexpected R_EXP: %+v", pointsByID["R_EXP"])
	}
	if pointsByID["AI_PH"].EngMax == nil || *pointsByID["AI_PH"].EngMax != 14 {
		t.Fatalf("unexpected AI_PH: %+v", pointsByID["AI_PH"])
	}
	if pointsByID["AO_FAN"].FrequencyHz == nil || *pointsByID["AO_FAN"].FrequencyHz != 2000 {
		t.Fatalf("unexpected AO_FAN: %+v", pointsByID["AO_FAN"])
	}
}

func TestCompileRuntimeConfig_Batch3Modules(t *testing.T) {
	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"is_custom": true,
		"shift_registers": [
			{"id": "sr_1", "name": "595 Relay 16CH", "data_pin": 10, "clock_pin": 11, "latch_pin": 12, "chip_count": 2}
		],
		"relays": {
			"channels": [
				{"index": 0, "source": "sr_1", "pin": 9, "point_code": "R_595"}
			]
		},
		"pulse_counters": [
			{"id": "pc1", "name": "Water Meter", "pin": 4, "mode": "count", "edge": "falling", "scale": 0.5, "point_code": "WATER_L"},
			{"id": "pc2", "name": "Flow Rate", "pin": 5, "mode": "frequency", "edge": "both", "scale": 1.0, "point_code": "FLOW_HZ"}
		],
		"onewire_sensors": [
			{"id": "ow1", "name": "Tank Temp", "pin": 14, "address": "28FF641E8A1604B1", "point_code": "TEMP_TANK"}
		]
	}`

	compiled, err := controller.CompileRuntimeConfig("custom", cfgJSON)
	if err != nil {
		t.Fatalf("compile batch 3: %v", err)
	}
	var payload controller.RuntimeConfigPayload
	if err := json.Unmarshal([]byte(compiled), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	adaptersByID := make(map[string]controller.RuntimeAdapter)
	for _, a := range payload.Adapters {
		adaptersByID[a.ID] = a
	}
	if adaptersByID["sr_1"].Driver != "shift_reg_595" || adaptersByID["sr_1"].Config["chip_count"] != float64(2) {
		t.Fatalf("unexpected sr_1 adapter: %+v", adaptersByID["sr_1"])
	}
	if adaptersByID["pcnt_onboard"].Driver != "pcnt" {
		t.Fatalf("unexpected pcnt adapter: %+v", adaptersByID["pcnt_onboard"])
	}
	if adaptersByID["onewire_gpio_14"].Driver != "onewire_ds18b20" {
		t.Fatalf("unexpected onewire adapter: %+v", adaptersByID["onewire_gpio_14"])
	}

	pointsByID := make(map[string]controller.RuntimePoint)
	for _, n := range payload.Nodes {
		for _, p := range n.Points {
			pointsByID[p.ID] = p
		}
	}
	if pointsByID["R_595"].Channel == nil || *pointsByID["R_595"].Channel != 9 {
		t.Fatalf("unexpected R_595: %+v", pointsByID["R_595"])
	}
	if pointsByID["WATER_L"].MeasureMode == nil || *pointsByID["WATER_L"].MeasureMode != "count" || *pointsByID["WATER_L"].Edge != "falling" {
		t.Fatalf("unexpected WATER_L: %+v", pointsByID["WATER_L"])
	}
	if pointsByID["TEMP_TANK"].RomAddress == nil || *pointsByID["TEMP_TANK"].RomAddress != "28FF641E8A1604B1" {
		t.Fatalf("unexpected TEMP_TANK: %+v", pointsByID["TEMP_TANK"])
	}
}

func TestCompileRuntimeConfig_DualCAN(t *testing.T) {
	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "esp32s3_can_2ch",
		"adapters": [
			{"id": "can_1", "name": "CAN 1", "type": "can", "driver": "can_twai", "enabled": true, "baud": 500000, "tx_pin": 20, "rx_pin": 21},
			{"id": "can_2", "name": "CAN 2", "type": "can", "driver": "can_mcp2515", "enabled": true, "baud": 250000, "cs_pin": 10, "sck_pin": 12, "mosi_pin": 11, "miso_pin": 13, "crystal_mhz": 8}
		],
		"can_signals": [
			{"id": "s1", "adapter_id": "can_1", "name": "RPM", "can_id": "0x100", "direction": "rx", "byte_offset": 0, "byte_length": 2, "point_code": "CAN1_RPM"},
			{"id": "s2", "adapter_id": "can_2", "name": "BMS", "can_id": "0x200", "direction": "rx", "byte_offset": 0, "byte_length": 2, "point_code": "CAN2_BMS"}
		]
	}`

	compiled, err := controller.CompileRuntimeConfig("esp32s3_can_2ch", cfgJSON)
	if err != nil {
		t.Fatalf("compile dual can: %v", err)
	}
	var payload controller.RuntimeConfigPayload
	if err := json.Unmarshal([]byte(compiled), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(payload.Adapters) != 2 || len(payload.Nodes) != 2 {
		t.Fatalf("expected 2 adapters and 2 nodes, got adapters=%d nodes=%d", len(payload.Adapters), len(payload.Nodes))
	}
	if payload.Adapters[1].Driver != "can_mcp2515" || payload.Adapters[1].Config["crystal_mhz"] != float64(8) {
		t.Fatalf("unexpected can_2 adapter: %+v", payload.Adapters[1])
	}
	if payload.Nodes[0].AdapterID != "can_1" || payload.Nodes[1].AdapterID != "can_2" {
		t.Fatalf("unexpected node adapter mapping: %+v", payload.Nodes)
	}
}

func TestCompileRuntimeConfig_InvalidDigitalInputSource(t *testing.T) {
	cfgJSON := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"digital_inputs": {
			"count": 1,
			"channels": [{"index": 0, "source": "deleted_exp", "pin": 0}]
		}
	}`
	if _, err := controller.CompileRuntimeConfig("custom", cfgJSON); err == nil {
		t.Fatalf("expected error for unknown digital input source")
	}
}

func TestCompileRuntimeConfig_ProductionConflicts(t *testing.T) {
	dupGPIO := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"relays": {"count": 1, "channels": [{"index": 0, "source": "gpio", "pin": 5, "point_code": "R1"}]},
		"digital_inputs": {"count": 1, "channels": [{"index": 0, "source": "gpio", "pin": 5, "point_code": "DI1"}]}
	}`
	if _, err := controller.CompileRuntimeConfig("custom", dupGPIO); err == nil {
		t.Fatalf("expected gpio conflict error")
	}

	badCAN := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"can_signals": [{"id": "s1", "name": "S1", "can_id": "0x100", "direction": "rx", "byte_offset": 6, "byte_length": 4, "point_code": "C1"}]
	}`
	if _, err := controller.CompileRuntimeConfig("custom", badCAN); err == nil {
		t.Fatalf("expected CAN byte range error")
	}

	dupSlave := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"rs485_slaves": [
			{"id": "s1", "name": "S1", "slave_id": 1, "registers": [{"id": "r1", "address": 0, "function_code": 3, "data_type": "uint16", "point_code": "P1"}]},
			{"id": "s2", "name": "S2", "slave_id": 1, "registers": [{"id": "r2", "address": 1, "function_code": 3, "data_type": "uint16", "point_code": "P2"}]}
		]
	}`
	if _, err := controller.CompileRuntimeConfig("custom", dupSlave); err == nil {
		t.Fatalf("expected duplicate rs485 slave_id error")
	}
}

func TestCompileRuntimeConfig_DIRelayLink(t *testing.T) {
	valid := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"relays": {"count": 2, "channels": [
			{"index": 0, "source": "gpio", "pin": 5},
			{"index": 1, "source": "gpio", "pin": 6, "point_code": "PUMP_1"}
		]},
		"digital_inputs": {"count": 2, "channels": [
			{"index": 0, "source": "gpio", "pin": 12, "link_mode": "follow", "linked_relay_index": 0},
			{"index": 1, "source": "gpio", "pin": 13, "link_mode": "toggle", "linked_relay_index": 1}
		]}
	}`
	compiled, err := controller.CompileRuntimeConfig("custom", valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(compiled, `"link_mode":"follow"`) || !strings.Contains(compiled, `"linked_relay_id":"relay_1"`) {
		t.Fatalf("expected follow link to relay_1, got: %s", compiled)
	}
	if !strings.Contains(compiled, `"link_mode":"toggle"`) || !strings.Contains(compiled, `"linked_relay_id":"PUMP_1"`) {
		t.Fatalf("expected toggle link to PUMP_1, got: %s", compiled)
	}

	missingRelay := `{
		"schema_version": "3.0",
		"board_profile": "custom",
		"relays": {"count": 1, "channels": [{"index": 0, "source": "gpio", "pin": 5}]},
		"digital_inputs": {"count": 1, "channels": [
			{"index": 0, "source": "gpio", "pin": 12, "link_mode": "toggle", "linked_relay_index": 3}
		]}
	}`
	if _, err := controller.CompileRuntimeConfig("custom", missingRelay); err == nil {
		t.Fatalf("expected unknown relay index error")
	}
}
