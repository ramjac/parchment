package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/presentation"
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
		{"Document Changes", documentChangesListBindings()},
		{"Document Change Review", documentChangesReviewBindings()},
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

func TestShortHelpWithPrefixReservesF1Hint(t *testing.T) {
	for _, prefix := range []string{
		"Editing document  ·  tracking off",
		"Editing document • unsaved  ·  tracking off",
		strings.Repeat("x", 35),
	} {
		strip := ansi.Strip(shortHelpWithPrefix(prefix, documentEditorBindings(), 40, Theme{}))
		if !strings.Contains(strip, "F1 help") || ansi.StringWidth(strip) > 40 {
			t.Fatalf("prefix %q lost F1 hint or overflowed: %q", prefix, strip)
		}
	}
}

func TestHelpScrollClampsInUpdateForNotes(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.send(tea.WindowSizeMsg{Width: 40, Height: 10})
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnd})
	h.send(tea.KeyPressMsg{Code: tea.KeyUp})
	_, defs := h.m.noteBindings()
	if h.m.helpState.scroll > len(defs)-3 {
		t.Fatalf("scroll not clamped in Update: %d (defs=%d)", h.m.helpState.scroll, len(defs))
	}
	if !strings.Contains(ansi.Strip(h.m.View().Content), "Esc") {
		t.Fatalf("clamped overlay should show last bindings:\n%s", ansi.Strip(h.m.View().Content))
	}
}

func TestHelpGatesPasteAndMouseForNotes(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("ab")
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	h.send(tea.PasteMsg{Content: "PASTED"})
	h.send(mouseEvent{Action: mousePress, Button: mouseLeft, X: 5, Y: 5})
	if h.m.bodyInput.Value() != "ab" {
		t.Fatalf("input leaked while help open: %q", h.m.bodyInput.Value())
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	h.send(tea.PasteMsg{Content: "cd"})
	if !strings.Contains(h.m.bodyInput.Value(), "cd") {
		t.Fatalf("paste after close did not land: %q", h.m.bodyInput.Value())
	}
}

func TestDocumentChangesHelpDependsOnReviewing(t *testing.T) {
	s := &documentsScreen{}
	s.showChanges = true
	_, list := s.documentBindings()
	ids := map[string]bool{}
	for _, d := range list {
		ids[d.id] = true
	}
	if !ids["acceptAll"] || !ids["rejectAll"] || ids["accept"] || ids["reject"] {
		t.Fatalf("list help wrong: %v", ids)
	}
	s.reviewing = true
	_, review := s.documentBindings()
	ids = map[string]bool{}
	for _, d := range review {
		ids[d.id] = true
	}
	if !ids["accept"] || !ids["reject"] || !ids["reviewScroll"] || ids["acceptAll"] || ids["up"] {
		t.Fatalf("review help wrong: %v", ids)
	}
}

func TestImageHelpToggleIncrementsFrame(t *testing.T) {
	h := newImageHarness(t)
	before := h.m.frame
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	if h.m.frame == before {
		t.Fatal("opening help did not increment image frame")
	}
	before = h.m.frame
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	if h.m.frame == before {
		t.Fatal("closing help did not increment image frame")
	}
}

func TestSpreadsheetHelpGatesPasteMouseAndShiftEnter(t *testing.T) {
	m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "1"}, {Value: "2"}}, {{Value: "3"}, {Value: "4"}}})
	driveSheet(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	if !m.helpState.open {
		t.Fatal("help not open")
	}
	driveSheet(t, m, tea.PasteMsg{Content: "PASTED"})
	driveSheet(t, m, mouseEvent{Action: mousePress, Button: mouseLeft, X: 10, Y: 6})
	if m.row != 0 || m.column != 0 || m.cell(m.row, m.column).Value != "1" {
		t.Fatalf("input leaked under help: row=%d col=%d cell=%q", m.row, m.column, m.cell(m.row, m.column).Value)
	}
	driveSheet(t, m, mouseEvent{Action: mousePress, Button: mouseWheelDown, X: 5, Y: 5})
	if m.helpState.scroll == 0 {
		t.Fatal("wheel did not scroll help")
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	driveSheet(t, m, sheetKey("enter"))
	if !m.editing {
		t.Fatal("not editing")
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	if !m.helpState.open {
		t.Fatal("help did not open in edit")
	}
	before := m.input.Value()
	driveSheet(t, m, shiftEnterMsg{})
	driveSheet(t, m, tea.PasteMsg{Content: "ZZ"})
	if !m.editing || m.input.Value() != before {
		t.Fatalf("shift-enter or paste leaked under help: editing=%v input=%q before=%q", m.editing, m.input.Value(), before)
	}
}

func TestPresentationHelpGatesPasteAndMouse(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	if !m.helpState.open {
		t.Fatal("help not open")
	}
	page := m.page
	drivePresentation(t, m, mouseEvent{Action: mousePress, Button: mouseLeft, X: 10, Y: 5})
	drivePresentation(t, m, mouseEvent{Action: mousePress, Button: mouseLeft, X: 10, Y: 5})
	if m.editing || m.page != page {
		t.Fatalf("mouse leaked under help: editing=%v page=%d want %d", m.editing, m.page, page)
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	drivePresentation(t, m, sheetKey("e"))
	if !m.editing {
		t.Fatal("not editing")
	}
	before := m.editor.Value()
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	drivePresentation(t, m, tea.PasteMsg{Content: "PASTED"})
	if m.editor.Value() != before {
		t.Fatalf("paste leaked under help in edit: %q", m.editor.Value())
	}
}

func TestDocumentHelpGatesPaste(t *testing.T) {
	h := newHarness(t, artifact.DocumentKind)
	h.m.documents.width, h.m.documents.height = 100, 30
	h.typeText("hello")
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	if !h.m.documents.helpState.open {
		t.Fatal("help not open")
	}
	h.send(tea.PasteMsg{Content: "PASTED"})
	if strings.Contains(h.m.documents.body.Value(), "PASTED") {
		t.Fatalf("paste leaked under document help: %q", h.m.documents.body.Value())
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEsc})
	if h.m.documents.helpState.open {
		t.Fatal("help did not close")
	}
	h.send(tea.PasteMsg{Content: "world"})
	if !strings.Contains(h.m.documents.body.Value(), "world") {
		t.Fatalf("paste after close did not land: %q", h.m.documents.body.Value())
	}
}

func TestPresentationImageFrameInvalidatedByHelpToggle(t *testing.T) {
	documentImageEnv(t, "kitty")
	m, _, _ := newPresentationTestModel(t)
	img := documentTestImage(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Diagram\n\n.image " + img.Name + " 3 12\n\n## Next slide\n\nText only.",
		Images: []artifact.Image{img},
	})
	m.goToPage(1)
	_ = m.View().Content
	frame := m.imageFrame
	_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyF1})
	if !m.helpState.open || m.imageFrame == frame {
		t.Fatalf("help open did not invalidate image frame: open=%v frame %d->%d", m.helpState.open, frame, m.imageFrame)
	}
	frame = m.imageFrame
	_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.helpState.open || m.imageFrame == frame {
		t.Fatalf("help close did not invalidate image frame: frame %d->%d", frame, m.imageFrame)
	}
}

func TestImageHelpWheelClampsScroll(t *testing.T) {
	h := newImageHarness(t)
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})
	for range 20 {
		h.send(mouseEvent{Action: mousePress, Button: mouseWheelDown, X: 5, Y: 5})
	}
	_, defs := h.m.imageBindings()
	if h.m.helpState.scroll > len(defs) {
		t.Fatalf("image wheel scroll not clamped: %d defs=%d", h.m.helpState.scroll, len(defs))
	}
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
