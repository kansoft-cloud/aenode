package cloud

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/database"
)

var (
	ErrInvalidCloudURL  = errors.New("INVALID_CLOUD_URL")
	ErrInvalidNodeToken = errors.New("INVALID_NODE_TOKEN")
	ErrAlreadyConnected = errors.New("CLOUD_ALREADY_CONNECTED")
)

// CleanCloudURL chuẩn hóa địa chỉ máy chủ Cloud hiển thị cho người dùng,
// loại bỏ endpoint nội bộ /api/v1/tunnel/connect và các tiền tố ws:// / wss:// nếu có,
// và tự động bổ sung scheme http(s):// nếu người dùng chỉ nhập domain / IP:port.
func CleanCloudURL(input string) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return ""
	}
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	if strings.HasSuffix(s, "/api/v1/tunnel/connect") {
		s = strings.TrimSuffix(s, "/api/v1/tunnel/connect")
	}
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}

	// Chuyển ws(s):// thành http(s):// để người dùng thấy địa chỉ web sạch
	if strings.HasPrefix(s, "ws://") {
		s = "http://" + strings.TrimPrefix(s, "ws://")
	} else if strings.HasPrefix(s, "wss://") {
		s = "https://" + strings.TrimPrefix(s, "wss://")
	} else if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		hostOnly := s
		if idx := strings.Index(hostOnly, "/"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if idx := strings.Index(hostOnly, ":"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
			s = "http://" + s
		} else {
			s = "https://" + s
		}
	}
	return s
}

// BuildTunnelURL tạo địa chỉ WebSocket nội bộ để kết nối Yamux tunnel.
func BuildTunnelURL(cloudURL string) string {
	s := CleanCloudURL(cloudURL)
	if s == "" {
		return ""
	}

	var wsURL string
	if strings.HasPrefix(s, "http://") {
		wsURL = "ws://" + strings.TrimPrefix(s, "http://")
	} else if strings.HasPrefix(s, "https://") {
		wsURL = "wss://" + strings.TrimPrefix(s, "https://")
	} else {
		hostOnly := s
		if idx := strings.Index(hostOnly, "/"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if idx := strings.Index(hostOnly, ":"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
			wsURL = "ws://" + s
		} else {
			wsURL = "wss://" + s
		}
	}

	return strings.TrimRight(wsURL, "/") + "/api/v1/tunnel/connect"
}

// ResolvePublicURL tạo URL truy cập công khai duy nhất theo định dạng protocol://host:port/t/{code}
func ResolvePublicURL(cloudURL, nodeCode string) string {
	s := CleanCloudURL(cloudURL)
	code := strings.TrimSpace(nodeCode)
	if s == "" || code == "" {
		return ""
	}

	var baseHTTP string
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		baseHTTP = s
	} else {
		hostOnly := s
		if idx := strings.Index(hostOnly, "/"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if idx := strings.Index(hostOnly, ":"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
			baseHTTP = "http://" + s
		} else {
			baseHTTP = "https://" + s
		}
	}
	return fmt.Sprintf("%s/t/%s", strings.TrimRight(baseHTTP, "/"), code)
}

type TunnelUpdater interface {
	UpdateConfig(cloudURL, nodeToken string)
	GetStatus() (isConnected bool, publicURL, nodeCode, nodeName string)
	GetAuthError() string
	WaitForConnection(ctx context.Context, timeout time.Duration) bool
	GetActiveConfig() (cloudURL, nodeToken string)
	GetMetrics() (latencyMs int64, lastPingAt string, sessionMinutes int, urlExpiresAt string)
}

type Service struct {
	db              *sql.DB
	tunnelClient    TunnelUpdater
	envCloudURL     string
	envNodeToken    string
	mu              sync.Mutex
	unlinkDelay     time.Duration
	unlinkTimer     *time.Timer
	onConfigChanged func()
}

func (s *Service) SetOnConfigChanged(fn func()) {
	s.mu.Lock()
	s.onConfigChanged = fn
	s.mu.Unlock()
}

func (s *Service) notifyConfigChanged() {
	s.mu.Lock()
	fn := s.onConfigChanged
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func NewService(db *sql.DB, tunnelClient TunnelUpdater, envCloudURL, envNodeToken string) *Service {
	return &Service{
		db:           db,
		tunnelClient: tunnelClient,
		envCloudURL:  envCloudURL,
		envNodeToken: envNodeToken,
		unlinkDelay:  300 * time.Millisecond,
	}
}

func (s *Service) isUnlinked() bool {
	val, _ := database.GetSetting(s.db, "cloud_unlinked")
	return val == "true"
}

func (s *Service) unlinkedConfig() *Config {
	return &Config{
		CloudURL:     CleanCloudURL(s.envCloudURL),
		IsConfigured: false,
		IsConnected:  false,
		Status:       "unconfigured",
		LatencyMs:    -1,
	}
}

func (s *Service) GetConfig(ctx context.Context) (*Config, error) {
	if s.isUnlinked() {
		return s.unlinkedConfig(), nil
	}

	var cloudURL, nodeToken string
	if s.tunnelClient != nil {
		cloudURL, nodeToken = s.tunnelClient.GetActiveConfig()
	}
	if cloudURL == "" {
		if s.envCloudURL != "" {
			cloudURL = s.envCloudURL
		} else {
			cloudURL, _ = database.GetSetting(s.db, "cloud_tunnel_url")
		}
	}
	cloudURL = CleanCloudURL(cloudURL)

	if nodeToken == "" {
		if s.envNodeToken != "" {
			nodeToken = s.envNodeToken
		} else {
			nodeToken, _ = database.GetSetting(s.db, "cloud_node_token")
		}
	}

	publicURL, _ := database.GetSetting(s.db, "cloud_public_url")
	nodeCode, _ := database.GetSetting(s.db, "cloud_node_code")
	nodeName, _ := database.GetSetting(s.db, "cloud_node_name")

	isConnected := false
	authError := ""
	latencyMs := int64(-1)
	lastPingAt := ""
	sessionMinutes := 0
	urlExpiresAt := ""
	if s.tunnelClient != nil {
		var livePublicURL, liveCode, liveName string
		isConnected, livePublicURL, liveCode, liveName = s.tunnelClient.GetStatus()
		authError = s.tunnelClient.GetAuthError()
		latencyMs, lastPingAt, sessionMinutes, urlExpiresAt = s.tunnelClient.GetMetrics()
		if livePublicURL != "" {
			publicURL = livePublicURL
		}
		if liveCode != "" {
			nodeCode = liveCode
		}
		if liveName != "" {
			nodeName = liveName
		}
	}

	isConfigured := cloudURL != "" && nodeToken != ""
	status := "unconfigured"
	if isConfigured {
		if isConnected {
			status = "connected"
		} else if authError != "" {
			status = "unauthorized"
		} else {
			status = "configured"
		}
	}

	tokenPrefix := ""
	if len(nodeToken) >= 10 {
		tokenPrefix = nodeToken[:10] + "..."
	}

	return &Config{
		CloudURL:       cloudURL,
		TokenPrefix:    tokenPrefix,
		PublicURL:      publicURL,
		NodeCode:       nodeCode,
		NodeName:       nodeName,
		IsConfigured:   isConfigured,
		IsConnected:    isConnected,
		AuthError:      authError,
		Status:         status,
		LatencyMs:      latencyMs,
		LastPingAt:     lastPingAt,
		SessionMinutes: sessionMinutes,
		URLExpiresAt:   urlExpiresAt,
		ServerTime:     time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// GetPublicStatus trả về trạng thái Cloud an toàn (không lộ token/cloud_url) cho Overview và WS.
func (s *Service) GetPublicStatus(ctx context.Context) PublicStatus {
	cfg, err := s.GetConfig(ctx)
	if err != nil || cfg == nil {
		return PublicStatus{
			Status:    "unconfigured",
			LatencyMs: -1,
		}
	}
	return PublicStatus{
		Status:         cfg.Status,
		IsConfigured:   cfg.IsConfigured,
		IsConnected:    cfg.IsConnected,
		PublicURL:      cfg.PublicURL,
		NodeCode:       cfg.NodeCode,
		NodeName:       cfg.NodeName,
		AuthError:      cfg.AuthError,
		LatencyMs:      cfg.LatencyMs,
		LastPingAt:     cfg.LastPingAt,
		SessionMinutes: cfg.SessionMinutes,
		URLExpiresAt:   cfg.URLExpiresAt,
		ServerTime:     cfg.ServerTime,
	}
}

func (s *Service) SaveConfig(ctx context.Context, req SaveConfigRequest) (*Config, error) {
	unlinked := s.isUnlinked()
	if !unlinked && s.tunnelClient != nil {
		if isConnected, _, _, _ := s.tunnelClient.GetStatus(); isConnected {
			return nil, ErrAlreadyConnected
		}
	}

	rawURL := strings.TrimSpace(s.envCloudURL)
	if rawURL == "" {
		rawURL = strings.TrimSpace(req.CloudURL)
	}
	if rawURL == "" {
		rawURL, _ = database.GetSetting(s.db, "cloud_tunnel_url")
	}

	cleanURL := CleanCloudURL(rawURL)
	if cleanURL == "" {
		return nil, ErrInvalidCloudURL
	}

	nodeToken := strings.TrimSpace(req.NodeToken)
	if nodeToken == "" || !strings.HasPrefix(nodeToken, "ae-") || len(nodeToken) < 16 || strings.HasSuffix(nodeToken, "...") {
		return nil, ErrInvalidNodeToken
	}

	s.mu.Lock()
	if s.unlinkTimer != nil {
		s.unlinkTimer.Stop()
		s.unlinkTimer = nil
	}
	s.mu.Unlock()

	// Xóa cờ ngắt kết nối và trạng thái kết nối cũ trước khi lưu cấu hình mới
	_ = database.SetSetting(s.db, "cloud_unlinked", "")
	_ = database.SetSetting(s.db, "cloud_public_url", "")
	_ = database.SetSetting(s.db, "cloud_node_code", "")
	_ = database.SetSetting(s.db, "cloud_node_name", "")

	if err := database.SetSetting(s.db, "cloud_tunnel_url", cleanURL); err != nil {
		return nil, err
	}
	if err := database.SetSetting(s.db, "cloud_node_token", nodeToken); err != nil {
		return nil, err
	}

	if s.tunnelClient != nil {
		s.tunnelClient.UpdateConfig(cleanURL, nodeToken)
		// Đợi tối đa 3 giây để handshake nhận code và name mới từ Cloud Server
		s.tunnelClient.WaitForConnection(ctx, 3*time.Second)
	}

	s.notifyConfigChanged()
	return s.GetConfig(ctx)
}

func (s *Service) UnlinkConfig(ctx context.Context) (*Config, error) {
	_ = database.SetSetting(s.db, "cloud_tunnel_url", "")
	_ = database.SetSetting(s.db, "cloud_node_token", "")
	_ = database.SetSetting(s.db, "cloud_public_url", "")
	_ = database.SetSetting(s.db, "cloud_node_code", "")
	_ = database.SetSetting(s.db, "cloud_node_name", "")
	if err := database.SetSetting(s.db, "cloud_unlinked", "true"); err != nil {
		return nil, err
	}

	s.mu.Lock()
	if s.unlinkTimer != nil {
		s.unlinkTimer.Stop()
		s.unlinkTimer = nil
	}
	if s.tunnelClient != nil {
		if s.unlinkDelay <= 0 {
			s.tunnelClient.UpdateConfig("", "")
		} else {
			tc := s.tunnelClient
			// Trì hoãn đóng tunnel để HTTP 200 kịp trả về khi người dùng thao tác qua Cloud Public URL
			s.unlinkTimer = time.AfterFunc(s.unlinkDelay, func() {
				tc.UpdateConfig("", "")
			})
		}
	}
	s.mu.Unlock()

	s.notifyConfigChanged()
	return s.unlinkedConfig(), nil
}
