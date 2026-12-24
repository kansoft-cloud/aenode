package overview

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sysmetrics "github.com/kansoft-cloud/aenode/internal/modules/system/metrics"
	_ "modernc.org/sqlite"
)

type mockMetricsProvider struct {
	snapshot sysmetrics.Snapshot
}

func (m *mockMetricsProvider) GetSnapshot() sysmetrics.Snapshot {
	return m.snapshot
}

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite in memory: %v", err)
	}

	schema := `
	CREATE TABLE controllers (
		id TEXT PRIMARY KEY,
		is_enabled INTEGER NOT NULL DEFAULT 1,
		is_online INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE devices (
		id TEXT PRIMARY KEY,
		is_enabled INTEGER NOT NULL DEFAULT 1,
		primary_command_io_point_id TEXT,
		primary_feedback_io_point_id TEXT
	);

	CREATE TABLE io_points (
		id TEXT PRIMARY KEY,
		controller_id TEXT NOT NULL,
		device_id TEXT
	);

	CREATE TABLE automations (
		id TEXT PRIMARY KEY,
		is_enabled INTEGER NOT NULL DEFAULT 1
	);

	CREATE TABLE scenes (
		id TEXT PRIMARY KEY,
		is_running INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE activity_logs (
		id TEXT PRIMARY KEY,
		source_type TEXT NOT NULL,
		source_id TEXT,
		source_name TEXT NOT NULL,
		action_type TEXT NOT NULL,
		target_type TEXT NOT NULL,
		target_id TEXT,
		target_name TEXT,
		details TEXT NOT NULL,
		status TEXT NOT NULL,
		error_code TEXT,
		error_message TEXT,
		duration_ms INTEGER NOT NULL,
		created_at TEXT NOT NULL
	);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}

	return db
}

func TestOverviewService_GetOverview(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	now := time.Now().UTC()
	nowRFC := now.Format(time.RFC3339)

	// Seed controllers: 3 total, 1 online+enabled ('c1'), 1 offline ('c2'), 1 disabled+online ('c3')
	_, _ = db.Exec(`INSERT INTO controllers (id, is_enabled, is_online) VALUES ('c1', 1, 1), ('c2', 1, 0), ('c3', 0, 1);`)

	// Seed io_points + devices:
	// d1: enabled, primary_command -> c1 (online+enabled) => active
	// d2: enabled, fallback device_id -> c1 (online+enabled) => active
	// d3: enabled, primary_feedback -> c2 (offline) => not active
	// d4: disabled, primary_command -> c1 (online+enabled) => not active
	// d5: enabled, no io_points => not active
	_, _ = db.Exec(`INSERT INTO io_points (id, controller_id, device_id) VALUES ('p1', 'c1', NULL), ('p2', 'c1', 'd2'), ('p3', 'c2', NULL);`)
	_, _ = db.Exec(`
		INSERT INTO devices (id, is_enabled, primary_command_io_point_id, primary_feedback_io_point_id) VALUES
		('d1', 1, 'p1', NULL),
		('d2', 1, NULL, NULL),
		('d3', 1, NULL, 'p3'),
		('d4', 0, 'p1', NULL),
		('d5', 1, NULL, NULL);
	`)

	// Seed automations: 2 total, 1 enabled
	_, _ = db.Exec(`INSERT INTO automations (id, is_enabled) VALUES ('r1', 1), ('r2', 0);`)

	// Seed scenes: 2 total, 1 active
	_, _ = db.Exec(`INSERT INTO scenes (id, is_running) VALUES ('s1', 1), ('s2', 0);`)

	// Seed activity logs: 1 failure within 24h, 1 rule fire, 1 scene execute
	_, _ = db.Exec(`
		INSERT INTO activity_logs (id, source_type, source_name, action_type, target_type, target_name, details, status, duration_ms, created_at)
		VALUES
		('a1', 'rule', 'Quạt hút Auto', 'rule_fire', 'device', 'Quạt hút', '{}', 'success', 10, ?),
		('a2', 'manual', 'Khoa Admin', 'iopoint_write', 'io_point', 'Relay 1', '{}', 'failure', 5, ?),
		('a3', 'scene', 'Tưới sáng', 'scene_execute', 'scene', 'Tưới sáng', '{}', 'success', 20, ?);
	`, nowRFC, nowRFC, nowRFC)

	mockMetrics := &mockMetricsProvider{
		snapshot: sysmetrics.Snapshot{
			System: sysmetrics.SystemInfoMetrics{
				UptimeSec: 3600,
			},
			Health: sysmetrics.HealthMetrics{
				Score:  95,
				Status: "good",
			},
			CPU: sysmetrics.CPUMetrics{
				Percent: 12.5,
			},
			Memory: sysmetrics.MemoryMetrics{
				Percent:    45.0,
				UsedBytes:  450000000,
				TotalBytes: 1000000000,
			},
			Disk: sysmetrics.DiskMetrics{
				Percent:    30.0,
				UsedBytes:  300000000,
				TotalBytes: 1000000000,
			},
			Network: sysmetrics.NetworkMetrics{
				RxBytesPerSec: 1024,
				TxBytesPerSec: 2048,
			},
			Database: sysmetrics.DatabaseMetrics{
				SizeBytes:          4200000,
				EstimatedGzipBytes: 1100000,
			},
		},
	}

	svc := NewService(db, mockMetrics)
	data, err := svc.GetOverview(context.Background())
	if err != nil {
		t.Fatalf("GetOverview error: %v", err)
	}

	// Verify Health
	if data.Health.Score != 95 || data.Health.Status != "good" || data.Health.UptimeSec != 3600 {
		t.Errorf("unexpected health data: %+v", data.Health)
	}
	if data.Health.DBSizeBytes != 4200000 || data.Health.DBEstimatedGzipBytes != 1100000 {
		t.Errorf("unexpected db size metrics: %+v", data.Health)
	}

	// Verify KPIs
	if data.KPIs.Controllers.Total != 3 || data.KPIs.Controllers.Active != 1 {
		t.Errorf("unexpected controller KPIs: %+v", data.KPIs.Controllers)
	}
	if data.KPIs.Devices.Total != 5 || data.KPIs.Devices.Active != 2 {
		t.Errorf("unexpected device KPIs: %+v", data.KPIs.Devices)
	}
	if data.KPIs.Rules.Total != 2 || data.KPIs.Rules.Active != 1 || data.KPIs.Rules.Runs24h != 1 {
		t.Errorf("unexpected rule KPIs: %+v", data.KPIs.Rules)
	}
	if data.KPIs.Scenes.Total != 2 || data.KPIs.Scenes.Active != 1 || data.KPIs.Scenes.Runs24h != 1 {
		t.Errorf("unexpected scene KPIs: %+v", data.KPIs.Scenes)
	}
	if data.KPIs.Alerts.Active != 1 || data.KPIs.Alerts.Total != 1 {
		t.Errorf("unexpected alert KPIs: %+v", data.KPIs.Alerts)
	}

	// Verify Chart
	if len(data.Chart24h) != 24 {
		t.Errorf("expected 24 chart points, got %d", len(data.Chart24h))
	}

	// Verify Recent Activities
	if len(data.RecentActivities) != 3 {
		t.Errorf("expected 3 recent activities, got %d", len(data.RecentActivities))
	}
}

func TestOverviewHandler_GetOverview(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	svc := NewService(db, &mockMetricsProvider{})
	handler := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil)
	rec := httptest.NewRecorder()

	handler.GetOverview(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Success bool         `json:"success"`
		Data    OverviewData `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.Success {
		t.Errorf("expected success: true")
	}
	if len(resp.Data.Chart24h) != 24 {
		t.Errorf("expected 24 chart points, got %d", len(resp.Data.Chart24h))
	}
}

func TestOverviewService_RecentActivitiesLimitAndDedupe(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	now := time.Now().UTC()
	for i := 0; i < 12; i++ {
		ts := now.Add(time.Duration(i) * time.Second).Format(time.RFC3339)
		_, err := db.Exec(`
			INSERT INTO activity_logs (id, source_type, source_name, action_type, target_type, target_name, details, status, duration_ms, created_at)
			VALUES (?, 'rule', 'Test', 'rule_fire', 'device', 'Test', '{}', 'success', 5, ?);
		`, string(rune('a'+i)), ts)
		if err != nil {
			t.Fatalf("failed to seed activity log %d: %v", i, err)
		}
	}

	svc := NewService(db, &mockMetricsProvider{})
	data, err := svc.GetOverview(context.Background())
	if err != nil {
		t.Fatalf("GetOverview error: %v", err)
	}

	if len(data.RecentActivities) != 10 {
		t.Fatalf("expected 10 recent activities, got %d", len(data.RecentActivities))
	}
	for i, act := range data.RecentActivities {
		if act.Subtitle != "" {
			t.Errorf("activity[%d] expected empty subtitle when title == subtitle, got %q", i, act.Subtitle)
		}
		if act.DurationMs != 5 {
			t.Errorf("activity[%d] expected duration_ms=5, got %d", i, act.DurationMs)
		}
	}
}

type mockCloudStatusProvider struct {
	cloud OverviewCloud
}

func (m mockCloudStatusProvider) GetOverviewCloud(_ context.Context) OverviewCloud {
	return m.cloud
}

func TestOverviewService_CloudStatusProvider(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	svc := NewService(db, &mockMetricsProvider{})
	data, err := svc.GetOverview(context.Background())
	if err != nil {
		t.Fatalf("GetOverview nil provider: %v", err)
	}
	if data.Cloud.Status != "unconfigured" || data.Cloud.LatencyMs != -1 {
		t.Fatalf("expected default unconfigured cloud status, got %+v", data.Cloud)
	}

	svc.SetCloudStatusProvider(mockCloudStatusProvider{
		cloud: OverviewCloud{
			Status:         "connected",
			IsConfigured:   true,
			IsConnected:    true,
			PublicURL:      "https://hub.kan.cloud/t/n-abc123",
			LatencyMs:      42,
			SessionMinutes: 60,
			URLExpiresAt:   "2026-12-20T15:00:00Z",
		},
	})
	data, err = svc.GetOverview(context.Background())
	if err != nil {
		t.Fatalf("GetOverview with provider: %v", err)
	}
	if !data.Cloud.IsConnected || data.Cloud.LatencyMs != 42 || data.Cloud.PublicURL != "https://hub.kan.cloud/t/n-abc123" {
		t.Fatalf("unexpected overview cloud status: %+v", data.Cloud)
	}
}
