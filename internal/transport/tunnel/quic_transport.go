package tunnel

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/quic-go/quic-go"
)

const (
	TunnelALPN        = "ae-tunnel-v1"
	datagramPing byte = 0x01
	datagramPong byte = 0x02
)

var ErrPingTimeout = errors.New("tunnel ping timeout")

func DefaultQUICConfig() *quic.Config {
	return &quic.Config{
		EnableDatagrams:                true,
		KeepAlivePeriod:                5 * time.Second,
		MaxIdleTimeout:                 15 * time.Second,
		MaxIncomingStreams:             1024,
		InitialStreamReceiveWindow:     512 * 1024,
		MaxStreamReceiveWindow:         6 * 1024 * 1024,
		InitialConnectionReceiveWindow: 1024 * 1024,
		MaxConnectionReceiveWindow:     15 * 1024 * 1024,
	}
}

type quicStreamConn struct {
	*quic.Stream
	localAddr  net.Addr
	remoteAddr net.Addr
	closeOnce  sync.Once
}

func wrapQUICStream(s *quic.Stream, localAddr, remoteAddr net.Addr) net.Conn {
	return &quicStreamConn{
		Stream:     s,
		localAddr:  localAddr,
		remoteAddr: remoteAddr,
	}
}

func (c *quicStreamConn) LocalAddr() net.Addr  { return c.localAddr }
func (c *quicStreamConn) RemoteAddr() net.Addr { return c.remoteAddr }

func (c *quicStreamConn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		c.Stream.CancelRead(0)
		err = c.Stream.Close()
	})
	return err
}

type datagramPinger struct {
	conn         *quic.Conn
	pingSeq      atomic.Uint64
	pendingMu    sync.Mutex
	pendingPings map[uint64]chan time.Time
}

func newDatagramPinger(conn *quic.Conn) *datagramPinger {
	p := &datagramPinger{
		conn:         conn,
		pendingPings: make(map[uint64]chan time.Time),
	}
	go p.readLoop()
	return p
}

func (p *datagramPinger) readLoop() {
	ctx := p.conn.Context()
	for {
		msg, err := p.conn.ReceiveDatagram(ctx)
		if err != nil {
			return
		}
		if len(msg) < 17 {
			continue
		}
		switch msg[0] {
		case datagramPing:
			pong := make([]byte, 17)
			pong[0] = datagramPong
			copy(pong[1:17], msg[1:17])
			_ = p.conn.SendDatagram(pong)
		case datagramPong:
			seq := binary.BigEndian.Uint64(msg[1:9])
			now := time.Now()
			p.pendingMu.Lock()
			ch, ok := p.pendingPings[seq]
			if ok {
				delete(p.pendingPings, seq)
			}
			p.pendingMu.Unlock()
			if ok {
				select {
				case ch <- now:
				default:
				}
			}
		}
	}
}

func (p *datagramPinger) Ping(ctx context.Context) (time.Duration, error) {
	if p.conn.Context().Err() != nil {
		return 0, p.conn.Context().Err()
	}

	seq := p.pingSeq.Add(1)
	ch := make(chan time.Time, 1)

	p.pendingMu.Lock()
	p.pendingPings[seq] = ch
	p.pendingMu.Unlock()

	defer func() {
		p.pendingMu.Lock()
		delete(p.pendingPings, seq)
		p.pendingMu.Unlock()
	}()

	pkt := make([]byte, 17)
	pkt[0] = datagramPing
	binary.BigEndian.PutUint64(pkt[1:9], seq)
	start := time.Now()
	binary.BigEndian.PutUint64(pkt[9:17], uint64(start.UnixNano()))

	if err := p.conn.SendDatagram(pkt); err != nil {
		return 0, err
	}

	timer := time.NewTimer(1 * time.Second)
	defer timer.Stop()

	select {
	case recvAt := <-ch:
		return recvAt.Sub(start), nil
	case <-timer.C:
		return 0, ErrPingTimeout
	case <-p.conn.Context().Done():
		return 0, p.conn.Context().Err()
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
