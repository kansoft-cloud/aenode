package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brutella/dnssd"
	dnssdlog "github.com/brutella/dnssd/log"
)

const (
	ProtocolName         = "ae.discovery"
	ProtocolVersion      = 2
	DefaultDiscoveryPort = 41235
	DefaultServiceType   = "_ae-discovery._tcp"
)

var configureDNSSDLogOnce sync.Once

type ProbeRequest struct {
	Protocol  string `json:"protocol"`
	Version   int    `json:"version"`
	RequestID string `json:"request_id,omitempty"`
}

type Announcement struct {
	Protocol     string   `json:"protocol"`
	Version      int      `json:"version"`
	RequestID    string   `json:"request_id,omitempty"`
	Name         string   `json:"name"`
	IP           string   `json:"ip"`
	Port         int      `json:"port"`
	ServerID     string   `json:"server_id,omitempty"`
	APIBaseURL   string   `json:"api_base_url,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type Config struct {
	NodeName    string
	ServerID    string
	HTTPPort    int
	UDPPort     int
	ServiceType string
	MDNSHost    string
	MDNSIfaces  []string
}

type Server struct {
	cfg     Config
	logger  *slog.Logger
	mu      sync.Mutex
	udpConn *net.UDPConn
}

func NewServer(cfg Config, log *slog.Logger) *Server {
	if cfg.UDPPort <= 0 {
		cfg.UDPPort = DefaultDiscoveryPort
	}
	if strings.TrimSpace(cfg.ServiceType) == "" {
		cfg.ServiceType = DefaultServiceType
	}
	if strings.TrimSpace(cfg.ServerID) == "" {
		cfg.ServerID = "node-local"
	}
	if log == nil {
		log = slog.Default()
	}
	log = log.With("component", "discovery")

	configureDNSSDLogging(log)

	return &Server{
		cfg:    cfg,
		logger: log,
	}
}

func (s *Server) Start(ctx context.Context) error {
	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// 1. Setup mDNS responder
	responder, err := dnssd.NewResponder()
	if err != nil {
		return fmt.Errorf("create mdns responder: %w", err)
	}

	ifaces := s.cfg.MDNSIfaces
	if len(ifaces) == 0 {
		ifaces = selectMDNSIfaces()
	}

	service, err := dnssd.NewService(dnssd.Config{
		Name:   s.cfg.NodeName,
		Type:   s.cfg.ServiceType,
		Domain: "local",
		Host:   s.cfg.MDNSHost,
		Ifaces: ifaces,
		Port:   s.cfg.HTTPPort,
		Text: map[string]string{
			"protocol":     ProtocolName,
			"version":      strconv.Itoa(ProtocolVersion),
			"name":         s.cfg.NodeName,
			"port":         strconv.Itoa(s.cfg.HTTPPort),
			"server_id":    s.cfg.ServerID,
			"ip":           selectAdvertisedIP(nil),
			"capabilities": "controller-pairing-v2",
		},
	})
	if err != nil {
		return fmt.Errorf("create mdns service: %w", err)
	}

	if _, err := responder.Add(service); err != nil {
		return fmt.Errorf("register mdns service: %w", err)
	}

	// 2. Setup UDP listener
	lc := net.ListenConfig{Control: reuseAddrControl}
	udpListener, err := lc.ListenPacket(ctx, "udp4", fmt.Sprintf("0.0.0.0:%d", s.cfg.UDPPort))
	if err != nil {
		return fmt.Errorf("listen udp discovery on port %d: %w", s.cfg.UDPPort, err)
	}
	udpConn := udpListener.(*net.UDPConn)
	s.setUDPConn(udpConn)
	defer s.closeUDPConn()

	s.logger.Info("lan discovery started",
		"name", s.cfg.NodeName,
		"mdns_host", s.cfg.MDNSHost,
		"mdns_ifaces", ifaces,
		"udp_port", s.cfg.UDPPort,
		"http_port", s.cfg.HTTPPort,
	)

	errCh := make(chan error, 2)
	go func() {
		errCh <- responder.Respond(childCtx)
	}()
	go func() {
		errCh <- s.serveUDP(childCtx, udpConn)
	}()

	select {
	case <-ctx.Done():
		s.closeUDPConn()
		return nil
	case err := <-errCh:
		s.closeUDPConn()
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
}

func (s *Server) serveUDP(ctx context.Context, conn *net.UDPConn) error {
	buf := make([]byte, 2048)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			return err
		}

		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			return err
		}

		probe, ok := parseProbeRequest(buf[:n])
		if !ok {
			continue
		}

		resp := s.buildAnnouncement(addr.IP, probe.RequestID)
		payload, err := json.Marshal(resp)
		if err != nil {
			continue
		}

		if _, err := conn.WriteToUDP(payload, addr); err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			s.logger.Warn("write discovery response failed", "error", err, "remote", addr.String())
		}
	}
}

func (s *Server) buildAnnouncement(remoteIP net.IP, requestID string) Announcement {
	ip := selectAdvertisedIP(remoteIP)
	return Announcement{
		Protocol:     ProtocolName,
		Version:      ProtocolVersion,
		RequestID:    requestID,
		Name:         s.cfg.NodeName,
		IP:           ip,
		Port:         s.cfg.HTTPPort,
		ServerID:     s.cfg.ServerID,
		APIBaseURL:   fmt.Sprintf("http://%s:%d", ip, s.cfg.HTTPPort),
		Capabilities: []string{"node", "controller-pairing-v2"},
	}
}

func parseProbeRequest(data []byte) (ProbeRequest, bool) {
	var req ProbeRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return ProbeRequest{}, false
	}
	if req.Protocol != ProtocolName || (req.Version != 1 && req.Version != ProtocolVersion) {
		return ProbeRequest{}, false
	}
	return req, true
}

func (s *Server) setUDPConn(conn *net.UDPConn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.udpConn = conn
}

func (s *Server) closeUDPConn() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.udpConn != nil {
		_ = s.udpConn.Close()
		s.udpConn = nil
	}
}

func configureDNSSDLogging(log *slog.Logger) {
	configureDNSSDLogOnce.Do(func() {
		dnssdlog.Debug.Disable()
		dnssdlog.Info.SetPrefix("")
		dnssdlog.Info.SetFlags(0)
		dnssdlog.Info.SetOutput(&dnssdLogWriter{log: log})
	})
}

type dnssdLogWriter struct {
	log *slog.Logger
}

func (w *dnssdLogWriter) Write(p []byte) (int, error) {
	if w != nil && w.log != nil {
		msg := strings.TrimSpace(string(p))
		if msg != "" {
			w.log.Debug("dnssd", "message", msg)
		}
	}
	return len(p), nil
}

var _ io.Writer = (*dnssdLogWriter)(nil)
