package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/spreadsheet"
	"github.com/ramjac/parchment/internal/tui/editor"
)

func TestPresentationDiscardRestoresWorkbookBaseline(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.editing = true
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

	// Esc twice: first shows the discard warning, second discards.
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if !m.discardWarning {
		t.Fatal("first esc did not raise the discard warning")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.editing {
		t.Fatal("second esc did not leave the editor")
	}
	if m.workbookDirty {
		t.Fatal("workbookDirty should be false after discarding")
	}
	if m.dirty() {
		t.Fatal("discarded edit should report clean")
	}
	if !m.workbook.Equal(m.item.Workbook) {
		t.Fatal("workbook was not restored to the saved item after discard")
	}
	if _, err := spreadsheet.SheetIndexByID(m.workbook, embeddedSheetID); err == nil {
		t.Fatal("discarded embedded sheet is still present in the workbook")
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
