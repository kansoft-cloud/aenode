package mqtt

import (
	"bytes"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"strings"
	"time"

	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/packets"
)

type brokerHook struct {
	mochi.HookBase
	b *Broker
}

func (h *brokerHook) ID() string {
	return "node-controller-bridge"
}

func (h *brokerHook) Provides(b byte) bool {
	return bytes.Contains([]byte{
		mochi.OnConnectAuthenticate,
		mochi.OnACLCheck,
		mochi.OnSessionEstablished,
		mochi.OnDisconnect,
	}, []byte{b})
}

func (h *brokerHook) OnConnectAuthenticate(cl *mochi.Client, pk packets.Packet) bool {
	// 1. mTLS authentication if client certificate is provided
	if tlsConn, ok := cl.Net.Conn.(*tls.Conn); ok {
		state := tlsConn.ConnectionState()
		if len(state.PeerCertificates) > 0 {
			ctrlID := state.PeerCertificates[0].Subject.CommonName
			ctrl, err := h.b.ctrlRepo.GetControllerByID(context.Background(), ctrlID)
			var ctrlCode string
			isUnpairing := false

			if err == nil && ctrl != nil {
				if ctrl.SimulationMode || h.b.IsSimulating(ctrlID) {
					h.b.log.Warn("mqtt mtls rejected: controller is in simulation mode", "client_id", cl.ID, "controller_id", ctrlID, "controller_code", ctrl.Code)
					return false
				}
				ctrlCode = ctrl.Code
				if _, ok := h.b.IsUnpairing(ctrlID); ok {
					isUnpairing = true
				}
			} else {
				// Optimistic delete scenario: controller removed from DB but in unpairing grace period
				if entry, ok := h.b.IsUnpairing(ctrlID); ok {
					ctrlCode = entry.controllerCode
					isUnpairing = true
				} else {
					h.b.log.Warn("mqtt mtls rejected: controller not found in database or unpairing map", "client_id", cl.ID, "controller_id", ctrlID, "error", err)
					return false
				}
			}

			h.b.sessions.Store(cl.ID, clientSession{
				role:           clientRoleController,
				controllerID:   ctrlID,
				controllerCode: ctrlCode,
				remoteAddr:     cl.Net.Remote,
				isUnpairing:    isUnpairing,
			})
			if !isUnpairing && h.b.networkMetrics != nil {
				if mc, ok := tlsConn.NetConn().(*meteredConn); ok {
					mc.Bind(ctrlID, h.b.networkMetrics)
				}
			}
			h.b.log.Info("mqtt controller authenticated via mtls", "client_id", cl.ID, "controller_id", ctrlID, "controller_code", ctrlCode, "is_unpairing", isUnpairing)
			return true
		}
	}

	// 2. Username/Password authentication for Admin
	username := string(pk.Connect.Username)
	password := string(pk.Connect.Password)

	if h.b.cfg.AdminUsername != "" &&
		subtle.ConstantTimeCompare([]byte(username), []byte(h.b.cfg.AdminUsername)) == 1 &&
		subtle.ConstantTimeCompare([]byte(password), []byte(h.b.cfg.AdminPassword)) == 1 {
		h.b.sessions.Store(cl.ID, clientSession{
			role:       clientRoleAdmin,
			remoteAddr: cl.Net.Remote,
		})
		h.b.log.Info("mqtt admin authenticated successfully", "client_id", cl.ID, "remote", cl.Net.Remote)
		return true
	}

	h.b.log.Warn("mqtt connection rejected: unauthorized", "client_id", cl.ID, "remote", cl.Net.Remote)
	return false
}

func (h *brokerHook) OnACLCheck(cl *mochi.Client, topic string, write bool) bool {
	if cl.Net.Inline || cl.ID == mochi.InlineClientId {
		return true
	}

	val, ok := h.b.sessions.Load(cl.ID)
	if !ok {
		return false
	}
	sess := val.(clientSession)

	if sess.role == clientRoleAdmin {
		return true
	}

	if sess.role == clientRoleController {
		if sess.isUnpairing {
			// Quarantine ACL: only allow reading cmd and writing ack
			if !write && topic == "c/"+sess.controllerCode+"/cmd" {
				return true
			}
			if write && topic == "c/"+sess.controllerCode+"/ack" {
				return true
			}
			return false
		}
		return canControllerAccessTopic(sess.controllerCode, topic, write)
	}

	return false
}

// canControllerAccessTopic checks if controller can read/write to a topic.
func canControllerAccessTopic(controllerCode, topic string, write bool) bool {
	_ = write
	if controllerCode == "" {
		return false
	}
	// ponytail: allows only c/{controller_code}/#; extend here to allow shared topics (e.g. broadcast/#) when needed.
	prefix := "c/" + controllerCode + "/"
	return strings.HasPrefix(topic, prefix) || topic == "c/"+controllerCode
}

func (h *brokerHook) OnSessionEstablished(cl *mochi.Client, pk packets.Packet) {
	h.b.log.Info("mqtt client connected", "client_id", cl.ID, "remote", cl.Net.Remote)

	val, ok := h.b.sessions.Load(cl.ID)
	if !ok {
		return
	}
	sess := val.(clientSession)
	if sess.role == clientRoleController {
		if sess.isUnpairing {
			return
		}
		now := time.Now().UTC().Format(time.RFC3339)
		_ = h.b.ctrlRepo.UpdateOnlineStatus(context.Background(), sess.controllerID, true, now)
		if h.b.presence != nil {
			h.b.presence.RecordHeartbeat(sess.controllerID, sess.controllerCode)
		}
		if h.b.bus != nil {
			h.b.bus.Publish("controller.status", map[string]any{
				"controller_id":   sess.controllerID,
				"controller_code": sess.controllerCode,
				"is_online":       true,
				"last_seen_at":    now,
			})
		}
	}
}

func (h *brokerHook) OnDisconnect(cl *mochi.Client, err error, expire bool) {
	if cl.IsTakenOver() {
		h.b.log.Info("mqtt client connection taken over by new session", "client_id", cl.ID, "remote", cl.Net.Remote)
		return
	}

	h.b.log.Info("mqtt client disconnected", "client_id", cl.ID, "remote", cl.Net.Remote, "error", err)

	val, ok := h.b.sessions.Load(cl.ID)
	if !ok {
		return
	}
	sess := val.(clientSession)
	if sess.remoteAddr != "" && cl.Net.Remote != "" && sess.remoteAddr != cl.Net.Remote {
		return
	}
	if !h.b.sessions.CompareAndDelete(cl.ID, sess) {
		return
	}

	if sess.role == clientRoleController {
		if sess.isUnpairing || h.b.IsSimulating(sess.controllerID) {
			return
		}
		lastSeenAt := time.Now().UTC().Format(time.RFC3339)
		if h.b.presence != nil {
			if ts, ok := h.b.presence.LastSeenAt(sess.controllerID); ok {
				lastSeenAt = ts
			}
			h.b.presence.MarkOffline(sess.controllerID, sess.controllerCode)
		}
		_ = h.b.ctrlRepo.UpdateOnlineStatus(context.Background(), sess.controllerID, false, lastSeenAt)
		if h.b.bus != nil {
			h.b.bus.Publish("controller.status", map[string]any{
				"controller_id":   sess.controllerID,
				"controller_code": sess.controllerCode,
				"is_online":       false,
				"last_seen_at":    lastSeenAt,
			})
		}
	}
}
