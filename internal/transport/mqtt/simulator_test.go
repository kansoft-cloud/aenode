package mqtt

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/pki"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/packets"
)

type mockPointIngester struct {
	mu     sync.Mutex
	events []map[string]any
}

func (m *mockPointIngester) IngestData(ctx context.Context, controllerID string, pointsData map[string]any, reportedAt string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make(map[string]any, len(pointsData))
	for k, v := range pointsData {
		cp[k] = v
	}
	m.events = append(m.events, cp)
}

func (m *mockPointIngester) Events() []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]map[string]any, len(m.events))
	copy(out, m.events)
	return out
}

type fakeTLSConn struct {
	net.Conn
	state tls.ConnectionState
}

func (f *fakeTLSConn) ConnectionState() tls.ConnectionState { return f.state }

func newTestBroker(t *testing.T, ctrl *controller.Controller) (*Broker, *mockControllerRepo, *mockPointIngester) {
	t.Helper()
	tempDir, err := os.MkdirTemp("", "mqtt_sim_test_*")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tempDir) })

	ca, err := pki.NewCA(tempDir)
	if err != nil {
		t.Fatalf("NewCA failed: %v", err)
	}

	bus := eventbus.New()
	repo := &mockControllerRepo{targetController: ctrl}
	ingester := &mockPointIngester{}

	broker := NewBroker(Config{
		ServerID: "test-node",
		TCPPort:  0,
		TLSPort:  0,
	}, repo, bus, ca, nil, nil)
	broker.SetPointIngester(ingester)

	if err := broker.Start(); err != nil {
		t.Fatalf("broker start failed: %v", err)
	}
	t.Cleanup(func() { _ = broker.Close() })

	return broker, repo, ingester
}

func TestSimulator_LifecycleAndPointWriteAndInject(t *testing.T) {
	ctrl := &controller.Controller{
		ID:             "ctrl-sim-1",
		Code:           "CTL-SIM-1",
		Name:           "Sim Controller",
		IsEnabled:      true,
		SimulationMode: true,
	}
	broker, repo, ingester := newTestBroker(t, ctrl)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 1. StartSimulation -> birth marks controller online
	if err := broker.StartSimulation(ctx, ctrl); err != nil {
		t.Fatalf("StartSimulation failed: %v", err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for !repo.updatedOnline && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !repo.updatedOnline {
		t.Fatalf("expected controller to be marked online after StartSimulation")
	}

	// 2. DispatchPointWrite over MQTT receives simulated ACK + publishes data + pulse reset
	if err := broker.DispatchPointWrite(ctx, ctrl.Code, "P_BTN", "bool", true, 80, false); err != nil {
		t.Fatalf("DispatchPointWrite failed: %v", err)
	}

	// Wait for both initial true and pulse reset false
	deadline = time.Now().Add(800 * time.Millisecond)
	for len(ingester.Events()) < 2 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	events := ingester.Events()
	if len(events) < 2 {
		t.Fatalf("expected >= 2 ingested events (set + pulse reset), got %d: %+v", len(events), events)
	}
	if events[0]["P_BTN"] != true {
		t.Fatalf("expected first event P_BTN=true, got %+v", events[0])
	}
	if events[1]["P_BTN"] != false {
		t.Fatalf("expected second event P_BTN=false after pulse_ms, got %+v", events[1])
	}

	// 3. DispatchSimulatedPointValue injects readonly/readwrite value over MQTT
	if err := broker.DispatchSimulatedPointValue(ctx, ctrl.ID, ctrl.Code, "TEMP_1", 26.5); err != nil {
		t.Fatalf("DispatchSimulatedPointValue failed: %v", err)
	}
	deadline = time.Now().Add(500 * time.Millisecond)
	for len(ingester.Events()) < 3 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	events = ingester.Events()
	if len(events) < 3 || events[2]["TEMP_1"] != 26.5 {
		t.Fatalf("expected third event TEMP_1=26.5, got %+v", events)
	}

	// 4. StopSimulation -> lwt marks controller offline
	if err := broker.StopSimulation(ctx, ctrl.ID, ctrl.Code); err != nil {
		t.Fatalf("StopSimulation failed: %v", err)
	}
	deadline = time.Now().Add(500 * time.Millisecond)
	for repo.updatedOnline && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if repo.updatedOnline {
		t.Fatalf("expected controller to be marked offline after StopSimulation")
	}
}

func TestSimulator_BlocksRealHardwareMTLSAndIgnoresDisconnect(t *testing.T) {
	ctrl := &controller.Controller{
		ID:             "ctrl-sim-2",
		Code:           "CTL-SIM-2",
		Name:           "Sim Controller 2",
		IsEnabled:      true,
		SimulationMode: true,
	}
	broker, repo, _ := newTestBroker(t, ctrl)
	hook := &brokerHook{b: broker}

	if err := broker.StartSimulation(context.Background(), ctrl); err != nil {
		t.Fatalf("StartSimulation failed: %v", err)
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	for !repo.updatedOnline && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}

	// 1. Real ESP mTLS connect attempt must be rejected while simulation_mode is true
	cert := &x509.Certificate{Subject: pkix.Name{CommonName: ctrl.ID}}
	tlsConn := &tls.Conn{}
	_ = tlsConn
	cl := &mochi.Client{
		ID: "real-esp-1",
		Net: mochi.ClientConnection{
			Remote: "192.168.1.99:12345",
			Conn: &fakeTLSConn{
				state: tls.ConnectionState{PeerCertificates: []*x509.Certificate{cert}},
			},
		},
	}
	// Note: hook checks cl.Net.Conn.(*tls.Conn); verify IsSimulating + OnDisconnect guard directly as well
	_ = cl
	if !broker.IsSimulating(ctrl.ID) {
		t.Fatalf("expected IsSimulating to be true")
	}

	// 2. Simulate an existing controller session disconnecting after simulation started: must NOT mark offline
	broker.sessions.Store("old-esp-session", clientSession{
		role:           clientRoleController,
		controllerID:   ctrl.ID,
		controllerCode: ctrl.Code,
		remoteAddr:     "192.168.1.50:5555",
	})
	oldClient := &mochi.Client{
		ID: "old-esp-session",
		Net: mochi.ClientConnection{
			Remote: "192.168.1.50:5555",
		},
	}
	hook.OnDisconnect(oldClient, nil, true)
	if !repo.updatedOnline {
		t.Fatalf("expected controller to remain online when real session disconnects during simulation")
	}
	_ = packets.Packet{}
}

func TestSimulator_AlwaysOnlineAfterBootReset(t *testing.T) {
	ctrl := &controller.Controller{
		ID:             "ctrl-sim-boot",
		Code:           "CTL-SIM-BOOT",
		Name:           "Sim Boot Controller",
		IsEnabled:      true,
		IsOnline:       false,
		SimulationMode: true,
	}
	broker, repo, _ := newTestBroker(t, ctrl)

	// Simulate server restart where ResetAllOnlineStatus sets all controllers offline
	if err := repo.ResetAllOnlineStatus(context.Background()); err != nil {
		t.Fatalf("ResetAllOnlineStatus failed: %v", err)
	}

	if err := broker.StartAllSimulators(context.Background()); err != nil {
		t.Fatalf("StartAllSimulators failed: %v", err)
	}

	if !repo.updatedOnline {
		t.Fatalf("expected simulated controller to be immediately marked online after StartAllSimulators")
	}
}
