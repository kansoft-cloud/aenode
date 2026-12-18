package eventbus

import (
	"strings"
	"sync"
)

type Event struct {
	Topic   string
	Payload any
}

type Handler func(event Event)

type Subscription interface {
	Unsubscribe()
}

type subscription struct {
	bus     *Bus
	pattern string
	id      uint64
	handler Handler
}

type Bus struct {
	mu          sync.RWMutex
	nextID      uint64
	subscribers map[uint64]*subscription
}

func New() *Bus {
	return &Bus{
		subscribers: make(map[uint64]*subscription),
	}
}

func (b *Bus) Subscribe(pattern string, handler Handler) Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextID++
	sub := &subscription{
		bus:     b,
		pattern: pattern,
		id:      b.nextID,
		handler: handler,
	}
	b.subscribers[sub.id] = sub
	return sub
}

func (b *Bus) Publish(topic string, payload any) {
	b.mu.RLock()
	var targets []Handler
	ev := Event{
		Topic:   topic,
		Payload: payload,
	}

	for _, sub := range b.subscribers {
		if matchTopic(sub.pattern, topic) {
			targets = append(targets, sub.handler)
		}
	}
	b.mu.RUnlock()

	for _, handler := range targets {
		go handler(ev)
	}
}

func (s *subscription) Unsubscribe() {
	s.bus.mu.Lock()
	defer s.bus.mu.Unlock()
	delete(s.bus.subscribers, s.id)
}

func matchTopic(pattern, topic string) bool {
	if pattern == "*" || pattern == "#" || pattern == topic {
		return true
	}
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, ".*")
		return strings.HasPrefix(topic, prefix+".")
	}
	return false
}
