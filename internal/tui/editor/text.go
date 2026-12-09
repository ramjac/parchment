package editor

import (
	"errors"
	"slices"
	"strings"

	"github.com/ramjac/parchment/internal/notetext"
)

func (m *Model) allowInsertion(text string) bool {
	if err := notetext.ValidateText(text); err != nil {
		m.inputErr = err
		return false
	}
	if m.artifactEndings {
		return true
	}
	removed := m.SelectedText()
	if len(m.Value())-len(removed)+len(text) > notetext.MaxText ||
		len(m.Lines)-strings.Count(removed, "\n")+strings.Count(text, "\n") > notetext.MaxLines {
		m.inputErr = errors.New("note exceeds editor limits (1,000,000 UTF-8 bytes or 10,000 lines)")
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
	return nil
}

// SetArtifactDocument preserves line endings without applying note-specific
// per-insertion size checks to the document editor.
func (m *Model) SetArtifactDocument(doc notetext.Document) error {
	if err := m.SetDocument(doc); err != nil {
		return err
	}
	m.artifactEndings = true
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
