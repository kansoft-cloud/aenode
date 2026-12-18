package tunnel_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"
	"testing"
	"time"

	nodetunnel "github.com/kansoft-cloud/aenode/internal/transport/tunnel"
	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/hashicorp/yamux"
)

func TestNodeTunnel_WithMockCloud(t *testing.T) {
	// 1. Setup simulated Cloud Server
	var session *yamux.Session
	var registeredNodeID string

	cloudMux := chi.NewRouter()
	cloudServer := httptest.NewServer(nil)
	defer cloudServer.Close()

	cloudMux.Get("/api/v1/tunnel/connect", func(w http.ResponseWriter, r *http.Request) {
		nodeID := r.Header.Get("X-Node-ID")
		wsConn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("accept ws: %v", err)
			return
		}

		shortID := "k8f2m9"
		ack := map[string]any{
			"success":    true,
			"node_id":    nodeID,
			"short_id":   shortID,
			"public_url": cloudServer.URL + "/t/" + shortID,
		}
		ackBytes, _ := json.Marshal(ack)
		_ = wsConn.Write(r.Context(), websocket.MessageText, ackBytes)

		netConn := websocket.NetConn(r.Context(), wsConn, websocket.MessageBinary)
		s, err := yamux.Server(netConn, yamux.DefaultConfig())
		if err != nil {
			t.Errorf("yamux server: %v", err)
			return
		}
		session = s
		registeredNodeID = nodeID
		<-s.CloseChan()
	})

	cloudMux.HandleFunc("/t/{nodeID}/*", func(w http.ResponseWriter, r *http.Request) {
		if session == nil {
			http.Error(w, "node offline", http.StatusBadGateway)
			return
		}
		stream, err := session.Open()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		prefix := "/t/" + chi.URLParam(r, "nodeID")
		targetPath := strings.TrimPrefix(r.URL.Path, prefix)
		proxy := &httputil.ReverseProxy{
			Director: func(req *http.Request) {
				req.URL.Scheme = "http"
				req.URL.Host = r.Host
				req.URL.Path = targetPath
			},
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					return stream, nil
				},
				DisableKeepAlives: true,
			},
		}
		proxy.ServeHTTP(w, r)
	})

	cloudServer.Config.Handler = cloudMux

	// 2. Setup simulated Node local router with a health endpoint
	nodeRouter := chi.NewRouter()
	nodeRouter.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":    "ok",
			"node_name": "Test Node",
			"server_id": "test-node-123",
		})
	})

	// 3. Connect Node Tunnel Client to Cloud
	wsURL := "ws" + strings.TrimPrefix(cloudServer.URL, "http") + "/api/v1/tunnel/connect"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := nodetunnel.NewClient(nodetunnel.Config{
		CloudURL: wsURL,
		ServerID: "test-node-123",
		NodeName: "Test Node",
	}, nodeRouter, nil)

	go client.Start(ctx)

	// Wait up to 3 seconds for tunnel to register
	for range 30 {
		if session != nil && registeredNodeID == "test-node-123" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if session == nil {
		t.Fatal("expected node to register session, but timed out")
	}

	// 4. Send request to Cloud Public URL: /t/k8f2m9/api/v1/health
	proxyURL := fmt.Sprintf("%s/t/k8f2m9/api/v1/health", cloudServer.URL)
	resp, err := http.Get(proxyURL)
	if err != nil {
		t.Fatalf("request via cloud tunnel failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected status 200, got %d. Body: %s", resp.StatusCode, string(body))
	}

	var res map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}

	if res["status"] != "ok" || res["server_id"] != "test-node-123" {
		t.Fatalf("unexpected response payload: %+v", res)
	}
}

func TestNodeTunnel_FallbackToDBOnAuthFailed(t *testing.T) {
	var session *yamux.Session
	var acceptedToken string

	cloudMux := chi.NewRouter()
	cloudServer := httptest.NewServer(nil)
	defer cloudServer.Close()

	cloudMux.Get("/api/v1/tunnel/connect", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("node_token")
		if token != "valid-db-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		wsConn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("accept ws: %v", err)
			return
		}

		ack := map[string]any{
			"success":    true,
			"node_id":    "test-fallback-node",
			"short_id":   "fallback-ok",
			"public_url": cloudServer.URL + "/t/fallback-ok",
		}
		ackBytes, _ := json.Marshal(ack)
		_ = wsConn.Write(r.Context(), websocket.MessageText, ackBytes)

		netConn := websocket.NetConn(r.Context(), wsConn, websocket.MessageBinary)
		s, err := yamux.Server(netConn, yamux.DefaultConfig())
		if err != nil {
			t.Errorf("yamux server: %v", err)
			return
		}
		session = s
		acceptedToken = token
		<-s.CloseChan()
	})

	cloudServer.Config.Handler = cloudMux

	wsURL := "ws" + strings.TrimPrefix(cloudServer.URL, "http") + "/api/v1/tunnel/connect"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := nodetunnel.NewClient(nodetunnel.Config{
		CloudURL:  wsURL,
		ServerID:  "test-fallback-node",
		NodeName:  "Fallback Node",
		NodeToken: "bad-env-token",
	}, nil, nil)

	client.SetFallbackConfigProvider(func() (string, string) {
		return wsURL, "valid-db-token"
	})

	go client.Start(ctx)

	// Wait up to 3 seconds for fallback to connect
	for range 30 {
		if session != nil && acceptedToken == "valid-db-token" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	if session == nil || acceptedToken != "valid-db-token" {
		t.Fatalf("expected client to fall back to valid-db-token, got acceptedToken=%s", acceptedToken)
	}

	activeURL, activeToken := client.GetActiveConfig()
	serverHost := strings.TrimPrefix(cloudServer.URL, "http://")
	if activeToken != "valid-db-token" || !strings.Contains(activeURL, serverHost) {
		t.Errorf("unexpected active config: url=%s, token=%s", activeURL, activeToken)
	}
}
