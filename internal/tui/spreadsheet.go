package tui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/recovery"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

const (
	spreadsheetColumnWidth = 12
	// spreadsheetChromeLines counts the header, shortcut strip, formula bar,
	// frame borders, column header, sheet-tab footer, and status lines
	// surrounding the grid.
	spreadsheetChromeLines = 8
)

type spreadsheetLoadedMsg struct {
	seq  int
	book spreadsheet.Spreadsheet
	err  error
}

type spreadsheetHistoryMsg struct {
	seq         int
	description string
	err         error
}

type spreadsheetSavedMsg struct {
	seq        int
	book       spreadsheet.Spreadsheet
	err        error
	cleanupErr error
}

type spreadsheetCloseFinishedMsg struct {
	seq int
	err error
}

type spreadsheetAutosaveTickMsg struct{ session uint64 }

type spreadsheetAutosaveFinishedMsg struct {
	session uint64
	err     error
	cleared bool
}

type spreadsheetEmbeddedFinishedMsg struct {
	workbook         spreadsheet.Workbook
	committed        bool
	chartReferenceID string
}

type spreadsheetSearchMatch struct {
	sheet, row, column int
}

// spreadsheetGrid holds viewport navigation, selection, and value display state.
type spreadsheetGrid struct {
	sheet         int
	row, column   int
	rowOffset     int
	columnOffset  int
	width, height int
	values        map[[2]int]string
	showFormulas  bool
	find          findBar
	searchMatches []spreadsheetSearchMatch
	searchMatch   int
	gridClicks    mouseClickTracker
	// sheetTabStart is the first sheet index in the bottom tab strip window.
	// It scrolls independently of the active sheet; syncSheetTabStart keeps
	// the active tab visible whenever the active sheet or width changes.
	sheetTabStart int
	// suppressTabs is set on the throwaway grid copy used by the chart form,
	// whose height accounting predates the tab row.
	suppressTabs bool
}

// spreadsheetAsync holds status, error messages, and async operation tracking.
type spreadsheetAsync struct {
	pending             bool
	seq                 int
	status              string
	errMessage          string
	pendingShortcut     string
	loadedStatus        string
	activity            activity
	chartActivity       activity
	newOperationContext func() (context.Context, context.CancelFunc)
	cancelOperation     context.CancelFunc
}

// spreadsheetModel is a single-workbook grid editor. It owns only UI state;
// it reads and edits the workbook file through the spreadsheet service.
type spreadsheetModel struct {
	service  *spreadsheet.Service
	theme    Theme
	path     string
	embedded bool
	book     spreadsheet.Spreadsheet
	baseline spreadsheet.Spreadsheet
	// bookEqualsBaseline reports whether the buffer still matches the state
	// recorded by the last setBook (load, save, history, or recovery).
	bookEqualsBaseline bool
	loaded             bool
	editing            bool
	input              textinput.Model
	pdfInput           textinput.Model
	pdfStore           PDFExportStore
	lastPDFPath        string
	pdfPrompt          promptKind
	pdfOverwritePath   string
	pdfPending         bool
	pdfFocus           int
	pdfConfirm         confirmFocus
	clipboard          *spreadsheet.CellClipboard
	clipboardRead      func() (string, error)
	clipboardWrite     func(string) error
	selecting          bool
	selectionRow       int
	selectionColumn    int
	rowColPicker       *picker
	sheetDeletePending bool
	sheetDeleteFocus   confirmFocus
	sheetDeleteHits    []hitRect
	sheetDeleteRow     int
	rangeActionHits    []hitRect
	dragAnchor         bool
	dragSelecting      bool
	charts             spreadsheetChartUI
	gridChartSeq       uint64
	gridChartDirty     bool
	gridCharts         map[[2]int][]string
	gridChartInfo      map[[2]int]string

	undoLimit  int
	closeFocus confirmFocus
	// workbookBufferEntry keeps the buffer state together with its saved flag
	// so undo and redo can restore it.
	bufferUndo   []workbookBufferEntry
	bufferRedo   []workbookBufferEntry
	closeWarning bool

	recoveryStore          recovery.Store
	autosaveSession        uint64
	autosaveCancel         context.CancelFunc
	autosaveActive         bool
	recoveryCleanupPending bool
	closing                bool
	draftStored            bool
	autosaveScheduler      func(uint64) tea.Cmd
	helpState              helpOverlay

	spreadsheetGrid
	spreadsheetAsync
}

func newSpreadsheetModel(service *spreadsheet.Service, path string, theme Theme, undoLimit int) *spreadsheetModel {
	input := textinput.New()
	input.Prompt = ""
	input.CharLimit = spreadsheet.MaxFormulaLength + 1
	pdfInput := textinput.New()
	pdfInput.CharLimit = 64 << 10
	if undoLimit < 1 {
		undoLimit = 100
	}
	m := &spreadsheetModel{
		service:        service,
		path:           path,
		theme:          theme,
		input:          input,
		undoLimit:      undoLimit,
		pdfInput:       pdfInput,
		clipboardRead:  readSystemClipboard,
		clipboardWrite: writeSystemClipboard,
		spreadsheetGrid: spreadsheetGrid{
			find:        newFindBar(theme),
			searchMatch: -1,
		},
	}
	m.newOperationContext = func() (context.Context, context.CancelFunc) {
		return context.WithCancel(context.Background())
	}
	m.activity = newActivity()
	m.chartActivity = newActivity()
	return m
}

func newEmbeddedSpreadsheetModel(book spreadsheet.Workbook, activeSheet int, theme Theme, undoLimit int) *spreadsheetModel {
	m := newSpreadsheetModel(nil, "", theme, undoLimit)
	m.embedded = true
	book = book.Clone()
	m.book = spreadsheet.Spreadsheet{
		Version: spreadsheet.FileVersion,
		Sheets:  book.Sheets,
		Charts:  append([]spreadsheet.Chart(nil), book.Charts...),
	}
	m.baseline = cloneSpreadsheetState(m.book)
	m.loaded = true
	m.bookEqualsBaseline = true
	if len(m.book.Sheets) > 0 {
		m.sheet = min(max(activeSheet, 0), len(m.book.Sheets)-1)
	}
	m.computeValues()
	m.normalizeSpanCursor()
	return m
}

func (m *spreadsheetModel) startAutosaveSession() {
	m.autosaveSession++
	m.autosaveActive = false
	if m.autosaveCancel != nil {
		m.autosaveCancel()
		m.autosaveCancel = nil
	}
}

func (m *spreadsheetModel) scheduleAutosave(session uint64) tea.Cmd {
	if m.recoveryStore == nil || m.autosaveScheduler == nil ||
		session != m.autosaveSession || !m.autosaveActive || m.pending || m.closing || !m.dirty() {
		return nil
	}
	return m.autosaveScheduler(session)
}

func (m *spreadsheetModel) stopAutosave() { m.startAutosaveSession() }

func (m *spreadsheetModel) syncAutosave() tea.Cmd {
	if m.recoveryStore == nil || m.pending || m.closing {
		return nil
	}
	if !m.dirty() {
		m.stopAutosave()
		if !m.draftStored || m.recoveryCleanupPending {
			return nil
		}
		return m.deleteRecoveryDraft()
	}
	if m.recoveryCleanupPending || m.autosaveActive {
		return nil
	}
	m.startAutosaveSession()
	m.autosaveActive = true
	return m.scheduleAutosave(m.autosaveSession)
}

func (m *spreadsheetModel) saveRecovery(session uint64) tea.Cmd {
	if m.recoveryStore == nil || session != m.autosaveSession || !m.autosaveActive ||
		m.pending || m.closing || !m.dirty() {
		return nil
	}
	pendingInput := ""
	if m.editing {
		pendingInput = m.input.Value()
	}
	baseline, dirty := cloneSpreadsheetState(m.baseline), cloneSpreadsheetState(m.book)
	data := spreadsheetRecoveryData{
		Baseline:         baseline,
		BaselineBody:     m.baseline.Body,
		BaselineBlocks:   baseline.Blocks,
		Dirty:            dirty,
		DirtyBody:        m.book.Body,
		DirtyBlocks:      dirty.Blocks,
		ActiveSheet:      m.sheet,
		CursorRow:        m.row,
		CursorCol:        m.column,
		Editing:          m.editing,
		PendingCellInput: pendingInput,
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.autosaveCancel = cancel
	store := m.recoveryStore
	draft := recovery.Draft{
		Path: m.path, Kind: string(artifact.SpreadsheetKind), UpdatedAt: time.Now().UTC(),
	}
	m.draftStored = true
	return func() tea.Msg {
		encoded, err := json.Marshal(data)
		if err == nil {
			draft.Data = encoded
			err = store.SaveRecovery(ctx, draft)
		}
		return spreadsheetAutosaveFinishedMsg{session: session, err: err}
	}
}

func (m *spreadsheetModel) deleteRecoveryDraft() tea.Cmd {
	m.recoveryCleanupPending = true
	session := m.autosaveSession
	store, path := m.recoveryStore, m.path
	return func() tea.Msg {
		return spreadsheetAutosaveFinishedMsg{
			session: session, err: store.DeleteRecovery(context.Background(), path), cleared: true,
		}
	}
}

func (m *spreadsheetModel) Init() tea.Cmd {
	if m.embedded {
		return nil
	}
	return m.load()
}

func (m *spreadsheetModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	model, cmd := m.update(message)
	if m.gridChartDirty && m.loaded {
		m.gridChartDirty = false
		if len(m.book.Charts) > 0 {
			return model, tea.Batch(cmd, m.prepareGridCharts())
		}
		m.chartActivity.finish()
	}
	return model, cmd
}

func (m *spreadsheetModel) update(message tea.Msg) (tea.Model, tea.Cmd) {
	message = normalizeTerminalKey(message)
	switch msg := message.(type) {
	case activityTickMsg:
		return m, tea.Batch(m.activity.update(msg), m.chartActivity.update(msg))
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.SetWidth(max(1, m.width-12))
		m.resizePDFPrompt()
		m.syncSheetTabStart()
		m.scrollToSelection()
		if m.charts.mode == chartForm {
			m.resizeChartForm()
			return m, m.renderChartFormPreview()
		}
		return m, nil
	case spreadsheetLoadedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			return m, m.setError("Load failed", msg.err)
		}
		m.setBook(msg.book)
		if m.loadedStatus != "" {
			text := m.loadedStatus
			m.loadedStatus = ""
			m.status = ""
			return m, m.activity.succeed(text)
		}
		m.activity.finish()
		m.status = ""
		return m, nil
	case spreadsheetSavedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			return m, tea.Batch(m.setError("Save failed", msg.err), m.syncAutosave())
		}
		selecting, selectionRow, selectionColumn := m.selecting, m.selectionRow, m.selectionColumn
		m.setBook(msg.book)
		m.selecting, m.selectionRow, m.selectionColumn = selecting, selectionRow, selectionColumn
		m.status = ""
		m.draftStored = msg.cleanupErr != nil
		savedText := "Saved spreadsheet"
		if msg.cleanupErr != nil {
			savedText += " (could not remove recovery draft: " + msg.cleanupErr.Error() + ")"
		}
		return m, m.activity.succeed(savedText)
	case spreadsheetCloseFinishedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			m.closing = false
			errCmd := m.setError("Discard autosaved draft", msg.err)
			if m.dirty() {
				return m, tea.Batch(errCmd, m.syncAutosave())
			}
			return m, errCmd
		}
		m.draftStored = false
		return m, tea.Quit
	case spreadsheetHistoryMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			return m, m.setError("History failed", msg.err)
		}
		cmd := m.load()
		m.loadedStatus = msg.description
		return m, cmd
	case spreadsheetPDFExportedMsg:
		return m, m.spreadsheetPDFExported(msg)
	case spreadsheetChartFormPreviewMsg:
		m.chartFormPreviewed(msg)
		return m, nil
	case spreadsheetChartFormPreviewRequest:
		return m, m.prepareChartFormPreview(msg)
	case spreadsheetGridChartsMsg:
		m.chartActivity.finishOwned(gridChartOwner(msg.seq))
		if msg.seq == m.gridChartSeq {
			m.gridCharts = msg.charts
			m.gridChartInfo = msg.info
		}
		return m, nil
	case spreadsheetClipboardWriteMsg:
		if msg.err != nil {
			m.status = "Copied internally; system clipboard unavailable"
		}
		return m, nil
	case spreadsheetClipboardReadMsg:
		return m, m.spreadsheetClipboardRead(msg)
	case spreadsheetAutosaveTickMsg:
		if msg.session == m.autosaveSession && m.autosaveActive && m.dirty() {
			return m, m.saveRecovery(msg.session)
		}
		return m, nil
	case spreadsheetAutosaveFinishedMsg:
		if msg.cleared {
			m.recoveryCleanupPending = false
			if msg.err == nil {
				m.draftStored = false
			} else {
				m.errMessage = "Discard autosaved draft: " + msg.err.Error()
			}
			if m.dirty() {
				return m, m.syncAutosave()
			}
			return m, nil
		}
		if msg.session != m.autosaveSession {
			return m, nil
		}
		if m.autosaveCancel != nil {
			m.autosaveCancel()
			m.autosaveCancel = nil
		}
		if msg.err != nil && !errors.Is(msg.err, context.Canceled) {
			m.errMessage = "Autosave failed: " + msg.err.Error()
		}
		if m.autosaveActive && m.dirty() {
			return m, m.scheduleAutosave(msg.session)
		}
		return m, m.syncAutosave()
	case shiftEnterMsg:
		if m.helpState.open {
			return m, nil
		}
		return m, m.updateEditKey(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift})
	case tea.PasteMsg:
		if m.helpState.open {
			return m, nil
		}
		if m.pending || !m.loaded || m.charts.mode != chartClosed {
			return m, nil
		}
		if m.pdfPrompt == promptPDF {
			var cmd tea.Cmd
			m.pdfInput, cmd = m.pdfInput.Update(msg)
			return m, cmd
		}
		if m.pdfPrompt != promptNone {
			return m, nil
		}
		if m.find.active {
			return m, m.updateFindKey(msg)
		}
		m.closeWarning = false
		if m.editing {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, tea.Batch(cmd, m.syncAutosave())
		}
		return m, m.pasteClipboardText(msg.Content, m.book.Sheets[m.sheet].Name, m.row+1, m.column+1)
	case tea.KeyPressMsg:
		m.gridClicks.reset()
		if m.closeWarning {
			switch msg.String() {
			case "tab", "right", "down":
				m.closeFocus.move(1)
				m.status = discardStatus(m.closeFocus.focus)
				return m, nil
			case "shift+tab", "left", "up":
				m.closeFocus.move(-1)
				m.status = discardStatus(m.closeFocus.focus)
				return m, nil
			case "enter", "space", " ":
				m.closeWarning = false
				if m.closeFocus.focus == 1 {
					return m, m.close()
				}
				return m, nil
			}
		}
		if m.charts.mode == chartClosed && m.helpState.handleKey(msg, !m.editing && !m.find.active && m.pdfPrompt == promptNone) {
			_, defs := m.spreadsheetBindings()
			m.helpState.clampScroll(len(defs), m.height)
			return m, nil
		}
		if m.charts.mode != chartClosed {
			return m, m.updateCharts(msg)
		}
		if m.pdfPrompt != promptNone {
			return m, m.updatePDFPrompt(msg)
		}
		if m.find.active {
			return m, m.updateFindKey(msg)
		}
		if m.editing {
			return m, m.updateEditKey(msg)
		}
		return m, m.updateBrowseKey(msg)
	case mouseEvent:
		if m.helpState.open {
			if m.helpState.handleWheel(msg) {
				_, defs := m.spreadsheetBindings()
				m.helpState.clampScroll(len(defs), m.height)
			}
			return m, nil
		}
		if m.sheetDeletePending && msg.Action == mousePress && msg.Button == mouseLeft {
			if msg.Y == m.sheetDeleteRow {
				if action, ok := hitAt(m.sheetDeleteHits, msg.X-2, 0); ok {
					if action == "confirm" {
						return m, m.confirmSheetDelete(1)
					}
					return m, m.confirmSheetDelete(0)
				}
			}
			return m, nil
		}
		if m.selecting && !m.editing && !m.find.active && m.charts.mode == chartClosed && !m.pending &&
			m.pdfPrompt == promptNone && m.rowColPicker == nil && !m.sheetDeletePending &&
			msg.Action == mousePress && msg.Button == mouseLeft && msg.Y == 2 {
			if action, ok := hitAt(m.rangeActionHits, msg.X, 0); ok {
				return m, m.rangeAction(action)
			}
			return m, nil
		}
		if msg.Action == mouseMotion && msg.Button == mouseLeft && m.dragAnchor && m.loaded && m.rowColPicker == nil && !m.sheetDeletePending {
			if row, column, ok := m.gridCellAt(msg.X, msg.Y); ok {
				if !m.dragSelecting {
					m.dragSelecting = true
					m.selecting = true
					m.selectionRow, m.selectionColumn = m.row, m.column
				}
				m.row, m.column = row, column
				m.normalizeSpanCursor()
				m.scrollToSelection()
			}
			return m, nil
		}
		if msg.Action == mouseRelease {
			m.dragAnchor, m.dragSelecting = false, false
			return m, nil
		}
		if m.charts.mode != chartClosed {
			return m, m.updateChartMouse(msg)
		}
		if m.pdfPrompt != promptNone && msg.Action == mousePress && msg.Button == mouseLeft {
			if m.pdfPrompt == promptPDFOverwrite {
				if action, ok := buttonHitAt(msg.X, msg.Y, 5, []string{"Cancel", "Overwrite"}, []string{"cancel", "confirm"}, m.pdfConfirm.focus, m.theme); ok {
					if action == "confirm" {
						path := m.pdfOverwritePath
						m.pdfOverwritePath = ""
						return m, tea.Batch(m.closePDFPrompt(), m.exportPDF(path, true))
					}
					m.pdfOverwritePath = ""
					m.status = "PDF export cancelled"
					return m, m.closePDFPrompt()
				}
				return m, nil
			}
			if action, ok := buttonHitAt(msg.X, msg.Y, 5, []string{"Export", "Cancel"}, []string{"export", "cancel"}, m.pdfFocus, m.theme); ok {
				if action == "cancel" {
					m.status = "PDF export cancelled"
					return m, m.closePDFPrompt()
				}
				path := strings.TrimSpace(m.pdfInput.Value())
				return m, tea.Batch(m.closePDFPrompt(), m.exportPDF(path, false))
			}
			return m, nil
		}
		if m.charts.mode == chartClosed && !m.pending && m.pdfPrompt == promptNone && m.rowColPicker == nil && !m.sheetDeletePending && msg.Action == mousePress && msg.Button == mouseLeft {
			if !m.editing && !m.find.active && m.showSheetTabs() && msg.Y == m.sheetTabRow() {
				m.gridClicks.reset()
				m.handleSheetTabClick(msg.X)
				return m, nil
			} else if msg.Y == 2 && !m.find.active {
				// The formula bar is an input: clicking it opens the
				// selected cell for editing, or moves the cursor when
				// already editing.
				if m.editing {
					prefix := runewidth.StringWidth(formulaBarPrefix(spreadsheet.CellName(m.row+1, m.column+1)))
					m.input.SetCursor(max(min(msg.X-prefix, len([]rune(m.input.Value()))), 0))
				} else if m.loaded {
					m.gridClicks.reset()
					return m, m.beginEdit(cellDraft(m.cell(m.row, m.column)))
				}
			} else if row, column, ok := m.gridCellAt(msg.X, msg.Y); ok {
				m.row, m.column = row, column
				m.normalizeSpanCursor()
				m.scrollToSelection()
				m.dragAnchor = true
				if !m.selecting && m.gridClicks.click(m.row, m.column, time.Now()) {
					m.dragAnchor = false
					return m, m.beginEdit(cellDraft(m.cell(m.row, m.column)))
				}
			} else {
				m.gridClicks.reset()
			}
		} else if msg.Action == mousePress {
			m.gridClicks.reset()
		}
		return m, nil
	}
	if m.find.active && m.pdfPrompt == promptNone {
		return m, m.updateFindKey(message)
	}
	if m.editing {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(message)
		return m, cmd
	}
	return m, nil
}

func (m *spreadsheetModel) updateEditKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		if m.embedded {
			return m.requestEmbeddedClose()
		}
		m.cancelPending()
		return tea.Quit
	}
	if m.pending {
		if key == "esc" {
			m.cancelPending()
			m.closing = false
			if m.pdfPending {
				m.pdfPending = false
				m.status, m.errMessage = "", ""
				return tea.Batch(m.activity.info("PDF export cancelled"), m.syncAutosave())
			}
			m.status, m.errMessage = "", ""
			return tea.Batch(m.activity.info("Save cancelled"), m.syncAutosave())
		} else {
			if m.pdfPending {
				m.status = "Exporting PDF… (esc cancels)"
			} else {
				m.status = "Saving… (esc cancels)"
			}
		}
		return nil
	}
	if id, ok := matchHelpID(msg, spreadsheetEditBindings()); ok {
		switch id {
		case "cancel":
			m.editing = false
			m.input.Blur()
			m.status, m.errMessage = "Cell edit cancelled", ""
			return m.syncAutosave()
		case "commit", "commitDown":
			if m.commitCell() {
				if id == "commitDown" {
					m.move(1, 0)
					return tea.Batch(m.beginEdit(cellDraft(m.cell(m.row, m.column))), m.syncAutosave())
				}
				return m.syncAutosave()
			}
			return nil
		case "save":
			if !m.commitCell() {
				return nil
			}
			if m.embedded {
				return m.finishEmbedded(true)
			}
			return m.saveWorkbook()
		case "pdf":
			if m.embedded {
				return nil
			}
			return m.openPDFPrompt()
		}
		return nil
	}
	m.closeWarning = false
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return tea.Batch(cmd, m.syncAutosave())
}

func (m *spreadsheetModel) updateBrowseKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.sheetDeletePending {
		if action, handled := m.sheetDeleteFocus.handleKey(key); handled {
			return m.confirmSheetDelete(action)
		}
		return nil
	}
	if m.rowColPicker != nil {
		value, selected, handled := m.rowColPicker.handleKey(key)
		if !handled {
			return nil
		}
		if key == "esc" {
			m.rowColPicker, m.pendingShortcut = nil, ""
			m.status = ""
			return nil
		}
		if !selected {
			return nil
		}
		kind := m.pendingShortcut
		m.rowColPicker, m.pendingShortcut = nil, ""
		return m.applyRowColAction(kind, value)
	}
	if key != "esc" && key != "q" && key != "ctrl+c" {
		m.closeWarning = false
	}
	if _, ok := matchHelpID(msg, filterHelp(spreadsheetBrowseBindings(), "quit")); ok {
		switch key {
		case "ctrl+c":
			if m.embedded {
				return m.requestEmbeddedClose()
			}
			m.cancelPending()
			return tea.Quit
		case "esc":
			if m.embedded {
				return m.requestEmbeddedClose()
			}
			if m.pendingShortcut != "" {
				m.pendingShortcut = ""
				m.status = ""
				return nil
			}
			if m.pending {
				m.cancelPending()
				m.closing = false
				if m.pdfPending {
					m.pdfPending = false
					m.status, m.errMessage = "", ""
					return tea.Batch(m.activity.info("PDF export cancelled"), m.syncAutosave())
				}
				m.status, m.errMessage = "", ""
				return tea.Batch(m.activity.info("Cancelled"), m.syncAutosave())
			}
			if m.selecting {
				m.selecting = false
				m.status = "Range selection cancelled"
				return nil
			}
			if m.find.visible {
				return m.updateFindKey(msg)
			}
			return m.requestClose()
		case "q":
			if m.pending {
				m.status = "Working… (esc cancels)"
				return nil
			}
			if m.embedded {
				return m.requestEmbeddedClose()
			}
			return m.requestClose()
		}
	}
	if m.pending {
		m.status = "Working… (esc cancels)"
		return nil
	}

	if m.pendingShortcut == "" {
		if _, ok := matchHelpID(msg, filterHelp(spreadsheetBrowseBindings(), "reload")); ok {
			if m.dirty() {
				m.status = "Unsaved changes: Ctrl+S saves before reloading"
				return nil
			}
			return m.load()
		}
	}
	if !m.loaded {
		return nil
	}
	if m.embedded {
		if _, ok := matchHelpID(msg, filterHelp(spreadsheetBrowseBindings(), "chartRef")); ok {
			return m.finishEmbeddedChartReference()
		}
	}
	if m.find.visible {
		if id, ok := matchHelpID(msg, filterHelp(spreadsheetBrowseBindings(), "nextMatch", "prevMatch")); ok {
			if id == "nextMatch" {
				m.moveSearchMatch(1)
			} else {
				m.moveSearchMatch(-1)
			}
			return nil
		}
	}
	if _, ok := matchHelpID(msg, filterHelp(spreadsheetBrowseBindings(), "find")); ok {
		m.searchSpreadsheet(m.find.query())
		return m.find.open(m.width)
	}

	if rows, columns, ok := shiftArrowDelta(key); ok {
		if !m.selecting {
			m.selecting = true
			m.selectionRow, m.selectionColumn = m.row, m.column
		}
		m.move(rows, columns)
		return nil
	}
	if id, ok := matchHelpID(msg, spreadsheetBrowseBindings()); ok {
		page := max(1, m.visibleRows()-1)
		switch id {
		case "up":
			m.move(-1, 0)
		case "down":
			m.move(1, 0)
		case "left":
			m.move(0, -1)
		case "right":
			m.move(0, 1)
		case "pageUp":
			m.move(-page, 0)
		case "pageDown":
			m.move(page, 0)
		case "home":
			m.column = 0
			m.normalizeSpanCursor()
			m.scrollToSelection()
		case "end":
			m.column = max(0, len(m.currentRow())-1)
			m.normalizeSpanCursor()
			m.scrollToSelection()
		case "sheet":
			if len(m.book.Sheets) > 1 {
				step := 1
				if key == "shift+tab" {
					step = len(m.book.Sheets) - 1
				}
				m.switchSheet((m.sheet + step) % len(m.book.Sheets))
			}
		case "formulas":
			m.showFormulas = !m.showFormulas
		case "edit":
			if key == "enter" && m.selecting {
				return m.editSelectedRange()
			}
			if _, ok := spreadsheet.ChartAt(&m.book, m.book.Sheets[m.sheet].Name, m.row+1, m.column+1); ok {
				return m.openCellChart()
			}
			return m.beginEdit(cellDraft(m.cell(m.row, m.column)))
		case "clear":
			if chart, ok := spreadsheet.ChartAt(&m.book, m.book.Sheets[m.sheet].Name, m.row+1, m.column+1); ok {
				for i := range m.book.Charts {
					if m.book.Charts[i].ID == chart.ID {
						m.charts.index = i
						m.charts.mode = chartDelete
						m.charts.deleteConfirm.reset()
						break
					}
				}
				return nil
			}
			if m.cell(m.row, m.column) != (spreadsheet.Cell{}) {
				if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
					return spreadsheet.SetCellInBook(book, spreadsheet.SetCellOptions{
						Sheet: m.book.Sheets[m.sheet].Name, Row: m.row + 1, Column: m.column + 1,
					})
				}) {
					return m.syncAutosave()
				}
			}
		case "undo":
			return m.undo()
		case "redo":
			return m.redo()
		case "save":
			if m.embedded {
				if m.editing && !m.commitCell() {
					return nil
				}
				return m.finishEmbedded(true)
			}
			return m.saveWorkbook()
		case "pdf":
			if m.embedded {
				return nil
			}
			return m.openPDFPrompt()
		case "select":
			m.selecting = !m.selecting
			if m.selecting {
				m.selectionRow, m.selectionColumn = m.row, m.column
				m.status = "Range selection: Enter spans and edits, g charts, m spans, y copies"
			} else {
				m.status = "Range selection cancelled"
			}
		case "span":
			if !m.selecting {
				m.errMessage = "Select a range with v before spanning cells"
				return nil
			}
			return m.spanSelectedRange()
		case "split":
			if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
				return spreadsheet.SplitCellInBook(book, book.Sheets[m.sheet].Name, m.row+1, m.column+1)
			}) {
				m.selecting = false
				m.status = "Cell span split"
				return m.syncAutosave()
			}
		case "chart":
			m.status, m.errMessage = "", ""
			if m.selecting {
				return m.openSelectedRangeChart()
			}
			return m.openCellChart()
		case "copy":
			return m.copySelection()
		case "paste":
			return m.pasteInternal()
		case "pasteText":
			return m.pasteSystemClipboard()
		case "delete":
			m.pendingShortcut, m.rowColPicker = "d", &picker{title: "Delete", options: []pickerOption{
				{label: "Row", value: "delRow", accelerator: "r"},
				{label: "Column", value: "delCol", accelerator: "c"},
				{label: "Sheet", value: "delSheet", accelerator: "s"},
			}}
		case "insert":
			m.pendingShortcut, m.rowColPicker = "i", &picker{title: "Insert", options: []pickerOption{
				{label: "Row", value: "insRow", accelerator: "r"},
				{label: "Column before selection", value: "insCol", accelerator: "c"},
			}}
		}
		return nil
	}
	return nil
}

func (m *spreadsheetModel) confirmSheetDelete(action int) tea.Cmd {
	m.sheetDeletePending = false
	if action != 1 {
		m.status = "Sheet deletion cancelled"
		return nil
	}
	name := m.book.Sheets[m.sheet].Name
	if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
		return spreadsheet.DeleteSheetFromBook(book, name)
	}) {
		m.status = "Sheet deleted"
		return m.syncAutosave()
	}
	return nil
}

func (m *spreadsheetModel) spanSelectedRange() tea.Cmd {
	span := m.selectedCellRange()
	if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
		return spreadsheet.SpanCellsInBook(book, book.Sheets[m.sheet].Name, span)
	}) {
		m.selecting = false
		m.row, m.column = span.FirstRow-1, span.FirstColumn-1
		m.scrollToSelection()
		m.status = "Cells spanned"
		return m.syncAutosave()
	}
	return nil
}

func (m *spreadsheetModel) rangeAction(action string) tea.Cmd {
	switch action {
	case "span":
		return m.spanSelectedRange()
	case "chart":
		m.status, m.errMessage = "", ""
		return m.openSelectedRangeChart()
	case "copy":
		return m.copySelection()
	case "edit":
		return m.editSelectedRange()
	}
	return nil
}

func shiftArrowDelta(key string) (int, int, bool) {
	switch key {
	case "shift+up":
		return -1, 0, true
	case "shift+down":
		return 1, 0, true
	case "shift+left":
		return 0, -1, true
	case "shift+right":
		return 0, 1, true
	}
	return 0, 0, false
}

func (m *spreadsheetModel) applyRowColAction(kind, value string) tea.Cmd {
	name := m.book.Sheets[m.sheet].Name
	switch value {
	case "delRow":
		if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
			return spreadsheet.DeleteRowFromBook(book, name, m.row+1)
		}) {
			m.status = "Row deleted"
			return m.syncAutosave()
		}
	case "delCol":
		if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
			return spreadsheet.DeleteColumnFromBook(book, name, m.column+1)
		}) {
			m.status = "Column deleted"
			return m.syncAutosave()
		}
	case "delSheet":
		m.sheetDeletePending, m.sheetDeleteFocus = true, confirmFocus{}
		m.status = ""
	case "insRow":
		if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
			return spreadsheet.InsertRowInBook(book, name, m.row+1)
		}) {
			m.status = "Row inserted"
			return m.syncAutosave()
		}
	case "insCol":
		if m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
			return spreadsheet.InsertColumnInBook(book, name, m.column+1)
		}) {
			m.status = "Column inserted"
			return m.syncAutosave()
		}
	}
	return nil
}

func (m *spreadsheetModel) move(rows, columns int) {
	if m.loaded {
		if span, ok := spreadsheet.SpanAt(m.book.Sheets[m.sheet], m.row+1, m.column+1); ok {
			if rows > 0 {
				m.row = span.LastRow - 1
			} else if columns > 0 {
				m.column = span.LastColumn - 1
			}
		}
	}
	m.row = min(max(m.row+rows, 0), spreadsheet.MaxRows-1)
	m.column = min(max(m.column+columns, 0), spreadsheet.MaxColumns-1)
	m.normalizeSpanCursor()
	m.scrollToSelection()
}

// gridCellAt maps a mouse position to a grid cell, mirroring the layout
// used by renderGrid (two chrome rows above the column header).
func (m *spreadsheetModel) gridCellAt(x, y int) (int, int, bool) {
	if m.editing || !m.loaded || y < 5 || y >= 5+m.visibleRows() {
		return 0, 0, false
	}
	gridX := x - 2
	column := (gridX - m.rowHeaderWidth() - 1) / (spreadsheetColumnWidth + 1)
	if gridX <= m.rowHeaderWidth() || column < 0 || column >= m.visibleColumns() {
		return 0, 0, false
	}
	return min(m.rowOffset+y-5, spreadsheet.MaxRows-1), min(m.columnOffset+column, spreadsheet.MaxColumns-1), true
}

func (m *spreadsheetModel) normalizeSpanCursor() {
	if m.loaded {
		if span, ok := spreadsheet.SpanAt(m.book.Sheets[m.sheet], m.row+1, m.column+1); ok {
			m.row, m.column = span.FirstRow-1, span.FirstColumn-1
		}
	}
}

func (m *spreadsheetModel) selectedCellRange() spreadsheet.CellSpan {
	span := spreadsheet.CellSpan{
		FirstRow: m.row + 1, LastRow: m.row + 1,
		FirstColumn: m.column + 1, LastColumn: m.column + 1,
	}
	if m.selecting {
		span.FirstRow, span.LastRow = min(m.row, m.selectionRow)+1, max(m.row, m.selectionRow)+1
		span.FirstColumn, span.LastColumn = min(m.column, m.selectionColumn)+1, max(m.column, m.selectionColumn)+1
	}
	if !m.loaded {
		return span
	}
	return spreadsheet.ExpandSpanRange(m.book.Sheets[m.sheet], span)
}

func (m *spreadsheetModel) beginEdit(draft string) tea.Cmd {
	if m.cell(m.row, m.column) == (spreadsheet.Cell{}) {
		if _, ok := m.values[[2]int{m.row, m.column}]; ok {
			m.errMessage = "Cannot edit a spilled cell; edit its formula anchor"
			return nil
		}
	}
	m.editing = true
	m.input.SetValue(draft)
	m.input.CursorEnd()
	return m.input.Focus()
}

func (m *spreadsheetModel) commitCell() bool {
	draft := m.input.Value()
	cell, err := parseCellInput(draft)
	if err != nil {
		m.errMessage = err.Error()
		return false
	}
	if !m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
		return spreadsheet.SetCellInBook(book, spreadsheet.SetCellOptions{
			Sheet: m.book.Sheets[m.sheet].Name, Row: m.row + 1, Column: m.column + 1, Cell: cell,
		})
	}) {
		return false
	}
	m.editing = false
	m.input.Blur()
	return true
}

func (m *spreadsheetModel) saveWorkbook() tea.Cmd {
	if !m.dirty() {
		m.status, m.errMessage = "No changes to save", ""
		return nil
	}
	m.stopAutosave()
	ctx, seq := m.startOperation()
	m.errMessage = ""
	tick := m.activity.start("Saving…", "Esc cancels")
	service, expected, updated := m.service, cloneSpreadsheetState(m.baseline), cloneSpreadsheetState(m.book)
	store, path := m.recoveryStore, m.path
	op := func() tea.Msg {
		book, err := service.Update(ctx, expected, updated)
		var cleanupErr error
		if err == nil && store != nil {
			cleanupErr = store.DeleteRecovery(context.Background(), path)
		}
		return spreadsheetSavedMsg{seq: seq, book: book, err: err, cleanupErr: cleanupErr}
	}
	return tea.Batch(op, tick)
}

func (m *spreadsheetModel) requestEmbeddedClose() tea.Cmd {
	if m.dirty() && !m.closeWarning {
		m.closeWarning = true
		m.status, m.errMessage = "Unsaved changes: Ctrl+S applies them; Esc/q again discards", ""
		return nil
	}
	return m.finishEmbedded(false)
}

func (m *spreadsheetModel) finishEmbedded(commit bool) tea.Cmd {
	if commit && m.editing && !m.commitCell() {
		return nil
	}
	if len(m.book.Sheets) == 0 {
		m.status = "Cannot edit an empty workbook"
		return nil
	}
	book := m.book.Workbook()
	return func() tea.Msg {
		return spreadsheetEmbeddedFinishedMsg{workbook: book, committed: commit}
	}
}

func (m *spreadsheetModel) finishEmbeddedChartReference() tea.Cmd {
	sheet := m.book.Sheets[m.sheet].Name
	chart, ok := spreadsheet.ChartAt(&m.book, sheet, m.row+1, m.column+1)
	if !ok {
		m.status, m.errMessage = "The selected cell does not contain a chart", ""
		return nil
	}
	book := m.book.Workbook()
	return func() tea.Msg {
		return spreadsheetEmbeddedFinishedMsg{
			workbook: book, committed: true, chartReferenceID: chart.ID,
		}
	}
}

func (m *spreadsheetModel) requestClose() tea.Cmd {
	if m.dirty() && !m.closeWarning {
		m.closeWarning = true
		m.closeFocus.reset()
		m.status, m.errMessage = discardStatus(m.closeFocus.focus), ""
		return nil
	}
	return m.close()
}

func (m *spreadsheetModel) close() tea.Cmd {
	if m.embedded {
		return m.finishEmbedded(false)
	}
	m.stopAutosave()
	if m.recoveryStore == nil {
		m.cancelPending()
		return tea.Quit
	}
	m.closing = true
	ctx, seq := m.startOperation()
	m.status, m.errMessage = "Closing…", ""
	store, path := m.recoveryStore, m.path
	return func() tea.Msg {
		return spreadsheetCloseFinishedMsg{seq: seq, err: store.DeleteRecovery(ctx, path)}
	}
}

func (m *spreadsheetModel) load() tea.Cmd {
	ctx, seq := m.startOperation()
	m.errMessage = ""
	tick := m.activity.start("Loading…", "Esc cancels")
	service, path := m.service, m.path
	op := func() tea.Msg {
		book, err := service.Get(ctx, path)
		return spreadsheetLoadedMsg{seq: seq, book: book, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *spreadsheetModel) history(prefix string, run func(context.Context) (string, error)) tea.Cmd {
	ctx, seq := m.startOperation()
	m.errMessage = ""
	tick := m.activity.start("Working…", "Esc cancels")
	op := func() tea.Msg {
		description, err := run(ctx)
		if err == nil {
			description = prefix + " " + strings.ToLower(description)
		}
		return spreadsheetHistoryMsg{seq: seq, description: description, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *spreadsheetModel) startOperation() (context.Context, int) {
	m.cancelPending()
	ctx, cancel := m.newOperationContext()
	m.cancelOperation = cancel
	m.pending = true
	m.seq++
	return ctx, m.seq
}

func (m *spreadsheetModel) finishOperation() {
	if m.cancelOperation != nil {
		m.cancelOperation()
		m.cancelOperation = nil
	}
	m.pending = false
}

// cancelPending abandons the current operation; its late result is ignored.
func (m *spreadsheetModel) cancelPending() {
	if m.pending {
		m.seq++
	}
	m.finishOperation()
	m.activity.finish()
}

func (m *spreadsheetModel) setError(prefix string, err error) tea.Cmd {
	m.status, m.errMessage = "", ""
	switch {
	case errors.Is(err, context.Canceled):
		return m.activity.info("Cancelled")
	case errors.Is(err, spreadsheet.ErrNotFound):
		return m.activity.fail(prefix + ": spreadsheet not found")
	default:
		return m.activity.fail(prefix + ": " + err.Error())
	}
}

func (m *spreadsheetModel) setBook(book spreadsheet.Spreadsheet) {
	name := ""
	if m.loaded && m.sheet < len(m.book.Sheets) {
		name = m.book.Sheets[m.sheet].Name
	}
	m.book, m.baseline, m.loaded = cloneSpreadsheetState(book), cloneSpreadsheetState(book), true
	m.bookEqualsBaseline = true
	m.selecting = false
	m.clearSearch()
	m.bufferUndo, m.bufferRedo = nil, nil
	m.sheet = 0
	if index, err := spreadsheet.SheetIndex(book, name); err == nil && name != "" {
		m.sheet = index
	}
	m.syncSheetTabStart()
	m.status, m.errMessage, m.closeWarning = "", "", false
	m.computeValues()
	m.normalizeSpanCursor()
	m.scrollToSelection()
}

func (m *spreadsheetModel) dirty() bool {
	if !m.loaded {
		return false
	}
	if !m.bookEqualsBaseline {
		return true
	}
	return m.editing && m.input.Value() != cellDraft(m.cell(m.row, m.column))
}

func (m *spreadsheetModel) editWorkbook(edit func(*spreadsheet.Spreadsheet) error) bool {
	selectedSheet := m.book.Sheets[m.sheet].Name
	next := cloneSpreadsheetState(m.book)
	if err := edit(&next); err != nil {
		_ = m.setError("Edit failed", err)
		return false
	}
	if m.embedded {
		workbook := next.Workbook()
		if err := spreadsheet.NormalizeWorkbook(&workbook); err != nil {
			m.setError("Edit failed", err)
			return false
		}
		next.Sheets, next.Charts = workbook.Sheets, workbook.Charts
	} else if err := spreadsheet.Normalize(&next); err != nil {
		_ = m.setError("Edit failed", err)
		return false
	}
	if spreadsheet.Equal(m.book, next) {
		m.errMessage = ""
		return true
	}
	m.bufferUndo = appendBoundedWorkbook(m.bufferUndo, m.book, m.bookEqualsBaseline, m.undoLimit)
	m.bufferRedo = nil
	m.book = next
	m.bookEqualsBaseline = spreadsheet.Equal(next, m.baseline)
	m.clearSearch()
	m.sheet = min(m.sheet, len(m.book.Sheets)-1)
	if index, err := spreadsheet.SheetIndex(m.book, selectedSheet); err == nil {
		m.sheet = index
	}
	m.syncSheetTabStart()
	m.status, m.errMessage, m.closeWarning = "", "", false
	m.computeValues()
	m.normalizeSpanCursor()
	m.scrollToSelection()
	return true
}

func appendBoundedWorkbook(stack []workbookBufferEntry, book spreadsheet.Spreadsheet, saved bool, limit int) []workbookBufferEntry {
	stack = append(stack, workbookBufferEntry{book: cloneSpreadsheetState(book), saved: saved})
	if len(stack) > limit {
		stack = append([]workbookBufferEntry(nil), stack[len(stack)-limit:]...)
	}
	return stack
}

type workbookBufferEntry struct {
	book  spreadsheet.Spreadsheet
	saved bool
}

func (m *spreadsheetModel) undo() tea.Cmd {
	if len(m.bufferUndo) > 0 {
		m.bufferRedo = appendBoundedWorkbook(m.bufferRedo, m.book, m.bookEqualsBaseline, m.undoLimit)
		entry := m.bufferUndo[len(m.bufferUndo)-1]
		m.book = entry.book
		m.bookEqualsBaseline = entry.saved
		m.clearSearch()
		m.bufferUndo = m.bufferUndo[:len(m.bufferUndo)-1]
		m.status, m.errMessage = "Undid spreadsheet edit", ""
		m.sheet = min(max(m.sheet, 0), len(m.book.Sheets)-1)
		m.syncSheetTabStart()
		m.computeValues()
		m.normalizeSpanCursor()
		m.scrollToSelection()
		return m.syncAutosave()
	}
	if m.dirty() || len(m.bufferRedo) > 0 {
		return nil
	}
	if m.embedded {
		return nil
	}
	return m.history("Undid", m.service.Undo)
}

func (m *spreadsheetModel) redo() tea.Cmd {
	if len(m.bufferRedo) > 0 {
		m.bufferUndo = appendBoundedWorkbook(m.bufferUndo, m.book, m.bookEqualsBaseline, m.undoLimit)
		entry := m.bufferRedo[len(m.bufferRedo)-1]
		m.book = entry.book
		m.bookEqualsBaseline = entry.saved
		m.clearSearch()
		m.bufferRedo = m.bufferRedo[:len(m.bufferRedo)-1]
		m.status, m.errMessage = "Redid spreadsheet edit", ""
		m.sheet = min(max(m.sheet, 0), len(m.book.Sheets)-1)
		m.syncSheetTabStart()
		m.computeValues()
		m.normalizeSpanCursor()
		m.scrollToSelection()
		return m.syncAutosave()
	}
	if m.dirty() || len(m.bufferUndo) > 0 {
		return nil
	}
	if m.embedded {
		return nil
	}
	return m.history("Redid", m.service.Redo)
}

func cloneSpreadsheetState(book spreadsheet.Spreadsheet) spreadsheet.Spreadsheet {
	clone := book
	clone.Charts = append([]spreadsheet.Chart(nil), book.Charts...)
	clone.Sheets = append([]spreadsheet.Sheet(nil), book.Sheets...)
	for i := range clone.Sheets {
		clone.Sheets[i].Spans = append([]spreadsheet.CellSpan(nil), book.Sheets[i].Spans...)
		clone.Sheets[i].Rows = make([][]spreadsheet.Cell, len(book.Sheets[i].Rows))
		for row := range book.Sheets[i].Rows {
			clone.Sheets[i].Rows[row] = append([]spreadsheet.Cell(nil), book.Sheets[i].Rows[row]...)
		}
	}
	if len(book.Blocks) > 0 {
		clone.Blocks = make(map[string]json.RawMessage, len(book.Blocks))
		for key, value := range book.Blocks {
			clone.Blocks[key] = append(json.RawMessage(nil), value...)
		}
	}
	return clone
}

// computeValues evaluates formulas in the current sheet so views stay pure.
func (m *spreadsheetModel) computeValues() {
	m.gridChartSeq++
	m.gridChartDirty = true
	m.gridCharts = nil
	m.gridChartInfo = nil
	m.values = make(map[[2]int]string)
	evaluator := spreadsheet.NewEvaluator(&m.book)
	spills, err := evaluator.SpillCells(m.sheet)
	if err != nil {
		m.errMessage = "Calculation failed: " + err.Error()
		return
	}
	for cell, value := range spills {
		m.values[[2]int{cell[0] - 1, cell[1] - 1}] = value.Display()
	}
	for row, cells := range m.book.Sheets[m.sheet].Rows {
		for column, cell := range cells {
			if cell.Formula == "" {
				continue
			}
			value, err := evaluator.Evaluate(m.sheet, row+1, column+1)
			if err != nil {
				m.values[[2]int{row, column}] = "#ERR"
				continue
			}
			m.values[[2]int{row, column}] = value.Display()
		}
	}
}

func (m *spreadsheetModel) currentRow() []spreadsheet.Cell {
	rows := m.book.Sheets[m.sheet].Rows
	if m.row < len(rows) {
		return rows[m.row]
	}
	return nil
}

func (m *spreadsheetModel) cell(row, column int) spreadsheet.Cell {
	if !m.loaded {
		return spreadsheet.Cell{}
	}
	rows := m.book.Sheets[m.sheet].Rows
	if row < len(rows) && column < len(rows[row]) {
		return rows[row][column]
	}
	return spreadsheet.Cell{}
}

func (m *spreadsheetModel) displayValue(row, column int) string {
	cell := m.cell(row, column)
	if cell.Formula != "" {
		if m.showFormulas {
			return cell.Formula
		}
		return m.values[[2]int{row, column}]
	}
	if value, ok := m.values[[2]int{row, column}]; ok {
		return value
	}
	return cell.Value
}

func (m *spreadsheetModel) clearSearch() {
	m.find.close()
	m.searchMatches, m.searchMatch = nil, -1
}

func (m *spreadsheetModel) updateFindKey(msg tea.Msg) tea.Cmd {
	action, cmd := m.find.update(msg)
	switch action {
	case findChanged:
		m.searchSpreadsheet(m.find.query())
	case findNext:
		m.moveSearchMatch(1)
		m.find.blur()
	case findPrevious:
		m.moveSearchMatch(-1)
		m.find.blur()
	case findClosed:
		m.searchSpreadsheet("")
	}
	return cmd
}

func (m *spreadsheetModel) searchSpreadsheet(query string) {
	m.searchMatches = nil
	m.searchMatch = -1
	if !m.loaded || query == "" {
		return
	}
	originalSheet, originalValues := m.sheet, m.values
	for sheet := range m.book.Sheets {
		m.sheet = sheet
		m.computeValues()
		rows, columns := m.sheetDimensions(sheet)
		for row := 0; row < rows; row++ {
			for column := 0; column < columns; column++ {
				cell := m.cellOnSheet(sheet, row, column)
				if len(findTextMatches(cell.Value, query)) > 0 ||
					len(findTextMatches(cell.Formula, query)) > 0 ||
					len(findTextMatches(m.values[[2]int{row, column}], query)) > 0 {
					m.searchMatches = append(m.searchMatches, spreadsheetSearchMatch{sheet, row, column})
				}
			}
		}
	}
	m.sheet, m.values = originalSheet, originalValues
	if len(m.searchMatches) == 0 {
		return
	}
	m.searchMatch = 0
	m.gotoSearchMatch()
}

func (m *spreadsheetModel) gotoSearchMatch() {
	if m.searchMatch < 0 || m.searchMatch >= len(m.searchMatches) {
		return
	}
	match := m.searchMatches[m.searchMatch]
	if match.sheet < 0 || match.sheet >= len(m.book.Sheets) ||
		match.row < 0 || match.column < 0 {
		m.clearSearch()
		return
	}
	m.sheet, m.row, m.column = match.sheet, match.row, match.column
	m.normalizeSpanCursor()
	m.syncSheetTabStart()
	m.computeValues()
	rows, columns := m.sheetDimensions(m.sheet)
	if match.row >= rows || match.column >= columns {
		m.clearSearch()
		return
	}
	m.scrollToSelection()
}

func (m *spreadsheetModel) sheetDimensions(sheet int) (rows, columns int) {
	for _, row := range m.book.Sheets[sheet].Rows {
		columns = max(columns, len(row))
	}
	rows = len(m.book.Sheets[sheet].Rows)
	for coordinate := range m.values {
		rows = max(rows, coordinate[0]+1)
		columns = max(columns, coordinate[1]+1)
	}
	return rows, columns
}

func (m *spreadsheetModel) cellOnSheet(sheet, row, column int) spreadsheet.Cell {
	rows := m.book.Sheets[sheet].Rows
	if row >= 0 && row < len(rows) && column >= 0 && column < len(rows[row]) {
		return rows[row][column]
	}
	return spreadsheet.Cell{}
}

func (m *spreadsheetModel) moveSearchMatch(step int) {
	if len(m.searchMatches) == 0 {
		return
	}
	m.searchMatch = (m.searchMatch + step) % len(m.searchMatches)
	if m.searchMatch < 0 {
		m.searchMatch += len(m.searchMatches)
	}
	m.gotoSearchMatch()
}

// cellDraft renders a cell for editing. Literals that would otherwise be read
// back as a formula or as an escaped literal are prefixed with an apostrophe.
func cellDraft(cell spreadsheet.Cell) string {
	if cell.Formula != "" {
		return cell.Formula
	}
	if strings.HasPrefix(cell.Value, "=") || strings.HasPrefix(cell.Value, "'") {
		return "'" + cell.Value
	}
	return cell.Value
}

// parseCellInput interprets edited text: a leading '=' makes a formula, a
// leading apostrophe forces the rest to be a literal, and anything else is a
// literal value. Empty input clears the cell.
func parseCellInput(text string) (spreadsheet.Cell, error) {
	switch {
	case strings.HasPrefix(text, "'"):
		return spreadsheet.Cell{Value: text[1:]}, nil
	case strings.HasPrefix(text, "="):
		if strings.TrimSpace(text[1:]) == "" {
			return spreadsheet.Cell{}, errors.New("formula is empty")
		}
		if len(text) > spreadsheet.MaxFormulaLength {
			return spreadsheet.Cell{}, fmt.Errorf("formula is longer than %d bytes", spreadsheet.MaxFormulaLength)
		}
		return spreadsheet.Cell{Formula: text}, nil
	}
	return spreadsheet.Cell{Value: text}, nil
}

func (m *spreadsheetModel) rowHeaderWidth() int {
	return len(strconv.Itoa(m.rowOffset+m.visibleRows())) + 1
}

func (m *spreadsheetModel) visibleRows() int {
	promptRows := 0
	if m.pdfPrompt != promptNone {
		promptRows = 1
	}
	if m.rowColPicker != nil {
		promptRows += len(m.rowColPicker.options) + 1
	}
	if m.sheetDeletePending {
		promptRows += 2
	}
	footerRows := 0
	if m.showSheetTabs() {
		footerRows = 1
	}
	return max(1, m.height-spreadsheetChromeLines+1-footerRows-promptRows)
}

func (m *spreadsheetModel) visibleColumns() int {
	return max(1, (m.width-4-m.rowHeaderWidth())/(spreadsheetColumnWidth+1))
}

func (m *spreadsheetModel) scrollToSelection() {
	rows := m.visibleRows()
	if m.row < m.rowOffset {
		m.rowOffset = m.row
	} else if m.row >= m.rowOffset+rows {
		m.rowOffset = m.row - rows + 1
	}
	columns := m.visibleColumns()
	if m.column < m.columnOffset {
		m.columnOffset = m.column
	} else if m.column >= m.columnOffset+columns {
		m.columnOffset = m.column - columns + 1
	}
}

func columnName(column int) string {
	return strings.TrimSuffix(spreadsheet.CellName(1, column+1), "1")
}

func fitCell(value string, width int) string {
	value = runewidth.Truncate(sanitizeTerminalLine(value), width, "…")
	return runewidth.FillRight(value, width)
}

func (m *spreadsheetModel) renderHeader() string {
	if m.path != "" && !m.embedded {
		return m.theme.Chrome.Render(runewidth.Truncate("parchment  ·  "+sanitizeTerminalLine(m.path), m.width, "…"))
	}
	return m.theme.Chrome.Render("Spreadsheet")
}

func (m *spreadsheetModel) spreadsheetFrameSpec() frameSpec {
	title := "Spreadsheet"
	if m.loaded {
		title = m.book.Title
		if m.charts.mode == chartForm {
			title = "Chart " + spreadsheet.CellName(m.row+1, m.column+1)
		}
	}
	return focusedFrame(title, unsavedState(m.dirty()), spreadsheet.CellName(m.row+1, m.column+1))
}

// formulaBarPrefix is the fixed text before the editable field: a cell
// reference chip, a divider, and a space. Mouse clicks on the bar map
// through this prefix.
func formulaBarPrefix(reference string) string { return " " + reference + " │ " }

func (m *spreadsheetModel) renderFormulaBar() string {
	reference := spreadsheet.CellName(m.row+1, m.column+1)
	fieldWidth := max(m.width-runewidth.StringWidth(formulaBarPrefix(reference)), 1)
	prefix := m.theme.Chrome.Render(formulaBarPrefix(reference))
	if m.editing {
		field := ansi.Truncate(m.input.View(), fieldWidth, "…")
		if pad := fieldWidth - ansi.StringWidth(field); pad > 0 {
			field += strings.Repeat(" ", pad)
		}
		return prefix + m.theme.Selection.Render(field)
	}
	if m.selecting {
		rng := m.selectedCellRange()
		prefix := fmt.Sprintf("Range %s:%s — ", spreadsheet.CellName(rng.FirstRow, rng.FirstColumn), spreadsheet.CellName(rng.LastRow, rng.LastColumn))
		buttons, areas := renderButtons([]string{"Span (m)", "Chart (g)", "Copy (y)", "Edit (Enter)"}, []string{"span", "chart", "copy", "edit"}, -1, m.theme)
		offset := runewidth.StringWidth(prefix)
		for i := range areas {
			areas[i].x += offset
		}
		m.rangeActionHits = areas
		return ansi.Truncate(prefix+buttons+"  ·  Esc cancel", m.width, "…")
	}
	value := sanitizeTerminalLine(cellDraft(m.cell(m.row, m.column)))
	if m.showFormulas {
		value += " · Formulas"
	}
	field := ansi.Truncate(value, fieldWidth, "…")
	if m.find.visible && m.find.query() != "" {
		field = highlightLine(field, m.find.query(), m.theme)
	}
	if pad := fieldWidth - ansi.StringWidth(field); pad > 0 {
		field += strings.Repeat(" ", pad)
	}
	return prefix + m.theme.Muted.Render(field)
}

func (m *spreadsheetModel) renderColumnHeader(rowWidth, columns int) string {
	var lineBuf strings.Builder
	lineBuf.Grow(rowWidth + columns*(spreadsheetColumnWidth+1))
	lineBuf.WriteString(strings.Repeat(" ", rowWidth))
	for c := m.columnOffset; c < m.columnOffset+columns && c < spreadsheet.MaxColumns; c++ {
		lineBuf.WriteByte(' ')
		lineBuf.WriteString(fitCell(columnName(c), spreadsheetColumnWidth))
	}
	return lineBuf.String()
}

func (m *spreadsheetModel) renderGrid() string {
	muted := m.theme.Muted
	selected := m.theme.Selection

	rowWidth := m.rowHeaderWidth()
	columns := m.visibleColumns()
	visibleRows := m.visibleRows()
	selection := m.selectedCellRange()
	var sheet spreadsheet.Sheet
	if m.loaded {
		sheet = m.book.Sheets[m.sheet]
	}
	visibleSpans := make(map[[2]int]spreadsheet.CellSpan)
	for _, span := range sheet.Spans {
		for row := max(span.FirstRow-1, m.rowOffset); row < min(span.LastRow, m.rowOffset+visibleRows); row++ {
			for col := max(span.FirstColumn-1, m.columnOffset); col < min(span.LastColumn, m.columnOffset+columns); col++ {
				visibleSpans[[2]int{row, col}] = span
			}
		}
	}

	lineBuf := m.renderColumnHeader(rowWidth, columns)

	var gridBuf strings.Builder
	gridBuf.Grow((visibleRows + 1) * (rowWidth + columns*(spreadsheetColumnWidth+1) + 1))
	gridBuf.WriteString(muted.Render(lineBuf))
	gridBuf.WriteByte('\n')

	for r := m.rowOffset; r < m.rowOffset+visibleRows; r++ {
		if r >= spreadsheet.MaxRows {
			gridBuf.WriteByte('\n')
			continue
		}
		gridBuf.WriteString(muted.Render(fmt.Sprintf("%*d", rowWidth, r+1)))
		for c := m.columnOffset; c < m.columnOffset+columns && c < spreadsheet.MaxColumns; {
			span, spanned := visibleSpans[[2]int{r, c}]
			end := c + 1
			text := fitCell(m.displayValue(r, c), spreadsheetColumnWidth)
			if lines, ok := m.gridCharts[[2]int{r, c}]; ok && len(lines) > 0 {
				text = chartFormLine(lines[0], spreadsheetColumnWidth)
			} else if _, ok := spreadsheet.ChartAt(&m.book, sheet.Name, r+1, c+1); ok {
				text = fitCell("[Chart]", spreadsheetColumnWidth)
			}
			if spanned {
				end = min(span.LastColumn, m.columnOffset+columns, spreadsheet.MaxColumns)
				width := (span.LastColumn-span.FirstColumn+1)*(spreadsheetColumnWidth+1) - 1
				value := ""
				if r+1 == span.FirstRow {
					value = m.displayValue(span.FirstRow-1, span.FirstColumn-1)
				}
				_, chart := spreadsheet.ChartAt(&m.book, sheet.Name, span.FirstRow, span.FirstColumn)
				if chart {
					value = ""
					lines := m.gridCharts[[2]int{span.FirstRow - 1, span.FirstColumn - 1}]
					line := r + 1 - span.FirstRow
					if line < len(lines) {
						value = lines[line]
					} else if line == 0 && len(lines) == 0 {
						value = "[Chart]"
					}
				}
				start := (c - span.FirstColumn + 1) * (spreadsheetColumnWidth + 1)
				if chart {
					text = ansi.Cut(chartFormLine(value, width), start, start+(end-c)*(spreadsheetColumnWidth+1)-1)
				} else {
					text = ansi.Cut(fitCell(value, width), start, start+(end-c)*(spreadsheetColumnWidth+1)-1)
				}
			}
			if m.find.visible && m.find.query() != "" {
				text = highlightLine(text, m.find.query(), m.theme)
			}
			if r+1 >= selection.FirstRow && r+1 <= selection.LastRow &&
				c+1 >= selection.FirstColumn && c+1 <= selection.LastColumn {
				if m.selecting && r == m.selectionRow && c == m.selectionColumn {
					text = m.theme.Accent.Reverse(true).Bold(true).Render(text)
				} else {
					text = selected.Render(text)
				}
			}
			gridBuf.WriteByte(' ')
			gridBuf.WriteString(text)
			c = end
		}
		if r < m.rowOffset+visibleRows-1 {
			gridBuf.WriteByte('\n')
		}
	}

	return gridBuf.String()
}

func (m *spreadsheetModel) showSheetTabs() bool {
	return !m.suppressTabs && m.loaded && len(m.book.Sheets) > 0
}

// switchSheet is the single navigation path for Tab, mouse tab clicks, and
// any other sheet change: it resets the cursor, recomputes values, and keeps
// the tab window on the active sheet. It never saves or edits the workbook,
// so buffered changes and undo history carry over.
func (m *spreadsheetModel) switchSheet(index int) {
	if !m.showSheetTabs() {
		return
	}
	m.sheet = min(max(index, 0), len(m.book.Sheets)-1)
	m.gridClicks.reset()
	m.selecting = false
	m.row, m.column, m.rowOffset, m.columnOffset = 0, 0, 0, 0
	m.syncSheetTabStart()
	m.computeValues()
}

// sheetTabRow is the screen row of the tab footer: header, shortcut strip,
// formula bar, frame top, column header, the visible data rows, and the
// frame bottom border.
func (m *spreadsheetModel) sheetTabRow() int {
	return 6 + m.visibleRows()
}

func (m *spreadsheetModel) syncSheetTabStart() {
	if !m.showSheetTabs() {
		m.sheetTabStart = 0
		return
	}
	m.sheetTabStart = m.computeSheetTabLayout(m.sheetTabStart).start
}

const sheetTabChevronWidth = 3

type sheetTabHit struct {
	index, start, end int
}

type sheetTabLayout struct {
	hits               []sheetTabHit
	prevStart, prevEnd int
	nextStart, nextEnd int
	overflow           bool
	start              int
}

func sheetTabWidth(name string, tabArea int) int {
	return min(runewidth.StringWidth(name)+4, tabArea)
}

// computeSheetTabLayout lays out the tab strip for the given window start,
// shifting the window only as far as needed to keep the active tab visible.
// It is pure, so rendering and mouse hit-testing always agree.
func (m *spreadsheetModel) computeSheetTabLayout(start int) sheetTabLayout {
	layout := sheetTabLayout{prevStart: -1, prevEnd: -1, nextStart: -1, nextEnd: -1}
	if !m.showSheetTabs() || m.width <= 4 {
		return layout
	}
	available := m.width - 4
	names := make([]string, len(m.book.Sheets))
	for i, sheet := range m.book.Sheets {
		names[i] = sanitizeTerminalLine(sheet.Name)
	}
	total := 0
	for i, name := range names {
		if i > 0 {
			total++
		}
		total += sheetTabWidth(name, available)
	}
	layout.overflow = total > available
	tabArea := available
	if layout.overflow {
		tabArea -= 2 * sheetTabChevronWidth
	}
	if tabArea < 1 {
		tabArea = 1
	}
	if !layout.overflow {
		start = 0
	}
	fitWindow := func(from int) []int {
		window := []int{from}
		used := sheetTabWidth(names[from], tabArea)
		for index := from + 1; index < len(names); index++ {
			width := sheetTabWidth(names[index], tabArea)
			if used+1+width > tabArea {
				break
			}
			window = append(window, index)
			used += 1 + width
		}
		return window
	}
	start = min(max(start, 0), len(names)-1)
	for {
		window := fitWindow(start)
		if m.sheet >= start && m.sheet < start+len(window) {
			layout.start = start
			break
		}
		if m.sheet < start {
			start = m.sheet
		} else {
			start++
		}
	}
	window := fitWindow(layout.start)
	pos := 0
	if layout.overflow {
		if layout.start > 0 {
			layout.prevStart, layout.prevEnd = 0, sheetTabChevronWidth
		}
		pos = sheetTabChevronWidth
	}
	for _, index := range window {
		end := pos + sheetTabWidth(names[index], tabArea)
		layout.hits = append(layout.hits, sheetTabHit{index: index, start: pos, end: end})
		pos = end + 1
	}
	if layout.overflow && window[len(window)-1] < len(names)-1 {
		layout.nextStart, layout.nextEnd = pos-1, pos-1+sheetTabChevronWidth
	}
	return layout
}

func (m *spreadsheetModel) renderSheetTabs() string {
	layout := m.computeSheetTabLayout(m.sheetTabStart)
	var line strings.Builder
	if layout.overflow {
		if layout.prevStart >= 0 {
			line.WriteString(m.theme.Muted.Render(" < "))
		} else {
			line.WriteString("   ")
		}
	}
	for i, hit := range layout.hits {
		if i > 0 {
			line.WriteString(" ")
		}
		name := sanitizeTerminalLine(m.book.Sheets[hit.index].Name)
		width := hit.end - hit.start
		if width <= 4 {
			text := runewidth.Truncate(name, width, "…")
			if hit.index == m.sheet {
				line.WriteString(m.theme.Selection.Render(text))
			} else {
				line.WriteString(m.theme.Muted.Render(text))
			}
			continue
		}
		inner := width - 2
		label := runewidth.FillRight(runewidth.Truncate(name, inner-2, "…"), inner-2)
		if hit.index == m.sheet {
			line.WriteString(m.theme.Selection.Render("▶ " + label + "  "))
		} else {
			line.WriteString(m.theme.Muted.Render("  " + label + "  "))
		}
	}
	if layout.overflow {
		if layout.nextStart >= 0 {
			line.WriteString(m.theme.Muted.Render(" > "))
		} else {
			line.WriteString("   ")
		}
	}
	return line.String()
}

func (m *spreadsheetModel) handleSheetTabClick(x int) bool {
	layout := m.computeSheetTabLayout(m.sheetTabStart)
	contentX := x
	if layout.prevStart >= 0 && contentX >= layout.prevStart && contentX < layout.prevEnd {
		m.switchSheet(m.sheet - 1)
		return true
	}
	if layout.nextStart >= 0 && contentX >= layout.nextStart && contentX < layout.nextEnd {
		m.switchSheet(m.sheet + 1)
		return true
	}
	for _, hit := range layout.hits {
		if contentX >= hit.start && contentX < hit.end {
			m.switchSheet(hit.index)
			return true
		}
	}
	return false
}

func (m *spreadsheetModel) renderStatus() string {
	if m.closeWarning && m.status != "" {
		return runewidth.Truncate(sanitizeTerminalLine(m.status), m.width, "…")
	}
	if view := m.activity.View(); view != "" {
		return runewidth.Truncate(sanitizeTerminalLine(view), m.width, "…")
	}
	if view := m.chartActivity.View(); view != "" {
		return runewidth.Truncate(sanitizeTerminalLine(view), m.width, "…")
	}
	status := m.status
	if m.errMessage != "" {
		status = "Error: " + m.errMessage
	} else if status == "" && m.loaded {
		dimensions := fmt.Sprintf("%d×%d", len(m.book.Sheets[m.sheet].Rows), len(m.book.Sheets[m.sheet].Rows[0]))
		status = dimensions
		if info := m.gridChartInfo[[2]int{m.row, m.column}]; info != "" {
			status += " • " + sanitizeTerminalLine(info)
		}
	}
	return runewidth.Truncate(sanitizeTerminalLine(status), m.width, "…")
}

func (m *spreadsheetModel) chartTargetError(row, column int) error {
	name := m.book.Sheets[m.sheet].Name
	if _, ok := spreadsheet.ChartAt(&m.book, name, row+1, column+1); ok {
		return nil
	}
	if m.cell(row, column) != (spreadsheet.Cell{}) {
		return errors.New("clear the cell before creating a chart")
	}
	spills, err := spreadsheet.NewEvaluator(&m.book).SpillCells(m.sheet)
	if err != nil {
		return err
	}
	if _, ok := spills[[2]int{row + 1, column + 1}]; ok {
		return errors.New("cannot create a chart in a spilled cell")
	}
	return nil
}

func (m *spreadsheetModel) openSelectedRangeChart() tea.Cmd {
	span := m.selectedCellRange()
	row, column := span.FirstRow-1, span.FirstColumn-1
	if err := m.chartTargetError(row, column); err != nil {
		return m.setError("Chart", err)
	}
	if !m.finalizeSelectedSpan(span) {
		return nil
	}
	return tea.Batch(m.syncAutosave(), m.openCellChart())
}

func (m *spreadsheetModel) finalizeSelectedSpan(span spreadsheet.CellSpan) bool {
	existing, spanned := spreadsheet.SpanAt(m.book.Sheets[m.sheet], span.FirstRow, span.FirstColumn)
	needsSpan := (span.FirstRow != span.LastRow || span.FirstColumn != span.LastColumn) &&
		(!spanned || existing != span)
	if needsSpan && !m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
		return spreadsheet.SpanCellsInBook(book, book.Sheets[m.sheet].Name, span)
	}) {
		return false
	}
	m.selecting = false
	m.row, m.column = span.FirstRow-1, span.FirstColumn-1
	m.status, m.errMessage = "", ""
	m.scrollToSelection()
	return true
}

func (m *spreadsheetModel) editSelectedRange() tea.Cmd {
	span := m.selectedCellRange()
	row, column := span.FirstRow-1, span.FirstColumn-1
	if span.FirstRow == span.LastRow && span.FirstColumn == span.LastColumn &&
		m.cell(row, column) == (spreadsheet.Cell{}) {
		if _, ok := m.values[[2]int{row, column}]; ok {
			m.errMessage = "Cannot edit a spilled cell; edit its formula anchor"
			return nil
		}
	}
	if !m.finalizeSelectedSpan(span) {
		return nil
	}
	if _, ok := spreadsheet.ChartAt(&m.book, m.book.Sheets[m.sheet].Name, m.row+1, m.column+1); ok {
		return tea.Batch(m.syncAutosave(), m.openCellChart())
	}
	return tea.Batch(m.syncAutosave(), m.beginEdit(cellDraft(m.cell(m.row, m.column))))
}

func (m *spreadsheetModel) openCellChart() tea.Cmd {
	name := m.book.Sheets[m.sheet].Name
	chart, ok := spreadsheet.ChartAt(&m.book, name, m.row+1, m.column+1)
	if ok {
		for i := range m.book.Charts {
			if m.book.Charts[i].ID == chart.ID {
				m.charts.index = i
				return m.openChartForm(true)
			}
		}
	}
	if err := m.chartTargetError(m.row, m.column); err != nil {
		return m.setError("Chart", err)
	}
	return m.openChartForm(false)
}

func (m *spreadsheetModel) View() tea.View {
	return tea.NewView(m.viewContent())
}

func (m *spreadsheetModel) viewContent() string {
	if m.charts.mode != chartClosed {
		return m.viewCharts()
	}
	if m.width < 20 || m.height < spreadsheetChromeLines+1 {
		return "Terminal too small. Press q to quit."
	}
	if m.helpState.open {
		title, defs := m.spreadsheetBindings()
		status := m.renderStatus()
		if m.find.visible {
			status = m.find.view(len(m.searchMatches), m.searchMatch, m.width)
		}
		return chromeLayout(m.width, m.height, m.renderHeader(), m.spreadsheetStrip(), m.helpState.view(defs, title, m.width, m.height, m.theme), status, "", m.spreadsheetFrameSpec(), m.theme)
	}
	shortcuts := m.spreadsheetStrip() + "\n" + m.renderFormulaBar()
	content := m.renderGrid()
	contentRows := 0
	if m.pdfPrompt != promptNone {
		prompt := m.pdfPromptView()
		contentRows += strings.Count(prompt, "\n") + 1
		content = prompt + "\n" + content
	}
	if m.rowColPicker != nil {
		pickerView := m.rowColPicker.view(m.theme, m.width)
		contentRows += strings.Count(pickerView, "\n") + 1
		content = pickerView + "\n" + content
	}
	if m.sheetDeletePending {
		buttons, hits := m.sheetDeleteFocus.render("Cancel", "Delete sheet", m.theme)
		m.sheetDeleteHits, m.sheetDeleteRow = hits, 4+contentRows+1
		content = fmt.Sprintf("Delete sheet %q?", m.book.Sheets[m.sheet].Name) + "\n" + buttons + "\n" + content
	}
	status := m.renderStatus()
	if m.find.visible {
		status = m.find.view(len(m.searchMatches), m.searchMatch, m.width)
	}
	footer := ""
	if m.showSheetTabs() {
		footer = m.renderSheetTabs()
	}
	return chromeLayout(m.width, m.height, m.renderHeader(), shortcuts, content, status, footer, m.spreadsheetFrameSpec(), m.theme)
}
