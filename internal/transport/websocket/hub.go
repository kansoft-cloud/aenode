package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

type Hub struct {
	mu               sync.RWMutex
	clients          map[*Client]bool
	exactSubs        map[string]map[*Client]struct{}
	prefixSubs       map[string]map[*Client]struct{}
	wildcardSubs     map[*Client]struct{}
	bus              *eventbus.Bus
	busSub           eventbus.Subscription
	logger           *slog.Logger
	stopOnce         sync.Once
	snapshotProvider SnapshotProvider
}

func NewHub(bus *eventbus.Bus, logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}
	h := &Hub{
		clients:      make(map[*Client]bool),
		exactSubs:    make(map[string]map[*Client]struct{}),
		prefixSubs:   make(map[string]map[*Client]struct{}),
		wildcardSubs: make(map[*Client]struct{}),
		bus:          bus,
		logger:       logger.With("component", "websocket_hub"),
	}

	if bus != nil {
		h.busSub = bus.Subscribe("*", func(ev eventbus.Event) {
			h.Broadcast(ev.Topic, ev.Payload)
		})
	}

	return h
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	h.clients[c] = true
	count := len(h.clients)
	h.mu.Unlock()

	h.logger.Debug("websocket client registered", "user_id", c.user.ID, "total_clients", count)
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.removeAllSubscriptionsLocked(c)
	count := len(h.clients)
	h.mu.Unlock()

	h.logger.Debug("websocket client unregistered", "user_id", c.user.ID, "total_clients", count)
}

func (h *Hub) AddSubscription(c *Client, pattern string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if pattern == "*" || pattern == "#" {
		h.wildcardSubs[c] = struct{}{}
		return
	}
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, "*")
		set := h.prefixSubs[prefix]
		if set == nil {
			set = make(map[*Client]struct{})
			h.prefixSubs[prefix] = set
		}
		set[c] = struct{}{}
		return
	}
	set := h.exactSubs[pattern]
	if set == nil {
		set = make(map[*Client]struct{})
		h.exactSubs[pattern] = set
	}
	set[c] = struct{}{}
}

func (h *Hub) RemoveSubscription(c *Client, pattern string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeSubscriptionLocked(c, pattern)
}

func (h *Hub) removeSubscriptionLocked(c *Client, pattern string) {
	if pattern == "*" || pattern == "#" {
		delete(h.wildcardSubs, c)
		return
	}
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, "*")
		if set := h.prefixSubs[prefix]; set != nil {
			delete(set, c)
			if len(set) == 0 {
				delete(h.prefixSubs, prefix)
			}
		}
		return
	}
	if set := h.exactSubs[pattern]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.exactSubs, pattern)
		}
	}
}

func (h *Hub) removeAllSubscriptionsLocked(c *Client) {
	delete(h.wildcardSubs, c)
	for prefix, set := range h.prefixSubs {
		delete(set, c)
		if len(set) == 0 {
			delete(h.prefixSubs, prefix)
		}
	}
	for topic, set := range h.exactSubs {
		delete(set, c)
		if len(set) == 0 {
			delete(h.exactSubs, topic)
		}
	}
}

func (h *Hub) matchingClients(topic string) []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var seen map[*Client]struct{}
	var targets []*Client
	add := func(c *Client) {
		if seen == nil {
			seen = make(map[*Client]struct{})
		}
		if _, ok := seen[c]; !ok {
			seen[c] = struct{}{}
			targets = append(targets, c)
		}
	}

	for c := range h.wildcardSubs {
		add(c)
	}
	if set := h.exactSubs[topic]; set != nil {
		for c := range set {
			add(c)
		}
	}
	for prefix, set := range h.prefixSubs {
		if strings.HasPrefix(topic, prefix) {
			for c := range set {
				add(c)
			}
		}
	}
	return targets
}

func isCoalescedTopic(topic string) bool {
	return topic == "system.metrics" ||
		topic == "system.cloud" ||
		topic == "iopoint.state" ||
		strings.HasPrefix(topic, "iopoint.state.") ||
		strings.HasPrefix(topic, "iopoint.controller.") ||
		topic == "controller.telemetry" ||
		strings.HasPrefix(topic, "controller.telemetry.")
}

func (h *Hub) Broadcast(topic string, payload any) {
	targets := h.matchingClients(topic)
	if len(targets) == 0 {
		return
	}

	now := time.Now().UnixMilli()
	if isCoalescedTopic(topic) {
		for _, c := range targets {
			c.EnqueueCoalesced(topic, payload, now)
		}
		return
	}

	msg := OutboundMessage{
		Type:    "event",
		Topic:   topic,
		Payload: payload,
		TS:      now,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		h.logger.Error("marshal broadcast message failed", "error", err, "topic", topic)
		return
	}

	for _, c := range targets {
		c.Send(data)
	}
}

func (h *Hub) HasSubscribers(topic string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.wildcardSubs) > 0 {
		return true
	}
	if len(h.exactSubs[topic]) > 0 {
		return true
	}
	for prefix, set := range h.prefixSubs {
		if len(set) > 0 && strings.HasPrefix(topic, prefix) {
			return true
		}
	}
	return false
}

func (h *Hub) SetSnapshotProvider(p SnapshotProvider) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.snapshotProvider = p
}

func (h *Hub) GetSnapshot(ctx context.Context, topic string) ([]any, bool) {
	h.mu.RLock()
	p := h.snapshotProvider
	h.mu.RUnlock()
	if p == nil {
		return nil, false
	}
	return p.GetSnapshot(ctx, topic)
}

func (h *Hub) Close() {
	h.stopOnce.Do(func() {
		if h.busSub != nil {
			h.busSub.Unsubscribe()
		}

		h.mu.Lock()
		for c := range h.clients {
			c.cancel()
		}
		h.clients = make(map[*Client]bool)
		h.exactSubs = make(map[string]map[*Client]struct{})
		h.prefixSubs = make(map[string]map[*Client]struct{})
		h.wildcardSubs = make(map[*Client]struct{})
		h.mu.Unlock()

		h.logger.Info("websocket hub stopped")
	})
}
