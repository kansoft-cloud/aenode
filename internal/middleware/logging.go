package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/logger"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type boundedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len() >= b.limit {
		return len(p), nil
	}
	rem := b.limit - b.buf.Len()
	if len(p) > rem {
		b.buf.Write(p[:rem])
		return len(p), nil
	}
	return b.buf.Write(p)
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		isStaticAsset := (r.Method == http.MethodGet || r.Method == http.MethodHead) && strings.HasPrefix(r.URL.Path, "/assets/")

		var reqBodyBytes []byte
		if !isStaticAsset && r.Body != nil && r.ContentLength != 0 {
			limitReader := io.LimitReader(r.Body, 8192)
			data, err := io.ReadAll(limitReader)
			if err == nil && len(data) > 0 {
				reqBodyBytes = data
				r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(data), r.Body))
			}
		}

		ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		var respBuf boundedBuffer
		if !isStaticAsset {
			respBuf.limit = 8192
			ww.Tee(&respBuf)
		}

		next.ServeHTTP(ww, r)

		clientCanceled := errors.Is(r.Context().Err(), context.Canceled)
		status := ww.Status()
		if clientCanceled && (status == 0 || status >= 500) {
			status = 499
		} else if status == 0 {
			status = http.StatusOK
		}

		if isStaticAsset && status < 400 {
			return
		}

		// Skip health check logging when healthy
		if (r.URL.Path == "/health" || r.URL.Path == "/api/v1/health") && r.Method == http.MethodGet && status == http.StatusOK {
			return
		}

		duration := time.Since(start)
		attrs := []any{
			"component", "http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", duration.Milliseconds(),
			"remote", r.RemoteAddr,
		}

		if tunnelID := r.Header.Get("X-Tunnel-ID"); tunnelID != "" {
			attrs = append(attrs, "via", "tunnel", "tunnel_id", tunnelID)
		}

		if status >= 400 && status != 499 {
			respBytes := respBuf.buf.Bytes()
			errReason := extractErrorReason(respBytes, status)
			attrs = append(attrs, "error", errReason)

			if len(reqBodyBytes) > 0 {
				maskedReq := logger.MaskJSON(reqBodyBytes)
				attrs = append(attrs, "req_body", string(maskedReq))
			}
			if len(respBytes) > 0 {
				maskedResp := logger.MaskJSON(respBytes)
				attrs = append(attrs, "resp_body", string(maskedResp))
			}
		}

		switch {
		case status == 499:
			slog.Debug("http request canceled by client", attrs...)
		case status >= 500:
			slog.Error("http request", attrs...)
		case status >= 400:
			slog.Warn("http request", attrs...)
		default:
			slog.Info("http request", attrs...)
		}
	})
}

func extractErrorReason(respBytes []byte, status int) string {
	if len(respBytes) > 0 {
		var env struct {
			Error *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(respBytes, &env); err == nil {
			if env.Error != nil && env.Error.Code != "" {
				if env.Error.Message != "" {
					return fmt.Sprintf("%s: %s", env.Error.Code, env.Error.Message)
				}
				return env.Error.Code
			}
			if env.Message != "" {
				return env.Message
			}
		}
	}
	return http.StatusText(status)
}
