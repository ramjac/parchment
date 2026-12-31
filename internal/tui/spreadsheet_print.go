package tui

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/spreadsheet"
)

type spreadsheetPDFExportedMsg struct {
	seq int
	pdfExportResult
}

func (m *spreadsheetModel) resizePDFPrompt() {
	m.pdfInput.SetWidth(max(m.width-4-runewidth.StringWidth(m.pdfInput.Prompt), 1))
}

func (m *spreadsheetModel) openPDFPrompt() tea.Cmd {
	m.closeWarning = false
	m.pdfPrompt = promptPDF
	m.pdfFocus = -1
	m.pdfInput.Prompt = "PDF output path: "
	m.resizePDFPrompt()
	m.pdfInput.SetValue(pdfDefaultPath(m.path, m.lastPDFPath))
	m.pdfInput.CursorEnd()
	m.input.Blur()
	return m.pdfInput.Focus()
}

func (m *spreadsheetModel) closePDFPrompt() tea.Cmd {
	m.pdfPrompt = promptNone
	m.pdfFocus = -1
	m.pdfInput.Blur()
	m.scrollToSelection()
	if m.editing {
		return m.input.Focus()
	}
	return nil
}

func (m *spreadsheetModel) pdfPromptView() string {
	if m.pdfPrompt == promptPDFOverwrite {
		line, _ := renderOverwriteButtons(m.pdfConfirm.focus, m.theme)
		return "PDF exists. Overwrite?\n" + line
	}
	line, _ := renderPDFButtons(m.pdfFocus, m.theme)
	return m.pdfInput.View() + "\n" + line
}

func (m *spreadsheetModel) updatePDFPrompt(msg tea.KeyPressMsg) tea.Cmd {
	if m.pdfPrompt == promptPDFOverwrite {
		if action, handled := m.pdfConfirm.handleKey(msg.String()); handled {
			if action == 1 {
				path := m.pdfOverwritePath
				m.pdfOverwritePath = ""
				return tea.Batch(m.closePDFPrompt(), m.exportPDF(path, true))
			}
			m.pdfOverwritePath = ""
			m.status = "PDF export cancelled"
			return m.closePDFPrompt()
		}
		return nil
	}
	switch msg.String() {
	case "esc", "ctrl+c":
		return m.closePDFPrompt()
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
			m.status = "PDF export cancelled"
			return m.closePDFPrompt()
		}
		path := strings.TrimSpace(m.pdfInput.Value())
		return tea.Batch(m.closePDFPrompt(), m.exportPDF(path, false))
	}
	if m.pdfFocus >= 0 {
		return nil
	}
	var cmd tea.Cmd
	m.pdfInput, cmd = m.pdfInput.Update(msg)
	return cmd
}

func (m *spreadsheetModel) exportPDF(path string, overwrite bool) tea.Cmd {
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
	book := cloneSpreadsheetState(m.book)
	if m.editing {
		cell, err := parseCellInput(m.input.Value())
		if err == nil {
			err = spreadsheet.SetCellInBook(&book, spreadsheet.SetCellOptions{
				Sheet: book.Sheets[m.sheet].Name, Row: m.row + 1, Column: m.column + 1, Cell: cell,
			})
		}
		if err != nil {
			m.errMessage = "PDF export failed: " + err.Error()
			return nil
		}
	}
	m.stopAutosave()
	ctx, seq := m.startOperation()
	m.pdfPending = true
	m.errMessage = ""
	tick := m.activity.start("Exporting PDF…", "Esc cancels")
	store, source := m.pdfStore, m.path
	op := func() tea.Msg {
		return spreadsheetPDFExportedMsg{seq, writeSpreadsheetPDF(ctx, store, path, source, book, overwrite)}
	}
	return tea.Batch(op, tick)
}

func (m *spreadsheetModel) spreadsheetPDFExported(msg spreadsheetPDFExportedMsg) tea.Cmd {
	if msg.seq != m.seq {
		return nil
	}
	m.finishOperation()
	m.pdfPending = false
	switch {
	case errors.Is(msg.err, context.Canceled):
		m.errMessage, m.status = "", ""
		return tea.Batch(m.activity.info("PDF export cancelled"), m.syncAutosave())
	case errors.Is(msg.err, fs.ErrExist):
		m.errMessage, m.status = "", ""
		m.activity.finish()
		m.pdfOverwritePath = msg.path
		m.pdfPrompt = promptPDFOverwrite
		m.pdfConfirm.reset()
		m.pdfInput.Prompt = "PDF exists. Overwrite? "
		m.pdfInput.SetValue("")
		m.input.Blur()
		m.resizePDFPrompt()
		return tea.Batch(m.syncAutosave())
	case msg.err != nil:
		m.errMessage, m.status = "", ""
		m.activity.fail("PDF export failed: " + msg.err.Error())
	default:
		m.lastPDFPath = msg.path
		m.errMessage, m.status = "", ""
		exported := "PDF exported to " + msg.path
		if msg.warning != nil {
			exported += " (could not remember PDF path: " + msg.warning.Error() + ")"
		}
		return tea.Batch(m.activity.succeed(exported), m.syncAutosave())
	}
	return m.syncAutosave()
}
