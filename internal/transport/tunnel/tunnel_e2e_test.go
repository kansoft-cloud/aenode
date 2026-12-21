package tunnel_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	nodetunnel "github.com/kansoft-cloud/aenode/internal/transport/tunnel"
	"github.com/quic-go/quic-go"
)

func generateTestTLSConfig(t *testing.T) *tls.Config {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	keyBytes, _ := x509.MarshalECPrivateKey(priv)
	cert, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes}),
	)
	if err != nil {
		t.Fatalf("keypair: %v", err)
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{nodetunnel.TunnelALPN},
		MinVersion:   tls.VersionTLS13,
	}
}

type mockHandshakeReq struct {
	Token       string `json:"token"`
	ServerID    string `json:"server_id"`
	NodeID      string `json:"node_id"`
	NodeName    string `json:"node_name"`
	NodeVersion string `json:"node_version"`
}

func startMockQUICCloud(t *testing.T, onHandshake func(conn *quic.Conn, stream *quic.Stream, req mockHandshakeReq, cloudHTTPURL string)) (*httptest.Server, string) {
	t.Helper()
	ln, err := quic.ListenAddr("127.0.0.1:0", generateTestTLSConfig(t), nodetunnel.DefaultQUICConfig())
	if err != nil {
		t.Fatalf("quic listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	quicAddr := ln.Addr().String()

	cloudMux := chi.NewRouter()
	cloudServer := httptest.NewServer(nil)
	t.Cleanup(cloudServer.Close)

	cloudMux.Get("/api/v1/tunnel/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]string{
				"addr": quicAddr,
			},
		})
	})

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	go func() {
		for {
			conn, err := ln.Accept(ctx)
			if err != nil {
				return
			}
			go func(c *quic.Conn) {
				// Echo datagram pings
				go func() {
					for {
						msg, err := c.ReceiveDatagram(c.Context())
						if err != nil {
							return
						}
						if len(msg) >= 17 && msg[0] == 0x01 {
							pong := make([]byte, 17)
							pong[0] = 0x02
							copy(pong[1:17], msg[1:17])
							_ = c.SendDatagram(pong)
						}
					}
				}()

				stream, err := c.AcceptStream(c.Context())
				if err != nil {
					return
				}
				reader := bufio.NewReaderSize(stream, 64*1024)
				line, err := reader.ReadBytes('\n')
				if err != nil && len(line) == 0 {
					return
				}
				var req mockHandshakeReq
				_ = json.Unmarshal(bytes.TrimSpace(line), &req)
				onHandshake(c, stream, req, cloudServer.URL)
			}(conn)
		}
	}()

	cloudServer.Config.Handler = cloudMux
	return cloudServer, quicAddr
}

func TestNodeTunnel_WithMockCloud(t *testing.T) {
	var mu sync.Mutex
	var activeConn *quic.Conn
	var registeredNodeID string

	cloudServer, _ := startMockQUICCloud(t, func(conn *quic.Conn, stream *quic.Stream, req mockHandshakeReq, cloudHTTPURL string) {
		shortID := "k8f2m9"
		ack := map[string]any{
			"success":    true,
			"node_id":    req.NodeID,
			"short_id":   shortID,
			"public_url": cloudHTTPURL + "/t/" + shortID,
		}
		b, _ := json.Marshal(ack)
		_, _ = stream.Write(append(b, '\n'))

		mu.Lock()
		activeConn = conn
		registeredNodeID = req.NodeID
		mu.Unlock()
	})

	// Add proxy route to cloudServer
	origHandler := cloudServer.Config.Handler
	mux := chi.NewRouter()
	mux.Mount("/", origHandler)
	mux.HandleFunc("/t/{nodeID}/*", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		c := activeConn
		mu.Unlock()
		if c == nil {
			http.Error(w, "node offline", http.StatusBadGateway)
			return
		}
		stream, err := c.OpenStreamSync(r.Context())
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
					return &mockStreamConn{Stream: stream, local: c.LocalAddr(), remote: c.RemoteAddr()}, nil
				},
				DisableKeepAlives: true,
			},
		}
		proxy.ServeHTTP(w, r)
	})
	cloudServer.Config.Handler = mux

	nodeRouter := chi.NewRouter()
	nodeRouter.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":    "ok",
			"node_name": "Test Node",
			"server_id": "test-node-123",
		})
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := nodetunnel.NewClient(nodetunnel.Config{
		CloudURL: cloudServer.URL,
		ServerID: "test-node-123",
		NodeName: "Test Node",
	}, nodeRouter, nil)

	go client.Start(ctx)

	if !client.WaitForConnection(ctx, 3*time.Second) {
		t.Fatal("expected node to connect, timed out")
	}

	mu.Lock()
	gotID := registeredNodeID
	mu.Unlock()
	if gotID != "test-node-123" {
		t.Fatalf("expected registeredNodeID test-node-123, got %q", gotID)
	}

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

type mockStreamConn struct {
	*quic.Stream
	local  net.Addr
	remote net.Addr
}

func (c *mockStreamConn) LocalAddr() net.Addr  { return c.local }
func (c *mockStreamConn) RemoteAddr() net.Addr { return c.remote }
func (c *mockStreamConn) Close() error {
	c.Stream.CancelRead(0)
	return c.Stream.Close()
}

func TestNodeTunnel_FallbackToDBOnAuthFailed(t *testing.T) {
	var mu sync.Mutex
	var acceptedToken string

	cloudServer, _ := startMockQUICCloud(t, func(conn *quic.Conn, stream *quic.Stream, req mockHandshakeReq, cloudHTTPURL string) {
		if req.Token != "valid-db-token" {
			b, _ := json.Marshal(map[string]any{
				"success": false,
				"code":    "NODE_AUTH_FAILED",
				"message": "unauthorized",
			})
			_, _ = stream.Write(append(b, '\n'))
			_ = stream.Close()
			return
		}

		b, _ := json.Marshal(map[string]any{
			"success":    true,
			"node_id":    "test-fallback-node",
			"short_id":   "fallback-ok",
			"public_url": cloudHTTPURL + "/t/fallback-ok",
		})
		_, _ = stream.Write(append(b, '\n'))

		mu.Lock()
		acceptedToken = req.Token
		mu.Unlock()
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := nodetunnel.NewClient(nodetunnel.Config{
		CloudURL:  cloudServer.URL,
		ServerID:  "test-fallback-node",
		NodeName:  "Fallback Node",
		NodeToken: "bad-env-token",
	}, nil, nil)

	client.SetFallbackConfigProvider(func() (string, string) {
		return cloudServer.URL, "valid-db-token"
	})

	go client.Start(ctx)

	if !client.WaitForConnection(ctx, 3*time.Second) {
		t.Fatal("timed out waiting for fallback connection")
	}

	mu.Lock()
	gotToken := acceptedToken
	mu.Unlock()
	if gotToken != "valid-db-token" {
		t.Fatalf("expected valid-db-token, got %q", gotToken)
	}

	activeURL, activeToken := client.GetActiveConfig()
	if activeToken != "valid-db-token" || activeURL != cloudServer.URL {
		t.Errorf("unexpected active config: url=%s, token=%s", activeURL, activeToken)
	}
}

func TestNodeTunnel_PreservesCloudPublicURL_Metrics_And_QuotaError(t *testing.T) {
	customURL := "https://custom-tunnel.example.com/t/n-abc123"
	now := time.Now().UTC()
	exp := now.Add(60 * time.Minute)

	cloudServer, _ := startMockQUICCloud(t, func(conn *quic.Conn, stream *quic.Stream, req mockHandshakeReq, _ string) {
		if req.Token == "ae-quota-token" {
			b, _ := json.Marshal(map[string]any{
				"success": false,
				"code":    "QUOTA_EXCEEDED",
				"message": "Node quota reached",
			})
			_, _ = stream.Write(append(b, '\n'))
			_ = stream.Close()
			return
		}
		if req.Token == "ae-mismatch-token" {
			b, _ := json.Marshal(map[string]any{
				"success": false,
				"code":    "NODE_SERVER_ID_MISMATCH",
				"message": "Server mismatch",
			})
			_, _ = stream.Write(append(b, '\n'))
			_ = stream.Close()
			return
		}

		b, _ := json.Marshal(map[string]any{
			"success":         true,
			"node_id":         "node-1",
			"node_code":       "n-abc123",
			"node_name":       "Edge One",
			"public_url":      customURL,
			"session_minutes": 60,
			"url_expires_at":  exp.Format(time.RFC3339),
			"server_time":     now.Format(time.RFC3339),
		})
		_, _ = stream.Write(append(b, '\n'))
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := nodetunnel.NewClient(nodetunnel.Config{
		CloudURL:  cloudServer.URL,
		ServerID:  "node-1",
		NodeName:  "Edge One",
		NodeToken: "ae-valid-token-123456",
	}, nil, nil)

	go client.Start(ctx)

	if !client.WaitForConnection(ctx, 3*time.Second) {
		t.Fatal("timed out waiting for tunnel connection")
	}

	var snap nodetunnel.StatusSnapshot
	for range 20 {
		snap = client.GetSnapshot()
		if snap.LatencyMs >= 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if snap.PublicURL != customURL {
		t.Fatalf("expected custom cloud public_url %q, got %q", customURL, snap.PublicURL)
	}
	if snap.LatencyMs < 0 {
		t.Fatalf("expected measured latency >= 0, got %d", snap.LatencyMs)
	}
	if snap.SessionMinutes != 60 || snap.URLExpiresAt == "" {
		t.Fatalf("expected session_minutes=60 and url_expires_at set, got %+v", snap)
	}

	client.UpdateConfig(cloudServer.URL, "ae-quota-token")
	for range 30 {
		if client.GetAuthError() == "quota_exceeded" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if client.GetAuthError() != "quota_exceeded" {
		t.Fatalf("expected authError quota_exceeded, got %q", client.GetAuthError())
	}
	if _, tok := client.GetActiveConfig(); tok != "ae-quota-token" {
		t.Fatalf("expected token to be retained in RAM on quota error, got %q", tok)
	}

	client.UpdateConfig(cloudServer.URL, "ae-mismatch-token")
	for range 30 {
		if client.GetAuthError() == "server_id_mismatch" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if client.GetAuthError() != "server_id_mismatch" {
		t.Fatalf("expected authError server_id_mismatch, got %q", client.GetAuthError())
	}
}

func TestNodeTunnel_RealtimePing1s(t *testing.T) {
	cloudServer, _ := startMockQUICCloud(t, func(conn *quic.Conn, stream *quic.Stream, req mockHandshakeReq, cloudHTTPURL string) {
		b, _ := json.Marshal(map[string]any{
			"success":    true,
			"node_id":    "node-ping-1s",
			"node_code":  "ping-1s",
			"public_url": cloudHTTPURL + "/t/ping-1s",
		})
		_, _ = stream.Write(append(b, '\n'))
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := nodetunnel.NewClient(nodetunnel.Config{
		CloudURL:  cloudServer.URL,
		ServerID:  "node-ping-1s",
		NodeName:  "Ping 1s Node",
		NodeToken: "ae-ping-1s",
	}, nil, nil)

	var updates atomic.Int32
	client.SetPingDemandChecker(func() bool { return true })
	client.SetOnStatusChanged(func(s nodetunnel.StatusSnapshot) {
		if s.IsConnected && s.LatencyMs >= 0 {
			updates.Add(1)
		}
	})

	go client.Start(ctx)

	if !client.WaitForConnection(ctx, 3*time.Second) {
		t.Fatal("timed out waiting for tunnel connection")
	}

	deadline := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if updates.Load() >= 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if got := updates.Load(); got < 2 {
		t.Fatalf("expected >= 2 1s latency updates within 2.5s, got %d", got)
	}
}
