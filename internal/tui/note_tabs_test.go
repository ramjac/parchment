package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/tui/editor"
)

// noteHeaderLine returns the first rendered line with styles stripped.
func noteHeaderLine(t *testing.T, h *harness) string {
	t.Helper()
	lines := strings.Split(ansi.Strip(h.m.View().Content), "\n")
	if len(lines) == 0 {
		t.Fatal("empty view")
	}
	return lines[0]
}

func clickNoteTab(t *testing.T, h *harness, label string) {
	t.Helper()
	line := noteHeaderLine(t, h)
	idx := strings.Index(line, label)
	x := ansi.StringWidth(line[:idx])
	if idx < 0 {
		t.Fatalf("tab label %q not in header %q", label, noteHeaderLine(t, h))
	}
	h.send(mouseEvent{X: x, Y: 0, Action: mousePress, Button: mouseLeft})
}

func TestNoteTabSwitchPreservesEditorState(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.m.bodyInput.SetValue("# Title\n\nfirst line\nsecond line")
	h.typeText("DraftWord")
	h.m.bodyInput.SetCursorAtRow(editor.Point{Line: 2, Col: 3}, 0)
	before := h.m.bodyInput.Cursor
	if !h.m.dirty() {
		t.Fatal("expected unsaved edits")
	}
	h.key("f5")
	if !h.m.previewing || !strings.Contains(h.m.previewContent, "DraftWord") {
		t.Fatalf("Preview did not show the unsaved draft: previewing=%v", h.m.previewing)
	}
	if !h.m.dirty() {
		t.Fatal("Preview lost the unsaved-changes state")
	}
	h.key("f5")
	if h.m.previewing || h.m.bodyInput.Cursor != before || !strings.Contains(h.m.bodyInput.Value(), "DraftWord") {
		t.Fatalf("return to Edit lost state: previewing=%v cursor=%v want %v value=%q",
			h.m.previewing, h.m.bodyInput.Cursor, before, h.m.bodyInput.Value())
	}
}

func TestNoteTabMouseClickSwitches(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.m.bodyInput.SetValue("Body text")
	if !strings.Contains(noteHeaderLine(t, h), "[Edit] Preview") {
		t.Fatalf("Edit tab not marked current: %q", noteHeaderLine(t, h))
	}
	clickNoteTab(t, h, "Preview")
	if !h.m.previewing {
		t.Fatal("clicking Preview did not switch tabs")
	}
	if !strings.Contains(noteHeaderLine(t, h), "Edit [Preview]") {
		t.Fatalf("Preview tab not marked current: %q", noteHeaderLine(t, h))
	}
	clickNoteTab(t, h, "Edit")
	if h.m.previewing {
		t.Fatal("clicking Edit did not switch tabs")
	}
}

func TestNotePreviewQConfirmsCloseWhenDirty(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("Unsaved")
	h.key("f5")
	h.key("q")
	if h.quit || !h.m.discardWarning || !h.m.previewing {
		t.Fatalf("first q in dirty Preview should confirm, not close: quit=%v warning=%v previewing=%v", h.quit, h.m.discardWarning, h.m.previewing)
	}
	if !strings.Contains(h.m.status, "Unsaved changes") {
		t.Fatalf("close confirmation missing: %q", h.m.status)
	}
	h.key("q")
	if !h.quit {
		t.Fatal("second q did not close from Preview")
	}
}

func TestNotePreviewCleanQQuits(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.key("f5")
	h.key("q")
	if !h.quit {
		t.Fatal("q in clean Preview did not quit")
	}
}

func TestNotePreviewEscReturnsToEdit(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("Unsaved")
	h.key("f5")
	h.key("esc")
	if h.m.previewing || h.quit {
		t.Fatalf("Esc should return to Edit, not close: previewing=%v quit=%v", h.m.previewing, h.quit)
	}
	if !h.m.dirty() {
		t.Fatal("Esc from Preview discarded unsaved edits")
	}
}

func TestNoteTabsNarrowTerminal(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.send(tea.WindowSizeMsg{Width: 40, Height: 10})
	header := noteHeaderLine(t, h)
	if !strings.Contains(header, "[Edit] Preview") || ansi.StringWidth(header) > 40 {
		t.Fatalf("narrow header lost tabs: %q width=%d", header, ansi.StringWidth(header))
	}
	clickNoteTab(t, h, "Preview")
	if !h.m.previewing {
		t.Fatal("tab click failed on a narrow terminal")
	}
	if header := noteHeaderLine(t, h); !strings.Contains(header, "Edit [Preview]") || ansi.StringWidth(header) > 40 {
		t.Fatalf("narrow Preview header lost tabs: %q width=%d", header, ansi.StringWidth(header))
	}
	h.key("f5")
	if h.m.previewing {
		t.Fatal("F5 did not return to Edit on a narrow terminal")
	}
}
