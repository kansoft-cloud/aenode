package overview

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	sysmetrics "github.com/kansoft-cloud/aenode/internal/modules/system/metrics"
)

// MetricsProvider interface lấy snapshot chỉ số hệ thống.
type MetricsProvider interface {
	GetSnapshot() sysmetrics.Snapshot
}

// NetworkMetricsProvider cung cấp thống kê lưu lượng mạng tổng hợp của các controller.
type NetworkMetricsProvider interface {
	GetAggregate() controller.AggregateNetworkSnapshot
}

// CloudStatusProvider cung cấp trạng thái Cloud Tunnel an toàn cho Overview.
type CloudStatusProvider interface {
	GetOverviewCloud(ctx context.Context) OverviewCloud
}

// Service tổng hợp dữ liệu cho màn hình Tổng quan (Overview).
type Service struct {
	db             *sql.DB
	metricsSvc     MetricsProvider
	cloudProvider  CloudStatusProvider
	netMetricsProv NetworkMetricsProvider
}

// NewService tạo mới Overview Service.
func NewService(db *sql.DB, metricsSvc MetricsProvider) *Service {
	return &Service{
		db:         db,
		metricsSvc: metricsSvc,
	}
}

// SetCloudStatusProvider gắn provider lấy trạng thái Cloud Tunnel cho Overview.
func (s *Service) SetCloudStatusProvider(p CloudStatusProvider) {
	s.cloudProvider = p
}

// SetNetworkMetricsProvider gắn provider lấy thống kê mạng tổng hợp của controller cho Overview.
func (s *Service) SetNetworkMetricsProvider(p NetworkMetricsProvider) {
	s.netMetricsProv = p
}

// GetOverview lấy toàn bộ dữ liệu tổng hợp tức thì.
func (s *Service) GetOverview(ctx context.Context) (*OverviewData, error) {
	data := &OverviewData{
		Chart24h:         make([]OverviewChartPoint, 0, 24),
		RecentActivities: make([]OverviewRecentActivity, 0, 10),
	}

	// 1. Health & Hardware Resources
	if s.metricsSvc != nil {
		snap := s.metricsSvc.GetSnapshot()
		data.Health = OverviewHealth{
			Score:                snap.Health.Score,
			Status:               snap.Health.Status,
			UptimeSec:            snap.System.UptimeSec,
			CPUPercent:           snap.CPU.Percent,
			MemoryPercent:        snap.Memory.Percent,
			MemoryUsedBytes:      snap.Memory.UsedBytes,
			MemoryTotalBytes:     snap.Memory.TotalBytes,
			DiskPercent:          snap.Disk.Percent,
			DiskUsedBytes:        snap.Disk.UsedBytes,
			DiskTotalBytes:       snap.Disk.TotalBytes,
			NetworkRxBytesPerSec: float64(snap.Network.RxBytesPerSec),
			NetworkTxBytesPerSec: float64(snap.Network.TxBytesPerSec),
			DBSizeBytes:          snap.Database.SizeBytes,
			DBEstimatedGzipBytes: snap.Database.EstimatedGzipBytes,
		}
	}

	// 1b. Cloud Tunnel Status
	if s.cloudProvider != nil {
		data.Cloud = s.cloudProvider.GetOverviewCloud(ctx)
	} else {
		data.Cloud = OverviewCloud{
			Status:    "unconfigured",
			LatencyMs: -1,
		}
	}

	// 2. KPIs
	kpis, err := s.queryKPIs(ctx)
	if err != nil {
		return nil, fmt.Errorf("query overview kpis: %w", err)
	}
	data.KPIs = kpis

	if s.netMetricsProv != nil {
		agg := s.netMetricsProv.GetAggregate()
		data.ControllerNetwork = &agg
	}

	// 3. 24h Activity Chart Points
	chartPoints, err := s.query24hChart(ctx)
	if err != nil {
		return nil, fmt.Errorf("query overview chart 24h: %w", err)
	}
	data.Chart24h = chartPoints

	// 4. Recent Activities (Top 6)
	recent, err := s.queryRecentActivities(ctx)
	if err != nil {
		return nil, fmt.Errorf("query overview recent activities: %w", err)
	}
	data.RecentActivities = recent

	return data, nil
}

func (s *Service) queryKPIs(ctx context.Context) (OverviewKPIs, error) {
	var kpis OverviewKPIs

	// Controllers: online & enabled / total
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN is_enabled = 1 AND is_online = 1 THEN 1 ELSE 0 END), 0)
		FROM controllers;
	`).Scan(&kpis.Controllers.Total, &kpis.Controllers.Active)
	if err != nil && err != sql.ErrNoRows {
		return kpis, fmt.Errorf("count controllers: %w", err)
	}

	// Devices: online (device enabled + linked controller enabled & online) / total
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN d.is_enabled = 1 AND c.is_enabled = 1 AND c.is_online = 1 THEN 1 ELSE 0 END), 0)
		FROM devices d
		LEFT JOIN io_points pc ON d.primary_command_io_point_id = pc.id
		LEFT JOIN io_points pf ON d.primary_feedback_io_point_id = pf.id
		LEFT JOIN controllers c ON c.id = COALESCE(
			pc.controller_id,
			pf.controller_id,
			(SELECT controller_id FROM io_points WHERE device_id = d.id LIMIT 1)
		);
	`).Scan(&kpis.Devices.Total, &kpis.Devices.Active)
	if err != nil && err != sql.ErrNoRows {
		return kpis, fmt.Errorf("count devices: %w", err)
	}

	// Automations: active (is_enabled = 1) / total
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN is_enabled = 1 THEN 1 ELSE 0 END), 0)
		FROM automations;
	`).Scan(&kpis.Rules.Total, &kpis.Rules.Active)
	if err != nil && err != sql.ErrNoRows {
		return kpis, fmt.Errorf("count automations: %w", err)
	}

	// Scenes: active (is_running = 1) / total
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN is_running = 1 THEN 1 ELSE 0 END), 0)
		FROM scenes;
	`).Scan(&kpis.Scenes.Total, &kpis.Scenes.Active)
	if err != nil && err != sql.ErrNoRows {
		return kpis, fmt.Errorf("count scenes: %w", err)
	}

	// Alerts: failures in last 24h (active) / total failures in last 7 days
	now := time.Now().UTC()
	cutoff24h := now.Add(-24 * time.Hour).Format(time.RFC3339)
	cutoff7d := now.Add(-7 * 24 * time.Hour).Format(time.RFC3339)

	_ = s.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN source_type IN ('rule', 'automation_rule') OR action_type = 'rule_fire' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN source_type = 'scene' OR action_type IN ('scene_execute', 'run_scene') THEN 1 ELSE 0 END), 0)
		FROM activity_logs
		WHERE created_at >= ?;
	`, cutoff24h).Scan(&kpis.Rules.Runs24h, &kpis.Scenes.Runs24h)

	_ = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM activity_logs
		WHERE status IN ('failure', 'error') AND created_at >= ?;
	`, cutoff24h).Scan(&kpis.Alerts.Active)

	_ = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM activity_logs
		WHERE status IN ('failure', 'error') AND created_at >= ?;
	`, cutoff7d).Scan(&kpis.Alerts.Total)

	return kpis, nil
}

func (s *Service) query24hChart(ctx context.Context) ([]OverviewChartPoint, error) {
	now := time.Now()
	// Tạo trước 24 điểm giờ liên tục
	points := make([]OverviewChartPoint, 24)
	hourKeys := make([]string, 24)
	ruleMap := make(map[string]int)
	ioMap := make(map[string]int)

	startTime := now.Add(-23 * time.Hour).Truncate(time.Hour)
	for i := 0; i < 24; i++ {
		t := startTime.Add(time.Duration(i) * time.Hour)
		hourKey := t.UTC().Format("2006-01-02 15:00:00")
		hourKeys[i] = hourKey
		points[i] = OverviewChartPoint{
			Hour:     t.Format("15:00"),
			RuleRuns: 0,
			IOEvents: 0,
		}
	}

	startRFC := startTime.UTC().Format(time.RFC3339)
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			strftime('%Y-%m-%d %H:00:00', created_at) AS hour_slot,
			CASE
				WHEN source_type IN ('rule', 'automation_rule', 'scene')
				     OR action_type IN ('rule_fire', 'scene_execute', 'run_scene') THEN 'rule'
				ELSE 'io'
			END AS cat,
			COUNT(*) AS cnt
		FROM activity_logs
		WHERE created_at >= ?
		GROUP BY hour_slot, cat;
	`, startRFC)
	if err != nil {
		return points, fmt.Errorf("query activity aggregate: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var slot, cat string
		var cnt int
		if err := rows.Scan(&slot, &cat, &cnt); err == nil {
			if cat == "rule" {
				ruleMap[slot] = cnt
			} else {
				ioMap[slot] = cnt
			}
		}
	}

	for i, key := range hourKeys {
		if cnt, ok := ruleMap[key]; ok {
			points[i].RuleRuns = cnt
		}
		if cnt, ok := ioMap[key]; ok {
			points[i].IOEvents = cnt
		}
	}

	return points, nil
}

type rawActivityDetails struct {
	PreviousLabel string `json:"previous_label"`
	NewLabel      string `json:"new_label"`
	PointCode     string `json:"point_code"`
}

func (s *Service) queryRecentActivities(ctx context.Context) ([]OverviewRecentActivity, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, source_type, source_name, action_type, target_name, details, status, error_code, error_message, duration_ms, created_at
		FROM activity_logs
		ORDER BY created_at DESC
		LIMIT 10;
	`)
	if err != nil {
		return nil, fmt.Errorf("query recent activity_logs: %w", err)
	}
	defer rows.Close()

	list := make([]OverviewRecentActivity, 0, 10)
	for rows.Next() {
		var item OverviewRecentActivity
		var sourceName, actionType string
		var targetName, errorCode, errorMessage sql.NullString
		var durationMs sql.NullInt64
		var detailsStr string

		if err := rows.Scan(
			&item.ID,
			&item.SourceType,
			&sourceName,
			&actionType,
			&targetName,
			&detailsStr,
			&item.Status,
			&errorCode,
			&errorMessage,
			&durationMs,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan recent activity: %w", err)
		}

		item.SourceName = sourceName
		item.ActionType = actionType
		if targetName.Valid {
			item.TargetName = targetName.String
		}
		if errorCode.Valid {
			item.ErrorCode = errorCode.String
		}
		if errorMessage.Valid {
			item.ErrorMessage = errorMessage.String
		}
		if durationMs.Valid {
			item.DurationMs = durationMs.Int64
		}

		var details rawActivityDetails
		if detailsStr != "" {
			_ = json.Unmarshal([]byte(detailsStr), &details)
		}

		switch item.SourceType {
		case "manual":
			if item.TargetName != "" {
				item.Title = item.TargetName
			} else if details.PointCode != "" {
				item.Title = details.PointCode
			} else if sourceName != "" {
				item.Title = sourceName
			} else {
				item.Title = "Điều khiển"
			}

			if details.PreviousLabel != "" && details.NewLabel != "" {
				item.Subtitle = fmt.Sprintf("%s → %s", details.PreviousLabel, details.NewLabel)
			} else if details.NewLabel != "" {
				item.Subtitle = details.NewLabel
			} else if sourceName != "" {
				item.Subtitle = sourceName
			} else {
				item.Subtitle = "Thủ công"
			}
		case "automation_rule", "rule":
			if sourceName != "" {
				item.Title = sourceName
			} else {
				item.Title = "Quy tắc tự động"
			}
			if item.TargetName != "" {
				item.Subtitle = item.TargetName
			} else {
				item.Subtitle = "Quy tắc tự động"
			}
		case "scene":
			if sourceName != "" {
				item.Title = sourceName
			} else {
				item.Title = "Kịch bản"
			}
			item.Subtitle = "Kịch bản"
		default:
			if item.TargetName != "" {
				item.Title = item.TargetName
			} else if sourceName != "" {
				item.Title = sourceName
			} else {
				item.Title = actionType
			}
			item.Subtitle = actionType
		}

		if strings.EqualFold(strings.TrimSpace(item.Title), strings.TrimSpace(item.Subtitle)) {
			item.Subtitle = ""
		}

		list = append(list, item)
	}

	return list, nil
}
