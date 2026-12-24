package iopoint

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type PointState struct {
	Value        any    `json:"value"`
	ReportedAt   string `json:"reported_at"`
	ControllerID string `json:"-"`
}

type RuntimeStore struct {
	mu              sync.RWMutex
	states          map[string]PointState          // point_id -> state
	idsByController map[string]map[string]struct{} // controller_id -> set[point_id]

	metaMu         sync.RWMutex
	metaByCtrlCode map[string]*IOPoint // controllerID + "\x00" + code -> metadata

	dirtyMu       sync.Mutex
	dirtyDB       map[string]PointValueUpdate
	workerStarted atomic.Bool
	startOnce     sync.Once
	closeOnce     sync.Once
	stopCh        chan struct{}
	doneCh        chan struct{}

	repo Repository
	bus  *eventbus.Bus
}

func NewRuntimeStore(repo Repository, bus *eventbus.Bus) *RuntimeStore {
	return &RuntimeStore{
		states:          make(map[string]PointState),
		idsByController: make(map[string]map[string]struct{}),
		metaByCtrlCode:  make(map[string]*IOPoint),
		dirtyDB:         make(map[string]PointValueUpdate),
		repo:            repo,
		bus:             bus,
	}
}

func metaKey(controllerID, code string) string {
	return controllerID + "\x00" + code
}

func (s *RuntimeStore) StartFlushWorker(interval time.Duration) {
	if interval <= 0 {
		interval = 1500 * time.Millisecond
	}
	s.startOnce.Do(func() {
		s.stopCh = make(chan struct{})
		s.doneCh = make(chan struct{})
		s.workerStarted.Store(true)

		go func() {
			defer close(s.doneCh)
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-s.stopCh:
					s.FlushDirty(context.Background())
					return
				case <-ticker.C:
					s.FlushDirty(context.Background())
				}
			}
		}()
	})
}

func (s *RuntimeStore) FlushDirty(ctx context.Context) {
	if s.repo == nil {
		return
	}
	s.dirtyMu.Lock()
	if len(s.dirtyDB) == 0 {
		s.dirtyMu.Unlock()
		return
	}
	batch := make([]PointValueUpdate, 0, len(s.dirtyDB))
	for _, u := range s.dirtyDB {
		batch = append(batch, u)
	}
	s.dirtyDB = make(map[string]PointValueUpdate)
	s.dirtyMu.Unlock()

	if err := s.repo.BatchUpdateValues(ctx, batch); err != nil {
		slog.Error("flush dirty io point values failed", "count", len(batch), "error", err)
		s.dirtyMu.Lock()
		for _, u := range batch {
			if _, exists := s.dirtyDB[u.ID]; !exists {
				s.dirtyDB[u.ID] = u
			}
		}
		s.dirtyMu.Unlock()
	}
}

func (s *RuntimeStore) Close() {
	s.closeOnce.Do(func() {
		if s.workerStarted.Load() && s.stopCh != nil {
			close(s.stopCh)
			<-s.doneCh
		} else {
			s.FlushDirty(context.Background())
		}
	})
}

func (s *RuntimeStore) InvalidateMeta(controllerID, code string) {
	s.metaMu.Lock()
	delete(s.metaByCtrlCode, metaKey(controllerID, code))
	s.metaMu.Unlock()
}

func (s *RuntimeStore) InvalidateControllerMeta(controllerID string) {
	prefix := controllerID + "\x00"
	s.metaMu.Lock()
	for k := range s.metaByCtrlCode {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(s.metaByCtrlCode, k)
		}
	}
	s.metaMu.Unlock()
}

func (s *RuntimeStore) InvalidateAllMeta() {
	s.metaMu.Lock()
	s.metaByCtrlCode = make(map[string]*IOPoint)
	s.metaMu.Unlock()
}

func (s *RuntimeStore) getPointMeta(ctx context.Context, controllerID, code string) (*IOPoint, error) {
	key := metaKey(controllerID, code)
	s.metaMu.RLock()
	p, ok := s.metaByCtrlCode[key]
	s.metaMu.RUnlock()
	if ok {
		return p, nil
	}
	if s.repo == nil {
		return nil, ErrNotFound
	}
	p, err := s.repo.GetByControllerAndCode(ctx, controllerID, code)
	if err != nil || p == nil {
		return nil, err
	}
	s.metaMu.Lock()
	s.metaByCtrlCode[key] = p
	s.metaMu.Unlock()
	return p, nil
}

func (s *RuntimeStore) Get(pointID string) (any, bool) {
	st, ok := s.GetState(pointID)
	if !ok {
		return nil, false
	}
	return st.Value, true
}

func (s *RuntimeStore) GetState(pointID string) (PointState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.states[pointID]
	return st, ok
}

func (s *RuntimeStore) GetAllStates() map[string]PointState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make(map[string]PointState, len(s.states))
	for k, v := range s.states {
		res[k] = v
	}
	return res
}

func (s *RuntimeStore) GetControllerStates(controllerID string) map[string]PointState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.idsByController[controllerID]
	if len(ids) == 0 {
		return nil
	}
	res := make(map[string]PointState, len(ids))
	for id := range ids {
		if st, ok := s.states[id]; ok {
			res[id] = st
		}
	}
	return res
}

func (s *RuntimeStore) Set(pointID string, val any, reportedAt string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.states[pointID]
	s.states[pointID] = PointState{
		Value:        val,
		ReportedAt:   reportedAt,
		ControllerID: prev.ControllerID,
	}
}

func (s *RuntimeStore) SetWithController(pointID, controllerID string, val any, reportedAt string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[pointID] = PointState{
		Value:        val,
		ReportedAt:   reportedAt,
		ControllerID: controllerID,
	}
	if controllerID != "" {
		set := s.idsByController[controllerID]
		if set == nil {
			set = make(map[string]struct{})
			s.idsByController[controllerID] = set
		}
		set[pointID] = struct{}{}
	}
}

func (s *RuntimeStore) setWithControllerChanged(
	pointID, controllerID string,
	val any,
	valStr string,
	fallbackLastValue *string,
	reportedAt string,
) bool {
	s.mu.Lock()
	var changed bool
	if prev, ok := s.states[pointID]; ok {
		changed = fmt.Sprintf("%v", prev.Value) != valStr
	} else {
		changed = fallbackLastValue == nil || *fallbackLastValue != valStr
	}
	s.states[pointID] = PointState{
		Value:        val,
		ReportedAt:   reportedAt,
		ControllerID: controllerID,
	}
	if controllerID != "" {
		set := s.idsByController[controllerID]
		if set == nil {
			set = make(map[string]struct{})
			s.idsByController[controllerID] = set
		}
		set[pointID] = struct{}{}
	}
	s.mu.Unlock()
	return changed
}

func (s *RuntimeStore) DeletePoint(pointID, controllerID string) {
	if pointID == "" {
		return
	}
	s.mu.Lock()
	delete(s.states, pointID)
	if controllerID != "" {
		if set := s.idsByController[controllerID]; set != nil {
			delete(set, pointID)
			if len(set) == 0 {
				delete(s.idsByController, controllerID)
			}
		}
	}
	s.mu.Unlock()

	s.dirtyMu.Lock()
	delete(s.dirtyDB, pointID)
	s.dirtyMu.Unlock()
}

// IngestData updates in-memory states, queues changed values for batch DB flush, and publishes on-change events.
func (s *RuntimeStore) IngestData(
	ctx context.Context,
	controllerID string,
	pointsData map[string]any,
	reportedAt string,
) {
	if len(pointsData) == 0 {
		return
	}
	if reportedAt == "" {
		reportedAt = time.Now().UTC().Format(time.RFC3339)
	}

	for code, val := range pointsData {
		if val == nil {
			continue
		}
		p, err := s.getPointMeta(ctx, controllerID, code)
		if err != nil || p == nil {
			continue
		}

		processedVal := ProcessIngestValue(val, p.DataType, p.Config)
		if processedVal == nil {
			continue
		}
		valStr := fmt.Sprintf("%v", processedVal)
		changed := s.setWithControllerChanged(p.ID, controllerID, processedVal, valStr, p.LastValue, reportedAt)

		if !changed {
			continue
		}

		if s.repo != nil {
			if s.workerStarted.Load() {
				s.dirtyMu.Lock()
				s.dirtyDB[p.ID] = PointValueUpdate{
					ID:         p.ID,
					LastValue:  valStr,
					LastSeenAt: reportedAt,
				}
				s.dirtyMu.Unlock()
			} else {
				_ = s.repo.UpdateValue(ctx, p.ID, valStr, reportedAt)
			}
		}

		if s.bus != nil {
			payload := map[string]any{
				"point_id":      p.ID,
				"controller_id": controllerID,
				"device_id":     p.DeviceID,
				"code":          p.Code,
				"value":         processedVal,
				"changed":       true,
				"reported_at":   reportedAt,
			}
			s.bus.Publish("iopoint.state", payload)
			s.bus.Publish("iopoint.state."+p.ID, payload)
			s.bus.Publish("iopoint.controller."+controllerID, payload)
		}
	}
}
