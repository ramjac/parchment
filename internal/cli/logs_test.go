package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ramjac/parchment/internal/logging"
)

func TestLogsCommandFiltersAndPrivacy(t *testing.T) {
	c := newCLI(t)
	t.Setenv("PARCHMENT_LOG_LEVEL", "info")
	c.must("note", "create", "ideas.md", "--body", "SECRET-BODY-123")
	c.must("note", "edit", "ideas.md", "--body", "SECRET-BODY-456")
	if _, err := c.run("note", "show", "missing.md"); err == nil {
		t.Fatal("expected show failure")
	}
	logPath := filepath.Join(c.home, ".parchment", "parchment.log")
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "SECRET-BODY") {
		t.Fatalf("log leaked artifact content: %s", data)
	}
	if !strings.Contains(string(data), "operation=save") || !strings.Contains(string(data), "duration_ms") {
		t.Fatalf("log missing operation/duration: %s", data)
	}

	out := c.must("logs")
	if strings.ContainsRune(out, '\x1b') {
		t.Fatalf("plain output contained escapes: %q", out)
	}
	if !strings.Contains(out, "save") || !strings.Contains(out, "version=") {
		t.Fatalf("logs output = %q", out)
	}
	if got := c.must("logs", "--operation", "save"); !strings.Contains(got, "save completed") || strings.Contains(got, "startup") {
		t.Fatalf("--operation save output = %q", got)
	}
	if got := c.must("logs", "--level", "error"); !strings.Contains(got, "ERROR") {
		t.Fatalf("--level error output = %q", got)
	}
	if got := c.must("logs", "--since", "2999-01-01"); got != "" {
		t.Fatalf("--since future output = %q", got)
	}
	if got := c.must("logs", "--until", "2000-01-01"); got != "" {
		t.Fatalf("--until past output = %q", got)
	}
	jsonOut := c.must("logs", "--format", "json", "--operation", "save")
	var first map[string]any
	if err := json.Unmarshal([]byte(strings.SplitN(jsonOut, "\n", 2)[0]), &first); err != nil {
		t.Fatalf("json output not parseable: %v (%q)", err, jsonOut)
	}
	if first["operation"] != "save" {
		t.Fatalf("json record = %v", first)
	}
	// Reading logs must not append to them.
	before, _ := os.ReadFile(logPath)
	c.must("logs")
	after, _ := os.ReadFile(logPath)
	if !bytes.Equal(before, after) {
		t.Fatal("parchment logs appended to the log file")
	}
}

func TestLogsRecordsOpenAndHistory(t *testing.T) {
	c := newCLI(t)
	t.Setenv("PARCHMENT_LOG_LEVEL", "info")
	c.must("note", "create", "hist.md", "--body", "one")
	c.must("note", "edit", "hist.md", "--body", "two")
	c.must("history", "undo", "hist.md")
	c.must("note", "show", "hist.md")
	if got := c.must("logs", "--operation", "history"); !strings.Contains(got, "undo") {
		t.Fatalf("history log records = %q", got)
	}
	if got := c.must("logs", "--operation", "open"); !strings.Contains(got, "note show") {
		t.Fatalf("open log records = %q", got)
	}
}

func TestLogsCommandJSONLogFile(t *testing.T) {
	c := newCLI(t)
	t.Setenv("PARCHMENT_LOG_LEVEL", "info")
	t.Setenv("PARCHMENT_LOG_FORMAT", "json")
	c.must("note", "create", "json.md", "--body", "hello")
	if got := c.must("logs", "--operation", "save"); !strings.Contains(got, "save completed") {
		t.Fatalf("text rendering of JSON log = %q", got)
	}
}

func TestLogsCommandMissingFile(t *testing.T) {
	c := newCLI(t)
	if _, err := c.run("logs"); err == nil {
		t.Fatal("logs with no log file succeeded")
	}
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestLogsFollow(t *testing.T) {
	c := newCLI(t)
	t.Setenv("PARCHMENT_LOG_LEVEL", "info")
	c.must("note", "create", "follow.md", "--body", "first")
	oldInterval := logsPollInterval
	logsPollInterval = 10 * time.Millisecond
	defer func() { logsPollInterval = oldInterval }()

	var out lockedBuffer
	var stderr bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		cmd := New(&out, &stderr)
		cmd.SetArgs([]string{"logs", "--follow", "--operation", "save"})
		done <- cmd.ExecuteContext(ctx)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for !strings.Contains(out.String(), "save completed") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(out.String(), "save completed") {
		t.Fatalf("follow did not print existing records: %q", out.String())
	}
	logPath := filepath.Join(c.home, ".parchment", "parchment.log")
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("time=2026-01-02T03:04:05Z level=INFO msg=\"save completed\" operation=save duration_ms=1 file=follow.md\n")
	_ = f.Close()
	deadline = time.Now().Add(3 * time.Second)
	for strings.Count(out.String(), "save completed") < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("follow exited with %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("follow did not stop on context cancel")
	}
	if strings.Count(out.String(), "save completed") < 2 {
		t.Fatalf("follow did not print appended record: %q", out.String())
	}
}

func TestFollowLogsDrainsRotatedFile(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "parchment.log")
	line := func(msg string) string {
		return "time=2026-01-02T03:04:05Z level=INFO msg=\"" + msg + "\" operation=open\n"
	}
	if err := os.WriteFile(active, []byte(line("first")), 0o600); err != nil {
		t.Fatal(err)
	}
	logsPollInterval = 10 * time.Millisecond
	defer func() { logsPollInterval = 200 * time.Millisecond }()
	ctx, cancel := context.WithCancel(context.Background())
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- followLogs(ctx, &out, active+".1", active, logging.Filter{}, "text", false) }()
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(out.String(), "first") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	// Append, then rotate before the next poll drains it.
	f, err := os.OpenFile(active, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(line("before-rotation")); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := os.Rename(active, active+".1"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(active, []byte(line("after-rotation")), 0o600); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for (!strings.Contains(out.String(), "before-rotation") || !strings.Contains(out.String(), "after-rotation")) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	if !strings.Contains(out.String(), "before-rotation") || !strings.Contains(out.String(), "after-rotation") {
		t.Fatalf("follow output missing rotated records: %q", out.String())
	}
}
