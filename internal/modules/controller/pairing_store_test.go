package controller

import (
	"context"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

func TestPairingStore_HeartbeatTimeout(t *testing.T) {
	store := NewPairingStore()
	defer store.Close()

	req, err := store.Create("esp-test-device", "AA:BB:CC:DD:EE:FF", "1.0.0", "v1", "127.0.0.1")
	if err != nil {
		t.Fatalf("failed to create pairing request: %v", err)
	}

	// Should be listed initially
	list := store.ListPending()
	if len(list) != 1 || list[0].DeviceID != "esp-test-device" {
		t.Fatalf("expected 1 pending item, got %d", len(list))
	}

	// Artificially age the heartbeat past PairingHeartbeatTimeout
	store.mu.Lock()
	req.LastSeenAt = time.Now().UTC().Add(-(PairingHeartbeatTimeout + 5*time.Second))
	store.mu.Unlock()

	// ListPending should immediately filter it out
	listAfter := store.ListPending()
	if len(listAfter) != 0 {
		t.Fatalf("expected 0 pending items after heartbeat timeout, got %d", len(listAfter))
	}

	// Touch should revive/refresh LastSeenAt
	store.Touch(req.ID)
	listRevived := store.ListPending()
	if len(listRevived) != 1 {
		t.Fatalf("expected 1 pending item after touch, got %d", len(listRevived))
	}
}

func TestService_PairingEvents(t *testing.T) {
	store := NewPairingStore()
	defer store.Close()

	bus := eventbus.New()
	events := make(chan eventbus.Event, 8)
	bus.Subscribe("controller.pairing", func(ev eventbus.Event) {
		events <- ev
	})

	svc := NewService(nil, nil, store, nil, nil)
	svc.SetBus(bus)

	req, err := svc.CreatePairingRequest(context.Background(), "esp-1", "AA:BB:CC:DD:EE:FF", "1.0.0", "rev1", "192.168.1.50")
	if err != nil {
		t.Fatalf("create pairing failed: %v", err)
	}

	select {
	case ev := <-events:
		payload := ev.Payload.(map[string]any)
		if payload["action"] != "created" {
			t.Fatalf("expected action created, got %v", payload["action"])
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for created event")
	}

	if err := svc.CancelPairing(context.Background(), req.ID, req.Ticket); err != nil {
		t.Fatalf("cancel pairing failed: %v", err)
	}

	select {
	case ev := <-events:
		payload := ev.Payload.(map[string]any)
		if payload["action"] != "cancelled" {
			t.Fatalf("expected action cancelled, got %v", payload["action"])
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for cancelled event")
	}
}
