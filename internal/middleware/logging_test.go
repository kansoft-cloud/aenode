package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kansoft-cloud/aenode/internal/logger"
)

func TestRequestLoggerMiddleware_LevelsAndErrorExtraction(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		reqBody       string
		handlerStatus int
		handlerBody   string
		expectSkip    bool
		expectLevel   string
		expectError   string
		expectReqMask bool
	}{
		{
			name:          "health check 200 is skipped",
			method:        http.MethodGet,
			path:          "/health",
			handlerStatus: http.StatusOK,
			handlerBody:   `{"status":"ok"}`,
			expectSkip:    true,
		},
		{
			name:          "api health check 200 is skipped",
			method:        http.MethodGet,
			path:          "/api/v1/health",
			handlerStatus: http.StatusOK,
			handlerBody:   `{"status":"ok"}`,
			expectSkip:    true,
		},
		{
			name:          "static asset 200 is skipped",
			method:        http.MethodGet,
			path:          "/assets/app.js",
			handlerStatus: http.StatusOK,
			handlerBody:   `console.log('ok')`,
			expectSkip:    true,
		},
		{
			name:          "static asset 404 is logged as WARN",
			method:        http.MethodGet,
			path:          "/assets/missing.js",
			handlerStatus: http.StatusNotFound,
			handlerBody:   `not found`,
			expectLevel:   "WARN",
		},
		{
			name:          "normal 200 is logged as INFO",
			method:        http.MethodGet,
			path:          "/api/v1/users",
			handlerStatus: http.StatusOK,
			handlerBody:   `{"success":true}`,
			expectLevel:   "INFO",
		},
		{
			name:          "409 conflict is logged as WARN with error reason and bodies",
			method:        http.MethodPost,
			path:          "/api/v1/controllers/c1/config/apply",
			reqBody:       `{"password":"secret_pass","name":"test"}`,
			handlerStatus: http.StatusConflict,
			handlerBody:   `{"success":false,"error":{"code":"controller_offline","message":"controller is offline"}}`,
			expectLevel:   "WARN",
			expectError:   "controller_offline: controller is offline",
			expectReqMask: true,
		},
		{
			name:          "500 internal server error is logged as ERROR",
			method:        http.MethodPost,
			path:          "/api/v1/items",
			handlerStatus: http.StatusInternalServerError,
			handlerBody:   `{"success":false,"error":{"code":"db_error","message":"database failed"}}`,
			expectLevel:   "ERROR",
			expectError:   "db_error: database failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var consoleBuf, fileBuf bytes.Buffer
			handler := logger.NewDualHandler(&consoleBuf, &fileBuf, slog.LevelDebug)
			testLog := slog.New(handler)
			slog.SetDefault(testLog)

			var reqBodyReader *bytes.Reader
			if tt.reqBody != "" {
				reqBodyReader = bytes.NewReader([]byte(tt.reqBody))
			} else {
				reqBodyReader = bytes.NewReader(nil)
			}
			req := httptest.NewRequest(tt.method, tt.path, reqBodyReader)
			if tt.reqBody != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rr := httptest.NewRecorder()

			testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.handlerStatus)
				_, _ = w.Write([]byte(tt.handlerBody))
			})

			wrapped := RequestLogger(testHandler)
			wrapped.ServeHTTP(rr, req)

			fileOut := fileBuf.String()
			consoleOut := consoleBuf.String()

			if tt.expectSkip {
				if fileOut != "" || consoleOut != "" {
					t.Fatalf("expected request to be skipped from log, but got: %s", fileOut)
				}
				return
			}

			if !strings.Contains(fileOut, tt.expectLevel) {
				t.Errorf("expected level %s in file log, got: %s", tt.expectLevel, fileOut)
			}

			if tt.expectError != "" {
				if !strings.Contains(consoleOut, "[error="+tt.expectError+"]") {
					t.Errorf("expected console [error=%s], got: %s", tt.expectError, consoleOut)
				}
				if !strings.Contains(fileOut, tt.expectError) {
					t.Errorf("expected file log to contain %s, got: %s", tt.expectError, fileOut)
				}
				// Console must NOT show req_body or resp_body
				if strings.Contains(consoleOut, "req_body") || strings.Contains(consoleOut, "resp_body") {
					t.Errorf("console should not contain req_body or resp_body, got: %s", consoleOut)
				}
			}

			if tt.expectReqMask {
				if strings.Contains(fileOut, "secret_pass") {
					t.Errorf("expected password to be masked, got: %s", fileOut)
				}
				if !strings.Contains(fileOut, `\"password\":\"***\"`) && !strings.Contains(fileOut, `"password":"***"`) {
					t.Errorf("expected masked password field, got: %s", fileOut)
				}
			}
		})
	}
}

func TestRequestLoggerMiddleware_ClientCanceled(t *testing.T) {
	t.Run("client canceled logs DEBUG with status 499", func(t *testing.T) {
		var consoleBuf, fileBuf bytes.Buffer
		handler := logger.NewDualHandler(&consoleBuf, &fileBuf, slog.LevelDebug)
		slog.SetDefault(slog.New(handler))

		ctx, cancel := context.WithCancel(context.Background())
		req := httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil).WithContext(ctx)
		rr := httptest.NewRecorder()

		testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cancel()
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":"overview_query_failed","message":"context canceled"}}`))
		})

		RequestLogger(testHandler).ServeHTTP(rr, req)

		fileOut := fileBuf.String()
		if !strings.Contains(fileOut, "DEBUG") {
			t.Errorf("expected DEBUG level in file log, got: %s", fileOut)
		}
		if !strings.Contains(fileOut, "status=499") {
			t.Errorf("expected status=499 in file log, got: %s", fileOut)
		}
		if strings.Contains(fileOut, "ERROR") || strings.Contains(fileOut, "WARN") {
			t.Errorf("did not expect ERROR or WARN level, got: %s", fileOut)
		}
	})

	t.Run("deadline exceeded still logs ERROR with status 500", func(t *testing.T) {
		var consoleBuf, fileBuf bytes.Buffer
		handler := logger.NewDualHandler(&consoleBuf, &fileBuf, slog.LevelDebug)
		slog.SetDefault(slog.New(handler))

		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil).WithContext(ctx)
		rr := httptest.NewRecorder()

		testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":"overview_query_failed","message":"context deadline exceeded"}}`))
		})

		RequestLogger(testHandler).ServeHTTP(rr, req)

		fileOut := fileBuf.String()
		if !strings.Contains(fileOut, "ERROR") {
			t.Errorf("expected ERROR level in file log, got: %s", fileOut)
		}
		if !strings.Contains(fileOut, "status=500") {
			t.Errorf("expected status=500 in file log, got: %s", fileOut)
		}
	})
}
