package websocket

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/coder/websocket"
	"github.com/golang-jwt/jwt/v5"
)

type Handler struct {
	hub       *Hub
	jwtSecret string
	userRepo  user.Repository
}

func NewHandler(hub *Hub, jwtSecret string, userRepo user.Repository) *Handler {
	return &Handler{
		hub:       hub,
		jwtSecret: jwtSecret,
		userRepo:  userRepo,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tokenStr, subprotocol := extractToken(r)
	if tokenStr == "" {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "missing authentication token")
		return
	}

	claims := &middleware.Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(h.jwtSecret), nil
	})

	if err != nil || !token.Valid {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
		return
	}

	u, err := h.userRepo.GetByID(r.Context(), claims.UserID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "user not found")
		return
	}

	if u.Status != "active" {
		response.Error(w, http.StatusForbidden, "account_disabled", "account is disabled")
		return
	}

	opts := &websocket.AcceptOptions{
		OriginPatterns: []string{"*"},
	}
	if subprotocol != "" {
		opts.Subprotocols = []string{subprotocol}
	}

	conn, err := websocket.Accept(w, r, opts)
	if err != nil {
		return
	}
	conn.SetReadLimit(64 * 1024)

	clientCtx, clientCancel := context.WithCancel(context.Background())
	client := NewClient(h.hub, conn, u, clientCancel)
	h.hub.Register(client)

	go client.WritePump(clientCtx)
	client.ReadPump(clientCtx)
}

func extractToken(r *http.Request) (token string, subprotocol string) {
	// 1. Authorization: Bearer <token>
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return strings.TrimSpace(parts[1]), ""
		}
	}

	// 2. Sec-WebSocket-Protocol: access_token.<token>
	for _, part := range strings.Split(r.Header.Get("Sec-WebSocket-Protocol"), ",") {
		proto := strings.TrimSpace(part)
		if strings.HasPrefix(proto, "access_token.") {
			rawToken := strings.TrimSpace(strings.TrimPrefix(proto, "access_token."))
			if rawToken != "" {
				return rawToken, proto
			}
		}
	}

	// 3. Query string fallback: ?token=<jwt>
	if qToken := strings.TrimSpace(r.URL.Query().Get("token")); qToken != "" {
		return qToken, ""
	}

	return "", ""
}
