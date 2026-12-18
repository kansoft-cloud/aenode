package controller

import (
	"fmt"
	"strings"
)

func compileRS485(ui *uiConfigInput, profile string, out *RuntimeConfigPayload, adapterMap map[string]bool) error {
	hasSlaves := len(ui.RS485Slaves) > 0
	hasAdapter := false
	adapterEnabled := true
	uartPort := 1
	baud := 9600
	pollMs := 1000
	tx := 17
	rx := 18
	deRe := -1
	framing := "8N1"

	if profile == "waveshare_esp32_s3_can_2ch" || profile == "esp32s3_can_2ch" {
		tx = 43
		rx = 44
	}

	for _, a := range ui.Adapters {
		if a.Type == "rs485" {
			hasAdapter = true
			if a.Enabled != nil && !*a.Enabled {
				adapterEnabled = false
			}
			if a.UartPort != nil {
				uartPort = *a.UartPort
			}
			if a.Baud != nil {
				baud = *a.Baud
			}
			if a.PollIntervalMs != nil {
				pollMs = *a.PollIntervalMs
			}
			if a.TxPin != nil {
				tx = *a.TxPin
			}
			if a.RxPin != nil {
				rx = *a.RxPin
			}
			if a.DeRePin != nil {
				deRe = *a.DeRePin
			}
			if a.Framing != "" {
				framing = a.Framing
			}
		}
	}

	if (!hasSlaves && !hasAdapter) || !adapterEnabled {
		return nil
	}

	adapterID := "rs485_main"
	if !adapterMap[adapterID] {
		out.Adapters = append(out.Adapters, RuntimeAdapter{
			ID:      adapterID,
			Driver:  "modbus_rtu",
			Enabled: true,
			Config: map[string]any{
				"uart_port":        uartPort,
				"tx_pin":           tx,
				"rx_pin":           rx,
				"de_re_pin":        deRe,
				"baud_rate":        baud,
				"framing":          framing,
				"poll_interval_ms": pollMs,
			},
		})
		adapterMap[adapterID] = true
	}

	seenSlaves := make(map[int]bool, len(ui.RS485Slaves))
	for _, s := range ui.RS485Slaves {
		if seenSlaves[s.SlaveID] {
			return fmt.Errorf("duplicate rs485 slave_id %d", s.SlaveID)
		}
		seenSlaves[s.SlaveID] = true
		nodeID := s.ID
		if nodeID == "" {
			nodeID = fmt.Sprintf("slave_%d", s.SlaveID)
		}
		slaveID := s.SlaveID

		points := make([]RuntimePoint, 0, len(s.Registers))
		for _, reg := range s.Registers {
			ptID := strings.TrimSpace(reg.PointCode)
			if ptID == "" {
				ptID = strings.TrimSpace(reg.PointID)
			}
			if ptID == "" {
				ptID = reg.ID
			}

			fc := reg.FunctionCode
			readFC := fc
			if reg.ReadFunctionCode != nil && *reg.ReadFunctionCode > 0 {
				readFC = *reg.ReadFunctionCode
			} else if fc == 5 || fc == 15 {
				readFC = 1
			} else if fc == 6 || fc == 16 {
				readFC = 3
			}

			addr := reg.Address
			mode := "readonly"
			if fc == 5 || fc == 6 || fc == 15 || fc == 16 {
				mode = "readwrite"
			}
			dataType := reg.DataType
			if dataType == "" {
				dataType = "uint16"
			}
			byteOrder := reg.ByteOrder
			if byteOrder == "" {
				byteOrder = "ABCD"
			}
			length := 1
			dtLower := strings.ToLower(dataType)
			if strings.Contains(dtLower, "32") || strings.Contains(dtLower, "float") {
				length = 2
			}

			points = append(points, RuntimePoint{
				ID:               ptID,
				AccessMode:       mode,
				FunctionCode:     &fc,
				ReadFunctionCode: &readFC,
				Address:          &addr,
				Length:           &length,
				DataType:         &dataType,
				ByteOrder:        &byteOrder,
				Scale:            reg.Scale,
				Offset:           reg.Offset,
			})
		}

		if len(points) > 0 {
			out.Nodes = append(out.Nodes, RuntimeNode{
				ID:        nodeID,
				AdapterID: adapterID,
				Driver:    "modbus_rtu",
				SlaveID:   &slaveID,
				Enabled:   true,
				Points:    points,
			})
		}
	}
	return nil
}

func compileCAN(ui *uiConfigInput, _ string, out *RuntimeConfigPayload, adapterMap map[string]bool) error {
	type canBusSpec struct {
		id     string
		driver string
	}
	activeBuses := make([]canBusSpec, 0)

	for _, a := range ui.Adapters {
		if a.Type != "can" {
			continue
		}
		if a.Enabled != nil && !*a.Enabled {
			continue
		}
		aid := a.ID
		if aid == "" {
			aid = fmt.Sprintf("can_%d", len(activeBuses)+1)
		}
		drv := a.Driver
		if drv == "" {
			drv = "can_twai"
		}
		baud := 500000
		if a.Baud != nil {
			baud = *a.Baud
		}
		mode := a.Mode
		if mode == "" {
			mode = "normal"
		}

		var cfg map[string]any
		if drv == "can_mcp2515" {
			cs, sck, mosi, miso, intPin, xtal := 10, 12, 11, 13, 9, 8
			if a.CsPin != nil {
				cs = *a.CsPin
			}
			if a.SckPin != nil {
				sck = *a.SckPin
			}
			if a.MosiPin != nil {
				mosi = *a.MosiPin
			}
			if a.MisoPin != nil {
				miso = *a.MisoPin
			}
			if a.IntPin != nil {
				intPin = *a.IntPin
			}
			if a.CrystalMHz != nil && *a.CrystalMHz > 0 {
				xtal = *a.CrystalMHz
			}
			cfg = map[string]any{
				"cs_pin":      cs,
				"sck_pin":     sck,
				"mosi_pin":    mosi,
				"miso_pin":    miso,
				"int_pin":     intPin,
				"crystal_mhz": xtal,
				"baud_rate":   baud,
				"mode":        mode,
			}
		} else {
			tx, rx := 20, 21
			if a.TxPin != nil {
				tx = *a.TxPin
			}
			if a.RxPin != nil {
				rx = *a.RxPin
			}
			cfg = map[string]any{
				"tx_pin":    tx,
				"rx_pin":    rx,
				"baud_rate": baud,
				"mode":      mode,
			}
		}

		ensureAdapter(out, adapterMap, RuntimeAdapter{
			ID:      aid,
			Driver:  drv,
			Enabled: true,
			Config:  cfg,
		})
		activeBuses = append(activeBuses, canBusSpec{id: aid, driver: drv})
	}

	if len(activeBuses) == 0 && len(ui.CANSignals) > 0 && !adapterMap["can_1"] {
		ensureAdapter(out, adapterMap, RuntimeAdapter{
			ID:      "can_1",
			Driver:  "can_twai",
			Enabled: true,
			Config: map[string]any{
				"tx_pin":    20,
				"rx_pin":    21,
				"baud_rate": 500000,
				"mode":      "normal",
			},
		})
		activeBuses = append(activeBuses, canBusSpec{id: "can_1", driver: "can_twai"})
	}

	if len(activeBuses) == 0 {
		return nil
	}

	activeSet := make(map[string]bool, len(activeBuses))
	for _, b := range activeBuses {
		activeSet[b.id] = true
	}

	grouped := make(map[string][]RuntimePoint)
	for _, sig := range ui.CANSignals {
		targetID := sig.AdapterID
		if targetID == "" {
			targetID = activeBuses[0].id
		}
		if !activeSet[targetID] {
			continue
		}

		ptID := strings.TrimSpace(sig.PointCode)
		if ptID == "" {
			ptID = strings.TrimSpace(sig.PointID)
		}
		if ptID == "" {
			ptID = sig.ID
		}

		mode := "readonly"
		if strings.ToLower(sig.Direction) == "tx" {
			mode = "writeonly"
		}
		canID := sig.CanID
		byteOffset := sig.ByteOffset
		byteLength := sig.ByteLength
		if byteLength == 0 {
			byteLength = 1
		}
		if byteOffset < 0 || byteLength < 0 || byteOffset+byteLength > 8 {
			return fmt.Errorf("can signal %q has invalid byte range offset=%d length=%d", ptID, byteOffset, byteLength)
		}
		endianness := sig.Endianness
		if endianness == "" {
			endianness = "le"
		}

		pt := RuntimePoint{
			ID:         ptID,
			AccessMode: mode,
			CanID:      &canID,
			StartByte:  &byteOffset,
			Length:     &byteLength,
			Scale:      sig.Scale,
			Offset:     sig.Offset,
			Endianness: &endianness,
		}
		if sig.Signed {
			s := true
			pt.Signed = &s
		}
		grouped[targetID] = append(grouped[targetID], pt)
	}

	for _, b := range activeBuses {
		pts := grouped[b.id]
		if len(pts) == 0 {
			continue
		}
		out.Nodes = append(out.Nodes, RuntimeNode{
			ID:        "can_node_" + b.id,
			AdapterID: b.id,
			Driver:    b.driver,
			Enabled:   true,
			Points:    pts,
		})
	}
	return nil
}

func validateCompiledConfig(out *RuntimeConfigPayload) error {
	pinOwner := make(map[int]string)
	claimPin := func(pin int, owner string, sharedPrefix string) error {
		if pin < 0 {
			return nil
		}
		if prev, used := pinOwner[pin]; used {
			if sharedPrefix != "" && strings.HasPrefix(prev, sharedPrefix) && strings.HasPrefix(owner, sharedPrefix) {
				return nil
			}
			return fmt.Errorf("gpio %d conflict between %s and %s", pin, prev, owner)
		}
		pinOwner[pin] = owner
		return nil
	}
	cfgInt := func(cfg map[string]any, key string) int {
		if cfg == nil {
			return -1
		}
		if v, ok := cfg[key].(int); ok {
			return v
		}
		return -1
	}

	for _, a := range out.Adapters {
		if !a.Enabled {
			continue
		}
		switch a.Driver {
		case "tca9554", "i2c_expander", "ads1115", "gp8403", "mcp4725":
			if err := claimPin(cfgInt(a.Config, "sda_pin"), "i2c:"+a.ID, "i2c:"); err != nil {
				return err
			}
			if err := claimPin(cfgInt(a.Config, "scl_pin"), "i2c:"+a.ID, "i2c:"); err != nil {
				return err
			}
		case "shift_reg_595":
			for _, k := range []string{"data_pin", "clock_pin", "latch_pin"} {
				if err := claimPin(cfgInt(a.Config, k), "shift_reg:"+a.ID, ""); err != nil {
					return err
				}
			}
		case "onewire_ds18b20":
			if err := claimPin(cfgInt(a.Config, "pin"), "onewire:"+a.ID, ""); err != nil {
				return err
			}
		case "modbus_rtu":
			for _, k := range []string{"tx_pin", "rx_pin", "de_re_pin"} {
				if err := claimPin(cfgInt(a.Config, k), "rs485:"+a.ID, ""); err != nil {
					return err
				}
			}
		case "can_twai":
			for _, k := range []string{"tx_pin", "rx_pin"} {
				if err := claimPin(cfgInt(a.Config, k), "can_twai:"+a.ID, ""); err != nil {
					return err
				}
			}
		case "can_mcp2515":
			if err := claimPin(cfgInt(a.Config, "cs_pin"), "mcp2515_cs:"+a.ID, ""); err != nil {
				return err
			}
			for _, k := range []string{"sck_pin", "mosi_pin", "miso_pin"} {
				if err := claimPin(cfgInt(a.Config, k), "spi_bus", "spi_bus"); err != nil {
					return err
				}
			}
		}
	}

	for _, n := range out.Nodes {
		for _, pt := range n.Points {
			if pt.Channel != nil && (n.Driver == "gpio" || n.Driver == "esp_adc" || n.Driver == "ledc_pwm" || n.Driver == "pcnt") {
				if err := claimPin(*pt.Channel, n.Driver+":"+pt.ID, ""); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
