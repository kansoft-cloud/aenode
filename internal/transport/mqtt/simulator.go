package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
)

type simRunner struct {
	id          string
	code        string
	startedAt   time.Time
	ctx         context.Context
	cancel      context.CancelFunc
	done        chan struct{}
	mu          sync.Mutex
	points      map[string]any
	pulseTimers map[string]*time.Timer
}

// IsSimulating reports whether the given controller is currently running in simulation mode.
func (b *Broker) IsSimulating(controllerID string) bool {
	if controllerID == "" {
		return false
	}
	_, ok := b.simulators.Load(controllerID)
	return ok
}

// StartSimulation starts the virtual controller runner for the given controller.
func (b *Broker) StartSimulation(ctx context.Context, ctrl *controller.Controller) error {
	if ctrl == nil || ctrl.ID == "" || ctrl.Code == "" {
		return errors.New("controller id and code are required")
	}
	if _, exists := b.simulators.Load(ctrl.ID); exists {
		return nil
	}

	simCtx, cancel := context.WithCancel(context.Background())
	runner := &simRunner{
		id:          ctrl.ID,
		code:        ctrl.Code,
		startedAt:   time.Now().UTC(),
		ctx:         simCtx,
		cancel:      cancel,
		done:        make(chan struct{}),
		points:      make(map[string]any),
		pulseTimers: make(map[string]*time.Timer),
	}

	// Store before disconnecting real hardware so OnDisconnect won't mark the controller offline.
	b.simulators.Store(ctrl.ID, runner)
	b.simCodes.Store(strings.ToLower(ctrl.Code), runner)

	if b.server != nil {
		b.sessions.Range(func(key, val any) bool {
			clientID, ok1 := key.(string)
			sess, ok2 := val.(clientSession)
			if !ok1 || !ok2 {
				return true
			}
			if sess.role == clientRoleController && sess.controllerID == ctrl.ID {
				if cl, found := b.server.Clients.Get(clientID); found && cl != nil {
					b.log.Info("disconnecting real controller session due to simulation_mode", "client_id", clientID, "controller_id", ctrl.ID, "code", ctrl.Code)
					cl.Stop(errors.New("controller simulation mode enabled"))
				}
			}
			return true
		})

		birthPayload, _ := json.Marshal(map[string]any{
			"sim": true,
			"ts":  time.Now().Unix(),
		})
		if err := b.server.Publish("c/"+ctrl.Code+"/birth", birthPayload, false, 1); err != nil {
			b.log.Warn("publish simulated birth failed", "code", ctrl.Code, "error", err)
		}
	}

	// Ensure simulated controller is immediately marked online in DB, presence, and event bus on boot/restart.
	now := time.Now().UTC().Format(time.RFC3339)
	if b.ctrlRepo != nil {
		_ = b.ctrlRepo.UpdateOnlineStatus(ctx, ctrl.ID, true, now)
	}
	if b.presence != nil {
		b.presence.RecordHeartbeat(ctrl.ID, ctrl.Code)
	}
	if b.bus != nil {
		b.bus.Publish("controller.status", map[string]any{
			"controller_id":   ctrl.ID,
			"controller_code": ctrl.Code,
			"is_online":       true,
			"last_seen_at":    now,
		})
	}

	go b.runSimulatorLoop(runner)
	b.log.Info("controller simulation started", "controller_id", ctrl.ID, "code", ctrl.Code)
	return nil
}

func (b *Broker) runSimulatorLoop(runner *simRunner) {
	defer close(runner.done)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-runner.ctx.Done():
			return
		case <-ticker.C:
			if b.presence != nil {
				b.presence.RecordHeartbeat(runner.id, runner.code)
			}
			if b.server == nil {
				continue
			}
			uptimeSec := int64(time.Since(runner.startedAt).Seconds())
			payload, err := json.Marshal(map[string]any{
				"ts":  time.Now().Unix(),
				"sim": true,
				"m": map[string]any{
					"up": uptimeSec,
				},
			})
			if err != nil {
				continue
			}
			_ = b.server.Publish("c/"+runner.code+"/data", payload, false, 0)
		}
	}
}

// StopSimulation stops the virtual controller runner and publishes an offline LWT message.
func (b *Broker) StopSimulation(ctx context.Context, controllerID, controllerCode string) error {
	val, ok := b.simulators.LoadAndDelete(controllerID)
	if !ok {
		if controllerCode != "" {
			b.simCodes.Delete(strings.ToLower(controllerCode))
		}
		return nil
	}
	runner := val.(*simRunner)
	b.simCodes.Delete(strings.ToLower(runner.code))
	runner.cancel()

	runner.mu.Lock()
	for k, timer := range runner.pulseTimers {
		if timer != nil {
			timer.Stop()
		}
		delete(runner.pulseTimers, k)
	}
	runner.mu.Unlock()

	select {
	case <-runner.done:
	case <-time.After(1 * time.Second):
	}

	if b.server != nil {
		lwtPayload, _ := json.Marshal(map[string]any{
			"on": false,
		})
		_ = b.server.Publish("c/"+runner.code+"/lwt", lwtPayload, false, 1)
	}

	b.log.Info("controller simulation stopped", "controller_id", controllerID, "code", runner.code)
	return nil
}

// StartAllSimulators loads and starts all enabled controllers with simulation_mode=true.
func (b *Broker) StartAllSimulators(ctx context.Context) error {
	if b.ctrlRepo == nil {
		return nil
	}
	ctrls, err := b.ctrlRepo.ListSimulationControllers(ctx)
	if err != nil {
		return err
	}
	for _, ctrl := range ctrls {
		if err := b.StartSimulation(ctx, ctrl); err != nil {
			b.log.Warn("failed to start simulator on boot", "controller_id", ctrl.ID, "code", ctrl.Code, "error", err)
		}
	}
	return nil
}

func (b *Broker) stopAllSimulators() {
	var runners []*simRunner
	b.simulators.Range(func(key, val any) bool {
		if r, ok := val.(*simRunner); ok {
			runners = append(runners, r)
		}
		return true
	})
	for _, r := range runners {
		_ = b.StopSimulation(context.Background(), r.id, r.code)
	}
}

func (b *Broker) handleSimulatedCommand(topic string, payload []byte) {
	parts := strings.Split(topic, "/")
	if len(parts) != 3 || parts[0] != "c" || parts[2] != "cmd" {
		return
	}
	code := parts[1]
	val, ok := b.simCodes.Load(strings.ToLower(code))
	if !ok {
		return
	}
	runner := val.(*simRunner)

	var cmd struct {
		Type    string          `json:"type"`
		ID      string          `json:"id"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(payload, &cmd); err != nil {
		return
	}

	switch cmd.Type {
	case "point_write":
		var pw struct {
			Set     map[string]any    `json:"set"`
			PulseMS map[string]uint32 `json:"pulse_ms"`
			Reset   map[string]any    `json:"reset"`
		}
		if len(cmd.Payload) > 0 {
			_ = json.Unmarshal(cmd.Payload, &pw)
		}

		if len(pw.Set) > 0 {
			runner.mu.Lock()
			for ptCode, ptVal := range pw.Set {
				runner.points[ptCode] = ptVal
			}
			runner.mu.Unlock()
		}

		if b.server != nil {
			ackPayload, _ := json.Marshal(map[string]any{
				"type": "point_write",
				"id":   cmd.ID,
				"ok":   true,
			})
			_ = b.server.Publish("c/"+runner.code+"/ack", ackPayload, false, 1)

			if len(pw.Set) > 0 {
				dataPayload, _ := json.Marshal(map[string]any{
					"ts":  time.Now().Unix(),
					"sim": true,
					"p":   pw.Set,
				})
				_ = b.server.Publish("c/"+runner.code+"/data", dataPayload, false, 1)
			}
		}

		for ptCode, ms := range pw.PulseMS {
			if ms == 0 {
				continue
			}
			resetVal, hasReset := pw.Reset[ptCode]
			if !hasReset {
				continue
			}
			runner.mu.Lock()
			if prev, exists := runner.pulseTimers[ptCode]; exists && prev != nil {
				prev.Stop()
			}
			pCode := ptCode
			rVal := resetVal
			runner.pulseTimers[pCode] = time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
				if runner.ctx.Err() != nil {
					return
				}
				runner.mu.Lock()
				runner.points[pCode] = rVal
				runner.mu.Unlock()

				if b.server != nil {
					dataPayload, _ := json.Marshal(map[string]any{
						"ts":  time.Now().Unix(),
						"sim": true,
						"p": map[string]any{
							pCode: rVal,
						},
					})
					_ = b.server.Publish("c/"+runner.code+"/data", dataPayload, false, 1)
				}
			})
			runner.mu.Unlock()
		}

	case "config_apply", "set_test_mode", "firmware_update", "unpair":
		if b.server != nil {
			ackPayload, _ := json.Marshal(map[string]any{
				"type": cmd.Type,
				"id":   cmd.ID,
				"ok":   true,
			})
			_ = b.server.Publish("c/"+runner.code+"/ack", ackPayload, false, 1)
		}
	}
}

// DispatchSimulatedPointValue injects a raw point value into the virtual controller and publishes it over MQTT.
func (b *Broker) DispatchSimulatedPointValue(ctx context.Context, controllerID, controllerCode, pointCode string, rawValue any) error {
	val, ok := b.simulators.Load(controllerID)
	if !ok {
		return errors.New("controller simulation is not active")
	}
	if b.server == nil {
		return errors.New("mqtt broker is not running")
	}
	runner := val.(*simRunner)

	runner.mu.Lock()
	runner.points[pointCode] = rawValue
	runner.mu.Unlock()

	dataPayload, err := json.Marshal(map[string]any{
		"ts":  time.Now().Unix(),
		"sim": true,
		"p": map[string]any{
			pointCode: rawValue,
		},
	})
	if err != nil {
		return err
	}
	return b.server.Publish("c/"+runner.code+"/data", dataPayload, false, 1)
}
