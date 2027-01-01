package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

func assertOverlayShowsAll(t *testing.T, defs []helpBinding, title string) {
	t.Helper()
	h := &helpOverlay{}
	view := ansi.Strip(h.view(defs, title, 120, 60, Theme{}))
	for _, def := range defs {
		if !strings.Contains(view, def.binding.Help().Key) || !strings.Contains(view, def.binding.Help().Desc) {
			t.Fatalf("overlay %s missing binding %s (%q %q):\n%s", title, def.id, def.binding.Help().Key, def.binding.Help().Desc, view)
		}
	}
}

func TestHelpOverlayShowsAllBindings(t *testing.T) {
	for _, tc := range []struct {
		title string
		defs  []helpBinding
	}{
		{"Note Edit", noteEditBindings()},
		{"Note Preview", notePreviewBindings()},
		{"Presentation Preview", presentationBrowseBindings()},
		{"Presentation Edit", presentationEditBindings()},
		{"Spreadsheet", spreadsheetBrowseBindings()},
		{"Spreadsheet Edit", spreadsheetEditBindings()},
		{"Spreadsheet Delete", spreadsheetDeleteBindings()},
		{"Spreadsheet Insert", spreadsheetInsertBindings()},
		{"Image", imageBrowseBindings()},
		{"Image Form", imageFormBindings()},
		{"Image Confirm", imageConfirmBindings()},
		{"Document Edit", documentEditorBindings()},
		{"Document Preview", documentReaderBindings()},
		{"Document Pages", documentPagesBindings()},
		{"Document Changes", documentChangesBindings()},
	} {
		t.Run(tc.title, func(t *testing.T) { assertOverlayShowsAll(t, tc.defs, tc.title) })
	}
}

func TestShortHelpIncludesF1AndShortBindings(t *testing.T) {
	strip := ansi.Strip(shortHelpView(spreadsheetBrowseBindings(), 200, Theme{}))
	for _, want := range []string{"F1 help", "↑/k move up", "Enter edit cell", "Ctrl+S save", "Ctrl+P PDF"} {
		if !strings.Contains(strip, want) {
			t.Fatalf("strip missing %q: %q", want, strip)
		}
	}
	if strings.Contains(strip, "split span") {
		t.Fatalf("non-short binding leaked into strip: %q", strip)
	}
}

func TestKeyPressFromStringRoundTrips(t *testing.T) {
	for _, s := range []string{
		"ctrl+s", "ctrl+p", "ctrl+f", "ctrl+z", "ctrl+shift+e", "ctrl+shift+z",
		"alt+b", "alt+1", "alt+enter", "f1", "f2", "f3", "f4", "f5", "f6",
		"shift+tab", "shift+enter", "esc", "enter", "tab", "space",
		"up", "down", "left", "right", "home", "end", "pgup", "pgdown",
		"backspace", "delete", "a", "G", "?", "/", "{", "]",
	} {
		msg, ok := keyPressFromString(s)
		if !ok {
			t.Fatalf("keyPressFromString(%q) rejected", s)
		}
		if msg.String() != s {
			t.Fatalf("keyPressFromString(%q).String() = %q", s, msg.String())
		}
	}
	if _, ok := keyPressFromString("ctrl+"); ok {
		t.Fatal("empty base key should be rejected")
	}
	if _, ok := keyPressFromString("f13"); ok {
		t.Fatal("f13 should be rejected")
	}
}

func TestNoteF1NeverInsertsAndClosesRestoringState(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("ab")
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	if !h.m.helpState.open || h.m.bodyInput.Value() != "ab" {
		t.Fatalf("F1 inserted or failed to open: open=%v body=%q", h.m.helpState.open, h.m.bodyInput.Value())
	}
	h.typeText("x")
	if h.m.bodyInput.Value() != "ab" {
		t.Fatalf("key leaked into editor while help open: %q", h.m.bodyInput.Value())
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	if h.m.helpState.open || h.m.bodyInput.Value() != "ab" {
		t.Fatalf("closing help changed state: open=%v body=%q", h.m.helpState.open, h.m.bodyInput.Value())
	}
	h.typeText("c")
	if h.m.bodyInput.Value() != "abc" {
		t.Fatalf("typing after close = %q", h.m.bodyInput.Value())
	}
}

func TestQuestionMarkTypingRules(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("?")
	if !strings.Contains(h.m.bodyInput.Value(), "?") {
		t.Fatalf("? in note edit should be typed: %q", h.m.bodyInput.Value())
	}
	h.key("f5")
	h.send(tea.KeyPressMsg{Code: '?', Text: "?"})
	if !h.m.helpState.open {
		t.Fatal("? in note preview should open help")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	if h.m.helpState.open {
		t.Fatal("F1 should toggle help closed")
	}
}

func TestSpreadsheetHelpOpensAndRestoresCursor(t *testing.T) {
	m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "1"}}, {{Value: "2"}}})
	driveSheet(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	driveSheet(t, m, sheetKey("down"))
	driveSheet(t, m, sheetKey("right"))
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	if !m.helpState.open {
		t.Fatal("F1 did not open spreadsheet help")
	}
	for range 3 {
		driveSheet(t, m, sheetKey("down"))
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "split span") {
		t.Fatalf("overlay did not scroll to split:\n%s", ansi.Strip(m.View().Content))
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.helpState.open || m.row != 1 || m.column != 1 {
		t.Fatalf("closing help changed cursor: open=%v row=%d col=%d", m.helpState.open, m.row, m.column)
	}
}

func TestSpreadsheetQuestionMarkInCellEditTypes(t *testing.T) {
	m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "1"}}})
	driveSheet(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	driveSheet(t, m, sheetKey("enter"))
	driveSheet(t, m, sheetKey("?"))
	if m.helpState.open || !strings.Contains(m.input.Value(), "?") {
		t.Fatalf("? in cell edit should type: open=%v input=%q", m.helpState.open, m.input.Value())
	}
}

func TestHelpOverlayScrollsOnSmallTerminal(t *testing.T) {
	m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "1"}}})
	driveSheet(t, m, tea.WindowSizeMsg{Width: 40, Height: 10})
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	if strings.Contains(ansi.Strip(m.View().Content), "split span") {
		t.Fatal("small overlay should not show every binding initially")
	}
	for range 18 {
		driveSheet(t, m, sheetKey("down"))
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "split span") {
		t.Fatalf("small overlay did not scroll to split:\n%s", ansi.Strip(m.View().Content))
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyHome})
	if !strings.Contains(ansi.Strip(m.View().Content), "F1  help") {
		t.Fatalf("Home did not return to first binding:\n%s", ansi.Strip(m.View().Content))
	}
}

func TestPresentationHelpInBrowseAndEdit(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	page := m.page
	drivePresentation(t, m, tea.KeyPressMsg{Code: '?', Text: "?"})
	if !m.helpState.open {
		t.Fatal("? in presentation browse should open help")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.helpState.open || m.page != page {
		t.Fatalf("closing help changed page: open=%v page=%d", m.helpState.open, m.page)
	}
	drivePresentation(t, m, sheetKey("e"))
	before := m.editor.Value()
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	drivePresentation(t, m, sheetKey("x"))
	if m.editor.Value() != before || !m.helpState.open {
		t.Fatalf("F1 in edit changed editor: open=%v value=%q", m.helpState.open, m.editor.Value())
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.helpState.open || !m.editing {
		t.Fatalf("closing help should stay in edit: open=%v editing=%v", m.helpState.open, m.editing)
	}
}

func TestDocumentHelpInEditorAndReader(t *testing.T) {
	h := newHarness(t, artifact.DocumentKind)
	h.m.documents.width, h.m.documents.height = 100, 30
	h.typeText("hello")
	driveDocumentKey(t, h.m.documents, tea.KeyPressMsg{Code: tea.KeyF1})
	if !h.m.documents.helpState.open {
		t.Fatal("F1 did not open document help")
	}
	driveDocumentKey(t, h.m.documents, tea.KeyPressMsg{Code: tea.KeyEsc})
	if h.m.documents.helpState.open {
		t.Fatal("Esc did not close document help")
	}
	h.key("f5")
	driveDocumentKey(t, h.m.documents, tea.KeyPressMsg{Code: '?', Text: "?"})
	if !h.m.documents.helpState.open {
		t.Fatal("? in document reader should open help")
	}
}

func driveDocumentKey(t *testing.T, s *documentsScreen, msg tea.KeyPressMsg) {
	t.Helper()
	_ = s.updateKey(msg)
}

func TestImageHelpOpens(t *testing.T) {
	h := newImageHarness(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	if !h.m.helpState.open {
		t.Fatal("F1 did not open image help")
	}
	if !strings.Contains(ansi.Strip(h.m.View().Content), "Ctrl+S") {
		t.Fatalf("image overlay missing save:\n%s", ansi.Strip(h.m.View().Content))
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	if h.m.helpState.open {
		t.Fatal("Esc did not close image help")
	}
}
