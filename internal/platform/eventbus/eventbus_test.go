package eventbus

import (
	"sync"
	"testing"
	"time"
)

func TestEventBusPublishSubscribe(t *testing.T) {
	bus := New()

	var wg sync.WaitGroup
	wg.Add(2)

	var received1, received2 any

	sub1 := bus.Subscribe("controller.status", func(ev Event) {
		received1 = ev.Payload
		wg.Done()
	})
	defer sub1.Unsubscribe()

	sub2 := bus.Subscribe("controller.*", func(ev Event) {
		received2 = ev.Payload
		wg.Done()
	})
	defer sub2.Unsubscribe()

	bus.Publish("controller.status", "online")

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for events")
	}

	if received1 != "online" || received2 != "online" {
		t.Fatalf("expected payload 'online', got %v, %v", received1, received2)
	}
}

func TestEventBusUnsubscribe(t *testing.T) {
	bus := New()
	called := false

	sub := bus.Subscribe("zone.updated", func(ev Event) {
		called = true
	})
	sub.Unsubscribe()

	bus.Publish("zone.updated", "data")
	time.Sleep(50 * time.Millisecond)

	if called {
		t.Fatal("expected handler not to be called after unsubscribe")
	}
}
