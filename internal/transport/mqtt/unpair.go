package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type unpairingEntry struct {
	controllerID   string
	controllerCode string
	expiresAt      time.Time
}

// MarkUnpairing puts a controller into grace period unpairing status.
func (b *Broker) MarkUnpairing(controllerID, controllerCode string, ttl time.Duration) {
	if ttl == 0 {
		ttl = 1 * time.Hour
	}
	b.unpairings.Store(controllerID, &unpairingEntry{
		controllerID:   controllerID,
		controllerCode: controllerCode,
		expiresAt:      time.Now().Add(ttl),
	})
	b.log.Info("controller marked for unpairing", "controller_id", controllerID, "controller_code", controllerCode, "ttl", ttl)
}

// IsUnpairing checks if a controller ID is currently in the unpairing grace period.
func (b *Broker) IsUnpairing(controllerID string) (*unpairingEntry, bool) {
	val, ok := b.unpairings.Load(controllerID)
	if !ok {
		return nil, false
	}
	entry := val.(*unpairingEntry)
	if time.Now().After(entry.expiresAt) {
		b.unpairings.Delete(controllerID)
		return nil, false
	}
	return entry, true
}

// IsUnpairingCode checks if a controller code is currently in the unpairing grace period.
func (b *Broker) IsUnpairingCode(controllerCode string) (*unpairingEntry, bool) {
	var found *unpairingEntry
	now := time.Now()
	b.unpairings.Range(func(key, value any) bool {
		entry := value.(*unpairingEntry)
		if entry.controllerCode == controllerCode {
			if now.After(entry.expiresAt) {
				b.unpairings.Delete(key)
			} else {
				found = entry
			}
			return false
		}
		return true
	})
	return found, found != nil
}

// RemoveUnpairing removes a controller from the unpairing map.
func (b *Broker) RemoveUnpairing(controllerID string) {
	b.unpairings.Delete(controllerID)
	b.unpairings.Range(func(key, value any) bool {
		entry := value.(*unpairingEntry)
		if entry.controllerID == controllerID {
			b.unpairings.Delete(key)
		}
		return true
	})
}

// DispatchUnpair publishes a retained unpair command and initiates the unpair grace period.
func (b *Broker) DispatchUnpair(ctx context.Context, controllerID, controllerCode string) error {
	if strings.TrimSpace(controllerCode) == "" {
		return fmt.Errorf("controller code is required")
	}

	if controllerID == "" {
		if entry, ok := b.IsUnpairingCode(controllerCode); ok {
			controllerID = entry.controllerID
		}
	}
	if controllerID == "" && b.ctrlRepo != nil {
		if ctrl, err := b.ctrlRepo.GetControllerByCode(ctx, controllerCode); err == nil && ctrl != nil {
			controllerID = ctrl.ID
		}
	}

	b.MarkUnpairing(controllerID, controllerCode, 1*time.Hour)

	nowUnix := time.Now().Unix()
	cmdID := fmt.Sprintf("unpair-%d", nowUnix)
	payload, err := json.Marshal(map[string]any{
		"type": "unpair",
		"id":   cmdID,
		"ts":   nowUnix,
	})
	if err != nil {
		return fmt.Errorf("marshal unpair command: %w", err)
	}

	// 1. Publish retained unpair command on c/{code}/cmd (QoS 1, retain: true)
	cmdTopic := fmt.Sprintf("c/%s/cmd", controllerCode)
	if b.server != nil {
		if err := b.server.Publish(cmdTopic, payload, true, 1); err != nil {
			b.log.Warn("publish retained unpair command failed", "topic", cmdTopic, "error", err)
		} else {
			b.log.Info("retained unpair command published", "topic", cmdTopic, "cmd_id", cmdID)
		}

		// 2. Clear retained status topics (birth, data, lwt)
		_ = b.ClearRetainedTopic(ctx, fmt.Sprintf("c/%s/birth", controllerCode))
		_ = b.ClearRetainedTopic(ctx, fmt.Sprintf("c/%s/data", controllerCode))
		_ = b.ClearRetainedTopic(ctx, fmt.Sprintf("c/%s/lwt", controllerCode))
	}

	return nil
}

// ClearRetainedTopic clears a retained topic by publishing an empty payload with retain: true.
func (b *Broker) ClearRetainedTopic(ctx context.Context, topic string) error {
	if b.server == nil {
		return nil
	}
	return b.server.Publish(topic, []byte{}, true, 0)
}

// handleAckMessage handles incoming ACK messages on c/{code}/ack
func (b *Broker) handleAckMessage(topic string, payload []byte) {
	parts := strings.Split(topic, "/")
	if len(parts) != 3 || parts[0] != "c" || parts[2] != "ack" {
		return
	}
	code := parts[1]

	var ack struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		I    string `json:"i"`
		OK   any    `json:"ok"`
		Code string `json:"code"`
		E    string `json:"e"`
		Msg  string `json:"msg"`
		M    string `json:"m"`
	}
	if err := json.Unmarshal(payload, &ack); err != nil {
		b.log.Warn("malformed ack payload", "topic", topic, "error", err)
		return
	}

	cmdID := ack.ID
	if cmdID == "" {
		cmdID = ack.I
	}

	isOK := false
	switch v := ack.OK.(type) {
	case bool:
		isOK = v
	case float64:
		isOK = (v != 0)
	case int:
		isOK = (v != 0)
	}

	errCode := ack.Code
	if errCode == "" {
		errCode = ack.E
	}
	errMsg := ack.Msg
	if errMsg == "" {
		errMsg = ack.M
	}

	if cmdID != "" {
		if val, exists := b.pendingAcks.LoadAndDelete(cmdID); exists {
			if ch, isChan := val.(chan ackResult); isChan {
				ch <- ackResult{ok: isOK, code: errCode, msg: errMsg}
			}
		}
	}

	if ack.Type != "unpair" && b.presence != nil && b.ctrlRepo != nil {
		if ctrl, err := b.ctrlRepo.GetControllerByCode(context.Background(), code); err == nil && ctrl != nil {
			now := time.Now().UTC().Format(time.RFC3339)
			b.presence.RecordHeartbeat(ctrl.ID, ctrl.Code)
			if b.bus != nil {
				b.bus.Publish("controller.status", map[string]any{
					"controller_id":   ctrl.ID,
					"controller_code": ctrl.Code,
					"is_online":       true,
					"last_seen_at":    now,
				})
			}
		}
	}

	if ack.Type == "unpair" && isOK {
		b.log.Info("received unpair ACK from controller", "controller_code", code, "cmd_id", ack.ID)

		// 1. Clear retained unpair command on c/{code}/cmd
		cmdTopic := fmt.Sprintf("c/%s/cmd", code)
		_ = b.ClearRetainedTopic(context.Background(), cmdTopic)

		// 2. Remove unpairing record from memory (all entries matching this code)
		var foundID string
		b.unpairings.Range(func(key, value any) bool {
			entry := value.(*unpairingEntry)
			if entry.controllerCode == code {
				if foundID == "" {
					foundID = entry.controllerID
				}
				b.unpairings.Delete(key)
			}
			return true
		})

		// 3. Disconnect connected clients matching this controller code
		if b.server != nil && b.server.Clients != nil {
			b.sessions.Range(func(key, value any) bool {
				sess := value.(clientSession)
				if sess.controllerCode == code {
					b.sessions.Delete(key)
					if cl, ok := b.server.Clients.Get(key.(string)); ok && cl != nil {
						cl.Stop(nil)
					}
				}
				return true
			})
		}

		// 4. Notify eventbus if available
		if b.bus != nil {
			b.bus.Publish("controller.unpaired", map[string]any{
				"controller_id":   foundID,
				"controller_code": code,
			})
		}
	}
}

// startUnpairSweeper runs a background loop to clean up expired unpairings.
func (b *Broker) startUnpairSweeper(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			b.unpairings.Range(func(key, value any) bool {
				entry := value.(*unpairingEntry)
				if now.After(entry.expiresAt) {
					b.log.Info("unpairing grace period expired, clearing retained command",
						"controller_id", entry.controllerID, "controller_code", entry.controllerCode)
					_ = b.ClearRetainedTopic(context.Background(), fmt.Sprintf("c/%s/cmd", entry.controllerCode))
					b.unpairings.Delete(key)
				}
				return true
			})
		}
	}
}
