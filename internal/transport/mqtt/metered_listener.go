package mqtt

import (
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/mochi-mqtt/server/v2/listeners"
)

// meteredConn wraps a raw TCP net.Conn (underneath TLS) to count actual L3 wire bytes
// including TLS handshake, TLS records, MQTT packets, and TCP framing overhead.
type meteredConn struct {
	net.Conn
	headerBytes uint64
	isIPv6      bool

	mu             sync.Mutex
	controllerID   string
	store          *controller.NetworkMetricsStore
	pendingInbound uint64
	pendingOutbound uint64
	handshakeSent  bool
	closed         atomic.Bool
}

func newMeteredConn(conn net.Conn) *meteredConn {
	remote := ""
	if conn != nil && conn.RemoteAddr() != nil {
		remote = conn.RemoteAddr().String()
	}
	return &meteredConn{
		Conn:        conn,
		headerBytes: controller.HeaderBytesForAddr(remote),
		isIPv6:      controller.IsIPv6Addr(remote),
	}
}

// Bind associates this connection with an authenticated controller and flushes pre-auth bytes.
func (c *meteredConn) Bind(controllerID string, store *controller.NetworkMetricsStore) {
	if c == nil || controllerID == "" || store == nil {
		return
	}
	c.mu.Lock()
	c.controllerID = controllerID
	c.store = store
	in := c.pendingInbound
	out := c.pendingOutbound
	c.pendingInbound = 0
	c.pendingOutbound = 0
	needHandshake := !c.handshakeSent
	c.handshakeSent = true
	c.mu.Unlock()

	if needHandshake {
		store.RecordConnectionOpen(controllerID, c.isIPv6, true)
	}
	if in > 0 {
		store.RecordInbound(controllerID, in, true)
	}
	if out > 0 {
		store.RecordOutbound(controllerID, out, true)
	}
}

func (c *meteredConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		wire := controller.WireBytesForTransfer(uint64(n), c.headerBytes)
		c.mu.Lock()
		ctrlID := c.controllerID
		store := c.store
		if store == nil || ctrlID == "" {
			c.pendingInbound += wire
			c.mu.Unlock()
		} else {
			c.mu.Unlock()
			store.RecordInbound(ctrlID, wire, true)
		}
	}
	return n, err
}

func (c *meteredConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	if n > 0 {
		wire := controller.WireBytesForTransfer(uint64(n), c.headerBytes)
		c.mu.Lock()
		ctrlID := c.controllerID
		store := c.store
		if store == nil || ctrlID == "" {
			c.pendingOutbound += wire
			c.mu.Unlock()
		} else {
			c.mu.Unlock()
			store.RecordOutbound(ctrlID, wire, true)
		}
	}
	return n, err
}

func (c *meteredConn) Close() error {
	if c.closed.CompareAndSwap(false, true) {
		c.mu.Lock()
		ctrlID := c.controllerID
		store := c.store
		c.pendingInbound = 0
		c.pendingOutbound = 0
		c.mu.Unlock()
		if store != nil && ctrlID != "" {
			store.RecordConnectionClose(ctrlID, c.isIPv6, true)
		}
	}
	return c.Conn.Close()
}

// meteredTCPListener implements listeners.Listener for Mochi MQTT with net.Conn byte metering.
type meteredTCPListener struct {
	sync.RWMutex
	id        string
	address   string
	tlsConfig *tls.Config
	listen    net.Listener
	log       *slog.Logger
	end       atomic.Bool
}

func newMeteredTCPListener(cfg listeners.Config) *meteredTCPListener {
	return &meteredTCPListener{
		id:        cfg.ID,
		address:   cfg.Address,
		tlsConfig: cfg.TLSConfig,
	}
}

func (l *meteredTCPListener) ID() string {
	return l.id
}

func (l *meteredTCPListener) Address() string {
	l.RLock()
	defer l.RUnlock()
	if l.listen != nil {
		return l.listen.Addr().String()
	}
	return l.address
}

func (l *meteredTCPListener) Protocol() string {
	if l.tlsConfig != nil {
		return "tls"
	}
	return "tcp"
}

func (l *meteredTCPListener) Init(log *slog.Logger) error {
	l.Lock()
	defer l.Unlock()
	l.log = log

	ln, err := net.Listen("tcp", l.address)
	if err != nil {
		return err
	}
	l.listen = ln
	return nil
}

func (l *meteredTCPListener) Serve(establish listeners.EstablishFn) {
	for {
		if l.end.Load() {
			return
		}

		l.RLock()
		ln := l.listen
		l.RUnlock()
		if ln == nil {
			return
		}

		conn, err := ln.Accept()
		if err != nil {
			if l.end.Load() || errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}

		mc := newMeteredConn(conn)
		var wrapped net.Conn = mc
		if l.tlsConfig != nil {
			wrapped = tls.Server(mc, l.tlsConfig)
		}

		go func(c net.Conn) {
			if err := establish(l.id, c); err != nil {
				_ = c.Close()
			}
		}(wrapped)
	}
}

func (l *meteredTCPListener) Close(closeClients listeners.CloseFn) {
	l.end.Store(true)
	l.Lock()
	if l.listen != nil {
		_ = l.listen.Close()
	}
	l.Unlock()
	if closeClients != nil {
		closeClients(l.id)
	}
}
