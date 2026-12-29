package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

// Chart form: visible choices at a narrow size, validation focuses the
// first invalid field, and b/l accelerators still work.
func TestControlsChartFormNarrowAndValidation(t *testing.T) {
	m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{
		{{Value: "Month"}, {Value: "Sales"}},
		{{Value: "Jan"}, {Value: "2"}},
	})
	m.theme = resolveTheme(config.Theme{Mode: "dark"})
	driveSheet(t, m, tea.WindowSizeMsg{Width: 35, Height: 12})
	m.column = 2
	driveSheet(t, m, sheetKey("g"))
	m.charts.fields[2].SetValue("A1:B3")
	m.charts.draft.Header, m.charts.draft.Labels = true, false
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"[ Bar ]", "[ Line ]", "● On", "○ Off"} {
		if !strings.Contains(view, want) {
			t.Fatalf("narrow chart form missing %q:\n%s", want, view)
		}
	}
	driveSheet(t, m, sheetKey("l"))
	if m.charts.draft.Type != "line" {
		t.Fatalf("l accelerator set type %q", m.charts.draft.Type)
	}
	m.charts.fields[2].SetValue("not-a-range")
	_, _ = m.Update(sheetKey("ctrl+s"))
	if m.charts.stage != 2 || m.charts.formInvalid != 2 || m.errMessage == "" {
		t.Fatalf("invalid range: stage=%d invalid=%d err=%q", m.charts.stage, m.charts.formInvalid, m.errMessage)
	}
}

func TestControlsBreakAndPagePickers(t *testing.T) {
	h := newDocumentHarness(t, document.Draft{})
	s := h.m.documents
	s.act("break")
	view := ansi.Strip(h.m.View().Content)
	for _, want := range []string{"Insert break", "Page break (p)", "Next column (cb)", "Continuous break, 2 columns (2c)"} {
		if !strings.Contains(view, want) {
			t.Fatalf("break picker missing %q:\n%s", want, view)
		}
	}
	h.key("down")
	h.key("down")
	h.key("down")
	h.key("enter")
	if !strings.Contains(s.body.Value(), document.SectionBreakMarkup(2, true)) {
		t.Fatalf("picker did not insert 2-column break: %q", s.body.Value())
	}
	s.act("size")
	view = ansi.Strip(h.m.View().Content)
	for _, want := range []string{"Page size", "Letter", "A4", "Legal"} {
		if !strings.Contains(view, want) {
			t.Fatalf("page picker missing %q:\n%s", want, view)
		}
	}
	h.key("a")
	if s.layout.PageSize != document.PageA4 {
		t.Fatalf("a accelerator set page size %q", s.layout.PageSize)
	}
}

// PDF prompts: visible buttons, Tab focus, and the overwrite confirm.
func TestControlsPDFPromptButtons(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	view := ansi.Strip(h.m.View().Content)
	if !strings.Contains(view, "[ Export ]") || !strings.Contains(view, "[ Cancel ]") {
		t.Fatalf("PDF prompt missing buttons:\n%s", view)
	}
	h.key("tab")
	if h.m.pdfFocus != 0 {
		t.Fatalf("Tab should focus Export, got %d", h.m.pdfFocus)
	}
	h.key("tab")
	if h.m.pdfFocus != 1 {
		t.Fatalf("second Tab should focus Cancel, got %d", h.m.pdfFocus)
	}
	h.key("enter")
	if h.m.pdfPrompt != promptNone || h.m.status != "PDF export cancelled" {
		t.Fatalf("Cancel button: prompt=%v status=%q", h.m.pdfPrompt, h.m.status)
	}
	output := filepath.Join(t.TempDir(), "note.pdf")
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	h.m.pdfInput.SetValue(output)
	h.key("enter")
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	h.key("enter")
	if h.m.pdfPrompt != promptPDFOverwrite {
		t.Fatalf("expected overwrite prompt, got %v", h.m.pdfPrompt)
	}
	view = ansi.Strip(h.m.View().Content)
	if !strings.Contains(view, "[ Overwrite ]") {
		t.Fatalf("overwrite confirm missing button:\n%s", view)
	}
	h.key("tab")
	h.key("enter")
	if h.m.pdfPrompt != promptNone {
		t.Fatalf("overwrite button did not export: prompt=%v", h.m.pdfPrompt)
	}
}

// Image crop: field-specific validation focuses the invalid field and the
// error is drawn beside it; the form also shows Apply/Cancel buttons.
func TestControlsImageCropValidation(t *testing.T) {
	h := newImageHarness(t)
	m := h.m
	h.send(tea.WindowSizeMsg{Width: 40, Height: 12})
	h.key("c")
	if m.prompt != imageCrop {
		t.Fatalf("crop form not opened: %v", m.prompt)
	}
	m.fields[2].SetValue("0")
	h.key("enter")
	if m.errField != 2 || m.focus != 2 || m.err == "" {
		t.Fatalf("crop validation: errField=%d focus=%d err=%q", m.errField, m.focus, m.err)
	}
	view := ansi.Strip(m.viewContent())
	if !strings.Contains(view, "! Width must be a whole number") || !strings.Contains(view, "[ Apply ]") {
		t.Fatalf("crop validation not drawn beside field:\n%s", view)
	}
}

func TestControlsRecoveryButtons(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.m.stage = stageRecovery
	h.m.opened.draft.UpdatedAt = time.Now().UTC()
	view := ansi.Strip(h.m.View().Content)
	for _, want := range []string{"[ Recover draft ]", "[ Discard draft ]", "[ Quit ]"} {
		if !strings.Contains(view, want) {
			t.Fatalf("recovery view missing %q:\n%s", want, view)
		}
	}
	h.m.updateRecoveryKey("down")
	if h.m.recoveryFocus != 1 {
		t.Fatalf("down should focus Discard draft, got %d", h.m.recoveryFocus)
	}
}

func TestControlsPDFPromptMouseCancel(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.send(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	h.send(mouseEvent{Action: mousePress, Button: mouseLeft, X: 14, Y: 4})
	if h.m.pdfPrompt != promptNone || h.m.status != "PDF export cancelled" {
		t.Fatalf("mouse Cancel: prompt=%v status=%q", h.m.pdfPrompt, h.m.status)
	}
}

func TestControlsImageFormTabCycleAndSaveAsFocus(t *testing.T) {
	h := newImageHarness(t)
	m := h.m
	h.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	h.key("c")
	for range 4 {
		h.key("tab")
	}
	if !m.onButtons || m.btnFocus != 1 {
		t.Fatalf("Tab past last field should focus Apply: onButtons=%v btnFocus=%d", m.onButtons, m.btnFocus)
	}
	h.key("tab")
	if !m.onButtons || m.btnFocus != 0 {
		t.Fatalf("Tab should move Apply to Cancel: onButtons=%v btnFocus=%d", m.onButtons, m.btnFocus)
	}
	h.key("tab")
	if m.onButtons || m.focus != 0 || !m.fields[0].Focused() {
		t.Fatalf("Tab should return to first field: onButtons=%v focus=%d", m.onButtons, m.focus)
	}
	h.key("esc")
	h.key("s")
	if m.prompt != imageSaveAs {
		t.Fatalf("save-as form not opened: %v", m.prompt)
	}
	for range 1 {
		h.key("tab")
	}
	h.key("enter")
	if m.err == "" || m.focus != 0 || !m.fields[0].Focused() {
		t.Fatalf("empty Save as should refocus path: err=%q focus=%d", m.err, m.focus)
	}
}

func TestControlsRecoveryMouseQuit(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.m.stage = stageRecovery
	h.m.opened.draft.UpdatedAt = time.Now().UTC()
	h.send(mouseEvent{Action: mousePress, Button: mouseLeft, X: 38, Y: 6})
	if !h.quit {
		t.Fatal("clicking Quit should quit")
	}
}

// Discard: visible buttons, Tab focus, Enter keeps editing.
func TestControlsDiscardAndRecoveryButtons(t *testing.T) {
	h := newHarness(t, artifact.NoteKind)
	h.typeText("unsaved")
	h.key("esc")
	if !h.m.discardWarning || !strings.Contains(h.m.status, "[ Keep editing ]") || !strings.Contains(h.m.status, "[ Discard and close ]") {
		t.Fatalf("discard status = %q warning=%v", h.m.status, h.m.discardWarning)
	}
	h.key("enter")
	if h.m.discardWarning || h.quit {
		t.Fatalf("Enter on Keep should stay: warning=%v quit=%v", h.m.discardWarning, h.quit)
	}
	h.key("esc")
	h.key("tab")
	h.key("enter")
	if !h.quit {
		t.Fatal("Enter on Discard should close")
	}
}
