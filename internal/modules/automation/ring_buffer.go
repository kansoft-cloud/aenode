package automation

import (
	"strings"
	"sync"
)

type LogFilter struct {
	Status string
	Search string
}

type RingBuffer struct {
	mu       sync.RWMutex
	capacity int
	items    []ExecutionLog
	head     int
	count    int
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = 200
	}
	return &RingBuffer{
		capacity: capacity,
		items:    make([]ExecutionLog, capacity),
	}
}

func (r *RingBuffer) Add(log ExecutionLog) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[r.head] = log
	r.head = (r.head + 1) % r.capacity
	if r.count < r.capacity {
		r.count++
	}
}

// Snapshot returns newest logs first up to limit.
func (r *RingBuffer) Snapshot(limit int) []ExecutionLog {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.count == 0 {
		return []ExecutionLog{}
	}

	total := r.count
	if limit > 0 && limit < total {
		total = limit
	}

	result := make([]ExecutionLog, total)
	for i := 0; i < total; i++ {
		// Newest is at (head - 1 - i + capacity) % capacity
		idx := (r.head - 1 - i + r.capacity) % r.capacity
		result[i] = r.items[idx]
	}

	return result
}

// SnapshotCursor returns newest logs first with id < cursor, up to limit.
func (r *RingBuffer) SnapshotCursor(cursor string, limit int) []ExecutionLog {
	return r.SnapshotCursorFiltered(cursor, limit, LogFilter{})
}

// SnapshotCursorFiltered returns newest logs matching filter with id < cursor, up to limit.
func (r *RingBuffer) SnapshotCursorFiltered(cursor string, limit int, filter LogFilter) []ExecutionLog {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.count == 0 {
		return []ExecutionLog{}
	}

	status := strings.TrimSpace(filter.Status)
	search := strings.ToLower(strings.TrimSpace(filter.Search))

	result := make([]ExecutionLog, 0, min(r.count, limit))
	for i := 0; i < r.count; i++ {
		idx := (r.head - 1 - i + r.capacity) % r.capacity
		item := r.items[idx]
		if cursor != "" && item.ID >= cursor {
			continue
		}
		if status != "" && !strings.EqualFold(item.Status, status) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(item.AutomationName), search) {
			continue
		}
		result = append(result, item)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result
}

func (r *RingBuffer) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items = make([]ExecutionLog, r.capacity)
	r.head = 0
	r.count = 0
}

func (r *RingBuffer) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.count
}
