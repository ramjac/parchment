package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/logging"
)

// logsPollInterval is how often --follow polls for appended records.
var logsPollInterval = 200 * time.Millisecond

// newLogsCmd renders Parchment's private log file. It deliberately does
// not call openStore, so reading logs never rotates or appends to them.
func newLogsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Show Parchment log records",
		Long: "Prints parsed records from ~/.parchment/parchment.log (and its rotated\n" +
			"parchment.log.1 when present), oldest first. Records are filtered by\n" +
			"--level, --operation, and time range. Output is plain text when stdout\n" +
			"is not a terminal or NO_COLOR is set; --format json prints one JSON\n" +
			"object per record. Use --follow to keep printing new records. Logs\n" +
			"never contain artifact content, clipboard text, or typed input.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runLogs(cmd)
		},
	}
	cmd.Flags().String("level", "", "minimum level: debug, info, warn, or error")
	cmd.Flags().String("operation", "", "only records with this operation, e.g. open, save, history")
	cmd.Flags().String("since", "", "only records at or after this time (RFC 3339 or YYYY-MM-DD)")
	cmd.Flags().String("until", "", "only records at or before this time (RFC 3339 or YYYY-MM-DD)")
	cmd.Flags().String("format", "", "output format: text or json (default: text)")
	cmd.Flags().BoolP("follow", "f", false, "keep printing new records as they arrive")
	return cmd
}

func runLogs(cmd *cobra.Command) error {
	format, _ := cmd.Flags().GetString("format")
	format = strings.ToLower(format)
	if format != "" && format != "text" && format != "json" {
		return fmt.Errorf("invalid --format %q (want text or json)", format)
	}
	level, _ := cmd.Flags().GetString("level")
	if level != "" {
		switch strings.ToLower(level) {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("invalid --level %q (want debug, info, warn, or error)", level)
		}
		level = strings.ToLower(level)
	}
	operation, _ := cmd.Flags().GetString("operation")
	sinceRaw, _ := cmd.Flags().GetString("since")
	untilRaw, _ := cmd.Flags().GetString("until")
	since, err := parseLogTime(sinceRaw, false)
	if err != nil {
		return fmt.Errorf("invalid --since: %w", err)
	}
	until, err := parseLogTime(untilRaw, true)
	if err != nil {
		return fmt.Errorf("invalid --until: %w", err)
	}
	filter := logging.Filter{MinLevel: level, Operation: operation, Since: since, Until: until}
	follow, _ := cmd.Flags().GetBool("follow")
	out := cmd.OutOrStdout()
	// Color only on a terminal without NO_COLOR, and only for text output.
	color := format != "json" && outputColorEnabled(out)

	dir, err := config.Directory()
	if err != nil {
		return err
	}
	active := filepath.Join(dir, logging.LogFileName)
	rotated := active + ".1"
	if _, err := os.Stat(active); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(rotated); errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no log file at %s", active)
		}
	}
	if follow {
		return followLogs(cmd.Context(), out, rotated, active, filter, format, color)
	}
	printed := 0
	for _, path := range []string{rotated, active} {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		records, _, err := logging.ReadRecords(path)
		if err != nil {
			return err
		}
		for _, rec := range records {
			if filter.Matches(rec) {
				if err := writeLogRecord(out, rec, format, color); err != nil {
					return err
				}
				printed++
			}
		}
	}
	_ = printed
	return nil
}

// followLogs prints existing records, then polls the active file for new
// ones until the context is cancelled. It keeps the active file handle
// open, so a rotation that renames the file and creates a replacement
// between polls is handled by draining the old handle before switching
// to the new file, rather than losing records that moved to .1.
func followLogs(ctx context.Context, out io.Writer, rotated, active string, filter logging.Filter, format string, color bool) error {
	print := func(records []logging.Record) error {
		for _, rec := range records {
			if filter.Matches(rec) {
				if err := writeLogRecord(out, rec, format, color); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if _, err := os.Stat(rotated); err == nil {
		records, _, err := logging.ReadRecords(rotated)
		if err != nil {
			return err
		}
		if err := print(records); err != nil {
			return err
		}
	}
	handle, err := os.Open(active)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			handle = nil
		} else {
			return err
		}
	}
	var offset int64
	if handle != nil {
		records, next, _, err := logging.ReadFromHandle(handle, 0)
		if err != nil {
			_ = handle.Close()
			return err
		}
		if err := print(records); err != nil {
			_ = handle.Close()
			return err
		}
		offset = next
	}
	defer func() {
		if handle != nil {
			_ = handle.Close()
		}
	}()
	ticker := time.NewTicker(logsPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			info, statErr := os.Stat(active)
			if statErr != nil {
				if errors.Is(statErr, os.ErrNotExist) {
					continue
				}
				return statErr
			}
			if handle == nil {
				handle, err = os.Open(active)
				if err != nil {
					if errors.Is(err, os.ErrNotExist) {
						continue
					}
					return err
				}
				offset = 0
			} else if handleInfo, err := handle.Stat(); err == nil && !os.SameFile(handleInfo, info) {
				// Rotated: drain the old handle first, then switch.
				records, _, _, err := logging.ReadFromHandle(handle, offset)
				if err != nil {
					return err
				}
				if err := print(records); err != nil {
					return err
				}
				_ = handle.Close()
				handle, err = os.Open(active)
				if err != nil {
					if errors.Is(err, os.ErrNotExist) {
						handle = nil
						continue
					}
					return err
				}
				offset = 0
			}
			records, next, _, err := logging.ReadFromHandle(handle, offset)
			if err != nil {
				return err
			}
			offset = next
			if err := print(records); err != nil {
				return err
			}
		}
	}
}

func writeLogRecord(out io.Writer, rec logging.Record, format string, color bool) error {
	if format == "json" {
		line, err := logging.FormatJSON(rec)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, line)
		return err
	}
	_, err := fmt.Fprintln(out, logging.FormatRecord(rec, color))
	return err
}

func parseLogTime(raw string, isUntil bool) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		if isUntil {
			return t.Add(24*time.Hour - time.Nanosecond).UTC(), nil
		}
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("%q is not RFC 3339 or YYYY-MM-DD", raw)
}
