package editor

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/notetext"
)

func TestContentEqualsSavedAfterReversibleEdit(t *testing.T) {
	ed := New()
	ed.SetValue("hello")
	ed.MarkContentSaved()
	if !ed.ContentEqualsSaved() {
		t.Fatal("saved buffer should report clean")
	}

	ed.InsertRune('x')
	if ed.ContentEqualsSaved() {
		t.Fatal("buffer with an extra rune should report dirty")
	}
	ed.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if !ed.ContentEqualsSaved() {
		t.Fatalf("removing the extra rune should restore the saved content; value = %q", ed.Value())
	}
	if ed.Value() != "hello" {
		t.Fatalf("Value() = %q, want %q", ed.Value(), "hello")
	}
}

func TestContentEqualsSavedDeleteKey(t *testing.T) {
	ed := New()
	ed.SetValue("hello")
	ed.MarkContentSaved()
	ed.Cursor = Point{Line: 0, Col: 5}
	ed.InsertRune('x')
	if ed.ContentEqualsSaved() {
		t.Fatal("buffer with an extra rune should report dirty")
	}
	ed.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	ed.Update(tea.KeyPressMsg{Code: tea.KeyDelete})
	if !ed.ContentEqualsSaved() {
		t.Fatalf("deleting the extra rune should restore the saved content; value = %q", ed.Value())
	}
	if ed.Value() != "hello" {
		t.Fatalf("Value() = %q, want %q", ed.Value(), "hello")
	}
}

func TestContentEqualsSavedSplitAndJoinLine(t *testing.T) {
	ed := New()
	ed.SetValue("ab\ncd")
	ed.MarkContentSaved()
	ed.Cursor = Point{Line: 0, Col: 2}
	ed.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(ed.Lines) != 3 || ed.ContentEqualsSaved() {
		t.Fatalf("splitting a line should report dirty; lines = %q", ed.Value())
	}
	ed.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if !ed.ContentEqualsSaved() {
		t.Fatalf("joining the line back should restore the saved content; value = %q", ed.Value())
	}
	if ed.Value() != "ab\ncd" {
		t.Fatalf("Value() = %q, want %q", ed.Value(), "ab\ncd")
	}
}

func TestContentEqualsSavedSelectionEditRevert(t *testing.T) {
	ed := New()
	ed.SetValue("hello")
	ed.MarkContentSaved()
	ed.InsertString("abc")
	if ed.ContentEqualsSaved() {
		t.Fatal("buffer with an inserted block should report dirty")
	}
	ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
	ed.Cursor = Point{Line: 0, Col: 3}
	ed.DeleteSelection()
	if !ed.ContentEqualsSaved() {
		t.Fatalf("deleting the inserted block should restore the saved content; value = %q", ed.Value())
	}
	if ed.Value() != "hello" {
		t.Fatalf("Value() = %q, want %q", ed.Value(), "hello")
	}
}

func TestContentEqualsSavedUndoRedo(t *testing.T) {
	ed := New()
	ed.SetValue("one")
	ed.MarkContentSaved()
	ed.InsertRune('2')
	if ed.ContentEqualsSaved() {
		t.Fatal("edited buffer should report dirty")
	}
	if !ed.Undo() {
		t.Fatal("Undo() returned false")
	}
	if !ed.ContentEqualsSaved() {
		t.Fatalf("undo back to the saved text should report clean; value = %q", ed.Value())
	}
	if !ed.Redo() {
		t.Fatal("Redo() returned false")
	}
	if ed.ContentEqualsSaved() {
		t.Fatal("redo away from the saved text should report dirty")
	}
	if !ed.Undo() {
		t.Fatal("second Undo() returned false")
	}
	if !ed.ContentEqualsSaved() {
		t.Fatal("undo back to the saved text should report clean again")
	}
}

func TestSetSavedBaselineEqualsAndDiffers(t *testing.T) {
	ed := New()
	ed.SetValue("draft text")
	ed.SetSavedBaseline(notetext.Document{Text: "other text"})
	if ed.ContentEqualsSaved() {
		t.Fatal("buffer differing from the baseline should report dirty")
	}
	ed.SetSavedBaseline(notetext.Document{Text: "draft text"})
	if !ed.ContentEqualsSaved() {
		t.Fatal("buffer matching the baseline should report clean")
	}
}

func TestSetValueInvalidatesSavedBaseline(t *testing.T) {
	ed := New()
	ed.SetValue("abc")
	ed.MarkContentSaved()
	ed.SetValue("abc")
	if ed.ContentEqualsSaved() {
		t.Fatal("SetValue must invalidate the saved baseline until re-marked")
	}
	ed.MarkContentSaved()
	if !ed.ContentEqualsSaved() {
		t.Fatal("re-marked buffer should report clean")
	}
}

func TestContentEqualsSavedLineReorderStaysDirty(t *testing.T) {
	ed := New()
	ed.SetValue("alpha\nbeta")
	ed.MarkContentSaved()
	ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
	ed.Cursor = Point{Line: 1, Col: 4}
	ed.DeleteSelection()
	ed.InsertString("beta\nalpha")
	if ed.Value() != "beta\nalpha" {
		t.Fatalf("Value() = %q, want %q", ed.Value(), "beta\nalpha")
	}
	if ed.ContentEqualsSaved() {
		t.Fatal("reordered lines (same content, different order) must report dirty")
	}
}

func TestBaselineFingerprintIsEndingSensitive(t *testing.T) {
	crlf := baselineFingerprint(notetext.Document{
		Text: "one\ntwo", Endings: []notetext.Ending{notetext.CRLF},
	})
	lf := baselineFingerprint(notetext.Document{
		Text: "one\ntwo", Endings: []notetext.Ending{notetext.LF},
	})
	if crlf == lf {
		t.Fatal("CRLF and LF variants of the same text must not fingerprint equal")
	}
	same := baselineFingerprint(notetext.Document{
		Text: "one\ntwo", Endings: []notetext.Ending{notetext.CRLF},
	})
	if crlf != same {
		t.Fatal("identical documents must fingerprint equal")
	}
}

func TestContentEqualsSavedWithPreservedEndings(t *testing.T) {
	ed := New()
	if err := ed.SetDocument(notetext.Document{
		Text: "one\ntwo", Endings: []notetext.Ending{notetext.CRLF},
	}); err != nil {
		t.Fatal(err)
	}
	ed.MarkContentSaved()
	if !ed.ContentEqualsSaved() {
		t.Fatal("loaded document should report clean")
	}
	ed.InsertRune('x')
	if ed.ContentEqualsSaved() {
		t.Fatal("edited buffer should report dirty")
	}
	ed.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if !ed.ContentEqualsSaved() {
		t.Fatalf("reverted edit should report clean; value = %q endings = %v", ed.Value(), ed.endings)
	}
	if got, err := ed.Source(); err != nil || got != "one\r\ntwo" {
		t.Fatalf("Source() = %q, %v; want %q", got, err, "one\r\ntwo")
	}
}
