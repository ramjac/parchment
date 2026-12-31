package tui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/notetext"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/printing"
	"github.com/ramjac/parchment/internal/recovery"
	"github.com/ramjac/parchment/internal/spreadsheet"
	"github.com/ramjac/parchment/internal/tui/editor"
	"github.com/ramjac/parchment/internal/tui/termimg"
)

// presentationChromeLines counts the header, status, and help lines.
const presentationChromeLines = 3

// Bounds for the presentation image render cache. The cache retains rendered
// terminal output and, for graphics protocols, scaled pixel data, so both
// the number of entries and their retained bytes are capped; the oldest
// entries are evicted first when a new render would exceed either bound.
const (
	maxPresentationImageCacheEntries = 64
	maxPresentationImageCacheBytes   = 64 << 20
)

const presentationTransitionFPS = 60

type presentationAutosaveTickMsg struct{ session uint64 }

type presentationTransitionTickMsg struct{ generation uint64 }

type presentationAutosaveFinishedMsg struct {
	session uint64
	err     error
	cleared bool
	state   *presentationAutosaveState
}

type presentationBaselineEncodingMsg struct {
	session    uint64
	generation uint64
	encoding   json.RawMessage
	blocks     map[string]json.RawMessage
	err        error
}

type presentationAutosaveState struct {
	source   string
	workbook spreadsheet.Workbook
}

type presentationLoadedMsg struct {
	seq  int
	item presentation.Presentation
	err  error
}

type presentationSavedMsg struct {
	seq  int
	item presentation.Presentation
	err  error
}

type presentationHistoryMsg struct {
	seq         int
	description string
	err         error
}

type presentationOpState struct {
	pending             bool
	seq                 int
	status              string
	errMessage          string
	loadedStatus        string
	activity            activity
	newOperationContext func() (context.Context, context.CancelFunc)
	cancelOperation     context.CancelFunc
}

type presentationViewState struct {
	page          int
	scroll        int
	showNotes     bool
	width, height int
	searchMatches []renderedMatch
	searchMatch   int
	browseClicks  mouseClickTracker
}

type presentationEditorState struct {
	editing        bool
	editor         editor.Model
	discardWarning bool
	discardFocus   confirmFocus
	// editLoaded reports that the editor buffer holds a draft (fresh or
	// recovered) that tab switches must preserve instead of reloading.
	editLoaded bool
}

type renderedPresentationImage struct {
	output string
	pixels *image.NRGBA
	cols   int
	rows   int
}

type presentationImageRow struct {
	image renderedPresentationImage
	row   int
}

type presentationImageSlot struct {
	name   string
	height string
	width  string
}

type presentationImageViewState struct {
	page, scroll, width, height int
	showNotes                   bool
	pdfPrompt                   promptKind
	revision                    uint64
}

type presentationTransitionState struct {
	from       string
	spring     harmonica.Spring
	position   float64
	velocity   float64
	generation uint64
	direction  int
	active     bool
}

// presentationModel is a single-deck slide viewer and Markdown source editor.
// It owns only UI state; it reads and edits the deck file through the
// presentation service.
type presentationModel struct {
	service  *presentation.Service
	theme    Theme
	path     string
	item     presentation.Presentation
	deck     presentation.Deck
	workbook spreadsheet.Workbook
	// workbookDirty reports whether the workbook has changed since the last
	// load, save, or restore of the deck item.
	workbookDirty bool
	loaded        bool
	reducedMotion bool

	recoveryStore           recovery.Store
	autosaveScheduler       func(session uint64) tea.Cmd
	transitionScheduler     func(generation uint64) tea.Cmd
	autosaveSession         uint64
	autosaveCancel          context.CancelFunc
	draftStored             bool
	lastAutosave            *presentationAutosaveState
	baselineEncoding        json.RawMessage
	baselineBlocks          map[string]json.RawMessage
	baselineEncodingValid   bool
	baselineGeneration      uint64
	baselineEncodingPending bool
	pdfStore                PDFExportStore
	lastPDFPath             string
	pdfPrompt               promptKind
	pdfInput                textinput.Model
	pdfOverwritePath        string
	pdfPending              bool
	pdfTwoUp                bool
	pdfFocus                int
	pdfConfirm              confirmFocus
	find                    findBar
	imageRenderCache        map[string]renderedPresentationImage
	imageRenderCacheOrder   []string
	imageRenderCacheBytes   int
	chartImages             map[string]artifact.Image
	imageRowMarkers         map[rune]presentationImageRow
	nextImageMarker         rune
	imageGraphicsUsed       bool
	imageFrame              uint64
	imageRevision           uint64

	presentationOpState
	presentationViewState
	presentationEditorState
	presentationTransitionState

	embeddedEditor *spreadsheetModel
	embeddedRef    string
	embeddedNotes  bool
	helpState      helpOverlay
}

func newPresentationModel(service *presentation.Service, path string, theme Theme, undoLimits ...int) *presentationModel {
	undoLimit := 100
	if len(undoLimits) > 0 {
		undoLimit = undoLimits[0]
	}
	body := editor.NewWithUndoLimit(undoLimit)
	body.SetTheme(theme)
	pdfInput := textinput.New()
	pdfInput.CharLimit = 64 << 10
	return &presentationModel{
		service:  service,
		path:     path,
		theme:    theme,
		pdfInput: pdfInput,
		find:     newFindBar(theme),
		transitionScheduler: func(generation uint64) tea.Cmd {
			return tea.Tick(time.Second/presentationTransitionFPS, func(time.Time) tea.Msg {
				return presentationTransitionTickMsg{generation: generation}
			})
		},
		imageRenderCache: make(map[string]renderedPresentationImage),
		chartImages:      make(map[string]artifact.Image),
		presentationEditorState: presentationEditorState{
			editor: body,
		},
		presentationOpState: presentationOpState{
			newOperationContext: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			activity: newActivity(),
		},
		presentationViewState: presentationViewState{searchMatch: -1},
	}
}

func (m *presentationModel) Init() tea.Cmd { return m.load() }

func (m *presentationModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	previous := m.imageViewState()
	model, cmd := m.updatePresentation(message)
	if previous != m.imageViewState() {
		m.imageFrame++
	}
	return model, cmd
}

func (m *presentationModel) updatePresentation(message tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := message.(presentationBaselineEncodingMsg); ok {
		return m, m.presentationBaselineEncoded(msg)
	}
	if m.embeddedEditor != nil {
		if msg, ok := message.(spreadsheetEmbeddedFinishedMsg); ok {
			if msg.committed {
				m.workbook = msg.workbook.Clone()
				m.workbookDirty = !msg.workbook.Equal(m.item.Workbook)
				if msg.chartReferenceID != "" {
					reference, err := spreadsheet.FormatReference(spreadsheet.Reference{
						Kind: spreadsheet.ChartReferenceKind, ID: msg.chartReferenceID,
					})
					if err != nil {
						m.errMessage = err.Error()
					} else {
						notePrefix := ""
						if m.embeddedNotes {
							notePrefix = ": "
						}
						insertEmbeddedReference(&m.editor, reference, notePrefix)
					}
				} else if m.embeddedRef != "" {
					notePrefix := ""
					if m.embeddedNotes {
						notePrefix = ": "
					}
					insertEmbeddedReference(&m.editor, m.embeddedRef, notePrefix)
				}
				m.status = "Embedded spreadsheet updated; save the presentation to keep changes"
				m.clearPresentationImageRenderCache()
				clear(m.chartImages)
			} else {
				m.status = "Embedded spreadsheet changes discarded"
			}
			m.embeddedEditor, m.embeddedRef, m.embeddedNotes = nil, "", false
			return m, tea.Batch(m.editor.Focus(), m.scheduleAutosave(m.autosaveSession))
		}
		switch msg := message.(type) {
		case presentationAutosaveTickMsg:
			if msg.session == m.autosaveSession && m.editing {
				return m, m.saveRecovery(msg.session)
			}
		case presentationAutosaveFinishedMsg:
			if msg.session == m.autosaveSession {
				if m.autosaveCancel != nil {
					m.autosaveCancel()
					m.autosaveCancel = nil
				}
				if msg.cleared && msg.err == nil {
					m.draftStored = false
					m.lastAutosave = nil
				} else if msg.err == nil && msg.state != nil {
					m.lastAutosave = msg.state
				}
				if msg.err != nil && !errors.Is(msg.err, context.Canceled) {
					m.errMessage = "Autosave failed: " + msg.err.Error()
				}
				return m, m.scheduleAutosave(msg.session)
			}
			return m, nil
		}
		if _, isResize := message.(tea.WindowSizeMsg); !isResize {
			child, cmd := m.embeddedEditor.Update(message)
			if updated, ok := child.(*spreadsheetModel); ok {
				m.embeddedEditor = updated
			}
			return m, cmd
		}
	}
	switch msg := message.(type) {
	case activityTickMsg:
		return m, m.activity.update(msg)
	case tea.WindowSizeMsg:
		m.cancelPageTransition()
		m.width, m.height = msg.Width, msg.Height
		m.editor.SetWidth(max(1, m.width-4))
		if m.embeddedEditor != nil {
			_, _ = m.embeddedEditor.Update(msg)
		}
		m.resizePDFPrompt()
		if !m.editing && m.find.visible && m.find.query() != "" {
			current := m.searchMatch
			m.rebuildSlideMatches(m.find.query())
			m.searchMatch = min(max(current, 0), len(m.searchMatches)-1)
		}
		m.clampScroll()
		return m, nil
	case presentationTransitionTickMsg:
		return m, m.updatePageTransition(msg)
	case presentationPDFExportedMsg:
		return m, m.presentationPDFExported(msg)
	case presentationLoadedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			m.setError("Load failed", msg.err)
			return m, nil
		}
		m.setItem(msg.item)
		if m.loadedStatus != "" {
			_ = m.activity.succeed(m.loadedStatus)
			m.loadedStatus = ""
		} else {
			m.activity.finish()
		}
		m.status = ""
		return m, nil
	case presentationSavedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			// Keep the editor open so the draft is not lost.
			m.setError("Save failed", msg.err)
			m.startAutosaveSession()
			return m, m.scheduleAutosave(m.autosaveSession)
		}
		if m.editing {
			m.editor.ResetHistory()
			m.editor.MarkContentSaved()
			m.workbookDirty = false
			m.leaveEditor()
		}
		m.setItem(msg.item)
		savedText := "Saved"
		if m.recoveryStore != nil {
			if cleanupErr := m.recoveryStore.DeleteRecovery(context.Background(), m.path); cleanupErr != nil {
				savedText += " (could not remove recovery draft: " + cleanupErr.Error() + ")"
			}
			m.draftStored = false
		}
		m.status = ""
		return m, m.activity.succeed(savedText)
	case presentationAutosaveTickMsg:
		if msg.session == m.autosaveSession && m.editing {
			return m, m.saveRecovery(msg.session)
		}
		return m, nil
	case presentationAutosaveFinishedMsg:
		if msg.session == m.autosaveSession {
			if m.autosaveCancel != nil {
				m.autosaveCancel()
				m.autosaveCancel = nil
			}
			if msg.cleared && msg.err == nil {
				m.draftStored = false
				m.lastAutosave = nil
			} else if msg.err == nil && msg.state != nil {
				m.lastAutosave = msg.state
			}
			if msg.err != nil && !errors.Is(msg.err, context.Canceled) {
				m.errMessage = "Autosave failed: " + msg.err.Error()
			}
			if m.editing {
				return m, m.scheduleAutosave(msg.session)
			}
		}
		return m, nil
	case presentationHistoryMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			m.setError("History failed", msg.err)
			return m, nil
		}
		cmd := m.load()
		m.loadedStatus = msg.description
		return m, cmd
	case tea.PasteMsg:
		if m.pending {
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
		if m.editing {
			m.discardWarning = false
			var cmd tea.Cmd
			m.editor, cmd = m.editor.Update(msg)
			if err := m.editor.TakeInputError(); err != nil {
				m.errMessage = err.Error()
			}
			return m, cmd
		}
		return m, nil
	case tea.KeyPressMsg:
		m.browseClicks.reset()
		if m.discardWarning {
			switch msg.String() {
			case "tab", "right", "down":
				m.discardFocus.move(1)
				m.status = discardStatus(m.discardFocus.focus)
				return m, nil
			case "shift+tab", "left", "up":
				m.discardFocus.move(-1)
				m.status = discardStatus(m.discardFocus.focus)
				return m, nil
			case "enter", "space", " ":
				m.discardWarning = false
				if m.discardFocus.focus == 1 {
					return m, m.close()
				}
				return m, nil
			}
		}
		if m.helpState.handleKey(msg, !m.editing && !m.find.active && m.pdfPrompt == promptNone) {
			return m, nil
		}
		var cmd tea.Cmd
		if m.pdfPrompt != promptNone {
			cmd = m.updatePDFPrompt(msg)
		} else if m.editing {
			cmd = m.updateEditKey(msg)
		} else if m.find.active {
			cmd = m.updateFindKey(msg)
		} else {
			cmd = m.updateBrowseKey(msg)
		}
		return m, cmd
	case mouseEvent:
		if msg.Y == 0 && !m.pending && m.pdfPrompt == promptNone && !m.find.active &&
			m.embeddedEditor == nil && msg.Action == mousePress && msg.Button == mouseLeft {
			if wantEdit, ok := editPreviewTabHit(msg.X, m.width, m.plainHeader(), m.editing); ok && wantEdit != m.editing {
				if wantEdit {
					return m, m.enterEdit()
				}
				return m, m.switchToPreview()
			}
			return m, nil
		}
		if m.editing && !m.pending && m.pdfPrompt == promptNone {
			mouseMsg := msg
			mouseMsg.Y = msg.Y - 2
			mouseMsg.X = msg.X - 2
			var cmd tea.Cmd
			m.editor, cmd = m.editor.Update(toTeaMouseMessage(mouseMsg))
			return m, cmd
		}
		if !m.editing && !m.pending && m.pdfPrompt == promptNone && !m.find.active &&
			!m.active && msg.Action == mousePress && msg.Button == mouseLeft {
			if msg.Y < 2 || msg.Y >= m.height-3 || msg.X < 2 || msg.X >= m.width-2 {
				m.browseClicks.reset()
				return m, nil
			}
			row := msg.Y - 2 + m.scroll
			lines := m.pageLines()
			if row >= 0 && row < len(lines) {
				clickColumn := msg.X - 2
				if _, start, ok := renderedWordHit(lines[row], clickColumn); ok {
					clickColumn = start
				}
				if m.browseClicks.click(clickColumn, row, time.Now()) {
					preferredLine := slideSourceLine(m.item.Source, m.page)
					startLine, endLine := sourceSectionLineRange(m.item.Source, preferredLine, 2)
					line, column, found := sourcePositionForRenderedWordInRange(
						lines[row], msg.X-2, m.item.Source, preferredLine, startLine, endLine,
					)
					if !found {
						line, column = preferredLine, 0
					}
					cmd := m.enterEdit()
					m.editor.SetCursorAtRow(editor.Point{Line: line, Col: column}, row-m.scroll)
					return m, cmd
				}
			} else {
				m.browseClicks.reset()
			}
		} else if !m.editing && msg.Action == mousePress {
			m.browseClicks.reset()
		}
		return m, nil
	}
	if m.find.active && m.pdfPrompt == promptNone {
		return m, m.updateFindKey(message)
	}
	if m.editing {
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(message)
		return m, cmd
	}
	return m, nil
}

func (m *presentationModel) updateEditKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.active && key != "f5" && key != "esc" {
		m.cancelPageTransition()
	}
	if m.find.active {
		return m.updateFindKey(msg)
	}
	if key == "ctrl+c" {
		if m.editor.Selection.Active {
			var cmd tea.Cmd
			m.editor, cmd = m.editor.Update(msg)
			return cmd
		}
		m.cancelPending()
		return m.requestClose("Ctrl+C")
	}
	if m.pending {
		if key == "esc" {
			pdfPending := m.pdfPending
			m.cancelPending()
			m.status, m.errMessage = "", ""
			if pdfPending {
				_ = m.activity.info("PDF export cancelled")
			} else {
				_ = m.activity.info("Save cancelled")
			}
		} else {
			m.status = "Saving… (esc cancels)"
			if m.pdfPending {
				m.status = "Exporting PDF… (esc cancels)"
			}
		}
		return nil
	}
	if id, ok := matchHelpID(msg, presentationEditBindings()); ok {
		switch id {
		case "find":
			m.editor.Blur()
			m.editor.SetSearch(m.find.query())
			return m.find.open(m.width)
		case "pdf":
			return m.openPDFPrompt()
		case "save":
			return m.save()
		case "preview":
			return m.toggleTab()
		case "sheet":
			return m.openEmbeddedSpreadsheet()
		case "undo":
			if m.editor.CanUndo() {
				m.editor.Undo()
				return nil
			}
			return m.history("Undid", m.service.Undo)
		case "redo":
			if m.editor.CanRedo() {
				m.editor.Redo()
				return nil
			}
			return m.history("Redid", m.service.Redo)
		case "previewEsc":
			cmd := m.switchToPreview()
			m.status, m.errMessage = "", ""
			return cmd
		}
		return nil
	}
	m.discardWarning = false
	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	return cmd
}

func (m *presentationModel) updateFindKey(msg tea.Msg) tea.Cmd {
	action, cmd := m.find.update(msg)
	if !m.editing {
		var transitionCmd tea.Cmd
		switch action {
		case findChanged:
			transitionCmd = m.searchSlides(m.find.query())
		case findNext:
			transitionCmd = m.moveSearchMatch(1)
			m.find.blur()
		case findPrevious:
			transitionCmd = m.moveSearchMatch(-1)
			m.find.blur()
		case findClosed:
			transitionCmd = m.searchSlides("")
		}
		return tea.Batch(cmd, transitionCmd)
	}
	switch action {
	case findChanged:
		m.editor.SetSearch(m.find.query())
	case findNext:
		m.editor.MoveToMatch(1)
	case findPrevious:
		m.editor.MoveToMatch(-1)
	case findClosed:
		m.editor.ClearSearch()
		return tea.Batch(cmd, m.editor.Focus())
	}
	return cmd
}

func (m *presentationModel) updateBrowseKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.active && !isPresentationPageNavigationKey(key, m.find.visible) &&
		key != "enter" && key != "e" && key != "f5" {
		m.cancelPageTransition()
	}
	if key != "q" && key != "esc" && key != "ctrl+c" {
		m.discardWarning = false
	}
	if m.find.visible && !m.pending {
		if id, ok := matchHelpID(msg, filterHelp(presentationBrowseBindings(), "nextMatch", "prevMatch")); ok {
			if id == "nextMatch" {
				return m.moveSearchMatch(1)
			}
			return m.moveSearchMatch(-1)
		}
		if key == "esc" {
			m.find.close()
			m.searchSlides("")
			return nil
		}
	}
	if id, ok := matchHelpID(msg, filterHelp(presentationBrowseBindings(), "quit")); ok {
		_ = id
		switch key {
		case "ctrl+c":
			m.cancelPending()
			return m.requestClose("Ctrl+C")
		case "q":
			m.cancelPending()
			return m.requestClose("q")
		case "esc":
			if m.pending {
				pdfPending := m.pdfPending
				m.cancelPending()
				m.status, m.errMessage = "", ""
				if pdfPending {
					_ = m.activity.info("PDF export cancelled")
				} else {
					_ = m.activity.info("Cancelled")
				}
				return nil
			}
			m.cancelPending()
			return m.requestClose("Esc")
		}
	}
	if m.pending {
		m.status = "Working… (esc cancels)"
		return nil
	}
	if _, ok := matchHelpID(msg, filterHelp(presentationBrowseBindings(), "reload")); ok {
		if m.dirty() {
			m.status = "Unsaved changes: Ctrl+S saves before reloading"
			return nil
		}
		return m.load()
	}
	if !m.loaded {
		return nil
	}
	if m.dirty() {
		if _, ok := matchHelpID(msg, filterHelp(presentationBrowseBindings(), "font", "undo", "redo")); ok {
			m.status = "Unsaved changes: save or discard before changing the saved file"
			return nil
		}
	}
	if _, ok := matchHelpID(msg, filterHelp(presentationBrowseBindings(), "find")); ok {
		transitionCmd := m.searchSlides(m.find.query())
		return tea.Batch(transitionCmd, m.find.open(m.width))
	}
	if id, ok := matchHelpID(msg, presentationBrowseBindings()); ok {
		switch id {
		case "pdf":
			return m.openPDFPrompt()
		case "edit":
			if key == "f5" {
				return m.toggleTab()
			}
			return m.enterEdit()
		case "next":
			return m.navigateToPage(m.page + 1)
		case "prev":
			return m.navigateToPage(m.page - 1)
		case "first":
			return m.navigateToPage(0)
		case "last":
			return m.navigateToPage(m.pageCount() - 1)
		case "scrollDown":
			m.scroll++
			m.clampScroll()
		case "scrollUp":
			m.scroll--
			m.clampScroll()
		case "notes":
			m.showNotes = !m.showNotes
			m.clampScroll()
		case "font":
			fonts := []string{"courier", "helvetica", "times"}
			current := m.item.Font
			if current == "" {
				current = "courier"
			}
			next := fonts[0]
			for i, f := range fonts {
				if f == current {
					next = fonts[(i+1)%len(fonts)]
				}
			}
			ctx, seq := m.startOperation()
			m.status, m.errMessage = "Saving…", ""
			service, path := m.service, m.path
			return func() tea.Msg {
				item, err := service.SetFont(ctx, path, next)
				return presentationSavedMsg{seq: seq, item: item, err: err}
			}
		case "undo":
			return m.history("Undid", m.service.Undo)
		case "redo":
			return m.history("Redid", m.service.Redo)
		}
		return nil
	}
	return nil
}

// pageCount includes the title page followed by one page per slide.
func (m *presentationModel) pageCount() int { return len(m.deck.Slides) + 1 }

func (m *presentationModel) goToPage(page int) {
	m.cancelPageTransition()
	page = min(max(page, 0), m.pageCount()-1)
	if page != m.page {
		m.page, m.scroll = page, 0
	}
}

func isPresentationPageNavigationKey(key string, searching bool) bool {
	switch key {
	case "right", "l", "n", "space", "pgdown", "left", "h", "p", "pgup", "home", "g", "end", "G":
		return true
	case "N":
		return searching
	default:
		return false
	}
}

func (m *presentationModel) navigateToPage(page int) tea.Cmd {
	page = min(max(page, 0), m.pageCount()-1)
	if page == m.page {
		return nil
	}

	fromPage := m.page
	outgoing := ""
	// Terminal image placements cannot be composited safely as text frames.
	animate := !m.editing && m.canAnimate(m.pageHasImageDirectiveAt(fromPage) || m.pageHasImageDirectiveAt(page))
	if animate {
		outgoing = m.renderSlideContent()
	}

	m.goToPage(page)
	if !animate {
		return nil
	}
	m.startPageTransition(outgoing, page-fromPage)
	return m.schedulePageTransition(m.generation)
}

// canAnimate reports whether a text-frame transition may run: motion is
// enabled, the terminal is large enough, and neither side uses graphics.
func (m *presentationModel) canAnimate(graphics bool) bool {
	return !m.reducedMotion && m.loaded && !graphics && m.width >= 40 && m.height >= 10 &&
		!m.pending && m.embeddedEditor == nil && m.pdfPrompt == promptNone && !m.helpState.open
}

// startContentTransition begins a transition from a captured frame, or
// leaves the destination shown immediately when animation is ineligible.
func (m *presentationModel) startContentTransition(from string, direction int, graphics bool) tea.Cmd {
	if from == "" || !m.canAnimate(graphics) {
		m.cancelPageTransition()
		return nil
	}
	m.startPageTransition(from, direction)
	return m.schedulePageTransition(m.generation)
}

func (m *presentationModel) startPageTransition(outgoing string, direction int) {
	m.generation++
	m.from = outgoing
	m.spring = harmonica.NewSpring(harmonica.FPS(presentationTransitionFPS), 12, 1)
	m.position, m.velocity = 0, 0
	m.direction = 1
	if direction < 0 {
		m.direction = -1
	}
	m.active = true
}

func (m *presentationModel) cancelPageTransition() {
	if !m.active {
		return
	}
	m.active = false
	m.from = ""
	m.generation++
}

func (m *presentationModel) schedulePageTransition(generation uint64) tea.Cmd {
	if m.transitionScheduler != nil {
		return m.transitionScheduler(generation)
	}
	return nil
}

func (m *presentationModel) updatePageTransition(msg presentationTransitionTickMsg) tea.Cmd {
	if !m.active || msg.generation != m.generation {
		return nil
	}
	m.position, m.velocity = m.spring.Update(m.position, m.velocity, 1)
	if 1-m.position < 0.01 && math.Abs(m.velocity) < 0.05 {
		m.position, m.velocity = 1, 0
		m.active = false
		m.from = ""
		m.generation++
		return nil
	}
	return m.schedulePageTransition(msg.generation)
}

func (m *presentationModel) searchSlides(query string) tea.Cmd {
	m.rebuildSlideMatches(query)
	if len(m.searchMatches) > 0 {
		m.searchMatch = 0
		return m.gotoSearchMatch()
	} else {
		m.clampScroll()
		return nil
	}
}

func (m *presentationModel) rebuildSlideMatches(query string) {
	m.searchMatches = nil
	m.searchMatch = -1
	if !m.loaded || query == "" {
		m.clampScroll()
		return
	}
	page, showNotes, scroll := m.page, m.showNotes, m.scroll
	for currentPage := 0; currentPage < m.pageCount(); currentPage++ {
		m.page, m.showNotes = currentPage, true
		lines := m.pageLines()
		notesRow := -1
		for row, line := range lines {
			if strings.Contains(ansi.Strip(line), "Speaker notes") {
				notesRow = row
				break
			}
		}
		for _, match := range renderedMatches(lines, query, currentPage) {
			match.inNotes = notesRow >= 0 && match.row > notesRow
			m.searchMatches = append(m.searchMatches, match)
		}
	}
	m.page, m.showNotes, m.scroll = page, showNotes, scroll
}

func (m *presentationModel) gotoSearchMatch() tea.Cmd {
	if m.searchMatch < 0 || m.searchMatch >= len(m.searchMatches) {
		return nil
	}
	match := m.searchMatches[m.searchMatch]
	if match.page < 0 || match.page >= m.pageCount() {
		m.searchMatches, m.searchMatch = nil, -1
		return nil
	}
	transitionCmd := m.navigateToPage(match.page)
	if match.inNotes {
		m.showNotes = true
	}
	m.scroll = max(match.row-m.visibleLines()/2, 0)
	m.clampScroll()
	return transitionCmd
}

func (m *presentationModel) moveSearchMatch(step int) tea.Cmd {
	if len(m.searchMatches) == 0 {
		return nil
	}
	m.searchMatch = (m.searchMatch + step) % len(m.searchMatches)
	if m.searchMatch < 0 {
		m.searchMatch += len(m.searchMatches)
	}
	return m.gotoSearchMatch()
}

func (m *presentationModel) beginEdit() tea.Cmd {
	line, col, row := slideSourceLine(m.item.Source, m.page), 0, 0
	if m.scroll > 0 {
		if mappedLine, mappedCol, mappedRow, found := sourcePositionAtViewport(
			m.pageLines(), m.scroll, m.visibleLines(), m.item.Source, line,
		); found {
			line, col, row = mappedLine, mappedCol, mappedRow
		}
	}
	m.editing, m.discardWarning, m.editLoaded = true, false, true
	m.status, m.errMessage = "", ""
	m.lastAutosave = nil
	m.editor.SetValue(m.item.Source)
	m.editor.MarkContentSaved()
	m.workbook = m.item.Workbook.Clone()
	m.workbookDirty = false
	m.editor.SetCursorAtRow(editor.Point{Line: line, Col: col}, row)
	m.startAutosaveSession()
	return tea.Batch(m.editor.Focus(), m.scheduleAutosave(m.autosaveSession))
}

func (m *presentationModel) restoreDraft(source string, workbook spreadsheet.Workbook) tea.Cmd {
	m.editing, m.discardWarning, m.editLoaded = true, false, true
	m.errMessage = ""
	m.lastAutosave = nil
	m.draftStored = true
	m.editor.SetValue(source)
	m.editor.SetSavedBaseline(notetext.Document{Text: m.item.Source})
	m.workbook = workbook.Clone()
	m.workbookDirty = !workbook.Equal(m.item.Workbook)
	m.moveEditorToLine(slideSourceLine(source, m.page))
	m.startAutosaveSession()
	return tea.Batch(m.editor.Focus(), m.scheduleAutosave(m.autosaveSession))
}

func (m *presentationModel) openEmbeddedSpreadsheet() tea.Cmd {
	if !m.editing || m.pending {
		return nil
	}
	selection, err := selectEmbeddedSheet(m.workbook, sourceLineAt(m.editor))
	if err != nil {
		m.status, m.errMessage = "", err.Error()
		return nil
	}
	m.embeddedEditor = newEmbeddedSpreadsheetModel(selection.workbook, selection.activeSheet, m.theme, 100)
	m.embeddedEditor.width, m.embeddedEditor.height = m.width, m.height
	m.embeddedRef, m.embeddedNotes = selection.insertReference, selection.speakerNotes
	m.editor.Blur()
	_, cmd := m.embeddedEditor.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	return cmd
}

// enterEdit switches to the Edit tab. A loaded draft is restored with its
// cursor, selection, and workbook untouched; otherwise the editor starts
// from the saved source at the current slide. The switch itself is
// immediate; only the View blends from the captured preview frame.
func (m *presentationModel) enterEdit() tea.Cmd {
	if m.editing {
		return nil
	}
	outgoing := m.visibleContent()
	graphics := m.pageHasImageDirectiveAt(m.page)
	var cmd tea.Cmd
	if !m.editLoaded {
		cmd = m.beginEdit()
	} else {
		m.editing, m.discardWarning = true, false
		m.status, m.errMessage = "", ""
		m.startAutosaveSession()
		cmd = tea.Batch(m.editor.Focus(), m.scheduleAutosave(m.autosaveSession))
	}
	return tea.Batch(cmd, m.startContentTransition(outgoing, -1, graphics))
}

// switchToPreview switches to the Preview tab on the slide containing the
// cursor, preserving the editor draft, workbook, and recovery state. As
// with enterEdit, the switch is immediate and only the View blends.
func (m *presentationModel) switchToPreview() tea.Cmd {
	if !m.editing {
		return nil
	}
	outgoing := m.visibleContent()
	destination := pageForSourceLine(m.editor.Value(), m.editor.Cursor.Line)
	graphics := m.pageHasImageDirectiveAt(destination)
	m.goToPage(destination)
	m.editing, m.discardWarning = false, false
	m.editor.Blur()
	m.stopAutosave()
	return m.startContentTransition(outgoing, 1, graphics)
}

// toggleTab switches between the Edit and Preview tabs.
func (m *presentationModel) toggleTab() tea.Cmd {
	if m.editing {
		return m.switchToPreview()
	}
	return m.enterEdit()
}

// requestClose closes the presentation, first asking for confirmation when
// the draft has unsaved edits from either tab. again names the key whose
// second press confirms the close.
func (m *presentationModel) requestClose(again string) tea.Cmd {
	if m.dirty() && !m.discardWarning {
		m.discardWarning = true
		m.discardFocus.reset()
		m.status, m.errMessage = discardStatus(m.discardFocus.focus), ""
		return nil
	}
	return m.close()
}

func (m *presentationModel) dirty() bool {
	if !m.editing && !m.editLoaded {
		return false
	}
	if !m.editor.ContentEqualsSaved() || m.workbookDirty {
		return true
	}
	return m.embeddedEditor != nil && m.embeddedEditor.dirty()
}

func (m *presentationModel) pendingWorkbook() spreadsheet.Workbook {
	if m.embeddedEditor != nil {
		return m.embeddedEditor.book.Workbook()
	}
	return m.workbook.Clone()
}

func (m *presentationModel) recoverySource() string {
	source := m.editor.Value()
	if m.embeddedEditor == nil || m.embeddedRef == "" {
		return source
	}
	notePrefix := ""
	if m.embeddedNotes {
		notePrefix = ": "
	}
	return sourceWithEmbeddedReference(source, m.editor.Cursor, m.embeddedRef, notePrefix)
}

func (m *presentationModel) startAutosaveSession() {
	m.autosaveSession++
	if m.autosaveCancel != nil {
		m.autosaveCancel()
		m.autosaveCancel = nil
	}
}

func (m *presentationModel) stopAutosave() {
	m.startAutosaveSession()
}

func (m *presentationModel) scheduleAutosave(session uint64) tea.Cmd {
	if m.recoveryStore == nil || m.autosaveScheduler == nil {
		return nil
	}
	return m.autosaveScheduler(session)
}

func (m *presentationModel) saveRecovery(session uint64) tea.Cmd {
	if m.recoveryStore == nil {
		return nil
	}
	if !m.dirty() {
		if !m.draftStored {
			return m.scheduleAutosave(session)
		}
		store, path := m.recoveryStore, m.path
		return func() tea.Msg {
			return presentationAutosaveFinishedMsg{
				session: session,
				err:     store.DeleteRecovery(context.Background(), path),
				cleared: true,
			}
		}
	}
	source := m.recoverySource()
	workbook := m.pendingWorkbook()
	if m.draftStored && m.lastAutosave != nil && m.lastAutosave.source == source && m.lastAutosave.workbook.Equal(workbook) {
		return m.scheduleAutosave(session)
	}
	if !m.baselineEncodingValid {
		return m.encodeBaselineEncoding(session)
	}
	data, err := m.presentationRecoveryData(source, workbook)
	if err != nil {
		m.errMessage = "Autosave presentation: " + err.Error()
		return m.scheduleAutosave(session)
	}
	state := &presentationAutosaveState{source: source, workbook: workbook}
	m.draftStored = true
	ctx, cancel := context.WithCancel(context.Background())
	m.autosaveCancel = cancel
	store := m.recoveryStore
	draft := recovery.Draft{
		Path:      m.path,
		Kind:      string(artifact.PresentationKind),
		UpdatedAt: time.Now().UTC(),
	}
	return func() tea.Msg {
		encoded, err := json.Marshal(data)
		if err == nil {
			draft.Data = encoded
			err = store.SaveRecovery(ctx, draft)
		}
		return presentationAutosaveFinishedMsg{session: session, err: err, state: state}
	}
}

func (m *presentationModel) presentationRecoveryData(source string, workbook spreadsheet.Workbook) (presentationRecoveryData, error) {
	if !m.baselineEncodingValid {
		return presentationRecoveryData{}, fmt.Errorf("encode presentation baseline: baseline encoding not ready")
	}
	data := presentationRecoveryData{
		Baseline: m.baselineEncoding, BaselineBlocks: m.baselineBlocks, Source: source,
	}
	if !workbook.Equal(m.item.Workbook) {
		data.Workbook = &workbook
	}
	return data, nil
}

func (m *presentationModel) encodeBaselineEncoding(session uint64) tea.Cmd {
	if m.baselineEncodingValid || m.baselineEncodingPending {
		return m.scheduleAutosave(session)
	}
	m.baselineEncodingPending = true
	item, generation := m.item, m.baselineGeneration
	return func() tea.Msg {
		encoded, err := json.Marshal(item)
		if err != nil {
			return presentationBaselineEncodingMsg{session: session, generation: generation, err: fmt.Errorf("encode presentation baseline: %w", err)}
		}
		return presentationBaselineEncodingMsg{
			session: session, generation: generation, encoding: encoded,
			blocks: cloneRawMessages(item.Blocks),
		}
	}
}

func (m *presentationModel) presentationBaselineEncoded(msg presentationBaselineEncodingMsg) tea.Cmd {
	if msg.generation != m.baselineGeneration {
		return nil
	}
	m.baselineEncodingPending = false
	if msg.err != nil {
		m.errMessage = "Autosave presentation: " + msg.err.Error()
		if msg.session == m.autosaveSession && m.editing {
			return m.scheduleAutosave(msg.session)
		}
		return nil
	}
	if !m.baselineEncodingValid {
		m.baselineEncoding, m.baselineBlocks, m.baselineEncodingValid = msg.encoding, msg.blocks, true
	}
	if msg.session == m.autosaveSession && m.editing {
		return m.saveRecovery(msg.session)
	}
	return nil
}

func (m *presentationModel) invalidateBaselineEncoding() {
	m.baselineEncoding, m.baselineBlocks = nil, nil
	m.baselineEncodingValid, m.lastAutosave = false, nil
	m.baselineEncodingPending = false
	m.baselineGeneration++
}

func (m *presentationModel) close() tea.Cmd {
	m.cancelPageTransition()
	m.stopAutosave()
	return closeEditor(m.recoveryStore, m.path)
}

func (m *presentationModel) moveEditorToLine(line int) {
	m.editor.SetCursorAtRow(editor.Point{Line: line}, 0)
}

func trimLeftSpaces(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	return s
}

// slideSourceLine finds the source line of a page's heading for cursor
// placement. Page 0 is the title page; it skips headings inside fences.
func slideSourceLine(source string, page int) int {
	slide, fence := 0, ""
	index := 0
	for {
		var line string
		idx := strings.IndexByte(source, '\n')
		if idx >= 0 {
			line = source[:idx]
			source = source[idx+1:]
		} else {
			line = source
			source = ""
		}

		trimmed := trimLeftSpaces(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		} else if len(trimmed) > 0 {
			c := trimmed[0]
			if c == '`' || c == '~' {
				if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
					fence = trimmed[:3]
				}
			} else if c == '#' {
				if page == 0 && strings.HasPrefix(trimmed, "# ") {
					return index
				} else if strings.HasPrefix(trimmed, "## ") {
					slide++
					if slide == page {
						return index
					}
				}
			}
		}

		if idx < 0 {
			break
		}
		index++
	}
	return 0
}

// pageForSourceLine is the inverse of slideSourceLine: it returns the page
// containing a source line. Lines before the first slide heading belong to
// the title page.
func pageForSourceLine(source string, line int) int {
	slide, fence := 0, ""
	index := 0
	for index <= line {
		var text string
		idx := strings.IndexByte(source, '\n')
		if idx >= 0 {
			text = source[:idx]
			source = source[idx+1:]
		} else {
			text = source
			source = ""
		}

		trimmed := trimLeftSpaces(text)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		} else if len(trimmed) > 0 {
			c := trimmed[0]
			if c == '`' || c == '~' {
				if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
					fence = trimmed[:3]
				}
			} else if c == '#' {
				if strings.HasPrefix(trimmed, "## ") {
					slide++
				}
			}
		}

		if idx < 0 {
			break
		}
		index++
	}
	return slide
}

// leaveEditor returns to the viewer on the slide containing the cursor.
func (m *presentationModel) leaveEditor() {
	m.goToPage(pageForSourceLine(m.editor.Value(), m.editor.Cursor.Line))
	m.editing, m.discardWarning = false, false
	m.editor.Blur()
	m.stopAutosave()
	// Discard any workbook state that was not saved to the file.
	m.workbook = m.item.Workbook.Clone()
	m.workbookDirty = false
	m.lastAutosave = nil
	if m.draftStored && m.recoveryStore != nil {
		store, path := m.recoveryStore, m.path
		m.draftStored = false
		go func() {
			_ = store.DeleteRecovery(context.Background(), path)
		}()
	}
}

func (m *presentationModel) save() tea.Cmd {
	draft := m.editor.Value()
	if !m.dirty() {
		m.leaveEditor()
		m.status, m.errMessage = "No changes", ""
		return nil
	}
	if _, err := presentation.Parse(draft); err != nil {
		m.status, m.errMessage = "", "Invalid presentation: "+err.Error()
		return nil
	}
	ctx, seq := m.startOperation()
	m.errMessage = ""
	tick := m.activity.start("Saving…", "Esc cancels")
	service, expected := m.service, m.item
	workbook := m.workbook.Clone()
	op := func() tea.Msg {
		item, err := service.UpdateContent(ctx, expected, draft, workbook)
		return presentationSavedMsg{seq: seq, item: item, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *presentationModel) load() tea.Cmd {
	ctx, seq := m.startOperation()
	m.errMessage = ""
	tick := m.activity.start("Loading…", "Esc cancels")
	service, path := m.service, m.path
	op := func() tea.Msg {
		item, err := service.Get(ctx, path)
		return presentationLoadedMsg{seq: seq, item: item, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *presentationModel) history(prefix string, run func(context.Context) (string, error)) tea.Cmd {
	ctx, seq := m.startOperation()
	m.errMessage = ""
	tick := m.activity.start("Working…", "Esc cancels")
	op := func() tea.Msg {
		description, err := run(ctx)
		if err == nil {
			description = prefix + " " + strings.ToLower(description)
		}
		return presentationHistoryMsg{seq: seq, description: description, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *presentationModel) startOperation() (context.Context, int) {
	m.cancelPending()
	ctx, cancel := m.newOperationContext()
	m.cancelOperation = cancel
	m.pending = true
	m.seq++
	return ctx, m.seq
}

func (m *presentationModel) finishOperation() {
	if m.cancelOperation != nil {
		m.cancelOperation()
		m.cancelOperation = nil
	}
	m.pending = false
}

// cancelPending abandons the current operation; its late result is ignored.
func (m *presentationModel) cancelPending() {
	if m.pending {
		m.seq++
	}
	m.finishOperation()
	m.activity.finish()
	m.pdfPending = false
}

func (m *presentationModel) setError(prefix string, err error) {
	m.status, m.errMessage = "", ""
	switch {
	case errors.Is(err, context.Canceled):
		_ = m.activity.info("Cancelled")
	case errors.Is(err, presentation.ErrNotFound):
		_ = m.activity.fail(prefix + ": presentation not found")
	default:
		_ = m.activity.fail(prefix + ": " + err.Error())
	}
}

func (m *presentationModel) setItem(item presentation.Presentation) {
	m.cancelPageTransition()
	deck, err := presentation.Parse(item.Source)
	if err != nil {
		m.status, m.errMessage = "", "Invalid presentation: "+err.Error()
		return
	}
	m.item, m.deck, m.loaded = item, deck, true
	m.invalidateBaselineEncoding()
	m.workbook = item.Workbook.Clone()
	if m.editing {
		// History replaced the baseline out from under the open editor:
		// measure the buffer against the new file text, and the workbook
		// now matches the file again.
		m.editor.SetSavedBaseline(notetext.Document{Text: item.Source})
		m.workbookDirty = false
	}
	m.imageGraphicsUsed = m.imageGraphicsUsed || len(item.Images) > 0
	m.imageRevision++
	m.clearPresentationImageRenderCache()
	clear(m.chartImages)
	m.find.close()
	m.editor.ClearSearch()
	m.searchMatches, m.searchMatch = nil, -1
	m.status, m.errMessage = "", ""
	m.page = min(m.page, m.pageCount()-1)
	m.clampScroll()
}

// pageLines renders the current page as wrapped, sanitized terminal lines.
func (m *presentationModel) pageLines() []string {
	if !m.loaded {
		return nil
	}
	m.imageRowMarkers = make(map[rune]presentationImageRow)
	m.nextImageMarker = 0xf0000
	clear(m.chartImages)
	width := max(1, m.width-4)
	var text strings.Builder
	var title string
	imageSlots := make(map[string]presentationImageSlot)
	terminalCharts := make(map[string]spreadsheet.ChartData)
	nextSlot := 0
	slotFor := func(name, height, imageWidth string) string {
		slot := fmt.Sprintf("PIMG%d__", nextSlot)
		nextSlot++
		imageSlots[slot] = presentationImageSlot{name: name, height: height, width: imageWidth}
		return slot
	}
	if m.page == 0 {
		title = m.deck.Title
		text.WriteString(m.embeddedImageReferences(m.deck.Header, slotFor, terminalCharts))
	} else {
		slide := m.deck.Slides[m.page-1]
		title = slide.Title
		body := m.embeddedImageReferences(slide.Body, slotFor, terminalCharts)
		expanded, err := presentation.ExpandDirectivesContextWithImageRenderer(
			context.Background(), body, filepath.Dir(m.path), m.item.Images, slotFor,
		)
		if err == nil {
			body = expanded
		}
		text.WriteString(body)
		if m.showNotes {
			text.WriteString(glyphText("\n\n── Speaker notes ──\n"))
			if slide.Notes == "" {
				text.WriteString("(none)")
			} else {
				text.WriteString(strings.TrimSpace(m.embeddedImageReferences(slide.Notes, slotFor, terminalCharts)))
			}
		}
	}
	accent := m.theme.Heading
	lines := []string{
		accent.Render(runewidth.Truncate(sanitizeTerminalLine(title), width, ellipsis())),
		strings.Repeat(glyphText("─"), min(width, max(1, runewidth.StringWidth(sanitizeTerminalLine(title))))),
		"",
	}
	body := strings.ReplaceAll(sanitizeTerminalText(strings.Trim(text.String(), "\n")), "\t", "    ")
	if body != "" {
		rendered := renderMarkdown(body, width, m.theme)
		for _, line := range strings.Split(rendered, "\n") {
			plainLine := ansi.Strip(line)
			matchedSlot := false
			for slot, directive := range imageSlots {
				if strings.Contains(plainLine, slot) {
					remainingRows := max(m.visibleLines()-len(lines), 1)
					slotAt := strings.Index(line, slot)
					prefixWidth := ansi.StringWidth(line[:slotAt])
					availableCols := max(1, width-prefixWidth)
					if data, ok := terminalCharts[slot]; ok {
						chart := renderEmbeddedTerminalChart(data, availableCols, remainingRows, m.theme)
						for _, chartLine := range strings.Split(chart, "\n") {
							lines = append(lines, strings.Repeat(" ", prefixWidth)+chartLine)
						}
						matchedSlot = true
						break
					}
					image := m.renderPresentationImage(
						directive.name, directive.height, directive.width, remainingRows, availableCols,
					)
					if termimg.IsGraphicsOutput(termimg.DetectProtocol(), image.output) && image.pixels != nil {
						m.imageGraphicsUsed = true
						marker := m.nextPresentationImageMarker(body, image, 0)
						lines = append(lines, strings.Replace(line, slot, string(marker), 1))
						for row := 1; row < max(image.rows, 1); row++ {
							marker := m.nextPresentationImageMarker(body, image, row)
							lines = append(lines, strings.Repeat(" ", prefixWidth)+string(marker))
						}
					} else {
						outputLines := strings.Split(image.output, "\n")
						lines = append(lines, strings.Replace(line, slot, outputLines[0], 1))
						for row := 1; row < max(image.rows, 1); row++ {
							if row < len(outputLines) {
								lines = append(lines, strings.Repeat(" ", prefixWidth)+outputLines[row])
							} else {
								lines = append(lines, strings.Repeat(" ", prefixWidth))
							}
						}
					}
					matchedSlot = true
					break
				}
			}
			if !matchedSlot {
				lines = append(lines, line)
			}
		}
	}
	return lines
}

func (m *presentationModel) embeddedImageReferences(source string, slotFor func(string, string, string) string, terminalCharts map[string]spreadsheet.ChartData) string {
	if termimg.DetectProtocol() == termimg.ProtocolNone {
		expanded, _ := printing.ExpandEmbeddedReferencesWithChartRenderer(source, m.workbook, func(data spreadsheet.ChartData) string {
			slot := slotFor("", "", "")
			terminalCharts[slot] = data
			return slot
		})
		return expanded
	}
	expanded, images, _ := printing.ExpandEmbeddedReferencesWithImages(source, m.workbook)
	for _, img := range images {
		m.chartImages[img.Name] = img
		pattern := regexp.MustCompile(`!\[[^]]*\]\(` + regexp.QuoteMeta(img.Name) + `\)`)
		expanded = pattern.ReplaceAllString(expanded, slotFor(img.Name, "", ""))
	}
	return expanded
}

func (m *presentationModel) nextPresentationImageMarker(
	source string,
	rendered renderedPresentationImage,
	row int,
) rune {
	if m.nextImageMarker < 0xf0000 {
		m.nextImageMarker = 0xf0000
	}
	for {
		marker := m.nextImageMarker
		m.nextImageMarker++
		if !strings.ContainsRune(source, marker) {
			m.imageRowMarkers[marker] = presentationImageRow{image: rendered, row: row}
			return marker
		}
	}
}

func (m *presentationModel) renderPresentationImage(
	name, heightText, widthText string,
	availableRows, availableCols int,
) renderedPresentationImage {
	var data []byte
	if img, ok := m.chartImages[name]; ok {
		data = img.Data
	}
	for _, img := range m.item.Images {
		if data != nil {
			break
		}
		if img.Name == name {
			data = img.Data
			break
		}
	}
	if data == nil {
		return renderedPresentationImage{
			output: m.theme.Image.Render("[missing presentation image " + name + "]"),
			rows:   1,
		}
	}

	maxCols := min(max(1, m.width-4), max(availableCols, 1))
	maxRows := max(availableRows, 1)
	if heightText != "" && heightText != "_" {
		height, err := strconv.Atoi(heightText)
		if err != nil || height < 1 {
			return renderedPresentationImage{
				output: m.theme.Image.Render("[invalid image height " + heightText + "]"),
				rows:   1,
			}
		}
		maxRows = min(maxRows, height)
	}
	if widthText != "" && widthText != "_" {
		width, err := strconv.Atoi(widthText)
		if err != nil || width < 1 {
			return renderedPresentationImage{
				output: m.theme.Image.Render("[invalid image width " + widthText + "]"),
				rows:   1,
			}
		}
		maxCols = min(maxCols, width)
	}
	maxRows = max(maxRows, 1)

	cacheKey := fmt.Sprintf("%s:%d:%d:%d", name, maxCols, maxRows, termimg.DetectProtocol())
	if rendered, ok := m.imageRenderCache[cacheKey]; ok {
		m.touchPresentationImageRenderCache(cacheKey)
		return rendered
	}
	img, err := termimg.DecodeImage(data)
	if err != nil {
		rendered := renderedPresentationImage{
			output: m.theme.Image.Render("[could not render image " + name + ": " + err.Error() + "]"),
			rows:   1,
		}
		m.storePresentationImageRender(cacheKey, rendered)
		return rendered
	}
	cols, rows := termimg.CellSize(img, maxCols, maxRows)
	if presentationImageScaledBytes(cols, rows) > maxPresentationImageCacheBytes {
		rendered := renderedPresentationImage{
			output: m.theme.Image.Render("[presentation image too large to render: " + name + "]"),
			rows:   1,
		}
		m.storePresentationImageRender(cacheKey, rendered)
		return rendered
	}
	output, rows := termimg.RenderPixels(img, maxCols, maxRows, termimg.DetectProtocol())
	rendered := renderedPresentationImage{output: output, cols: cols, rows: max(rows, 1)}
	if termimg.IsGraphicsOutput(termimg.DetectProtocol(), output) {
		scaled := image.NewNRGBA(image.Rect(0, 0,
			cols*documentImagePixelScale, rows*2*documentImagePixelScale))
		bounds := img.Bounds()
		for y := 0; y < scaled.Bounds().Dy(); y++ {
			for x := 0; x < scaled.Bounds().Dx(); x++ {
				sourceX := bounds.Min.X + x*bounds.Dx()/scaled.Bounds().Dx()
				sourceY := bounds.Min.Y + y*bounds.Dy()/scaled.Bounds().Dy()
				scaled.Set(x, y, img.At(sourceX, sourceY))
			}
		}
		rendered.pixels = scaled
	}
	m.storePresentationImageRender(cacheKey, rendered)
	return rendered
}

// presentationImageScaledBytes estimates the retained pixel bytes for a
// rendered cell size, using the same geometry as the scaled copy made for
// graphics protocols. It returns a value above the cache byte bound when
// the multiplication would overflow instead of wrapping.
func presentationImageScaledBytes(cols, rows int) int {
	if cols <= 0 || rows <= 0 {
		return 0
	}
	const bytesPerCell = documentImagePixelScale * 2 * documentImagePixelScale * 4
	if int64(rows) > math.MaxInt64/bytesPerCell ||
		int64(cols) > math.MaxInt64/(bytesPerCell*int64(rows)) {
		return maxPresentationImageCacheBytes + 1
	}
	return cols * rows * bytesPerCell
}

func presentationImageRenderCacheCost(rendered renderedPresentationImage) int {
	cost := len(rendered.output)
	if rendered.pixels != nil {
		cost += len(rendered.pixels.Pix)
	}
	return cost
}

func (m *presentationModel) clearPresentationImageRenderCache() {
	m.imageRenderCache = make(map[string]renderedPresentationImage)
	m.imageRenderCacheOrder = nil
	m.imageRenderCacheBytes = 0
}

func (m *presentationModel) removePresentationImageRenderCacheKey(key string) {
	for i, cached := range m.imageRenderCacheOrder {
		if cached == key {
			m.imageRenderCacheOrder = append(m.imageRenderCacheOrder[:i], m.imageRenderCacheOrder[i+1:]...)
			return
		}
	}
}

func (m *presentationModel) touchPresentationImageRenderCache(key string) {
	m.removePresentationImageRenderCacheKey(key)
	m.imageRenderCacheOrder = append(m.imageRenderCacheOrder, key)
}

// storePresentationImageRender inserts rendered into the bounded cache,
// evicting least-recently-used entries until the entry-count and byte
// bounds hold. Entries larger than the whole byte bound are not retained.
func (m *presentationModel) storePresentationImageRender(key string, rendered renderedPresentationImage) {
	if m.imageRenderCache == nil {
		m.imageRenderCache = make(map[string]renderedPresentationImage)
	}
	cost := presentationImageRenderCacheCost(rendered)
	if cost > maxPresentationImageCacheBytes {
		return
	}
	if old, ok := m.imageRenderCache[key]; ok {
		m.imageRenderCacheBytes -= presentationImageRenderCacheCost(old)
		m.removePresentationImageRenderCacheKey(key)
	}
	for len(m.imageRenderCacheOrder) > 0 && (len(m.imageRenderCache) >= maxPresentationImageCacheEntries ||
		m.imageRenderCacheBytes+cost > maxPresentationImageCacheBytes) {
		oldest := m.imageRenderCacheOrder[0]
		m.imageRenderCacheBytes -= presentationImageRenderCacheCost(m.imageRenderCache[oldest])
		delete(m.imageRenderCache, oldest)
		m.imageRenderCacheOrder = m.imageRenderCacheOrder[1:]
	}
	m.imageRenderCache[key] = rendered
	m.imageRenderCacheOrder = append(m.imageRenderCacheOrder, key)
	m.imageRenderCacheBytes += cost
}

func (m *presentationModel) visibleLines() int {
	promptRows := 0
	if m.pdfPrompt != promptNone {
		promptRows = 1
	}
	return max(1, m.height-5-promptRows)
}

func (m *presentationModel) clampScroll() {
	limit := max(0, len(m.pageLines())-m.visibleLines())
	m.scroll = min(max(m.scroll, 0), limit)
}

func (m *presentationModel) View() tea.View {
	if m.embeddedEditor != nil {
		return m.embeddedEditor.View()
	}
	return tea.NewView(m.viewContent())
}

func (m *presentationModel) viewContent() string {
	view := m.presentationView()
	if m.imageGraphicsUsed && termimg.DetectProtocol() != termimg.ProtocolNone {
		view = m.paintPresentationImages(view)
		view = repaintImageFrame(view, m.imageFrame)
	}
	return view
}

func (m *presentationModel) paintPresentationImages(view string) string {
	type placement struct {
		top, last, x, width, sourceRow int
		image                          renderedPresentationImage
	}
	var images []placement
	lines := strings.Split(view, "\n")
	for row, line := range lines {
		var painted strings.Builder
		for offset := 0; offset < len(line); {
			marker, size := utf8.DecodeRuneInString(line[offset:])
			rowInfo, found := m.imageRowMarkers[marker]
			if !found {
				painted.WriteString(line[offset : offset+size])
				offset += size
				continue
			}
			x := ansi.StringWidth(line[:offset])
			width := min(rowInfo.image.cols, max(m.width-x-1, 0))
			painted.WriteByte(' ')
			if width == 0 {
				offset += size
				continue
			}
			merged := false
			for p := range images {
				previous := &images[p]
				if previous.image.pixels == rowInfo.image.pixels && previous.x == x && previous.width == width &&
					previous.sourceRow+previous.last-previous.top+1 == rowInfo.row &&
					previous.last+1 == row {
					previous.last = row
					merged = true
					break
				}
			}
			if !merged {
				images = append(images, placement{
					top: row, last: row, x: x, width: width,
					sourceRow: rowInfo.row, image: rowInfo.image,
				})
			}
			offset += size
		}
		lines[row] = painted.String()
	}
	for _, img := range images {
		scale := documentImagePixelScale
		top := img.sourceRow * 2 * scale
		height := (img.last - img.top + 1) * 2 * scale
		cropped := img.image.pixels.SubImage(image.Rect(0, top,
			img.width*scale, top+height))
		var output string
		switch termimg.DetectProtocol() {
		case termimg.ProtocolKitty:
			output = termimg.RenderKitty(cropped, img.width, img.last-img.top+1)
		case termimg.ProtocolITerm2:
			output = termimg.RenderITerm2(cropped, img.width, img.last-img.top+1)
		case termimg.ProtocolSixel:
			output = termimg.RenderSixel(cropped, img.width, img.last-img.top+1)
		}
		if output == "" {
			continue
		}
		// Text repaints erase Sixel and iTerm2 pixels. Paint only after the
		// entire image rectangle, including its blank rows, has been written.
		position := "\r"
		if img.last > img.top {
			position += fmt.Sprintf("\x1b[%dA", img.last-img.top)
		}
		if img.x > 0 {
			position += fmt.Sprintf("\x1b[%dC", img.x)
		}
		lines[img.last] += "\x1b[s" + position + output + "\x1b[u"
	}
	return strings.Join(lines, "\n")
}

func (m *presentationModel) presentationView() string {
	clearImages := ""
	if m.imageGraphicsUsed && termimg.DetectProtocol() == termimg.ProtocolKitty {
		clearImages = termimg.ClearKittyPlacements()
	}
	if m.width < 20 || m.height < presentationChromeLines+2 {
		return clearImages + "Terminal too small. Press q to quit."
	}
	content := m.visibleContent()
	if m.pdfPrompt != promptNone {
		content = m.pdfPromptView() + "\n" + content
	}
	status := m.renderStatus()
	if m.editing && m.find.active {
		status = m.find.view(m.editor.MatchCount(), m.editor.ActiveMatch(), m.width)
	} else if m.find.visible && !m.editing {
		status = m.find.view(len(m.searchMatches), m.searchMatch, m.width)
	}
	if m.helpState.open {
		title, defs := m.presentationBindings()
		return clearImages + chromeLayout(m.width, m.height, m.renderHeader(m.theme.Chrome), m.presentationStrip(), m.helpState.view(defs, title, m.width, m.height, m.theme), status, m.presentationFrameSpec(), m.theme)
	}
	return clearImages + chromeLayout(m.width, m.height, m.renderHeader(m.theme.Chrome), m.presentationStrip(), content, status, m.presentationFrameSpec(), m.theme)
}

// visibleContent returns the content frame as currently shown: the raw
// editor or slide frame, or the blend between the captured outgoing frame
// and that destination while a transition is active. It never mutates
// editor, cursor, selection, or viewport state.
func (m *presentationModel) visibleContent() string {
	if m.editing {
		current := m.editor.View()
		if !m.active {
			return current
		}
		return strings.Join(presentationTransitionLines(
			strings.Split(m.from, "\n"), strings.Split(current, "\n"),
			max(m.width-4, 1), m.position, m.direction), "\n")
	}
	return m.renderSlideContent()
}

func (m *presentationModel) pageHasImageDirective() bool {
	return m.pageHasImageDirectiveAt(m.page)
}

func (m *presentationModel) pageHasImageDirectiveAt(page int) bool {
	if !m.loaded || page <= 0 || page > len(m.deck.Slides) {
		return false
	}
	for _, line := range strings.Split(m.deck.Slides[page-1].Body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), ".image ") {
			return true
		}
	}
	return false
}

func (m *presentationModel) imageViewState() presentationImageViewState {
	if m.editing || !m.imageGraphicsUsed || !m.pageHasImageDirective() ||
		m.width < 20 || m.height < presentationChromeLines+2 ||
		termimg.DetectProtocol() == termimg.ProtocolNone {
		return presentationImageViewState{}
	}
	return presentationImageViewState{
		page: m.page, scroll: m.scroll, width: m.width, height: m.height,
		showNotes: m.showNotes, pdfPrompt: m.pdfPrompt, revision: m.imageRevision,
	}
}

func (m *presentationModel) plainHeader() string {
	if m.path != "" {
		return glyphText("parchment  ·  " + sanitizeTerminalLine(m.path))
	}
	return "Presentation"
}

func (m *presentationModel) presentationFrameSpec() frameSpec {
	title := "Presentation"
	counter := ""
	if m.loaded {
		title = sanitizeTerminalLine(m.deck.Title)
		if m.editing {
			counter = fmt.Sprintf("Line %s/%s", formatCount(m.editor.Cursor.Line+1), formatCount(max(m.editor.LineCount(), 1)))
		} else {
			counter = fmt.Sprintf("Slide %s/%s", formatCount(m.page), formatCount(len(m.deck.Slides)))
		}
	}
	return focusedFrame(title, unsavedState(m.dirty()), counter)
}

func (m *presentationModel) renderHeader(chrome lipgloss.Style) string {
	header := withEditPreviewTabs(m.plainHeader(), m.width, m.editing)
	return chrome.Render(runewidth.Truncate(header, max(m.width, 1), ellipsis()))
}

func (m *presentationModel) renderSlideContent() string {
	lines := m.pageLines()
	if m.find.visible && m.find.query() != "" {
		lines = highlightLines(lines, m.find.query(), m.theme)
	}
	visibleLines := m.visibleLines()
	if m.active {
		current := make([]string, visibleLines)
		for i := range current {
			if index := m.scroll + i; index < len(lines) {
				current[i] = lines[index]
			}
		}
		lines = presentationTransitionLines(
			strings.Split(m.from, "\n"), current, max(m.width-4, 1),
			m.position, m.direction,
		)
		return strings.Join(lines, "\n")
	}
	var slideBuf strings.Builder
	for i := 0; i < visibleLines; i++ {
		if i > 0 {
			slideBuf.WriteByte('\n')
		}
		if index := m.scroll + i; index < len(lines) {
			slideBuf.WriteString(lines[index])
		}
	}
	return slideBuf.String()
}

func presentationTransitionLines(from, to []string, width int, position float64, direction int) []string {
	shift := min(max(int(float64(width)*position+0.5), 0), width)
	lines := make([]string, max(len(from), len(to)))
	for row := range lines {
		var oldLine, newLine string
		if row < len(from) {
			oldLine = from[row]
		}
		if row < len(to) {
			newLine = to[row]
		}
		if direction >= 0 {
			leftWidth := width - shift
			lines[row] = fitPresentationTransitionPart(ansi.Cut(oldLine, shift, width), leftWidth) +
				fitPresentationTransitionPart(ansi.Cut(newLine, 0, shift), shift)
		} else {
			lines[row] = fitPresentationTransitionPart(ansi.Cut(newLine, width-shift, width), shift) +
				fitPresentationTransitionPart(ansi.Cut(oldLine, 0, width-shift), width-shift)
		}
	}
	return lines
}

func fitPresentationTransitionPart(part string, width int) string {
	return part + strings.Repeat(" ", max(width-ansi.StringWidth(part), 0))
}

func (m *presentationModel) renderStatus() string {
	if view := m.activity.View(); view != "" {
		return runewidth.Truncate(sanitizeTerminalLine(view), m.width, ellipsis())
	}
	status := m.status
	if m.errMessage != "" {
		status = "Error: " + m.errMessage
	} else if status == "" && m.loaded {
		status = "Ready"
	}
	return runewidth.Truncate(sanitizeTerminalLine(status), m.width, ellipsis())
}
