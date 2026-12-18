package metrics

import (
	"testing"
)

func TestEvaluator(t *testing.T) {
	ev := NewEvaluator()

	// 1. Normal state
	h := ev.Evaluate(25.0, 40.0, 30.0, 3600*3)
	if h.Score < 80 {
		t.Fatalf("expected healthy score >= 80, got %d", h.Score)
	}
	if h.Status != "excellent" && h.Status != "stable" {
		t.Fatalf("expected excellent or stable, got %s", h.Status)
	}

	// 2. High resource state
	hCritical := ev.Evaluate(98.0, 96.0, 95.0, 100)
	if hCritical.Score > 50 {
		t.Fatalf("expected degraded or critical score <= 50, got %d", hCritical.Score)
	}
	if hCritical.Status != "critical" && hCritical.Status != "degraded" {
		t.Fatalf("expected critical/degraded status, got %s", hCritical.Status)
	}
}
