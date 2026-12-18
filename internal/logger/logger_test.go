package logger

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDualHandlerFormatting(t *testing.T) {
	var consoleBuf bytes.Buffer
	var fileBuf bytes.Buffer

	handler := NewDualHandler(&consoleBuf, &fileBuf, slog.LevelDebug)
	log := slog.New(handler)

	ctx := context.Background()

	// 1. INFO log with component
	log.InfoContext(ctx, "hello world", "component", "test_comp", "user_id", 42)

	consoleOut := consoleBuf.String()
	fileOut := fileBuf.String()

	// Check console has ANSI green for INFO and magenta for component
	if !strings.Contains(consoleOut, "\033[32mINFO\033[0m") {
		t.Errorf("console should contain colored INFO label, got: %s", consoleOut)
	}
	if !strings.Contains(consoleOut, "\033[35m[component=test_comp]\033[0m") {
		t.Errorf("console should contain colored component tag, got: %s", consoleOut)
	}

	// Check file output has NO ANSI escape codes
	if strings.Contains(fileOut, "\033[") {
		t.Errorf("file output must not contain ANSI escape codes, got: %s", fileOut)
	}
	if !strings.Contains(fileOut, "INFO hello world component=test_comp user_id=42") {
		t.Errorf("file output formatted incorrectly, got: %s", fileOut)
	}

	// 2. ERROR log with error tag
	consoleBuf.Reset()
	fileBuf.Reset()

	log.ErrorContext(ctx, "failed operation", "component", "worker", "error", "connection refused")

	consoleErrOut := consoleBuf.String()
	fileErrOut := fileBuf.String()

	if !strings.Contains(consoleErrOut, "\033[31mERROR\033[0m") {
		t.Errorf("console should contain colored ERROR label, got: %s", consoleErrOut)
	}
	if !strings.Contains(consoleErrOut, "\033[31m[error=connection refused]\033[0m") {
		t.Errorf("console should contain colored error tag, got: %s", consoleErrOut)
	}
	if strings.Contains(fileErrOut, "\033[") {
		t.Errorf("file error output must not contain ANSI escape codes, got: %s", fileErrOut)
	}

	// 3. WARN log with req_body and resp_body (should be hidden in console, present in file)
	consoleBuf.Reset()
	fileBuf.Reset()

	log.WarnContext(ctx, "http request", "component", "http", "status", 409, "error", "conflict: resource locked", "req_body", `{"name":"test"}`, "resp_body", `{"error":"conflict"}`)

	consoleWarnOut := consoleBuf.String()
	fileWarnOut := fileBuf.String()

	if !strings.Contains(consoleWarnOut, "\033[33mWARN\033[0m") {
		t.Errorf("console should contain colored WARN label, got: %s", consoleWarnOut)
	}
	if !strings.Contains(consoleWarnOut, "\033[31m[error=conflict: resource locked]\033[0m") {
		t.Errorf("console should contain colored error tag, got: %s", consoleWarnOut)
	}
	if strings.Contains(consoleWarnOut, "req_body") || strings.Contains(consoleWarnOut, "resp_body") {
		t.Errorf("console must NOT contain req_body or resp_body, got: %s", consoleWarnOut)
	}
	if !strings.Contains(fileWarnOut, `req_body="{\"name\":\"test\"}"`) {
		t.Errorf("file output must contain quoted req_body, got: %s", fileWarnOut)
	}
	if !strings.Contains(fileWarnOut, `resp_body="{\"error\":\"conflict\"}"`) {
		t.Errorf("file output must contain quoted resp_body, got: %s", fileWarnOut)
	}
}

func TestDualHandlerPlainConsole(t *testing.T) {
	var consoleBuf bytes.Buffer
	handler := NewDualHandler(&consoleBuf, nil, slog.LevelInfo)
	handler.SetColor(false)
	log := slog.New(handler)

	log.Info("plain log", "component", "test", "port", 8080)
	out := consoleBuf.String()
	if strings.Contains(out, "\033[") {
		t.Fatalf("expected no ANSI codes when color disabled, got: %s", out)
	}
	if !strings.Contains(out, "INFO plain log [component=test] port=8080") {
		t.Fatalf("unexpected plain console output: %s", out)
	}
}

func TestDailyRotatingWriter(t *testing.T) {
	tmpDir := t.TempDir()

	w, err := NewDailyRotatingWriter(tmpDir, 7)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer func() {
		if w.currentFile != nil {
			_ = w.currentFile.Close()
		}
	}()

	expectedDay := time.Now().Format("2006-01-02")
	expectedFile := filepath.Join(tmpDir, fmt.Sprintf("node-%s.log", expectedDay))

	if _, err := w.Write([]byte("first log line\n")); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
		t.Fatalf("expected log file %s does not exist", expectedFile)
	}

	// Simulate day change
	w.mu.Lock()
	w.currentDay = "2000-01-01"
	w.mu.Unlock()

	if _, err := w.Write([]byte("second log line after day change\n")); err != nil {
		t.Fatalf("write after day change failed: %v", err)
	}

	if w.currentDay != expectedDay {
		t.Errorf("expected currentDay %s, got %s", expectedDay, w.currentDay)
	}
}

func TestDailyRotatingWriter_CleanOldLogs(t *testing.T) {
	tmpDir := t.TempDir()

	oldLog := filepath.Join(tmpDir, "node-2000-01-01.log")
	if err := os.WriteFile(oldLog, []byte("old log"), 0o644); err != nil {
		t.Fatalf("failed to create old log: %v", err)
	}

	w := &DailyRotatingWriter{
		dir:           tmpDir,
		retentionDays: 7,
	}
	w.cleanOldLogs()

	if _, err := os.Stat(oldLog); !os.IsNotExist(err) {
		t.Errorf("expected old log file %s to be removed", oldLog)
	}
}

