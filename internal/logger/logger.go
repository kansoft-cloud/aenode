package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type DailyRotatingWriter struct {
	mu            sync.Mutex
	dir           string
	retentionDays int
	currentDay    string
	currentFile   *os.File
}

func NewDailyRotatingWriter(dir string, retentionDays int) (*DailyRotatingWriter, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create log directory %s: %w", dir, err)
	}

	w := &DailyRotatingWriter{
		dir:           dir,
		retentionDays: retentionDays,
	}

	if err := w.rotateIfNeeded(); err != nil {
		return nil, err
	}

	return w, nil
}

func (w *DailyRotatingWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.rotateIfNeeded(); err != nil {
		return 0, err
	}

	return w.currentFile.Write(p)
}

func (w *DailyRotatingWriter) rotateIfNeeded() error {
	today := time.Now().Format("2006-01-02")
	if w.currentFile != nil && w.currentDay == today {
		return nil
	}

	if w.currentFile != nil {
		_ = w.currentFile.Close()
	}

	filePath := filepath.Join(w.dir, fmt.Sprintf("node-%s.log", today))
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open log file %s: %w", filePath, err)
	}

	w.currentFile = f
	w.currentDay = today

	go w.cleanOldLogs()
	return nil
}

func (w *DailyRotatingWriter) cleanOldLogs() {
	if w.retentionDays <= 0 {
		return
	}

	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}

	cutoff := time.Now().AddDate(0, 0, -w.retentionDays)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		var year, month, day int
		if n, _ := fmt.Sscanf(name, "node-%4d-%2d-%2d.log", &year, &month, &day); n == 3 {
			fileDate := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
			if fileDate.Before(cutoff) {
				_ = os.Remove(filepath.Join(w.dir, name))
			}
		}
	}
}

// DualHandler formats logs with ANSI colors for console and plain text for daily files.
type DualHandler struct {
	consoleWriter io.Writer
	fileWriter    io.Writer
	mu            sync.Mutex
	attrs         []slog.Attr
	level         slog.Level
	useColor      bool
}

func NewDualHandler(console, file io.Writer, minLevel slog.Level) *DualHandler {
	return &DualHandler{
		consoleWriter: console,
		fileWriter:    file,
		level:         minLevel,
		useColor:      true,
	}
}

func (h *DualHandler) SetColor(enabled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.useColor = enabled
}

func (h *DualHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *DualHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cloned := make([]slog.Attr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(cloned, h.attrs)
	cloned = append(cloned, attrs...)

	return &DualHandler{
		consoleWriter: h.consoleWriter,
		fileWriter:    h.fileWriter,
		attrs:         cloned,
		level:         h.level,
		useColor:      h.useColor,
	}
}

func (h *DualHandler) WithGroup(_ string) slog.Handler {
	// Simple group handling: return unchanged handler for lean implementation
	return h
}

func (h *DualHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	var component, errVal string
	otherFields := make([]string, 0, r.NumAttrs()+len(h.attrs))

	collectAttr := func(a slog.Attr) {
		k := a.Key
		v := a.Value.String()
		switch k {
		case "component":
			component = v
		case "error":
			errVal = v
			otherFields = append(otherFields, fmt.Sprintf("%s=%s", k, quoteIfNeeded(v)))
		default:
			otherFields = append(otherFields, fmt.Sprintf("%s=%s", k, quoteIfNeeded(v)))
		}
	}

	for _, a := range h.attrs {
		collectAttr(a)
	}
	r.Attrs(func(a slog.Attr) bool {
		collectAttr(a)
		return true
	})

	levelStr := r.Level.String()
	t := r.Time
	if t.IsZero() {
		t = time.Now()
	}

	// 1. Console line (with ANSI colors when supported, plain text otherwise)
	if h.consoleWriter != nil {
		var cSb strings.Builder
		if h.useColor {
			var colorCode string
			switch {
			case r.Level >= slog.LevelError:
				colorCode = "\033[31m" // Red
			case r.Level >= slog.LevelWarn:
				colorCode = "\033[33m" // Yellow
			case r.Level >= slog.LevelInfo:
				colorCode = "\033[32m" // Green
			default:
				colorCode = "\033[36m" // Cyan (Debug)
			}

			cSb.WriteString("\033[90m")
			cSb.WriteString(t.Format("2006/01/02 15:04:05"))
			cSb.WriteString("\033[0m ")
			cSb.WriteString(colorCode)
			cSb.WriteString(levelStr)
			cSb.WriteString("\033[0m ")
			cSb.WriteString(r.Message)

			if component != "" {
				cSb.WriteString(" \033[35m[component=")
				cSb.WriteString(component)
				cSb.WriteString("]\033[0m")
			}

			if r.Level >= slog.LevelWarn && errVal != "" {
				cSb.WriteString(" \033[31m[error=")
				cSb.WriteString(errVal)
				cSb.WriteString("]\033[0m")
			}

			for _, f := range otherFields {
				if strings.HasPrefix(f, "error=") && r.Level >= slog.LevelWarn {
					continue
				}
				if strings.HasPrefix(f, "req_body=") || strings.HasPrefix(f, "resp_body=") {
					continue
				}
				cSb.WriteString(" \033[90m")
				parts := strings.SplitN(f, "=", 2)
				if len(parts) == 2 {
					cSb.WriteString(parts[0])
					cSb.WriteString("=\033[0m")
					cSb.WriteString(parts[1])
				} else {
					cSb.WriteString(f)
					cSb.WriteString("\033[0m")
				}
			}
		} else {
			cSb.WriteString(t.Format("2006/01/02 15:04:05"))
			cSb.WriteString(" ")
			cSb.WriteString(levelStr)
			cSb.WriteString(" ")
			cSb.WriteString(r.Message)

			if component != "" {
				cSb.WriteString(" [component=")
				cSb.WriteString(component)
				cSb.WriteString("]")
			}

			if r.Level >= slog.LevelWarn && errVal != "" {
				cSb.WriteString(" [error=")
				cSb.WriteString(errVal)
				cSb.WriteString("]")
			}

			for _, f := range otherFields {
				if strings.HasPrefix(f, "error=") && r.Level >= slog.LevelWarn {
					continue
				}
				if strings.HasPrefix(f, "req_body=") || strings.HasPrefix(f, "resp_body=") {
					continue
				}
				cSb.WriteString(" ")
				cSb.WriteString(f)
			}
		}
		cSb.WriteString("\n")
		_, _ = h.consoleWriter.Write([]byte(cSb.String()))
	}

	// 2. File line in clean plain text (no ANSI codes)
	if h.fileWriter != nil {
		var fSb strings.Builder
		fSb.WriteString(t.Format("2006-01-02 15:04:05.000"))
		fSb.WriteString(" ")
		fSb.WriteString(levelStr)
		fSb.WriteString(" ")
		fSb.WriteString(r.Message)

		if component != "" {
			fSb.WriteString(" component=")
			fSb.WriteString(component)
		}
		for _, f := range otherFields {
			fSb.WriteString(" ")
			fSb.WriteString(f)
		}
		fSb.WriteString("\n")
		_, _ = h.fileWriter.Write([]byte(fSb.String()))
	}

	return nil
}

func Setup(dir string, retentionDays int) (*slog.Logger, func(), error) {
	fileWriter, err := NewDailyRotatingWriter(dir, retentionDays)
	if err != nil {
		return nil, nil, err
	}

	handler := NewDualHandler(os.Stdout, fileWriter, slog.LevelInfo)
	handler.SetColor(enableConsoleANSI())
	log := slog.New(handler)
	slog.SetDefault(log)

	cleanup := func() {
		fileWriter.mu.Lock()
		defer fileWriter.mu.Unlock()
		if fileWriter.currentFile != nil {
			_ = fileWriter.currentFile.Close()
		}
	}

	return log, cleanup, nil
}

func quoteIfNeeded(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t\r\n\"=") {
		return strconv.Quote(s)
	}
	return s
}

