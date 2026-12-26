package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/tui/editor"
)

func presentationHeaderLine(t *testing.T, m *presentationModel) string {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	if len(lines) == 0 {
		t.Fatal("empty view")
	}
	return lines[0]
}

func clickPresentationTab(t *testing.T, m *presentationModel, label string) {
	t.Helper()
	line := presentationHeaderLine(t, m)
	idx := strings.Index(line, label)
	x := ansi.StringWidth(line[:idx])
	if idx < 0 {
		t.Fatalf("tab label %q not in header %q", label, presentationHeaderLine(t, m))
	}
	drivePresentation(t, m, mouseEvent{X: x, Y: 0, Action: mousePress, Button: mouseLeft})
}

func TestPresentationTabSwitchRetainsUnsavedEdits(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("n")) // slide 1
	drivePresentation(t, m, sheetKey("e"))
	if !m.editing {
		t.Fatal("e did not open Edit")
	}
	m.editor.SetCursorAtRow(editor.Point{Line: slideSourceLine(m.item.Source, 1) + 1, Col: 1}, 0)
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'X', Text: "X"})
	before := m.editor.Cursor
	if !m.dirty() {
		t.Fatal("expected unsaved edits")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if m.editing || !m.dirty() || m.page != 1 {
		t.Fatalf("F5 to Preview lost state: editing=%v dirty=%v page=%d", m.editing, m.dirty(), m.page)
	}
	if !strings.Contains(m.editor.Value(), "X") {
		t.Fatal("F5 to Preview discarded the draft")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if !m.editing || m.editor.Cursor != before || !strings.Contains(m.editor.Value(), "X") {
		t.Fatalf("return to Edit lost state: editing=%v cursor=%v want %v value=%q",
			m.editing, m.editor.Cursor, before, m.editor.Value())
	}
}

func TestPresentationTabMouseClickSwitches(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	if !strings.Contains(presentationHeaderLine(t, m), "Edit [Preview]") {
		t.Fatalf("Preview not marked current: %q", presentationHeaderLine(t, m))
	}
	clickPresentationTab(t, m, "Edit")
	if !m.editing {
		t.Fatal("clicking Edit did not switch tabs")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'X', Text: "X"})
	clickPresentationTab(t, m, "Preview")
	if m.editing || !m.dirty() || !strings.Contains(m.editor.Value(), "X") {
		t.Fatalf("clicking Preview lost the draft: editing=%v dirty=%v", m.editing, m.dirty())
	}
	clickPresentationTab(t, m, "Edit")
	if !m.editing || !strings.Contains(m.editor.Value(), "X") {
		t.Fatal("clicking Edit did not restore the draft")
	}
}

func TestPresentationQConfirmsCloseWhenDirty(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("e"))
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'X', Text: "X"})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	last := drivePresentation(t, m, sheetKey("q"))
	if _, quit := last.(tea.QuitMsg); quit || !m.discardWarning {
		t.Fatalf("first q in dirty Preview should confirm, not quit: quit=%v warning=%v", quit, m.discardWarning)
	}
	last = drivePresentation(t, m, sheetKey("q"))
	if _, quit := last.(tea.QuitMsg); !quit {
		t.Fatal("second q did not close from Preview")
	}
}

func TestPresentationCleanQQuits(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	last := drivePresentation(t, m, sheetKey("q"))
	if _, quit := last.(tea.QuitMsg); !quit {
		t.Fatal("q in clean Preview did not quit")
	}
}

func TestPresentationRecoveredDraftOpensInEditAndRetainsEdits(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	draft := m.item.Source + "\nRecovered edit\n"
	m.restoreDraft(draft, m.item.Workbook)
	if !m.editing || !m.dirty() {
		t.Fatalf("recovered draft should open in Edit, dirty: editing=%v dirty=%v", m.editing, m.dirty())
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if m.editing || !m.dirty() || m.editor.Value() != draft {
		t.Fatalf("tab switch lost the recovered draft: editing=%v dirty=%v", m.editing, m.dirty())
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if !m.editing || m.editor.Value() != draft {
		t.Fatal("return to Edit lost the recovered draft")
	}
}

func TestPresentationTabsNarrowTerminal(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, tea.WindowSizeMsg{Width: 40, Height: 10})
	header := presentationHeaderLine(t, m)
	if !strings.Contains(header, "Edit [Preview]") || ansi.StringWidth(header) > 40 {
		t.Fatalf("narrow header lost tabs: %q width=%d", header, ansi.StringWidth(header))
	}
	clickPresentationTab(t, m, "Edit")
	if !m.editing {
		t.Fatal("tab click failed on a narrow terminal")
	}
	if header := presentationHeaderLine(t, m); !strings.Contains(header, "[Edit] Preview") || ansi.StringWidth(header) > 40 {
		t.Fatalf("narrow Edit header lost tabs: %q width=%d", header, ansi.StringWidth(header))
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if m.editing {
		t.Fatal("F5 did not return to Preview on a narrow terminal")
	}
}

func TestPresentationSavedFileActionsBlockedWhileDirty(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("e"))
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'X', Text: "X"})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	for _, key := range []string{"r", "f", "u"} {
		drivePresentation(t, m, sheetKey(key))
		if m.pending || !strings.Contains(m.status, "Unsaved changes") {
			t.Fatalf("%q was not blocked while dirty: pending=%v status=%q", key, m.pending, m.status)
		}
	}
}
