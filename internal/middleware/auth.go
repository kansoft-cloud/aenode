package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/apikey"
	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserContextKey   contextKey = "auth_user"
	APIKeyContextKey contextKey = "auth_api_key"
	CloudContextKey  contextKey = "auth_cloud"
)

type CloudTokenVerifier func(tokenHash string) bool

type Claims struct {
	UserID   string `json:"sub"`
	Username string `json:"username"`
	RoleID   string `json:"role_id"`
	jwt.RegisteredClaims
}

func Authenticate(jwtSecret string, userRepo user.Repository, apiKeyRepo apikey.Repository, cloudVerifier CloudTokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 0. Check X-Cloud-Node-Token-Hash header (Cloud Server internal requests over Yamux stream)
			if cloudHash := strings.TrimSpace(r.Header.Get("X-Cloud-Node-Token-Hash")); cloudHash != "" && cloudVerifier != nil {
				if cloudVerifier(cloudHash) {
					ctx := context.WithValue(r.Context(), CloudContextKey, true)
					ctx = auditlog.WithActor(ctx, "cloud", "cloud_server", "Cloud Server", "cloud_tunnel")
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				response.Error(w, http.StatusUnauthorized, "invalid_cloud_token_hash", "invalid cloud node token hash")
				return
			}

			tokenStr := ""

			// 1. Check X-API-Key header first
			if xKey := strings.TrimSpace(r.Header.Get("X-API-Key")); xKey != "" {
				tokenStr = xKey
			} else if authHeader := r.Header.Get("Authorization"); authHeader != "" {
				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
					tokenStr = strings.TrimSpace(parts[1])
				}
			}

			if tokenStr == "" {
				response.Error(w, http.StatusUnauthorized, "missing_auth_header", "missing authorization header")
				return
			}

			// 2. Check if token is an API key (starts with "ak_")
			if strings.HasPrefix(tokenStr, "ak_") {
				if apiKeyRepo == nil {
					response.Error(w, http.StatusUnauthorized, "api_key_not_supported", "api key authentication not supported")
					return
				}
				hash := apikey.HashKey(tokenStr)
				key, err := apiKeyRepo.GetByHash(r.Context(), hash)
				if err != nil || !key.IsActive() {
					response.Error(w, http.StatusUnauthorized, "invalid_api_key", "invalid or revoked api key")
					return
				}
				_ = apiKeyRepo.UpdateLastUsed(r.Context(), key.ID)

				ctx := context.WithValue(r.Context(), APIKeyContextKey, key)
				ctx = auditlog.WithActor(ctx, "api_key", key.ID, key.Name, key.KeyPrefix)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// 3. User JWT Authentication
			claims := &Claims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				response.Error(w, http.StatusUnauthorized, "invalid_token", "invalid or expired token")
				return
			}

			u, err := userRepo.GetByID(r.Context(), claims.UserID)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "user_not_found", "user not found")
				return
			}

			if u.Status != "active" {
				response.Error(w, http.StatusForbidden, "account_disabled", "account is disabled")
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, u)
			userName := u.Username
			if u.DisplayName != "" {
				userName = u.DisplayName
			}
			ctx = auditlog.WithActor(ctx, "user", u.ID, userName, u.Username)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserFromContext(ctx context.Context) *user.User {
	val := ctx.Value(UserContextKey)
	if u, ok := val.(*user.User); ok {
		return u
	}
	return nil
}

func GetAPIKeyFromContext(ctx context.Context) *apikey.APIKey {
	val := ctx.Value(APIKeyContextKey)
	if k, ok := val.(*apikey.APIKey); ok {
		return k
	}
	return nil
}

type PermissionReq struct {
	Resource string
	Action   string
}

func Perm(resource, action string) PermissionReq {
	return PermissionReq{Resource: resource, Action: action}
}

func RequirePermission(resource, action string) func(http.Handler) http.Handler {
	return RequireAnyPermission(Perm(resource, action))
}

func RequireAnyPermission(permsList ...PermissionReq) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var perms map[string]string
			// Case 0: Authenticated via Cloud Server tunnel stream
			if isCloud := r.Context().Value(CloudContextKey); isCloud != nil {
				perms = map[string]string{"*": "manage"}
			} else if u := GetUserFromContext(r.Context()); u != nil {
				// Case 1: Authenticated via User
				if u.Role == nil {
					response.Error(w, http.StatusForbidden, "role_not_found", "access denied: role not found")
					return
				}
				perms = u.Role.Permissions
			} else if ak := GetAPIKeyFromContext(r.Context()); ak != nil {
				// Case 2: Authenticated via API Key
				perms = ak.Permissions
			} else {
				response.Error(w, http.StatusForbidden, "unauthorized", "access denied: unauthorized")
				return
			}

			for _, p := range permsList {
				if checkPermissions(perms, p.Resource, p.Action) {
					next.ServeHTTP(w, r)
					return
				}
			}
			response.Error(w, http.StatusForbidden, "insufficient_permission", "access denied: insufficient permission")
		})
	}
}

func checkPermissions(perms map[string]string, resource, action string) bool {
	if perms == nil {
		return false
	}
	// Wildcard
	if perms["*"] == "*" || perms["*"] == "manage" {
		return true
	}
	val, exists := perms[resource]
	if !exists || val == "none" {
		return false
	}
	if val == "*" || val == "manage" {
		return true
	}
	if action == "operate" && val == "operate" {
		return true
	}
	if action == "read" && (val == "read" || val == "operate") {
		return true
	}
	return false
}
