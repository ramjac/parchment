package tui

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/printing"
)

type notePDFExportedMsg struct{ pdfExportResult }

func (m *Model) openNotePDFPrompt() tea.Cmd {
	m.pdfPrompt = promptPDF
	m.pdfFocus = -1
	m.pdfInput.Prompt = "PDF output path: "
	m.resizeNotePDFPrompt()
	m.pdfInput.SetValue(pdfDefaultPath(m.path, m.lastPDFPath))
	m.pdfInput.CursorEnd()
	return m.pdfInput.Focus()
}

func (m *Model) closeNotePDFPrompt() {
	m.pdfPrompt = promptNone
	m.pdfFocus = -1
	m.pdfInput.Blur()
	m.resizeNotePDFPrompt()
}

func (m *Model) resizeNotePDFPrompt() {
	promptRows := 0
	if m.pdfPrompt != promptNone {
		promptRows = 2
	}
	m.bodyInput.SetHeight(max(m.height-6-promptRows, 1))
	m.preview.SetHeight(max(m.height-6-promptRows, 1))
	m.pdfInput.SetWidth(max(m.width-4-runewidth.StringWidth(m.pdfInput.Prompt), 1))
}

func (m *Model) pdfPromptView() string {
	if m.pdfPrompt == promptPDFOverwrite {
		line, _ := renderOverwriteButtons(m.pdfConfirm.focus, m.theme)
		return "PDF exists. Overwrite?\n" + line
	}
	line, _ := renderPDFButtons(m.pdfFocus, m.theme)
	return m.pdfInput.View() + "\n" + line
}

func (m *Model) updateNotePDFPrompt(msg tea.KeyPressMsg) tea.Cmd {
	if m.pdfPrompt == promptPDFOverwrite {
		if action, handled := m.pdfConfirm.handleKey(msg.String()); handled {
			if action == 1 {
				path := m.pdfOverwritePath
				m.pdfOverwritePath = ""
				m.closeNotePDFPrompt()
				return m.exportNotePDF(path, true)
			}
			m.pdfOverwritePath = ""
			m.closeNotePDFPrompt()
			m.status = "PDF export cancelled"
		}
		return nil
	}
	switch msg.String() {
	case "esc", "ctrl+c":
		m.closeNotePDFPrompt()
		return nil
	case "tab":
		if m.pdfFocus < 1 {
			m.pdfFocus++
		} else {
			m.pdfFocus = -1
		}
		return nil
	case "shift+tab":
		if m.pdfFocus >= 0 {
			m.pdfFocus--
		} else {
			m.pdfFocus = 1
		}
		return nil
	case "left":
		if m.pdfFocus >= 0 {
			if m.pdfFocus == 1 {
				m.pdfFocus = 0
			}
			return nil
		}
	case "right":
		if m.pdfFocus >= 0 {
			if m.pdfFocus == 0 {
				m.pdfFocus = 1
			}
			return nil
		}
	case "enter":
		if m.pdfFocus == 1 {
			m.closeNotePDFPrompt()
			m.status = "PDF export cancelled"
			return nil
		}
		path := strings.TrimSpace(m.pdfInput.Value())
		m.closeNotePDFPrompt()
		return m.exportNotePDF(path, false)
	}
	if m.pdfFocus >= 0 {
		return nil
	}
	var cmd tea.Cmd
	m.pdfInput, cmd = m.pdfInput.Update(msg)
	return cmd
}

func (m *Model) exportNotePDF(path string, overwrite bool) tea.Cmd {
	if path == "" {
		m.errMessage = "PDF output path is required"
		return nil
	}
	path, err := filepath.Abs(path)
	if err != nil {
		m.errMessage = "PDF output path: " + err.Error()
		return nil
	}
	if m.pdfStore == nil {
		m.errMessage = "PDF export storage is unavailable"
		return nil
	}
	n := m.snapshot
	n.Body = m.bodyInput.Value()
	d := printing.NoteDocument(n)
	ctx := m.startOperation()
	m.pending = true
	m.errMessage = ""
	tick := m.activity.start("Exporting PDF…", "Ctrl+C cancels")
	store, source := m.pdfStore, m.path
	op := func() tea.Msg {
		return notePDFExportedMsg{writePDF(ctx, store, path, source, d, overwrite)}
	}
	return tea.Batch(op, tick)
}

func (m *Model) notePDFExported(msg notePDFExportedMsg) tea.Cmd {
	m.finishOperation()
	m.pending = false
	var cmd tea.Cmd
	switch {
	case errors.Is(msg.err, context.Canceled):
		m.errMessage, m.status = "", ""
		cmd = m.activity.info("PDF export cancelled")
	case errors.Is(msg.err, fs.ErrExist):
		m.errMessage, m.status = "", ""
		m.activity.finish()
		m.pdfOverwritePath = msg.path
		m.pdfPrompt = promptPDFOverwrite
		m.pdfConfirm.reset()
		m.pdfInput.Prompt = "PDF exists. Overwrite? "
		m.pdfInput.SetValue("")
		m.resizeNotePDFPrompt()
		return nil
	case msg.err != nil:
		m.errMessage, m.status = "", ""
		_ = m.activity.fail("PDF export failed: " + msg.err.Error())
	default:
		m.lastPDFPath = msg.path
		m.errMessage, m.status = "", ""
		exported := "PDF exported to " + msg.path
		if msg.warning != nil {
			exported += " (could not remember PDF path: " + msg.warning.Error() + ")"
		}
		cmd = m.activity.succeed(exported)
	}
	return cmd
}
