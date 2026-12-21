package tunnel

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// normalizeHTTPBaseURL normalizes CLOUD_URL (including legacy ws(s):// or bare host) to http(s)://host[:port].
func normalizeHTTPBaseURL(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return ""
	}
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	if before, ok := strings.CutSuffix(s, "/api/v1/tunnel/connect"); ok {
		s = before
	}
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}

	if strings.HasPrefix(s, "ws://") {
		s = "http://" + strings.TrimPrefix(s, "ws://")
	} else if strings.HasPrefix(s, "wss://") {
		s = "https://" + strings.TrimPrefix(s, "wss://")
	} else if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		hostOnly := s
		if idx := strings.Index(hostOnly, "/"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if idx := strings.Index(hostOnly, ":"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
			s = "http://" + s
		} else {
			s = "https://" + s
		}
	}
	return strings.TrimRight(s, "/")
}

func isLocalOrInsecureURL(rawURL string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(rawURL))
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "ws://") {
		return true
	}
	base := normalizeHTTPBaseURL(rawURL)
	u, err := url.Parse(base)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// resolveTunnelAddr discovers the UDP tunnel address via GET /api/v1/tunnel/info, falling back to CLOUD_URL host:port.
func resolveTunnelAddr(ctx context.Context, cloudURL string, tlsInsecure bool) (addr string, serverName string, allowInsecure bool, err error) {
	baseURL := normalizeHTTPBaseURL(cloudURL)
	if baseURL == "" {
		return "", "", false, fmt.Errorf("invalid cloud url: %s", cloudURL)
	}
	u, parseErr := url.Parse(baseURL)
	if parseErr != nil || u.Hostname() == "" {
		return "", "", false, fmt.Errorf("invalid cloud url: %s", cloudURL)
	}

	host := u.Hostname()
	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "8081"
		}
	}
	fallbackAddr := net.JoinHostPort(host, port)
	if net.ParseIP(host) == nil {
		serverName = host
	}
	allowInsecure = tlsInsecure || isLocalOrInsecureURL(cloudURL)

	infoCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: allowInsecure,
			},
		},
	}

	req, reqErr := http.NewRequestWithContext(infoCtx, http.MethodGet, baseURL+"/api/v1/tunnel/info", nil)
	if reqErr == nil {
		if resp, doErr := client.Do(req); doErr == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
				var payload struct {
					Success bool `json:"success"`
					Data    *struct {
						Addr string `json:"addr"`
						Port string `json:"port"`
					} `json:"data"`
					Addr string `json:"addr"`
					Port string `json:"port"`
				}
				if json.Unmarshal(body, &payload) == nil {
					discoveredAddr := payload.Addr
					discoveredPort := payload.Port
					if payload.Data != nil {
						if payload.Data.Addr != "" {
							discoveredAddr = payload.Data.Addr
						}
						if payload.Data.Port != "" {
							discoveredPort = payload.Data.Port
						}
					}
					if discoveredAddr != "" {
						if h, _, splitErr := net.SplitHostPort(discoveredAddr); splitErr == nil {
							if net.ParseIP(h) == nil {
								serverName = h
							}
							return discoveredAddr, serverName, allowInsecure, nil
						}
					}
					if discoveredPort != "" {
						return net.JoinHostPort(host, discoveredPort), serverName, allowInsecure, nil
					}
				}
			}
		}
	}

	return fallbackAddr, serverName, allowInsecure, nil
}

// resolvePublicURL creates protocol://host:port/t/{code}
func resolvePublicURL(rawURL, code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	baseHTTP := normalizeHTTPBaseURL(rawURL)
	if baseHTTP == "" {
		return ""
	}
	return fmt.Sprintf("%s/t/%s", strings.TrimRight(baseHTTP, "/"), code)
}
