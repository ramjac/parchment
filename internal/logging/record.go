package logging

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Record is one parsed log line from either the text or JSON handler.
type Record struct {
	Time        time.Time
	Level       string
	Message     string
	Operation   string
	DurationMS  int64
	HasDuration bool
	Attrs       map[string]string
	Raw         string
}

// ParseLine parses one slog text or JSON record. It reports false for
// lines that carry no recognizable record.
func ParseLine(line string) (Record, bool) {
	line = strings.TrimRight(line, "\r\n")
	if strings.TrimSpace(line) == "" {
		return Record{}, false
	}
	if strings.HasPrefix(strings.TrimSpace(line), "{") {
		return parseJSONLine(line)
	}
	return parseTextLine(line)
}

func parseJSONLine(line string) (Record, bool) {
	var fields map[string]any
	if err := json.Unmarshal([]byte(line), &fields); err != nil {
		return Record{}, false
	}
	rec := Record{Attrs: map[string]string{}, Raw: line}
	if v, ok := fields["time"].(string); ok {
		if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
			rec.Time = t
		}
	}
	if v, ok := fields["level"].(string); ok {
		rec.Level = strings.ToUpper(v)
	}
	if v, ok := fields["msg"].(string); ok {
		rec.Message = v
	}
	if rec.Message == "" && rec.Level == "" {
		return Record{}, false
	}
	for k, v := range fields {
		switch k {
		case "time", "level", "msg":
			continue
		case "duration_ms":
			if n, ok := numberValue(v); ok {
				rec.DurationMS, rec.HasDuration = n, true
			}
			rec.Attrs[k] = fmt.Sprint(v)
		case "operation":
			if s, ok := v.(string); ok {
				rec.Operation = s
			}
			rec.Attrs[k] = fmt.Sprint(v)
		default:
			rec.Attrs[k] = scalarString(v)
		}
	}
	return rec, true
}

func numberValue(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	default:
		return 0, false
	}
}

func scalarString(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case bool:
		return strconv.FormatBool(s)
	case float64:
		if s == float64(int64(s)) {
			return strconv.FormatInt(int64(s), 10)
		}
		return strconv.FormatFloat(s, 'f', -1, 64)
	case nil:
		return ""
	default:
		return fmt.Sprint(s)
	}
}

func parseTextLine(line string) (Record, bool) {
	rec := Record{Attrs: map[string]string{}, Raw: line}
	for _, pair := range splitTextPairs(line) {
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		if len(v) >= 2 && v[0] == '"' {
			if unq, err := strconv.Unquote(v); err == nil {
				v = unq
			}
		}
		switch k {
		case "time":
			if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
				rec.Time = t
			} else if t, err := time.Parse("2006-01-02T15:04:05.000Z0700", v); err == nil {
				rec.Time = t
			}
		case "level":
			rec.Level = strings.ToUpper(v)
		case "msg":
			rec.Message = v
		case "duration_ms":
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				rec.DurationMS, rec.HasDuration = n, true
			}
			rec.Attrs[k] = v
		case "operation":
			rec.Operation = v
			rec.Attrs[k] = v
		default:
			rec.Attrs[k] = v
		}
	}
	if rec.Message == "" && rec.Level == "" {
		return Record{}, false
	}
	return rec, true
}

// splitTextPairs splits a slog text line on spaces outside quoted values.
func splitTextPairs(line string) []string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case inQuote && r == '\\' && i+1 < len(runes):
			// An escaped character inside a quoted value (e.g. \" or \\
			// in slog output) is literal and must not toggle quoting.
			cur.WriteRune(r)
			cur.WriteRune(runes[i+1])
			i++
		case r == '"':
			inQuote = !inQuote
			cur.WriteRune(r)
		case r == ' ' && !inQuote:
			if cur.Len() > 0 {
				parts = append(parts, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

// Filter selects records by minimum level, operation, and time range.
type Filter struct {
	MinLevel  string
	Operation string
	Since     time.Time
	Until     time.Time
}

func levelRank(level string) (int, bool) {
	switch strings.ToLower(level) {
	case "debug":
		return 0, true
	case "info":
		return 1, true
	case "warn", "warning":
		return 2, true
	case "error":
		return 3, true
	default:
		return 0, false
	}
}

// Matches reports whether rec passes f. An empty MinLevel or Operation
// matches everything; Since and Until are inclusive.
func (f Filter) Matches(rec Record) bool {
	if f.MinLevel != "" {
		want, ok := levelRank(f.MinLevel)
		if !ok {
			return false
		}
		got, ok := levelRank(rec.Level)
		if !ok || got < want {
			return false
		}
	}
	if f.Operation != "" && rec.Operation != f.Operation {
		return false
	}
	if !f.Since.IsZero() && rec.Time.Before(f.Since) {
		return false
	}
	if !f.Until.IsZero() && rec.Time.After(f.Until) {
		return false
	}
	return true
}

// ReadRecords reads and parses every complete line in path, returning the
// number of unparsable lines skipped.
func ReadRecords(path string) ([]Record, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	var records []Record
	skipped := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		if rec, ok := ParseLine(scanner.Text()); ok {
			records = append(records, rec)
		} else if strings.TrimSpace(scanner.Text()) != "" {
			skipped++
		}
	}
	return records, skipped, scanner.Err()
}

// ReadFrom reads complete lines starting at offset and returns the offset
// just past the last complete line. A shrunken file (rotation) restarts
// from zero. A trailing partial line is left for the next call.
func ReadFrom(path string, offset int64) ([]Record, int64, int, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, offset, 0, err
	}
	if offset > info.Size() {
		offset = 0
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, offset, 0, err
	}
	defer f.Close()
	return ReadFromHandle(f, offset)
}

// ReadFromHandle reads complete lines from an already-open file starting
// at offset, returning the offset just past the last complete line.
// Keeping the handle lets --follow drain a file after its path has been
// rotated to a replacement. Only EOF ends polling; other read errors
// are returned to the caller.
func ReadFromHandle(f *os.File, offset int64) ([]Record, int64, int, error) {
	if _, err := f.Seek(offset, 0); err != nil {
		return nil, offset, 0, err
	}
	var records []Record
	skipped := 0
	var next int64 = offset
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 && strings.HasSuffix(line, "\n") {
			next += int64(len(line))
			if rec, ok := ParseLine(strings.TrimRight(line, "\n")); ok {
				records = append(records, rec)
			} else if strings.TrimSpace(line) != "" {
				skipped++
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return records, next, skipped, err
		}
	}
	return records, next, skipped, nil
}

// FormatRecord renders rec as one plain-text line. With color, only the
// level is styled; the rest is never escaped. Attributes are sorted for
// stable output.
func FormatRecord(rec Record, color bool) string {
	level := rec.Level
	if level == "" {
		level = "-"
	}
	if color {
		level = levelColor(level) + level + "\x1b[0m"
	}
	var b strings.Builder
	if !rec.Time.IsZero() {
		b.WriteString(rec.Time.UTC().Format(time.RFC3339Nano))
		b.WriteByte(' ')
	}
	b.WriteString(level)
	b.WriteByte(' ')
	if rec.Operation != "" {
		b.WriteString(rec.Operation)
		b.WriteByte(' ')
	}
	b.WriteString(rec.Message)
	keys := make([]string, 0, len(rec.Attrs))
	for k := range rec.Attrs {
		if k == "operation" || k == "duration_ms" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, " %s=%s", k, rec.Attrs[k])
	}
	if rec.HasDuration {
		fmt.Fprintf(&b, " duration_ms=%d", rec.DurationMS)
	}
	return b.String()
}

func levelColor(level string) string {
	switch strings.ToLower(level) {
	case "debug":
		return "\x1b[36m"
	case "info":
		return "\x1b[32m"
	case "warn", "warning":
		return "\x1b[33m"
	case "error":
		return "\x1b[31m"
	default:
		return ""
	}
}

// FormatJSON renders rec as one canonical JSON object for --format json.
func FormatJSON(rec Record) (string, error) {
	out := map[string]any{}
	if !rec.Time.IsZero() {
		out["time"] = rec.Time.UTC().Format(time.RFC3339Nano)
	}
	if rec.Level != "" {
		out["level"] = rec.Level
	}
	out["msg"] = rec.Message
	for k, v := range rec.Attrs {
		out[k] = v
	}
	if rec.HasDuration {
		out["duration_ms"] = rec.DurationMS
	}
	data, err := json.Marshal(out)
	return string(data), err
}
