package tunnel

import (
	"context"
	"net"

	"github.com/quic-go/quic-go"
)

// quicListener adapts a *quic.Conn to net.Listener so a single http.Server can serve all incoming streams.
type quicListener struct {
	conn   *quic.Conn
	ctx    context.Context
	cancel context.CancelFunc
}

func newQUICListener(ctx context.Context, conn *quic.Conn) *quicListener {
	cctx, cancel := context.WithCancel(ctx)
	return &quicListener{
		conn:   conn,
		ctx:    cctx,
		cancel: cancel,
	}
}

func (l *quicListener) Accept() (net.Conn, error) {
	stream, err := l.conn.AcceptStream(l.ctx)
	if err != nil {
		return nil, err
	}
	return wrapQUICStream(stream, l.conn.LocalAddr(), l.conn.RemoteAddr()), nil
}

func (l *quicListener) Close() error {
	l.cancel()
	return nil
}

func (l *quicListener) Addr() net.Addr {
	return l.conn.LocalAddr()
}
