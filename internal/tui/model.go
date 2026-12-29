package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/imageedit"
	"github.com/ramjac/parchment/internal/note"
	"github.com/ramjac/parchment/internal/notetext"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/recovery"
	"github.com/ramjac/parchment/internal/spreadsheet"
	tuitheme "github.com/ramjac/parchment/internal/tui/theme"
)

// Config selects the one artifact file the interactive editor opens.
type Config struct {
	// Path is the artifact file. A missing file is created.
	Path string
	// Kind is the artifact kind. When empty, the editor asks which kind to
	// create.
	Kind artifact.Kind
	// Edit opens an existing document in its editor instead of its reader.
	Edit          bool
	Notes         *note.Service
	Documents     *document.Service
	Spreadsheets  *spreadsheet.Service
	Presentations *presentation.Service
	Images        *imageedit.Service
	Recovery      recovery.Store
	Theme         config.Theme
	UndoLimit     int
	LastPDFPath   string
	PDFStore      PDFExportStore
	NoteEncoding  string
}

// PDFExportStore persists PDF output and the last destination path.
type PDFExportStore interface {
	WritePDFExport(context.Context, string, string, []byte, bool) error
	SavePDFPath(context.Context, string) error
}

// Theme is the shared semantic style set used across TUI components.
type Theme = tuitheme.Theme

func resolveTheme(c config.Theme) Theme { return tuitheme.Resolve(c) }

type stage int

const (
	stageOpening stage = iota
	stageChooseKind
	stageRecovery
	stageNote
	stageDocument
	stageSpreadsheet
	stagePresentation
	stageImage
	stageFailed
)

type fileOpenedMsg struct {
	kind        artifact.Kind
	note        note.Note
	text        *note.TextSnapshot
	document    document.Document
	book        spreadsheet.Spreadsheet
	deck        presentation.Presentation
	history     *historyAvailability
	image       *imageedit.Image
	created     bool
	draft       recovery.Draft
	hasDraft    bool
	noteOpenErr error
	err         error
}

type historyAvailability struct {
	canUndo bool
	canRedo bool
	err     error
}

type noteSavedMsg struct {
	note       note.Note
	text       *note.TextSnapshot
	history    *historyAvailability
	err        error
	cleanupErr error
}

type historyChangedMsg struct {
	description string
	note        note.Note
	text        *note.TextSnapshot
	changed     bool
	history     *historyAvailability
	err         error
}

type recoveryDiscardedMsg struct{ err error }
type autosaveTickMsg struct{ session uint64 }
type autosaveFinishedMsg struct {
	session uint64
	err     error
	// cleared reports that the draft was deleted because the editor was clean.
	cleared bool
}

const autosaveInterval = 2 * time.Second

// Model is the interactive editor for one artifact file. It owns UI state
// only; artifact rules live in the services.
type Model struct {
	path          string
	kind          artifact.Kind
	edit          bool
	service       *note.Service
	spreadsheets  *spreadsheet.Service
	presentations *presentation.Service
	images        *imageedit.Service
	recoveryStore recovery.Store
	theme         Theme
	themeConfig   config.Theme
	autoThemeDark bool
	undoLimit     int
	noteEncoding  string
	stage         stage
	width         int
	height        int
	sizeKnown     bool
	pending       bool
	status        string
	errMessage    string
	activity      activity

	newOperationContext func() (context.Context, context.CancelFunc)
	cancelOperation     context.CancelFunc

	// Startup state.
	opened        fileOpenedMsg
	recoveryFocus int

	// Note editor state.
	noteEditor

	documents *documentsScreen
	sheet     *spreadsheetModel
	deck      *presentationModel
	image     *imageModel
}

// NewModel creates the interactive editor for config.Path.
func NewModel(config Config) Model {
	if config.NoteEncoding == "" {
		config.NoteEncoding = notetext.Auto
	}
	undoLimit := config.UndoLimit
	if undoLimit < 1 {
		undoLimit = 100
	}
	resolvedTheme := resolveTheme(config.Theme)
	m := Model{
		path: config.Path, kind: config.Kind, edit: config.Edit,
		service: config.Notes, spreadsheets: config.Spreadsheets, presentations: config.Presentations,
		images:        config.Images,
		recoveryStore: config.Recovery,
		theme:         resolvedTheme,
		themeConfig:   config.Theme,
		autoThemeDark: tuitheme.AutoDark(),
		undoLimit:     undoLimit,
		noteEncoding:  config.NoteEncoding,
		noteEditor:    newNoteEditor(undoLimit, resolvedTheme),
		activity:      newActivity(),
		newOperationContext: func() (context.Context, context.CancelFunc) {
			return context.WithCancel(context.Background())
		},
	}
	m.noteEditor.pdfStore = config.PDFStore
	m.noteEditor.lastPDFPath = config.LastPDFPath
	if config.Documents != nil {
		m.documents = newDocumentsScreen(config.Documents, config.Path, m.newOperationContext, m.theme, undoLimit)
		m.documents.backgroundReader = true
		m.documents.recoveryStore = config.Recovery
		m.documents.pdfStore = config.PDFStore
		m.documents.lastPDFPath = config.LastPDFPath
		m.documents.autosaveScheduler = func(session uint64) tea.Cmd {
			return tea.Tick(autosaveInterval, func(time.Time) tea.Msg {
				return documentAutosaveTickMsg{session: session}
			})
		}
	}
	if m.kind == "" {
		m.stage = stageChooseKind
	}
	return m
}

// Init opens the file unless the user must first choose a kind.
func (m *Model) Init() tea.Cmd {
	if m.stage == stageChooseKind {
		return nil
	}
	return m.openFile(m.kind)
}

// openFile loads the file, creating it when missing, and looks for an
// autosaved draft of note or document edits for its path.
func (m *Model) openFile(kind artifact.Kind) tea.Cmd {
	m.kind, m.stage, m.pending = kind, stageOpening, true
	ctx := m.startOperation()
	tick := m.activity.start("Opening…", "Ctrl+C cancels")
	path, notes, store, encoding := m.path, m.service, m.recoveryStore, m.noteEncoding
	sheets, decks := m.spreadsheets, m.presentations
	images := m.images
	var documents *document.Service
	if m.documents != nil {
		documents = m.documents.service
	}
	op := func() tea.Msg {
		msg := fileOpenedMsg{kind: kind}
		if kind == artifact.NoteKind && store != nil {
			msg.draft, msg.hasDraft, msg.err = store.LoadRecovery(ctx, path)
			if msg.err != nil {
				return msg
			}
		}
		switch {
		case kind == artifact.ImageKind && images != nil:
			msg.image, msg.err = images.Load(ctx, path)
		case kind == artifact.NoteKind && notes != nil:
			snapshot, openErr, err := openNoteText(ctx, notes, path, encoding, msg.draft, msg.hasDraft)
			msg.err = err
			msg.noteOpenErr = openErr
			msg.note = snapshot.Note
			if snapshot.Plain {
				msg.text = &snapshot
			}
			if errors.Is(msg.err, note.ErrNotFound) {
				msg.note, msg.err = notes.Create(ctx, path, "")
				msg.created = true
			}
		case kind == artifact.DocumentKind && documents != nil:
			msg.document, msg.err = documents.Get(ctx, path)
			if errors.Is(msg.err, document.ErrNotFound) {
				msg.document, msg.err = documents.Create(ctx, path, document.Draft{Layout: document.DefaultLayout()})
				msg.created = true
			}
		case kind == artifact.SpreadsheetKind && sheets != nil:
			msg.book, msg.err = sheets.Get(ctx, path)
			if errors.Is(msg.err, spreadsheet.ErrNotFound) {
				msg.book, msg.err = sheets.Create(ctx, path, nil)
				msg.created = true
			}
		case kind == artifact.PresentationKind && decks != nil:
			msg.deck, msg.err = decks.Get(ctx, path)
			if errors.Is(msg.err, presentation.ErrNotFound) {
				msg.deck, msg.err = decks.Create(ctx, path, "")
				msg.created = true
			}
		default:
			msg.err = fmt.Errorf("the interactive editor cannot open %s artifacts", kind)
		}
		if msg.err == nil {
			switch kind {
			case artifact.NoteKind:
				msg.history = queryHistoryAvailability(ctx, notes.HistoryAvailability)
			case artifact.DocumentKind:
				msg.history = queryHistoryAvailability(ctx, documents.HistoryAvailability)
			}
		}
		if msg.err == nil && store != nil && kind != artifact.ImageKind && kind != artifact.NoteKind {
			msg.draft, msg.hasDraft, msg.err = store.LoadRecovery(ctx, path)
		}
		return msg
	}
	return tea.Batch(op, tick)
}

// Update applies a terminal message to the editor.
func (m *Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	message = normalizeTerminalKey(message)
	if background, ok := message.(tea.BackgroundColorMsg); ok {
		return m, m.updateBackgroundTheme(background.IsDark())
	}
	// Record the size before delegating: the file may open before the first
	// size arrives, and the shell's view checks the size too.
	size, resized := message.(tea.WindowSizeMsg)
	var documentResize tea.Cmd
	if resized {
		m.width, m.height = size.Width, size.Height
		m.sizeKnown = true
		m.resizeEditors()
		if m.documents != nil {
			documentResize = m.documents.resize(size.Width, size.Height)
		}
	}
	switch {
	case m.stage == stageImage && m.image != nil:
		_, cmd := m.image.Update(message)
		return m, cmd
	case m.stage == stageSpreadsheet && m.sheet != nil:
		_, cmd := m.sheet.Update(message)
		return m, cmd
	case m.stage == stagePresentation && m.deck != nil:
		_, cmd := m.deck.Update(message)
		return m, cmd
	}
	if resized {
		return m, documentResize
	}
	if _, ok := message.(documentMessage); ok && m.documents != nil {
		return m, m.documents.update(message)
	}
	if m.stage == stageDocument && m.documents != nil {
		switch message.(type) {
		case tea.KeyPressMsg, mouseEvent, activityTickMsg:
			return m, m.documents.update(message)
		}
	}
	switch msg := message.(type) {
	case activityTickMsg:
		return m, m.activity.update(msg)
	case fileOpenedMsg:
		return m.handleFileOpened(msg)
	case recoveryDiscardedMsg:
		return m.handleRecoveryDiscarded(msg)
	case autosaveTickMsg:
		return m.handleAutosaveTick(msg)
	case autosaveFinishedMsg:
		return m.handleAutosaveFinished(msg)
	case noteSavedMsg:
		return m.handleNoteSaved(msg)
	case notePDFExportedMsg:
		return m, m.notePDFExported(msg)
	case historyChangedMsg:
		return m.handleHistoryChanged(msg)
	case mouseEvent:
		return m.handleMouse(msg)
	case tea.KeyPressMsg:
		return m, m.updateKey(msg)
	case tea.PasteMsg:
		if m.stage == stageNote && m.helpState.open {
			return m, nil
		}
		if m.stage == stageNote && !m.pending && m.pdfPrompt == promptPDF {
			var cmd tea.Cmd
			m.pdfInput, cmd = m.pdfInput.Update(msg)
			return m, cmd
		}
		if m.stage == stageNote && !m.pending && !m.previewing && m.pdfPrompt == promptNone {
			if m.find.active {
				return m, m.updateFindKey(msg)
			}
			m.discardWarning = false
			return m, m.updateNoteInput(msg)
		}
	}
	if m.stage == stageDocument && m.documents != nil {
		return m, m.documents.update(message)
	}
	if m.stage == stageNote && m.find.active && m.pdfPrompt == promptNone {
		return m, m.updateFindKey(message)
	}
	return m, nil
}

func (m *Model) applyHistoryAvailability(availability *historyAvailability) {
	if availability == nil {
		return
	}
	if availability.err != nil {
		if !errors.Is(availability.err, context.Canceled) {
			m.status = "History unavailable: " + availability.err.Error()
		}
		return
	}
	m.canUndo, m.canRedo = availability.canUndo, availability.canRedo
}

func queryHistoryAvailability(ctx context.Context, query func(context.Context) (bool, bool, error)) *historyAvailability {
	canUndo, canRedo, err := query(ctx)
	return &historyAvailability{canUndo: canUndo, canRedo: canRedo, err: err}
}

func (m *Model) handleFileOpened(msg fileOpenedMsg) (tea.Model, tea.Cmd) {
	m.finishOperation()
	m.pending = false
	if msg.err != nil {
		m.stage, m.errMessage = stageFailed, msg.err.Error()
		_ = m.activity.fail(msg.err.Error())
		return m, nil
	}
	m.opened = msg
	if msg.kind == artifact.NoteKind {
		m.applyHistoryAvailability(msg.history)
	} else if msg.kind == artifact.DocumentKind && m.documents != nil {
		m.documents.applyHistoryAvailability(msg.history)
	}
	if msg.hasDraft {
		m.stage = stageRecovery
		if msg.created {
			return m, m.activity.succeed("Created " + m.path)
		}
		m.activity.finish()
		return m, nil
	}
	editorCmd := m.enterEditor()
	if !msg.created {
		m.activity.finish()
		return m, editorCmd
	}
	createdText := "Created " + m.path
	m.activity.finish()
	switch msg.kind {
	case artifact.SpreadsheetKind:
		if m.sheet != nil {
			return m, tea.Batch(m.sheet.activity.succeed(createdText), editorCmd)
		}
	case artifact.PresentationKind:
		if m.deck != nil {
			return m, tea.Batch(m.deck.activity.succeed(createdText), editorCmd)
		}
	case artifact.DocumentKind:
		if m.documents != nil {
			return m, tea.Batch(m.documents.activity.succeed(createdText), editorCmd)
		}
	case artifact.ImageKind:
		if m.image != nil {
			return m, tea.Batch(m.image.activity.succeed(createdText), editorCmd)
		}
	}
	return m, tea.Batch(m.activity.succeed(createdText), editorCmd)
}

func (m *Model) handleRecoveryDiscarded(msg recoveryDiscardedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.errMessage = "Discard autosaved draft: " + msg.err.Error()
		return m, nil
	}
	m.status = "Autosaved draft discarded"
	if m.opened.noteOpenErr != nil {
		return m, m.openFile(artifact.NoteKind)
	}
	return m, m.enterEditor()
}

func (m *Model) handleAutosaveTick(msg autosaveTickMsg) (tea.Model, tea.Cmd) {
	if msg.session == m.autosaveSession && m.stage == stageNote {
		return m, m.saveNoteRecovery(msg.session)
	}
	return m, nil
}

func (m *Model) handleAutosaveFinished(msg autosaveFinishedMsg) (tea.Model, tea.Cmd) {
	if msg.session == m.autosaveSession {
		if m.autosaveCancel != nil {
			m.autosaveCancel()
			m.autosaveCancel = nil
		}
		if msg.cleared && msg.err == nil {
			m.draftStored = false
		}
		if msg.err != nil && !errors.Is(msg.err, context.Canceled) {
			m.errMessage = "Autosave failed: " + msg.err.Error()
		}
		if m.stage == stageNote {
			return m, m.scheduleAutosave(msg.session)
		}
	}
	return m, nil
}

func (m *Model) handleNoteSaved(msg noteSavedMsg) (tea.Model, tea.Cmd) {
	m.finishOperation()
	m.pending = false
	m.applyHistoryAvailability(msg.history)
	if msg.err != nil {
		var infoCmd tea.Cmd
		if errors.Is(msg.err, context.Canceled) {
			m.errMessage, m.status = "", ""
			infoCmd = m.activity.info("Save cancelled; unsaved changes remain")
		} else {
			m.errMessage = ""
			_ = m.activity.fail(msg.err.Error())
		}
		m.startAutosaveSession()
		return m, tea.Batch(infoCmd, m.scheduleAutosave(m.autosaveSession))
	}
	m.bodyInput.ResetHistory()
	if msg.text != nil {
		m.markTextSaved(*msg.text)
	} else {
		m.markSaved(msg.note)
	}
	m.errMessage, m.status = "", ""
	savedText := "Saved “" + msg.note.Title + "”"
	if msg.cleanupErr != nil {
		savedText += " (could not remove recovery draft: " + msg.cleanupErr.Error() + ")"
	}
	successCmd := m.activity.succeed(savedText)
	m.applyHistoryAvailability(msg.history)
	m.startAutosaveSession()
	return m, tea.Batch(successCmd, m.scheduleAutosave(m.autosaveSession))
}

func (m *Model) handleHistoryChanged(msg historyChangedMsg) (tea.Model, tea.Cmd) {
	m.finishOperation()
	m.pending = false
	m.applyHistoryAvailability(msg.history)
	if msg.err != nil {
		m.errMessage = ""
		if errors.Is(msg.err, context.Canceled) {
			return m, m.activity.info("Cancelled")
		}
		_ = m.activity.fail(msg.err.Error())
		if msg.changed {
			m.stage = stageFailed
		}
		return m, nil
	}
	if msg.text != nil {
		if !m.startTextEdit(*msg.text) {
			m.stage = stageFailed
			_ = m.activity.fail("History operation failed")
			return m, nil
		}
	} else {
		m.loadNote(msg.note)
	}
	m.errMessage, m.status = "", ""
	successCmd := m.activity.succeed(msg.description)
	m.applyHistoryAvailability(msg.history)
	if msg.text != nil {
		return m, tea.Batch(successCmd, m.scheduleAutosave(m.autosaveSession))
	}
	return m, successCmd
}

func (m *Model) handleMouse(msg mouseEvent) (tea.Model, tea.Cmd) {
	if m.stage == stageNote && m.helpState.open {
		if m.helpState.handleWheel(msg) {
			_, defs := m.noteBindings()
			m.helpState.clampScroll(len(defs), m.height)
		}
		return m, nil
	}
	if m.stage == stageRecovery && msg.Action == mousePress && msg.Button == mouseLeft && msg.Y == 6 {
		_, areas := renderButtons([]string{"Recover draft", "Discard draft", "Quit"}, []string{"recover", "discard", "quit"}, m.recoveryFocus, m.theme)
		if action, ok := hitAt(areas, msg.X, 0); ok {
			switch action {
			case "recover":
				m.recoveryFocus = 0
			case "discard":
				m.recoveryFocus = 1
			default:
				m.recoveryFocus = 2
			}
			return m, m.updateRecoveryKey("enter")
		}
		return m, nil
	}
	if m.stage == stageNote && m.pdfPrompt != promptNone && msg.Action == mousePress && msg.Button == mouseLeft {
		if m.pdfPrompt == promptPDFOverwrite {
			if action, ok := buttonHitAt(msg.X, msg.Y, 4, []string{"Cancel", "Overwrite"}, []string{"cancel", "confirm"}, m.pdfConfirm.focus, m.theme); ok {
				if action == "confirm" {
					path := m.pdfOverwritePath
					m.pdfOverwritePath = ""
					m.closeNotePDFPrompt()
					return m, m.exportNotePDF(path, true)
				}
				m.pdfOverwritePath = ""
				m.closeNotePDFPrompt()
				m.status = "PDF export cancelled"
			}
			return m, nil
		}
		if action, ok := buttonHitAt(msg.X, msg.Y, 4, []string{"Export", "Cancel"}, []string{"export", "cancel"}, m.pdfFocus, m.theme); ok {
			if action == "cancel" {
				m.closeNotePDFPrompt()
				m.status = "PDF export cancelled"
				return m, nil
			}
			path := strings.TrimSpace(m.pdfInput.Value())
			m.closeNotePDFPrompt()
			return m, m.exportNotePDF(path, false)
		}
		return m, nil
	}
	if m.stage == stageNote && !m.pending && m.pdfPrompt == promptNone && !m.find.active && msg.Y == 0 && msg.Action == mousePress && msg.Button == mouseLeft {
		if wantEdit, ok := editPreviewTabHit(msg.X, m.width, "parchment  ·  "+sanitizeTerminalLine(m.path), !m.previewing); ok && wantEdit != !m.previewing {
			if wantEdit {
				return m, m.enterEdit()
			}
			m.enterPreview(m.width, m.height)
			m.searchPreview(m.find.query())
			return m, nil
		}
		return m, nil
	}
	if m.stage == stageNote && !m.pending && !m.previewing && m.pdfPrompt == promptNone {
		mouseMsg := msg
		mouseMsg.Y = msg.Y - 3
		mouseMsg.X = msg.X - 2
		var cmd tea.Cmd
		m.bodyInput, cmd = m.bodyInput.Update(toTeaMouseMessage(mouseMsg))
		return m, cmd
	}
	return m, nil
}

// enterEditor opens the loaded artifact in its editor.
func (m *Model) enterEditor() tea.Cmd {
	switch m.opened.kind {
	case artifact.ImageKind:
		m.image = newImageModel(m.images, m.opened.image, m.theme, m.undoLimit)
		m.opened.image = nil
		m.image.newOperationContext = m.newOperationContext
		m.stage = stageImage
		_, cmd := m.image.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		return cmd
	case artifact.NoteKind:
		ok := false
		if m.opened.text != nil {
			ok = m.startTextEdit(*m.opened.text)
		} else {
			ok = m.startEdit(m.opened.note)
		}
		if !ok {
			m.stage = stageFailed
			return nil
		}
		m.stage = stageNote
		return tea.Batch(m.bodyInput.Focus(), m.scheduleAutosave(m.autosaveSession))
	case artifact.SpreadsheetKind:
		m.sheet = newSpreadsheetModel(m.spreadsheets, m.path, m.theme, m.undoLimit)
		m.sheet.recoveryStore = m.recoveryStore
		m.sheet.pdfStore = m.noteEditor.pdfStore
		m.sheet.lastPDFPath = m.noteEditor.lastPDFPath
		m.sheet.autosaveScheduler = func(session uint64) tea.Cmd {
			return tea.Tick(autosaveInterval, func(time.Time) tea.Msg {
				return spreadsheetAutosaveTickMsg{session: session}
			})
		}
		m.sheet.newOperationContext = m.newOperationContext
		m.sheet.width, m.sheet.height = m.width, m.height
		m.sheet.setBook(m.opened.book)
		m.sheet.status = m.status
		m.stage = stageSpreadsheet
		_, cmd := m.sheet.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		return cmd
	case artifact.PresentationKind:
		m.deck = newPresentationModel(m.presentations, m.path, m.theme, m.undoLimit)
		m.deck.recoveryStore = m.recoveryStore
		m.deck.pdfStore = m.noteEditor.pdfStore
		m.deck.lastPDFPath = m.noteEditor.lastPDFPath
		m.deck.autosaveScheduler = func(session uint64) tea.Cmd {
			return tea.Tick(autosaveInterval, func(time.Time) tea.Msg {
				return presentationAutosaveTickMsg{session: session}
			})
		}
		m.deck.newOperationContext = m.newOperationContext
		m.deck.width, m.deck.height = m.width, m.height
		m.deck.setItem(m.opened.deck)
		m.deck.status = m.status
		m.stage = stagePresentation
		_, cmd := m.deck.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		return cmd
	case artifact.DocumentKind:
		// Documents open in Edit; one the editor cannot preserve opens in
		// Preview with a notice instead of failing.
		if !m.sizeKnown {
			m.width, m.height = 80, 24
			m.documents.resize(m.width, m.height)
		}
		m.stage = stageDocument
		cmd, ok := m.documents.startEdit(m.opened.document)
		if !ok {
			cmd := m.documents.startReading(m.opened.document)
			m.documents.errMessage = ""
			m.documents.status = "Edit unavailable: " + m.documents.editUnavailable
			return cmd
		}
		m.documents.status = m.status
		return cmd
	}
	return nil
}

func (m *Model) updateChooseKindKey(key string) tea.Cmd {
	switch key {
	case "n":
		return m.openFile(artifact.NoteKind)
	case "d":
		if m.documents != nil {
			return m.openFile(artifact.DocumentKind)
		}
	case "s":
		if m.spreadsheets != nil {
			return m.openFile(artifact.SpreadsheetKind)
		}
	case "p":
		if m.presentations != nil {
			return m.openFile(artifact.PresentationKind)
		}
	case "q", "esc", "ctrl+c":
		return tea.Quit
	}
	return nil
}

func (m *Model) updateRecoveryKey(key string) tea.Cmd {
	switch key {
	case "down", "tab", "right":
		m.recoveryFocus = (m.recoveryFocus + 1) % 3
	case "up", "shift+tab", "left":
		m.recoveryFocus = (m.recoveryFocus + 2) % 3
	case "enter", "space", " ":
		switch m.recoveryFocus {
		case 0:
			return m.recoverDraft()
		case 1:
			store, path := m.recoveryStore, m.path
			return func() tea.Msg {
				return recoveryDiscardedMsg{err: store.DeleteRecovery(context.Background(), path)}
			}
		default:
			return tea.Quit
		}
	case "r":
		return m.recoverDraft()
	case "d":
		store, path := m.recoveryStore, m.path
		return func() tea.Msg {
			return recoveryDiscardedMsg{err: store.DeleteRecovery(context.Background(), path)}
		}
	case "q", "esc", "ctrl+c":
		return tea.Quit
	}
	return nil
}

func (m *Model) updatePendingKey(key string) tea.Cmd {
	if key == "ctrl+c" || key == "q" && m.stage != stageNote {
		if m.cancelOperation != nil {
			m.cancelOperation()
		}
		if m.stage == stageNote {
			m.status = "Cancelling…"
			return nil
		}
		return tea.Quit
	}
	m.status = "Please wait for the current operation to finish"
	return nil
}

func (m *Model) updateKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.pending {
		return m.updatePendingKey(key)
	}
	switch m.stage {
	case stageOpening, stageFailed:
		if key == "q" || key == "ctrl+c" || key == "esc" {
			return tea.Quit
		}
	case stageChooseKind:
		return m.updateChooseKindKey(key)
	case stageRecovery:
		return m.updateRecoveryKey(key)
	case stageNote:
		return m.updateNoteKey(msg)
	}
	return nil
}

func (m *Model) updateNoteKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.tooSmall() {
		if key == "q" && !m.dirty() {
			return m.close()
		}
		return nil
	}
	if m.helpState.handleKey(msg, m.previewing && !m.find.active && !m.find.visible && m.pdfPrompt == promptNone) {
		_, defs := m.noteBindings()
		m.helpState.clampScroll(len(defs), m.height)
		return nil
	}
	if m.pdfPrompt != promptNone {
		return m.updateNotePDFPrompt(msg)
	}
	if m.find.active {
		return m.updateFindKey(msg)
	}
	if m.discardWarning {
		switch key {
		case "tab", "right", "down":
			m.discardFocus.move(1)
			m.status = discardStatus(m.discardFocus.focus)
			return nil
		case "shift+tab", "left", "up":
			m.discardFocus.move(-1)
			m.status = discardStatus(m.discardFocus.focus)
			return nil
		case "enter", "space", " ":
			if m.discardFocus.focus == 1 {
				m.discardWarning = false
				return m.close()
			}
			m.discardWarning = false
			return nil
		}
	}
	if !m.previewing && key != "esc" && key != "ctrl+c" && key != "q" {
		m.discardWarning = false
	}
	if m.previewing {
		if m.find.visible {
			if id, ok := matchHelpID(msg, filterHelp(notePreviewBindings(), "nextMatch", "prevMatch")); ok {
				if id == "nextMatch" {
					m.movePreviewMatch(1)
				} else {
					m.movePreviewMatch(-1)
				}
				return nil
			}
			if key == "esc" {
				m.find.close()
				m.searchPreview("")
				return nil
			}
		}
		if id, ok := matchHelpID(msg, filterHelp(notePreviewBindings(), "find", "pdf", "edit", "quit", "save")); ok {
			switch id {
			case "find":
				return m.openFind(m.width)
			case "pdf":
				return m.openNotePDFPrompt()
			case "save":
				m.stopAutosave()
				m.pending = true
				return m.saveNote()
			case "edit":
				return m.enterEdit()
			case "quit":
				if key == "q" {
					return m.requestClose("q")
				}
				return m.requestClose("Ctrl+C")
			}
		}
		m.preview, _ = m.preview.Update(msg)
		return nil
	}
	if id, ok := matchHelpID(msg, noteEditBindings()); ok {
		switch id {
		case "find":
			return m.openFind(m.width)
		case "pdf":
			return m.openNotePDFPrompt()
		case "quit":
			if key == "ctrl+c" && m.bodyInput.Selection.Active {
				var cmd tea.Cmd
				m.bodyInput, cmd = m.bodyInput.Update(msg)
				return cmd
			}
			if key == "esc" {
				return m.requestClose("Esc")
			}
			return m.requestClose("Ctrl+C")
		case "save":
			m.stopAutosave()
			m.pending = true
			return m.saveNote()
		case "preview":
			m.enterPreview(m.width, m.height)
			m.searchPreview(m.find.query())
			return nil
		case "undo":
			if m.bodyInput.CanUndo() {
				m.bodyInput.Undo()
				return nil
			}
			return m.history(true)
		case "redo":
			if m.bodyInput.CanRedo() {
				m.bodyInput.Redo()
				return nil
			}
			return m.history(false)
		}
		return nil
	}
	return m.updateNoteInput(msg)
}

func (m *Model) updateNoteInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.bodyInput, cmd = m.bodyInput.Update(msg)
	if err := m.bodyInput.TakeInputError(); err != nil {
		m.errMessage = err.Error()
	}
	return cmd
}

// requestClose quits, first asking for confirmation when edits are unsaved.
// again names the key whose second press confirms the close.
func (m *Model) requestClose(again string) tea.Cmd {
	if m.dirty() && !m.discardWarning {
		m.discardWarning = true
		m.discardFocus.reset()
		m.status = discardStatus(m.discardFocus.focus)
		return nil
	}
	return m.close()
}

// close discards the autosaved draft and quits. Only an abnormal exit leaves
// a draft to recover.
func (m *Model) close() tea.Cmd {
	m.stopAutosave()
	return closeEditor(m.recoveryStore, m.path)
}

func closeEditor(store recovery.Store, path string) tea.Cmd {
	if store == nil {
		return tea.Quit
	}
	return tea.Sequence(func() tea.Msg {
		_ = store.DeleteRecovery(context.Background(), path)
		return nil
	}, tea.Quit)
}

func (m *Model) history(undo bool) tea.Cmd {
	m.pending = true
	ctx := m.startOperation()
	tick := m.activity.start("Working…", "Ctrl+C cancels")
	service, path, requested := m.service, m.path, m.noteEncoding
	fallback := ""
	if m.textSnapshot != nil {
		fallback = m.textSnapshot.Format.Encoding
	}
	op := func() tea.Msg {
		run, prefix := service.Redo, "Redid "
		if undo {
			run, prefix = service.Undo, "Undid "
		}
		description, err := run(ctx)
		if err != nil {
			return historyChangedMsg{history: queryHistoryAvailability(ctx, service.HistoryAvailability), err: err}
		}
		encodings := []string{requested}
		if fallback != "" && fallback != notetext.Auto && fallback != requested {
			encodings = append(encodings, fallback)
		}
		var snapshot note.TextSnapshot
		for _, encoding := range encodings {
			snapshot, err = service.OpenText(ctx, path, encoding)
			if err == nil {
				break
			}
		}
		msg := historyChangedMsg{
			description: prefix + strings.ToLower(description), note: snapshot.Note, changed: true,
			history: queryHistoryAvailability(ctx, service.HistoryAvailability), err: err,
		}
		if snapshot.Plain {
			msg.text = &snapshot
		}
		return msg
	}
	return tea.Batch(op, tick)
}

// View renders the current model without performing application operations.
func (m Model) View() tea.View {
	view := tea.NewView(m.viewContent())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (m *Model) updateBackgroundTheme(dark bool) tea.Cmd {
	if m.themeConfig.Mode != "" && m.themeConfig.Mode != "auto" || dark == m.autoThemeDark {
		return nil
	}
	m.autoThemeDark = dark
	theme := tuitheme.ResolveBackground(m.themeConfig, dark)
	m.theme, m.noteEditor.theme = theme, theme
	m.bodyInput.SetTheme(theme)
	setTextInputStyles(&m.noteEditor.find.input, theme.Chrome, theme.Muted)
	if m.previewing {
		m.noteEditor.resizePreview(m.width, m.height)
	}
	var cmds []tea.Cmd
	if s := m.documents; s != nil {
		s.theme = theme
		s.body.SetTheme(theme)
		setTextInputStyles(&s.find.input, theme.Chrome, theme.Muted)
		switch {
		case s.pagesMode:
			page, line := s.editPage, s.editPageLine
			s.pagesMode = false
			if cmd := s.togglePages(); cmd != nil {
				cmds = append(cmds, cmd)
			}
			s.editPage, s.editPageLine = max(min(page, len(s.editPages)-1), 0), line
			s.clampPreviewLine()
		case s.reading:
			if s.readerPreambleShown {
				s.showReaderPreamble()
			}
			cmds = append(cmds, s.refreshReader())
		}
		if s.embeddedEditor != nil {
			s.embeddedEditor.theme = theme
			s.embeddedEditor.gridChartDirty = true
			setTextInputStyles(&s.embeddedEditor.find.input, theme.Chrome, theme.Muted)
			_, cmd := s.embeddedEditor.Update(tea.BackgroundColorMsg{})
			cmds = append(cmds, cmd)
		}
	}
	if s := m.sheet; s != nil {
		s.theme = theme
		s.gridChartDirty = true
		setTextInputStyles(&s.find.input, theme.Chrome, theme.Muted)
		_, cmd := s.Update(tea.BackgroundColorMsg{})
		cmds = append(cmds, cmd)
	}
	if d := m.deck; d != nil {
		d.theme = theme
		d.editor.SetTheme(theme)
		setTextInputStyles(&d.find.input, theme.Chrome, theme.Muted)
		d.imageRenderCache = make(map[string]renderedPresentationImage)
		d.chartImages = make(map[string]artifact.Image)
		d.imageRevision++
		d.imageFrame++
		if d.embeddedEditor != nil {
			d.embeddedEditor.theme = theme
			d.embeddedEditor.gridChartDirty = true
			setTextInputStyles(&d.embeddedEditor.find.input, theme.Chrome, theme.Muted)
			_, cmd := d.embeddedEditor.Update(tea.BackgroundColorMsg{})
			cmds = append(cmds, cmd)
		}
	}
	if m.image != nil {
		m.image.theme = theme
	}
	return tea.Batch(cmds...)
}

type terminalModel struct {
	tea.Model
}

func (m terminalModel) Init() tea.Cmd {
	if model, ok := m.Model.(*Model); ok && (model.themeConfig.Mode == "" || model.themeConfig.Mode == "auto") {
		return tea.Batch(m.Model.Init(), tea.RequestBackgroundColor)
	}
	return m.Model.Init()
}

func (m terminalModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	model, cmd := m.Model.Update(message)
	return terminalModel{Model: model}, cmd
}

func (m terminalModel) View() tea.View {
	view := m.Model.View()
	view.Content = protectITermGraphics(view.Content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (m Model) viewContent() string {
	if m.stage == stageImage && m.image != nil {
		return m.image.View().Content
	}
	if m.tooSmall() {
		cleanup := ""
		if m.stage == stageDocument && m.documents != nil {
			cleanup = m.documents.clearDocumentImages()
		}
		return cleanup + "parchment — terminal too small (minimum 40×10)\nResize the terminal, or press q to quit."
	}
	header := m.theme.Chrome.
		Render("parchment  ·  " + sanitizeTerminalLine(m.path))
	switch m.stage {
	case stageOpening:
		return header + "\n\nOpening…\n" + m.statusLine()
	case stageFailed:
		return header + "\n\nThis file cannot be opened in the editor.\n\nq quits\n" + m.statusLine()
	case stageChooseKind:
		options := "n  Note"
		if m.documents != nil {
			options += "\nd  Document"
		}
		if m.spreadsheets != nil {
			options += "\ns  Spreadsheet"
		}
		if m.presentations != nil {
			options += "\np  Presentation"
		}
		return header + "\n\nThis file does not exist yet. What kind of artifact should Parchment create?\n\n" +
			options + "\n\nq quits without creating the file\n" + m.statusLine()
	case stageRecovery:
		draft := m.opened.draft
		buttons, _ := renderButtons([]string{"Recover draft", "Discard draft", "Quit"}, []string{"recover", "discard", "quit"}, m.recoveryFocus, m.theme)
		return header + "\n\nAn autosaved draft of unsaved edits to this file exists.\n\n" +
			"Autosaved: " + draft.UpdatedAt.Local().Format("2006-01-02 15:04") + "\n\n" +
			buttons + "\n(r recover · d discard · q quit)\n" + m.statusLine()
	case stageDocument:
		return m.documents.view(header)
	case stageSpreadsheet:
		return m.sheet.View().Content
	case stagePresentation:
		return m.deck.View().Content
	}
	header = withEditPreviewTabs(header, m.width, !m.previewing, m.theme)
	if m.helpState.open {
		title, defs := m.noteBindings()
		status := m.statusLine()
		return chromeLayout(m.width, m.height, header, m.noteStrip(), m.helpState.view(defs, title, m.width, m.height, m.theme), status, "", m.noteFrameSpec(), m.theme)
	}
	if m.previewing {
		content := m.preview.View()
		if m.pdfPrompt != promptNone {
			content = m.pdfPromptView() + "\n" + content
		}
		status := m.statusLine()
		if m.find.visible {
			status = m.find.view(len(m.previewMatches), m.previewMatch, m.width)
		}
		return chromeLayout(m.width, m.height, header, m.noteStrip(), content, status, "", m.noteFrameSpec(), m.theme)
	}
	content := m.bodyInput.View()
	if m.pdfPrompt != promptNone {
		content = m.pdfPromptView() + "\n" + content
	}
	status := m.statusLine()
	if m.find.active {
		status = m.findStatus(m.width)
	}
	return chromeLayout(m.width, m.height, header, m.noteStrip(), content, status, "", m.noteFrameSpec(), m.theme)
}

func (m Model) tooSmall() bool { return m.width < 40 || m.height < 10 }

func chromeLayout(width, height int, header, shortcuts, content, status, footer string, spec frameSpec, th tuitheme.Theme) string {
	chromeRows := lipgloss.Height(header) + lipgloss.Height(status)
	if footer != "" {
		chromeRows += lipgloss.Height(footer)
	}
	if shortcuts != "" {
		chromeRows += lipgloss.Height(shortcuts)
	}
	paneHeight := max(height-chromeRows-2, 1)
	pane := renderFrame(content, width, paneHeight+2, spec, th)
	var b strings.Builder
	b.WriteString(header)
	if shortcuts != "" {
		b.WriteString("\n" + shortcuts)
	}
	b.WriteString("\n" + pane)
	if footer != "" {
		b.WriteString("\n" + footer)
	}
	b.WriteString("\n" + status)
	return b.String()
}

func (m Model) noteFrameSpec() frameSpec {
	counter := ""
	if m.previewing {
		total := max(m.preview.TotalLineCount(), 1)
		counter = fmt.Sprintf("Line %s/%s", formatCount(m.preview.YOffset()+1), formatCount(total))
	} else if m.stage == stageNote {
		total := max(m.bodyInput.LineCount(), 1)
		counter = fmt.Sprintf("Line %s/%s", formatCount(m.bodyInput.Cursor.Line+1), formatCount(total))
	}
	return focusedFrame(frameTitle(m.path), unsavedState(m.dirty()), counter)
}

func (m Model) statusLine() string {
	if m.discardWarning && m.status != "" {
		return sanitizeTerminalLine(m.status)
	}
	undo, redo := "undo unavailable", "redo unavailable"
	if m.canUndo || m.bodyInput.CanUndo() {
		undo = "undo available"
	}
	if m.canRedo || m.bodyInput.CanRedo() {
		redo = "redo available"
	}
	message := m.activity.View()
	if m.pending && m.status == "Cancelling…" {
		message = m.status
	} else if message == "" {
		message = m.status
		if m.errMessage != "" {
			message = "Error: " + m.errMessage
		}
	}
	if message == "" {
		message = "Ready"
	}
	return sanitizeTerminalLine(message) + "  ·  " + undo + "  ·  " + redo
}

// startEdit loads n into the editor, refusing notes the editor widgets would
// truncate or alter.
func (m *Model) startEdit(n note.Note) bool {
	if isUnpreservableText(n.Body) {
		m.errMessage = "This note exceeds editor limits or contains text the editor cannot preserve; edit it with a text editor"
		m.status = ""
		return false
	}
	m.bodyInput.SetValue(n.Body)
	m.loadNote(n)
	m.resizeEditors()
	m.errMessage = ""
	m.startAutosaveSession()
	return true
}

func (m *Model) startTextEdit(snapshot note.TextSnapshot) bool {
	if err := m.bodyInput.SetDocument(snapshot.Document); err != nil {
		m.errMessage = err.Error()
		return false
	}
	m.markTextSaved(snapshot)
	m.resizeEditors()
	m.errMessage = ""
	m.startAutosaveSession()
	return true
}

func isUnpreservableText(text string) bool {
	if len(text) > 1_000_000 {
		return true
	}
	lines := strings.Split(text, "\n")
	if len(lines) > 10_000 {
		return true
	}
	for _, r := range text {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return true
		}
	}
	return false
}

func (m *Model) saveNote() tea.Cmd {
	body, expected := m.bodyInput.Value(), m.snapshot
	var text *note.TextSnapshot
	doc := m.bodyInput.Document()
	if m.textSnapshot != nil {
		snapshot := m.textSnapshot.Clone()
		text = &snapshot
	}
	store, path, service := m.recoveryStore, m.path, m.service
	ctx := m.startOperation()
	tick := m.activity.start("Saving…", "Ctrl+C cancels")
	op := func() tea.Msg {
		var n note.Note
		var savedText *note.TextSnapshot
		var err error
		if text != nil {
			saved, saveErr := service.SaveTextExpected(ctx, *text, doc)
			n, err = saved.Note, saveErr
			if err == nil {
				savedText = &saved
			}
		} else {
			n, err = service.UpdateExpected(ctx, expected, body)
		}
		var cleanupErr error
		if err == nil && store != nil {
			cleanupErr = store.DeleteRecovery(context.Background(), path)
		}
		return noteSavedMsg{
			note: n, text: savedText, history: queryHistoryAvailability(ctx, service.HistoryAvailability),
			err: err, cleanupErr: cleanupErr,
		}
	}
	return tea.Batch(op, tick)
}

func (m *Model) startOperation() context.Context {
	ctx, cancel := m.newOperationContext()
	m.cancelOperation = cancel
	return ctx
}

func (m *Model) finishOperation() {
	if m.cancelOperation != nil {
		m.cancelOperation()
		m.cancelOperation = nil
	}
}

func (m *Model) resizePreview() {
	m.noteEditor.resizePreview(m.width, m.height)
}

func (m *Model) resizeEditors() {
	m.noteEditor.resizeEditors(m.width, m.height)
}

func (m Model) dirty() bool {
	return m.stage == stageNote && !m.bodyInput.ContentEqualsSaved()
}

func sanitizeTerminalLine(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '\uFFFD'
		}
		return r
	}, value)
}

func sanitizeTerminalText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return '\uFFFD'
		}
		return r
	}, value)
}

// Run starts the full-screen editor for one artifact file.
func Run(ctx context.Context, config Config, opts ...tea.ProgramOption) error {
	model := NewModel(config)
	model.newOperationContext = func() (context.Context, context.CancelFunc) {
		return context.WithCancel(ctx)
	}
	if model.documents != nil {
		model.documents.newOperationContext = model.newOperationContext
	}
	options := append([]tea.ProgramOption{
		tea.WithContext(ctx),
		tea.WithOutput(keyboardTerminalOutput{os.Stdout}),
	}, opts...)
	program := tea.NewProgram(terminalModel{Model: &model}, options...)
	_, err := program.Run()
	return err
}
