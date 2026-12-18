package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	clientSendBufferSize = 512
	maxTopicsPerClient   = 500
	coalesceInterval     = 150 * time.Millisecond
)

type Client struct {
	hub     *Hub
	conn    *websocket.Conn
	user    *user.User
	send    chan []byte
	subsMu  sync.RWMutex
	subs    map[string]bool
	dirtyMu sync.Mutex
	dirty   map[string]BatchEventItem
	cancel  context.CancelFunc
}

func NewClient(hub *Hub, conn *websocket.Conn, u *user.User, cancel context.CancelFunc) *Client {
	return &Client{
		hub:    hub,
		conn:   conn,
		user:   u,
		send:   make(chan []byte, clientSendBufferSize),
		subs:   make(map[string]bool),
		dirty:  make(map[string]BatchEventItem),
		cancel: cancel,
	}
}

func (c *Client) IsSubscribed(topic string) bool {
	c.subsMu.RLock()
	defer c.subsMu.RUnlock()

	for pattern := range c.subs {
		if pattern == "*" || pattern == "#" || pattern == topic {
			return true
		}
		if strings.HasSuffix(pattern, ".*") {
			prefix := strings.TrimSuffix(pattern, ".*")
			if strings.HasPrefix(topic, prefix+".") {
				return true
			}
		}
	}
	return false
}

func (c *Client) Send(data []byte) {
	select {
	case c.send <- data:
	default:
		// Queue is full, drop to prevent hanging
	}
}

func (c *Client) SendJSON(v any) {
	data, err := json.Marshal(v)
	if err == nil {
		c.Send(data)
	}
}

func coalesceKey(topic string, payload any) string {
	if m, ok := payload.(map[string]any); ok {
		if pid, ok := m["point_id"]; ok && pid != nil {
			return topic + "|p:" + fmt.Sprintf("%v", pid)
		}
		if cid, ok := m["controller_id"]; ok && cid != nil {
			return topic + "|c:" + fmt.Sprintf("%v", cid)
		}
	}
	return topic
}

func (c *Client) EnqueueCoalesced(topic string, payload any, ts int64) {
	key := coalesceKey(topic, payload)
	c.dirtyMu.Lock()
	c.dirty[key] = BatchEventItem{
		Topic:   topic,
		Payload: payload,
		TS:      ts,
	}
	c.dirtyMu.Unlock()
}

func (c *Client) drainCoalesced() []BatchEventItem {
	c.dirtyMu.Lock()
	if len(c.dirty) == 0 {
		c.dirtyMu.Unlock()
		return nil
	}
	items := make([]BatchEventItem, 0, len(c.dirty))
	for _, item := range c.dirty {
		items = append(items, item)
	}
	c.dirty = make(map[string]BatchEventItem)
	c.dirtyMu.Unlock()
	return items
}

func (c *Client) HandleSubscribe(topics []string, skipSnapshot bool) {
	now := time.Now().UnixMilli()
	var acked []string

	for _, t := range topics {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}

		if !CanSubscribeTopic(c.user, t) {
			c.SendJSON(OutboundMessage{
				Type:  "error",
				Topic: t,
				Error: &Error{
					Code:    "forbidden",
					Message: "insufficient permission for topic",
				},
				TS: now,
			})
			continue
		}

		c.subsMu.Lock()
		already := c.subs[t]
		atLimit := !already && len(c.subs) >= maxTopicsPerClient
		if !atLimit {
			c.subs[t] = true
		}
		c.subsMu.Unlock()

		if atLimit {
			c.SendJSON(OutboundMessage{
				Type:  "error",
				Topic: t,
				Error: &Error{
					Code:    "limit_exceeded",
					Message: "maximum subscribed topics reached",
				},
				TS: now,
			})
			continue
		}

		c.hub.AddSubscription(c, t)
		acked = append(acked, t)
	}

	if len(acked) > 0 {
		ackMsg := OutboundMessage{
			Type:   "ack",
			Topics: acked,
			TS:     now,
		}
		if len(acked) == 1 {
			ackMsg.Topic = acked[0]
		}
		c.SendJSON(ackMsg)

		if !skipSnapshot {
			for _, t := range acked {
				snapCtx, snapCancel := context.WithTimeout(context.Background(), 3*time.Second)
				snapshots, ok := c.hub.GetSnapshot(snapCtx, t)
				snapCancel()
				if ok && len(snapshots) > 0 {
					c.SendJSON(OutboundMessage{
						Type:    "snapshot",
						Topic:   t,
						Payload: snapshots,
						TS:      now,
					})
				}
			}
		}
	}
}

func (c *Client) HandleUnsubscribe(topics []string) {
	now := time.Now().UnixMilli()
	var removed []string

	c.subsMu.Lock()
	for _, t := range topics {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		delete(c.subs, t)
		removed = append(removed, t)
	}
	c.subsMu.Unlock()

	for _, t := range removed {
		c.hub.RemoveSubscription(c, t)
	}

	if len(removed) > 0 {
		ackMsg := OutboundMessage{
			Type:   "ack",
			Topics: removed,
			TS:     now,
		}
		if len(removed) == 1 {
			ackMsg.Topic = removed[0]
		}
		c.SendJSON(ackMsg)
	}
}

func (c *Client) ReadPump(ctx context.Context) {
	defer func() {
		c.hub.Unregister(c)
		c.cancel()
	}()

	for {
		var inbound InboundMessage
		err := wsjson.Read(ctx, c.conn, &inbound)
		if err != nil {
			return
		}

		switch strings.ToLower(strings.TrimSpace(inbound.Op)) {
		case "subscribe":
			c.HandleSubscribe(inbound.Topics, inbound.SkipSnapshot)
		case "unsubscribe":
			c.HandleUnsubscribe(inbound.Topics)
		case "ping":
			c.SendJSON(OutboundMessage{
				Type: "pong",
				TS:   time.Now().UnixMilli(),
			})
		}
	}
}

func (c *Client) writeBytes(ctx context.Context, data []byte) error {
	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.conn.Write(writeCtx, websocket.MessageText, data)
}

func (c *Client) WritePump(ctx context.Context) {
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	coalesceTicker := time.NewTicker(coalesceInterval)
	defer coalesceTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			_ = c.conn.Close(websocket.StatusNormalClosure, "server closed")
			return
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			if err := c.writeBytes(ctx, msg); err != nil {
				return
			}
		case <-coalesceTicker.C:
			items := c.drainCoalesced()
			if len(items) == 0 {
				continue
			}
			data, err := json.Marshal(OutboundMessage{
				Type:  "event_batch",
				Items: items,
				TS:    time.Now().UnixMilli(),
			})
			if err != nil {
				continue
			}
			if err := c.writeBytes(ctx, data); err != nil {
				return
			}
		case <-pingTicker.C:
			pingCtx, pingCancel := context.WithTimeout(ctx, 10*time.Second)
			err := c.conn.Ping(pingCtx)
			pingCancel()
			if err != nil {
				return
			}
		}
	}
}
