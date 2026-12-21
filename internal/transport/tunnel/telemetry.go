package tunnel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	sysmetrics "github.com/kansoft-cloud/aenode/internal/modules/system/metrics"
	"github.com/kansoft-cloud/aenode/internal/version"
	"github.com/quic-go/quic-go"
)

// BuildTelemetrySnapshot builds the metrics payload frame for the Cloud Tunnel.
func BuildTelemetrySnapshot(metricsSvc *sysmetrics.Service, controllerSvc *controller.Service) []byte {
	snap := metricsSvc.GetSnapshot()
	activeControllers := 0
	var esp32Devices []map[string]any
	if ctrlList, _, err := controllerSvc.ListControllers(context.Background(), "", 100, "", "", ""); err == nil {
		for _, c := range ctrlList {
			if c.IsOnline {
				activeControllers++
			}
			ip := ""
			if c.Runtime != nil && c.Runtime.Edge.IPAddress != nil {
				ip = *c.Runtime.Edge.IPAddress
			}
			status := "offline"
			if c.IsOnline {
				status = "online"
			}
			lastPing := ""
			if c.LastSeenAt != nil {
				lastPing = *c.LastSeenAt
			}
			esp32Devices = append(esp32Devices, map[string]any{
				"id":           c.ID,
				"name":         c.Name,
				"code":         c.Code,
				"ip":           ip,
				"status":       status,
				"last_ping_at": lastPing,
			})
		}
	}
	if esp32Devices == nil {
		esp32Devices = make([]map[string]any, 0)
	}

	diskTotal := math.Round(float64(snap.Disk.TotalBytes)/(1024*1024*1024)*10) / 10
	diskUsed := math.Round(float64(snap.Disk.UsedBytes)/(1024*1024*1024)*10) / 10
	diskFree := math.Round(float64(snap.Disk.TotalBytes-snap.Disk.UsedBytes)/(1024*1024*1024)*10) / 10
	if diskFree < 0 {
		diskFree = 0
	}

	telemetry := map[string]any{
		"cpu_percent":     math.Round(snap.CPU.Percent*10) / 10,
		"memory_usage_mb": math.Round(float64(snap.Memory.UsedBytes)/(1024*1024)*10) / 10,
		"memory_total_mb": int(snap.Memory.TotalBytes / (1024 * 1024)),
		"disk_free_gb":    diskFree,
		"disk_used_gb":    diskUsed,
		"disk_total_gb":   diskTotal,
		"uptime_seconds":  snap.System.UptimeSec,
		"esp32_connected": activeControllers,
		"esp32_devices":   esp32Devices,
		"version":         version.Current(),
	}

	frame := map[string]any{
		"type": "metrics",
		"data": telemetry,
	}
	data, _ := json.Marshal(frame)
	return data
}

func (c *Client) runTelemetryLoop(ctx context.Context, stream *quic.Stream, reader *bufio.Reader) {
	if stream == nil || reader == nil {
		return
	}
	defer stream.Close()

	var subMu sync.RWMutex
	metricsSubscribed := false
	metricsLeaseExpires := time.Time{}

	writeMu := sync.Mutex{}
	writeBytes := func(payload []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		if len(payload) == 0 {
			return nil
		}
		_ = stream.SetWriteDeadline(time.Now().Add(5 * time.Second))
		var toSend []byte
		if payload[len(payload)-1] == '\n' {
			toSend = payload
		} else {
			toSend = append(payload, '\n')
		}
		_, err := stream.Write(toSend)
		return err
	}

	// Send initial host metadata once upon stream establishment
	c.mu.RLock()
	curCfg := c.cfg
	c.mu.RUnlock()
	if metaFrame := BuildHostMetadata(curCfg, version.Current()); len(metaFrame) > 0 {
		_ = writeBytes(metaFrame)
	}

	writeTelemetry := func() error {
		c.mu.RLock()
		provider := c.telemetryProvider
		c.mu.RUnlock()
		if provider == nil {
			return nil
		}
		return writeBytes(provider())
	}

	readCtx, readCancel := context.WithCancel(ctx)
	defer readCancel()

	// Control frame reader from Cloud Server
	go func() {
		defer readCancel()
		for {
			rawLine, err := reader.ReadBytes('\n')
			if err != nil && len(rawLine) == 0 {
				return
			}
			line := bytes.TrimSpace(rawLine)
			if len(line) == 0 {
				if err != nil {
					return
				}
				continue
			}
			var cmd struct {
				Op             string   `json:"op"`
				Type           string   `json:"type"`
				Topics         []string `json:"topics"`
				LeaseSec       int      `json:"lease_sec"`
				PublicURL      string   `json:"public_url"`
				NodeCode       string   `json:"node_code"`
				SessionMinutes int      `json:"session_minutes"`
				URLExpiresAt   string   `json:"url_expires_at"`
				ServerTime     string   `json:"server_time"`
			}
			if err := json.Unmarshal(line, &cmd); err != nil {
				continue
			}
			if cmd.Type == "tunnel_rotated" || cmd.Op == "tunnel_rotated" {
				c.UpdateRotatedURL(cmd.PublicURL, cmd.NodeCode, cmd.SessionMinutes, cmd.URLExpiresAt, cmd.ServerTime)
				continue
			}
			leaseDur := time.Duration(cmd.LeaseSec) * time.Second
			if leaseDur <= 0 {
				leaseDur = 60 * time.Second
			}
			subMu.Lock()
			switch strings.ToLower(cmd.Op) {
			case "subscribe":
				for _, t := range cmd.Topics {
					if t == "metrics" || t == "*" {
						metricsSubscribed = true
						metricsLeaseExpires = time.Now().Add(leaseDur)
						go func() { _ = writeTelemetry() }()
					}
					if t == "events" || t == "*" {
						c.eventsActive.Store(true)
					}
				}
			case "unsubscribe":
				for _, t := range cmd.Topics {
					if t == "metrics" || t == "*" {
						metricsSubscribed = false
					}
					if t == "events" || t == "*" {
						c.eventsActive.Store(false)
					}
				}
			case "ping":
				pong, _ := json.Marshal(map[string]any{"type": "pong", "ts": time.Now().UnixMilli()})
				go func() { _ = writeBytes(pong) }()
			}
			subMu.Unlock()
			if err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	heartbeatTicker := time.NewTicker(25 * time.Second)
	defer heartbeatTicker.Stop()

	var pendingEvents [][]byte
	var debounceTimer *time.Timer
	var debounceCh <-chan time.Time

	flushEvents := func() {
		if debounceTimer != nil {
			debounceTimer.Stop()
			debounceTimer = nil
		}
		debounceCh = nil
		if len(pendingEvents) == 0 {
			return
		}
		for _, evt := range pendingEvents {
			_ = writeBytes(evt)
		}
		pendingEvents = nil
	}

	defer func() {
		c.eventsActive.Store(false)
	}()

	for {
		select {
		case <-readCtx.Done():
			flushEvents()
			return
		case <-ctx.Done():
			flushEvents()
			return
		case evt := <-c.eventCh:
			pendingEvents = append(pendingEvents, evt)
			if len(pendingEvents) >= 20 {
				flushEvents()
			} else if debounceCh == nil {
				debounceTimer = time.NewTimer(50 * time.Millisecond)
				debounceCh = debounceTimer.C
			}
		case <-debounceCh:
			flushEvents()
		case <-ticker.C:
			flushEvents()
			subMu.RLock()
			active := metricsSubscribed && time.Now().Before(metricsLeaseExpires)
			subMu.RUnlock()
			if active {
				_ = writeTelemetry()
			}
		case <-heartbeatTicker.C:
			subMu.RLock()
			active := metricsSubscribed && time.Now().Before(metricsLeaseExpires)
			subMu.RUnlock()
			if !active {
				_ = writeBytes([]byte(`{"type":"heartbeat"}`))
			}
		}
	}
}
