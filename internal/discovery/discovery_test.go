package discovery

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestParseProbeRequest(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantOk  bool
		reqID   string
		version int
	}{
		{
			name:    "valid version 1",
			input:   `{"protocol":"ae.discovery","version":1,"request_id":"req-123"}`,
			wantOk:  true,
			reqID:   "req-123",
			version: 1,
		},
		{
			name:    "valid version 2",
			input:   `{"protocol":"ae.discovery","version":2,"request_id":"req-456"}`,
			wantOk:  true,
			reqID:   "req-456",
			version: 2,
		},
		{
			name:   "invalid protocol",
			input:  `{"protocol":"unknown","version":2,"request_id":"req-789"}`,
			wantOk: false,
		},
		{
			name:   "unsupported version",
			input:  `{"protocol":"ae.discovery","version":99,"request_id":"req-99"}`,
			wantOk: false,
		},
		{
			name:   "invalid json",
			input:  `not-json`,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probe, ok := parseProbeRequest([]byte(tt.input))
			if ok != tt.wantOk {
				t.Fatalf("expected ok=%v, got %v", tt.wantOk, ok)
			}
			if ok {
				if probe.RequestID != tt.reqID {
					t.Errorf("expected request_id=%s, got %s", tt.reqID, probe.RequestID)
				}
				if probe.Version != tt.version {
					t.Errorf("expected version=%d, got %d", tt.version, probe.Version)
				}
			}
		})
	}
}

func TestDiscoveryUDPResponse(t *testing.T) {
	// Find available UDP port
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to find free udp port: %v", err)
	}
	port := pc.LocalAddr().(*net.UDPAddr).Port
	_ = pc.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := NewServer(Config{
		NodeName: "Test Node",
		ServerID: "test-node-123",
		HTTPPort: 8080,
		UDPPort:  port,
	}, nil)

	go func() {
		_ = srv.Start(ctx)
	}()

	time.Sleep(100 * time.Millisecond)

	// Send probe from client socket
	clientConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatalf("failed to create client udp socket: %v", err)
	}
	defer clientConn.Close()

	probeMsg := map[string]any{
		"protocol":   "ae.discovery",
		"version":    2,
		"request_id": "probe-client-1",
	}
	probeBytes, _ := json.Marshal(probeMsg)

	targetAddr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: port}
	_, err = clientConn.WriteToUDP(probeBytes, targetAddr)
	if err != nil {
		t.Fatalf("failed to send probe: %v", err)
	}

	_ = clientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 2048)
	n, _, err := clientConn.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("timeout or failed reading discovery response: %v", err)
	}

	var ann Announcement
	if err := json.Unmarshal(buf[:n], &ann); err != nil {
		t.Fatalf("failed to decode announcement: %v, raw: %s", err, string(buf[:n]))
	}

	if ann.Protocol != ProtocolName {
		t.Errorf("expected protocol %s, got %s", ProtocolName, ann.Protocol)
	}
	if ann.RequestID != "probe-client-1" {
		t.Errorf("expected request_id probe-client-1, got %s", ann.RequestID)
	}
	if ann.ServerID != "test-node-123" {
		t.Errorf("expected server_id test-node-123, got %s", ann.ServerID)
	}
	if ann.Port != 8080 {
		t.Errorf("expected port 8080, got %d", ann.Port)
	}
	if ann.Name != "Test Node" {
		t.Errorf("expected name 'Test Node', got %s", ann.Name)
	}
}

func TestIsVirtualInterfaceName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"en0", false},
		{"eth0", false},
		{"enp3s0", false},
		{"wlan0", false},
		{"Ethernet", false},
		{"Wi-Fi", false},
		{"utun3", true},
		{"docker0", true},
		{"veth1234", true},
		{"br-abc123", true},
		{"bridge0", true},
		{"bridge100", true},
		{"virbr0", true},
		{"tailscale0", true},
		{"wg0", true},
		{"lo0", true},
		{"awdl0", true},
		{"vEthernet (WSL)", true},
		{"VMware Network Adapter VMnet1", true},
		{"VirtualBox Host-Only Network", true},
		{"ZeroTier One [abc]", true},
	}

	for _, tt := range tests {
		if got := isVirtualInterfaceName(tt.name); got != tt.want {
			t.Errorf("isVirtualInterfaceName(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
