package activitylog

import (
	"context"
	"sync"
	"testing"
	"time"
)

type mockRepo struct {
	mu      sync.Mutex
	batches [][]*ActivityLog
}

func (m *mockRepo) Create(_ context.Context, log *ActivityLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches = append(m.batches, []*ActivityLog{log})
	return nil
}

func (m *mockRepo) CreateBatch(_ context.Context, logs []*ActivityLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]*ActivityLog, len(logs))
	copy(cp, logs)
	m.batches = append(m.batches, cp)
	return nil
}

func (m *mockRepo) List(_ context.Context, _ ListFilter) ([]*ActivityLog, error) {
	return nil, nil
}

func (m *mockRepo) GetByID(_ context.Context, _ string) (*ActivityLog, error) {
	return nil, ErrNotFound
}

func (m *mockRepo) GetLatestBySourceIDs(_ context.Context, _ string, _ []string) (map[string]*ActivityLog, error) {
	return map[string]*ActivityLog{}, nil
}

func (m *mockRepo) PruneOlderThan(_ context.Context, _ int) (int64, error) {
	return 0, nil
}

func TestBufferedWriter_FlushAndFilter(t *testing.T) {
	repo := &mockRepo{}
	w := NewBufferedWriter(repo, BufferedWriterConfig{
		FlushInterval: 50 * time.Millisecond,
		BatchSize:     3,
		Capacity:      20,
	}, nil)
	defer func() { _ = w.Close() }()

	targetPump := "Pump 1"
	_ = w.Write(context.Background(), &ActivityLog{
		ID: "01", SourceType: SourceTypeAutomationRule, SourceName: "Morning Rule",
		TargetName: &targetPump, Status: StatusSuccess, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	_ = w.Write(context.Background(), &ActivityLog{
		ID: "02", SourceType: SourceTypeScene, SourceName: "Night Scene",
		Status: StatusFailed, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})

	pending := w.GetPending(ListFilter{SourceType: SourceTypeAutomationRule, Status: StatusSuccess, Search: "pump"})
	if len(pending) != 1 || pending[0].ID != "01" {
		t.Fatalf("unexpected pending filter result: %+v", pending)
	}

	// 3rd write triggers immediate batch flush
	_ = w.Write(context.Background(), &ActivityLog{
		ID: "03", SourceType: SourceTypeManual, SourceName: "Admin",
		Status: StatusSuccess, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		repo.mu.Lock()
		n := len(repo.batches)
		repo.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	repo.mu.Lock()
	defer repo.mu.Unlock()
	if len(repo.batches) == 0 || len(repo.batches[0]) != 3 {
		t.Fatalf("expected batch of 3 flushed, got %+v", repo.batches)
	}
}
