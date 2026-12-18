package controller

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type controllerPresenceState struct {
	mu       sync.Mutex
	id       string
	code     string
	lastSeen time.Time
	isOnline bool
}

type PresenceWorker struct {
	repo           Repository
	bus            *eventbus.Bus
	telemetryStore *TelemetryStore
	offlineTimeout time.Duration
	sweepInterval  time.Duration
	states         sync.Map // map[string]*controllerPresenceState keyed by controllerID
	log            *slog.Logger
	stopCh         chan struct{}
	stopOnce       sync.Once
}

func NewPresenceWorker(repo Repository, bus *eventbus.Bus, offlineTimeout time.Duration, log *slog.Logger) *PresenceWorker {
	if offlineTimeout <= 0 {
		offlineTimeout = 5 * time.Second
	}
	if log == nil {
		log = slog.Default()
	}
	return &PresenceWorker{
		repo:           repo,
		bus:            bus,
		offlineTimeout: offlineTimeout,
		sweepInterval:  1 * time.Second,
		log:            log.With("component", "presence_worker"),
		stopCh:         make(chan struct{}),
	}
}

func (w *PresenceWorker) SetTelemetryStore(store *TelemetryStore) {
	w.telemetryStore = store
}

func (w *PresenceWorker) RecordHeartbeat(id, code string) {
	if id == "" {
		return
	}
	now := time.Now().UTC()
	val, ok := w.states.Load(id)
	if !ok {
		st := &controllerPresenceState{
			id:       id,
			code:     code,
			lastSeen: now,
			isOnline: true,
		}
		w.states.Store(id, st)
		return
	}
	st := val.(*controllerPresenceState)
	st.mu.Lock()
	st.lastSeen = now
	st.isOnline = true
	if code != "" {
		st.code = code
	}
	st.mu.Unlock()
}

func (w *PresenceWorker) LastSeenAt(id string) (string, bool) {
	if id == "" {
		return "", false
	}
	val, ok := w.states.Load(id)
	if !ok {
		return "", false
	}
	st := val.(*controllerPresenceState)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.lastSeen.IsZero() {
		return "", false
	}
	return st.lastSeen.Format(time.RFC3339), true
}

func (w *PresenceWorker) MarkOffline(id, code string) {
	if id == "" {
		return
	}
	w.states.Delete(id)
	if w.telemetryStore != nil {
		w.telemetryStore.Delete(id)
	}
}

func (w *PresenceWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.sweepInterval)
	defer ticker.Stop()

	w.log.Info("presence worker started", "offline_timeout", w.offlineTimeout, "sweep_interval", w.sweepInterval)

	for {
		select {
		case <-ctx.Done():
			w.log.Info("presence worker stopped by context")
			return
		case <-w.stopCh:
			w.log.Info("presence worker stopped")
			return
		case <-ticker.C:
			w.sweep(ctx)
		}
	}
}

func (w *PresenceWorker) Stop() {
	w.stopOnce.Do(func() {
		close(w.stopCh)
	})
}

func (w *PresenceWorker) sweep(ctx context.Context) {
	now := time.Now().UTC()
	type expiredItem struct {
		id         string
		code       string
		lastSeenAt string
	}
	var expired []expiredItem

	w.states.Range(func(key, value any) bool {
		st := value.(*controllerPresenceState)
		st.mu.Lock()
		if st.isOnline && now.Sub(st.lastSeen) > w.offlineTimeout {
			st.isOnline = false
			expired = append(expired, expiredItem{
				id:         st.id,
				code:       st.code,
				lastSeenAt: st.lastSeen.Format(time.RFC3339),
			})
		}
		st.mu.Unlock()
		return true
	})

	for _, item := range expired {
		w.states.Delete(item.id)
		if w.telemetryStore != nil {
			w.telemetryStore.Delete(item.id)
		}
		if err := w.repo.UpdateOnlineStatus(ctx, item.id, false, item.lastSeenAt); err != nil {
			w.log.Error("failed to update controller offline status in db", "controller_id", item.id, "error", err)
		}
		if w.bus != nil {
			w.bus.Publish("controller.status", map[string]any{
				"controller_id":   item.id,
				"controller_code": item.code,
				"is_online":       false,
				"last_seen_at":    item.lastSeenAt,
			})
		}
		w.log.Info("controller marked offline due to missed heartbeat",
			"controller_id", item.id,
			"controller_code", item.code,
			"last_seen_at", item.lastSeenAt,
		)
	}
}
