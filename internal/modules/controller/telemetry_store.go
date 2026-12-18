package controller

import "sync"

// TelemetrySnapshot holds the latest in-memory telemetry for a connected controller.
type TelemetrySnapshot struct {
	ControllerID   string `json:"controller_id"`
	ControllerCode string `json:"controller_code"`
	Metrics        any    `json:"metrics"`
	LastSeenAt     string `json:"last_seen_at"`
}

// TelemetryStore caches the latest telemetry of online controllers in RAM.
type TelemetryStore struct {
	mu    sync.RWMutex
	items map[string]*TelemetrySnapshot
}

func NewTelemetryStore() *TelemetryStore {
	return &TelemetryStore{
		items: make(map[string]*TelemetrySnapshot),
	}
}

func (s *TelemetryStore) Record(controllerID, controllerCode string, metrics any, lastSeenAt string) {
	if controllerID == "" {
		return
	}
	s.mu.Lock()
	s.items[controllerID] = &TelemetrySnapshot{
		ControllerID:   controllerID,
		ControllerCode: controllerCode,
		Metrics:        metrics,
		LastSeenAt:     lastSeenAt,
	}
	s.mu.Unlock()
}

func (s *TelemetryStore) Delete(controllerID string) {
	if controllerID == "" {
		return
	}
	s.mu.Lock()
	delete(s.items, controllerID)
	s.mu.Unlock()
}

func (s *TelemetryStore) Get(controllerID string) (*TelemetrySnapshot, bool) {
	s.mu.RLock()
	snap, ok := s.items[controllerID]
	s.mu.RUnlock()
	return snap, ok
}

func (s *TelemetryStore) GetAll() []*TelemetrySnapshot {
	s.mu.RLock()
	out := make([]*TelemetrySnapshot, 0, len(s.items))
	for _, snap := range s.items {
		out = append(out, snap)
	}
	s.mu.RUnlock()
	return out
}
