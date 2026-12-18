package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/role"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/golang-jwt/jwt/v5"
)

type mockUserRepo struct {
	users map[string]*user.User
}

func (m *mockUserRepo) GetByID(_ context.Context, id string) (*user.User, error) {
	if u, ok := m.users[id]; ok {
		return u, nil
	}
	return nil, user.ErrNotFound
}
func (m *mockUserRepo) GetByUsername(_ context.Context, username string) (*user.User, error) {
	return nil, user.ErrNotFound
}
func (m *mockUserRepo) List(_ context.Context, _ string, _ int, _ string) ([]*user.User, error) {
	return nil, nil
}
func (m *mockUserRepo) Create(_ context.Context, _ *user.User) error  { return nil }
func (m *mockUserRepo) Update(_ context.Context, _ *user.User) error  { return nil }
func (m *mockUserRepo) UpdatePassword(_ context.Context, _, _, _ string) error {
	return nil
}
func (m *mockUserRepo) Delete(_ context.Context, _ string) error { return nil }

func generateTestToken(secret, userID, username, roleID string) string {
	claims := &middleware.Claims{
		UserID:   userID,
		Username: username,
		RoleID:   roleID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString([]byte(secret))
	return tokenStr
}

func TestWebSocketAuthFailures(t *testing.T) {
	secret := "test-secret"
	bus := eventbus.New()
	hub := NewHub(bus, nil)
	defer hub.Close()

	userRepo := &mockUserRepo{users: make(map[string]*user.User)}
	handler := NewHandler(hub, secret, userRepo)

	// 1. Missing token
	req := httptest.NewRequest("GET", "/api/v1/ws", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", rec.Code)
	}

	var env response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("failed to decode response envelope: %v", err)
	}
	if env.Success || env.Error == nil || env.Error.Code != "unauthorized" {
		t.Fatalf("unexpected error envelope: %+v", env)
	}

	// 2. Invalid token
	req = httptest.NewRequest("GET", "/api/v1/ws", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", rec.Code)
	}
}

func TestWebSocketConnectAndMessaging(t *testing.T) {
	secret := "test-secret"
	bus := eventbus.New()
	hub := NewHub(bus, nil)
	defer hub.Close()

	testUser := &user.User{
		ID:       "u-1",
		Username: "operator",
		Status:   "active",
		Role: &role.Role{
			ID:   "r-1",
			Name: "Operator",
			Permissions: map[string]string{
				"controller": "read",
			},
		},
	}

	userRepo := &mockUserRepo{
		users: map[string]*user.User{
			"u-1": testUser,
		},
	}
	handler := NewHandler(hub, secret, userRepo)

	server := httptest.NewServer(handler)
	defer server.Close()

	token := generateTestToken(secret, "u-1", "operator", "r-1")

	// Connect via query param or header
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "?token=" + token
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, resp, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("expected status 101, got %d", resp.StatusCode)
	}

	// 1. Subscribe to permitted topic "controller.status"
	subMsg := InboundMessage{
		Op:     "subscribe",
		Topics: []string{"controller.status", "zone.updated"},
	}
	if err := wsjson.Write(ctx, conn, subMsg); err != nil {
		t.Fatalf("write subscribe failed: %v", err)
	}

	// Read 2 responses: 1 ack for controller.status, 1 error for zone.updated (no zone permission)
	var acks []OutboundMessage
	for i := 0; i < 2; i++ {
		var out OutboundMessage
		if err := wsjson.Read(ctx, conn, &out); err != nil {
			t.Fatalf("read response %d failed: %v", i, err)
		}
		acks = append(acks, out)
	}

	foundAck := false
	foundForbidden := false
	for _, m := range acks {
		if m.Type == "ack" && m.Topic == "controller.status" {
			foundAck = true
		}
		if m.Type == "error" && m.Topic == "zone.updated" && m.Error != nil && m.Error.Code == "forbidden" {
			foundForbidden = true
		}
	}

	if !foundAck {
		t.Fatal("did not receive ack for controller.status")
	}
	if !foundForbidden {
		t.Fatal("did not receive forbidden error for zone.updated")
	}

	// 2. Publish event to EventBus -> should be received by client
	bus.Publish("controller.status", map[string]any{"id": "ctrl-1", "online": true})

	var eventMsg OutboundMessage
	if err := wsjson.Read(ctx, conn, &eventMsg); err != nil {
		t.Fatalf("read broadcast event failed: %v", err)
	}

	if eventMsg.Type != "event" || eventMsg.Topic != "controller.status" {
		t.Fatalf("unexpected event message: %+v", eventMsg)
	}
}

type mockSnapshotProvider struct {
	snapshots map[string][]any
}

func (m *mockSnapshotProvider) GetSnapshot(_ context.Context, topic string) ([]any, bool) {
	val, ok := m.snapshots[topic]
	return val, ok
}

func TestWebSocket_SnapshotOnSubscribe(t *testing.T) {
	secret := "test-secret"
	bus := eventbus.New()
	hub := NewHub(bus, nil)
	defer hub.Close()

	hub.SetSnapshotProvider(&mockSnapshotProvider{
		snapshots: map[string][]any{
			"controller.status": {
				map[string]any{"controller_id": "c1", "is_online": true},
			},
		},
	})

	testUser := &user.User{
		ID:       "u-1",
		Username: "operator",
		Status:   "active",
		Role: &role.Role{
			ID:   "r-1",
			Name: "Operator",
			Permissions: map[string]string{
				"controller": "read",
			},
		},
	}
	userRepo := &mockUserRepo{
		users: map[string]*user.User{
			"u-1": testUser,
		},
	}
	h := NewHandler(hub, secret, userRepo)
	server := httptest.NewServer(h)
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token := generateTestToken(secret, "u-1", "operator", "r-1")
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "?token=" + token
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	if err := wsjson.Write(ctx, conn, InboundMessage{
		Op:     "subscribe",
		Topics: []string{"controller.status"},
	}); err != nil {
		t.Fatalf("write subscribe failed: %v", err)
	}

	// 1. Read ack
	var ackMsg OutboundMessage
	if err := wsjson.Read(ctx, conn, &ackMsg); err != nil {
		t.Fatalf("read ack failed: %v", err)
	}
	if ackMsg.Type != "ack" || ackMsg.Topic != "controller.status" {
		t.Fatalf("unexpected ack message: %+v", ackMsg)
	}

	// 2. Read snapshot
	var snapMsg OutboundMessage
	if err := wsjson.Read(ctx, conn, &snapMsg); err != nil {
		t.Fatalf("read snapshot failed: %v", err)
	}
	if snapMsg.Type != "snapshot" || snapMsg.Topic != "controller.status" {
		t.Fatalf("unexpected snapshot message: %+v", snapMsg)
	}
}

func TestWebSocket_CoalescedEventBatchAndSkipSnapshot(t *testing.T) {
	secret := "test-secret"
	bus := eventbus.New()
	hub := NewHub(bus, nil)
	defer hub.Close()

	hub.SetSnapshotProvider(&mockSnapshotProvider{
		snapshots: map[string][]any{
			"iopoint.controller.c1": {
				map[string]any{"point_id": "p1", "value": 10},
			},
		},
	})

	testUser := &user.User{
		ID:       "u-1",
		Username: "operator",
		Status:   "active",
		Role: &role.Role{
			ID:   "r-1",
			Name: "Operator",
			Permissions: map[string]string{
				"iopoint": "read",
			},
		},
	}
	userRepo := &mockUserRepo{users: map[string]*user.User{"u-1": testUser}}
	h := NewHandler(hub, secret, userRepo)
	server := httptest.NewServer(h)
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token := generateTestToken(secret, "u-1", "operator", "r-1")
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "?token=" + token
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	if err := wsjson.Write(ctx, conn, InboundMessage{
		Op:           "subscribe",
		Topics:       []string{"iopoint.controller.c1", "iopoint.state.p1"},
		SkipSnapshot: true,
	}); err != nil {
		t.Fatalf("write subscribe failed: %v", err)
	}

	var ackMsg OutboundMessage
	if err := wsjson.Read(ctx, conn, &ackMsg); err != nil {
		t.Fatalf("read ack failed: %v", err)
	}
	if ackMsg.Type != "ack" || len(ackMsg.Topics) != 2 {
		t.Fatalf("expected bulk ack for 2 topics, got %+v", ackMsg)
	}

	// Rapid updates to p1 and p2
	bus.Publish("iopoint.controller.c1", map[string]any{"point_id": "p1", "value": 1})
	bus.Publish("iopoint.controller.c1", map[string]any{"point_id": "p1", "value": 2})
	bus.Publish("iopoint.controller.c1", map[string]any{"point_id": "p2", "value": 99})
	bus.Publish("iopoint.state.p1", map[string]any{"point_id": "p1", "value": 2})

	var batchMsg OutboundMessage
	if err := wsjson.Read(ctx, conn, &batchMsg); err != nil {
		t.Fatalf("read event_batch failed: %v", err)
	}
	if batchMsg.Type != "event_batch" {
		t.Fatalf("expected event_batch (and no snapshot), got %+v", batchMsg)
	}
	if len(batchMsg.Items) != 3 {
		t.Fatalf("expected 3 coalesced items (c1:p1, c1:p2, state:p1), got %d: %+v", len(batchMsg.Items), batchMsg.Items)
	}
}

func TestWebSocket_MaxTopicsLimit(t *testing.T) {
	secret := "test-secret"
	bus := eventbus.New()
	hub := NewHub(bus, nil)
	defer hub.Close()

	testUser := &user.User{
		ID:       "u-1",
		Username: "admin",
		Status:   "active",
		Role: &role.Role{
			ID:          "r-1",
			Name:        "Admin",
			Permissions: map[string]string{"*": "*"},
		},
	}
	userRepo := &mockUserRepo{users: map[string]*user.User{"u-1": testUser}}
	h := NewHandler(hub, secret, userRepo)
	server := httptest.NewServer(h)
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token := generateTestToken(secret, "u-1", "admin", "r-1")
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "?token=" + token
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	topics := make([]string, 501)
	for i := range topics {
		topics[i] = fmt.Sprintf("iopoint.state.p-%d", i)
	}
	if err := wsjson.Write(ctx, conn, InboundMessage{
		Op:           "subscribe",
		Topics:       topics,
		SkipSnapshot: true,
	}); err != nil {
		t.Fatalf("write subscribe failed: %v", err)
	}

	var gotLimitErr bool
	var gotAck bool
	for i := 0; i < 2; i++ {
		var out OutboundMessage
		if err := wsjson.Read(ctx, conn, &out); err != nil {
			t.Fatalf("read msg %d failed: %v", i, err)
		}
		if out.Type == "error" && out.Error != nil && out.Error.Code == "limit_exceeded" {
			gotLimitErr = true
		}
		if out.Type == "ack" && len(out.Topics) == 500 {
			gotAck = true
		}
	}
	if !gotLimitErr || !gotAck {
		t.Fatalf("expected limit_exceeded error and 500-topic ack, got limitErr=%v ack=%v", gotLimitErr, gotAck)
	}
}
