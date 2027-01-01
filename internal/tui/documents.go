package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/tui/editor"
	"github.com/ramjac/parchment/internal/tui/termimg"

	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/recovery"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

// documentMessage marks results of document operations, which are routed to
// the document screen.
type documentMessage interface{ isDocumentMessage() }

type documentSavedMsg struct {
	document   document.Document
	history    *historyAvailability
	err        error
	cleanupErr error
}

// documentReloadedMsg reports an operation that changed the file, together
// with the file's current document and tracked changes.
type documentReloadedMsg struct {
	description string
	document    document.Document
	changes     []document.TrackedChange
	history     *historyAvailability
	showChanges bool
	cleanupErr  error
	err         error
}
type documentChangesLoadedMsg struct {
	document document.Document
	err      error
}
type documentPDFExportedMsg struct {
	pdfExportResult
	tracked bool
}
type imageLoadedMsg struct {
	image artifact.Image
	alt   string
	err   error
}
type documentAutosaveTickMsg struct{ session uint64 }
type documentReaderSearchMsg struct {
	session uint64
	query   string
	matches []renderedMatch
	err     error
}
type documentReaderIndexMsg struct {
	session uint64
	ctx     context.Context
	doc     document.Document
	outline []document.Section
	rows    []int
	width   int
	theme   Theme
	err     error
}
type documentReaderPreviewMsg struct {
	session     uint64
	lines       []string
	sections    []readerSectionRow
	next        <-chan tea.Msg
	images      documentImageState
	approximate bool
}
type documentReaderEarlyMsg struct {
	session uint64
	lines   []string
	next    <-chan tea.Msg
}
type documentReaderRenderMsg struct {
	session  uint64
	lines    []string
	sparse   []string
	source   *readerWindowSource
	outline  []document.Section
	rows     []int
	rowIndex []readerSectionRow
	links    []linkHitBox
	images   documentImageState
	err      error
}
type documentReaderWindowMsg struct {
	session uint64
	offset  int
	base    int
	end     int
	lines   []string
	err     error
}
type documentPagesMsg struct {
	session uint64
	pages   []document.Page
	links   []linkHitBox
	images  documentImageState
	err     error
}

// documentDraftDiscardedMsg reports deleting the recovery draft after leaving
// the editor.
type documentDraftDiscardedMsg struct{ err error }
type documentAutosaveFinishedMsg struct {
	session uint64
	err     error
	// cleared reports that the draft was deleted because the editor was clean.
	cleared bool
	state   documentAutosaveState
}

// documentRecoveryData is the autosaved document editor state: the saved
// document the edits started from and the unsaved draft. Embedded images are
// stored once in Images; the snapshot and draft refer to them by index.
type documentRecoveryData struct {
	Snapshot       document.Document          `json:"snapshot"`
	SnapshotBlocks map[string]json.RawMessage `json:"snapshot_blocks,omitempty"`
	Draft          document.Draft             `json:"draft"`
	Images         []artifact.Image           `json:"images,omitempty"`
	SnapshotImages []int                      `json:"snapshot_images,omitempty"`
	DraftImages    []int                      `json:"draft_images,omitempty"`
}

// documentAutosaveState is the editor state written by an autosave, used to
// skip rewriting an unchanged draft.
type documentAutosaveState struct {
	snapshot document.Document
	draft    document.Draft
}

func (a documentAutosaveState) equal(b documentAutosaveState) bool {
	return document.Equal(a.snapshot, b.snapshot) && a.draft.Body == b.draft.Body &&
		a.draft.Layout == b.draft.Layout && sameImages(a.draft.Images, b.draft.Images) &&
		a.draft.Workbook.Equal(b.draft.Workbook)
}

func sameImages(left, right []artifact.Image) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i].Name != right[i].Name || !bytes.Equal(left[i].Data, right[i].Data) {
			return false
		}
	}
	return true
}

func poolDocumentImage(images []artifact.Image, image artifact.Image) ([]artifact.Image, int) {
	for i, pooled := range images {
		if pooled.Name == image.Name && bytes.Equal(pooled.Data, image.Data) {
			return images, i
		}
	}
	images = append(images, image)
	return images, len(images) - 1
}

func poolDocumentImages(images, newImages []artifact.Image) ([]artifact.Image, []int) {
	var refs []int
	var ref int
	for _, image := range newImages {
		images, ref = poolDocumentImage(images, image)
		refs = append(refs, ref)
	}
	return images, refs
}

func newDocumentRecoveryData(state documentAutosaveState) documentRecoveryData {
	data := documentRecoveryData{
		Snapshot: state.snapshot, SnapshotBlocks: cloneRawMessages(state.snapshot.Blocks),
		Draft: state.draft,
	}
	data.Snapshot.Images, data.Draft.Images = nil, nil
	data.Images, data.SnapshotImages = poolDocumentImages(data.Images, state.snapshot.Images)
	data.Images, data.DraftImages = poolDocumentImages(data.Images, state.draft.Images)
	return data
}

func expandDocumentImages(images []artifact.Image, refs []int) ([]artifact.Image, error) {
	var out []artifact.Image
	for _, ref := range refs {
		if ref < 0 || ref >= len(images) {
			return nil, fmt.Errorf("invalid image reference %d", ref)
		}
		out = append(out, images[ref])
	}
	return out, nil
}

// expand returns the snapshot and draft with their images restored.
func (d documentRecoveryData) expand() (document.Document, document.Draft, error) {
	snapshot, draft := d.Snapshot, d.Draft
	var err error
	if snapshot.Images, err = expandDocumentImages(d.Images, d.SnapshotImages); err != nil {
		return document.Document{}, document.Draft{}, err
	}
	if draft.Images, err = expandDocumentImages(d.Images, d.DraftImages); err != nil {
		return document.Document{}, document.Draft{}, err
	}
	snapshot.Blocks = cloneRawMessages(d.SnapshotBlocks)
	return snapshot, draft, nil
}

func (documentSavedMsg) isDocumentMessage()            {}
func (documentReloadedMsg) isDocumentMessage()         {}
func (documentChangesLoadedMsg) isDocumentMessage()    {}
func (documentPDFExportedMsg) isDocumentMessage()      {}
func (imageLoadedMsg) isDocumentMessage()              {}
func (documentAutosaveTickMsg) isDocumentMessage()     {}
func (documentReaderSearchMsg) isDocumentMessage()     {}
func (documentReaderIndexMsg) isDocumentMessage()      {}
func (documentReaderPreviewMsg) isDocumentMessage()    {}
func (documentReaderEarlyMsg) isDocumentMessage()      {}
func (documentReaderRenderMsg) isDocumentMessage()     {}
func (documentReaderWindowMsg) isDocumentMessage()     {}
func (documentPagesMsg) isDocumentMessage()            {}
func (documentAutosaveFinishedMsg) isDocumentMessage() {}
func (documentDraftDiscardedMsg) isDocumentMessage()   {}

type editorFocus int

const (
	focusBody editorFocus = iota
	focusToolbar
	focusOutline
)

type promptKind int

const (
	promptNone promptKind = iota
	promptLink
	promptImage
	promptHeader
	promptFooter
	promptBreak
	promptPDF
	promptPDFOverwrite
)

// documentChangesState holds state for reviewing tracked document changes.
type documentChangesState struct {
	showChanges    bool
	reviewing      bool
	changes        []document.TrackedChange
	reviewSnapshot document.Document
	selectedChange int
	changeReview   viewport.Model
}

// documentEditorState holds state for editing a document.
type documentEditorState struct {
	snapshot document.Document
	body     editor.Model
	layout   document.Layout
	// savedLayout is the layout recorded when the document was last loaded or
	// saved; a differing layout means unsaved changes.
	savedLayout document.Layout
	images      []artifact.Image
	workbook    spreadsheet.Workbook
	// imagesDirty and workbookDirty track changes made by events the body
	// editor does not see (image inserts, embedded workbook commits).
	imagesDirty      bool
	workbookDirty    bool
	focus            editorFocus
	toolbarIndex     int
	prompt           promptKind
	promptInput      textinput.Model
	pagesMode        bool
	pagesPending     bool
	pagesSession     uint64
	pagesCancel      context.CancelFunc
	pagesStale       bool
	editLoaded       bool
	editUnavailable  string
	previewSource    document.Document
	previewSourceSet bool
	editPages        []document.Page
	editLinks        []linkHitBox
	editPage         int
	previewMatches   []renderedMatch
	previewMatch     int
	// editPageLine is the first page line shown by the print preview.
	editPageLine               int
	discardWarning             bool
	editorOutlineOffset        int
	editorOutlineCache         []document.Section
	editorOutlineRev           uint64
	editorOutlineLayout        document.Layout
	editorOutlineCached        bool
	editorOutlineSelection     int
	editorOutlineSelectionRev  uint64
	editorOutlineSelectionSlug string
	editorOutlineSelectionSet  bool
}

// documentReaderState holds state for reading/viewing a document.
type documentReaderState struct {
	// reading reports that the reader, not the editor, is shown.
	reading             bool
	reader              viewport.Model
	readerLines         []string
	readerLinks         []linkHitBox
	readerRows          []int
	readerRowIndex      []readerSectionRow
	readerSection       int
	readerMatches       []renderedMatch
	readerMatch         int
	readerSearchSession uint64
	readerSearchCancel  context.CancelFunc
	readerSearching     bool
	readerSearchSteps   int
	readerSearchError   string
	readerSearchRestore bool
	readerSearchRow     int
	backgroundReader    bool
	readerRenderSession uint64
	readerRenderRunning bool
	readerRenderCancel  context.CancelFunc
	readerRendering     bool
	readerPreambleShown bool
	readerStreamPreview bool
	readerProvisional   bool
	readerApproximate   bool
	readerPreviewBase   int
	readerWindowed      bool
	readerCache         *readerWindowSource
	readerCacheBase     int
	readerCacheEnd      int
	readerCacheTarget   int
	readerCacheSession  uint64
	readerCacheCancel   context.CancelFunc
	readerCachePending  bool
	readerCacheDispatch bool
	readerQueuedInput   []tea.Msg
	readerPreviewInputs int
	readerPreviewStale  bool
	readerReflowQuery   string
	readerReflowMatch   int
	readerReflowSteps   int
	readerReflowPending bool
	readerReflowRow     int
	readerReflowOffset  int
	readerReflowTarget  bool
	readerClicks        mouseClickTracker
	outline             []document.Section
	readerOutlineOffset int
	readerOutlineManual bool
}

// documentsScreen edits one document file and reviews its tracked changes.
// It owns UI state only; document rules live in the document service.
type documentsScreen struct {
	imageState                documentImageState
	readerSource              *readerWindowSource
	readerProgress            func([]string) bool
	readerProgressApproximate bool
	embeddedEditor            *spreadsheetModel
	embeddedRef               string
	service                   *document.Service
	path                      string
	width, height             int
	pending                   bool
	outlineVisible            bool
	canUndo                   bool
	canRedo                   bool
	status                    string
	errMessage                string
	activity                  activity

	theme               Theme
	newOperationContext func() (context.Context, context.CancelFunc)
	cancelOperation     context.CancelFunc
	recoveryStore       recovery.Store
	pdfStore            PDFExportStore
	lastPDFPath         string
	pdfOverwritePath    string
	pdfFocus            int
	pdfConfirm          confirmFocus
	find                findBar
	autosaveSession     uint64
	autosaveCancel      context.CancelFunc
	// draftStored reports that a recovery draft for this file may exist.
	draftStored bool
	// lastAutosave is the state most recently written as a recovery draft.
	lastAutosave      *documentAutosaveState
	autosaveScheduler func(uint64) tea.Cmd
	helpState         helpOverlay
	discardFocus      confirmFocus
	choice            *picker
	choiceAction      string
	choicePending     string

	documentChangesState
	documentEditorState
	documentReaderState
}

type editorDraft struct {
	body, images string
	layout       document.Layout
	workbook     spreadsheet.Workbook
}

func newDocumentEditorState(undoLimit int, theme Theme) documentEditorState {
	body := editor.NewWithUndoLimit(undoLimit)
	body.SetTheme(theme)
	body.Placeholder = "Write Markdown…"
	prompt := textinput.New()
	prompt.CharLimit = document.MaxRunningTextLength * 2
	return documentEditorState{
		body:        body,
		promptInput: prompt,
		layout:      document.DefaultLayout(),
		savedLayout: document.DefaultLayout(),
	}
}

func newDocumentChangesState() documentChangesState {
	return documentChangesState{
		changeReview: viewport.New(),
	}
}

func newDocumentReaderState() documentReaderState {
	return documentReaderState{
		reader:        viewport.New(),
		readerSection: -1,
	}
}

func newDocumentsScreen(service *document.Service, path string, newContext func() (context.Context, context.CancelFunc), theme Theme, undoLimit int) *documentsScreen {
	return &documentsScreen{
		theme:                theme,
		service:              service,
		path:                 path,
		find:                 newFindBar(theme),
		documentEditorState:  newDocumentEditorState(undoLimit, theme),
		documentChangesState: newDocumentChangesState(),
		documentReaderState:  newDocumentReaderState(),
		newOperationContext:  newContext,
		activity:             newActivity(),
	}
}

func (s *documentsScreen) resize(width, height int) tea.Cmd {
	if s.width != width || s.height != height {
		s.imageState.frame++
	}
	s.width, s.height = width, height
	s.resizeChangeReview()
	s.layoutEditor()
	var cmd tea.Cmd
	if s.reading {
		cmd = s.resizeReader()
	}
	if s.embeddedEditor != nil {
		_, _ = s.embeddedEditor.Update(tea.WindowSizeMsg{Width: width, Height: height})
	}
	if window := s.dispatchReaderWindow(); window != nil {
		if cmd == nil {
			return window
		}
		return tea.Batch(cmd, window)
	}
	return cmd
}

// resumeAutosave restarts autosave; it runs from either tab.
func (s *documentsScreen) resumeAutosave() tea.Cmd {
	s.startDocumentAutosaveSession()
	return s.scheduleDocumentAutosave(s.autosaveSession)
}

func (s *documentsScreen) update(message tea.Msg) tea.Cmd {
	previous := s.documentImageFrame()
	cmd := s.updateDocument(message)
	s.invalidateDocumentImages(previous)
	if window := s.dispatchReaderWindow(); window != nil {
		if cmd == nil {
			return window
		}
		return tea.Batch(cmd, window)
	}
	return cmd
}

func (s *documentsScreen) updateDocument(message tea.Msg) tea.Cmd {
	if s.embeddedEditor != nil {
		switch msg := message.(type) {
		case documentAutosaveTickMsg:
			if msg.session == s.autosaveSession {
				return s.saveDocumentRecovery(msg.session)
			}
		case documentAutosaveFinishedMsg:
			return s.autosaveFinished(msg)
		}
		if msg, ok := message.(spreadsheetEmbeddedFinishedMsg); ok {
			if msg.committed {
				s.workbook = msg.workbook.Clone()
				s.workbookDirty = !msg.workbook.Equal(s.snapshot.Workbook)
				if msg.chartReferenceID != "" {
					reference, err := spreadsheet.FormatReference(spreadsheet.Reference{
						Kind: spreadsheet.ChartReferenceKind, ID: msg.chartReferenceID,
					})
					if err != nil {
						s.errMessage = err.Error()
					} else {
						insertEmbeddedReference(&s.body, reference, "")
					}
				} else if s.embeddedRef != "" {
					insertEmbeddedReference(&s.body, s.embeddedRef, "")
				}
				s.status = "Embedded spreadsheet updated; save the document to keep changes"
			} else {
				s.status = "Embedded spreadsheet changes discarded"
			}
			s.embeddedEditor, s.embeddedRef = nil, ""
			return tea.Batch(s.focusBody(), s.scheduleDocumentAutosave(s.autosaveSession))
		}
		child, cmd := s.embeddedEditor.Update(message)
		if updated, ok := child.(*spreadsheetModel); ok {
			s.embeddedEditor = updated
		}
		return cmd
	}
	switch msg := message.(type) {
	case activityTickMsg:
		return s.activity.update(msg)
	case documentDraftDiscardedMsg:
		s.draftDiscarded(msg)
	case documentAutosaveTickMsg:
		if msg.session == s.autosaveSession {
			return s.saveDocumentRecovery(msg.session)
		}
	case documentAutosaveFinishedMsg:
		return s.autosaveFinished(msg)
	case documentReaderSearchMsg:
		s.readerSearchFinished(msg)
		return nil
	case documentReaderIndexMsg:
		return s.readerIndexFinished(msg)
	case documentReaderPreviewMsg:
		return s.readerPreviewFinished(msg)
	case documentReaderEarlyMsg:
		return s.readerEarlyFinished(msg)
	case documentReaderRenderMsg:
		return s.readerRenderFinished(msg)
	case documentReaderWindowMsg:
		s.readerWindowFinished(msg)
		return nil
	case documentPagesMsg:
		return s.pagesFinished(msg)
	case documentSavedMsg:
		return s.documentSaved(msg)
	case documentReloadedMsg:
		return s.documentReloaded(msg)
	case documentChangesLoadedMsg:
		s.documentChangesLoaded(msg)
		return nil
	case documentPDFExportedMsg:
		return s.documentPDFExported(msg)
	case imageLoadedMsg:
		return s.imageLoaded(msg)
	case tea.PasteMsg:
		if s.reading && s.readerRendering {
			if len(s.readerQueuedInput) < maxQueuedReaderInput {
				s.readerQueuedInput = append(s.readerQueuedInput, msg)
			} else {
				s.errMessage = "Reader is still rendering; input queue is full"
			}
			return nil
		}
		if s.find.active {
			break
		}
		if !s.pending && s.prompt != promptNone && s.prompt != promptPDFOverwrite {
			if s.prompt == promptLink && s.promptInput.Value() == "https://" &&
				(strings.HasPrefix(msg.Content, "https://") || strings.HasPrefix(msg.Content, "http://")) {
				s.promptInput.SetValue("")
			}
			var cmd tea.Cmd
			s.promptInput, cmd = s.promptInput.Update(msg)
			return cmd
		}
		if s.prompt != promptNone || s.pending || s.reading || s.pagesMode || s.showChanges {
			return nil
		}
		s.discardWarning = false
		var cmd tea.Cmd
		s.body, cmd = s.body.Update(msg)
		if err := s.body.TakeInputError(); err != nil {
			s.errMessage = err.Error()
		}
		s.layoutEditor()
		return cmd
	case tea.KeyPressMsg:
		cmd := s.updateKey(msg)
		s.layoutEditor()
		return cmd
	case mouseEvent:
		if msg.Y == 1 && !s.pending && s.prompt == promptNone && !s.showChanges && !s.find.active && s.choice == nil && msg.Action == mousePress && msg.Button == mouseLeft {
			defs, prefix := s.documentStripParts()
			if def, ok := stripButtonHit(msg.X, defs, s.width, prefix); ok && len(def.binding.Keys()) > 0 {
				if keyMsg, ok := keyPressFromString(def.binding.Keys()[0]); ok {
					return s.update(keyMsg)
				}
			}
			return nil
		}
		if msg.Action == mousePress && msg.Button == mouseLeft && !s.pending && s.prompt == promptNone && !s.showChanges {
			if msg.Y == 0 {
				if wantEdit, ok := s.tabHit(msg.X, glyphText("parchment  ·  "+sanitizeTerminalLine(s.path))); ok && wantEdit != !s.reading {
					return s.toggleTab()
				}
				return nil
			}
		}
		if msg.Action == mousePress && msg.Button == mouseLeft && !s.pending && (s.prompt == promptPDF || s.prompt == promptPDFOverwrite) {
			row, xOff := toolbarTop+s.toolbarRows()+2, 2
			if s.reading {
				row = 4
				if s.wideReader() {
					outlineWidth, _ := s.readerPaneWidths()
					xOff = outlineWidth + 2
				}
			}
			if msg.Y == row {
				labels := []string{"Export", "Cancel"}
				if s.prompt == promptPDFOverwrite {
					labels = []string{"Cancel", "Overwrite"}
				}
				if idx, ok := buttonRowHit(msg.X-xOff, labels); ok {
					if s.prompt == promptPDFOverwrite {
						s.pdfConfirm.focus = idx
					} else {
						s.pdfFocus = idx
					}
					return s.updatePrompt(tea.KeyPressMsg{Code: tea.KeyEnter})
				}
				return nil
			}
		}
		if s.reading && !s.pending && !s.showChanges {
			return s.updateReaderMouse(msg)
		}
		cmd := s.updateMouse(msg)
		s.layoutEditor()
		return cmd
	}
	if s.find.active && s.prompt == promptNone {
		switch {
		case s.pagesMode:
			return s.updatePreviewFindKey(message)
		case s.reading:
			return s.updateReaderFindKey(message)
		default:
			return s.updateFindKey(message)
		}
	}
	return nil
}

func (s *documentsScreen) autosaveFinished(msg documentAutosaveFinishedMsg) tea.Cmd {
	if msg.session != s.autosaveSession {
		return nil
	}
	if s.autosaveCancel != nil {
		s.autosaveCancel()
		s.autosaveCancel = nil
	}
	switch {
	case msg.err != nil:
	case msg.cleared:
		s.draftStored, s.lastAutosave = false, nil
	default:
		state := msg.state
		s.lastAutosave = &state
	}
	if msg.err != nil && !errors.Is(msg.err, context.Canceled) {
		s.errMessage = "Autosave failed: " + msg.err.Error()
	}
	return s.scheduleDocumentAutosave(msg.session)
}

func (s *documentsScreen) documentSaved(msg documentSavedMsg) tea.Cmd {
	s.finishOperation()
	s.pending = false
	s.applyHistoryAvailability(msg.history)
	if msg.err != nil {
		if errors.Is(msg.err, context.Canceled) {
			s.errMessage, s.status = "", ""
			return tea.Batch(s.activity.info("Save cancelled; unsaved changes remain"), s.resumeAutosave())
		}
		s.errMessage = ""
		s.activity.fail(msg.err.Error())
		return s.resumeAutosave()
	}
	s.body.ResetHistory()
	s.markSaved(msg.document)
	s.errMessage, s.status = "", ""
	savedText := glyphText("Saved “" + msg.document.Title + "”")
	if msg.cleanupErr != nil {
		savedText += " (could not remove recovery draft: " + msg.cleanupErr.Error() + ")"
	}
	successCmd := s.activity.succeed(savedText)
	s.applyHistoryAvailability(msg.history)
	return tea.Batch(successCmd, s.resumeAutosave())
}

func (s *documentsScreen) documentReloaded(msg documentReloadedMsg) tea.Cmd {
	s.finishOperation()
	s.pending = false
	s.applyHistoryAvailability(msg.history)
	if msg.err != nil {
		s.errMessage = ""
		s.activity.fail(msg.err.Error())
		return s.resumeAutosave()
	}
	if !s.dirty() || msg.showChanges {
		if s.reading {
			s.loadReaderDocument(msg.document)
		} else {
			if !s.loadDocument(msg.document) {
				s.errMessage = "This document exceeds editor limits or contains text the editor cannot preserve"
				return s.resumeAutosave()
			}
		}
	} else {
		s.snapshot = msg.document
		s.setBodyBaseline(msg.document.Body)
	}
	var readerCmd tea.Cmd
	if s.reading {
		readerCmd = s.refreshReader()
	}
	s.changes = msg.changes
	s.reviewSnapshot = msg.document
	s.selectedChange = max(min(s.selectedChange, len(s.changes)-1), 0)
	if msg.showChanges {
		s.showChanges, s.reviewing = true, false
	}
	if len(s.changes) == 0 {
		s.reviewing = false
	} else if s.reviewing {
		s.setChangeReviewContent()
	}
	s.errMessage, s.status = "", ""
	reloaded := msg.description
	if msg.cleanupErr != nil {
		reloaded += " (could not remove recovery draft: " + msg.cleanupErr.Error() + ")"
	}
	successCmd := s.activity.succeed(reloaded)
	s.applyHistoryAvailability(msg.history)
	return tea.Batch(successCmd, readerCmd, s.resumeAutosave())
}

func (s *documentsScreen) documentChangesLoaded(msg documentChangesLoadedMsg) {
	s.finishOperation()
	s.pending = false
	if msg.err != nil {
		s.errMessage = ""
		s.activity.fail(msg.err.Error())
		return
	}
	s.activity.finish()
	s.changes = msg.document.TrackedChanges
	s.reviewSnapshot = msg.document
	s.selectedChange = max(min(s.selectedChange, len(s.changes)-1), 0)
	s.showChanges, s.reviewing = true, false
	s.errMessage = ""
}

func (s *documentsScreen) imageLoaded(msg imageLoadedMsg) tea.Cmd {
	s.finishOperation()
	s.pending = false
	if errors.Is(msg.err, context.Canceled) {
		s.errMessage, s.status = "", ""
		return s.activity.info("Image insert cancelled")
	}
	if msg.err != nil {
		s.errMessage = ""
		s.activity.fail(msg.err.Error())
		return nil
	}
	s.errMessage = ""
	updated := document.WithImage(document.Document{Images: s.images}, msg.image).Images
	if !sameImages(updated, s.images) {
		s.images = updated
		s.imagesDirty = true
	}
	s.insertBlock(artifact.ImageMarkdown(msg.alt, msg.image.Name))
	successCmd := s.activity.succeed("Inserted image " + msg.image.Name)
	cmd := s.focusBody()
	s.layoutEditor()
	return tea.Batch(successCmd, cmd)
}

func (s *documentsScreen) exportPDF(path string, overwrite bool) tea.Cmd {
	path = strings.TrimSpace(path)
	if path == "" {
		s.errMessage = "PDF output path is required"
		return nil
	}
	path, err := filepath.Abs(path)
	if err != nil {
		s.errMessage = "PDF output path: " + err.Error()
		return nil
	}
	if s.pdfStore == nil {
		s.errMessage = "PDF export storage is unavailable"
		return nil
	}
	d := s.snapshot
	if s.editLoaded {
		d = s.editorDocument()
	}
	tracked := len(s.snapshot.TrackedChanges) > 0 ||
		(s.snapshot.Tracking && (!s.body.ContentEqualsSaved() || s.workbookDirty))
	ctx := s.startOperation()
	s.pending = true
	s.errMessage = ""
	tick := s.activity.start("Exporting PDF…", "Ctrl+C cancels")
	store, source := s.pdfStore, s.path
	op := func() tea.Msg {
		return documentPDFExportedMsg{pdfExportResult: writePDF(ctx, store, path, source, d, overwrite), tracked: tracked}
	}
	return tea.Batch(op, tick)
}

func (s *documentsScreen) documentPDFExported(msg documentPDFExportedMsg) tea.Cmd {
	s.finishOperation()
	s.pending = false
	switch {
	case errors.Is(msg.err, context.Canceled):
		s.errMessage, s.status = "", ""
		return tea.Batch(s.activity.info("PDF export cancelled"), s.resumeAutosave())
	case errors.Is(msg.err, fs.ErrExist):
		s.errMessage, s.status = "", ""
		s.activity.finish()
		s.pdfOverwritePath = msg.path
		return s.openPrompt(promptPDFOverwrite, "PDF exists. Overwrite? ", "")
	case msg.err != nil:
		s.errMessage, s.status = "", ""
		s.activity.fail("PDF export failed: " + msg.err.Error())
	default:
		s.lastPDFPath = msg.path
		s.errMessage, s.status = "", ""
		exported := "PDF exported to " + msg.path
		if msg.tracked {
			exported += " (pending tracked changes not exported)"
		}
		if msg.warning != nil {
			exported += " (could not remember PDF path: " + msg.warning.Error() + ")"
		}
		return tea.Batch(s.activity.succeed(exported), s.resumeAutosave())
	}
	return s.resumeAutosave()
}

func (s *documentsScreen) updateKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if s.width < 40 || s.height < 10 {
		if key == "q" && !s.pending && !s.dirty() {
			return s.close()
		}
		return nil
	}
	if s.helpState.handleKey(msg, (s.reading || s.showChanges) && s.prompt == promptNone && !s.find.active) {
		return nil
	}
	if s.pending {
		if key == "ctrl+c" {
			s.cancelPending()
			s.status = "Cancelling…"
			return nil
		}
		s.status = "Please wait for the current operation to finish"
		return nil
	}
	if s.showChanges {
		return s.updateChangesKey(msg)
	}
	if s.reading {
		return s.updateReaderKey(msg)
	}
	return s.updateEditorKey(msg)
}

// loadChanges opens the list of pending tracked changes. Saved-file actions
// are unavailable while the draft has unsaved edits.
func (s *documentsScreen) loadChanges() tea.Cmd {
	if s.dirty() {
		s.status = "Save or discard your edits before viewing saved-file changes"
		return nil
	}
	s.pending = true
	ctx := s.startOperation()
	tick := s.activity.start("Loading changes…", "Ctrl+C cancels")
	service, path := s.service, s.path
	op := func() tea.Msg {
		d, err := service.Get(ctx, path)
		return documentChangesLoadedMsg{document: d, err: err}
	}
	return tea.Batch(op, tick)
}

// reload runs an operation that changes the file, then reads the document and
// its tracked changes back.
func (s *documentsScreen) reload(showChanges bool, run func(context.Context) (string, error)) tea.Cmd {
	s.stopDocumentAutosave()
	s.pending = true
	s.errMessage = ""
	ctx := s.startOperation()
	tick := s.activity.start("Working…", "Ctrl+C cancels")
	service, path := s.service, s.path
	op := func() tea.Msg {
		description, err := run(ctx)
		if err != nil {
			return documentReloadedMsg{
				history: queryHistoryAvailability(ctx, service.HistoryAvailability),
				err:     err,
			}
		}
		d, err := service.Get(ctx, path)
		if err != nil {
			return documentReloadedMsg{
				history: queryHistoryAvailability(ctx, service.HistoryAvailability),
				err:     err,
			}
		}
		return documentReloadedMsg{
			description: description, document: d, changes: d.TrackedChanges,
			history:     queryHistoryAvailability(ctx, service.HistoryAvailability),
			showChanges: showChanges, err: err,
		}
	}
	return tea.Batch(op, tick)
}

func (s *documentsScreen) updateChangesKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if s.reviewing {
		if id, ok := matchHelpID(msg, filterHelp(documentChangesBindings(), "accept", "reject")); ok {
			change, ok := s.selectedChangeValue()
			if !ok {
				return nil
			}
			if s.dirty() {
				s.status = "Save or discard your edits before reviewing changes"
				return nil
			}
			return s.resolveTracked(change.ID, id == "accept")
		}
		if _, ok := matchHelpID(msg, filterHelp(documentChangesBindings(), "reviewScroll")); ok {
			s.changeReview, _ = s.changeReview.Update(msg)
			return nil
		}
		if key == "esc" || key == "left" || key == "q" {
			s.reviewing = false
		}
		return nil
	}
	if id, ok := matchHelpID(msg, documentChangesBindings()); ok {
		switch id {
		case "back":
			s.showChanges = false
			if s.reading {
				return nil
			}
			return s.focusBody()
		case "up":
			if s.selectedChange > 0 {
				s.selectedChange--
			}
		case "down":
			if s.selectedChange+1 < len(s.changes) {
				s.selectedChange++
			}
		case "review":
			if _, ok := s.selectedChangeValue(); ok {
				s.reviewing = true
				s.setChangeReviewContent()
			}
		case "acceptAll", "rejectAll":
			if s.dirty() {
				s.status = "Save or discard your edits before reviewing changes"
				return nil
			}
			return s.resolveTracked("", id == "acceptAll")
		}
		return nil
	}
	return nil
}

func (s *documentsScreen) resolveTracked(id string, accept bool) tea.Cmd {
	service, snapshot := s.service, s.reviewSnapshot
	return s.reload(false, func(ctx context.Context) (string, error) {
		_, err := service.ReviewTracked(ctx, snapshot, id, accept)
		if accept {
			return "Tracked change accepted", err
		}
		return "Tracked change rejected", err
	})
}

func (s *documentsScreen) resizeChangeReview() {
	offset := s.changeReview.YOffset()
	s.changeReview.SetWidth(max(s.width-4, 1))
	s.changeReview.SetHeight(max(s.height-8, 1))
	if s.reviewing {
		s.setChangeReviewContent()
		s.changeReview.SetYOffset(offset)
	}
}

func (s *documentsScreen) setChangeReviewContent() {
	change, ok := s.selectedChangeValue()
	if !ok {
		s.changeReview.SetContent("")
		return
	}
	content := fmt.Sprintf("%s  ·  pending  ·  byte %d\n\n%s",
		change.ID, change.Offset, sanitizeTerminalText(document.TrackingSummary(change)))
	if change.Group == "" {
		s.changeReview.SetContent(wrapReviewText(content, max(s.changeReview.Width(), 1)))
		s.changeReview.GotoTop()
		return
	}
	var builder strings.Builder
	builder.Grow(len(content) + 64)
	builder.WriteString(content)
	builder.WriteString("\n\nLinked image move (reviewed together):")
	for _, linked := range s.changes {
		if linked.ID != change.ID && linked.Group == change.Group {
			builder.WriteString("\n\n")
			builder.WriteString(sanitizeTerminalText(document.TrackingSummary(linked)))
		}
	}
	s.changeReview.SetContent(wrapReviewText(builder.String(), max(s.changeReview.Width(), 1)))
	s.changeReview.GotoTop()
}

func wrapReviewText(content string, width int) string {
	var wrapped strings.Builder
	wrapped.Grow(len(content) + len(content)/16)
	remaining := content
	lineIndex := 0
	for {
		var line string
		idx := strings.IndexByte(remaining, '\n')
		if idx >= 0 {
			line = remaining[:idx]
			remaining = remaining[idx+1:]
		} else {
			line = remaining
		}

		if lineIndex > 0 {
			wrapped.WriteByte('\n')
		}
		lineIndex++

		lineWidth := 0
		for i := 0; i < len(line); {
			b := line[i]
			if b >= ' ' && b <= '~' {
				if lineWidth > 0 && lineWidth+1 > width {
					wrapped.WriteByte('\n')
					lineWidth = 0
				}
				wrapped.WriteByte(b)
				lineWidth++
				i++
				continue
			}

			r, size := utf8.DecodeRuneInString(line[i:])
			runeWidth := max(runewidth.RuneWidth(r), 0)
			if lineWidth > 0 && lineWidth+runeWidth > width {
				wrapped.WriteByte('\n')
				lineWidth = 0
			}
			wrapped.WriteRune(r)
			lineWidth += runeWidth
			i += size
		}

		if idx < 0 {
			break
		}
	}
	return wrapped.String()
}

func (s *documentsScreen) selectedChangeValue() (document.TrackedChange, bool) {
	if s.selectedChange < 0 || s.selectedChange >= len(s.changes) {
		return document.TrackedChange{}, false
	}
	return s.changes[s.selectedChange], true
}

func (s *documentsScreen) history(undo bool) tea.Cmd {
	if s.dirty() {
		s.status = "Save or discard your edits before undoing or redoing saved-file history"
		return nil
	}
	service := s.service
	return s.reload(false, func(ctx context.Context) (string, error) {
		run, prefix := service.Redo, "Redid "
		if undo {
			run, prefix = service.Undo, "Undid "
		}
		description, err := run(ctx)
		return prefix + strings.ToLower(description), err
	})
}

func (s *documentsScreen) startOperation() context.Context {
	ctx, cancel := s.newOperationContext()
	s.cancelOperation = cancel
	return ctx
}

func (s *documentsScreen) finishOperation() {
	if s.cancelOperation != nil {
		s.cancelOperation()
		s.cancelOperation = nil
	}
}

func (s *documentsScreen) cancelPending() {
	if s.cancelOperation != nil {
		s.cancelOperation()
	}
}

func (s *documentsScreen) applyHistoryAvailability(availability *historyAvailability) {
	if availability == nil {
		return
	}
	if availability.err != nil {
		if !errors.Is(availability.err, context.Canceled) {
			s.status = "History unavailable: " + availability.err.Error()
		}
		return
	}
	s.canUndo, s.canRedo = availability.canUndo, availability.canRedo
}

func pageText(page document.Page, width int) string {
	lines := make([]string, len(page.Lines))
	for i, line := range page.Lines {
		lines[i] = ansi.Truncate(line, max(width, 1), "")
	}
	return strings.Join(lines, "\n")
}

// view renders the document screen below the shared header.
func (s *documentsScreen) view(header string) string {
	if s.embeddedEditor != nil {
		return s.embeddedEditor.View().Content
	}
	view := s.renderDocumentImages(s.documentView(header), max(s.width, 1))
	if s.imageState.graphicsUsed && termimg.DetectProtocol() != termimg.ProtocolNone {
		view = repaintImageFrame(view, s.imageState.frame)
	}
	return s.clearDocumentImages() + view
}

func (s *documentsScreen) documentView(header string) string {
	if s.helpState.open {
		title, defs := s.documentBindings()
		status := ansi.Truncate(s.statusLine(), max(s.width, 1), ellipsis())
		return chromeLayout(s.width, s.height, s.withTabs(header), s.documentStrip(), s.helpState.view(defs, title, s.width, s.height, s.theme), status, s.documentFrameSpec(), s.theme)
	}
	if s.showChanges {
		return s.viewChanges(header)
	}
	if s.reading && s.pagesMode {
		return s.pagesView(s.withTabs(header))
	}
	if s.reading {
		return s.readerView(s.withTabs(header))
	}
	return s.editorView(s.withTabs(header))
}

func (s *documentsScreen) viewChanges(header string) string {
	var b strings.Builder
	b.WriteString(header + "\n\nTracked changes to this document\n")
	if s.reviewing {
		change, ok := s.selectedChangeValue()
		if ok {
			b.WriteString(s.changeReview.View())
			b.WriteString("\n\n")
			_ = change
			b.WriteString(glyphText("a accept  ·  r reject  ·  ↑/↓ scroll  ·  PgUp/PgDn  ·  Esc/q return"))
		}
	} else {
		if len(s.changes) == 0 {
			b.WriteString("\nNo pending changes.\n")
		}
		visible := max(s.height-8, 1)
		start := visibleWindowStart(len(s.changes), s.selectedChange, visible)
		end := min(start+visible, len(s.changes))
		for i := start; i < end; i++ {
			change := s.changes[i]
			marker := "  "
			if i == s.selectedChange {
				marker = "> "
			}
			fmt.Fprintf(&b, "%spending  %s  byte %d\n", marker, change.ID, change.Offset)
		}
		back := "the editor"
		if s.reading {
			back = "the reader"
		}
		b.WriteString(glyphText("\n↑/↓ select  Enter review  A accept all  R reject all  ·  Esc/q returns to " + back))
	}
	return b.String() + "\n" + s.statusLine()
}

func (s *documentsScreen) documentFrameSpec() frameSpec {
	state := unsavedState(s.dirty())
	if state == "" && s.snapshot.Tracking {
		state = "Tracking changes"
	}
	if s.reading {
		counter := ""
		if len(s.readerLines) > 0 {
			counter = fmt.Sprintf("Line %s/%s", formatCount(s.readerOffset()+1), formatCount(len(s.readerLines)))
		}
		return focusedFrame(frameTitle(s.path), state, counter)
	}
	counter := ""
	if s.editLoaded {
		counter = fmt.Sprintf("Line %s/%s", formatCount(s.body.Cursor.Line+1), formatCount(max(s.body.LineCount(), 1)))
	}
	return focusedFrame(frameTitle(s.path), state, counter)
}

func (s *documentsScreen) statusLine() string {
	undo, redo := "undo unavailable", "redo unavailable"
	if s.canUndo || s.body.CanUndo() {
		undo = "undo available"
	}
	if s.canRedo || s.body.CanRedo() {
		redo = "redo available"
	}
	message := s.activity.View()
	if message == "" {
		message = s.status
		if s.errMessage != "" {
			message = "Error: " + s.errMessage
		}
	}
	if message == "" {
		message = "Ready"
	}
	return glyphText(sanitizeTerminalLine(message) + "  ·  " + undo + "  ·  " + redo)
}

func (s *documentsScreen) dirty() bool {
	if !s.editLoaded {
		return false
	}
	if !s.body.ContentEqualsSaved() {
		return true
	}
	if s.layout != s.savedLayout || s.imagesDirty || s.workbookDirty || s.embeddedRef != "" {
		return true
	}
	return s.embeddedEditor != nil && s.embeddedEditor.dirty()
}

func (s *documentsScreen) currentDraft() editorDraft {
	body := s.body.Value()
	workbook := s.workbook.Clone()
	if s.embeddedEditor != nil {
		workbook = s.embeddedEditor.book.Workbook()
		if s.embeddedRef != "" {
			body = sourceWithEmbeddedReference(body, s.body.Cursor, s.embeddedRef, "")
		}
	}
	return editorDraft{
		body: body, layout: s.layout, images: imageKey(s.images), workbook: workbook,
	}
}

func imageKey(images []artifact.Image) string {
	names := make([]string, len(images))
	for i, img := range images {
		names[i] = img.Name
	}
	return strings.Join(names, ",")
}

// readImageCommand loads an image file off the UI goroutine. A result that
// arrives after the operation is cancelled is discarded.
func readImageCommand(ctx context.Context, path string) tea.Cmd {
	return func() tea.Msg {
		data, err := os.ReadFile(path)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return imageLoadedMsg{err: ctxErr}
		}
		if err != nil {
			return imageLoadedMsg{err: err}
		}
		img, err := artifact.NewImage(data)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return imageLoadedMsg{err: ctxErr}
		}
		alt := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		return imageLoadedMsg{image: img, alt: alt, err: err}
	}
}

func hasControl(value string) bool {
	return strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) && r != '\n' })
}

// visibleWindowStart returns the first index of a list window of the given
// size that keeps selected visible.
func visibleWindowStart(total, selected, visible int) int {
	if total <= visible {
		return 0
	}
	start := selected - visible/2
	if start < 0 {
		return 0
	}
	if end := start + visible; end > total {
		return total - visible
	}
	return start
}
