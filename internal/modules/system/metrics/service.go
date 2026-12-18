package metrics

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

// SubscriberChecker kiểm tra topic có client nào đang lắng nghe không.
type SubscriberChecker interface {
	HasSubscribers(topic string) bool
}

// Service quản lý vòng đời thu thập chỉ số và bắn sự kiện WebSocket.
type Service struct {
	collector *Collector
	evaluator *Evaluator
	bus       *eventbus.Bus
	checker   SubscriberChecker
	logger    *slog.Logger

	mu            sync.RWMutex
	lastSnapshot  *Snapshot
	lastCollected time.Time
}

func NewService(
	collector *Collector,
	evaluator *Evaluator,
	bus *eventbus.Bus,
	checker SubscriberChecker,
	logger *slog.Logger,
) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		collector: collector,
		evaluator: evaluator,
		bus:       bus,
		checker:   checker,
		logger:    logger.With("component", "system_metrics"),
	}
}

// Start chạy loop thu thập 1s/lần on-demand (chỉ thu thập khi có subscriber).
func (s *Service) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if s.checker != nil && !s.checker.HasSubscribers("system.metrics") {
				continue
			}

			snap := s.collector.CollectSnapshot(s.evaluator)

			s.mu.Lock()
			s.lastSnapshot = &snap
			s.lastCollected = time.Now()
			s.mu.Unlock()

			if s.bus != nil {
				s.bus.Publish("system.metrics", snap)
			}
		}
	}
}

// GetSnapshot lấy snapshot tức thì (thu thập dữ liệu mới nhất).
func (s *Service) GetSnapshot() Snapshot {
	snap := s.collector.CollectSnapshot(s.evaluator)
	s.mu.Lock()
	s.lastSnapshot = &snap
	s.lastCollected = time.Now()
	s.mu.Unlock()
	return snap
}
