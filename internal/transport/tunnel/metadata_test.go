package tunnel

import (
	"encoding/json"
	"testing"
)

func TestBuildHostMetadata(t *testing.T) {
	cfg := Config{
		ServerID: "srv-123",
		NodeName: "TestNode",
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

	if frame.Data.Host.ServerID != "srv-123" {
		t.Fatalf("expected server ID 'srv-123', got '%s'", frame.Data.Host.ServerID)
	}

	if frame.Data.Version != "v1.2.3" {
		t.Fatalf("expected version 'v1.2.3', got '%s'", frame.Data.Version)
	}
}
