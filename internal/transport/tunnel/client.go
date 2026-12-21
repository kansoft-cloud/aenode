package tunnel

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kansoft-cloud/aenode/internal/version"
	"github.com/quic-go/quic-go"
)

var ErrCloudAuthFailed = errors.New("cloud tunnel authentication failed")

type CloudError struct {
	Code    string
	Message string
}

func (e *CloudError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

func (e *CloudError) Unwrap() error {
	return ErrCloudAuthFailed
}

func classifyCloudError(code string, statusCode int) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "QUOTA_EXCEEDED":
		return "quota_exceeded"
	case "NODE_DISABLED":
		return "node_disabled"
	case "NODE_SERVER_ID_MISMATCH":
		return "server_id_mismatch"
	case "INVALID_NODE_TOKEN", "NODE_AUTH_FAILED", "AUTH_REQUIRED", "AUTH_TOKEN_REQUIRED":
		return "invalid_token"
	default:
		if statusCode == http.StatusForbidden {
			return "node_disabled"
		}
		return "invalid_token"
	}
}

type StatusSnapshot struct {
	IsConnected    bool   `json:"is_connected"`
	PublicURL      string `json:"public_url,omitempty"`
	NodeCode       string `json:"node_code,omitempty"`
	NodeName       string `json:"node_name,omitempty"`
	AuthError      string `json:"auth_error,omitempty"`
	LatencyMs      int64  `json:"latency_ms"`
	LastPingAt     string `json:"last_ping_at,omitempty"`
	SessionMinutes int    `json:"session_minutes"`
	URLExpiresAt   string `json:"url_expires_at,omitempty"`
}

type Config struct {
	CloudURL    string
	ServerID    string
	NodeName    string
	NodeToken   string
	TLSInsecure bool
}

type TelemetryProvider func() []byte
type FallbackConfigProvider func() (cloudURL, nodeToken string)

type Client struct {
	mu                     sync.RWMutex
	cfg                    Config
	router                 http.Handler
	logger                 *slog.Logger
	telemetryProvider      TelemetryProvider
	fallbackConfigProvider FallbackConfigProvider
	reloadCh               chan struct{}
	eventCh                chan []byte
	activeCancel           context.CancelFunc
	isConnected            bool
	authError              string
	publicURL              string
	nodeCode               string
	nodeName               string
	latencyMs              int64
	lastPingAt             time.Time
	sessionMinutes         int
	urlExpiresAt           time.Time
	connectNotify          chan struct{}
	onConnectedStatus      func(connected bool, publicURL, nodeCode, nodeName string)
	onStatusChanged        func(StatusSnapshot)
	pingDemandChecker      func() bool
	eventsActive           atomic.Bool
}

func NewClient(cfg Config, router http.Handler, logger *slog.Logger) *Client {
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{
		cfg:           cfg,
		router:        router,
		logger:        logger.With("component", "tunnel_client"),
		reloadCh:      make(chan struct{}, 1),
		eventCh:       make(chan []byte, 256),
		latencyMs:     -1,
		connectNotify: make(chan struct{}),
	}
}

// PushEvent sends an immediate discrete event frame across the active telemetry stream.
func (c *Client) PushEvent(eventName string, payload any) {
	if !c.eventsActive.Load() {
		return
	}
	evt := map[string]any{
		"type":    "event",
		"name":    eventName,
		"payload": payload,
		"ts":      time.Now().UnixMilli(),
	}
	data, err := json.Marshal(evt)
	if err != nil {
		return
	}
	select {
	case c.eventCh <- data:
	default:
		c.logger.Warn("tunnel event queue full, dropping event", "event", eventName)
	}
}

func (c *Client) SetRouter(router http.Handler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.router = router
}

func (c *Client) SetTelemetryProvider(provider TelemetryProvider) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.telemetryProvider = provider
}

func (c *Client) SetOnConnectedStatus(fn func(connected bool, publicURL, nodeCode, nodeName string)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onConnectedStatus = fn
}

func (c *Client) SetOnStatusChanged(fn func(StatusSnapshot)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onStatusChanged = fn
}

func (c *Client) SetPingDemandChecker(fn func() bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pingDemandChecker = fn
}

func (c *Client) SetFallbackConfigProvider(fn FallbackConfigProvider) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fallbackConfigProvider = fn
}

func (c *Client) GetActiveConfig() (cloudURL, nodeToken string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg.CloudURL, c.cfg.NodeToken
}

func (c *Client) GetStatus() (isConnected bool, publicURL, nodeCode, nodeName string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isConnected, c.publicURL, c.nodeCode, c.nodeName
}

func (c *Client) GetAuthError() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.authError
}

func (c *Client) GetSnapshot() StatusSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.snapshotLocked()
}

func (c *Client) GetMetrics() (latencyMs int64, lastPingAt string, sessionMinutes int, urlExpiresAt string) {
	snap := c.GetSnapshot()
	return snap.LatencyMs, snap.LastPingAt, snap.SessionMinutes, snap.URLExpiresAt
}

func (c *Client) snapshotLocked() StatusSnapshot {
	latency := int64(-1)
	lastPing := ""
	expires := ""
	if c.isConnected {
		latency = c.latencyMs
		if !c.lastPingAt.IsZero() {
			lastPing = c.lastPingAt.UTC().Format(time.RFC3339)
		}
		if c.sessionMinutes > 0 && !c.urlExpiresAt.IsZero() {
			expires = c.urlExpiresAt.UTC().Format(time.RFC3339)
		}
	}
	return StatusSnapshot{
		IsConnected:    c.isConnected,
		PublicURL:      c.publicURL,
		NodeCode:       c.nodeCode,
		NodeName:       c.nodeName,
		AuthError:      c.authError,
		LatencyMs:      latency,
		LastPingAt:     lastPing,
		SessionMinutes: c.sessionMinutes,
		URLExpiresAt:   expires,
	}
}

func (c *Client) emitStatusChanged() {
	c.mu.RLock()
	cb := c.onStatusChanged
	var snap StatusSnapshot
	if cb != nil {
		snap = c.snapshotLocked()
	}
	c.mu.RUnlock()
	if cb != nil {
		cb(snap)
	}
}

func computeAdjustedExpiry(urlExpiresAt, serverTime string, sessionMinutes int) time.Time {
	if sessionMinutes <= 0 || strings.TrimSpace(urlExpiresAt) == "" {
		return time.Time{}
	}
	exp, err := time.Parse(time.RFC3339, strings.TrimSpace(urlExpiresAt))
	if err != nil {
		return time.Time{}
	}
	if srv, err := time.Parse(time.RFC3339, strings.TrimSpace(serverTime)); err == nil {
		return time.Now().UTC().Add(exp.Sub(srv))
	}
	return exp.UTC()
}

func (c *Client) WaitForConnection(ctx context.Context, timeout time.Duration) bool {
	c.mu.RLock()
	if c.isConnected {
		c.mu.RUnlock()
		return true
	}
	ch := c.connectNotify
	c.mu.RUnlock()

	select {
	case <-ctx.Done():
		return false
	case <-ch:
		return true
	case <-time.After(timeout):
		c.mu.RLock()
		defer c.mu.RUnlock()
		return c.isConnected
	}
}

func (c *Client) UpdateConfig(cloudURL, nodeToken string) {
	c.mu.Lock()
	c.cfg.CloudURL = strings.TrimSpace(cloudURL)
	c.cfg.NodeToken = strings.TrimSpace(nodeToken)
	c.isConnected = false
	c.authError = ""
	c.publicURL = ""
	c.nodeCode = ""
	c.nodeName = ""
	c.latencyMs = -1
	c.lastPingAt = time.Time{}
	c.sessionMinutes = 0
	c.urlExpiresAt = time.Time{}
	c.connectNotify = make(chan struct{})
	cancel := c.activeCancel
	c.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	select {
	case c.reloadCh <- struct{}{}:
	default:
	}

	c.emitStatusChanged()
}

// UpdateRotatedURL updates the active public tunnel URL when Cloud rotates the slug.
func (c *Client) UpdateRotatedURL(publicURL, nodeCode string, sessionMinutes int, urlExpiresAt, serverTime string) {
	c.mu.Lock()
	resolvedURL := strings.TrimSpace(publicURL)
	if resolvedURL == "" && nodeCode != "" {
		resolvedURL = resolvePublicURL(c.cfg.CloudURL, nodeCode)
	}
	c.publicURL = resolvedURL
	c.nodeCode = nodeCode
	c.sessionMinutes = sessionMinutes
	c.urlExpiresAt = computeAdjustedExpiry(urlExpiresAt, serverTime, sessionMinutes)
	statusCb := c.onConnectedStatus
	name := c.nodeName
	c.mu.Unlock()

	c.logger.Info("cloud tunnel URL rotated", "public_url", resolvedURL, "code", nodeCode, "session_minutes", sessionMinutes)
	if statusCb != nil {
		statusCb(true, resolvedURL, nodeCode, name)
	}
	c.emitStatusChanged()
}

// Start begins the resilient background tunnel loop. It never blocks or panics.
func (c *Client) Start(ctx context.Context) {
	backoff := 2 * time.Second
	maxBackoff := 60 * time.Second
	firstFailure := true

	for {
		c.mu.RLock()
		cloudURL := c.cfg.CloudURL
		serverID := c.cfg.ServerID
		c.mu.RUnlock()

		if cloudURL == "" {
			c.logger.Debug("cloud tunnel idle (no cloud_url configured, waiting for pairing)")
			select {
			case <-ctx.Done():
				c.logger.Info("stopping cloud tunnel client")
				return
			case <-c.reloadCh:
				continue
			}
		}

		c.logger.Info("starting cloud tunnel client", "cloud_url", cloudURL, "server_id", serverID)

		connCtx, cancel := context.WithCancel(ctx)
		c.mu.Lock()
		c.activeCancel = cancel
		c.mu.Unlock()

		err := c.connectAndServe(connCtx, func() {
			firstFailure = true
			backoff = 2 * time.Second
		})
		cancel()

		c.mu.Lock()
		c.activeCancel = nil
		c.mu.Unlock()

		if ctx.Err() != nil {
			return
		}

		if err != nil {
			if errors.Is(err, ErrCloudAuthFailed) {
				c.mu.Lock()
				fallbackFn := c.fallbackConfigProvider
				curURL := c.cfg.CloudURL
				curToken := c.cfg.NodeToken
				c.mu.Unlock()

				// ponytail: Fall back to database config when ENV authentication fails; upgrade to multi-credential priority list if needed.
				if fallbackFn != nil {
					fbURL, fbToken := fallbackFn()
					fbURL = strings.TrimSpace(fbURL)
					fbToken = strings.TrimSpace(fbToken)
					if fbURL != "" && fbToken != "" && (fbURL != curURL || fbToken != curToken) {
						c.logger.Warn("cloud tunnel authentication failed with current credentials, falling back to database configuration",
							"fallback_url", fbURL,
							"error", err,
						)
						c.mu.Lock()
						c.cfg.CloudURL = fbURL
						c.cfg.NodeToken = fbToken
						c.authError = ""
						c.isConnected = false
						c.mu.Unlock()
						backoff = 2 * time.Second
						firstFailure = true
						continue
					}
				}

				// Keep NodeToken in RAM on auth/quota error so UI reports exact cause and backoff retry recovers cleanly.
				var cloudErr *CloudError
				errCode := "invalid_token"
				if errors.As(err, &cloudErr) && cloudErr.Code != "" {
					errCode = cloudErr.Code
				}

				c.mu.Lock()
				c.authError = errCode
				c.isConnected = false
				c.publicURL = ""
				c.latencyMs = -1
				c.lastPingAt = time.Time{}
				c.sessionMinutes = 0
				c.urlExpiresAt = time.Time{}
				c.mu.Unlock()

				c.emitStatusChanged()
				c.logger.Warn("cloud tunnel rejected by server", "auth_error", errCode, "error", err)
			}

			if firstFailure {
				c.logger.Warn("cloud tunnel connection closed, retrying", "error", err, "retry_in", backoff)
				firstFailure = false
			} else {
				c.logger.Debug("cloud tunnel connection retry", "error", err, "retry_in", backoff)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-c.reloadCh:
			backoff = 2 * time.Second
			firstFailure = true
		case <-time.After(backoff):
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
}

func (c *Client) connectAndServe(ctx context.Context, onConnected func()) error {
	c.mu.RLock()
	cfg := c.cfg
	c.mu.RUnlock()

	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()

	addr, serverName, allowInsecure, err := resolveTunnelAddr(dialCtx, cfg.CloudURL, cfg.TLSInsecure)
	if err != nil {
		return err
	}
	if allowInsecure && !cfg.TLSInsecure {
		c.logger.Debug("allowing self-signed TLS for local/HTTP cloud tunnel", "addr", addr)
	}

	tlsCfg := &tls.Config{
		InsecureSkipVerify: allowInsecure,
		ServerName:         serverName,
		NextProtos:         []string{TunnelALPN},
		MinVersion:         tls.VersionTLS13,
	}

	conn, err := quic.DialAddr(dialCtx, addr, tlsCfg, DefaultQUICConfig())
	if err != nil {
		return fmt.Errorf("dial cloud quic: %w", err)
	}

	resetStatus := func() {
		c.mu.Lock()
		c.isConnected = false
		c.publicURL = ""
		c.latencyMs = -1
		c.lastPingAt = time.Time{}
		c.sessionMinutes = 0
		c.urlExpiresAt = time.Time{}
		c.connectNotify = make(chan struct{})
		statusCb := c.onConnectedStatus
		c.mu.Unlock()
		if statusCb != nil {
			statusCb(false, "", "", "")
		}
		c.emitStatusChanged()
	}

	// 1. Open Stream 0 for handshake, then reuse as Control/Telemetry stream
	stream, err := conn.OpenStreamSync(dialCtx)
	if err != nil {
		_ = conn.CloseWithError(1, "OPEN_STREAM_FAILED")
		return fmt.Errorf("open handshake stream: %w", err)
	}

	hsReq := struct {
		Token       string `json:"token,omitempty"`
		ServerID    string `json:"server_id,omitempty"`
		NodeID      string `json:"node_id,omitempty"`
		NodeName    string `json:"node_name,omitempty"`
		NodeVersion string `json:"node_version,omitempty"`
	}{
		Token:       cfg.NodeToken,
		ServerID:    cfg.ServerID,
		NodeID:      cfg.ServerID,
		NodeName:    cfg.NodeName,
		NodeVersion: version.Current(),
	}
	reqBytes, _ := json.Marshal(hsReq)
	_ = stream.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := stream.Write(append(reqBytes, '\n')); err != nil {
		_ = stream.Close()
		_ = conn.CloseWithError(1, "HANDSHAKE_WRITE_FAILED")
		return fmt.Errorf("write handshake request: %w", err)
	}
	_ = stream.SetWriteDeadline(time.Time{})

	_ = stream.SetReadDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReaderSize(stream, 64*1024)
	ackLine, err := reader.ReadBytes('\n')
	if err != nil && len(ackLine) == 0 {
		_ = stream.Close()
		_ = conn.CloseWithError(1, "HANDSHAKE_READ_FAILED")
		return fmt.Errorf("read handshake ack: %w", err)
	}
	_ = stream.SetReadDeadline(time.Time{})

	var ack struct {
		Success        bool   `json:"success"`
		Code           string `json:"code"`
		NodeID         string `json:"node_id"`
		ShortID        string `json:"short_id"`
		NodeCode       string `json:"node_code"`
		NodeName       string `json:"node_name"`
		PublicURL      string `json:"public_url"`
		SessionMinutes int    `json:"session_minutes"`
		URLExpiresAt   string `json:"url_expires_at"`
		ServerTime     string `json:"server_time"`
		Message        string `json:"message"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(ackLine), &ack); err != nil {
		_ = stream.Close()
		_ = conn.CloseWithError(1, "INVALID_HANDSHAKE_ACK")
		return fmt.Errorf("decode handshake ack: %w", err)
	}
	if !ack.Success {
		_ = stream.Close()
		_ = conn.CloseWithError(1, "HANDSHAKE_REJECTED")
		statusCode := http.StatusUnauthorized
		if ack.Code == "QUOTA_EXCEEDED" || ack.Code == "NODE_DISABLED" || ack.Code == "NODE_SERVER_ID_MISMATCH" {
			statusCode = http.StatusForbidden
		}
		if ack.Code == "RATE_LIMIT_EXCEEDED" {
			return fmt.Errorf("cloud tunnel rate limited: %s", ack.Message)
		}
		return &CloudError{
			Code:    classifyCloudError(ack.Code, statusCode),
			Message: ack.Message,
		}
	}

	code := ack.NodeCode
	if code == "" {
		code = ack.ShortID
	}
	if code == "" {
		code = ack.NodeID
	}
	nodeName := strings.TrimSpace(ack.NodeName)
	if nodeName == "" {
		nodeName = cfg.NodeName
	}
	publicURL := strings.TrimSpace(ack.PublicURL)
	if publicURL == "" && code != "" && cfg.NodeToken != "" {
		publicURL = resolvePublicURL(cfg.CloudURL, code)
	}

	if publicURL != "" {
		c.logger.Info("connected to cloud tunnel (QUIC)", "public_url", publicURL, "code", code, "name", nodeName, "node_id", cfg.ServerID)
		fmt.Println("")
		fmt.Println("==================================================================")
		fmt.Printf("🚀 [TUNNEL] Edge Node connected to Cloud (QUIC)!\n")
		fmt.Printf("🏷️ Node Name:  %s\n", nodeName)
		fmt.Printf("🔖 Node Code:  %s\n", code)
		fmt.Printf("🌐 Public URL: %s\n", publicURL)
		fmt.Println("==================================================================")
		fmt.Println("")
	} else {
		c.logger.Info("connected to cloud in telemetry mode (QUIC, unassigned node)", "code", code, "name", nodeName, "node_id", cfg.ServerID)
	}

	c.mu.Lock()
	c.isConnected = true
	c.authError = ""
	c.publicURL = publicURL
	c.nodeCode = code
	c.nodeName = nodeName
	c.latencyMs = -1
	c.lastPingAt = time.Time{}
	c.sessionMinutes = ack.SessionMinutes
	c.urlExpiresAt = computeAdjustedExpiry(ack.URLExpiresAt, ack.ServerTime, ack.SessionMinutes)
	statusCb := c.onConnectedStatus
	if c.connectNotify != nil {
		select {
		case <-c.connectNotify:
		default:
			close(c.connectNotify)
		}
	}
	c.mu.Unlock()

	if statusCb != nil {
		statusCb(true, publicURL, code, nodeName)
	}
	c.emitStatusChanged()

	defer func() {
		resetStatus()
		_ = conn.CloseWithError(0, "client shutdown")
	}()

	if onConnected != nil {
		onConnected()
	}

	// 2. Start Telemetry sender and 1s/60s Datagram ping loop in background
	connCtx, connCancel := context.WithCancel(ctx)
	defer connCancel()

	pinger := newDatagramPinger(conn)
	go c.runTelemetryLoop(connCtx, stream, reader)
	go c.runPingLoop(connCtx, pinger)

	// 3. Serve incoming QUIC proxy streams with a single shared http.Server
	ql := newQUICListener(connCtx, conn)
	defer ql.Close()

	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c.mu.RLock()
			router := c.router
			c.mu.RUnlock()
			if router != nil {
				router.ServeHTTP(w, r)
			} else {
				http.NotFound(w, r)
			}
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		select {
		case <-ctx.Done():
			_ = ql.Close()
			_ = conn.CloseWithError(0, "context cancelled")
		case <-conn.Context().Done():
			_ = ql.Close()
		}
	}()

	if err := srv.Serve(ql); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("quic http serve: %w", err)
	}
	return nil
}

func (c *Client) runPingLoop(ctx context.Context, pinger *datagramPinger) {
	if pinger == nil {
		return
	}

	measure := func() bool {
		rtt, err := pinger.Ping(ctx)
		if err != nil {
			if errors.Is(err, ErrPingTimeout) {
				return true
			}
			return ctx.Err() == nil && pinger.conn.Context().Err() == nil
		}
		ms := rtt.Milliseconds()
		if ms == 0 && rtt > 0 {
			ms = 1
		}
		c.mu.Lock()
		c.latencyMs = ms
		c.lastPingAt = time.Now().UTC()
		c.mu.Unlock()
		c.emitStatusChanged()
		return true
	}

	if !measure() {
		return
	}

	lastPing := time.Now()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.RLock()
			demandFn := c.pingDemandChecker
			c.mu.RUnlock()

			interval := 60 * time.Second
			if demandFn != nil && demandFn() {
				interval = 1 * time.Second
			}
			if time.Since(lastPing) < interval {
				continue
			}
			if !measure() {
				return
			}
			lastPing = time.Now()
		}
	}
}
