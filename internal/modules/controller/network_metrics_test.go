package controller

import (
	"testing"
	"time"
)

func TestWireBytesForTransfer_IPv4AndIPv6(t *testing.T) {
	if got := WireBytesForTransfer(0, IPv4TCPHeaderBytes); got != 0 {
		t.Fatalf("expected 0 for 0 payload, got %d", got)
	}

	// Single 100-byte MQTT packet over IPv4: 1 segment + 1 delayed ACK = 2 * 52 = 104 overhead -> 204 total
	if got := WireBytesForTransfer(100, IPv4TCPHeaderBytes); got != 204 {
		t.Fatalf("expected 204 wire bytes for 100B IPv4, got %d", got)
	}

	// Same 100-byte packet over IPv6: 2 * 72 = 144 overhead -> 244 total
	if got := WireBytesForTransfer(100, IPv6TCPHeaderBytes); got != 244 {
		t.Fatalf("expected 244 wire bytes for 100B IPv6, got %d", got)
	}

	// 2920 bytes = 2 MSS segments + 1 delayed ACK = 3 * 52 = 156 overhead -> 3076 total
	if got := WireBytesForTransfer(2920, IPv4TCPHeaderBytes); got != 3076 {
		t.Fatalf("expected 3076 wire bytes for 2920B IPv4, got %d", got)
	}

	if got := HeaderBytesForAddr("192.168.1.10:1883"); got != IPv4TCPHeaderBytes {
		t.Fatalf("expected IPv4 header bytes, got %d", got)
	}
	if got := HeaderBytesForAddr("[::1]:8883"); got != IPv6TCPHeaderBytes {
		t.Fatalf("expected IPv6 header bytes, got %d", got)
	}
}

func TestNetworkMetricsStore_WarmupRateOTAAndReset(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	store := NewNetworkMetricsStore()
	store.nowFn = func() time.Time { return now }

	// Simulation controller should be ignored
	store.SetSimulationChecker(func(id string) bool {
		return id == "sim-1"
	})
	store.RecordInbound("sim-1", 500, true)
	if _, ok := store.Get("sim-1"); ok {
		t.Fatalf("expected simulation controller to be excluded")
	}

	// Record steady-state traffic + OTA (non-steady-state) traffic for real controller
	store.RecordInbound("c1", 600, true)
	store.RecordOutbound("c1", 400, true)
	store.RecordOutbound("c1", 100000, false) // OTA binary download

	// Tick 1: 1s rate should reflect current delta
	store.Tick()
	snap, ok := store.Get("c1")
	if !ok {
		t.Fatalf("expected snapshot for c1")
	}
	if snap.InboundBytesPerSec != 600 || snap.OutboundBytesPerSec != 100400 {
		t.Fatalf("unexpected rates: in=%d out=%d", snap.InboundBytesPerSec, snap.OutboundBytesPerSec)
	}
	if !snap.WarmingUp || snap.WarmupRemainingSec != 60 {
		t.Fatalf("expected warming_up=true remaining=60, got %+v", snap)
	}
	if snap.Estimated24hBytes != 0 {
		t.Fatalf("expected 0 estimated 24h during warmup, got %d", snap.Estimated24hBytes)
	}

	// Tick 2 with no new traffic: rates should drop back to 0 B/s
	now = now.Add(1 * time.Second)
	store.Tick()
	snap, _ = store.Get("c1")
	if snap.InboundBytesPerSec != 0 || snap.OutboundBytesPerSec != 0 {
		t.Fatalf("expected rates to return to 0, got in=%d out=%d", snap.InboundBytesPerSec, snap.OutboundBytesPerSec)
	}

	// Advance past 60s warmup (e.g., 120s elapsed) -> 24h estimate uses steady_state_bytes only (1000 bytes)
	now = now.Add(119 * time.Second)
	snap, _ = store.Get("c1")
	if snap.WarmingUp || snap.WarmupRemainingSec != 0 {
		t.Fatalf("expected warmup finished at 120s, got %+v", snap)
	}
	if snap.TotalBytes != 101000 {
		t.Fatalf("expected total_bytes=101000 (including OTA), got %d", snap.TotalBytes)
	}
	// 1000 / 120 * 86400 = 720000
	if snap.Estimated24hBytes != 720000 {
		t.Fatalf("expected estimated_24h_bytes=720000 (excluding OTA), got %d", snap.Estimated24hBytes)
	}

	// Aggregate should match c1 + c2
	store.RecordInbound("c2", 200, true)
	agg := store.GetAggregate()
	if agg.TrackedControllers != 2 {
		t.Fatalf("expected 2 tracked controllers, got %d", agg.TrackedControllers)
	}
	if agg.TotalBytes != 101200 {
		t.Fatalf("expected aggregate total 101200, got %d", agg.TotalBytes)
	}
	if agg.WarmingUp {
		t.Fatalf("expected aggregate WarmingUp=false since c1 is past warmup")
	}

	// ResetController resets c1 only
	store.ResetController("c1")
	snap1, _ := store.Get("c1")
	if snap1.TotalBytes != 0 || !snap1.WarmingUp {
		t.Fatalf("expected c1 reset to 0 and warming_up=true, got %+v", snap1)
	}
	snap2, _ := store.Get("c2")
	if snap2.TotalBytes != 200 {
		t.Fatalf("expected c2 untouched, got %d", snap2.TotalBytes)
	}

	// ResetAll clears all counters
	agg = store.ResetAll()
	if agg.TrackedControllers != 0 || agg.TotalBytes != 0 {
		t.Fatalf("expected empty aggregate after ResetAll, got %+v", agg)
	}
}
