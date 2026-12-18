package tunnel

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/hashicorp/yamux"
)

var ErrCloudAuthFailed = errors.New("cloud tunnel authentication failed")

type Config struct {
	CloudURL  string
	ServerID  string
	MachineID string
	NodeName  string
	NodeToken string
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
	connectNotify          chan struct{}
	onConnectedStatus      func(connected bool, publicURL, nodeCode, nodeName string)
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
}

// UpdateRotatedURL updates the active public tunnel URL when Cloud rotates the slug.
func (c *Client) UpdateRotatedURL(publicURL, nodeCode string) {
	c.mu.Lock()
	c.publicURL = publicURL
	c.nodeCode = nodeCode
	statusCb := c.onConnectedStatus
	name := c.nodeName
	c.mu.Unlock()

	c.logger.Info("cloud tunnel URL rotated", "public_url", publicURL, "code", nodeCode)
	if statusCb != nil {
		statusCb(true, publicURL, nodeCode, name)
	}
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

				// If token is invalid or node was deleted from org, revert to unassigned telemetry mode
				c.mu.Lock()
				hadToken := c.cfg.NodeToken != ""
				c.cfg.NodeToken = ""
				c.authError = "unassigned"
				c.isConnected = false
				c.mu.Unlock()

				if hadToken {
					c.logger.Warn("cloud tunnel token invalid or unlinked from org, continuing in unassigned telemetry mode", "error", err)
					backoff = 5 * time.Second
					firstFailure = true
					continue
				}

				c.logger.Debug("cloud tunnel unassigned connect retry", "error", err)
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

	headers := http.Header{
		"X-Node-ID":      []string{cfg.ServerID},
		"X-Node-Name":    []string{cfg.NodeName},
		"X-Node-Version": []string{"v1.0.0"},
	}
	if cfg.MachineID != "" {
		headers.Set("X-Machine-ID", cfg.MachineID)
	}
	if cfg.NodeToken != "" {
		headers.Set("X-Node-Token", cfg.NodeToken)
	}

	dialURL := buildDialURL(cfg.CloudURL, cfg.NodeToken)
	if dialURL == "" {
		return fmt.Errorf("invalid cloud url: %s", cfg.CloudURL)
	}

	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	wsConn, resp, err := websocket.Dial(dialCtx, dialURL, &websocket.DialOptions{
		HTTPHeader: headers,
		HTTPClient: httpClient,
	})
	if err != nil {
		if (resp != nil && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden)) ||
			strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "403") {
			return fmt.Errorf("%w: %v", ErrCloudAuthFailed, err)
		}
		return fmt.Errorf("dial cloud websocket: %w", err)
	}
	defer wsConn.CloseNow()

	// 1. Read handshake ACK from Cloud
	_, ackData, err := wsConn.Read(dialCtx)
	if err != nil {
		if strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "403") {
			return fmt.Errorf("%w: %v", ErrCloudAuthFailed, err)
		}
		return fmt.Errorf("read handshake ack: %w", err)
	}

	var ack struct {
		Success   bool   `json:"success"`
		NodeID    string `json:"node_id"`
		ShortID   string `json:"short_id"`
		NodeCode  string `json:"node_code"`
		NodeName  string `json:"node_name"`
		PublicURL string `json:"public_url"`
		Message   string `json:"message"`
		Code      string `json:"code"`
	}
	if err := json.Unmarshal(ackData, &ack); err == nil {
		if !ack.Success && (ack.Code == "NODE_AUTH_FAILED" || ack.Code == "AUTH_TOKEN_REQUIRED" || ack.Code == "INVALID_NODE_TOKEN" || ack.Code == "NODE_DISABLED") {
			return fmt.Errorf("%w: %s", ErrCloudAuthFailed, ack.Message)
		}
		if ack.Success {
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
		publicURL := ack.PublicURL
		if code != "" {
			if canonical := resolvePublicURL(cfg.CloudURL, code); canonical != "" {
				publicURL = canonical
			}
		}
		if publicURL == "" {
			publicURL = ack.PublicURL
		}

		if publicURL != "" {
			c.logger.Info("connected to cloud tunnel", "public_url", publicURL, "code", code, "name", nodeName, "node_id", cfg.ServerID)
			fmt.Println("")
			fmt.Println("==================================================================")
			fmt.Printf("🚀 [TUNNEL] Edge Node connected to Cloud!\n")
			fmt.Printf("🏷️ Node Name:  %s\n", nodeName)
			fmt.Printf("🔖 Node Code:  %s\n", code)
			fmt.Printf("🌐 Public URL: %s\n", publicURL)
			fmt.Println("==================================================================")
			fmt.Println("")
		} else {
			c.logger.Info("connected to cloud in telemetry mode (unassigned node)", "code", code, "name", nodeName, "node_id", cfg.ServerID)
		}

		c.mu.Lock()
		c.isConnected = true
		c.authError = ""
		c.publicURL = publicURL
		c.nodeCode = code
		c.nodeName = nodeName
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
	}
}

	// 2. Wrap into streaming net.Conn and run Yamux multiplexer client
	netConn := websocket.NetConn(ctx, wsConn, websocket.MessageBinary)

	yamuxCfg := yamux.DefaultConfig()
	yamuxCfg.EnableKeepAlive = true
	yamuxCfg.KeepAliveInterval = 30 * time.Second
	yamuxCfg.LogOutput = io.Discard

	session, err := yamux.Client(netConn, yamuxCfg)
	if err != nil {
		c.mu.Lock()
		c.isConnected = false
		c.publicURL = ""
		statusCb := c.onConnectedStatus
		c.mu.Unlock()
		if statusCb != nil {
			statusCb(false, "", "", "")
		}
		return fmt.Errorf("create yamux client: %w", err)
	}
	defer func() {
		c.mu.Lock()
		c.isConnected = false
		c.publicURL = ""
		c.connectNotify = make(chan struct{})
		statusCb := c.onConnectedStatus
		c.mu.Unlock()
		if statusCb != nil {
			statusCb(false, "", "", "")
		}
		_ = session.Close()
	}()

	if onConnected != nil {
		onConnected()
	}

	// Start Telemetry sender in background
	telemetryCtx, telemetryCancel := context.WithCancel(ctx)
	defer telemetryCancel()
	go c.runTelemetryLoop(telemetryCtx, session)

	// 3. Accept virtual streams and serve them with Node's internal HTTP router
	for {
		stream, err := session.Accept()
		if err != nil {
			return fmt.Errorf("session accept: %w", err)
		}

		go func(s net.Conn) {
			c.mu.RLock()
			r := c.router
			c.mu.RUnlock()
			if r != nil {
				_ = http.Serve(newSingleConnListener(s), r)
			}
		}(stream)
	}
}
