package mqtt

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/pki"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/packets"
)

type mockControllerRepo struct {
	controller.Repository
	updatedOnline    bool
	targetController *controller.Controller
}

func (m *mockControllerRepo) GetControllerByCode(ctx context.Context, code string) (*controller.Controller, error) {
	if m.targetController != nil && m.targetController.Code == code {
		return m.targetController, nil
	}
	return nil, controller.ErrControllerNotFound
}

func (m *mockControllerRepo) GetControllerByID(ctx context.Context, id string) (*controller.Controller, error) {
	if m.targetController != nil && m.targetController.ID == id {
		return m.targetController, nil
	}
	return nil, controller.ErrControllerNotFound
}

func (m *mockControllerRepo) UpdateController(ctx context.Context, c *controller.Controller) error {
	m.targetController = c
	return nil
}

func (m *mockControllerRepo) UpdateOnlineStatus(ctx context.Context, id string, isOnline bool, lastSeenAt string) error {
	m.updatedOnline = isOnline
	return nil
}

func (m *mockControllerRepo) DeleteConnectionByControllerID(ctx context.Context, id string) error {
	return nil
}

func (m *mockControllerRepo) DeleteController(ctx context.Context, id string) error {
	return nil
}

func (m *mockControllerRepo) GetControllerConfig(ctx context.Context, controllerID string) (*controller.ControllerConfig, error) {
	return nil, controller.ErrConfigNotFound
}

func (m *mockControllerRepo) ResetAllOnlineStatus(ctx context.Context) error {
	m.updatedOnline = false
	if m.targetController != nil {
		m.targetController.IsOnline = false
	}
	return nil
}

func (m *mockControllerRepo) ListSimulationControllers(ctx context.Context) ([]*controller.Controller, error) {
	if m.targetController != nil && m.targetController.SimulationMode && m.targetController.IsEnabled {
		return []*controller.Controller{m.targetController}, nil
	}
	return nil, nil
}

func TestMQTTBroker_DataAndLifecycle(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "mqtt_test_pki_*")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ca, err := pki.NewCA(tempDir)
	if err != nil {
		t.Fatalf("NewCA failed: %v", err)
	}

	bus := eventbus.New()
	mockRepo := &mockControllerRepo{
		targetController: &controller.Controller{
			ID:   "ctrl-123",
			Code: "CTL-001",
		},
	}

	broker := NewBroker(Config{
		ServerID: "test-node",
		TCPPort:  0, // no open ports in unit test
		TLSPort:  0,
	}, mockRepo, bus, ca, nil, nil)

	if err := broker.Start(); err != nil {
		t.Fatalf("broker start failed: %v", err)
	}
	defer broker.Close()

	// 1. Birth message sets online status and saves metadata
	birthPayload := []byte(`{"firmware":"v1.0.0","ip":"192.168.1.50","mac":"AA:BB:CC:DD:EE:FF","hardware_rev":"esp32s3"}`)
	err = broker.server.Publish("c/CTL-001/birth", birthPayload, false, 0)
	if err != nil {
		t.Fatalf("publish birth failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if !mockRepo.updatedOnline {
		t.Fatalf("expected controller online after birth")
	}
	if mockRepo.targetController.Metadata == nil {
		t.Fatalf("expected controller metadata to be updated")
	}

	// 2. Data telemetry publish
	payload := []byte(`{"s":1,"m":{"cpu":12.5,"tp":45.2}}`)
	err = broker.server.Publish("c/CTL-001/data", payload, false, 0)
	if err != nil {
		t.Fatalf("publish data failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 3. Test LWT
	lwtPayload := []byte(`{"on":0}`)
	err = broker.server.Publish("c/CTL-001/lwt", lwtPayload, false, 0)
	if err != nil {
		t.Fatalf("publish lwt failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if mockRepo.updatedOnline {
		t.Fatalf("expected controller offline after LWT")
	}
}

func TestMQTTBroker_AuthAndACL(t *testing.T) {
	mockRepo := &mockControllerRepo{
		targetController: &controller.Controller{
			ID:   "ctrl-valid",
			Code: "CTL-999",
		},
	}

	broker := NewBroker(Config{
		ServerID:      "test-node",
		AdminUsername: "admin",
		AdminPassword: "admin_secret_password",
	}, mockRepo, nil, nil, nil, nil)

	hook := &brokerHook{b: broker}

	// 1. Admin login with correct credentials -> success
	adminClient := &mochi.Client{ID: "admin-client-1"}
	adminPacket := packets.Packet{
		Connect: packets.ConnectParams{
			Username: []byte("admin"),
			Password: []byte("admin_secret_password"),
		},
	}
	if !hook.OnConnectAuthenticate(adminClient, adminPacket) {
		t.Fatalf("expected admin authentication to succeed")
	}

	// Admin ACL check on any topic -> allowed
	if !hook.OnACLCheck(adminClient, "c/CTL-001/data", true) {
		t.Fatalf("expected admin write to any controller topic to be allowed")
	}
	if !hook.OnACLCheck(adminClient, "#", false) {
		t.Fatalf("expected admin subscribe to # to be allowed")
	}

	// 2. Client login with invalid credentials -> rejected
	badClient := &mochi.Client{ID: "attacker-client"}
	badPacket := packets.Packet{
		Connect: packets.ConnectParams{
			Username: []byte("admin"),
			Password: []byte("wrong_password"),
		},
	}
	if hook.OnConnectAuthenticate(badClient, badPacket) {
		t.Fatalf("expected attacker authentication to fail")
	}
	if hook.OnACLCheck(badClient, "c/CTL-999/data", true) {
		t.Fatalf("expected unauthenticated client ACL check to fail")
	}

	// 3. Controller session and ACL checks
	ctrlClient := &mochi.Client{ID: "ctrl-client-1"}
	broker.sessions.Store(ctrlClient.ID, clientSession{
		role:           clientRoleController,
		controllerID:   "ctrl-valid",
		controllerCode: "CTL-999",
	})

	// Allowed own topic
	if !hook.OnACLCheck(ctrlClient, "c/CTL-999/data", true) {
		t.Fatalf("expected controller write to own topic to be allowed")
	}
	if !hook.OnACLCheck(ctrlClient, "c/CTL-999/cmd", false) {
		t.Fatalf("expected controller read from own topic to be allowed")
	}

	// Denied other controller's topic or global wildcard
	if hook.OnACLCheck(ctrlClient, "c/CTL-OTHER/data", true) {
		t.Fatalf("expected controller write to other topic to be rejected")
	}
	if hook.OnACLCheck(ctrlClient, "#", false) {
		t.Fatalf("expected controller read # wildcard to be rejected")
	}

	// 4. OnDisconnect cleans up session
	hook.OnDisconnect(adminClient, nil, false)
	if _, ok := broker.sessions.Load(adminClient.ID); ok {
		t.Fatalf("expected admin session removed on disconnect")
	}

	hook.OnDisconnect(ctrlClient, nil, false)
	if _, ok := broker.sessions.Load(ctrlClient.ID); ok {
		t.Fatalf("expected controller session removed on disconnect")
	}
}

func TestMQTTBroker_DisconnectRemoteMismatch(t *testing.T) {
	mockRepo := &mockControllerRepo{
		targetController: &controller.Controller{
			ID:   "ctrl-123",
			Code: "CTL-001",
		},
		updatedOnline: true,
	}

	broker := NewBroker(Config{}, mockRepo, nil, nil, nil, nil)
	hook := &brokerHook{b: broker}

	broker.sessions.Store("ctrl-client-1", clientSession{
		role:           clientRoleController,
		controllerID:   "ctrl-123",
		controllerCode: "CTL-001",
		remoteAddr:     "192.168.100.102:55201",
	})

	oldClient := &mochi.Client{ID: "ctrl-client-1"}
	oldClient.Net.Remote = "192.168.100.102:62974"

	hook.OnDisconnect(oldClient, nil, false)

	if _, ok := broker.sessions.Load("ctrl-client-1"); !ok {
		t.Fatalf("expected session to be preserved when remote address does not match")
	}
	if !mockRepo.updatedOnline {
		t.Fatalf("expected controller to remain online")
	}

	activeClient := &mochi.Client{ID: "ctrl-client-1"}
	activeClient.Net.Remote = "192.168.100.102:55201"

	hook.OnDisconnect(activeClient, nil, false)

	if _, ok := broker.sessions.Load("ctrl-client-1"); ok {
		t.Fatalf("expected session to be deleted when remote address matches")
	}
	if mockRepo.updatedOnline {
		t.Fatalf("expected controller to be marked offline")
	}
}

func TestMQTTBroker_DispatchPointWriteAndSetTestMode(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "mqtt_test_pw_*")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ca, err := pki.NewCA(tempDir)
	if err != nil {
		t.Fatalf("NewCA failed: %v", err)
	}

	bus := eventbus.New()
	mockRepo := &mockControllerRepo{
		targetController: &controller.Controller{
			ID:   "ctrl-123",
			Code: "CTL-001",
		},
	}

	broker := NewBroker(Config{
		ServerID: "test-node",
		TCPPort:  0,
		TLSPort:  0,
	}, mockRepo, bus, ca, nil, nil)

	if err := broker.Start(); err != nil {
		t.Fatalf("broker start failed: %v", err)
	}
	defer broker.Close()

	var receivedTopic string
	var receivedPayload map[string]any

	_ = broker.server.Subscribe("c/+/cmd", 1, func(cl *mochi.Client, sub packets.Subscription, pk packets.Packet) {
		receivedTopic = pk.TopicName
		_ = json.Unmarshal(pk.Payload, &receivedPayload)

		// Auto-reply ACK if it is point_write
		if cmdType, _ := receivedPayload["type"].(string); cmdType == "point_write" {
			cmdID, _ := receivedPayload["id"].(string)
			ackPayload, _ := json.Marshal(map[string]any{
				"i":  cmdID,
				"ok": 1,
			})
			_ = broker.server.Publish("c/CTL-001/ack", ackPayload, false, 0)
		}
	})

	// 1. Test DispatchPointWrite
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = broker.DispatchPointWrite(ctx, "CTL-001", "P01", "bool", true, 2000, false)
	if err != nil {
		t.Fatalf("DispatchPointWrite failed: %v", err)
	}

	if receivedTopic != "c/CTL-001/cmd" {
		t.Fatalf("expected topic c/CTL-001/cmd, got %s", receivedTopic)
	}
	if receivedPayload["type"] != "point_write" {
		t.Fatalf("expected type point_write, got %v", receivedPayload["type"])
	}

	// Verify nested payload.set, pulse_ms, and reset exist
	payloadMap, ok := receivedPayload["payload"].(map[string]any)
	if !ok || payloadMap["set"] == nil {
		t.Fatalf("expected nested payload.set in message, got %v", receivedPayload["payload"])
	}
	setInPayload, _ := payloadMap["set"].(map[string]any)
	if setInPayload["P01"] != true {
		t.Fatalf("expected P01=true in payload.set, got %v", setInPayload)
	}
	pulseInPayload, _ := payloadMap["pulse_ms"].(map[string]any)
	if pulseInPayload["P01"] != float64(2000) && pulseInPayload["P01"] != uint32(2000) {
		t.Fatalf("expected P01=2000 in payload.pulse_ms, got %v", pulseInPayload)
	}
	resetInPayload, _ := payloadMap["reset"].(map[string]any)
	if resetInPayload["P01"] != false {
		t.Fatalf("expected P01=false in payload.reset, got %v", resetInPayload)
	}

	// 2. Test DispatchSetTestMode
	err = broker.DispatchSetTestMode(ctx, "CTL-001", true)
	if err != nil {
		t.Fatalf("DispatchSetTestMode failed: %v", err)
	}

	if receivedPayload["type"] != "set_test_mode" {
		t.Fatalf("expected type set_test_mode, got %v", receivedPayload["type"])
	}
	testModePayload, ok := receivedPayload["payload"].(map[string]any)
	if !ok || testModePayload["enabled"] != true {
		t.Fatalf("expected enabled=true in set_test_mode payload, got %v", testModePayload)
	}
}
