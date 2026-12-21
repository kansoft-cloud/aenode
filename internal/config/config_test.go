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

func TestParseCSVEnv(t *testing.T) {
	t.Setenv("MDNS_IFACES", " en0 , , eth0 ")
	want := []string{"en0", "eth0"}
	if got := parseCSVEnv("MDNS_IFACES"); !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	t.Setenv("MDNS_IFACES", "   ")
	if got := parseCSVEnv("MDNS_IFACES"); got != nil {
		t.Fatalf("expected nil, got %v", got)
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

func TestLoadServerID(t *testing.T) {
	t.Setenv("SERVER_ID", "")
	cfg := Load()
	if cfg.ServerID != "" {
		t.Fatalf("expected empty ServerID when SERVER_ID env is unset, got %q", cfg.ServerID)
	}

	t.Setenv("SERVER_ID", "srv-custom-01")
	cfg = Load()
	if cfg.ServerID != "srv-custom-01" {
		t.Fatalf("expected ServerID=srv-custom-01, got %q", cfg.ServerID)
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
