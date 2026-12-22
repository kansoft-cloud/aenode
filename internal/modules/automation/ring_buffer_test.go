package automation

import (
	"fmt"
	"testing"
)

func TestRingBuffer(t *testing.T) {
	rb := NewRingBuffer(3)

	if rb.Count() != 0 {
		t.Fatalf("expected count 0, got %d", rb.Count())
	}

	rb.Add(ExecutionLog{ID: "1", AutomationName: "Rule 1"})
	rb.Add(ExecutionLog{ID: "2", AutomationName: "Rule 2"})

	if rb.Count() != 2 {
		t.Fatalf("expected count 2, got %d", rb.Count())
	}

	logs := rb.Snapshot(10)
	if len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(logs))
	}
	// Newest first
	if logs[0].ID != "2" || logs[1].ID != "1" {
		t.Errorf("expected [2, 1], got [%s, %s]", logs[0].ID, logs[1].ID)
	}

	// Add 3rd and 4th, capacity is 3 so 1 should be overwritten
	rb.Add(ExecutionLog{ID: "3", AutomationName: "Rule 3"})
	rb.Add(ExecutionLog{ID: "4", AutomationName: "Rule 4"})

	if rb.Count() != 3 {
		t.Fatalf("expected count 3, got %d", rb.Count())
	}

	logs = rb.Snapshot(10)
	if len(logs) != 3 {
		t.Fatalf("expected 3 logs, got %d", len(logs))
	}
	// Newest first: 4, 3, 2
	expected := []string{"4", "3", "2"}
	for i, exp := range expected {
		if logs[i].ID != exp {
			t.Errorf("at index %d expected %s, got %s", i, exp, logs[i].ID)
		}
	}

	// Limit parameter
	limitLogs := rb.Snapshot(2)
	if len(limitLogs) != 2 {
		t.Fatalf("expected 2 limited logs, got %d", len(limitLogs))
	}
	if limitLogs[0].ID != "4" || limitLogs[1].ID != "3" {
		t.Errorf("expected [4, 3], got [%s, %s]", limitLogs[0].ID, limitLogs[1].ID)
	}

	// Clear
	rb.Clear()
	if rb.Count() != 0 {
		t.Errorf("expected count 0 after clear, got %d", rb.Count())
	}
	if len(rb.Snapshot(10)) != 0 {
		t.Errorf("expected empty snapshot after clear")
	}
}

func TestRingBuffer_Concurrent(t *testing.T) {
	rb := NewRingBuffer(50)
	done := make(chan bool)

	for i := 0; i < 5; i++ {
		go func(w int) {
			for j := 0; j < 100; j++ {
				rb.Add(ExecutionLog{ID: fmt.Sprintf("%d-%d", w, j)})
				_ = rb.Snapshot(10)
			}
			done <- true
		}(i)
	}

	for i := 0; i < 5; i++ {
		<-done
	}

	if rb.Count() != 50 {
		t.Errorf("expected count 50, got %d", rb.Count())
	}
}

func TestRingBuffer_SnapshotCursorFiltered(t *testing.T) {
	rb := NewRingBuffer(10)
	rb.Add(ExecutionLog{ID: "01", AutomationName: "Pump Morning", Status: "fired"})
	rb.Add(ExecutionLog{ID: "02", AutomationName: "Fan Night", Status: "skipped"})
	rb.Add(ExecutionLog{ID: "03", AutomationName: "Pump Evening", Status: "error"})
	rb.Add(ExecutionLog{ID: "04", AutomationName: "Pump Auto", Status: "fired"})

	byStatus := rb.SnapshotCursorFiltered("", 10, LogFilter{Status: "fired"})
	if len(byStatus) != 2 || byStatus[0].ID != "04" || byStatus[1].ID != "01" {
		t.Fatalf("unexpected status filter result: %+v", byStatus)
	}

	bySearch := rb.SnapshotCursorFiltered("", 10, LogFilter{Search: "pump"})
	if len(bySearch) != 3 || bySearch[0].ID != "04" || bySearch[2].ID != "01" {
		t.Fatalf("unexpected search filter result: %+v", bySearch)
	}

	paged := rb.SnapshotCursorFiltered("04", 1, LogFilter{Search: "pump", Status: "fired"})
	if len(paged) != 1 || paged[0].ID != "01" {
		t.Fatalf("unexpected cursor+filter result: %+v", paged)
	}
}
