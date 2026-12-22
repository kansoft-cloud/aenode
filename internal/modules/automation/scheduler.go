package automation

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Scheduler struct {
	engine     *Engine
	ticker     *time.Ticker
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	mu         sync.Mutex
	dispatched map[string]time.Time
}

func NewScheduler(engine *Engine) *Scheduler {
	return &Scheduler{
		engine:     engine,
		dispatched: make(map[string]time.Time),
	}
}

func (s *Scheduler) ResetAutomation(automationID string) {
	if s == nil || automationID == "" {
		return
	}
	prefix := automationID + ":"
	s.mu.Lock()
	for k := range s.dispatched {
		if strings.HasPrefix(k, prefix) {
			delete(s.dispatched, k)
		}
	}
	s.mu.Unlock()
}

func (s *Scheduler) Start(ctx context.Context) {
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.ticker = time.NewTicker(1 * time.Second)
	s.wg.Add(1)
	go s.loop()
}

func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.wg.Wait()
}

func (s *Scheduler) loop() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case now := <-s.ticker.C:
			s.tick(now)
		}
	}
}

func (s *Scheduler) tick(now time.Time) {
	// Guard against clock jumps before NTP sync
	if now.Year() < 2024 {
		return
	}

	snap := s.engine.snapshot.Load()
	if snap == nil {
		return
	}

	schedAutos := snap.GetScheduleAutomations()
	for _, auto := range schedAutos {
		var dueIndices []int
		for idx, trig := range auto.Triggers {
			if trig.Type != TriggerTypeSchedule {
				continue
			}
			spec, err := getTriggerScheduleSpec(trig)
			if err != nil {
				continue
			}

			key := auto.ID + ":" + strconv.Itoa(idx)
			effectiveLast := s.engine.GetScheduleLastFired(auto.ID, idx)
			s.mu.Lock()
			if d, ok := s.dispatched[key]; ok && d.After(effectiveLast) {
				effectiveLast = d
			}
			s.mu.Unlock()

			if IsScheduleOnceMissed(spec, now, effectiveLast) {
				s.mu.Lock()
				s.dispatched[key] = now
				s.mu.Unlock()
				s.engine.handleMissedOnce(auto, idx, now, "missed_schedule")
				continue
			}

			if IsScheduleDue(spec, now, effectiveLast) {
				s.mu.Lock()
				s.dispatched[key] = now
				s.mu.Unlock()
				dueIndices = append(dueIndices, idx)
			}
		}

		if len(dueIndices) > 0 {
			s.engine.Enqueue(TriggerEvent{
				AutomationID:    auto.ID,
				ScheduleIndices: dueIndices,
				Value:           now,
				ReportedAt:      now.UTC().Format(time.RFC3339),
				TraceID:         newUUID(),
				Depth:           0,
			})
		}
	}
}
