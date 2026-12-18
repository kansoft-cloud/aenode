package activitylog

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

type Service struct {
	repo          Repository
	writer        LogWriter
	retentionDays int
	logger        *slog.Logger
	stopPruner    chan struct{}
	prunerDone    chan struct{}
	closeOnce     sync.Once
}

func NewService(repo Repository, writer LogWriter, retentionDays int, logger *slog.Logger) *Service {
	if retentionDays <= 0 {
		retentionDays = 30
	}
	if logger == nil {
		logger = slog.Default()
	}

	s := &Service{
		repo:          repo,
		writer:        writer,
		retentionDays: retentionDays,
		logger:        logger.With("component", "activity_service"),
		stopPruner:    make(chan struct{}),
		prunerDone:    make(chan struct{}),
	}

	go s.pruneLoop()
	return s
}

func (s *Service) Record(ctx context.Context, log *ActivityLog) error {
	if log == nil {
		return nil
	}
	if log.ID == "" {
		if id, err := uuid.NewV7(); err == nil {
			log.ID = id.String()
		} else {
			log.ID = uuid.NewString()
		}
	}
	if log.CreatedAt == "" {
		log.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	return s.writer.Write(ctx, log)
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]*ActivityLog, response.CursorMeta, error) {
	dbLogs, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}

	pending := s.writer.GetPending(filter)
	if len(pending) == 0 {
		items, meta := response.SliceCursor(dbLogs, limit, func(l *ActivityLog) string { return l.ID })
		return items, meta, nil
	}

	combined := make([]*ActivityLog, 0, len(pending)+len(dbLogs))
	for _, l := range pending {
		if filter.Cursor == "" || l.ID < filter.Cursor {
			combined = append(combined, l)
		}
	}
	combined = append(combined, dbLogs...)

	items, meta := response.SliceCursor(combined, limit, func(l *ActivityLog) string { return l.ID })
	return items, meta, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*ActivityLog, error) {
	// 1. Check pending RAM buffer first
	pending := s.writer.GetPending(ListFilter{})
	for _, l := range pending {
		if l.ID == id {
			return l, nil
		}
	}

	// 2. Query SQLite
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Close() error {
	var err error
	s.closeOnce.Do(func() {
		close(s.stopPruner)
		<-s.prunerDone
		err = s.writer.Close()
	})
	return err
}

func (s *Service) pruneLoop() {
	defer close(s.prunerDone)

	// Run once at startup
	s.pruneOldLogs()

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopPruner:
			return
		case <-ticker.C:
			s.pruneOldLogs()
		}
	}
}

func (s *Service) pruneOldLogs() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pruned, err := s.repo.PruneOlderThan(ctx, s.retentionDays)
	if err != nil {
		s.logger.Warn("prune old activity logs failed", "error", err)
	} else if pruned > 0 {
		s.logger.Info("pruned old activity logs", "deleted_count", pruned, "retention_days", s.retentionDays)
	}
}
