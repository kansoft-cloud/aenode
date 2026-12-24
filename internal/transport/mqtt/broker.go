package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/pki"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"
)

type clientRole int

const (
	clientRoleUnknown clientRole = iota
	clientRoleAdmin
	clientRoleController
)

type clientSession struct {
	role           clientRole
	controllerID   string
	controllerCode string
	remoteAddr     string
	isUnpairing    bool
}

type Config struct {
	ServerID      string
	TCPPort       int // default 1883
	TLSPort       int // default 8883
	AdminUsername string
	AdminPassword string
}

type PresenceTracker interface {
	RecordHeartbeat(id, code string)
	MarkOffline(id, code string)
	LastSeenAt(id string) (string, bool)
}

type Broker struct {
	cfg      Config
	server   *mochi.Server
	ctrlRepo controller.Repository
	bus      *eventbus.Bus
	ca       *pki.CA
	presence PresenceTracker
	log      *slog.Logger
	stopOnce      sync.Once
	sessions       sync.Map // map[string]clientSession keyed by client.ID
	unpairings     sync.Map // map[string]*unpairingEntry keyed by controllerID
	pendingAcks    sync.Map // map[string]chan ackResult keyed by cmdID
	simulators     sync.Map // map[string]*simRunner keyed by controllerID
	simCodes       sync.Map // map[string]*simRunner keyed by lower(controllerCode)
	pointIngester  PointIngester
	telemetryStore *controller.TelemetryStore
	networkMetrics *controller.NetworkMetricsStore
	cancelSweeper  context.CancelFunc
}

func NewBroker(cfg Config, ctrlRepo controller.Repository, bus *eventbus.Bus, ca *pki.CA, presence PresenceTracker, log *slog.Logger) *Broker {
	if log == nil {
		log = slog.Default()
	}
	return &Broker{
		cfg:      cfg,
		ctrlRepo: ctrlRepo,
		bus:      bus,
		ca:       ca,
		presence: presence,
		log:      log.With("component", "mqtt_broker"),
	}
}

func (b *Broker) SetTelemetryStore(store *controller.TelemetryStore) {
	b.telemetryStore = store
}

func (b *Broker) SetNetworkMetricsStore(store *controller.NetworkMetricsStore) {
	b.networkMetrics = store
}

func (b *Broker) Start() error {
	server := mochi.New(&mochi.Options{
		Logger:       b.log,
		InlineClient: true,
	})
	b.server = server

	hook := &brokerHook{b: b}
	if err := server.AddHook(hook, nil); err != nil {
		return fmt.Errorf("add mqtt hook: %w", err)
	}

	// 1. Plaintext TCP listener
	if b.cfg.TCPPort > 0 {
		tcpAddr := fmt.Sprintf(":%d", b.cfg.TCPPort)
		tcpListener := newMeteredTCPListener(listeners.Config{
			ID:      "tcp-plaintext",
			Address: tcpAddr,
		})
		if err := server.AddListener(tcpListener); err != nil {
			return fmt.Errorf("add tcp listener: %w", err)
		}
		b.log.Info("mqtt tcp listener added", "port", b.cfg.TCPPort)
	}

	// 2. TLS/mTLS listener
	if b.cfg.TLSPort > 0 && b.ca != nil {
		tlsCfg, err := b.ca.ServerTLSConfig(b.cfg.ServerID)
		if err != nil {
			return fmt.Errorf("configure mqtt tls: %w", err)
		}

		tlsAddr := fmt.Sprintf(":%d", b.cfg.TLSPort)
		tlsListener := newMeteredTCPListener(listeners.Config{
			ID:        "tcp-mtls",
			Address:   tlsAddr,
			TLSConfig: tlsCfg,
		})
		if err := server.AddListener(tlsListener); err != nil {
			return fmt.Errorf("add tls listener: %w", err)
		}
		b.log.Info("mqtt tls listener added", "port", b.cfg.TLSPort)
	}

	// 3. Serve
	go func() {
		if err := server.Serve(); err != nil {
			b.log.Error("mqtt broker serve failed", "error", err)
		}
	}()

	// 4. Subscriptions to controller topics: c/{code}/{action}
	_ = server.Subscribe("c/+/data", 1, func(cl *mochi.Client, sub packets.Subscription, pk packets.Packet) {
		b.handleDataMessage(pk.TopicName, pk.Payload)
	})

	_ = server.Subscribe("c/+/birth", 1, func(cl *mochi.Client, sub packets.Subscription, pk packets.Packet) {
		b.handleBirthMessage(pk.TopicName, pk.Payload)
	})

	_ = server.Subscribe("c/+/lwt", 1, func(cl *mochi.Client, sub packets.Subscription, pk packets.Packet) {
		b.handleLWTMessage(pk.TopicName, pk.Payload)
	})

	_ = server.Subscribe("c/+/ack", 1, func(cl *mochi.Client, sub packets.Subscription, pk packets.Packet) {
		b.handleAckMessage(pk.TopicName, pk.Payload)
	})

	_ = server.Subscribe("c/+/cmd", 1, func(cl *mochi.Client, sub packets.Subscription, pk packets.Packet) {
		b.handleSimulatedCommand(pk.TopicName, pk.Payload)
	})

	sweeperCtx, sweeperCancel := context.WithCancel(context.Background())
	b.cancelSweeper = sweeperCancel
	go b.startUnpairSweeper(sweeperCtx)

	b.log.Info("mqtt broker started successfully")
	return nil
}

func (b *Broker) handleDataMessage(topic string, payload []byte) {
	if len(payload) == 0 {
		return
	}
	parts := strings.Split(topic, "/")
	if len(parts) != 3 || parts[0] != "c" || parts[2] != "data" {
		return
	}
	code := parts[1]
	if _, isUnpairing := b.IsUnpairingCode(code); isUnpairing {
		b.log.Warn("dropping telemetry from unpairing controller, re-dispatching unpair", "code", code)
		_ = b.DispatchUnpair(context.Background(), "", code)
		return
	}
	ctrl, err := b.ctrlRepo.GetControllerByCode(context.Background(), code)
	if err != nil || ctrl == nil {
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if b.presence != nil {
		b.presence.RecordHeartbeat(ctrl.ID, ctrl.Code)
	}
	if !ctrl.IsOnline {
		_ = b.ctrlRepo.UpdateOnlineStatus(context.Background(), ctrl.ID, true, now)
		if b.bus != nil {
			b.bus.Publish("controller.status", map[string]any{
				"controller_id":   ctrl.ID,
				"controller_code": ctrl.Code,
				"is_online":       true,
				"last_seen_at":    now,
			})
		}
	}

	if b.pointIngester != nil {
		if points := extractPointsData(payload); len(points) > 0 {
			b.pointIngester.IngestData(context.Background(), ctrl.ID, points, now)
		}
	}

	if b.bus != nil || b.telemetryStore != nil {
		var parsed any
		if err := json.Unmarshal(payload, &parsed); err != nil {
			parsed = string(payload)
		}
		if b.telemetryStore != nil {
			b.telemetryStore.Record(ctrl.ID, ctrl.Code, parsed, now)
		}
		if b.bus != nil {
			evPayload := map[string]any{
				"controller_id":   ctrl.ID,
				"controller_code": ctrl.Code,
				"metrics":         parsed,
				"last_seen_at":    now,
			}
			b.bus.Publish("controller.telemetry", evPayload)
			b.bus.Publish("controller.telemetry."+ctrl.ID, evPayload)
		}
	}
}

func (b *Broker) handleBirthMessage(topic string, payload []byte) {
	if len(payload) == 0 {
		return
	}
	parts := strings.Split(topic, "/")
	if len(parts) != 3 || parts[0] != "c" || parts[2] != "birth" {
		return
	}
	code := parts[1]
	if _, isUnpairing := b.IsUnpairingCode(code); isUnpairing {
		b.log.Warn("dropping birth from unpairing controller, re-dispatching unpair", "code", code)
		_ = b.DispatchUnpair(context.Background(), "", code)
		return
	}
	ctrl, err := b.ctrlRepo.GetControllerByCode(context.Background(), code)
	if err != nil || ctrl == nil {
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)

	var birthPayload struct {
		Firmware    string `json:"firmware"`
		FW          string `json:"fw"`
		IP          string `json:"ip"`
		MAC         string `json:"mac"`
		HardwareRev string `json:"hardware_rev"`
		HW          string `json:"hw"`
	}
	_ = json.Unmarshal(payload, &birthPayload)
	fw := birthPayload.Firmware
	if fw == "" {
		fw = birthPayload.FW
	}
	hw := birthPayload.HardwareRev
	if hw == "" {
		hw = birthPayload.HW
	}
	ip := birthPayload.IP
	mac := birthPayload.MAC

	metaMap := make(map[string]any)
	if ctrl.Metadata != nil && *ctrl.Metadata != "" {
		_ = json.Unmarshal([]byte(*ctrl.Metadata), &metaMap)
	}

	changed := false
	if fw != "" && metaMap["firmware"] != fw {
		metaMap["firmware"] = fw
		changed = true
	}
	if ip != "" && metaMap["ip"] != ip {
		metaMap["ip"] = ip
		changed = true
	}
	if mac != "" && metaMap["mac"] != mac {
		metaMap["mac"] = mac
		changed = true
	}
	if hw != "" && metaMap["hardware_rev"] != hw {
		metaMap["hardware_rev"] = hw
		changed = true
	}

	if changed {
		if metaBytes, err := json.Marshal(metaMap); err == nil {
			metaStr := string(metaBytes)
			ctrl.Metadata = &metaStr
			ctrl.UpdatedAt = now
			_ = b.ctrlRepo.UpdateController(context.Background(), ctrl)
		}
	}

	_ = b.ctrlRepo.UpdateOnlineStatus(context.Background(), ctrl.ID, true, now)
	if b.presence != nil {
		b.presence.RecordHeartbeat(ctrl.ID, ctrl.Code)
	}

	if b.bus != nil {
		var parsed any
		if err := json.Unmarshal(payload, &parsed); err != nil {
			parsed = string(payload)
		}
		b.bus.Publish("controller.status", map[string]any{
			"controller_id":   ctrl.ID,
			"controller_code": ctrl.Code,
			"is_online":       true,
			"birth":           parsed,
			"last_seen_at":    now,
		})
	}

	b.syncControllerTestMode(ctrl)
}

func (b *Broker) syncControllerTestMode(ctrl *controller.Controller) {
	if ctrl == nil || b.ctrlRepo == nil {
		return
	}
	go func() {
		cfg, err := b.ctrlRepo.GetControllerConfig(context.Background(), ctrl.ID)
		if err != nil || cfg == nil {
			return
		}

		var isTesting bool
		var configData struct {
			TestMode bool `json:"test_mode"`
		}
		if cfg.RuntimeJSON != nil && *cfg.RuntimeJSON != "" {
			if err := json.Unmarshal([]byte(*cfg.RuntimeJSON), &configData); err == nil && configData.TestMode {
				isTesting = true
			}
		}
		if !isTesting && cfg.ConfigJSON != "" {
			if err := json.Unmarshal([]byte(cfg.ConfigJSON), &configData); err == nil && configData.TestMode {
				isTesting = true
			}
		}

		if !isTesting && ctrl.Metadata != nil && *ctrl.Metadata != "" {
			var meta map[string]any
			if err := json.Unmarshal([]byte(*ctrl.Metadata), &meta); err == nil {
				if v, ok := meta["is_testing"].(bool); ok && v {
					isTesting = true
				} else if v, ok := meta["test_mode"].(bool); ok && v {
					isTesting = true
				}
			}
		}

		if isTesting {
			b.log.Info("controller has test_mode enabled, dispatching set_test_mode on birth", "controller_id", ctrl.ID, "code", ctrl.Code)
			if err := b.DispatchSetTestMode(context.Background(), ctrl.Code, true); err != nil {
				b.log.Warn("dispatch set_test_mode on birth failed", "code", ctrl.Code, "error", err)
			}
		}
	}()
}

func (b *Broker) handleLWTMessage(topic string, payload []byte) {
	if len(payload) == 0 {
		return
	}
	parts := strings.Split(topic, "/")
	if len(parts) != 3 || parts[0] != "c" || parts[2] != "lwt" {
		return
	}
	code := parts[1]
	if _, isUnpairing := b.IsUnpairingCode(code); isUnpairing {
		return
	}
	ctrl, err := b.ctrlRepo.GetControllerByCode(context.Background(), code)
	if err != nil || ctrl == nil {
		return
	}

	isOnline := parseLWTOnline(payload)
	lastSeenAt := time.Now().UTC().Format(time.RFC3339)
	if !isOnline && b.presence != nil {
		if ts, ok := b.presence.LastSeenAt(ctrl.ID); ok {
			lastSeenAt = ts
		}
	}
	_ = b.ctrlRepo.UpdateOnlineStatus(context.Background(), ctrl.ID, isOnline, lastSeenAt)

	if isOnline {
		if b.presence != nil {
			b.presence.RecordHeartbeat(ctrl.ID, ctrl.Code)
		}
	} else {
		if b.presence != nil {
			b.presence.MarkOffline(ctrl.ID, ctrl.Code)
		}
	}

	if b.bus != nil {
		b.bus.Publish("controller.status", map[string]any{
			"controller_id":   ctrl.ID,
			"controller_code": ctrl.Code,
			"is_online":       isOnline,
			"last_seen_at":    lastSeenAt,
		})
	}
}

func (b *Broker) Close() error {
	var err error
	b.stopOnce.Do(func() {
		b.stopAllSimulators()
		if b.cancelSweeper != nil {
			b.cancelSweeper()
		}
		if b.server != nil {
			err = b.server.Close()
		}
	})
	return err
}
