package controller

import (
	"fmt"
	"strings"
)

func compileAnalogInputs(ui *uiConfigInput, out *RuntimeConfigPayload, adapterMap map[string]bool) error {
	if len(ui.AnalogInputs) == 0 {
		return nil
	}
	grouped := make(map[string][]RuntimePoint)
	groupOrder := make([]string, 0)
	adapterMeta := make(map[string]RuntimeAdapter)

	for i, ch := range ui.AnalogInputs {
		drv := ch.Driver
		addr := 0x48
		if ch.I2CAddress != nil && *ch.I2CAddress > 0 {
			addr = *ch.I2CAddress
		}
		busID := ch.I2CBusID
		if ch.ExpanderID != "" {
			foundExp := false
			for _, exp := range ui.I2CExpanders {
				if exp.ID == ch.ExpanderID {
					foundExp = true
					if exp.Chip != "ads1115" {
						return fmt.Errorf("expander %q (%s) does not support analog input", exp.ID, exp.Chip)
					}
					drv = exp.Chip
					if exp.Address > 0 {
						addr = exp.Address
					}
					if exp.I2CBusID != "" {
						busID = exp.I2CBusID
					}
					break
				}
			}
			if !foundExp {
				return fmt.Errorf("analog input %d references unknown expander %q", i, ch.ExpanderID)
			}
		}
		if drv == "" {
			drv = "esp_adc"
		}
		pollMs := 1000
		if ch.PollIntervalMs != nil && *ch.PollIntervalMs >= 100 {
			pollMs = *ch.PollIntervalMs
		}

		adapterID := "adc_onboard"
		if drv == "ads1115" {
			sda, scl := getI2CPinsForBus(ui, busID)
			adapterID = fmt.Sprintf("ads1115_%02x", addr)
			if busID != "" && len(ui.I2CBuses) > 1 && busID != ui.I2CBuses[0].ID {
				adapterID = fmt.Sprintf("%s_%s", adapterID, busID)
			}
			adapterMeta[adapterID] = RuntimeAdapter{
				ID:      adapterID,
				Driver:  "ads1115",
				Enabled: true,
				Config: map[string]any{
					"sda_pin":          sda,
					"scl_pin":          scl,
					"i2c_address":      addr,
					"poll_interval_ms": pollMs,
				},
			}
		} else {
			adapterMeta[adapterID] = RuntimeAdapter{
				ID:      adapterID,
				Driver:  "esp_adc",
				Enabled: true,
				Config: map[string]any{
					"poll_interval_ms": pollMs,
				},
			}
		}

		ptID := strings.TrimSpace(ch.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(ch.PointID)
		}
		if ptID == "" {
			ptID = fmt.Sprintf("ai_%d", i+1)
		}

		rawMin := 0.0
		rawMax := 4095.0
		if drv == "ads1115" {
			rawMax = 32767.0
		}
		if ch.RawMin != nil {
			rawMin = *ch.RawMin
		}
		if ch.RawMax != nil {
			rawMax = *ch.RawMax
		}
		engMin := 0.0
		engMax := 100.0
		if ch.EngMin != nil {
			engMin = *ch.EngMin
		}
		if ch.EngMax != nil {
			engMax = *ch.EngMax
		}
		pin := ch.Pin

		if _, exists := grouped[adapterID]; !exists {
			groupOrder = append(groupOrder, adapterID)
		}
		grouped[adapterID] = append(grouped[adapterID], RuntimePoint{
			ID:         ptID,
			AccessMode: "readonly",
			Channel:    &pin,
			RawMin:     &rawMin,
			RawMax:     &rawMax,
			EngMin:     &engMin,
			EngMax:     &engMax,
			Init:       0,
		})
	}

	for _, aid := range groupOrder {
		meta := adapterMeta[aid]
		ensureAdapter(out, adapterMap, meta)
		out.Nodes = append(out.Nodes, RuntimeNode{
			ID:        "node_" + aid,
			AdapterID: aid,
			Driver:    meta.Driver,
			Enabled:   true,
			Points:    grouped[aid],
		})
	}
	return nil
}

func compileAnalogOutputs(ui *uiConfigInput, out *RuntimeConfigPayload, adapterMap map[string]bool) error {
	if len(ui.AnalogOutputs) == 0 {
		return nil
	}
	grouped := make(map[string][]RuntimePoint)
	groupOrder := make([]string, 0)
	adapterMeta := make(map[string]RuntimeAdapter)

	for i, ch := range ui.AnalogOutputs {
		drv := ch.Driver
		addr := 0
		if ch.I2CAddress != nil && *ch.I2CAddress > 0 {
			addr = *ch.I2CAddress
		}
		busID := ch.I2CBusID
		if ch.ExpanderID != "" {
			foundExp := false
			for _, exp := range ui.I2CExpanders {
				if exp.ID == ch.ExpanderID {
					foundExp = true
					if exp.Chip != "gp8403" && exp.Chip != "mcp4725" {
						return fmt.Errorf("expander %q (%s) does not support analog output", exp.ID, exp.Chip)
					}
					drv = exp.Chip
					if exp.Address > 0 {
						addr = exp.Address
					}
					if exp.I2CBusID != "" {
						busID = exp.I2CBusID
					}
					break
				}
			}
			if !foundExp {
				return fmt.Errorf("analog output %d references unknown expander %q", i, ch.ExpanderID)
			}
		}
		if drv == "" {
			drv = "ledc_pwm"
		}
		if addr <= 0 {
			addr = 0x60
			if drv == "gp8403" {
				addr = 0x58
			}
		}

		adapterID := "pwm_onboard"
		if drv == "mcp4725" || drv == "gp8403" {
			sda, scl := getI2CPinsForBus(ui, busID)
			adapterID = fmt.Sprintf("dac_%s_%02x", drv, addr)
			if busID != "" && len(ui.I2CBuses) > 1 && busID != ui.I2CBuses[0].ID {
				adapterID = fmt.Sprintf("%s_%s", adapterID, busID)
			}
			adapterMeta[adapterID] = RuntimeAdapter{
				ID:      adapterID,
				Driver:  drv,
				Enabled: true,
				Config: map[string]any{
					"sda_pin":     sda,
					"scl_pin":     scl,
					"i2c_address": addr,
				},
			}
		} else {
			adapterMeta[adapterID] = RuntimeAdapter{
				ID:      adapterID,
				Driver:  "ledc_pwm",
				Enabled: true,
			}
		}

		ptID := strings.TrimSpace(ch.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(ch.PointID)
		}
		if ptID == "" {
			ptID = fmt.Sprintf("ao_%d", i+1)
		}

		engMin := 0.0
		engMax := 100.0
		if ch.MinValue != nil {
			engMin = *ch.MinValue
		}
		if ch.MaxValue != nil {
			engMax = *ch.MaxValue
		}
		freq := 5000
		if ch.FrequencyHz != nil && *ch.FrequencyHz > 0 {
			freq = *ch.FrequencyHz
		}
		pin := ch.Pin

		pt := RuntimePoint{
			ID:         ptID,
			AccessMode: "readwrite",
			Channel:    &pin,
			EngMin:     &engMin,
			EngMax:     &engMax,
			Init:       engMin,
		}
		if drv == "ledc_pwm" {
			pt.FrequencyHz = &freq
		}

		if _, exists := grouped[adapterID]; !exists {
			groupOrder = append(groupOrder, adapterID)
		}
		grouped[adapterID] = append(grouped[adapterID], pt)
	}

	for _, aid := range groupOrder {
		meta := adapterMeta[aid]
		ensureAdapter(out, adapterMap, meta)
		out.Nodes = append(out.Nodes, RuntimeNode{
			ID:        "node_" + aid,
			AdapterID: aid,
			Driver:    meta.Driver,
			Enabled:   true,
			Points:    grouped[aid],
		})
	}
	return nil
}

func compilePulseCounters(ui *uiConfigInput, out *RuntimeConfigPayload, adapterMap map[string]bool) {
	if len(ui.PulseCounters) == 0 {
		return
	}
	pollMs := 1000
	points := make([]RuntimePoint, 0, len(ui.PulseCounters))
	for i, ch := range ui.PulseCounters {
		if ch.PollIntervalMs != nil && *ch.PollIntervalMs >= 100 {
			pollMs = *ch.PollIntervalMs
		}
		ptID := strings.TrimSpace(ch.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(ch.PointID)
		}
		if ptID == "" {
			ptID = fmt.Sprintf("pcnt_%d", i+1)
		}
		pin := ch.Pin
		mode := ch.Mode
		if mode == "" {
			mode = "count"
		}
		edge := ch.Edge
		if edge == "" {
			edge = "rising"
		}
		scale := 1.0
		if ch.Scale != nil {
			scale = *ch.Scale
		}
		points = append(points, RuntimePoint{
			ID:          ptID,
			AccessMode:  "readonly",
			Channel:     &pin,
			MeasureMode: &mode,
			Edge:        &edge,
			Scale:       &scale,
			Init:        0,
		})
	}
	ensureAdapter(out, adapterMap, RuntimeAdapter{
		ID:      "pcnt_onboard",
		Driver:  "pcnt",
		Enabled: true,
		Config:  map[string]any{"poll_interval_ms": pollMs},
	})
	out.Nodes = append(out.Nodes, RuntimeNode{
		ID:        "node_pcnt",
		AdapterID: "pcnt_onboard",
		Driver:    "pcnt",
		Enabled:   true,
		Points:    points,
	})
}

func compileOneWireSensors(ui *uiConfigInput, out *RuntimeConfigPayload, adapterMap map[string]bool) {
	if len(ui.OneWireSensors) == 0 {
		return
	}
	grouped := make(map[int][]RuntimePoint)
	pinOrder := make([]int, 0)
	pollByPin := make(map[int]int)

	for i, ch := range ui.OneWireSensors {
		pollMs := 2000
		if ch.PollIntervalMs != nil && *ch.PollIntervalMs >= 500 {
			pollMs = *ch.PollIntervalMs
		}
		if _, ok := pollByPin[ch.Pin]; !ok {
			pollByPin[ch.Pin] = pollMs
			pinOrder = append(pinOrder, ch.Pin)
		}
		ptID := strings.TrimSpace(ch.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(ch.PointID)
		}
		if ptID == "" {
			ptID = fmt.Sprintf("ow_%d", i+1)
		}
		pin := ch.Pin
		pt := RuntimePoint{
			ID:         ptID,
			AccessMode: "readonly",
			Channel:    &pin,
			Init:       0,
		}
		if addr := strings.TrimSpace(ch.Address); addr != "" {
			pt.RomAddress = &addr
		}
		grouped[ch.Pin] = append(grouped[ch.Pin], pt)
	}

	for _, pin := range pinOrder {
		aid := fmt.Sprintf("onewire_gpio_%d", pin)
		ensureAdapter(out, adapterMap, RuntimeAdapter{
			ID:      aid,
			Driver:  "onewire_ds18b20",
			Enabled: true,
			Config: map[string]any{
				"pin":              pin,
				"poll_interval_ms": pollByPin[pin],
			},
		})
		out.Nodes = append(out.Nodes, RuntimeNode{
			ID:        fmt.Sprintf("node_onewire_%d", pin),
			AdapterID: aid,
			Driver:    "onewire_ds18b20",
			Enabled:   true,
			Points:    grouped[pin],
		})
	}
}
