package cloud

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

type mockTunnelUpdater struct {
	lastURL        string
	lastToken      string
	calls          int
	isConnected    bool
	publicURL      string
	nodeCode       string
	nodeName       string
	latencyMs      int64
	lastPingAt     string
	sessionMinutes int
	urlExpiresAt   string
}

func (m *mockTunnelUpdater) UpdateConfig(cloudURL, nodeToken string) {
	m.lastURL = cloudURL
	m.lastToken = nodeToken
	m.calls++
	if cloudURL == "" && nodeToken == "" {
		m.isConnected = false
		m.publicURL = ""
		m.nodeCode = ""
		m.nodeName = ""
	}
}

func (m *mockTunnelUpdater) GetStatus() (bool, string, string, string) {
	return m.isConnected, m.publicURL, m.nodeCode, m.nodeName
}

func (m *mockTunnelUpdater) GetAuthError() string {
	return ""
}

func (m *mockTunnelUpdater) WaitForConnection(ctx context.Context, timeout time.Duration) bool {
	return m.isConnected
}

func (m *mockTunnelUpdater) GetActiveConfig() (string, string) {
	return m.lastURL, m.lastToken
}

func (m *mockTunnelUpdater) GetMetrics() (int64, string, int, string) {
	if !m.isConnected {
		return -1, "", 0, ""
	}
	return m.latencyMs, m.lastPingAt, m.sessionMinutes, m.urlExpiresAt
}

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	schema := `
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("exec schema: %v", err)
	}
	return db
}

func TestCloudService_GetConfig_Default(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	updater := &mockTunnelUpdater{}
	svc := NewService(db, updater, "wss://cloud.ae.dev/api/v1/tunnel/connect", "ae-ntk-1234567890abcdef")

	cfg, err := svc.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}

	if !cfg.IsConfigured {
		t.Errorf("expected is_configured to be true")
	}
	if cfg.Status != "configured" {
		t.Errorf("expected status 'configured', got '%s'", cfg.Status)
	}
	if cfg.CloudURL != "https://cloud.ae.dev" {
		t.Errorf("expected clean cloudURL 'https://cloud.ae.dev', got '%s'", cfg.CloudURL)
	}
	if cfg.TokenPrefix != "ae-ntk-123..." {
		t.Errorf("expected prefix 'ae-ntk-123...', got '%s'", cfg.TokenPrefix)
	}
}

func TestCloudService_SaveConfig_Validation(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	updater := &mockTunnelUpdater{}
	svc := NewService(db, updater, "", "")

	// 1. Missing URL
	_, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "",
		NodeToken: "ae-ntk-test",
	})
	if err != ErrInvalidCloudURL {
		t.Errorf("expected ErrInvalidCloudURL, got %v", err)
	}

	// 2. Missing Token
	_, err = svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "",
	})
	if err != ErrInvalidNodeToken {
		t.Errorf("expected ErrInvalidNodeToken, got %v", err)
	}

	// 3. Invalid Token prefix (doesn't start with ae-)
	_, err = svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "raw-token-12345",
	})
	if err != ErrInvalidNodeToken {
		t.Errorf("expected ErrInvalidNodeToken for non-ae token, got %v", err)
	}
}

func TestCloudService_SaveConfig_SuccessAndNormalize(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	updater := &mockTunnelUpdater{}
	svc := NewService(db, updater, "", "")

	saved, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "ae-ntk-9999888877776666",
	})
	if err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	expectedCleanURL := "https://hub.kan.cloud"
	if saved.CloudURL != expectedCleanURL {
		t.Errorf("expected clean cloud_url '%s', got '%s'", expectedCleanURL, saved.CloudURL)
	}
	if !saved.IsConfigured {
		t.Errorf("expected is_configured to be true")
	}

	// Check tunnel updater called with clean cloud URL
	if updater.calls != 1 {
		t.Errorf("expected updater.calls == 1, got %d", updater.calls)
	}
	if updater.lastURL != expectedCleanURL {
		t.Errorf("expected updater.lastURL '%s', got '%s'", expectedCleanURL, updater.lastURL)
	}
	if updater.lastToken != "ae-ntk-9999888877776666" {
		t.Errorf("expected updater.lastToken 'ae-ntk-9999888877776666', got '%s'", updater.lastToken)
	}

	// 2. Empty token or masked token prefix must be rejected
	if _, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "",
	}); err != ErrInvalidNodeToken {
		t.Errorf("expected ErrInvalidNodeToken for empty token, got %v", err)
	}
	if _, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "ae-ntk-999...",
	}); err != ErrInvalidNodeToken {
		t.Errorf("expected ErrInvalidNodeToken for masked token, got %v", err)
	}
}

func TestCloudHandler_GetAndSave(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	updater := &mockTunnelUpdater{}
	svc := NewService(db, updater, "", "")
	h := NewHandler(svc)

	// 1. GET initial (unconfigured)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/cloud-config", nil)
	rr := httptest.NewRecorder()
	h.GetConfig(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var res map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := res["data"].(map[string]any)
	if data["is_configured"] != false {
		t.Errorf("expected is_configured == false")
	}

	// 2. POST save config
	bodyBytes, _ := json.Marshal(SaveConfigRequest{
		CloudURL:  "http://local.cloud:8080",
		NodeToken: "ae-ntk-abcdef0123456789",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/system/cloud-config", bytes.NewReader(bodyBytes))
	rr = httptest.NewRecorder()
	h.SaveConfig(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on SaveConfig, got %d: %s", rr.Code, rr.Body.String())
	}
	var saveRes map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &saveRes)
	saveData := saveRes["data"].(map[string]any)
	if saveData["cloud_url"] != "http://local.cloud:8080" {
		t.Errorf("unexpected cloud_url: %v", saveData["cloud_url"])
	}

	// 3. DELETE unlink config
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/system/cloud-config", nil)
	rr = httptest.NewRecorder()
	h.UnlinkConfig(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on UnlinkConfig, got %d", rr.Code)
	}
	var unlinkRes map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &unlinkRes)
	unlinkData := unlinkRes["data"].(map[string]any)
	if unlinkData["is_configured"] != false {
		t.Errorf("expected is_configured == false after unlink")
	}
}

func TestURLHelpers(t *testing.T) {
	// CleanCloudURL
	if CleanCloudURL("ws://172.20.10.2:8081/api/v1/tunnel/connect") != "http://172.20.10.2:8081" {
		t.Errorf("failed clean: %s", CleanCloudURL("ws://172.20.10.2:8081/api/v1/tunnel/connect"))
	}
	if CleanCloudURL("https://ae.kansoft.cloud/api/v1/tunnel/connect/") != "https://ae.kansoft.cloud" {
		t.Errorf("failed clean: %s", CleanCloudURL("https://ae.kansoft.cloud/api/v1/tunnel/connect/"))
	}
	if CleanCloudURL("ae.kansoft.cloud") != "https://ae.kansoft.cloud" {
		t.Errorf("failed clean: %s", CleanCloudURL("ae.kansoft.cloud"))
	}
	if CleanCloudURL("http://localhost:8081") != "http://localhost:8081" {
		t.Errorf("failed clean: %s", CleanCloudURL("http://localhost:8081"))
	}

	// BuildTunnelURL
	if BuildTunnelURL("172.20.10.2:8081") != "ws://172.20.10.2:8081/api/v1/tunnel/connect" {
		t.Errorf("failed build: %s", BuildTunnelURL("172.20.10.2:8081"))
	}
	if BuildTunnelURL("ae.kansoft.cloud") != "wss://ae.kansoft.cloud/api/v1/tunnel/connect" {
		t.Errorf("failed build: %s", BuildTunnelURL("ae.kansoft.cloud"))
	}
	if BuildTunnelURL("http://localhost:8081") != "ws://localhost:8081/api/v1/tunnel/connect" {
		t.Errorf("failed build: %s", BuildTunnelURL("http://localhost:8081"))
	}
	if BuildTunnelURL("https://ae.kansoft.cloud") != "wss://ae.kansoft.cloud/api/v1/tunnel/connect" {
		t.Errorf("failed build: %s", BuildTunnelURL("https://ae.kansoft.cloud"))
	}

	// ResolvePublicURL
	if ResolvePublicURL("172.20.10.2:8081", "abc12345") != "http://172.20.10.2:8081/t/abc12345" {
		t.Errorf("failed resolve: %s", ResolvePublicURL("172.20.10.2:8081", "abc12345"))
	}
	if ResolvePublicURL("ae.kansoft.cloud", "node1") != "https://ae.kansoft.cloud/t/node1" {
		t.Errorf("failed resolve: %s", ResolvePublicURL("ae.kansoft.cloud", "node1"))
	}
}

func TestCloudService_UnlinkConfig(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	updater := &mockTunnelUpdater{isConnected: true, publicURL: "https://hub.kan.cloud/t/test-node"}
	svc := NewService(db, updater, "https://hub.kan.cloud", "ae-env-1122334455667788")
	svc.unlinkDelay = 0

	unlinked, err := svc.UnlinkConfig(context.Background())
	if err != nil {
		t.Fatalf("UnlinkConfig failed: %v", err)
	}

	if unlinked.IsConfigured {
		t.Errorf("expected is_configured to be false")
	}
	if unlinked.Status != "unconfigured" {
		t.Errorf("expected status 'unconfigured', got '%s'", unlinked.Status)
	}
	if unlinked.CloudURL != "https://hub.kan.cloud" {
		t.Errorf("expected env cloud_url to be preserved as hint, got '%s'", unlinked.CloudURL)
	}
	if unlinked.TokenPrefix != "" {
		t.Errorf("expected empty token_prefix after unlink, got '%s'", unlinked.TokenPrefix)
	}
	if updater.lastURL != "" || updater.lastToken != "" {
		t.Errorf("expected empty updater values, got url '%s' token '%s'", updater.lastURL, updater.lastToken)
	}

	// GetConfig must stay unconfigured even with envNodeToken set
	afterGet, err := svc.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("GetConfig after unlink failed: %v", err)
	}
	if afterGet.IsConfigured || afterGet.Status != "unconfigured" || afterGet.TokenPrefix != "" {
		t.Errorf("expected unconfigured state after unlink, got %+v", afterGet)
	}

	// Saving a new token clears cloud_unlinked and uses envCloudURL when req.CloudURL is empty
	reconnected, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		NodeToken: "ae-ntk-1122334455667788",
	})
	if err != nil {
		t.Fatalf("SaveConfig after unlink failed: %v", err)
	}
	if !reconnected.IsConfigured || reconnected.CloudURL != "https://hub.kan.cloud" {
		t.Errorf("expected reconfigured state, got %+v", reconnected)
	}
}

func TestCloudService_SaveConfig_BlocksWhenConnected(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	updater := &mockTunnelUpdater{isConnected: true}
	svc := NewService(db, updater, "https://hub.kan.cloud", "")
	h := NewHandler(svc)

	// 1. Service rejects when connected
	_, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		NodeToken: "ae-ntk-1122334455667788",
	})
	if err != ErrAlreadyConnected {
		t.Fatalf("expected ErrAlreadyConnected, got %v", err)
	}

	// 2. Handler returns 409 Conflict with cloud_already_connected
	bodyBytes, _ := json.Marshal(SaveConfigRequest{
		NodeToken: "ae-ntk-1122334455667788",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/cloud-config", bytes.NewReader(bodyBytes))
	rr := httptest.NewRecorder()
	h.SaveConfig(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict, got %d: %s", rr.Code, rr.Body.String())
	}
	var errRes map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &errRes); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	errObj := errRes["error"].(map[string]any)
	if errObj["code"] != "cloud_already_connected" {
		t.Errorf("expected error code 'cloud_already_connected', got %v", errObj["code"])
	}

	// 3. When disconnected (e.g. unauthorized / configured), SaveConfig is allowed
	updater.isConnected = false
	saved, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		NodeToken: "ae-ntk-2233445566778899",
	})
	if err != nil {
		t.Fatalf("expected SaveConfig to succeed when not connected, got %v", err)
	}
	if saved.CloudURL != "https://hub.kan.cloud" || !saved.IsConfigured {
		t.Errorf("unexpected saved config: %+v", saved)
	}
}

func TestCloudService_GetPublicStatus_MetricsAndRedaction(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	exp := time.Now().UTC().Add(45 * time.Minute).Format(time.RFC3339)
	updater := &mockTunnelUpdater{
		lastURL:        "https://hub.kan.cloud",
		lastToken:      "ae-secret-token-123456",
		isConnected:    true,
		publicURL:      "https://hub.kan.cloud/t/n-xyz123",
		nodeCode:       "n-xyz123",
		nodeName:       "Node A",
		latencyMs:      28,
		lastPingAt:     time.Now().UTC().Format(time.RFC3339),
		sessionMinutes: 60,
		urlExpiresAt:   exp,
	}
	svc := NewService(db, updater, "https://hub.kan.cloud", "")

	cfg, err := svc.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfg.LatencyMs != 28 || cfg.SessionMinutes != 60 || cfg.URLExpiresAt != exp {
		t.Fatalf("unexpected cloud metrics: %+v", cfg)
	}
	if cfg.ServerTime == "" {
		t.Fatalf("expected cfg.ServerTime to be set")
	}
	if _, err := time.Parse(time.RFC3339, cfg.ServerTime); err != nil {
		t.Fatalf("invalid cfg.ServerTime %q: %v", cfg.ServerTime, err)
	}

	pub := svc.GetPublicStatus(context.Background())
	raw, _ := json.Marshal(pub)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if _, hasToken := m["token_prefix"]; hasToken {
		t.Fatalf("GetPublicStatus must not expose token_prefix")
	}
	if _, hasCloudURL := m["cloud_url"]; hasCloudURL {
		t.Fatalf("GetPublicStatus must not expose cloud_url")
	}
	if pub.LatencyMs != 28 || pub.PublicURL != "https://hub.kan.cloud/t/n-xyz123" || pub.URLExpiresAt != exp {
		t.Fatalf("unexpected public status: %+v", pub)
	}
	if pub.ServerTime == "" {
		t.Fatalf("expected pub.ServerTime to be set")
	}
	if _, err := time.Parse(time.RFC3339, pub.ServerTime); err != nil {
		t.Fatalf("invalid pub.ServerTime %q: %v", pub.ServerTime, err)
	}
}
