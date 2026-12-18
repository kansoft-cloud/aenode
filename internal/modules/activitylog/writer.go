package activitylog

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type LogWriter interface {
	Write(ctx context.Context, log *ActivityLog) error
	Flush(ctx context.Context) error
	Close() error
	GetPending(filter ListFilter) []*ActivityLog
}

type DirectWriter struct {
	repo Repository
}

func NewDirectWriter(repo Repository) *DirectWriter {
	return &DirectWriter{repo: repo}
}

func (w *DirectWriter) Write(ctx context.Context, log *ActivityLog) error {
	return w.repo.Create(ctx, log)
}

func (w *DirectWriter) Flush(_ context.Context) error {
	return nil
}

func (w *DirectWriter) Close() error {
	return nil
}

func (w *DirectWriter) GetPending(_ ListFilter) []*ActivityLog {
	return nil
}

type BufferedWriterConfig struct {
	FlushInterval time.Duration
	BatchSize     int
	Capacity      int
}

type BufferedWriter struct {
	repo      Repository
	cfg       BufferedWriterConfig
	mu        sync.RWMutex
	buffer    []*ActivityLog
	flushCh   chan struct{}
	closeOnce sync.Once
	stopCh    chan struct{}
	doneCh    chan struct{}
	logger    *slog.Logger
}

func NewBufferedWriter(repo Repository, cfg BufferedWriterConfig, logger *slog.Logger) *BufferedWriter {
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 2 * time.Second
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 20
	}
	if cfg.Capacity <= 0 {
		cfg.Capacity = 1000
	}
	if logger == nil {
		logger = slog.Default()
	}

	w := &BufferedWriter{
		repo:    repo,
		cfg:     cfg,
		buffer:  make([]*ActivityLog, 0, cfg.BatchSize),
		flushCh: make(chan struct{}, 1),
		stopCh:  make(chan struct{}),
		doneCh:  make(chan struct{}),
		logger:  logger.With("component", "activity_buffered_writer"),
	}

	go w.workerLoop()
	return w
}

func (w *BufferedWriter) Write(_ context.Context, log *ActivityLog) error {
	w.mu.Lock()
	if len(w.buffer) >= w.cfg.Capacity {
		// Drop the oldest to prevent memory explosion if disk write is blocked
		w.buffer = w.buffer[1:]
	}
	w.buffer = append(w.buffer, log)
	shouldFlush := len(w.buffer) >= w.cfg.BatchSize
	w.mu.Unlock()

	if shouldFlush {
		select {
		case w.flushCh <- struct{}{}:
		default:
		}
	}
	return nil
}

func (w *BufferedWriter) Flush(ctx context.Context) error {
	w.mu.Lock()
	if len(w.buffer) == 0 {
		w.mu.Unlock()
		return nil
	}
	toFlush := w.buffer
	w.buffer = make([]*ActivityLog, 0, w.cfg.BatchSize)
	w.mu.Unlock()

	return w.repo.CreateBatch(ctx, toFlush)
}

func (w *BufferedWriter) Close() error {
	var err error
	w.closeOnce.Do(func() {
		close(w.stopCh)
		<-w.doneCh
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err = w.Flush(ctx)
	})
	return err
}

func (w *BufferedWriter) GetPending(filter ListFilter) []*ActivityLog {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if len(w.buffer) == 0 {
		return nil
	}

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	var matched []*ActivityLog
	for i := len(w.buffer) - 1; i >= 0; i-- {
		item := w.buffer[i]
		if filter.SourceType != "" && filter.SourceType != "all" && item.SourceType != filter.SourceType {
			continue
		}
		if filter.Status != "" && filter.Status != "all" && !strings.EqualFold(item.Status, filter.Status) {
			continue
		}
		if search != "" {
			target := ""
			if item.TargetName != nil {
				target = *item.TargetName
			}
			if !strings.Contains(strings.ToLower(item.SourceName), search) &&
				!strings.Contains(strings.ToLower(target), search) {
				continue
			}
		}
		if filter.FromDate != nil {
			t, err := time.Parse(time.RFC3339, item.CreatedAt)
			if err == nil && t.Before(*filter.FromDate) {
				continue
			}
		}
		if filter.ToDate != nil {
			t, err := time.Parse(time.RFC3339, item.CreatedAt)
			if err == nil && t.After(*filter.ToDate) {
				continue
			}
		}
		matched = append(matched, item)
	}
	return matched
}

func (w *BufferedWriter) workerLoop() {
	defer close(w.doneCh)
	ticker := time.NewTicker(w.cfg.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.flushNow()
		case <-w.flushCh:
			w.flushNow()
		}
	}
}

func (w *BufferedWriter) flushNow() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := w.Flush(ctx); err != nil {
		w.logger.Error("buffered activity log flush failed", "error", err)
	}
}
