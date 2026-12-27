package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/mcpserver"
	"github.com/ramjac/parchment/internal/note"
)

type harness struct {
	t     *testing.T
	cs    *mcp.ClientSession
	root  string
	state string
}

func connect(t *testing.T, srv *mcpserver.Server, roots ...*mcp.Root) *harness {
	t.Helper()
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	ss, err := srv.MCPServer().Connect(ctx, t1, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	for _, root := range roots {
		client.AddRoots(root)
	}
	cs, err := client.Connect(ctx, t2, &mcp.ClientSessionOptions{ProtocolVersion: "2025-11-25"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return &harness{t: t, cs: cs}
}

func newHarness(t *testing.T, roots []string) *harness {
	t.Helper()
	root := t.TempDir()
	state := t.TempDir()
	if len(roots) == 0 {
		roots = []string{root}
	}
	repo, err := filerepo.New(state, filerepo.Options{UndoLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	srv := mcpserver.New(repo, mcpserver.Options{UndoLimit: 100, Roots: roots})
	h := connect(t, srv)
	h.root = root
	h.state = state
	return h
}

func (h *harness) call(ctx context.Context, name string, args map[string]any) *mcp.CallToolResult {
	h.t.Helper()
	res, err := h.cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		h.t.Fatalf("call %s: %v", name, err)
	}
	return res
}

func (h *harness) mustCall(name string, args map[string]any) *mcp.CallToolResult {
	h.t.Helper()
	res := h.call(context.Background(), name, args)
	if res.IsError {
		h.t.Fatalf("%s returned error: %s", name, resultText(res))
	}
	return res
}

func resultText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if text, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, text.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func structured[T any](t *testing.T, res *mcp.CallToolResult) T {
	t.Helper()
	data, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode structured content %s: %v", data, err)
	}
	return out
}

func TestNoteRoundTripAndCreateRefusesOverwrite(t *testing.T) {
	h := newHarness(t, nil)
	path := filepath.Join(h.root, "idea.md")
	created := structured[struct {
		Path string `json:"path"`
		Body string `json:"body"`
		Kind string `json:"kind"`
	}](t, h.mustCall("note_create", map[string]any{"path": path, "body": "hello"}))
	if created.Body != "hello" || created.Kind != "note" {
		t.Fatalf("unexpected create result: %+v", created)
	}
	shown := structured[struct {
		Body string `json:"body"`
	}](t, h.mustCall("note_show", map[string]any{"path": path}))
	if shown.Body != "hello" {
		t.Fatalf("show body = %q", shown.Body)
	}
	edited := structured[struct {
		Body string `json:"body"`
	}](t, h.mustCall("note_edit", map[string]any{"path": path, "body": "hello v2"}))
	if edited.Body != "hello v2" {
		t.Fatalf("edit body = %q", edited.Body)
	}
	dup := h.call(context.Background(), "note_create", map[string]any{"path": path, "body": "again"})
	if !dup.IsError || !strings.Contains(resultText(dup), "already_exists") {
		t.Fatalf("duplicate create should fail with already_exists, got %+v", dup)
	}
}

func TestDocumentAndPresentationRoundTrip(t *testing.T) {
	h := newHarness(t, nil)
	docPath := filepath.Join(h.root, "doc.md")
	h.mustCall("document_create", map[string]any{"path": docPath, "body": "# Doc\n"})
	shown := structured[struct {
		Body     string `json:"body"`
		Tracking bool   `json:"tracking"`
	}](t, h.mustCall("document_show", map[string]any{"path": docPath}))
	if !strings.Contains(shown.Body, "# Doc") {
		t.Fatalf("document body = %q", shown.Body)
	}
	h.mustCall("document_edit", map[string]any{"path": docPath, "body": "# Doc v2\n"})

	presPath := filepath.Join(h.root, "deck.md")
	h.mustCall("presentation_create", map[string]any{"path": presPath, "source": "# Deck\n\n## One\n\nHi\n"})
	pres := structured[struct {
		Source     string `json:"source"`
		SlideCount int    `json:"slide_count"`
	}](t, h.mustCall("presentation_show", map[string]any{"path": presPath}))
	if pres.SlideCount != 1 || !strings.Contains(pres.Source, "## One") {
		t.Fatalf("presentation = %+v", pres)
	}
	preview := structured[struct {
		Preview string `json:"preview"`
	}](t, h.mustCall("presentation_preview", map[string]any{"path": presPath}))
	if !strings.Contains(preview.Preview, "One") {
		t.Fatalf("preview = %q", preview.Preview)
	}
	edited := structured[struct {
		SlideCount int `json:"slide_count"`
	}](t, h.mustCall("presentation_edit", map[string]any{
		"path": presPath, "source": "# Deck\n\n## One\n\nHi\n\n## Two\n\nMore\n",
	}))
	if edited.SlideCount != 2 {
		t.Fatalf("edited slide count = %d", edited.SlideCount)
	}
}

func TestSpreadsheetCellAndAddSheet(t *testing.T) {
	h := newHarness(t, nil)
	path := filepath.Join(h.root, "budget.md")
	created := structured[struct {
		Sheets []string `json:"sheets"`
	}](t, h.mustCall("spreadsheet_create", map[string]any{"path": path, "rows": [][]string{{"item", "cost"}, {"rent", "1200"}}}))
	if len(created.Sheets) != 1 || created.Sheets[0] != "Sheet1" {
		t.Fatalf("sheets = %v", created.Sheets)
	}
	cell := structured[struct {
		Value   string `json:"value"`
		Display string `json:"display"`
	}](t, h.mustCall("spreadsheet_cell", map[string]any{"path": path, "reference": "B2"}))
	if cell.Value != "1200" || cell.Display != "1200" {
		t.Fatalf("cell = %+v", cell)
	}
	h.mustCall("spreadsheet_cell", map[string]any{"path": path, "reference": "B3", "value": "=B2*2", "formula": true})
	formula := structured[struct {
		Formula string `json:"formula"`
		Display string `json:"display"`
	}](t, h.mustCall("spreadsheet_cell", map[string]any{"path": path, "reference": "B3"}))
	if formula.Formula != "=B2*2" || formula.Display != "2400" {
		t.Fatalf("formula cell = %+v", formula)
	}
	added := structured[struct {
		Sheets []string `json:"sheets"`
	}](t, h.mustCall("spreadsheet_add_sheet", map[string]any{"path": path, "name": "Savings"}))
	if len(added.Sheets) != 2 {
		t.Fatalf("sheets after add = %v", added.Sheets)
	}
}

func TestHistoryUndoRedo(t *testing.T) {
	h := newHarness(t, nil)
	path := filepath.Join(h.root, "hist.md")
	h.mustCall("note_create", map[string]any{"path": path, "body": "v1"})
	h.mustCall("note_edit", map[string]any{"path": path, "body": "v2"})
	h.mustCall("note_edit", map[string]any{"path": path, "body": "v3"})
	log := structured[struct {
		Entries []struct {
			Description string `json:"description"`
		} `json:"entries"`
		HeadIndex int `json:"head_index"`
	}](t, h.mustCall("history_log", map[string]any{"path": path}))
	if len(log.Entries) < 2 {
		t.Fatalf("history entries = %+v", log)
	}
	undo := structured[struct {
		Description string `json:"description"`
	}](t, h.mustCall("history_undo", map[string]any{"path": path}))
	if undo.Description == "" {
		t.Fatal("undo returned empty description")
	}
	shown := structured[struct {
		Body string `json:"body"`
	}](t, h.mustCall("note_show", map[string]any{"path": path}))
	if shown.Body != "v2" {
		t.Fatalf("after undo body = %q, want v2", shown.Body)
	}
	h.mustCall("history_redo", map[string]any{"path": path})
	shown = structured[struct {
		Body string `json:"body"`
	}](t, h.mustCall("note_show", map[string]any{"path": path}))
	if shown.Body != "v3" {
		t.Fatalf("after redo body = %q, want v3", shown.Body)
	}
}

func TestExplicitRootEnforcement(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, []string{root})
	outside := filepath.Join(t.TempDir(), "escape.md")
	res := h.call(context.Background(), "note_create", map[string]any{"path": outside, "body": "nope"})
	if !res.IsError || !strings.Contains(resultText(res), "path_outside_roots") {
		t.Fatalf("outside path should be rejected, got %+v", res)
	}
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatalf("outside file must not be created, stat err = %v", err)
	}
	// Symlink escape: a link inside the root pointing outside.
	target := filepath.Join(t.TempDir(), "target.md")
	if err := os.WriteFile(target, []byte("plain"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	res = h.call(context.Background(), "note_show", map[string]any{"path": link})
	if !res.IsError || !strings.Contains(resultText(res), "path_outside_roots") {
		t.Fatalf("symlink escape should be rejected, got %+v", res)
	}
}

func TestClientRootsEnforced(t *testing.T) {
	root := t.TempDir()
	state := t.TempDir()
	repo, err := filerepo.New(state, filerepo.Options{UndoLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	srv := mcpserver.New(repo, mcpserver.Options{UndoLimit: 100})
	uri := (&url.URL{Scheme: "file", Path: root}).String()
	h := connect(t, srv, &mcp.Root{URI: uri})
	h.root = root
	h.state = state
	outside := filepath.Join(t.TempDir(), "escape.md")
	res := h.call(context.Background(), "note_create", map[string]any{"path": outside, "body": "nope"})
	if !res.IsError || !strings.Contains(resultText(res), "path_outside_roots") {
		t.Fatalf("client-root escape should be rejected, got %+v", res)
	}
	h.mustCall("note_create", map[string]any{"path": filepath.Join(root, "ok.md"), "body": "fine"})
}

func TestConvertRequiresConfirm(t *testing.T) {
	h := newHarness(t, nil)
	path := filepath.Join(h.root, "plain.md")
	if err := os.WriteFile(path, []byte("# Plain\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	res := h.call(context.Background(), "convert", map[string]any{"path": path, "kind": "document", "confirm": false})
	if !res.IsError || !strings.Contains(resultText(res), "confirmation_required") {
		t.Fatalf("unconfirmed convert should fail, got %+v", res)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "parchment-meta") {
		t.Fatalf("unconfirmed convert must not write, data=%q err=%v", data, err)
	}
	out := structured[struct {
		Kind string `json:"kind"`
	}](t, h.mustCall("convert", map[string]any{"path": path, "kind": "document", "confirm": true}))
	if out.Kind != "document" {
		t.Fatalf("convert kind = %q", out.Kind)
	}
	info := structured[struct {
		IsParchment bool `json:"is_parchment"`
	}](t, h.mustCall("artifact_info", map[string]any{"path": path}))
	if !info.IsParchment {
		t.Fatal("converted file should report as Parchment artifact")
	}
}

func TestStaleSnapshotReportsConflictNotLock(t *testing.T) {
	// A stale expected snapshot must surface as ErrChanged (mapped to
	// external_edit_conflict), never as the write-lock error.
	state := t.TempDir()
	repo, err := filerepo.New(state, filerepo.Options{UndoLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	svc := note.NewService(repo, 100)
	path := filepath.Join(t.TempDir(), "stale.md")
	if _, err := svc.Create(context.Background(), path, "v1"); err != nil {
		t.Fatal(err)
	}
	stale, err := svc.Get(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(context.Background(), path, "v2"); err != nil {
		t.Fatal(err)
	}
	_, err = svc.UpdateExpected(context.Background(), stale, "v3")
	if !errors.Is(err, filerepo.ErrChanged) {
		t.Fatalf("stale update err = %v, want ErrChanged", err)
	}
	if errors.Is(err, filerepo.ErrLockHeld) {
		t.Fatal("conflict must not be reported as a held write lock")
	}
}

func TestToolListHasInitialToolsOnly(t *testing.T) {
	h := newHarness(t, nil)
	var names []string
	for tool, err := range h.cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	want := []string{"note_create", "note_show", "note_edit", "document_create", "document_show",
		"document_edit", "presentation_create", "presentation_show", "presentation_edit",
		"presentation_preview", "spreadsheet_create", "spreadsheet_show", "spreadsheet_cell",
		"spreadsheet_add_sheet", "history_log", "history_undo", "history_redo", "history_restore",
		"artifact_info", "convert"}
	if len(names) != len(want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}
	for _, name := range want {
		found := false
		for _, got := range names {
			found = found || got == name
		}
		if !found {
			t.Fatalf("missing tool %s in %v", name, names)
		}
	}
}

func TestServeExitsOnDisconnect(t *testing.T) {
	state := t.TempDir()
	repo, err := filerepo.New(state, filerepo.Options{UndoLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	srv := mcpserver.New(repo, mcpserver.Options{UndoLimit: 100, Roots: []string{t.TempDir()}})
	t1, t2 := mcp.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(context.Background(), t1) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	cs, err := client.Connect(context.Background(), t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := cs.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not exit after client disconnect")
	}
}

func TestEditAfterExternalChangeConflictsWithSnapshot(t *testing.T) {
	h := newHarness(t, nil)
	path := filepath.Join(h.root, "conflict.md")
	h.mustCall("note_create", map[string]any{"path": path, "body": "v1"})
	h.mustCall("note_show", map[string]any{"path": path})
	// Simulate another editor writing v2 directly to the file.
	repo, err := filerepo.New(h.state, filerepo.Options{UndoLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := note.NewService(repo, 100).Update(context.Background(), path, "v2 external"); err != nil {
		t.Fatal(err)
	}
	res := h.call(context.Background(), "note_edit", map[string]any{"path": path, "body": "agent edit"})
	if !res.IsError || !strings.Contains(resultText(res), "external_edit_conflict") {
		t.Fatalf("edit over external change should conflict, got %+v", res)
	}
}

func TestSpreadsheetCellWriteReturnsEvaluatedDisplay(t *testing.T) {
	h := newHarness(t, nil)
	path := filepath.Join(h.root, "calc.md")
	h.mustCall("spreadsheet_create", map[string]any{"path": path, "rows": [][]string{{"item", "cost"}, {"rent", "1200"}}})
	set := structured[struct {
		Formula string `json:"formula"`
		Display string `json:"display"`
	}](t, h.mustCall("spreadsheet_cell", map[string]any{"path": path, "reference": "B3", "value": "=B2*2", "formula": true}))
	if set.Formula != "=B2*2" || set.Display != "2400" {
		t.Fatalf("write response = %+v, want evaluated display 2400", set)
	}
}
