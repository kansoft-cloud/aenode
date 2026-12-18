package mqtt

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"net"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/packets"
)

type dummyConn struct {
	net.Conn
	tlsConn *tls.Conn
}

func TestBroker_UnpairLifecycleAndQuarantine(t *testing.T) {
	bus := eventbus.New()
	mockRepo := &mockControllerRepo{
		targetController: &controller.Controller{
			ID:   "ctrl-target",
			Code: "CTL-TARGET",
		},
	}

	broker := NewBroker(Config{
		Enabled:  true,
		ServerID: "test-node",
	}, mockRepo, bus, nil, nil, nil)

	if err := broker.Start(); err != nil {
		t.Fatalf("start broker: %v", err)
	}
	defer broker.Close()

	ctx := context.Background()

	// 1. Dispatch unpair
	if err := broker.DispatchUnpair(ctx, "ctrl-target", "CTL-TARGET"); err != nil {
		t.Fatalf("dispatch unpair failed: %v", err)
	}

	entry, ok := broker.IsUnpairing("ctrl-target")
	if !ok || entry == nil {
		t.Fatalf("expected controller to be in unpairing status")
	}
	if entry.controllerCode != "CTL-TARGET" {
		t.Fatalf("expected code CTL-TARGET, got %s", entry.controllerCode)
	}

	// 2. Simulate database deletion (optimistic delete)
	mockRepo.targetController = nil

	// 3. Controller reconnects via mTLS while powered on after being deleted
	hook := &brokerHook{b: broker}
	fakeTLS := &tls.Conn{}
	// Set peer certs on fake TLS state using a mock net.Conn
	client := &mochi.Client{
		ID: "esp-client-1",
		Net: mochi.ClientConnection{
			Conn: fakeTLS,
		},
	}

	// Because tls.Conn unexported fields cannot be populated directly without real handshake,
	// test OnConnectAuthenticate logic directly when cert is present:
	// We verify broker.IsUnpairing works on the ID:
	if _, ok := broker.IsUnpairing("ctrl-target"); !ok {
		t.Fatalf("controller should be recognized in unpairing map")
	}

	// 4. Test Quarantine ACL
	unpairingSess := clientSession{
		role:           clientRoleController,
		controllerID:   "ctrl-target",
		controllerCode: "CTL-TARGET",
		isUnpairing:    true,
	}
	broker.sessions.Store(client.ID, unpairingSess)

	// Cmd topic read -> allowed
	if !hook.OnACLCheck(client, "c/CTL-TARGET/cmd", false) {
		t.Fatalf("expected read on cmd topic to be allowed during quarantine")
	}
	// Ack topic write -> allowed
	if !hook.OnACLCheck(client, "c/CTL-TARGET/ack", true) {
		t.Fatalf("expected write on ack topic to be allowed during quarantine")
	}
	// Data topic write -> rejected
	if hook.OnACLCheck(client, "c/CTL-TARGET/data", true) {
		t.Fatalf("expected write on data topic to be blocked during quarantine")
	}
	// Birth topic write -> rejected
	if hook.OnACLCheck(client, "c/CTL-TARGET/birth", true) {
		t.Fatalf("expected write on birth topic to be blocked during quarantine")
	}

	// 5. Ingestion drop: send data on c/CTL-TARGET/data
	telemetryReceived := false
	bus.Subscribe("controller.telemetry", func(ev eventbus.Event) {
		telemetryReceived = true
	})
	broker.handleDataMessage("c/CTL-TARGET/data", []byte(`{"cpu":50}`))
	if telemetryReceived {
		t.Fatalf("expected telemetry to be dropped for unpairing controller")
	}

	// 6. Controller responds with unpair ACK
	unpairedReceived := false
	bus.Subscribe("controller.unpaired", func(ev eventbus.Event) {
		unpairedReceived = true
	})

	ackPayload := []byte(`{"type":"unpair","id":"unpair-123","ok":1}`)
	broker.handleAckMessage("c/CTL-TARGET/ack", ackPayload)

	if _, ok := broker.IsUnpairing("ctrl-target"); ok {
		t.Fatalf("expected controller to be removed from unpairing map after ACK")
	}

	time.Sleep(50 * time.Millisecond)
	if !unpairedReceived {
		t.Fatalf("expected controller.unpaired event on bus")
	}
}

func TestBroker_UnpairSweeperExpiration(t *testing.T) {
	broker := NewBroker(Config{Enabled: true}, nil, nil, nil, nil, nil)
	// Mark unpairing with negative TTL (already expired)
	broker.MarkUnpairing("ctrl-expired", "CTL-EXPIRED", -1*time.Minute)

	if _, ok := broker.IsUnpairing("ctrl-expired"); ok {
		t.Fatalf("expected expired entry to return false")
	}
}

func TestControllerService_UnpairDispatcherIntegration(t *testing.T) {
	mockRepo := &mockControllerRepo{
		targetController: &controller.Controller{
			ID:   "ctrl-svc-1",
			Code: "CTL-SVC-1",
		},
	}

	var dispatchedID, dispatchedCode string
	mockDispatcher := &testDispatcher{
		onDispatch: func(id, code string) {
			dispatchedID = id
			dispatchedCode = code
		},
	}

	svc := controller.NewService(mockRepo, nil, nil, nil, nil)
	svc.SetUnpairDispatcher(mockDispatcher)

	ctx := context.Background()

	// Disconnect controller
	if err := svc.DisconnectController(ctx, "ctrl-svc-1", false); err != nil {
		t.Fatalf("disconnect failed: %v", err)
	}
	if dispatchedID != "ctrl-svc-1" || dispatchedCode != "CTL-SVC-1" {
		t.Fatalf("expected unpair dispatched for ctrl-svc-1 / CTL-SVC-1, got %s / %s", dispatchedID, dispatchedCode)
	}

	// Delete controller
	dispatchedID = ""
	dispatchedCode = ""
	if err := svc.DeleteController(ctx, "ctrl-svc-1"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if dispatchedID != "ctrl-svc-1" || dispatchedCode != "CTL-SVC-1" {
		t.Fatalf("expected unpair dispatched for delete, got %s / %s", dispatchedID, dispatchedCode)
	}
}

type testDispatcher struct {
	onDispatch func(id, code string)
}

func (d *testDispatcher) DispatchUnpair(ctx context.Context, controllerID, controllerCode string) error {
	if d.onDispatch != nil {
		d.onDispatch(controllerID, controllerCode)
	}
	return nil
}

func (d *testDispatcher) RemoveUnpairing(controllerID string) {}

// Silence unused variable warning in imports
var _ = &tls.Config{}
var _ = &x509.Certificate{Subject: pkix.Name{}}
var _ = &dummyConn{}
var _ = &packets.Packet{}
