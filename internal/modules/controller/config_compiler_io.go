package controller

import (
	"fmt"
	"strings"
)

func compileExpanders(ui *uiConfigInput, out *RuntimeConfigPayload, adapterMap map[string]bool) {
	if len(ui.I2CExpanders) == 0 {
		return
	}
	for _, exp := range ui.I2CExpanders {
		if exp.ID == "" {
			continue
		}
		if exp.Chip == "ads1115" || exp.Chip == "gp8403" || exp.Chip == "mcp4725" {
			continue
		}
		sda, scl := getI2CPinsForBus(ui, exp.I2CBusID)
		chip := exp.Chip
		if chip == "" {
			chip = "tca9554"
		}
		addr := exp.Address
		if addr <= 0 {
			addr = 0x20
		}
		ensureAdapter(out, adapterMap, RuntimeAdapter{
			ID:      exp.ID,
			Driver:  "i2c_expander",
			Enabled: true,
			Config: map[string]any{
				"sda_pin":     sda,
				"scl_pin":     scl,
				"i2c_address": addr,
				"chip":        chip,
			},
		})
	}
}

func compileShiftRegisters(ui *uiConfigInput, out *RuntimeConfigPayload, adapterMap map[string]bool) {
	for _, sr := range ui.ShiftRegisters {
		if sr.ID == "" {
			continue
		}
		chips := sr.ChipCount
		if chips <= 0 {
			chips = 1
		}
		ensureAdapter(out, adapterMap, RuntimeAdapter{
			ID:      sr.ID,
			Driver:  "shift_reg_595",
			Enabled: true,
			Config: map[string]any{
				"data_pin":   sr.DataPin,
				"clock_pin":  sr.ClockPin,
				"latch_pin":  sr.LatchPin,
				"chip_count": chips,
			},
		})
	}
}

func isDigitalIOChip(chip string) bool {
	return chip == "" || chip == "tca9554" || chip == "pcf8574" || chip == "pcf8575" || chip == "mcp23017"
}

func compileRelays(ui *uiConfigInput, profile string, out *RuntimeConfigPayload, adapterMap map[string]bool) error {
	if len(ui.Relays.Channels) == 0 {
		return nil
	}

	expanderChipByID := make(map[string]string, len(ui.I2CExpanders))
	expanderSet := make(map[string]bool, len(ui.I2CExpanders))
	for _, exp := range ui.I2CExpanders {
		if exp.ID != "" {
			expanderChipByID[exp.ID] = exp.Chip
			if isDigitalIOChip(exp.Chip) {
				expanderSet[exp.ID] = true
			}
		}
	}
	srSet := make(map[string]bool, len(ui.ShiftRegisters))
	for _, sr := range ui.ShiftRegisters {
		if sr.ID != "" {
			srSet[sr.ID] = true
		}
	}

	legacyDriver := ui.Relays.Driver
	if legacyDriver == "" && (profile == "waveshare_esp32_s3_8ch_rs485" || profile == "esp32s3_eth_8di_8ro") && len(ui.I2CExpanders) == 0 {
		legacyDriver = "tca9554"
	}

	grouped := make(map[string][]RuntimePoint)
	groupOrder := make([]string, 0)

	for _, ch := range ui.Relays.Channels {
		src := ch.Source
		if chip, isExp := expanderChipByID[src]; isExp && !isDigitalIOChip(chip) {
			return fmt.Errorf("expander %q (%s) does not support relay output", src, chip)
		}
		if src == "" {
			if legacyDriver == "tca9554" {
				src = "onboard_i2c"
			} else {
				src = "gpio"
			}
		}

		ptID := strings.TrimSpace(ch.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(ch.PointID)
		}
		if ptID == "" {
			ptID = fmt.Sprintf("relay_%d", ch.Index+1)
		}

		chIdx := ch.Index
		if ch.Pin != nil {
			chIdx = *ch.Pin
		}
		fs := ch.Failsafe
		if fs == "" {
			fs = "keep"
		}

		pt := RuntimePoint{
			ID:         ptID,
			AccessMode: "readwrite",
			Channel:    &chIdx,
			FailSafe:   &fs,
			Init:       0,
		}
		if ch.ActiveLow {
			al := true
			pt.ActiveLow = &al
		}

		if _, exists := grouped[src]; !exists {
			groupOrder = append(groupOrder, src)
		}
		grouped[src] = append(grouped[src], pt)
	}

	sda, scl := getI2CPins(ui)
	for _, src := range groupOrder {
		pts := grouped[src]
		if src == "gpio" {
			ensureAdapter(out, adapterMap, RuntimeAdapter{ID: "onboard_gpio", Driver: "gpio", Enabled: true})
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        "onboard_relays_gpio",
				AdapterID: "onboard_gpio",
				Driver:    "gpio",
				Enabled:   true,
				Points:    pts,
			})
		} else if expanderSet[src] {
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        "onboard_relays_" + src,
				AdapterID: src,
				Driver:    "i2c_expander",
				Enabled:   true,
				Points:    pts,
			})
		} else if srSet[src] {
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        "onboard_relays_" + src,
				AdapterID: src,
				Driver:    "shift_reg_595",
				Enabled:   true,
				Points:    pts,
			})
		} else {
			addr := 0x20
			if ui.Relays.I2CAddress != nil && *ui.Relays.I2CAddress > 0 {
				addr = *ui.Relays.I2CAddress
			}
			ensureAdapter(out, adapterMap, RuntimeAdapter{
				ID:      src,
				Driver:  "tca9554",
				Enabled: true,
				Config: map[string]any{
					"sda_pin":     sda,
					"scl_pin":     scl,
					"i2c_address": addr,
				},
			})
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        "onboard_relays_" + src,
				AdapterID: src,
				Driver:    "tca9554",
				Enabled:   true,
				Points:    pts,
			})
		}
	}
	return nil
}

func compileDigitalInputs(ui *uiConfigInput, _ string, out *RuntimeConfigPayload, adapterMap map[string]bool) error {
	if len(ui.DigitalInputs.Channels) == 0 {
		return nil
	}

	expanderChipByID := make(map[string]string, len(ui.I2CExpanders))
	expanderSet := make(map[string]bool, len(ui.I2CExpanders))
	for _, exp := range ui.I2CExpanders {
		if exp.ID != "" {
			expanderChipByID[exp.ID] = exp.Chip
			if isDigitalIOChip(exp.Chip) {
				expanderSet[exp.ID] = true
			}
		}
	}

	grouped := make(map[string][]RuntimePoint)
	groupOrder := make([]string, 0)

	for _, ch := range ui.DigitalInputs.Channels {
		src := ch.Source
		if chip, isExp := expanderChipByID[src]; isExp && !isDigitalIOChip(chip) {
			return fmt.Errorf("expander %q (%s) does not support digital input", src, chip)
		}
		if src == "" {
			src = "gpio"
		} else if src != "gpio" && !expanderSet[src] {
			return fmt.Errorf("digital input %d references unknown expander %q", ch.Index, src)
		}

		ptID := strings.TrimSpace(ch.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(ch.PointID)
		}
		if ptID == "" {
			ptID = fmt.Sprintf("di_%d", ch.Index+1)
		}

		pin := ch.Pin
		debounceMs := 50
		if ch.DebounceMs != nil {
			debounceMs = *ch.DebounceMs
		}
		pullMode := ch.PullMode
		if pullMode == "" {
			pullMode = "pullup"
		}

		pt := RuntimePoint{
			ID:         ptID,
			AccessMode: "readonly",
			Channel:    &pin,
			DebounceMs: &debounceMs,
			PullMode:   &pullMode,
			Init:       0,
		}
		if ch.Invert {
			inv := true
			pt.Invert = &inv
		}

		linkMode := strings.TrimSpace(ch.LinkMode)
		if linkMode != "" && linkMode != "none" {
			if linkMode != "follow" && linkMode != "toggle" {
				return fmt.Errorf("digital input %d has invalid link_mode %q", ch.Index, ch.LinkMode)
			}
			if ch.LinkedRelayIndex == nil {
				return fmt.Errorf("digital input %d with link_mode %q requires linked_relay_index", ch.Index, linkMode)
			}
			var targetRelayID string
			for _, r := range ui.Relays.Channels {
				if r.Index == *ch.LinkedRelayIndex {
					targetRelayID = strings.TrimSpace(r.PointCode)
					if targetRelayID == "" {
						targetRelayID = strings.TrimSpace(r.PointID)
					}
					if targetRelayID == "" {
						targetRelayID = fmt.Sprintf("relay_%d", r.Index+1)
					}
					break
				}
			}
			if targetRelayID == "" {
				return fmt.Errorf("digital input %d references unknown relay index %d", ch.Index, *ch.LinkedRelayIndex)
			}
			pt.LinkMode = &linkMode
			pt.LinkedRelayID = &targetRelayID
		}

		if _, exists := grouped[src]; !exists {
			groupOrder = append(groupOrder, src)
		}
		grouped[src] = append(grouped[src], pt)
	}

	for _, src := range groupOrder {
		pts := grouped[src]
		if src == "gpio" {
			ensureAdapter(out, adapterMap, RuntimeAdapter{ID: "onboard_gpio", Driver: "gpio", Enabled: true})
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        "onboard_di_gpio",
				AdapterID: "onboard_gpio",
				Driver:    "gpio",
				Enabled:   true,
				Points:    pts,
			})
		} else {
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        "onboard_di_" + src,
				AdapterID: src,
				Driver:    "i2c_expander",
				Enabled:   true,
				Points:    pts,
			})
		}
	}
	return nil
}
