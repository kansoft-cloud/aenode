package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/go-chi/chi/v5"
)

const maxAuditInspectBytes = 64 * 1024

type auditResponseRecorder struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (rec *auditResponseRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *auditResponseRecorder) Write(p []byte) (int, error) {
	if rec.body.Len() < maxAuditInspectBytes {
		remain := maxAuditInspectBytes - rec.body.Len()
		if len(p) > remain {
			rec.body.Write(p[:remain])
		} else {
			rec.body.Write(p)
		}
	}
	return rec.ResponseWriter.Write(p)
}

func Audit(auditSvc *auditlog.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if auditSvc == nil {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !shouldAuditMethod(r) || shouldSkipAuditPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			var reqBody []byte
			if r.Body != nil && strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
				reqBody, _ = io.ReadAll(io.LimitReader(r.Body, maxAuditInspectBytes))
				_ = r.Body.Close()
				r.Body = io.NopCloser(bytes.NewReader(reqBody))
			}

			rec := &auditResponseRecorder{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(rec, r)

			pattern := ""
			if rctx := chi.RouteContext(r.Context()); rctx != nil {
				pattern = rctx.RoutePattern()
			}
			if pattern == "" {
				pattern = r.URL.Path
			}
			if shouldSkipAuditPattern(pattern) {
				return
			}

			resourceType, action := resolveAuditTarget(pattern, r.Method)
			if resourceType == "" {
				return
			}

			resourceID := chi.URLParam(r, "id")
			reqName := extractJSONField(reqBody, "name", "code", "cloud_url", "board_profile")
			respID, respName, errCode, errMsg := extractAuditResponseInfo(rec.body.Bytes())

			if resourceID == "" {
				resourceID = respID
			}
			resourceName := respName
			if resourceName == "" {
				resourceName = reqName
			}

			status := "success"
			var errorCode, reason *string
			if rec.statusCode >= 400 {
				status = "failure"
				if errCode != "" {
					errorCode = &errCode
				}
				if errMsg != "" {
					reason = &errMsg
				}
			}

			var resIDPtr *string
			if resourceID != "" {
				resIDPtr = &resourceID
			}
			var resNamePtr *string
			if resourceName != "" {
				resNamePtr = &resourceName
			}

			_ = auditSvc.RecordFromRequest(r, auditlog.RecordParams{
				Action:       action,
				ResourceType: resourceType,
				ResourceID:   resIDPtr,
				ResourceName: resNamePtr,
				Status:       status,
				ErrorCode:    errorCode,
				Reason:       reason,
			})
		})
	}
}

func shouldAuditMethod(r *http.Request) bool {
	if isMutatingMethod(r.Method) {
		return true
	}
	return r.Method == http.MethodGet && r.URL.Path == "/api/v1/system/backup/export"
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func shouldSkipAuditPath(path string) bool {
	return strings.HasPrefix(path, "/api/v1/auth") ||
		strings.HasPrefix(path, "/api/v1/users") ||
		strings.HasPrefix(path, "/api/v1/public")
}

func shouldSkipAuditPattern(pattern string) bool {
	skipSuffixes := []string{
		"/write",
		"/simulate",
		"/trigger",
		"/pause",
		"/resume",
		"/stop",
		"/skip-step",
		"/runtime-config/sync",
		"/runtime-config/apply-result",
		"/backup/cloud/push",
	}
	for _, s := range skipSuffixes {
		if strings.HasSuffix(pattern, s) {
			return true
		}
	}
	return false
}

func resolveAuditTarget(pattern, method string) (resourceType, action string) {
	switch {
	case strings.HasPrefix(pattern, "/api/v1/roles"):
		resourceType = "role"
	case strings.HasPrefix(pattern, "/api/v1/zones"), strings.HasPrefix(pattern, "/api/v1/zone-types"):
		resourceType = "zone"
	case strings.HasPrefix(pattern, "/api/v1/controllers/") && strings.Contains(pattern, "/io-points"):
		resourceType = "io_point"
	case strings.HasPrefix(pattern, "/api/v1/controllers"), strings.HasPrefix(pattern, "/api/v1/controller-types"):
		resourceType = "controller"
	case strings.HasPrefix(pattern, "/api/v1/io-points"):
		resourceType = "io_point"
	case strings.HasPrefix(pattern, "/api/v1/devices"), strings.HasPrefix(pattern, "/api/v1/device-types"):
		resourceType = "device"
	case strings.HasPrefix(pattern, "/api/v1/automations"):
		resourceType = "automation"
	case strings.HasPrefix(pattern, "/api/v1/automation/scenes"):
		resourceType = "scene"
	case strings.HasPrefix(pattern, "/api/v1/automation/logs"):
		resourceType = "automation_log"
	case strings.HasPrefix(pattern, "/api/v1/system/"):
		resourceType = "system"
	default:
		return "", ""
	}

	switch {
	case strings.HasSuffix(pattern, "/order"):
		action = "reorder"
	case strings.HasSuffix(pattern, "/approve"):
		action = "approve"
	case strings.HasSuffix(pattern, "/reject"):
		action = "reject"
	case strings.HasSuffix(pattern, "/disconnect"):
		action = "disconnect"
	case strings.HasSuffix(pattern, "/firmware"):
		action = "upload_firmware"
	case strings.HasSuffix(pattern, "/config/apply"):
		action = "apply_config"
	case strings.HasSuffix(pattern, "/config"):
		action = "save_config"
	case strings.HasSuffix(pattern, "/attach-io-points"):
		action = "attach_io_points"
	case strings.Contains(pattern, "/io-points/{point_id}") && method == http.MethodDelete:
		action = "detach_io_point"
	case strings.HasSuffix(pattern, "/toggle"):
		action = "toggle"
	case strings.HasSuffix(pattern, "/cloud-config"):
		if method == http.MethodDelete {
			action = "unlink_cloud"
		} else {
			action = "save_cloud"
		}
	case strings.HasSuffix(pattern, "/backup/cloud/settings"):
		action = "update_backup_settings"
	case strings.HasSuffix(pattern, "/backup/export"):
		action = "export"
	case strings.HasSuffix(pattern, "/backup/import"):
		action = "import"
	default:
		switch method {
		case http.MethodPost:
			action = "create"
		case http.MethodPut, http.MethodPatch:
			action = "update"
		case http.MethodDelete:
			action = "delete"
		}
	}

	return resourceType, action
}

func extractJSONField(raw []byte, keys ...string) string {
	if len(raw) == 0 {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func extractAuditResponseInfo(raw []byte) (id, name, errCode, errMsg string) {
	if len(raw) == 0 {
		return "", "", "", ""
	}
	var envelope struct {
		Data  map[string]any `json:"data"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", "", "", ""
	}
	if envelope.Data != nil {
		if v, ok := envelope.Data["id"].(string); ok {
			id = strings.TrimSpace(v)
		}
		for _, k := range []string{"name", "code", "cloud_url"} {
			if v, ok := envelope.Data[k].(string); ok && strings.TrimSpace(v) != "" {
				name = strings.TrimSpace(v)
				break
			}
		}
	}
	if envelope.Error != nil {
		errCode = strings.TrimSpace(envelope.Error.Code)
		errMsg = strings.TrimSpace(envelope.Error.Message)
	}
	return id, name, errCode, errMsg
}
