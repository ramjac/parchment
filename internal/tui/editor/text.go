package editor

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ramjac/parchment/internal/notetext"
)

// allowInsertion checks only the inserted text and the current selection
// against the incrementally maintained byte count, never rebuilding Value().
func (m *Model) allowInsertion(text string) bool {
	if err := notetext.ValidateText(text); err != nil {
		m.inputErr = err
		return false
	}
	removedBytes, removedLines := 0, 0
	if start, end, ok := m.SelectedSpan(); ok {
		removedLines = end.Line - start.Line
		for line := start.Line; line <= end.Line; line++ {
			from, to := 0, len(m.Lines[line])
			if line == start.Line {
				from = start.Col
			}
			if line == end.Line {
				to = end.Col
			}
			for _, r := range m.Lines[line][from:to] {
				removedBytes += utf8.RuneLen(r)
			}
			if line < end.Line {
				removedBytes++
			}
		}
	}
	if m.byteCount-removedBytes+len(text) > notetext.MaxText ||
		len(m.Lines)-removedLines+strings.Count(text, "\n") > notetext.MaxLines {
		m.inputErr = fmt.Errorf("note exceeds editor limits (%d UTF-8 bytes or %d lines)", notetext.MaxText, notetext.MaxLines)
		return false
	}
	return true
}

func (m *Model) SetDocument(doc notetext.Document) error {
	if _, err := doc.Source(); err != nil {
		return err
	}
	m.SetValue(doc.Text)
	m.preserveEndings = true
	m.endings = slices.Clone(doc.Endings)
	m.normalizeEndings()
	m.rebuildContent()
	return nil
}

func (m Model) Source() (string, error) {
	if !m.preserveEndings {
		return m.Value(), nil
	}
	return m.Document().Source()
}

func (m Model) Document() notetext.Document {
	return notetext.Document{Text: m.Value(), Endings: slices.Clone(m.endings)}
}

func (m *Model) normalizeEndings() {
	if !m.preserveEndings {
		return
	}
	for i := 1; i < len(m.endings); i++ {
		if m.endings[i-1] == notetext.CR && m.endings[i] == notetext.LF && len(m.Lines[i]) == 0 {
			m.endings[i] = notetext.CRLF
		}
	}
}

func (m *Model) normalizeEndingAt(line int) {
	if m.preserveEndings && line > 0 && line < len(m.endings) &&
		m.endings[line-1] == notetext.CR && m.endings[line] == notetext.LF && len(m.Lines[line]) == 0 {
		m.endings[line] = notetext.CRLF
		m.content.setLine(line, m.lineValue(line))
	}
}

func (m *Model) TakeInputError() error {
	err := m.inputErr
	m.inputErr = nil
	return err
}

func (m Model) nearestEnding() notetext.Ending {
	line := m.Cursor.Line
	hasPrevious := line > 0 && line-1 < len(m.endings)
	hasNext := line < len(m.endings)
	if hasPrevious && (!hasNext || m.Cursor.Col+1 <= len(m.Lines[line])-m.Cursor.Col) {
		return m.endings[line-1]
	}
	if hasNext {
		return m.endings[line]
	}
	return notetext.LF
}
