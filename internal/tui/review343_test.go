package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/artifact"
)

func TestDiscardButtonsFitNarrowWidth(t *testing.T) {
	for _, focus := range []int{0, 1} {
		line, areas := discardButtons(focus, 40)
		if runewidth.StringWidth(line) > 40 {
			t.Fatalf("focus %d: discard status %q exceeds 40 cells", focus, line)
		}
		for _, want := range []string{"[ Keep editing ]", "[ Discard and close ]"} {
			if !strings.Contains(line, want) {
				t.Fatalf("focus %d: discard status %q missing %q", focus, line, want)
			}
		}
		if len(areas) != 2 {
			t.Fatalf("focus %d: areas = %v", focus, areas)
		}
		for _, a := range areas {
			if got, ok := discardHitAt(a.x, 23, 24, focus, 40); !ok || got != a.action {
				t.Fatalf("focus %d: discardHitAt(%d) = %q,%v, want %q", focus, a.x, got, ok, a.action)
			}
		}
		if _, ok := discardHitAt(areas[0].x, 22, 24, focus, 40); ok {
			t.Fatal("discard hit on non-status row should miss")
		}
	}
}

func TestPickerViewBoundedKeepsSelectionVisible(t *testing.T) {
	p := &picker{title: "Insert break", options: []pickerOption{
		{label: "Page break", value: "p"}, {label: "Next column", value: "cb"},
		{label: "One", value: "1c"}, {label: "Two", value: "2c"},
		{label: "Three", value: "3c"}, {label: "Four", value: "4c"},
	}}
	p.selected = 5
	view := ansi.Strip(p.view(testTheme(), 40, 3))
	lines := strings.Split(view, "\n")
	if len(lines) != 3 {
		t.Fatalf("bounded picker has %d lines, want 3:\n%s", len(lines), view)
	}
	if !strings.Contains(view, "Four") {
		t.Fatalf("selected option not visible in bounded picker:\n%s", view)
	}
	if strings.Contains(view, "Page break") {
		t.Fatalf("picker window should scroll past first option:\n%s", view)
	}
}

func TestNoteEditingQClearsDiscardWarning(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("unsaved")
	h.key("esc")
	if !h.m.discardWarning {
		t.Fatal("Esc should arm discard warning")
	}
	h.key("q")
	if h.m.discardWarning {
		t.Fatal("typing q in the editor should clear the discard warning")
	}
	if !strings.Contains(h.m.bodyInput.Value(), "q") {
		t.Fatal("q should be inserted as text")
	}
}

func TestNoteDiscardStatusMouse(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("unsaved")
	h.key("esc")
	if !h.m.discardWarning {
		t.Fatal("Esc should arm discard warning")
	}
	_, areas := discardButtons(0, h.m.width)
	h.send(mouseEvent{Action: mousePress, Button: mouseLeft, X: areas[1].x + 1, Y: h.m.height - 1})
	if !h.quit {
		t.Fatal("clicking Discard and close should close")
	}
}

func TestImageCropMouseUsesRenderedFieldRows(t *testing.T) {
	documentImageEnv(t, "")
	h := newImageHarness(t)
	h.send(tea.WindowSizeMsg{Width: 40, Height: 12})
	h.key("c")
	layout := h.m.formLayout()
	if len(layout.fields) != 4 {
		t.Fatalf("crop layout fields = %v", layout.fields)
	}
	// X and Y share one compact row; clicking Y must focus field 1, not 0.
	yRect := layout.fields[1]
	if yRect.y != layout.fields[0].y {
		t.Fatalf("compact X/Y rows differ: %v", layout.fields)
	}
	h.send(mouseEvent{Action: mousePress, Button: mouseLeft, X: yRect.x + 1, Y: yRect.y})
	if h.m.focus != 1 {
		t.Fatalf("clicking Y focused %d, want 1", h.m.focus)
	}
	// Validation error shifts later fields; the layout must follow.
	h.m.fields[2].SetValue("0")
	h.key("enter")
	if h.m.errField != 2 {
		t.Fatalf("expected Width validation error, got errField=%d err=%q", h.m.errField, h.m.err)
	}
	if lines := strings.Split(ansi.Strip(h.m.View().Content), "\n"); len(lines) > 12 {
		t.Fatalf("crop view at 40x12 has %d lines:\n%s", len(lines), h.m.View().Content)
	}
}

func TestImageMouseIgnoredWhilePending(t *testing.T) {
	documentImageEnv(t, "")
	h := newImageHarness(t)
	h.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	h.key("c")
	h.m.pending = true
	before := h.m.focus
	layout := h.m.formLayout()
	h.send(mouseEvent{Action: mousePress, Button: mouseLeft, X: layout.fields[1].x + 1, Y: layout.fields[1].y})
	if h.m.focus != before {
		t.Fatalf("pending mouse click changed focus to %d", h.m.focus)
	}
}

func TestPresentationHelpSuspendsDiscard(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.beginEdit()
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if !m.discardWarning {
		t.Fatal("Esc from Preview should arm discard warning")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF1})
	if !m.helpState.open {
		t.Fatal("F1 should open help while discard is armed")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.helpState.open || !m.discardWarning {
		t.Fatalf("Enter with help open should belong to help: help=%v warning=%v", m.helpState.open, m.discardWarning)
	}
}

func TestPDFPromptRowBudgets(t *testing.T) {
	pm := &presentationModel{pdfPrompt: promptPDF}
	pm.height = 24
	if got := pm.visibleLines(); got != 24-5-3 {
		t.Fatalf("presentation promptPDF visibleLines = %d", got)
	}
	pm.pdfPrompt = promptPDFOverwrite
	if got := pm.visibleLines(); got != 24-5-2 {
		t.Fatalf("presentation overwrite visibleLines = %d", got)
	}
	sm := &spreadsheetModel{pdfPrompt: promptPDF}
	sm.height = 24
	if got := sm.visibleRows(); got != 24-spreadsheetChromeLines-2 {
		t.Fatalf("spreadsheet prompt visibleRows = %d", got)
	}
}
