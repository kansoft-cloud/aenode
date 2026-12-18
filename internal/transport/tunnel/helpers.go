package tunnel

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// buildDialURL ensures the URL is always a valid WebSocket endpoint ws(s)://.../api/v1/tunnel/connect with token query
func buildDialURL(rawURL, token string) string {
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

	var dialURL string
	if strings.HasPrefix(s, "http://") {
		dialURL = "ws://" + strings.TrimPrefix(s, "http://")
	} else if strings.HasPrefix(s, "https://") {
		dialURL = "wss://" + strings.TrimPrefix(s, "https://")
	} else if strings.HasPrefix(s, "ws://") || strings.HasPrefix(s, "wss://") {
		dialURL = s
	} else {
		hostOnly := s
		if idx := strings.Index(hostOnly, "/"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if idx := strings.Index(hostOnly, ":"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
			dialURL = "ws://" + s
		} else {
			dialURL = "wss://" + s
		}
	}

	dialURL = strings.TrimRight(dialURL, "/") + "/api/v1/tunnel/connect"

	token = strings.TrimSpace(token)
	if token != "" && !strings.Contains(dialURL, "node_token=") {
		sep := "?"
		if strings.Contains(dialURL, "?") {
			sep = "&"
		}
		dialURL = fmt.Sprintf("%s%snode_token=%s", dialURL, sep, url.QueryEscape(token))
	}
	return dialURL
}

// resolvePublicURL creates protocol://host:port/t/{code}
func resolvePublicURL(rawURL, code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	s := strings.TrimSpace(rawURL)
	for strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	if before, ok := strings.CutSuffix(s, "/api/v1/tunnel/connect"); ok {
		s = before
	}
	if strings.HasPrefix(s, "ws://") {
		s = "http://" + strings.TrimPrefix(s, "ws://")
	} else if strings.HasPrefix(s, "wss://") {
		s = "https://" + strings.TrimPrefix(s, "wss://")
	}

	var baseHTTP string
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		baseHTTP = s
	} else {
		hostOnly := s
		if idx := strings.Index(hostOnly, "/"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if idx := strings.Index(hostOnly, ":"); idx != -1 {
			hostOnly = hostOnly[:idx]
		}
		if net.ParseIP(hostOnly) != nil || strings.EqualFold(hostOnly, "localhost") {
			baseHTTP = "http://" + s
		} else {
			baseHTTP = "https://" + s
		}
	}
	return fmt.Sprintf("%s/t/%s", strings.TrimRight(baseHTTP, "/"), code)
}
