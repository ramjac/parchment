package tui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/charmbracelet/x/ansi"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/tui/editor"
)

func TestDocumentTabSwitchPreservesEditorState(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# One\n\nfirst\n\n# Two\n\nsecond"})
	s := h.m.documents
	s.body.SetCursorAtRow(editor.Point{Line: 4, Col: 2}, 0)
	before := s.body.Cursor
	h.key("f5")
	if !s.reading || s.body.Value() != "# One\n\nfirst\n\n# Two\n\nsecond" {
		t.Fatal("Preview did not preserve the draft")
	}
	h.key("f5")
	if s.reading || s.body.Cursor != before || !s.outlineVisible {
		t.Fatalf("return to Edit lost state: cursor=%v want %v outline=%v", s.body.Cursor, before, s.outlineVisible)
	}
}

func TestDocumentPreviewShowsUnsavedDraft(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# Saved\n\nSaved text."})
	s := h.m.documents
	h.typeText("DraftWord ")
	h.key("f5")
	if !strings.Contains(strings.Join(s.readerLines, "\n"), "DraftWord") {
		t.Fatal("Preview did not show the unsaved draft")
	}
	if s.dirty() != true {
		t.Fatal("Preview lost the unsaved-changes state")
	}
}

func TestDocumentPagesLazyCancellableAndUnavailable(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# Hello\n\nSome text"})
	s := h.m.documents
	h.key("f5")
	if len(s.editPages) != 0 {
		t.Fatal("Pages were laid out before being requested")
	}
	cmd := s.togglePages()
	if !s.pagesPending || cmd == nil {
		t.Fatal("Pages layout did not start as a pending command")
	}
	s.updateReaderKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	if s.pagesPending || !s.reading {
		t.Fatal("Esc did not cancel the pending page layout")
	}
	h.key("p")
	if !s.pagesMode || len(s.editPages) == 0 {
		t.Fatal("Pages layout did not complete")
	}
	h.key("p")
	if s.pagesMode {
		t.Fatal("p did not return to continuous Preview")
	}
}

func TestDocumentPagesUnavailableForOversized(t *testing.T) {
	s := newDocumentsScreen(nil, "", nil, Theme{}, 10)
	s.width, s.height = 80, 24
	doc := document.Document{Body: strings.Repeat("word ", 300000), Layout: document.DefaultLayout()}
	if _, ok := s.startEdit(doc); ok {
		t.Fatal("oversized document entered Edit")
	}
	s.startReading(doc)
	if cmd := s.togglePages(); cmd != nil || s.pagesPending || !strings.Contains(s.status, "Pages unavailable") {
		t.Fatalf("Pages should be unavailable with an explanation: cmd=%v pending=%v status=%q", cmd, s.pagesPending, s.status)
	}
}

func TestDocumentSavedFileActionsBlockedWhenDirty(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "Saved body"})
	s := h.m.documents
	h.typeText(" dirty")
	h.key("f5")
	h.key("f4")
	if s.showChanges || !strings.Contains(s.status, "Save or discard") {
		t.Fatalf("F4 opened saved-file changes over unsaved edits: show=%v status=%q", s.showChanges, s.status)
	}
	h.key("u")
	if !strings.Contains(s.status, "Save or discard") {
		t.Fatalf("history was not blocked while dirty: %q", s.status)
	}
}

func loadFixtureDocument(t testing.TB, name string) document.Document {
	t.Helper()
	repo, err := filerepo.New(t.TempDir(), filerepo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := repo.GetDocument(context.Background(), filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// us-history is stored as a presentation fixture; as document text its
// 843 KB body is within editor limits, so it opens in Edit.
func loadUSHISToryBody(t testing.TB) string {
	t.Helper()
	repo, err := filerepo.New(t.TempDir(), filerepo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	item, err := presentation.NewService(repo, 10).Get(context.Background(), filepath.Join("testdata", "us-history.md"))
	if err != nil {
		t.Fatal(err)
	}
	return item.Source
}

func TestFixtureDocumentsOpenInHomeTab(t *testing.T) {
	usHistory := document.Document{Body: loadUSHISToryBody(t), Layout: document.DefaultLayout()}
	s := newDocumentsScreen(nil, "", nil, Theme{}, 10)
	s.width, s.height = 80, 24
	if _, ok := s.startEdit(usHistory); !ok {
		t.Fatalf("us-history did not open in Edit: %q", s.errMessage)
	}
	if s.reading || s.body.Value() != usHistory.Body {
		t.Fatal("us-history did not load into the editor")
	}
	warAndPeace := loadFixtureDocument(t, "war-and-peace.md")
	s2 := newDocumentsScreen(nil, "", nil, Theme{}, 10)
	s2.width, s2.height = 80, 24
	if _, ok := s2.startEdit(warAndPeace); ok {
		t.Fatal("war-and-peace unexpectedly entered Edit")
	}
	s2.startReading(warAndPeace)
	if !s2.reading || s2.editUnavailable == "" {
		t.Fatal("war-and-peace did not open in Preview with Edit unavailable")
	}
}

func TestDocumentRecoveryDraftFromPreview(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# Start\n\nText."})
	s := h.m.documents
	h.typeText("Unsaved ")
	h.key("f5")
	h.run(s.saveDocumentRecovery(s.autosaveSession))
	if !h.hasDraft() {
		t.Fatal("Preview did not autosave a recovery draft")
	}
	h.key("q")
	if !strings.Contains(s.status, "Unsaved changes") {
		t.Fatalf("q in Preview did not confirm closing: %q", s.status)
	}
	h.key("q")
	if !h.quit {
		t.Fatal("second q did not close from Preview")
	}
}

func TestBreakPendingCShowsContinuationAndArrowsChoose(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{})
	s := h.m.documents
	s.act("break")
	h.key("c")
	if s.choicePending != "c" || s.choice == nil || s.choice.pendingNote == "" {
		t.Fatalf("pending c not shown: pending=%q note=%q", s.choicePending, s.choice.pendingNote)
	}
	for range 3 {
		h.send(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if s.choicePending != "c" || s.choice.selected != 3 {
		t.Fatalf("arrows while pending c lost state: pending=%q selected=%d", s.choicePending, s.choice.selected)
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	if s.choice != nil || s.choicePending != "" || !strings.Contains(s.body.Value(), document.SectionBreakMarkup(2, true)) {
		t.Fatalf("Enter while pending c did not apply selection: body=%q", s.body.Value())
	}
}

func TestBreakPendingCEscRefocusesBody(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{})
	s := h.m.documents
	s.act("break")
	h.key("c")
	h.key("esc")
	if s.choice != nil || s.choicePending != "" || !s.body.Focused {
		t.Fatalf("pending-c Esc did not refocus body: choice=%v pending=%q focused=%t", s.choice, s.choicePending, s.body.Focused)
	}
}

func TestBreakDigitThenCAppliesContinuousBreak(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{})
	s := h.m.documents
	s.act("break")
	h.key("2")
	if s.choicePending != "2" || s.choice == nil || s.choice.pendingNote == "" {
		t.Fatalf("pending digit not shown: pending=%q note=%q", s.choicePending, s.choice.pendingNote)
	}
	h.key("c")
	if s.choice != nil || s.choicePending != "" || !strings.Contains(s.body.Value(), document.SectionBreakMarkup(2, true)) {
		t.Fatalf("2c did not apply continuous break: body=%q", s.body.Value())
	}
}

func TestPagesAvailableCacheInvalidatesOnSourceChange(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "plain"})
	s := h.m.documents
	if ok, _ := s.pagesAvailable(); !ok {
		t.Fatal("plain body should be page-available")
	}
	s.snapshot = document.Document{Body: "bad\x01body"}
	if ok, _ := s.pagesAvailable(); ok {
		t.Fatal("control character should invalidate cached availability")
	}
	s.snapshot = document.Document{Body: "plain again"}
	if ok, _ := s.pagesAvailable(); !ok {
		t.Fatal("valid body should become page-available again")
	}
}

func TestReaderControlLineShownWhenOutlineHidden(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# One\n\nfirst\n\n# Two\n\nsecond"})
	h.key("f5")
	h.send(tea.WindowSizeMsg{Width: 60, Height: 20})
	s := h.m.documents
	view := ansi.Strip(h.m.View().Content)
	if !strings.Contains(view, "Pages:") || !strings.Contains(view, "Prev section") {
		t.Fatalf("narrow Preview missing control line:\n%s", view)
	}
	if len(s.readerControlHits) == 0 {
		t.Fatal("control line recorded no hit areas")
	}
}

func TestDocumentTabHeaderClickSwitchesTabs(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# One\n\nfirst"})
	s := h.m.documents
	headerWidth := len("parchment  ·  " + s.path)
	// Edit is current: "[Edit] Preview", second token starts after "] ".
	s.updateMouse(mouseEvent{X: headerWidth + 5 + 5 + 2, Y: 0, Action: mousePress, Button: mouseLeft})
	if !s.reading {
		t.Fatal("clicking Preview tab did not switch to Preview")
	}
	// Preview is current: "[Preview] Edit", second token is Edit.
	s.updateReaderMouse(mouseEvent{X: headerWidth + 5 + 8 + 2, Y: 0, Action: mousePress, Button: mouseLeft})
	if s.reading || !s.body.Focused {
		t.Fatalf("clicking Edit tab did not return focused to Edit: reading=%v focused=%v", s.reading, s.body.Focused)
	}
}

func TestDocumentF5BypassesRenderingQueue(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# One\n\nfirst"})
	s := h.m.documents
	h.key("f5")
	s.readerRendering = true
	s.readerQueuedInput = []tea.Msg{tea.KeyPressMsg{Code: 'j', Text: "j"}}
	s.updateReaderKey(tea.KeyPressMsg{Code: tea.KeyF5})
	if s.reading || s.readerRendering || len(s.readerQueuedInput) != 0 {
		t.Fatalf("F5 queued behind rendering: reading=%v rendering=%v queued=%d", s.reading, s.readerRendering, len(s.readerQueuedInput))
	}
}

func TestDocumentPreviewERestoresBodyFocus(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# One\n\nfirst"})
	s := h.m.documents
	h.key("f5")
	if s.body.Focused {
		t.Fatal("Preview did not blur the body")
	}
	h.key("e")
	if s.reading || !s.body.Focused {
		t.Fatalf("e did not return focused to Edit: reading=%v focused=%v", s.reading, s.body.Focused)
	}
}

func TestDocumentEditorOutlineKeepsCacheForProseEdit(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# One\n\nParagraph text.\n\n# Two\n\nMore text."})
	s := h.m.documents
	if len(s.editorOutline()) != 2 {
		t.Fatal("initial outline missing sections")
	}
	rev := s.body.ContentRevision()
	s.body.SetCursorAtRow(editor.Point{Line: 2, Col: 9}, 0)
	s.body.InsertString("x")
	if got := len(s.editorOutline()); got != 2 {
		t.Fatalf("prose edit changed outline to %d entries", got)
	}
	if s.body.ContentRevision() == rev {
		t.Fatal("test did not edit the body")
	}
	s.body.SetCursorAtRow(editor.Point{Line: 2, Col: 0}, 0)
	s.body.InsertString("# ")
	if got := len(s.editorOutline()); got != 3 {
		t.Fatalf("heading edit did not rebuild outline: got %d entries", got)
	}
}

func TestDocumentPagesCancelInvalidatesSession(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# Hello\n\nSome text"})
	s := h.m.documents
	h.key("f5")
	cmd := s.togglePages()
	if cmd == nil || !s.pagesPending {
		t.Fatal("Pages layout did not start")
	}
	session := s.pagesSession
	s.cancelPages()
	if s.pagesSession == session || s.pagesPending {
		t.Fatal("cancelPages did not invalidate the pending session")
	}
	if msg := cmd(); msg.(documentPagesMsg).session == s.pagesSession && s.pagesPending {
		t.Fatal("stale page result was accepted after cancellation")
	}
}
