package config

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseMDNSHost(t *testing.T) {
	t.Setenv("MDNS_HOST", "")
	if got := parseMDNSHost(); got != "" {
		t.Fatalf("expected empty when MDNS_HOST=\"\", got %q", got)
	}

	t.Setenv("MDNS_HOST", "auto")
	if got := parseMDNSHost(); got != "" {
		t.Fatalf("expected empty when MDNS_HOST=auto, got %q", got)
	}

	t.Setenv("MDNS_HOST", "ae.local.")
	if got := parseMDNSHost(); got != "ae" {
		t.Fatalf("expected ae when MDNS_HOST=ae.local., got %q", got)
	}

	t.Setenv("MDNS_HOST", "my-node")
	if got := parseMDNSHost(); got != "my-node" {
		t.Fatalf("expected my-node, got %q", got)
	}
}

func TestParseMDNSIfaces(t *testing.T) {
	t.Setenv("MDNS_IFACES", " en0 , , eth0 ")
	want := []string{"en0", "eth0"}
	if got := parseMDNSIfaces(); !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	for _, val := range []string{"", "   ", "auto", "AUTO"} {
		t.Setenv("MDNS_IFACES", val)
		if got := parseMDNSIfaces(); got != nil {
			t.Fatalf("expected nil for MDNS_IFACES=%q, got %v", val, got)
		}
	}
}

func TestLoadCloudDisabled(t *testing.T) {
	t.Setenv("CLOUD_URL", "")
	t.Setenv("CLOUD_TUNNEL_URL", "")
	cfg := Load()
	if !cfg.CloudDisabled {
		t.Fatalf("expected CloudDisabled=true when CLOUD_URL is empty")
	}

	t.Setenv("CLOUD_URL", "https://ae.kansoft.cloud")
	cfg = Load()
	if cfg.CloudDisabled {
		t.Fatalf("expected CloudDisabled=false when CLOUD_URL is set")
	}
	if cfg.CloudTLSInsecure {
		t.Fatalf("expected CloudTLSInsecure=false by default")
	}

	t.Setenv("CLOUD_TLS_INSECURE", "true")
	cfg = Load()
	if !cfg.CloudTLSInsecure {
		t.Fatalf("expected CloudTLSInsecure=true when CLOUD_TLS_INSECURE=true")
	}
}

func TestLoadServerIDAndDefaults(t *testing.T) {
	t.Setenv("SERVER_ID", "srv-custom-01")
	t.Setenv("NODE_NAME", "Custom Node")
	t.Setenv("MQTT_ADMIN_PASSWORD", "")
	cfg := Load()
	if cfg.ServerID != "" {
		t.Fatalf("expected empty ServerID when SERVER_ID env is set (always auto-generated), got %q", cfg.ServerID)
	}
	if cfg.NodeName != "Automation Engine" {
		t.Fatalf("expected fixed NodeName=%q, got %q", "Automation Engine", cfg.NodeName)
	}
	if cfg.MQTTAdminPassword != "Admin@123" {
		t.Fatalf("expected default MQTTAdminPassword=%q, got %q", "Admin@123", cfg.MQTTAdminPassword)
	}
}

func TestResolveDataDir(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "opt", "aenode")

	if got, want := resolveDataDir(base, ""), filepath.Join(base, "data"); got != want {
		t.Fatalf("empty raw: got %q, want %q", got, want)
	}
	if got, want := resolveDataDir(base, "custom"), filepath.Join(base, "custom"); got != want {
		t.Fatalf("relative raw: got %q, want %q", got, want)
	}
	abs := filepath.Join(string(filepath.Separator), "app", "data")
	if got := resolveDataDir(base, abs); got != abs {
		t.Fatalf("absolute raw: got %q, want %q", got, abs)
	}
}
