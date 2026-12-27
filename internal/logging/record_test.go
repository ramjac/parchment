package logging

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseTextAndJSONRecords(t *testing.T) {
	text := `time=2026-01-02T03:04:05.123Z level=INFO msg="save completed" operation=save duration_ms=7 file=ideas.md`
	rec, ok := ParseLine(text)
	if !ok || rec.Level != "INFO" || rec.Operation != "save" || rec.Message != "save completed" ||
		rec.DurationMS != 7 || !rec.HasDuration || rec.Attrs["file"] != "ideas.md" ||
		rec.Time.Year() != 2026 {
		t.Fatalf("text parse = %+v ok=%v", rec, ok)
	}
	jsonLine := `{"time":"2026-01-02T03:04:05Z","level":"ERROR","msg":"save failed","operation":"save","duration_ms":3,"error":"boom"}`
	rec, ok = ParseLine(jsonLine)
	if !ok || rec.Level != "ERROR" || rec.Operation != "save" || rec.DurationMS != 3 || rec.Attrs["error"] != "boom" {
		t.Fatalf("json parse = %+v ok=%v", rec, ok)
	}
	if _, ok := ParseLine("not a record"); ok {
		t.Fatal("garbage line parsed")
	}
}

func TestFilterMatches(t *testing.T) {
	rec := Record{Time: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Level: "WARN", Operation: "save"}
	if !(Filter{MinLevel: "warn", Operation: "save"}.Matches(rec)) {
		t.Fatal("expected match")
	}
	for _, f := range []Filter{
		{MinLevel: "error"}, {Operation: "open"},
		{Since: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)},
		{Until: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	} {
		if f.Matches(rec) {
			t.Fatalf("filter %+v matched", f)
		}
	}
}

func TestFormatRecordPlainHasNoEscapes(t *testing.T) {
	rec := Record{Time: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Level: "INFO",
		Message: "save completed", Operation: "save", DurationMS: 7, HasDuration: true,
		Attrs: map[string]string{"file": "ideas.md"}}
	got := FormatRecord(rec, false)
	if strings.ContainsRune(got, '\x1b') || !strings.Contains(got, "duration_ms=7") ||
		!strings.Contains(got, "file=ideas.md") || strings.Count(got, "duration_ms") != 1 {
		t.Fatalf("plain format = %q", got)
	}
	if colored := FormatRecord(rec, true); !strings.ContainsRune(colored, '\x1b') {
		t.Fatal("colored format should contain ANSI")
	}
}

func TestEventDropsForbiddenAttrsAndEscapes(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := Setup(dir, "debug", "json")
	if err != nil {
		t.Fatal(err)
	}
	Event(logger, slog.LevelInfo, "save", "save completed", time.Now().Add(-time.Millisecond), nil,
		"body", "SECRET-BODY", "clipboard", "SECRET-CLIP", "file", "ideas.md", "note", "bad\x1b[31mesc")
	if err := closer(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, LogFileName))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"SECRET-BODY", "SECRET-CLIP", "\x1b", "body", "clipboard"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("log leaked %q: %s", forbidden, data)
		}
	}
	if !strings.Contains(string(data), `"operation":"save"`) || !strings.Contains(string(data), `"duration_ms"`) {
		t.Fatalf("event missing operation/duration: %s", data)
	}
}

func TestEventFailureIsError(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := Setup(dir, "debug", "text")
	if err != nil {
		t.Fatal(err)
	}
	Event(logger, slog.LevelInfo, "open", "open completed", time.Now(), errors.New("nope"))
	if err := closer(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, LogFileName))
	if !strings.Contains(string(data), "level=ERROR") || !strings.Contains(string(data), "error=error") || strings.Contains(string(data), "nope") {
		t.Fatalf("failure not logged as classified error only: %s", data)
	}
}

func TestReadFromPartialAndRotation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, LogFileName)
	line := "time=2026-01-02T03:04:05Z level=INFO msg=\"save completed\" operation=save\n"
	if err := os.WriteFile(path, []byte(line+"partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	records, next, _, err := ReadFrom(path, 0)
	if err != nil || len(records) != 1 || next != int64(len(line)) {
		t.Fatalf("ReadFrom = %v next=%d err=%v", records, next, err)
	}
	// Shrunken file (rotation) restarts from zero.
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	records, _, _, err = ReadFrom(path, int64(len(line))+10)
	if err != nil || len(records) != 1 {
		t.Fatalf("after shrink ReadFrom = %v err=%v", records, err)
	}
}

func TestSetupRejectsBadFormatAndRotationThreshold(t *testing.T) {
	if _, _, err := Setup(t.TempDir(), "info", "xml"); err == nil {
		t.Fatal("bad format accepted")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, LogFileName)
	if err := os.WriteFile(path, make([]byte, MaxLogSize), 0o600); err != nil {
		t.Fatal(err)
	}
	logger, closer, err := Setup(dir, "info", "text")
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("after rotation")
	if err := closer(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatalf("exact 5 MiB file was not rotated: %v", err)
	}
}

func TestEventDoesNotLogErrorTextOrFullPaths(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := Setup(dir, "debug", "text")
	if err != nil {
		t.Fatal(err)
	}
	Event(logger, slog.LevelInfo, "edit", "edit failed", time.Now(),
		errors.New("cell book.md: SECRET BODY not found"), "file", "/home/user/private/book.md")
	if err := closer(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, LogFileName))
	if strings.Contains(string(data), "SECRET BODY") || strings.Contains(string(data), "/home/user/private") {
		t.Fatalf("log leaked error text or full path: %s", data)
	}
	if !strings.Contains(string(data), "error=not_found") || !strings.Contains(string(data), "file=book.md") {
		t.Fatalf("log missing classification or basename: %s", data)
	}
}

func TestParseLineEscapedQuotesInQuotedValue(t *testing.T) {
	rec, ok := ParseLine(`time=2026-01-02T03:04:05Z level=INFO msg="open" file="a\"b c.md" kind=note`)
	if !ok {
		t.Fatal("line not parsed")
	}
	if rec.Attrs["file"] != `a"b c.md` || rec.Attrs["kind"] != "note" {
		t.Fatalf("attrs = %v, want file with escaped quote and kind=note", rec.Attrs)
	}
}

func TestReadFromDirectoryReturnsError(t *testing.T) {
	if _, _, _, err := ReadFrom(t.TempDir(), 0); err == nil {
		t.Fatal("reading a directory should return an error, not silent EOF")
	}
}
