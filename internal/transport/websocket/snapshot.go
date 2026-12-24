package websocket

import (
	"context"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	sysmetrics "github.com/kansoft-cloud/aenode/internal/modules/system/metrics"
)

// SnapshotProvider supplies initial state payloads for topics when a client subscribes.
type SnapshotProvider interface {
	GetSnapshot(ctx context.Context, topic string) ([]any, bool)
}

type nodeSnapshotProvider struct {
	metricsSvc     *sysmetrics.Service
	controllerRepo controller.Repository
	pointStore     *iopoint.RuntimeStore
	telemetryStore *controller.TelemetryStore
	networkMetrics *controller.NetworkMetricsStore
	cloudStatusFn  func(context.Context) any
}

func NewSnapshotProvider(
	metricsSvc *sysmetrics.Service,
	controllerRepo controller.Repository,
	pointStore *iopoint.RuntimeStore,
	telemetryStore *controller.TelemetryStore,
) *nodeSnapshotProvider {
	return &nodeSnapshotProvider{
		metricsSvc:     metricsSvc,
		controllerRepo: controllerRepo,
		pointStore:     pointStore,
		telemetryStore: telemetryStore,
	}
}

func (p *nodeSnapshotProvider) SetCloudStatusProvider(fn func(context.Context) any) {
	p.cloudStatusFn = fn
}

func (p *nodeSnapshotProvider) SetNetworkMetricsStore(store *controller.NetworkMetricsStore) {
	p.networkMetrics = store
}

func (p *nodeSnapshotProvider) GetSnapshot(ctx context.Context, topic string) ([]any, bool) {
	switch topic {
	case "system.metrics":
		if p.metricsSvc == nil {
			return nil, false
		}
		snap := p.metricsSvc.GetSnapshot()
		return []any{snap}, true

	case "system.cloud":
		if p.cloudStatusFn == nil {
			return nil, false
		}
		return []any{p.cloudStatusFn(ctx)}, true

	case "controller.status":
		if p.controllerRepo == nil {
			return nil, false
		}
		controllers, err := p.controllerRepo.ListControllers(ctx, "", 100, "", "", "")
		if err != nil || len(controllers) == 0 {
			return nil, false
		}
		items := make([]any, 0, len(controllers))
		for _, c := range controllers {
			lastSeenAt := c.LastSeenAt
			if c.IsOnline && p.telemetryStore != nil {
				if snap, ok := p.telemetryStore.Get(c.ID); ok && snap.LastSeenAt != "" {
					ts := snap.LastSeenAt
					lastSeenAt = &ts
				}
			}
			items = append(items, map[string]any{
				"controller_id":   c.ID,
				"controller_code": c.Code,
				"is_online":       c.IsOnline,
				"last_seen_at":    lastSeenAt,
			})
		}
		return items, true

	case "iopoint.state":
		if p.pointStore == nil {
			return nil, false
		}
		states := p.pointStore.GetAllStates()
		if len(states) == 0 {
			return nil, false
		}
		items := make([]any, 0, len(states))
		for pointID, st := range states {
			items = append(items, map[string]any{
				"point_id":    pointID,
				"value":       st.Value,
				"reported_at": st.ReportedAt,
			})
		}
		return items, true

	case "controller.telemetry":
		if p.telemetryStore == nil {
			return nil, false
		}
		snaps := p.telemetryStore.GetAll()
		if len(snaps) == 0 {
			return nil, false
		}
		items := make([]any, 0, len(snaps))
		for _, snap := range snaps {
			items = append(items, snap)
		}
		return items, true

	case "controller.network":
		if p.networkMetrics == nil {
			return nil, false
		}
		return []any{p.networkMetrics.GetAggregate()}, true
	}

	if strings.HasPrefix(topic, "iopoint.controller.") {
		if p.pointStore == nil {
			return nil, false
		}
		controllerID := strings.TrimPrefix(topic, "iopoint.controller.")
		states := p.pointStore.GetControllerStates(controllerID)
		if len(states) == 0 {
			return nil, false
		}
		items := make([]any, 0, len(states))
		for pointID, st := range states {
			items = append(items, map[string]any{
				"point_id":      pointID,
				"controller_id": controllerID,
				"value":         st.Value,
				"reported_at":   st.ReportedAt,
			})
		}
		return items, true
	}

	if strings.HasPrefix(topic, "iopoint.state.") {
		if p.pointStore == nil {
			return nil, false
		}
		id := strings.TrimPrefix(topic, "iopoint.state.")
		if st, ok := p.pointStore.GetState(id); ok {
			return []any{map[string]any{
				"point_id":    id,
				"value":       st.Value,
				"reported_at": st.ReportedAt,
			}}, true
		}
		return nil, false
	}

	if strings.HasPrefix(topic, "controller.telemetry.") {
		if p.telemetryStore == nil {
			return nil, false
		}
		id := strings.TrimPrefix(topic, "controller.telemetry.")
		if snap, ok := p.telemetryStore.Get(id); ok && snap != nil {
			return []any{snap}, true
		}
		return nil, false
	}

	if strings.HasPrefix(topic, "controller.network.") {
		if p.networkMetrics == nil {
			return nil, false
		}
		id := strings.TrimPrefix(topic, "controller.network.")
		if snap, ok := p.networkMetrics.Get(id); ok {
			return []any{snap}, true
		}
		return []any{controller.ControllerNetworkSnapshot{
			ControllerID:       id,
			WarmingUp:          true,
			WarmupRemainingSec: controller.WarmupSeconds,
		}}, true
	}

	return nil, false
}
