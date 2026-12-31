package editor

import (
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/notetext"
	"github.com/ramjac/parchment/internal/tui/theme"
)

// Point represents a line and column location in the line-based buffer.
type Point struct {
	Line int
	Col  int
}

// Selection tracks the anchor point and whether selection is active.
type Selection struct {
	Anchor Point
	Active bool
}

// MatchSpan identifies a search match in the rune buffer.
type MatchSpan struct {
	Start Point
	End   Point
}

type mouseAction uint8

const (
	mousePress mouseAction = iota
	mouseMotion
	mouseRelease
)

type mouseButton uint8

const (
	mouseNone mouseButton = iota
	mouseLeft
	mouseRight
	mouseMiddle
	mouseWheelUp
	mouseWheelDown
	mouseWheelLeft
	mouseWheelRight
)

type mouseEvent struct {
	X, Y   int
	Action mouseAction
	Button mouseButton
}

func normalizeMouse(mouse tea.Mouse, action mouseAction) mouseEvent {
	button := mouseNone
	switch mouse.Button {
	case tea.MouseLeft:
		button = mouseLeft
	case tea.MouseRight:
		button = mouseRight
	case tea.MouseMiddle:
		button = mouseMiddle
	case tea.MouseWheelUp:
		button = mouseWheelUp
	case tea.MouseWheelDown:
		button = mouseWheelDown
	case tea.MouseWheelLeft:
		button = mouseWheelLeft
	case tea.MouseWheelRight:
		button = mouseWheelRight
	}
	return mouseEvent{X: mouse.X, Y: mouse.Y, Action: action, Button: button}
}

type editKind int

const (
	editNone editKind = iota
	editTyping
	editOther
)

// undoChange records only the line range an edit touched, plus the cursor
// and selection before and after it, so undo/redo cost is proportional to
// the change rather than the whole buffer.
type undoChange struct {
	start           int
	removed         [][]rune
	inserted        [][]rune
	removedEndings  []notetext.Ending
	insertedEndings []notetext.Ending
	cursorBefore    Point
	cursorAfter     Point
	selBefore       Selection
	selAfter        Selection
	typing          bool
	storedBytes     int
}

// Model is a line-based rune buffer text editor with micro-style visual selections.
type Model struct {
	Lines            [][]rune
	Cursor           Point
	Selection        Selection
	StickyCol        int
	TopLine          int
	TopRowOffset     int
	Width            int
	Height           int
	Focused          bool
	Placeholder      string
	ShowLineNums     bool
	Style            lipgloss.Style
	SelectStyle      lipgloss.Style
	CursorStyle      lipgloss.Style
	CursorLineStyle  lipgloss.Style
	FocusBarStyle    lipgloss.Style
	MatchStyle       lipgloss.Style
	ActiveMatchStyle lipgloss.Style
	ascii            bool
	markdown         markdownPalette
	searchMatches    []MatchSpan
	activeMatch      int
	contentRevision  uint64
	// content tracks the buffer's fingerprint incrementally so that
	// equivalence with the saved state is an O(1) check instead of a
	// full-buffer comparison on every frame.
	content          contentIndex
	savedFingerprint contentFingerprint
	savedSet         bool
	preserveEndings  bool
	endings          []notetext.Ending
	inputErr         error

	// Undo/Redo history
	undoStack    []undoChange
	redoStack    []undoChange
	undoLimit    int
	historyBytes int
	lastEditType editKind
	// byteCount is the UTF-8 byte length of Value(), maintained
	// incrementally by every mutation so insertion checks are O(change).
	byteCount int

	// Mouse click tracking for double/triple click detection
	lastClickTime time.Time
	lastClickPos  Point
	clickCount    int
	isDragging    bool
}

const defaultUndoLimit = 200

// maxHistoryBytes bounds the total runes retained by undo/redo history, so a
// long session of large pastes cannot grow memory without limit. The oldest
// entries are dropped first; a single change larger than the budget is kept.
const maxHistoryBytes = 8 << 20

var internalClipboard string

type visualRow struct {
	startCol int
	endCol   int
}

// gutterColumns is the width reserved for the left gutter when the editor
// is focused. The gutter is drawn inside the editor width, so wrapping
// uses the remaining text width.
const gutterColumnsWidth = 2

func (m Model) gutterColumns() int {
	if m.Focused && m.Width > gutterColumnsWidth {
		return gutterColumnsWidth
	}
	return 0
}

func (m Model) textWidth() int {
	if width := m.Width - m.gutterColumns(); width >= 1 {
		return width
	}
	return 1
}

func runeDisplayWidth(r rune, currentX int) int {
	if r == '\t' {
		return 4 - (currentX % 4)
	}
	return runewidth.RuneWidth(r)
}

func (m Model) getVisualRows(lineIdx int) []visualRow {
	if lineIdx < 0 || lineIdx >= len(m.Lines) {
		return nil
	}
	line := m.Lines[lineIdx]
	if len(line) == 0 {
		return []visualRow{{0, 0}}
	}

	var rows []visualRow
	start := 0
	w := 0
	width := m.textWidth()

	for i, r := range line {
		rw := runeDisplayWidth(r, w)
		if w > 0 && w+rw > width {
			rows = append(rows, visualRow{start, i})
			start = i
			w = 0
		}
		w += runeDisplayWidth(r, w)
	}
	rows = append(rows, visualRow{start, len(line)})
	if w >= width {
		rows = append(rows, visualRow{len(line), len(line)})
	}
	return rows
}

func (m Model) visualXFromCol(lineIdx, col int) int {
	if lineIdx < 0 || lineIdx >= len(m.Lines) {
		return 0
	}
	line := m.Lines[lineIdx]
	rows := m.getVisualRows(lineIdx)

	if col >= len(line) {
		col = len(line)
	}

	rowStart := 0
	for i, r := range rows {
		if col >= r.startCol && col <= r.endCol {
			if col == r.endCol && i < len(rows)-1 {
				continue
			}
			rowStart = r.startCol
			break
		}
	}

	x := 0
	for i := rowStart; i < col; i++ {
		x += runeDisplayWidth(line[i], x)
	}
	return x
}

func (m Model) colFromVisualX(lineIdx, rowIdx, x int) int {
	if lineIdx < 0 || lineIdx >= len(m.Lines) {
		return 0
	}
	line := m.Lines[lineIdx]
	rows := m.getVisualRows(lineIdx)
	if rowIdx < 0 || rowIdx >= len(rows) {
		return 0
	}

	r := rows[rowIdx]
	currentX := 0
	for i := r.startCol; i < r.endCol; i++ {
		w := runeDisplayWidth(line[i], currentX)
		if currentX+w > x {
			// If we are closer to the left side of this character, return i
			// Otherwise return i + 1. But for now, returning i is standard.
			return i
		}
		currentX += w
	}
	return r.endCol
}

func (m *Model) updateStickyCol() {
	m.StickyCol = m.visualXFromCol(m.Cursor.Line, m.Cursor.Col)
}

func (m Model) pointFromVisual(x, y int) Point {
	if len(m.Lines) == 0 {
		return Point{0, 0}
	}

	lineIdx := m.TopLine
	rowOffset := m.TopRowOffset

	for i := 0; i < y; i++ {
		rows := m.getVisualRows(lineIdx)
		rowOffset++
		if rowOffset >= len(rows) {
			lineIdx++
			rowOffset = 0
			if lineIdx >= len(m.Lines) {
				lineIdx = len(m.Lines) - 1
				rows = m.getVisualRows(lineIdx)
				rowOffset = len(rows) - 1
				break
			}
		}
	}

	col := m.colFromVisualX(lineIdx, rowOffset, max(x-m.gutterColumns(), 0))
	return Point{lineIdx, col}
}

// New creates a new Model with default settings.
func New() Model {
	return NewWithUndoLimit(defaultUndoLimit)
}

// NewWithUndoLimit creates a new Model with a configured keystroke history cap.
func NewWithUndoLimit(limit int) Model {
	if limit < 1 {
		limit = defaultUndoLimit
	}
	m := Model{
		Lines:            [][]rune{{}},
		Width:            80,
		Height:           20,
		Focused:          true,
		SelectStyle:      lipgloss.NewStyle().Reverse(true),
		CursorStyle:      lipgloss.NewStyle().Reverse(true),
		CursorLineStyle:  lipgloss.NewStyle(),
		FocusBarStyle:    lipgloss.NewStyle().Bold(true),
		MatchStyle:       lipgloss.NewStyle().Reverse(true),
		ActiveMatchStyle: lipgloss.NewStyle().Reverse(true).Bold(true),
		activeMatch:      -1,
		undoLimit:        limit,
	}
	m.rebuildContent()
	return m
}

func (m Model) focusBarGlyph() string {
	if m.ascii {
		return "|"
	}
	return "▌"
}

// SetTheme applies the shared TUI semantic styles to editor text and selection.
func (m *Model) SetTheme(theme theme.Theme) {
	m.ascii = theme.ASCII
	m.Style = theme.Muted
	m.SelectStyle = theme.Selection
	m.CursorStyle = theme.Cursor
	m.CursorLineStyle = theme.CursorLine
	m.FocusBarStyle = theme.FocusBar
	m.MatchStyle = theme.Match
	m.ActiveMatchStyle = theme.ActiveMatch
	m.markdown = editorMarkdownPalette(theme)
}

// SetSearch updates match spans using smart-case matching and selects the first
// match when one exists.
func (m *Model) SetSearch(query string) int {
	m.searchMatches = nil
	m.activeMatch = -1
	queryRunes := []rune(query)
	if len(queryRunes) == 0 {
		return 0
	}

	caseSensitive := false
	for _, r := range queryRunes {
		caseSensitive = caseSensitive || unicode.IsUpper(r)
	}
	for lineIndex, line := range m.Lines {
		for start := 0; start+len(queryRunes) <= len(line); {
			matched := true
			for i, queryRune := range queryRunes {
				textRune := line[start+i]
				if caseSensitive && textRune != queryRune ||
					!caseSensitive && unicode.ToLower(textRune) != unicode.ToLower(queryRune) {
					matched = false
					break
				}
			}
			if matched {
				m.searchMatches = append(m.searchMatches, MatchSpan{
					Start: Point{Line: lineIndex, Col: start},
					End:   Point{Line: lineIndex, Col: start + len(queryRunes)},
				})
				start += len(queryRunes)
			} else {
				start++
			}
		}
	}
	if len(m.searchMatches) > 0 {
		m.SetActiveMatch(0)
	}
	return len(m.searchMatches)
}

// MatchCount reports the number of matches in the current search.
func (m Model) MatchCount() int { return len(m.searchMatches) }

// ActiveMatch reports the zero-based current match, or -1 when there are none.
func (m Model) ActiveMatch() int { return m.activeMatch }

// MoveToMatch selects a match by relative index, wrapping at either end.
func (m *Model) MoveToMatch(step int) bool {
	if len(m.searchMatches) == 0 {
		return false
	}
	next := (m.activeMatch + step) % len(m.searchMatches)
	if next < 0 {
		next += len(m.searchMatches)
	}
	return m.SetActiveMatch(next)
}

// ClearSearch removes highlights without moving the editor cursor.
func (m *Model) ClearSearch() {
	m.searchMatches = nil
	m.activeMatch = -1
}

func (m *Model) SetActiveMatch(index int) bool {
	if index < 0 || index >= len(m.searchMatches) {
		return false
	}
	m.activeMatch = index
	m.Cursor = m.searchMatches[index].Start
	m.Selection.Active = false
	m.StickyCol = m.Cursor.Col
	m.ensureCursorVisible()
	return true
}

func (m Model) searchMatchIndex(point Point) int {
	i := sort.Search(len(m.searchMatches), func(i int) bool {
		start := m.searchMatches[i].Start
		return start.Line > point.Line || start.Line == point.Line && start.Col > point.Col
	})
	if i == 0 {
		return -1
	}
	match := m.searchMatches[i-1]
	if point.Line == match.Start.Line && point.Col >= match.Start.Col && point.Col < match.End.Col {
		return i - 1
	}
	return -1
}

func (m Model) isSearchMatch(point Point) bool { return m.searchMatchIndex(point) >= 0 }

func (m Model) isActiveMatch(point Point) bool {
	return m.activeMatch >= 0 && m.searchMatchIndex(point) == m.activeMatch
}

func cloneLines(lines [][]rune) [][]rune {
	out := make([][]rune, len(lines))
	for i, l := range lines {
		out[i] = append([]rune(nil), l...)
	}
	return out
}

// lineValue fingerprints the line at index i with the ending that follows it.
func (m *Model) lineValue(index int) [2]uint64 {
	code := uint64(0)
	if m.preserveEndings && index < len(m.endings) {
		code = lineEndingCode(m.endings[index])
	}
	return lineValue(m.Lines[index], code)
}

// rebuildContent re-indexes the whole buffer; only whole-buffer replacement
// paths (load, undo, redo) may call it.
func (m *Model) rebuildContent() {
	values := make([][2]uint64, len(m.Lines))
	for i := range m.Lines {
		values[i] = m.lineValue(i)
	}
	m.content.rebuild(values)
}

func cloneLinesRange(lines [][]rune, start, count int) [][]rune {
	out := make([][]rune, count)
	for i := range count {
		out[i] = append([]rune(nil), lines[start+i]...)
	}
	return out
}

func utf8LenAll(lines [][]rune) int {
	n := 0
	for _, line := range lines {
		for _, r := range line {
			n += utf8.RuneLen(r)
		}
	}
	return n
}

func changeStoredBytes(removed, inserted [][]rune) int {
	return utf8LenAll(removed) + utf8LenAll(inserted) + len(removed) + len(inserted)
}

// endingsSegment returns the line endings belonging to the count lines
// starting at start: the ending after each such line, except that the last
// line of the buffer has none.
func (m *Model) endingsSegment(start, count int) []notetext.Ending {
	if !m.preserveEndings || start >= len(m.endings) {
		return nil
	}
	return slices.Clone(m.endings[start:min(start+count, len(m.endings))])
}

func normalizedSelection(sel Selection, cursor Point) Selection {
	if !sel.Active {
		return Selection{Anchor: cursor}
	}
	return sel
}

// beginChange captures the pre-edit state of the count lines starting at
// start. Callers mutate the buffer, then call finishChange.
func (m *Model) beginChange(start, count int) undoChange {
	return undoChange{
		start:          start,
		removed:        cloneLinesRange(m.Lines, start, count),
		removedEndings: m.endingsSegment(start, count),
		cursorBefore:   m.Cursor,
		selBefore:      normalizedSelection(m.Selection, m.Cursor),
	}
}

// finishChange records a completed edit whose result occupies newCount lines
// starting at the change's start, updates the incremental size and content
// index, and clears redo. Typing runs coalesce into the previous entry when
// coalesce is set and the previous entry is a contiguous typing insert.
func (m *Model) finishChange(ch undoChange, newCount int, typing, coalesce bool) {
	inserted := cloneLinesRange(m.Lines, ch.start, newCount)
	ch.inserted = inserted
	ch.cursorAfter = m.Cursor
	ch.selAfter = normalizedSelection(m.Selection, m.Cursor)
	ch.typing = typing
	m.byteCount += utf8LenAll(inserted) - utf8LenAll(ch.removed) + newCount - len(ch.removed)
	values := make([][2]uint64, newCount)
	for i := range newCount {
		values[i] = m.lineValue(ch.start + i)
	}
	m.content.replaceRange(ch.start, len(ch.removed), values)
	m.contentRevision++
	for i := range newCount {
		m.normalizeEndingAt(ch.start + i)
	}
	ch.insertedEndings = m.endingsSegment(ch.start, newCount)
	m.ensureCursorVisible()
	if coalesce && len(m.undoStack) > 0 && len(m.redoStack) == 0 {
		top := &m.undoStack[len(m.undoStack)-1]
		if top.typing && top.start == ch.start && len(top.inserted) == 1 && len(ch.removed) == 1 && top.cursorAfter == ch.cursorBefore {
			newStored := changeStoredBytes(top.removed, inserted)
			m.historyBytes += newStored - top.storedBytes
			top.inserted, top.insertedEndings = inserted, ch.insertedEndings
			top.cursorAfter, top.selAfter = m.Cursor, m.Selection
			top.storedBytes = newStored
			m.evictHistory()
			return
		}
	}
	for _, redo := range m.redoStack {
		m.historyBytes -= redo.storedBytes
	}
	m.redoStack = nil
	ch.storedBytes = changeStoredBytes(ch.removed, inserted)
	m.undoStack = append(m.undoStack, ch)
	m.historyBytes += ch.storedBytes
	m.evictHistory()
}

func (m *Model) evictHistory() {
	limit := m.undoLimit
	if limit < 1 {
		limit = defaultUndoLimit
	}
	for len(m.undoStack) > 1 && (len(m.undoStack) > limit || m.historyBytes > maxHistoryBytes) {
		m.historyBytes -= m.undoStack[0].storedBytes
		m.undoStack = append([]undoChange(nil), m.undoStack[1:]...)
	}
}

// applyChange replaces the from segment at start with to, restoring cursor
// and selection.
func (m *Model) applyChange(ch undoChange, from, to [][]rune, fromEndings, toEndings []notetext.Ending, cursor Point, sel Selection) {
	m.byteCount += utf8LenAll(to) - utf8LenAll(from) + len(to) - len(from)
	if len(to) == len(from) {
		for i, line := range to {
			m.Lines[ch.start+i] = append([]rune(nil), line...)
		}
	} else {
		newLines := make([][]rune, 0, len(m.Lines)-len(from)+len(to))
		newLines = append(newLines, m.Lines[:ch.start]...)
		newLines = append(newLines, cloneLines(to)...)
		newLines = append(newLines, m.Lines[ch.start+len(from):]...)
		m.Lines = newLines
	}
	if m.preserveEndings {
		if len(toEndings) == len(fromEndings) {
			copy(m.endings[ch.start:], toEndings)
		} else {
			newEndings := make([]notetext.Ending, 0, len(m.endings)-len(fromEndings)+len(toEndings))
			newEndings = append(newEndings, m.endings[:ch.start]...)
			newEndings = append(newEndings, toEndings...)
			newEndings = append(newEndings, m.endings[ch.start+len(fromEndings):]...)
			m.endings = newEndings
		}
	}
	values := make([][2]uint64, len(to))
	for i := range len(to) {
		values[i] = m.lineValue(ch.start + i)
	}
	m.content.replaceRange(ch.start, len(from), values)
	m.Cursor = cursor
	m.Selection = sel
	m.updateStickyCol()
	m.clampCursor()
	m.ensureCursorVisible()
	m.contentRevision++
}

func (m *Model) clearHistory() {
	m.undoStack, m.redoStack, m.historyBytes = nil, nil, 0
	m.lastEditType = editNone
}

// ResetHistory clears keystroke undo and redo history without changing the buffer.
func (m *Model) ResetHistory() { m.clearHistory() }

// CanUndo reports whether an undo operation is available.
func (m Model) CanUndo() bool {
	return len(m.undoStack) > 0
}

// CanRedo reports whether a redo operation is available.
func (m Model) CanRedo() bool {
	return len(m.redoStack) > 0
}

// Undo restores the buffer to the state before the most recent change.
func (m *Model) Undo() bool {
	if len(m.undoStack) == 0 {
		return false
	}
	m.lastEditType = editNone
	ch := m.undoStack[len(m.undoStack)-1]
	m.undoStack = m.undoStack[:len(m.undoStack)-1]
	m.redoStack = append(m.redoStack, ch)
	m.applyChange(ch, ch.inserted, ch.removed, ch.insertedEndings, ch.removedEndings, ch.cursorBefore, ch.selBefore)
	return true
}

// Redo reapplies the most recently undone change.
func (m *Model) Redo() bool {
	if len(m.redoStack) == 0 {
		return false
	}
	m.lastEditType = editNone
	ch := m.redoStack[len(m.redoStack)-1]
	m.redoStack = m.redoStack[:len(m.redoStack)-1]
	m.undoStack = append(m.undoStack, ch)
	m.applyChange(ch, ch.removed, ch.inserted, ch.removedEndings, ch.insertedEndings, ch.cursorAfter, ch.selAfter)
	return true
}

// SetValue loads text into the editor lines.
func (m *Model) SetValue(text string) {
	m.preserveEndings, m.endings, m.inputErr = false, nil, nil
	lines := strings.Split(text, "\n")
	m.Lines = make([][]rune, len(lines))
	for i, l := range lines {
		m.Lines[i] = []rune(l)
	}
	m.Cursor = Point{Line: 0, Col: 0}
	m.StickyCol = 0
	m.Selection = Selection{}
	m.TopLine = 0
	m.TopRowOffset = 0

	m.clearHistory()
	m.byteCount = len(text)
	m.savedSet = false
	m.rebuildContent()
	m.contentRevision++
}

// Value returns the canonical string content of the buffer.
func (m Model) Value() string {
	var sb strings.Builder
	for i, line := range m.Lines {
		sb.WriteString(string(line))
		if i < len(m.Lines)-1 {
			sb.WriteRune('\n')
		}
	}
	return sb.String()
}

// LineCount returns the number of lines in the buffer.
func (m Model) LineCount() int {
	return len(m.Lines)
}

// LineText returns the text of one buffer line without rebuilding the buffer.
func (m Model) LineText(idx int) string {
	if idx < 0 || idx >= len(m.Lines) {
		return ""
	}
	return string(m.Lines[idx])
}

// ContentRevision reports the version of the editor's text content.
func (m Model) ContentRevision() uint64 {
	return m.contentRevision
}

// MarkContentSaved records the current buffer as the saved state. Dirty
// checks then report clean until the buffer moves away from that content
// (an edit that lands back on the same text reports clean again).
func (m *Model) MarkContentSaved() {
	m.savedFingerprint = m.content.fingerprint()
	m.savedSet = true
}

// SetSavedBaseline records the given document text as the saved state the
// buffer is compared against, without changing the buffer. It is used when
// the file changes out from under an open editor (history, recovery) so the
// buffer is measured against the new file text.
func (m *Model) SetSavedBaseline(doc notetext.Document) {
	m.savedFingerprint = baselineFingerprint(doc)
	m.savedSet = true
}

// ContentEqualsSaved reports whether the buffer's content matches the state
// recorded by the most recent MarkContentSaved or SetSavedBaseline call.
func (m Model) ContentEqualsSaved() bool {
	return m.savedSet && m.content.fingerprint() == m.savedFingerprint
}

// Line returns the current cursor line.
func (m Model) Line() int {
	return m.Cursor.Line
}

// SetCursorAtRow moves the cursor and positions its visual row in the viewport.
// The requested row is clamped to the viewport and available preceding text.
func (m *Model) SetCursorAtRow(point Point, row int) {
	if len(m.Lines) == 0 {
		return
	}
	m.Cursor = point
	m.clampCursor()
	m.Selection = Selection{Anchor: m.Cursor}
	m.updateStickyCol()

	m.TopLine = m.Cursor.Line
	m.TopRowOffset = m.cursorVisualRow()
	for row = min(max(row, 0), max(m.Height-1, 0)); row > 0; row-- {
		if m.TopRowOffset > 0 {
			m.TopRowOffset--
		} else if m.TopLine > 0 {
			m.TopLine--
			m.TopRowOffset = len(m.getVisualRows(m.TopLine)) - 1
		} else {
			break
		}
	}
}

// SetWidth updates the editor width.
func (m *Model) SetWidth(w int) {
	if w < 1 {
		w = 1
	}
	if m.Width != w {
		m.Width = w
		m.TopRowOffset = min(m.TopRowOffset, len(m.getVisualRows(m.TopLine))-1)
		m.ensureCursorVisible()
	}
}

// SetHeight updates the editor height.
func (m *Model) SetHeight(h int) {
	if h < 1 {
		h = 1
	}
	if m.Height != h {
		m.Height = h
		m.ensureCursorVisible()
	}
}

// Focus sets focus to the editor.
func (m *Model) Focus() tea.Cmd {
	m.Focused = true
	return nil
}

// Blur removes focus.
func (m *Model) Blur() {
	m.Focused = false
}

// CursorUp moves the cursor up one line.
func (m *Model) CursorUp() {
	rows := m.getVisualRows(m.Cursor.Line)
	rowIdx := 0
	for i, r := range rows {
		if m.Cursor.Col >= r.startCol && m.Cursor.Col <= r.endCol {
			if m.Cursor.Col == r.endCol && i < len(rows)-1 {
				continue
			}
			rowIdx = i
			break
		}
	}

	if rowIdx > 0 {
		m.Cursor.Col = m.colFromVisualX(m.Cursor.Line, rowIdx-1, m.StickyCol)
	} else if m.Cursor.Line > 0 {
		m.Cursor.Line--
		prevRows := m.getVisualRows(m.Cursor.Line)
		m.Cursor.Col = m.colFromVisualX(m.Cursor.Line, len(prevRows)-1, m.StickyCol)
	}
	m.ensureCursorVisible()
}

// CursorDown moves the cursor down one line.
func (m *Model) CursorDown() {
	rows := m.getVisualRows(m.Cursor.Line)
	rowIdx := 0
	for i, r := range rows {
		if m.Cursor.Col >= r.startCol && m.Cursor.Col <= r.endCol {
			if m.Cursor.Col == r.endCol && i < len(rows)-1 {
				continue
			}
			rowIdx = i
			break
		}
	}

	if rowIdx < len(rows)-1 {
		m.Cursor.Col = m.colFromVisualX(m.Cursor.Line, rowIdx+1, m.StickyCol)
	} else if m.Cursor.Line < len(m.Lines)-1 {
		m.Cursor.Line++
		m.Cursor.Col = m.colFromVisualX(m.Cursor.Line, 0, m.StickyCol)
	}
	m.ensureCursorVisible()
}

// CursorStart moves the cursor to the beginning of the line.
func (m *Model) CursorStart() {
	m.Cursor.Col = 0
	m.updateStickyCol()
	m.ensureCursorVisible()
}

// pointLess reports whether a is strictly before b in the buffer.
func pointLess(a, b Point) bool {
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Col < b.Col
}

// SelectedSpan returns min and max points of the active selection.
func (m Model) SelectedSpan() (start Point, end Point, ok bool) {
	if !m.Selection.Active {
		return Point{}, Point{}, false
	}
	if m.Selection.Anchor == m.Cursor {
		return Point{}, Point{}, false
	}
	if pointLess(m.Selection.Anchor, m.Cursor) {
		return m.Selection.Anchor, m.Cursor, true
	}
	return m.Cursor, m.Selection.Anchor, true
}

// SelectedText returns the text currently selected.
func (m Model) SelectedText() string {
	start, end, ok := m.SelectedSpan()
	if !ok {
		return ""
	}
	if start.Line == end.Line {
		return string(m.Lines[start.Line][start.Col:end.Col])
	}
	var sb strings.Builder
	sb.WriteString(string(m.Lines[start.Line][start.Col:]))
	sb.WriteRune('\n')
	for l := start.Line + 1; l < end.Line; l++ {
		sb.WriteString(string(m.Lines[l]))
		sb.WriteRune('\n')
	}
	sb.WriteString(string(m.Lines[end.Line][:end.Col]))
	return sb.String()
}

// deleteRange removes the range start..end (start <= end) without recording
// history or updating the content index; callers finish the enclosing change.
func (m *Model) deleteRange(start, end Point) {
	if start.Line == end.Line {
		m.Lines[start.Line] = append(m.Lines[start.Line][:start.Col], m.Lines[start.Line][end.Col:]...)
	} else {
		prefix := append([]rune{}, m.Lines[start.Line][:start.Col]...)
		merged := append(prefix, m.Lines[end.Line][end.Col:]...)
		newLines := make([][]rune, 0, len(m.Lines)-(end.Line-start.Line))
		newLines = append(newLines, m.Lines[:start.Line]...)
		newLines = append(newLines, merged)
		newLines = append(newLines, m.Lines[end.Line+1:]...)
		m.Lines = newLines
		if m.preserveEndings {
			m.endings = slices.Delete(m.endings, start.Line, end.Line)
		}
	}
	m.normalizeEndingAt(start.Line)
	m.Cursor = start
	m.updateStickyCol()
	m.Selection = Selection{Anchor: start, Active: false}
	m.clampCursor()
}

// DeleteSelection removes the selected range and collapses selection.
func (m *Model) DeleteSelection() bool {
	start, end, ok := m.SelectedSpan()
	if !ok {
		m.Selection.Active = false
		return false
	}
	ch := m.beginChange(start.Line, end.Line-start.Line+1)
	m.lastEditType = editOther
	m.deleteRange(start, end)
	m.finishChange(ch, 1, false, false)
	return true
}

// InsertRune inserts a rune at cursor position, deleting selection first if active.
func (m *Model) InsertRune(r rune) {
	if r == '\n' {
		m.insertNewline()
		return
	}
	if !m.allowInsertion(string(r)) {
		return
	}
	start, end, hasSelection := m.SelectedSpan()
	coalesce := false
	var ch undoChange
	if hasSelection {
		ch = m.beginChange(start.Line, end.Line-start.Line+1)
		m.deleteRange(start, end)
	} else if m.lastEditType == editTyping && !unicode.IsSpace(r) && !unicode.IsPunct(r) && m.coalesceTyping(r) {
		m.lastEditType = editTyping
		return
	} else {
		coalesce = m.lastEditType == editTyping && !unicode.IsSpace(r) && !unicode.IsPunct(r)
		ch = m.beginChange(m.Cursor.Line, 1)
	}
	m.lastEditType = editTyping
	if unicode.IsSpace(r) || unicode.IsPunct(r) {
		m.lastEditType = editNone
	}
	m.insertRuneWithoutSnapshot(r)
	m.normalizeEndingAt(m.Cursor.Line)
	m.finishChange(ch, 1, true, coalesce)
}

// coalesceTyping extends the previous typing history entry in place when
// the new rune continues the same run on the same line, avoiding full-line
// snapshots of the edited line on every keystroke.
func (m *Model) coalesceTyping(r rune) bool {
	if len(m.undoStack) == 0 || len(m.redoStack) != 0 {
		return false
	}
	top := &m.undoStack[len(m.undoStack)-1]
	if !top.typing || top.start != m.Cursor.Line || len(top.inserted) != 1 || len(top.removed) != 1 || top.cursorAfter != m.Cursor {
		return false
	}
	m.insertRuneWithoutSnapshot(r)
	m.normalizeEndingAt(m.Cursor.Line)
	top.inserted[0] = append(top.inserted[0][:m.Cursor.Col-1], append([]rune{r}, top.inserted[0][m.Cursor.Col-1:]...)...)
	top.cursorAfter = m.Cursor
	top.selAfter = normalizedSelection(m.Selection, m.Cursor)
	top.storedBytes += utf8.RuneLen(r)
	m.historyBytes += utf8.RuneLen(r)
	m.byteCount += utf8.RuneLen(r)
	m.content.replaceRange(top.start, 1, [][2]uint64{m.lineValue(top.start)})
	m.contentRevision++
	m.ensureCursorVisible()
	m.evictHistory()
	return true
}

// InsertString inserts multiple lines/characters at cursor position.
func (m *Model) InsertString(s string) {
	if strings.ContainsRune(s, '\r') {
		s = notetext.Split(s).Text
	}
	if !m.allowInsertion(s) {
		return
	}
	start, end, hasSelection := m.SelectedSpan()
	var ch undoChange
	if hasSelection {
		ch = m.beginChange(start.Line, end.Line-start.Line+1)
		m.deleteRange(start, end)
	} else {
		ch = m.beginChange(m.Cursor.Line, 1)
	}
	m.lastEditType = editOther
	if !strings.ContainsRune(s, '\n') {
		runes := []rune(s)
		line := m.Lines[m.Cursor.Line]
		merged := make([]rune, 0, len(line)+len(runes))
		merged = append(merged, line[:m.Cursor.Col]...)
		merged = append(merged, runes...)
		merged = append(merged, line[m.Cursor.Col:]...)
		m.Lines[m.Cursor.Line] = merged
		m.Cursor.Col += len(runes)
		m.updateStickyCol()
		m.Selection = Selection{Anchor: m.Cursor, Active: false}
		m.normalizeEndingAt(m.Cursor.Line)
		m.finishChange(ch, 1, false, false)
		return
	}
	ending := m.nearestEnding()
	segments := strings.Split(s, "\n")
	line := m.Lines[m.Cursor.Line]
	first := make([]rune, 0, m.Cursor.Col+len(segments[0]))
	first = append(first, line[:m.Cursor.Col]...)
	first = append(first, []rune(segments[0])...)
	last := make([]rune, 0, len(segments[len(segments)-1])+len(line)-m.Cursor.Col)
	last = append(last, []rune(segments[len(segments)-1])...)
	last = append(last, line[m.Cursor.Col:]...)
	newLines := make([][]rune, 0, len(m.Lines)+len(segments)-1)
	newLines = append(newLines, m.Lines[:m.Cursor.Line]...)
	newLines = append(newLines, first)
	for _, segment := range segments[1 : len(segments)-1] {
		newLines = append(newLines, []rune(segment))
	}
	newLines = append(newLines, last)
	newLines = append(newLines, m.Lines[m.Cursor.Line+1:]...)
	m.Lines = newLines
	if m.preserveEndings {
		newEndings := make([]notetext.Ending, 0, len(m.endings)+len(segments)-1)
		newEndings = append(newEndings, m.endings[:m.Cursor.Line]...)
		for range segments[1:] {
			newEndings = append(newEndings, ending)
		}
		newEndings = append(newEndings, m.endings[m.Cursor.Line:]...)
		m.endings = newEndings
	}
	m.Cursor = Point{Line: m.Cursor.Line + len(segments) - 1, Col: len([]rune(segments[len(segments)-1]))}
	m.updateStickyCol()
	m.Selection = Selection{Anchor: m.Cursor, Active: false}
	m.normalizeEndingAt(m.Cursor.Line)
	m.finishChange(ch, len(segments), false, false)
}

func (m *Model) insertRuneWithoutSnapshot(r rune) {
	line := m.Lines[m.Cursor.Line]
	col := m.Cursor.Col
	line = append(line, 0)
	copy(line[col+1:], line[col:])
	line[col] = r
	m.Lines[m.Cursor.Line] = line
	m.Cursor.Col++
	m.updateStickyCol()
	m.Selection = Selection{Anchor: m.Cursor, Active: false}
}

func (m *Model) insertNewlineWithoutSnapshot(ending notetext.Ending) {
	if m.preserveEndings {
		m.endings = slices.Insert(m.endings, m.Cursor.Line, ending)
	}
	current := m.Lines[m.Cursor.Line]
	left := append([]rune{}, current[:m.Cursor.Col]...)
	right := append([]rune{}, current[m.Cursor.Col:]...)
	m.Lines[m.Cursor.Line] = left
	newLines := make([][]rune, 0, len(m.Lines)+1)
	newLines = append(newLines, m.Lines[:m.Cursor.Line+1]...)
	newLines = append(newLines, right)
	newLines = append(newLines, m.Lines[m.Cursor.Line+1:]...)
	m.Lines = newLines
	m.Cursor.Line++
	m.Cursor.Col = 0
	m.StickyCol = 0
	m.Selection = Selection{Anchor: m.Cursor, Active: false}
}

func (m *Model) insertNewline() {
	if !m.allowInsertion("\n") {
		return
	}
	start, end, hasSelection := m.SelectedSpan()
	var ch undoChange
	if hasSelection {
		ch = m.beginChange(start.Line, end.Line-start.Line+1)
		m.deleteRange(start, end)
	} else {
		ch = m.beginChange(m.Cursor.Line, 1)
	}
	m.lastEditType = editOther
	m.insertNewlineWithoutSnapshot(m.nearestEnding())
	m.finishChange(ch, 2, false, false)
}

func (m *Model) clampCursor() {
	if m.Cursor.Line < 0 {
		m.Cursor.Line = 0
	}
	if m.Cursor.Line >= len(m.Lines) {
		m.Cursor.Line = len(m.Lines) - 1
	}
	if m.Cursor.Col < 0 {
		m.Cursor.Col = 0
	}
	lineLen := len(m.Lines[m.Cursor.Line])
	if m.Cursor.Col > lineLen {
		m.Cursor.Col = lineLen
	}
}

func (m *Model) ensureCursorVisible() {
	m.clampCursor()

	cursorRowIdx := m.cursorVisualRow()

	for m.Cursor.Line < m.TopLine || (m.Cursor.Line == m.TopLine && cursorRowIdx < m.TopRowOffset) {
		if m.TopRowOffset > 0 {
			m.TopRowOffset--
		} else if m.TopLine > 0 {
			m.TopLine--
			m.TopRowOffset = len(m.getVisualRows(m.TopLine)) - 1
		} else {
			break
		}
	}

	visibleHeight := m.Height
	if visibleHeight < 1 {
		visibleHeight = 1
	}

	rowsBetween := 0
	if m.TopLine == m.Cursor.Line {
		rowsBetween = cursorRowIdx - m.TopRowOffset
	} else {
		rowsBetween = len(m.getVisualRows(m.TopLine)) - m.TopRowOffset + cursorRowIdx
		for line := m.TopLine + 1; line < m.Cursor.Line; line++ {
			rowsBetween += len(m.getVisualRows(line))
		}
	}
	topRows := len(m.getVisualRows(m.TopLine))
	for rowsBetween >= visibleHeight {
		rowsBetween--
		if m.TopRowOffset+1 < topRows {
			m.TopRowOffset++
		} else {
			m.TopLine++
			m.TopRowOffset = 0
			topRows = len(m.getVisualRows(m.TopLine))
		}
	}
}

func (m Model) cursorVisualRow() int {
	cursorRows := m.getVisualRows(m.Cursor.Line)
	for i, r := range cursorRows {
		if m.Cursor.Col >= r.startCol && m.Cursor.Col <= r.endCol {
			if m.Cursor.Col == r.endCol && i < len(cursorRows)-1 {
				continue
			}
			return i
		}
	}
	return 0
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func (m *Model) moveWordLeft() {
	if m.Cursor.Col == 0 {
		if m.Cursor.Line > 0 {
			m.Cursor.Line--
			m.Cursor.Col = len(m.Lines[m.Cursor.Line])
		}
		m.updateStickyCol()
		return
	}
	line := m.Lines[m.Cursor.Line]
	col := m.Cursor.Col - 1
	for col > 0 && unicode.IsSpace(line[col]) {
		col--
	}
	inWord := isWordChar(line[col])
	for col > 0 && isWordChar(line[col-1]) == inWord && !unicode.IsSpace(line[col-1]) {
		col--
	}
	m.Cursor.Col = col
	m.StickyCol = col
}

func (m *Model) moveWordRight() {
	line := m.Lines[m.Cursor.Line]
	if m.Cursor.Col >= len(line) {
		if m.Cursor.Line < len(m.Lines)-1 {
			m.Cursor.Line++
			m.Cursor.Col = 0
		}
		m.updateStickyCol()
		return
	}
	col := m.Cursor.Col
	for col < len(line) && unicode.IsSpace(line[col]) {
		col++
	}
	if col < len(line) {
		inWord := isWordChar(line[col])
		for col < len(line) && isWordChar(line[col]) == inWord && !unicode.IsSpace(line[col]) {
			col++
		}
	}
	m.Cursor.Col = col
	m.StickyCol = col
}

// Update handles tea messages for navigation and editing.
func (m *Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.Focused {
		return *m, nil
	}
	switch k := msg.(type) {
	case mouseEvent:
		m.handleMouse(k)
	case tea.MouseClickMsg:
		m.handleMouse(normalizeMouse(k.Mouse(), mousePress))
	case tea.MouseReleaseMsg:
		m.handleMouse(normalizeMouse(k.Mouse(), mouseRelease))
	case tea.MouseMotionMsg:
		m.handleMouse(normalizeMouse(k.Mouse(), mouseMotion))
	case tea.MouseWheelMsg:
		m.handleMouse(normalizeMouse(k.Mouse(), mousePress))
	case tea.KeyPressMsg:
		m.handleKey(k)
	case tea.PasteMsg:
		m.lastEditType = editNone
		m.InsertString(k.Content)
	}
	return *m, nil
}

func (m *Model) handleMouse(msg mouseEvent) {
	m.lastEditType = editNone
	if msg.Button == mouseWheelUp {
		if m.TopLine > 0 {
			m.TopLine -= 3
			if m.TopLine < 0 {
				m.TopLine = 0
			}
		}
		return
	}
	if msg.Button == mouseWheelDown {
		maxTop := max(len(m.Lines)-m.Height, 0)
		if m.TopLine < maxTop {
			m.TopLine += 3
			if m.TopLine > maxTop {
				m.TopLine = maxTop
			}
		}
		return
	}

	if msg.Y < 0 {
		return
	}
	pos := m.pointFromVisual(msg.X, msg.Y)

	switch msg.Action {
	case mousePress:
		now := time.Now()
		if now.Sub(m.lastClickTime) < 400*time.Millisecond && pos.Line == m.lastClickPos.Line {
			m.clickCount++
		} else {
			m.clickCount = 1
		}
		m.lastClickTime = now
		m.lastClickPos = pos

		m.Cursor = pos
		m.updateStickyCol()
		m.isDragging = true

		if m.clickCount == 2 {
			l := m.Lines[pos.Line]
			startCol, endCol := pos.Col, pos.Col
			if len(l) > 0 {
				if startCol >= len(l) {
					startCol = len(l) - 1
				}
				endCol = startCol
				if isWordChar(l[startCol]) {
					for startCol > 0 && isWordChar(l[startCol-1]) {
						startCol--
					}
					for endCol < len(l) && isWordChar(l[endCol]) {
						endCol++
					}
				} else if unicode.IsSpace(l[startCol]) {
					for startCol > 0 && unicode.IsSpace(l[startCol-1]) {
						startCol--
					}
					for endCol < len(l) && unicode.IsSpace(l[endCol]) {
						endCol++
					}
				} else {
					for startCol > 0 && !isWordChar(l[startCol-1]) && !unicode.IsSpace(l[startCol-1]) {
						startCol--
					}
					for endCol < len(l) && !isWordChar(l[endCol]) && !unicode.IsSpace(l[endCol]) {
						endCol++
					}
				}
			} else {
				startCol, endCol = 0, 0
			}
			m.Selection = Selection{Anchor: Point{Line: pos.Line, Col: startCol}, Active: true}
			m.Cursor = Point{Line: pos.Line, Col: endCol}
			m.updateStickyCol()
		} else if m.clickCount >= 3 {
			m.Selection = Selection{Anchor: Point{Line: pos.Line, Col: 0}, Active: true}
			m.Cursor = Point{Line: pos.Line, Col: len(m.Lines[pos.Line])}
			m.updateStickyCol()
		} else {
			m.Selection = Selection{Anchor: pos, Active: true}
		}
		m.ensureCursorVisible()

	case mouseMotion:
		if m.isDragging {
			m.Cursor = pos
			m.updateStickyCol()
			m.Selection.Active = true
			m.ensureCursorVisible()
		}

	case mouseRelease:
		m.isDragging = false
		if m.Selection.Anchor == m.Cursor && m.clickCount == 1 {
			m.Selection.Active = false
		}
	}
}

func isShiftKey(msg tea.KeyPressMsg) bool {
	if msg.Mod&tea.ModShift == 0 {
		return false
	}
	switch msg.Code {
	case tea.KeyLeft, tea.KeyRight, tea.KeyUp, tea.KeyDown, tea.KeyHome, tea.KeyEnd:
		return true
	default:
		return false
	}
}

func (m *Model) handleKey(msg tea.KeyPressMsg) {
	shift := isShiftKey(msg)
	keyStr := msg.String()

	if shift {
		if !m.Selection.Active {
			m.Selection = Selection{Anchor: m.Cursor, Active: true}
		}
	}

	switch keyStr {
	case "left", "shift+left":
		m.lastEditType = editNone
		if !shift && m.Selection.Active {
			start, _, _ := m.SelectedSpan()
			m.Cursor = start
			m.Selection = Selection{Anchor: start, Active: false}
		} else {
			if m.Cursor.Col > 0 {
				m.Cursor.Col--
			} else if m.Cursor.Line > 0 {
				m.Cursor.Line--
				m.Cursor.Col = len(m.Lines[m.Cursor.Line])
			}
			if !shift {
				m.Selection = Selection{Anchor: m.Cursor, Active: false}
			}
		}
		m.updateStickyCol()

	case "right", "shift+right":
		m.lastEditType = editNone
		if !shift && m.Selection.Active {
			_, end, _ := m.SelectedSpan()
			m.Cursor = end
			m.Selection = Selection{Anchor: end, Active: false}
		} else {
			if m.Cursor.Col < len(m.Lines[m.Cursor.Line]) {
				m.Cursor.Col++
			} else if m.Cursor.Line < len(m.Lines)-1 {
				m.Cursor.Line++
				m.Cursor.Col = 0
			}
			if !shift {
				m.Selection = Selection{Anchor: m.Cursor, Active: false}
			}
		}
		m.updateStickyCol()

	case "pgup", "shift+pgup":
		m.lastEditType = editNone
		m.Cursor.Line -= m.Height
		if m.Cursor.Line < 0 {
			m.Cursor.Line = 0
		}
		lineLen := len(m.Lines[m.Cursor.Line])
		m.Cursor.Col = min(lineLen, m.StickyCol)
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "pgdown", "shift+pgdown":
		m.lastEditType = editNone
		m.Cursor.Line += m.Height
		if m.Cursor.Line >= len(m.Lines) {
			m.Cursor.Line = len(m.Lines) - 1
		}
		lineLen := len(m.Lines[m.Cursor.Line])
		if m.StickyCol > lineLen {
			m.Cursor.Col = lineLen
		} else {
			m.Cursor.Col = m.StickyCol
		}
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "up", "shift+up":
		m.lastEditType = editNone
		if m.Cursor.Line > 0 {
			m.Cursor.Line--
			lineLen := len(m.Lines[m.Cursor.Line])
			if m.StickyCol > lineLen {
				m.Cursor.Col = lineLen
			} else {
				m.Cursor.Col = m.StickyCol
			}
		}
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "down", "shift+down":
		m.lastEditType = editNone
		if m.Cursor.Line < len(m.Lines)-1 {
			m.Cursor.Line++
			lineLen := len(m.Lines[m.Cursor.Line])
			if m.StickyCol > lineLen {
				m.Cursor.Col = lineLen
			} else {
				m.Cursor.Col = m.StickyCol
			}
		}
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "home", "shift+home":
		m.lastEditType = editNone
		m.Cursor.Col = 0
		m.StickyCol = 0
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "end", "shift+end":
		m.lastEditType = editNone
		m.Cursor.Col = len(m.Lines[m.Cursor.Line])
		m.updateStickyCol()
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "ctrl+left", "ctrl+shift+left":
		m.lastEditType = editNone
		m.moveWordLeft()
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "ctrl+right", "ctrl+shift+right":
		m.lastEditType = editNone
		m.moveWordRight()
		if !shift {
			m.Selection = Selection{Anchor: m.Cursor, Active: false}
		}

	case "ctrl+z":
		m.Undo()

	case "ctrl+r", "ctrl+y", "ctrl+shift+z":
		m.Redo()

	case "ctrl+c":
		if m.Selection.Active {
			text := m.SelectedText()
			internalClipboard = text
			_ = clipboard.WriteAll(text)
		}

	case "ctrl+x":
		if m.Selection.Active {
			text := m.SelectedText()
			internalClipboard = text
			_ = clipboard.WriteAll(text)
			m.DeleteSelection()
		}

	case "ctrl+v":
		text, err := clipboard.ReadAll()
		if err != nil || text == "" {
			text = internalClipboard
		}
		if text != "" {
			m.InsertString(text)
		}

	case "ctrl+backspace":
		if !m.DeleteSelection() {
			orig, origSel := m.Cursor, m.Selection
			m.Selection = Selection{Anchor: orig, Active: true}
			m.moveWordLeft()
			if start, end, ok := m.SelectedSpan(); ok {
				ch := m.beginChange(start.Line, end.Line-start.Line+1)
				ch.cursorBefore, ch.selBefore = orig, origSel
				m.lastEditType = editOther
				m.deleteRange(start, end)
				m.finishChange(ch, 1, false, false)
			}
		}

	case "ctrl+delete":
		if !m.DeleteSelection() {
			orig, origSel := m.Cursor, m.Selection
			m.Selection = Selection{Anchor: orig, Active: true}
			m.moveWordRight()
			if start, end, ok := m.SelectedSpan(); ok {
				ch := m.beginChange(start.Line, end.Line-start.Line+1)
				ch.cursorBefore, ch.selBefore = orig, origSel
				m.lastEditType = editOther
				m.deleteRange(start, end)
				m.finishChange(ch, 1, false, false)
			}
		}

	case "backspace":
		if !m.DeleteSelection() {
			m.lastEditType = editOther
			if m.Cursor.Col > 0 {
				ch := m.beginChange(m.Cursor.Line, 1)
				line := m.Lines[m.Cursor.Line]
				m.Lines[m.Cursor.Line] = append(line[:m.Cursor.Col-1], line[m.Cursor.Col:]...)
				m.Cursor.Col--
				m.updateStickyCol()
				m.finishChange(ch, 1, false, false)
			} else if m.Cursor.Line > 0 {
				ch := m.beginChange(m.Cursor.Line-1, 2)
				prevLen := len(m.Lines[m.Cursor.Line-1])
				m.Lines[m.Cursor.Line-1] = append(m.Lines[m.Cursor.Line-1], m.Lines[m.Cursor.Line]...)
				m.Lines = append(m.Lines[:m.Cursor.Line], m.Lines[m.Cursor.Line+1:]...)
				if m.preserveEndings {
					m.endings = slices.Delete(m.endings, m.Cursor.Line-1, m.Cursor.Line)
				}
				m.Cursor.Line--
				m.Cursor.Col = prevLen
				m.updateStickyCol()
				m.finishChange(ch, 1, false, false)
			}
		}

	case "delete":
		if !m.DeleteSelection() {
			m.lastEditType = editOther
			line := m.Lines[m.Cursor.Line]
			if m.Cursor.Col < len(line) {
				ch := m.beginChange(m.Cursor.Line, 1)
				m.Lines[m.Cursor.Line] = append(line[:m.Cursor.Col], line[m.Cursor.Col+1:]...)
				m.finishChange(ch, 1, false, false)
			} else if m.Cursor.Line < len(m.Lines)-1 {
				ch := m.beginChange(m.Cursor.Line, 2)
				m.Lines[m.Cursor.Line] = append(m.Lines[m.Cursor.Line], m.Lines[m.Cursor.Line+1]...)
				m.Lines = append(m.Lines[:m.Cursor.Line+1], m.Lines[m.Cursor.Line+2:]...)
				if m.preserveEndings {
					m.endings = slices.Delete(m.endings, m.Cursor.Line, m.Cursor.Line+1)
				}
				m.finishChange(ch, 1, false, false)
			}
		}

	case "enter":
		m.insertNewline()

	case "tab":
		m.InsertString("  ")

	default:
		if msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 && msg.Text != "" && !m.allowInsertion(msg.Text) {
			return
		}
		if msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 && msg.Text != "" && !unicode.IsControl([]rune(msg.Text)[0]) {
			for _, r := range msg.Text {
				m.InsertRune(r)
			}
		}
	}

	m.normalizeEndingAt(m.Cursor.Line)
	m.ensureCursorVisible()
}

// View renders the visible lines within the viewport height and width.
func (m Model) View() string {
	if len(m.Lines) == 0 {
		return ""
	}
	start, end, hasSelection := m.SelectedSpan()
	var renderedLines []string

	visibleHeight := m.Height
	if visibleHeight < 1 {
		visibleHeight = 1
	}

	lineIdx := m.TopLine
	rowOffset := m.TopRowOffset
	var fence markdownFence
	for _, line := range m.Lines[:min(max(lineIdx, 0), len(m.Lines))] {
		fence.consume(line)
	}
	var lineRoles []markdownRole
	styledLine := -1

	for i := 0; i < visibleHeight; i++ {
		if lineIdx >= len(m.Lines) {
			break
		}
		rows := m.getVisualRows(lineIdx)
		if rowOffset >= len(rows) {
			lineIdx++
			rowOffset = 0
			i--
			continue
		}

		r := rows[rowOffset]
		lineRunes := m.Lines[lineIdx]
		if styledLine != lineIdx {
			var next []rune
			if lineIdx+1 < len(m.Lines) {
				next = m.Lines[lineIdx+1]
			}
			lineRoles = markdownLineRoles(lineRunes, next, &fence)
			styledLine = lineIdx
		}
		var sb strings.Builder
		var run strings.Builder
		isCursorLine := m.Focused && lineIdx == m.Cursor.Line
		if gutter := m.gutterColumns(); gutter > 0 {
			if isCursorLine {
				sb.WriteString(m.FocusBarStyle.Render(m.focusBarGlyph()))
				sb.WriteString(" ")
			} else {
				sb.WriteString("  ")
			}
		}
		var currentRole markdownRole
		currentOverlay := 0
		flush := func() {
			if run.Len() == 0 {
				return
			}
			text := run.String()
			switch currentOverlay {
			case 1:
				text = m.SelectStyle.Render(text)
			case 2:
				text = m.MatchStyle.Render(text)
			case 4:
				text = m.ActiveMatchStyle.Render(text)
			case 3:
				style := m.CursorStyle
				if color := m.markdown[currentRole].GetForeground(); color != nil {
					style = style.Foreground(color)
				}
				text = style.Render(text)
			case 5:
				style := m.CursorLineStyle
				if color := m.markdown[currentRole].GetForeground(); color != nil {
					style = style.Foreground(color)
				}
				text = style.Render(text)
			default:
				text = m.markdown[currentRole].Render(text)
			}
			sb.WriteString(text)
			run.Reset()
		}
		currentX := 0

		// Render the visual row
		for colIdx := r.startCol; colIdx < r.endCol; colIdx++ {
			pt := Point{Line: lineIdx, Col: colIdx}
			charRune := lineRunes[colIdx]

			isSelected := hasSelection && (pointLess(start, pt) || start == pt) && pointLess(pt, end)
			isCursor := m.Focused && pt == m.Cursor && !hasSelection

			charStr := string(charRune)
			charWidth := runeDisplayWidth(charRune, currentX)

			if charRune == '\t' {
				charStr = strings.Repeat(" ", charWidth)
			} else if unicode.IsControl(charRune) {
				charStr = ""
			}

			overlay := 0
			if m.isActiveMatch(pt) {
				overlay = 4
			} else if m.isSearchMatch(pt) {
				overlay = 2
			} else if isSelected {
				overlay = 1
			} else if isCursor {
				overlay = 3
				if charStr == "" {
					charStr = " "
				}
			} else if isCursorLine {
				overlay = 5
			}
			role := lineRoles[colIdx]
			if role != currentRole || overlay != currentOverlay {
				flush()
				currentRole, currentOverlay = role, overlay
			}
			run.WriteString(charStr)
			currentX += charWidth
		}
		flush()

		// Handle trailing cursor or selection at the end of the logical line
		if rowOffset == len(rows)-1 {
			pt := Point{Line: lineIdx, Col: r.endCol}
			isCursor := m.Focused && pt == m.Cursor && !hasSelection
			isLineBreakSelected := hasSelection && (pointLess(start, pt) || start == pt) && pointLess(pt, end)

			if isCursor {
				sb.WriteString(m.CursorStyle.Render(" "))
			} else if isLineBreakSelected {
				sb.WriteString(m.SelectStyle.Render(" "))
			} else if isCursorLine && r.startCol == r.endCol {
				sb.WriteString(m.CursorLineStyle.Render(" "))
			}
		}

		renderedLines = append(renderedLines, sb.String())

		rowOffset++
		if rowOffset >= len(rows) {
			lineIdx++
			rowOffset = 0
		}
	}

	if len(renderedLines) == 0 && len(m.Lines) == 1 && len(m.Lines[0]) == 0 && m.Placeholder != "" {
		return m.Style.Render(m.Placeholder)
	}

	return strings.Join(renderedLines, "\n")
}
