package iopoint_test

import (
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
)

func TestConfigProcessor_BooleanInvert(t *testing.T) {
	cfgInvert := `{"invert": true}`
	cfgNormal := `{"invert": false}`

	// Ingest: true becomes false when inverted
	if res := iopoint.ProcessIngestValue(true, iopoint.DataTypeBoolean, cfgInvert); res != false {
		t.Errorf("expected inverted true -> false, got %v", res)
	}
	if res := iopoint.ProcessIngestValue(false, iopoint.DataTypeBoolean, cfgInvert); res != true {
		t.Errorf("expected inverted false -> true, got %v", res)
	}
	if res := iopoint.ProcessIngestValue(true, iopoint.DataTypeBoolean, cfgNormal); res != true {
		t.Errorf("expected normal true -> true, got %v", res)
	}

	// Write: write true sends false to ESP when inverted
	if res := iopoint.ProcessWriteValue(true, iopoint.DataTypeBoolean, cfgInvert); res != false {
		t.Errorf("expected write inverted true -> false, got %v", res)
	}
	if res := iopoint.ProcessWriteValue(false, iopoint.DataTypeBoolean, cfgInvert); res != true {
		t.Errorf("expected write inverted false -> true, got %v", res)
	}
}

func TestConfigProcessor_AnalogScaling(t *testing.T) {
	// Raw 0-4095 (12-bit ADC) scales to 0.0-100.0%
	cfgScale := `{"min_raw": 0, "max_raw": 4095, "min_val": 0.0, "max_val": 100.0}`

	res := iopoint.ProcessIngestValue(2047.5, iopoint.DataTypeFloat, cfgScale)
	f, ok := res.(float64)
	if !ok {
		t.Fatalf("expected float64, got %T (%v)", res, res)
	}
	if f < 49.9 || f > 50.1 {
		t.Errorf("expected ~50.0, got %v", f)
	}

	// Integer round
	resInt := iopoint.ProcessIngestValue(2047.5, iopoint.DataTypeInteger, cfgScale)
	i, ok := resInt.(int64)
	if !ok || i != 50 {
		t.Errorf("expected int64 50, got %v (%T)", resInt, resInt)
	}
}
