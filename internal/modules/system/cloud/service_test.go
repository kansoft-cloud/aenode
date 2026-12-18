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
	lastURL     string
	lastToken   string
	calls       int
	isConnected bool
	publicURL   string
	nodeCode    string
	nodeName    string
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

	// 2. Save again with masked token prefix e.g. "ae-ntk-999..."
	savedAgain, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "ae-ntk-999...",
	})
	if err != nil {
		t.Fatalf("SaveConfig with masked prefix failed: %v", err)
	}
	if savedAgain.TokenPrefix != "ae-ntk-999..." {
		t.Errorf("expected preserved token prefix, got %s", savedAgain.TokenPrefix)
	}
	if updater.lastToken != "ae-ntk-9999888877776666" {
		t.Errorf("expected preserved token, got '%s'", updater.lastToken)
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
	svc := NewService(db, updater, "", "")

	_, err := svc.SaveConfig(context.Background(), SaveConfigRequest{
		CloudURL:  "https://hub.kan.cloud",
		NodeToken: "ae-ntk-1122334455667788",
	})
	if err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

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
	if updater.lastURL != "" || updater.lastToken != "" {
		t.Errorf("expected empty updater values, got url '%s' token '%s'", updater.lastURL, updater.lastToken)
	}
}
