package filerepo

import (
	"log/slog"
	"path/filepath"
	"time"

	"github.com/ramjac/parchment/internal/logging"
)

// logRepo records one repository operation through the process logger.
// Only the file base name, kind, and duration are logged: never content,
// typed input, or clipboard text. Failures are always Error level.
func logRepo(level slog.Level, operation, path string, start time.Time, err error, attrs ...any) {
	if path != "" {
		attrs = append([]any{"file", filepath.Base(path)}, attrs...)
	}
	message := operation + " completed"
	if err != nil {
		message = operation + " failed"
	}
	logging.Event(slog.Default(), level, operation, message, start, err, attrs...)
}
