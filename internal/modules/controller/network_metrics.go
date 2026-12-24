package controller

import (
	"context"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
)

const (
	WarmupSeconds       int64  = 60
	DefaultMSS          uint64 = 1460
	IPv4TCPHeaderBytes  uint64 = 52
	IPv6TCPHeaderBytes  uint64 = 72
	TCPHandshakePackets uint64 = 3
	TCPTeardownPackets  uint64 = 4
)

// HeaderBytesForAddr returns the estimated IP+TCP header size per packet for a remote address.
func HeaderBytesForAddr(remoteAddr string) uint64 {
	host := strings.TrimSpace(remoteAddr)
	if host == "" {
		return IPv4TCPHeaderBytes
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.To4() == nil {
		return IPv6TCPHeaderBytes
	}
	return IPv4TCPHeaderBytes
}

// IsIPv6Addr reports whether remoteAddr resolves to an IPv6 address.
func IsIPv6Addr(remoteAddr string) bool {
	return HeaderBytesForAddr(remoteAddr) == IPv6TCPHeaderBytes
}

// WireBytesForTransfer estimates L3 carrier wire bytes (payload + IP/TCP segment headers + delayed ACKs).
func WireBytesForTransfer(payloadBytes, headerBytes uint64) uint64 {
	if payloadBytes == 0 {
		return 0
	}
	if headerBytes == 0 {
		headerBytes = IPv4TCPHeaderBytes
	}
	segments := (payloadBytes + DefaultMSS - 1) / DefaultMSS
	acks := (segments + 1) / 2
	return payloadBytes + (segments+acks)*headerBytes
}

// ControllerNetworkSnapshot represents live and projected L3 network usage for one controller.
type ControllerNetworkSnapshot struct {
	ControllerID       string `json:"controller_id"`
	InboundBytesPerSec uint64 `json:"inbound_bytes_per_sec"`
	OutboundBytesPerSec uint64 `json:"outbound_bytes_per_sec"`
	TotalInboundBytes  uint64 `json:"total_inbound_bytes"`
	TotalOutboundBytes uint64 `json:"total_outbound_bytes"`
	TotalBytes         uint64 `json:"total_bytes"`
	SteadyStateBytes   uint64 `json:"steady_state_bytes"`
	StartedAt          string `json:"started_at"`
	ElapsedSec         int64  `json:"elapsed_sec"`
	Estimated24hBytes  uint64 `json:"estimated_24h_bytes"`
	WarmingUp          bool   `json:"warming_up"`
	WarmupRemainingSec int64  `json:"warmup_remaining_sec"`
}

// AggregateNetworkSnapshot represents summed L3 network usage across all real controllers.
type AggregateNetworkSnapshot struct {
	InboundBytesPerSec  uint64 `json:"inbound_bytes_per_sec"`
	OutboundBytesPerSec uint64 `json:"outbound_bytes_per_sec"`
	TotalInboundBytes   uint64 `json:"total_inbound_bytes"`
	TotalOutboundBytes  uint64 `json:"total_outbound_bytes"`
	TotalBytes          uint64 `json:"total_bytes"`
	Estimated24hBytes   uint64 `json:"estimated_24h_bytes"`
	TrackedControllers  int    `json:"tracked_controllers"`
	ElapsedSec          int64  `json:"elapsed_sec"`
	WarmingUp           bool   `json:"warming_up"`
	WarmupRemainingSec  int64  `json:"warmup_remaining_sec"`
}

// NetworkSubscriberChecker checks whether any WebSocket client is subscribed to a topic.
type NetworkSubscriberChecker interface {
	HasSubscribers(topic string) bool
}

type controllerNetCounter struct {
	id                 string
	startedAt          time.Time
	totalInboundBytes  atomic.Uint64
	totalOutboundBytes atomic.Uint64
	steadyStateBytes   atomic.Uint64

	rateMu         sync.Mutex
	prevInbound    uint64
	prevOutbound   uint64
	inboundPerSec  uint64
	outboundPerSec uint64
}

// NetworkMetricsStore tracks per-controller L3 network usage in RAM.
type NetworkMetricsStore struct {
	mu         sync.RWMutex
	counters   map[string]*controllerNetCounter
	simChecker func(string) bool
	nowFn      func() time.Time
	bus        *eventbus.Bus
	checker    NetworkSubscriberChecker
}

func NewNetworkMetricsStore() *NetworkMetricsStore {
	return &NetworkMetricsStore{
		counters: make(map[string]*controllerNetCounter),
		nowFn:    func() time.Time { return time.Now().UTC() },
	}
}

func (s *NetworkMetricsStore) SetSimulationChecker(fn func(string) bool) {
	s.mu.Lock()
	s.simChecker = fn
	s.mu.Unlock()
}

func (s *NetworkMetricsStore) SetEventPublisher(bus *eventbus.Bus, checker NetworkSubscriberChecker) {
	s.mu.Lock()
	s.bus = bus
	s.checker = checker
	s.mu.Unlock()
}

func (s *NetworkMetricsStore) isSimulated(ctrlID string) bool {
	s.mu.RLock()
	fn := s.simChecker
	s.mu.RUnlock()
	return fn != nil && fn(ctrlID)
}

func (s *NetworkMetricsStore) getOrCreate(ctrlID string) *controllerNetCounter {
	s.mu.RLock()
	c, ok := s.counters[ctrlID]
	s.mu.RUnlock()
	if ok {
		return c
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok = s.counters[ctrlID]; ok {
		return c
	}
	c = &controllerNetCounter{
		id:        ctrlID,
		startedAt: s.nowFn(),
	}
	s.counters[ctrlID] = c
	return c
}

func (s *NetworkMetricsStore) RecordInbound(ctrlID string, wireBytes uint64, steadyState bool) {
	if ctrlID == "" || wireBytes == 0 || s.isSimulated(ctrlID) {
		return
	}
	c := s.getOrCreate(ctrlID)
	c.totalInboundBytes.Add(wireBytes)
	if steadyState {
		c.steadyStateBytes.Add(wireBytes)
	}
}

func (s *NetworkMetricsStore) RecordOutbound(ctrlID string, wireBytes uint64, steadyState bool) {
	if ctrlID == "" || wireBytes == 0 || s.isSimulated(ctrlID) {
		return
	}
	c := s.getOrCreate(ctrlID)
	c.totalOutboundBytes.Add(wireBytes)
	if steadyState {
		c.steadyStateBytes.Add(wireBytes)
	}
}

// RecordConnectionOpen accounts for the TCP 3-way handshake (2 inbound SYN/ACK-ACK, 1 outbound SYN-ACK).
func (s *NetworkMetricsStore) RecordConnectionOpen(ctrlID string, isIPv6 bool, steadyState bool) {
	if ctrlID == "" || s.isSimulated(ctrlID) {
		return
	}
	hdr := IPv4TCPHeaderBytes
	if isIPv6 {
		hdr = IPv6TCPHeaderBytes
	}
	// 2 packets from controller (SYN, ACK), 1 packet from server (SYN-ACK)
	s.RecordInbound(ctrlID, 2*hdr, steadyState)
	s.RecordOutbound(ctrlID, hdr, steadyState)
}

// RecordConnectionClose accounts for the TCP 4-way FIN teardown (2 inbound, 2 outbound).
func (s *NetworkMetricsStore) RecordConnectionClose(ctrlID string, isIPv6 bool, steadyState bool) {
	if ctrlID == "" || s.isSimulated(ctrlID) {
		return
	}
	hdr := IPv4TCPHeaderBytes
	if isIPv6 {
		hdr = IPv6TCPHeaderBytes
	}
	s.RecordInbound(ctrlID, 2*hdr, steadyState)
	s.RecordOutbound(ctrlID, 2*hdr, steadyState)
}

// RecordHTTPTraffic records L3 wire bytes (including TCP handshake/teardown and IP+TCP headers) for an HTTP exchange.
func (s *NetworkMetricsStore) RecordHTTPTraffic(ctrlID, remoteAddr string, reqBytes, respBytes uint64, steadyState bool) {
	if ctrlID == "" || s.isSimulated(ctrlID) {
		return
	}
	hdr := HeaderBytesForAddr(remoteAddr)
	isIPv6 := hdr == IPv6TCPHeaderBytes
	s.RecordConnectionOpen(ctrlID, isIPv6, steadyState)
	if reqBytes > 0 {
		s.RecordInbound(ctrlID, WireBytesForTransfer(reqBytes, hdr), steadyState)
	}
	if respBytes > 0 {
		s.RecordOutbound(ctrlID, WireBytesForTransfer(respBytes, hdr), steadyState)
	}
	s.RecordConnectionClose(ctrlID, isIPv6, steadyState)
}

func (s *NetworkMetricsStore) snapshotCounter(c *controllerNetCounter, now time.Time) ControllerNetworkSnapshot {
	elapsed := int64(now.Sub(c.startedAt).Seconds())
	if elapsed < 0 {
		elapsed = 0
	}

	inTotal := c.totalInboundBytes.Load()
	outTotal := c.totalOutboundBytes.Load()
	steady := c.steadyStateBytes.Load()

	c.rateMu.Lock()
	inRate := c.inboundPerSec
	outRate := c.outboundPerSec
	c.rateMu.Unlock()

	warmingUp := elapsed < WarmupSeconds
	var warmupRem int64
	if warmingUp {
		warmupRem = WarmupSeconds - elapsed
	}

	var est24h uint64
	if !warmingUp && elapsed > 0 {
		est24h = uint64(float64(steady) / float64(elapsed) * 86400.0)
	}

	return ControllerNetworkSnapshot{
		ControllerID:        c.id,
		InboundBytesPerSec:  inRate,
		OutboundBytesPerSec: outRate,
		TotalInboundBytes:   inTotal,
		TotalOutboundBytes:  outTotal,
		TotalBytes:          inTotal + outTotal,
		SteadyStateBytes:    steady,
		StartedAt:           c.startedAt.UTC().Format(time.RFC3339),
		ElapsedSec:          elapsed,
		Estimated24hBytes:   est24h,
		WarmingUp:           warmingUp,
		WarmupRemainingSec:  warmupRem,
	}
}

func (s *NetworkMetricsStore) Get(ctrlID string) (ControllerNetworkSnapshot, bool) {
	if ctrlID == "" {
		return ControllerNetworkSnapshot{}, false
	}
	s.mu.RLock()
	c, ok := s.counters[ctrlID]
	s.mu.RUnlock()
	if !ok {
		return ControllerNetworkSnapshot{}, false
	}
	return s.snapshotCounter(c, s.nowFn()), true
}

func (s *NetworkMetricsStore) GetAll() []ControllerNetworkSnapshot {
	now := s.nowFn()
	s.mu.RLock()
	list := make([]*controllerNetCounter, 0, len(s.counters))
	for _, c := range s.counters {
		list = append(list, c)
	}
	s.mu.RUnlock()

	out := make([]ControllerNetworkSnapshot, 0, len(list))
	for _, c := range list {
		out = append(out, s.snapshotCounter(c, now))
	}
	return out
}

func (s *NetworkMetricsStore) GetAggregate() AggregateNetworkSnapshot {
	now := s.nowFn()
	s.mu.RLock()
	list := make([]*controllerNetCounter, 0, len(s.counters))
	for _, c := range s.counters {
		list = append(list, c)
	}
	fn := s.simChecker
	s.mu.RUnlock()

	var agg AggregateNetworkSnapshot
	var maxElapsed int64
	var minWarmupRem int64 = WarmupSeconds
	anyNotWarming := false

	for _, c := range list {
		if fn != nil && fn(c.id) {
			continue
		}
		snap := s.snapshotCounter(c, now)
		agg.TrackedControllers++
		agg.InboundBytesPerSec += snap.InboundBytesPerSec
		agg.OutboundBytesPerSec += snap.OutboundBytesPerSec
		agg.TotalInboundBytes += snap.TotalInboundBytes
		agg.TotalOutboundBytes += snap.TotalOutboundBytes
		agg.TotalBytes += snap.TotalBytes
		agg.Estimated24hBytes += snap.Estimated24hBytes
		if snap.ElapsedSec > maxElapsed {
			maxElapsed = snap.ElapsedSec
		}
		if !snap.WarmingUp {
			anyNotWarming = true
		} else if snap.WarmupRemainingSec < minWarmupRem {
			minWarmupRem = snap.WarmupRemainingSec
		}
	}

	agg.ElapsedSec = maxElapsed
	if agg.TrackedControllers > 0 && !anyNotWarming {
		agg.WarmingUp = true
		agg.WarmupRemainingSec = minWarmupRem
	}
	return agg
}

func (s *NetworkMetricsStore) ResetController(ctrlID string) ControllerNetworkSnapshot {
	if ctrlID == "" {
		return ControllerNetworkSnapshot{}
	}
	now := s.nowFn()
	s.mu.Lock()
	c := &controllerNetCounter{
		id:        ctrlID,
		startedAt: now,
	}
	s.counters[ctrlID] = c
	bus := s.bus
	checker := s.checker
	s.mu.Unlock()

	snap := s.snapshotCounter(c, now)
	if bus != nil && checker != nil {
		topic := "controller.network." + ctrlID
		if checker.HasSubscribers(topic) {
			bus.Publish(topic, snap)
		}
		if checker.HasSubscribers("controller.network") {
			bus.Publish("controller.network", s.GetAggregate())
		}
	}
	return snap
}

func (s *NetworkMetricsStore) ResetAll() AggregateNetworkSnapshot {
	now := s.nowFn()
	s.mu.Lock()
	ids := make([]string, 0, len(s.counters))
	for id := range s.counters {
		ids = append(ids, id)
	}
	s.counters = make(map[string]*controllerNetCounter)
	bus := s.bus
	checker := s.checker
	s.mu.Unlock()

	agg := s.GetAggregate()
	if bus != nil && checker != nil {
		if checker.HasSubscribers("controller.network") {
			bus.Publish("controller.network", agg)
		}
		for _, id := range ids {
			topic := "controller.network." + id
			if checker.HasSubscribers(topic) {
				bus.Publish(topic, ControllerNetworkSnapshot{
					ControllerID:       id,
					StartedAt:          now.UTC().Format(time.RFC3339),
					WarmingUp:          true,
					WarmupRemainingSec: WarmupSeconds,
				})
			}
		}
	}
	return agg
}

func (s *NetworkMetricsStore) Delete(ctrlID string) {
	if ctrlID == "" {
		return
	}
	s.mu.Lock()
	delete(s.counters, ctrlID)
	s.mu.Unlock()
}

// Tick advances the 1-second rate window and publishes WebSocket events on-demand.
func (s *NetworkMetricsStore) Tick() {
	now := s.nowFn()
	s.mu.RLock()
	list := make([]*controllerNetCounter, 0, len(s.counters))
	for _, c := range s.counters {
		list = append(list, c)
	}
	bus := s.bus
	checker := s.checker
	s.mu.RUnlock()

	for _, c := range list {
		inTotal := c.totalInboundBytes.Load()
		outTotal := c.totalOutboundBytes.Load()

		c.rateMu.Lock()
		if inTotal >= c.prevInbound {
			c.inboundPerSec = inTotal - c.prevInbound
		} else {
			c.inboundPerSec = 0
		}
		if outTotal >= c.prevOutbound {
			c.outboundPerSec = outTotal - c.prevOutbound
		} else {
			c.outboundPerSec = 0
		}
		c.prevInbound = inTotal
		c.prevOutbound = outTotal
		c.rateMu.Unlock()

		if bus != nil && checker != nil {
			topic := "controller.network." + c.id
			if checker.HasSubscribers(topic) {
				bus.Publish(topic, s.snapshotCounter(c, now))
			}
		}
	}

	if bus != nil && checker != nil && checker.HasSubscribers("controller.network") {
		bus.Publish("controller.network", s.GetAggregate())
	}
}

// Start runs the 1-second rate calculation and on-demand WS publish loop until ctx is canceled.
func (s *NetworkMetricsStore) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Tick()
		}
	}
}
