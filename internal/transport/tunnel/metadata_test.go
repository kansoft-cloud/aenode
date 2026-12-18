package tunnel

import (
	"encoding/json"
	"testing"
)

func TestBuildHostMetadata(t *testing.T) {
	cfg := Config{
		ServerID:  "srv-123",
		MachineID: "mach-456",
		NodeName:  "TestNode",
	}

	raw := BuildHostMetadata(cfg, "v1.2.3")
	if len(raw) == 0 {
		t.Fatal("expected non-empty metadata frame")
	}

	var frame struct {
		Type string              `json:"type"`
		Data NodeMetadataPayload `json:"data"`
	}

	if err := json.Unmarshal(raw, &frame); err != nil {
		t.Fatalf("unmarshal metadata frame failed: %v", err)
	}

	if frame.Type != "metadata" {
		t.Fatalf("expected type 'metadata', got '%s'", frame.Type)
	}

	if frame.Data.OS.Name == "" {
		t.Fatal("expected OS name to be non-empty")
	}

	if frame.Data.CPU.Threads <= 0 {
		t.Fatalf("expected threads > 0, got %d", frame.Data.CPU.Threads)
	}

	if frame.Data.Host.MachineID != "mach-456" {
		t.Fatalf("expected machine ID 'mach-456', got '%s'", frame.Data.Host.MachineID)
	}

	if frame.Data.Version != "v1.2.3" {
		t.Fatalf("expected version 'v1.2.3', got '%s'", frame.Data.Version)
	}
}
