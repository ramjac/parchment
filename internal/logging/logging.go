package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LogFileName is the active log file inside the Parchment state directory.
const LogFileName = "parchment.log"

// MaxLogSize is the rotation threshold: when the active log reaches 5 MiB
// at startup it is renamed to parchment.log.1 and a fresh file is opened.
const MaxLogSize int64 = 5 << 20

// Setup configures file-based slog logging according to the provided level
// and format. It returns a configured *slog.Logger, a closer function to
// cleanly sync and close the log file, and an error if setup fails.
// When levelStr is "off", it returns a logger that discards all log events.
// The log file is plain text or JSON with no terminal escape sequences and
// is created owner-only (0600) inside a 0700 state directory.
func Setup(dir string, levelStr string, format string) (*slog.Logger, func() error, error) {
	level, off, err := parseLevel(levelStr)
	if err != nil {
		return nil, nil, err
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "text" && format != "json" {
		return nil, nil, fmt.Errorf("invalid log format %q (want text, json)", format)
	}
	if off {
		handler := slog.NewTextHandler(io.Discard, nil)
		return slog.New(handler), func() error { return nil }, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}
	logPath := filepath.Join(dir, LogFileName)
	file, err := openOrRotate(logPath)
	if err != nil {
		return nil, nil, err
	}
	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(file, opts)
	} else {
		handler = slog.NewTextHandler(file, opts)
	}
	logger := slog.New(handler)
	closer := func() error {
		_ = file.Sync()
		return file.Close()
	}
	return logger, closer, nil
}

func parseLevel(levelStr string) (slog.Level, bool, error) {
	switch strings.ToLower(strings.TrimSpace(levelStr)) {
	case "off":
		return slog.LevelInfo, true, nil
	case "debug":
		return slog.LevelDebug, false, nil
	case "info":
		return slog.LevelInfo, false, nil
	case "warn", "warning":
		return slog.LevelWarn, false, nil
	case "error":
		return slog.LevelError, false, nil
	default:
		return slog.LevelInfo, false, fmt.Errorf("invalid log level %q (want debug, info, warn, error, off)", levelStr)
	}
}

func openOrRotate(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err == nil {
		if info.Size() >= MaxLogSize {
			rotatedPath := path + ".1"
			_ = os.Remove(rotatedPath)
			_ = os.Rename(path, rotatedPath)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
}

// BaseName returns only the final path element, so logs identify a file
// without recording its directory.
func BaseName(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Base(path)
}

// forbiddenKeys are attribute keys that must never reach a log record:
// they would carry artifact content, typed input, or clipboard text.
var forbiddenKeys = map[string]bool{
	"body": true, "content": true, "text": true, "raw": true, "data": true,
	"clipboard": true, "input": true, "password": true, "secret": true,
	"token": true, "value": true, "cell": true, "formula": true,
}

// Event records one structured operation. A non-nil err is always logged at
// Error level; otherwise the caller-chosen level is used. The record carries
// the operation, a duration in milliseconds, and sanitized attributes.
// Forbidden attributes are dropped, escape sequences are stripped from
// string values, file/path attributes are reduced to base names, and errors
// are recorded only as coarse classifications, so callers cannot leak
// artifact content, typed input, or full paths through this helper.
func Event(logger *slog.Logger, level slog.Level, operation, message string, start time.Time, err error, attrs ...any) {
	if logger == nil {
		logger = slog.Default()
	}
	if err != nil && level < slog.LevelError {
		level = slog.LevelError
	}
	clean := make([]any, 0, len(attrs)+4)
	clean = append(clean, "operation", operation)
	if !start.IsZero() {
		clean = append(clean, "duration_ms", time.Since(start).Milliseconds())
	}
	for i := 0; i+1 < len(attrs); i += 2 {
		key, ok := attrs[i].(string)
		if !ok || forbiddenKeys[strings.ToLower(key)] {
			continue
		}
		if s, ok := attrs[i+1].(string); ok {
			s = stripEscapes(s)
			if strings.EqualFold(key, "file") || strings.EqualFold(key, "path") {
				s = BaseName(s)
			}
			attrs[i+1] = s
		}
		clean = append(clean, attrs[i], attrs[i+1])
	}
	if err != nil {
		clean = append(clean, "error", classifyError(err))
	}
	logger.Log(context.Background(), level, message, clean...)
}

// classifyError maps an error to a coarse, allowlisted code. The error
// text itself is never logged: it can quote typed input, cell values,
// or full filesystem paths.
func classifyError(err error) string {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "changed since"):
		return "external_edit_conflict"
	case strings.Contains(msg, "write lock"):
		return "write_lock_held"
	case strings.Contains(msg, "already exists"):
		return "already_exists"
	case strings.Contains(msg, "not found"), strings.Contains(msg, "no such file"):
		return "not_found"
	case strings.Contains(msg, "larger than"):
		return "too_large"
	case strings.Contains(msg, "not a parchment artifact"), strings.Contains(msg, "not a "), strings.Contains(msg, "is a ") && strings.Contains(msg, "not a"):
		return "kind_mismatch"
	case strings.Contains(msg, "invalid"):
		return "invalid_argument"
	default:
		return "error"
	}
}

func stripEscapes(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == '\x1b' {
			return -1
		}
		return r
	}, s)
}
