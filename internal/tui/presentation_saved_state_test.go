package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/spreadsheet"
	"github.com/ramjac/parchment/internal/tui/editor"
)

func TestPresentationTabSwitchRetainsWorkbookEdits(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.editing, m.editLoaded = true, true
	m.editor.SetValue(m.item.Source)
	noteLine := -1
	for index, line := range m.editor.Lines {
		if strings.HasPrefix(string(line), ": ") {
			noteLine = index
			break
		}
	}
	if noteLine < 0 {
		t.Fatal("presentation fixture has no speaker note")
	}
	m.editor.SetCursorAtRow(editor.Point{Line: noteLine, Col: 2}, 0)
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl | tea.ModShift})
	if m.embeddedEditor == nil || !m.embeddedNotes {
		t.Fatal("embedded editor did not open in speaker-note context")
	}
	embeddedSheetID := m.embeddedEditor.book.Sheets[m.embeddedEditor.sheet].ID
	if !m.embeddedEditor.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
		return spreadsheet.SetCellInBook(book, spreadsheet.SetCellOptions{
			Sheet: "Sheet", Row: 1, Column: 1, Cell: spreadsheet.Cell{Value: "North"},
		})
	}) {
		t.Fatalf("edit embedded sheet: %s", m.embeddedEditor.errMessage)
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.embeddedEditor != nil {
		t.Fatal("embedded commit did not return to presentation editor")
	}
	if !m.dirty() {
		t.Fatal("expected dirty = true after committing an embedded sheet")
	}

	// Esc switches to Preview, retaining the workbook draft; Esc again
	// asks for close confirmation instead of discarding.
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.editing || !m.workbookDirty || !m.dirty() {
		t.Fatalf("tab switch lost workbook edits: editing=%v workbookDirty=%v dirty=%v", m.editing, m.workbookDirty, m.dirty())
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if !m.discardWarning {
		t.Fatal("Esc in Preview did not ask for close confirmation")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if !m.editing || !m.workbookDirty {
		t.Fatal("returning to Edit lost the workbook draft")
	}
	if _, err := spreadsheet.SheetIndexByID(m.workbook, embeddedSheetID); err != nil {
		t.Fatal("embedded sheet missing from the retained workbook draft")
	}
}

func TestPresentationRestoreDraftOfUnchangedContentIsClean(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.restoreDraft(m.item.Source, m.item.Workbook)
	if m.workbookDirty {
		t.Fatal("workbook should not be dirty when the draft matches the saved item")
	}
	if !m.editor.ContentEqualsSaved() {
		t.Fatal("editor baseline should match the saved source after restoring an unchanged draft")
	}
	if m.dirty() {
		t.Fatal("restoring an unchanged draft should report clean")
	}
}

func TestPresentationHistoryUndoWhileEditingRebaselinesEditor(t *testing.T) {
	m, service, _ := newPresentationTestModel(t)
	rewritten, err := service.UpdateContent(context.Background(), m.item, m.item.Source+"\nEXTRA", m.item.Workbook)
	if err != nil {
		t.Fatal(err)
	}
	m.setItem(rewritten)
	m.beginEdit()
	if m.dirty() {
		t.Fatal("expected dirty = false right after beginEdit")
	}

	drivePresentation(t, m, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	if m.errMessage != "" {
		t.Fatalf("history failed: %s", m.errMessage)
	}
	if m.editor.ContentEqualsSaved() {
		t.Fatal("editor text differs from the file after history undo; the baseline must be re-measured")
	}
	if !m.dirty() {
		t.Fatal("editor should report dirty while the file was rewound out from under it")
	}
}
