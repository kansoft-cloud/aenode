package controller

import (
	"context"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type mockPresenceRepo struct {
	Repository
	lastID       string
	lastOnline   bool
	lastSeenAt   string
	updateCalled bool
}

func (m *mockPresenceRepo) UpdateOnlineStatus(ctx context.Context, id string, isOnline bool, lastSeenAt string) error {
	m.lastID = id
	m.lastOnline = isOnline
	m.lastSeenAt = lastSeenAt
	m.updateCalled = true
	return nil
}

func TestPresenceWorker_SweepAndHeartbeat(t *testing.T) {
	repo := &mockPresenceRepo{}
	bus := eventbus.New()

	statusCh := make(chan map[string]any, 10)
	bus.Subscribe("controller.status", func(ev eventbus.Event) {
		if payload, ok := ev.Payload.(map[string]any); ok {
			statusCh <- payload
		}
	})

	timeout := 100 * time.Millisecond
	worker := NewPresenceWorker(repo, bus, timeout, nil)
	worker.sweepInterval = 20 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go worker.Start(ctx)
	defer worker.Stop()

	// 1. Record initial heartbeat
	worker.RecordHeartbeat("ctrl-1", "CTL-001")

	// 2. Before timeout -> should not be swept
	time.Sleep(40 * time.Millisecond)
	if repo.updateCalled {
		t.Fatalf("expected controller not to be swept yet")
	}

	// 3. Keep heartbeat alive
	worker.RecordHeartbeat("ctrl-1", "CTL-001")
	time.Sleep(50 * time.Millisecond)
	if repo.updateCalled {
		t.Fatalf("expected controller to stay alive with fresh heartbeat")
	}

	// 4. Wait for timeout expiration (exceeding 100ms)
	time.Sleep(150 * time.Millisecond)

	if !repo.updateCalled {
		t.Fatalf("expected controller to be marked offline after timeout")
	}
	if repo.lastID != "ctrl-1" || repo.lastOnline != false {
		t.Fatalf("expected ctrl-1 to be offline, got id=%s online=%v", repo.lastID, repo.lastOnline)
	}

	select {
	case ev := <-statusCh:
		if ev["controller_id"] != "ctrl-1" || ev["is_online"] != false {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout waiting for controller.status event")
	}
}

func TestPresenceWorker_MarkOffline(t *testing.T) {
	repo := &mockPresenceRepo{}
	worker := NewPresenceWorker(repo, nil, 50*time.Millisecond, nil)

	worker.RecordHeartbeat("ctrl-2", "CTL-002")
	worker.MarkOffline("ctrl-2", "CTL-002")

	// Sweep should find nothing
	worker.sweep(context.Background())
	if repo.updateCalled {
		t.Fatalf("expected controller not to be swept after explicit MarkOffline")
	}
}

func TestPresenceWorker_EvictsTelemetryStore(t *testing.T) {
	repo := &mockPresenceRepo{}
	bus := eventbus.New()
	store := NewTelemetryStore()
	worker := NewPresenceWorker(repo, bus, 30*time.Millisecond, nil)
	worker.SetTelemetryStore(store)

	worker.RecordHeartbeat("ctrl-1", "CTL-001")
	store.Record("ctrl-1", "CTL-001", map[string]any{"cpu": 42}, "2026-12-14T00:00:00Z")
	if _, ok := store.Get("ctrl-1"); !ok {
		t.Fatalf("expected telemetry snapshot in RAM cache")
	}

	time.Sleep(45 * time.Millisecond)
	worker.sweep(context.Background())

	if _, ok := store.Get("ctrl-1"); ok {
		t.Fatalf("expected telemetry snapshot to be evicted when controller goes offline")
	}

	store.Record("ctrl-2", "CTL-002", map[string]any{"cpu": 10}, "2026-12-14T00:00:00Z")
	worker.MarkOffline("ctrl-2", "CTL-002")
	if _, ok := store.Get("ctrl-2"); ok {
		t.Fatalf("expected telemetry snapshot to be evicted on explicit MarkOffline")
	}
}

func TestPresenceWorker_LastSeenAt(t *testing.T) {
	repo := &mockPresenceRepo{}
	worker := NewPresenceWorker(repo, nil, 50*time.Millisecond, nil)

	if _, ok := worker.LastSeenAt("ctrl-3"); ok {
		t.Fatalf("expected no lastSeenAt before heartbeat")
	}

	worker.RecordHeartbeat("ctrl-3", "CTL-003")
	ts, ok := worker.LastSeenAt("ctrl-3")
	if !ok || ts == "" {
		t.Fatalf("expected valid lastSeenAt after heartbeat, got ok=%v ts=%q", ok, ts)
	}

	worker.MarkOffline("ctrl-3", "CTL-003")
	if _, ok := worker.LastSeenAt("ctrl-3"); ok {
		t.Fatalf("expected lastSeenAt cleared after MarkOffline")
	}
}
