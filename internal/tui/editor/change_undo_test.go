package editor

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/notetext"
)

func TestChangeUndoRestoresEndingsAndSelection(t *testing.T) {
	ed := New()
	if err := ed.SetDocument(notetext.Document{Text: "one\ntwo", Endings: []notetext.Ending{notetext.CRLF}}); err != nil {
		t.Fatal(err)
	}
	ed.MarkContentSaved()
	ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
	ed.Cursor = Point{Line: 0, Col: 3}
	ed.InsertString("X")
	if got, _ := ed.Source(); got != "X\r\ntwo" {
		t.Fatalf("Source() = %q, want %q", got, "X\r\ntwo")
	}
	if !ed.Undo() {
		t.Fatal("Undo() returned false")
	}
	if got, _ := ed.Source(); got != "one\r\ntwo" {
		t.Fatalf("undo Source() = %q, want %q", got, "one\r\ntwo")
	}
	if !ed.Selection.Active || ed.Selection.Anchor != (Point{Line: 0, Col: 0}) || ed.Cursor != (Point{Line: 0, Col: 3}) {
		t.Fatalf("undo did not restore selection: %+v cursor=%+v", ed.Selection, ed.Cursor)
	}
	if !ed.ContentEqualsSaved() {
		t.Fatal("undo to saved revision should report clean")
	}
	if !ed.Redo() {
		t.Fatal("Redo() returned false")
	}
	if got, _ := ed.Source(); got != "X\r\ntwo" {
		t.Fatalf("redo Source() = %q, want %q", got, "X\r\ntwo")
	}
}

func TestChangeUndoRedoClearedByNewEdit(t *testing.T) {
	ed := New()
	ed.SetValue("a")
	ed.Cursor = Point{Line: 0, Col: 1}
	ed.InsertRune('b')
	ed.Undo()
	if !ed.CanRedo() {
		t.Fatal("redo should be available after undo")
	}
	ed.InsertRune('c')
	if ed.CanRedo() || ed.Value() != "ac" {
		t.Fatalf("new edit did not clear redo: value=%q canRedo=%v", ed.Value(), ed.CanRedo())
	}
}

func TestChangeUndoBoundedByEntryCount(t *testing.T) {
	ed := NewWithUndoLimit(3)
	ed.SetValue("")
	for _, r := range "abcdef" {
		ed.Cursor = Point{Line: 0, Col: len(ed.Lines[0])}
		ed.InsertString(" " + string(r))
	}
	if len(ed.undoStack) != 3 {
		t.Fatalf("undoStack = %d entries, want 3", len(ed.undoStack))
	}
	// The oldest edits are gone: undoing all remaining entries cannot reach "".
	for ed.Undo() {
	}
	if ed.Value() == "" {
		t.Fatal("bounded history unexpectedly retained the initial state")
	}
}

func TestChangeUndoHistoryByteBudget(t *testing.T) {
	ed := NewWithUndoLimit(200)
	chunk := strings.Repeat("x", 1<<20)
	pushes := 0
	for i := 0; i < 12; i++ {
		ed.Cursor = Point{Line: 0, Col: len(ed.Lines[0])}
		ed.InsertString(chunk)
		pushes++
		ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
		ed.Cursor = Point{Line: 0, Col: len(ed.Lines[0])}
		ed.DeleteSelection()
		pushes++
	}
	if len(ed.undoStack) >= pushes || ed.historyBytes > maxHistoryBytes+(1<<20)+len(chunk) {
		t.Fatalf("history not byte-bounded: entries=%d/%d bytes=%d", len(ed.undoStack), pushes, ed.historyBytes)
	}
}

func TestByteCountStaysInSyncAfterEditsAndUndo(t *testing.T) {
	ed := New()
	ed.SetValue("hello\nwörld")
	ops := []func(){
		func() { ed.Cursor = Point{Line: 0, Col: 5}; ed.InsertRune('!') },
		func() { ed.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) },
		func() { ed.Update(tea.KeyPressMsg{Code: tea.KeyBackspace}) },
		func() { ed.Cursor = Point{Line: 1, Col: 0}; ed.InsertString("x\ny") },
		func() { ed.Undo() },
		func() { ed.Redo() },
		func() { ed.Undo() },
	}
	for i, op := range ops {
		op()
		if ed.byteCount != len(ed.Value()) {
			t.Fatalf("after op %d: byteCount=%d, len(Value())=%d", i, ed.byteCount, len(ed.Value()))
		}
	}
}

func TestInsertionAtLimitUsesSelectionSize(t *testing.T) {
	ed := New()
	if err := ed.SetDocument(notetext.Split(strings.Repeat("x", notetext.MaxText))); err != nil {
		t.Fatal(err)
	}
	ed.InsertString("z")
	if ed.TakeInputError() == nil || ed.CanUndo() {
		t.Fatal("insertion beyond limit without selection should be refused")
	}
	ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
	ed.Cursor = Point{Line: 0, Col: len(ed.Lines[0])}
	ed.InsertString("y")
	if ed.TakeInputError() != nil || ed.Value() != "y" {
		t.Fatalf("replacing the whole selection at the limit should succeed: err=%v value=%q", ed.TakeInputError(), ed.Value())
	}
}

func TestOverLimitLineCountRefusedWithoutChange(t *testing.T) {
	ed := New()
	if err := ed.SetDocument(notetext.Split(strings.Repeat("\n", notetext.MaxLines-1))); err != nil {
		t.Fatal(err)
	}
	before := ed.Value()
	ed.InsertString("\n")
	if ed.Value() != before || ed.TakeInputError() == nil || ed.CanUndo() {
		t.Fatal("line-limit insertion changed the buffer")
	}
}
