package tui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/document"
)

// clickButton sends a left press inside button idx of a renderButtons row
// drawn at (xOff, row), using the same layout buttonRowHit hit-tests.
func clickButton(t *testing.T, send func(tea.Msg), xOff, row int, labels []string, idx int) {
	t.Helper()
	x := xOff + 1
	for i := 0; i < idx; i++ {
		x += buttonWidth(labels[i]) + 1
	}
	send(mouseEvent{X: x, Y: row, Action: mousePress, Button: mouseLeft})
}

func TestPresentationPDFOverwriteClick(t *testing.T) {
	h := newHarness(t, artifact.PresentationKind)
	deck := h.m.deck
	output := filepath.Join(t.TempDir(), "slides.pdf")
	if err := os.WriteFile(output, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	openOverwrite := func() {
		t.Helper()
		h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
		deck.pdfInput.SetValue(output)
		h.key("enter")
		if deck.pdfPrompt != promptPDFOverwrite {
			t.Fatalf("missing overwrite confirmation, prompt=%v", deck.pdfPrompt)
		}
	}
	openOverwrite()
	clickButton(t, h.send, 2, 4, []string{"Cancel", "Overwrite"}, 0)
	if deck.pdfPrompt != promptNone {
		t.Fatalf("Cancel click should close prompt, got %v", deck.pdfPrompt)
	}
	if got, _ := os.ReadFile(output); string(got) != "existing" {
		t.Fatalf("Cancel click changed PDF: %q", got)
	}
	openOverwrite()
	clickButton(t, h.send, 2, 4, []string{"Cancel", "Overwrite"}, 1)
	if pdf, err := os.ReadFile(output); err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("Overwrite click should export: %v, %s", err, deck.errMessage)
	}
}

func TestNotePDFOverwriteClick(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	output := filepath.Join(t.TempDir(), "note.pdf")
	if err := os.WriteFile(output, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	h.m.pdfInput.SetValue(output)
	h.key("enter")
	if h.m.pdfPrompt != promptPDFOverwrite {
		t.Fatalf("missing overwrite confirmation, prompt=%v", h.m.pdfPrompt)
	}
	clickButton(t, h.send, 2, 4, []string{"Cancel", "Overwrite"}, 1)
	if pdf, err := os.ReadFile(output); err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("Overwrite click should export: %v", err)
	}
}

func TestSpreadsheetPDFOverwriteClick(t *testing.T) {
	h := newHarness(t, artifact.SpreadsheetKind)
	m := h.m.sheet
	output := filepath.Join(t.TempDir(), "sheet.pdf")
	if err := os.WriteFile(output, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m.pdfInput.SetValue(output)
	h.key("enter")
	if m.pdfPrompt != promptPDFOverwrite {
		t.Fatalf("missing overwrite confirmation, prompt=%v", m.pdfPrompt)
	}
	clickButton(t, h.send, 2, 5, []string{"Cancel", "Overwrite"}, 0)
	if m.pdfPrompt != promptNone {
		t.Fatalf("Cancel click should close prompt, got %v", m.pdfPrompt)
	}
	if got, _ := os.ReadFile(output); string(got) != "existing" {
		t.Fatalf("Cancel click changed PDF: %q", got)
	}
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m.pdfInput.SetValue(output)
	h.key("enter")
	if m.pdfPrompt != promptPDFOverwrite {
		t.Fatalf("missing overwrite confirmation on reopen, prompt=%v", m.pdfPrompt)
	}
	clickButton(t, h.send, 2, 5, []string{"Cancel", "Overwrite"}, 1)
	if pdf, err := os.ReadFile(output); err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("Overwrite click should export: %v, %s", err, m.errMessage)
	}
}

func TestDocumentPDFOverwriteClickAndHeaderTabs(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{Body: "# Clickable"})
	s := h.m.documents
	output := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(output, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	s.promptInput.SetValue(output)
	h.key("enter")
	if s.prompt != promptPDFOverwrite {
		t.Fatalf("missing overwrite confirmation, prompt=%v", s.prompt)
	}
	clickButton(t, h.send, 2, toolbarTop+s.toolbarRows()+2, []string{"Cancel", "Overwrite"}, 0)
	if s.prompt != promptNone {
		t.Fatalf("Cancel click should close prompt, got %v", s.prompt)
	}
	if got, _ := os.ReadFile(output); string(got) != "existing" {
		t.Fatalf("Cancel click changed PDF: %q", got)
	}
	clickHeaderTab := func(label string) {
		t.Helper()
		line := ansi.Strip(strings.Split(h.m.View().Content, "\n")[0])
		idx := strings.Index(line, label)
		if idx < 0 {
			t.Fatalf("tab label %q not in header %q", label, line)
		}
		h.send(mouseEvent{X: ansi.StringWidth(line[:idx]), Y: 0, Action: mousePress, Button: mouseLeft})
	}
	clickHeaderTab("Preview")
	if !s.reading {
		t.Fatal("Preview tab click should switch to Preview")
	}
	clickHeaderTab("Edit")
	if s.reading {
		t.Fatal("Edit tab click should switch back to Edit")
	}
}

// clickStripButton clicks the strip button whose label contains label in
// the rendered second row of view.
func clickStripButton(t *testing.T, send func(tea.Msg), view, label string) {
	t.Helper()
	lines := strings.Split(ansi.Strip(view), "\n")
	if len(lines) < 2 {
		t.Fatalf("view has no strip row:\n%s", view)
	}
	idx := strings.Index(lines[1], label)
	if idx < 0 {
		t.Fatalf("strip label %q not in strip %q", label, lines[1])
	}
	send(mouseEvent{X: ansi.StringWidth(lines[1][:idx]) + 1, Y: 1, Action: mousePress, Button: mouseLeft})
}

func TestStripButtonsAreClickable(t *testing.T) {
	t.Run("note", func(t *testing.T) {
		h := newHarness(t, artifact.NoteKind)
		clickStripButton(t, h.send, h.m.View().Content, "F5 Preview")
		if !h.m.previewing {
			t.Fatal("F5 Preview strip button should switch to Preview")
		}
	})
	t.Run("presentation", func(t *testing.T) {
		h := newHarness(t, artifact.PresentationKind)
		clickStripButton(t, h.send, h.m.View().Content, "F5 Edit")
		if !h.m.deck.editing {
			t.Fatal("F5 Edit strip button should switch to the editor")
		}
	})
	t.Run("spreadsheet", func(t *testing.T) {
		h := newHarness(t, artifact.SpreadsheetKind)
		clickStripButton(t, h.send, h.m.View().Content, "F1 help")
		if !h.m.sheet.helpState.open {
			t.Fatal("F1 help strip button should open the help overlay")
		}
	})
	t.Run("document", func(t *testing.T) {
		h := newDocumentHarness(t, document.Draft{Body: "# Strip"})
		clickStripButton(t, h.send, h.m.View().Content, "Ctrl+P PDF")
		if h.m.documents.prompt != promptPDF {
			t.Fatalf("Ctrl+P PDF strip button should open the PDF prompt, prompt=%v", h.m.documents.prompt)
		}
	})
	t.Run("image", func(t *testing.T) {
		h := newImageHarness(t)
		clickStripButton(t, h.send, h.m.viewContent(), "c crop")
		if h.m.prompt != imageCrop {
			t.Fatalf("c crop strip button should open the crop form, prompt=%v", h.m.prompt)
		}
	})
}

func TestRecoveryButtonsClick(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.m.stage = stageRecovery
	h.m.opened.draft.UpdatedAt = time.Now().UTC()
	clickButton(t, h.send, 0, 6, []string{"Recover draft", "Discard draft", "Quit"}, 2)
	if !h.quit {
		t.Fatal("Quit button click should quit")
	}
}

func TestImageCropCancelClick(t *testing.T) {
	h := newImageHarness(t)
	m := h.m
	h.key("c")
	if m.prompt != imageCrop {
		t.Fatalf("crop form not opened: %v", m.prompt)
	}
	clickButton(t, h.send, 2, 3+len(m.formLines()), []string{"Cancel", "Apply"}, 0)
	if m.prompt == imageCrop {
		t.Fatal("Cancel button click should close the crop form")
	}
}
