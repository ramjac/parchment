package tui

import (
	"context"
	"encoding/json"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/notetext"
	"github.com/ramjac/parchment/internal/recovery"
	"github.com/ramjac/parchment/internal/tui/editor"
)

// toolbarButton is one always-visible toolbar control.
type toolbarButton struct {
	group  string
	label  string
	action string
	hint   string
}

type placedButton struct {
	index, row, x, width int
}

var marginPresets = []struct {
	name string
	mm   int
}{{"Narrow", 13}, {"Normal", 25}, {"Wide", 38}}

func (s *documentsScreen) marginName() string {
	m := s.layout.Margins
	for _, p := range marginPresets {
		if m.Top == p.mm && m.Right == p.mm && m.Bottom == p.mm && m.Left == p.mm {
			return p.name
		}
	}
	return "Custom"
}

// toolbarButtons lists the controls shown above the editor. Labels for page
// settings show the current value.
func (s *documentsScreen) toolbarButtons() []toolbarButton {
	font := s.layout.Font
	if font == "" {
		font = "courier"
	}
	buttons := []toolbarButton{
		{"File", "Save", "save", "Ctrl+S"},
		{"File", "PDF", "pdf", "Ctrl+P"},
		{"File", "Sheet", "spreadsheet", "Ctrl+Shift+E"},
		{"File", "Tracking", "tracking", "F3"},
		{"File", "Changes", "changes", "F4"},
		{"File", "Preview", "preview", "F5"},
		{"File", "Close", "close", "Esc"},
		{"Text", "B", "bold", "Alt+B"},
		{"Text", "I", "italic", "Alt+I"},
		{"Text", "S̶", "strike", ""},
		{"Text", "Code", "code", "Alt+C"},
		{"Text", "H1", "h1", "Alt+1"},
		{"Text", "H2", "h2", "Alt+2"},
		{"Text", "H3", "h3", "Alt+3"},
		{"Text", "• List", "bullets", "Alt+L"},
		{"Text", "1. List", "numbers", "Alt+N"},
		{"Text", "Quote", "quote", "Alt+Q"},
		{"Text", "Link", "link", "Alt+K"},
		{"Text", "Rule", "rule", ""},
		{"Text", "Image", "image", "Alt+M"},
		{"Text", "Font: " + font, "font", ""},
		{"Page", "Break", "break", "Alt+S"},
		{"Page", "Margins: " + s.marginName(), "margins", ""},
		{"Page", "Size: " + s.layout.PageSize, "size", ""},
		{"Page", "Orient: " + s.layout.Orientation, "orientation", ""},
		{"Page", "Header", "header", ""},
		{"Page", "Footer", "footer", ""},
		{"Page", "Page #: " + s.layout.PageNumbers, "numbers-pos", ""},
	}
	return buttons
}

// buttonLayout wraps the toolbar to the available width. It is used for both
// rendering and mouse hit-testing so they cannot disagree.
func (s *documentsScreen) buttonLayout(width int) ([]placedButton, int) {
	buttons := s.toolbarButtons()
	var placed []placedButton
	row, x, group := 0, 0, ""
	for i, b := range buttons {
		w := runewidth.StringWidth(b.label) + 2
		prefix := 0
		if b.group != group {
			if group != "" {
				row++
			}
			group, x, prefix = b.group, 0, runewidth.StringWidth(b.group)+1
			x = prefix
		}
		if x+w > width && x > prefix {
			row++
			x = 0
		}
		placed = append(placed, placedButton{index: i, row: row, x: x, width: w})
		x += w + 1
	}
	return placed, row + 1
}

func (s *documentsScreen) toolbarRows() int {
	_, rows := s.buttonLayout(max(s.width, 20))
	return rows
}

// toolbarTop is the screen row of the toolbar's first line: header, state.
const toolbarTop = 2

func (s *documentsScreen) toolbarView() string {
	placed, rows := s.buttonLayout(max(s.width, 20))
	buttons := s.toolbarButtons()
	normal := s.theme.Selection
	active := normal.Reverse(true).Bold(true)
	lineBuilders := make([]strings.Builder, rows)
	groupSeen := make([]string, rows)
	for _, p := range placed {
		b := buttons[p.index]
		style := normal
		if s.focus == focusToolbar && p.index == s.toolbarIndex {
			style = active
		}
		if p.x > 0 && p.x == runewidth.StringWidth(b.group)+1 && groupSeen[p.row] == "" {
			groupSeen[p.row] = b.group
			lineBuilders[p.row].WriteString(b.group)
			lineBuilders[p.row].WriteByte(' ')
		} else if p.x > 0 && lineBuilders[p.row].Len() > 0 {
			lineBuilders[p.row].WriteByte(' ')
		}
		lineBuilders[p.row].WriteString(style.Render(" " + b.label + " "))
	}
	var result strings.Builder
	for i := range lineBuilders {
		if i > 0 {
			result.WriteByte('\n')
		}
		result.WriteString(lineBuilders[i].String())
	}
	return result.String()
}

// startEdit opens d in the editor. It refuses documents the editor widgets
// would truncate or alter; saving after any edit would otherwise overwrite the
// full stored text.
func (s *documentsScreen) startEdit(d document.Document) (tea.Cmd, bool) {
	if !s.loadDocument(d) {
		s.body.SetValue("")
		s.editLoaded = false
		s.editUnavailable = "document exceeds editor limits or contains text the editor cannot preserve"
		s.errMessage = "This document exceeds editor limits or contains text the editor cannot preserve; open it in Preview"
		s.status = ""
		return nil, false
	}
	s.cancelPages()
	s.cancelReaderRender()
	s.cancelReaderSearch()
	s.reading = false
	s.editLoaded = true
	s.editUnavailable = ""
	s.outlineVisible = true
	s.prompt, s.pagesMode, s.showChanges, s.reviewing = promptNone, false, false, false
	s.toolbarIndex = 0
	s.editorOutlineOffset = 0
	s.editorOutlineSelectionSet = false
	s.editorOutlineSelectionSlug = ""
	s.errMessage, s.status = "", ""
	s.layoutEditor()
	s.startDocumentAutosaveSession()
	return tea.Batch(s.focusBody(), s.scheduleDocumentAutosave(s.autosaveSession)), true
}

// loadDocument makes d the saved state of the editor.
func (s *documentsScreen) setDocumentBody(body string) bool {
	if len(body) > notetext.MaxText {
		return false
	}
	if strings.ContainsRune(body, '\r') {
		return s.body.SetDocument(notetext.Split(body)) == nil
	}
	if notetext.ValidateText(body) != nil {
		return false
	}
	s.body.SetValue(body)
	return true
}

func (s *documentsScreen) loadDocument(d document.Document) bool {
	if !s.setDocumentBody(d.Body) {
		return false
	}
	s.markSaved(d)
	return true
}

// setBodyBaseline records the saved body text as the content baseline the
// editor compares against, mirroring how setDocumentBody loads it.
func (s *documentsScreen) setBodyBaseline(body string) {
	if strings.ContainsRune(body, '\r') {
		s.body.SetSavedBaseline(notetext.Split(body))
		return
	}
	s.body.SetSavedBaseline(notetext.Document{Text: body})
}

func (s *documentsScreen) loadReaderDocument(d document.Document) {
	s.body.SetValue("")
	s.editLoaded = false
	s.previewSource, s.previewSourceSet = d, true
	s.snapshot, s.lastAutosave = d, nil
	s.layout = d.Layout
	if s.layout == (document.Layout{}) {
		s.layout = document.DefaultLayout()
	}
	s.images, s.workbook = d.Images, d.Workbook
	s.savedLayout = s.layout
	s.imagesDirty, s.workbookDirty = false, false
	s.body.MarkContentSaved()
	s.discardWarning = false
}

func (s *documentsScreen) markSaved(d document.Document) {
	s.snapshot, s.lastAutosave = d, nil
	s.layout = d.Layout
	if s.layout == (document.Layout{}) {
		s.layout = document.DefaultLayout()
	}
	s.images = append([]artifact.Image(nil), d.Images...)
	s.workbook = d.Workbook.Clone()
	s.savedLayout = s.layout
	s.imagesDirty, s.workbookDirty = false, false
	s.body.MarkContentSaved()
	s.discardWarning = false
}

// close discards the autosaved draft and quits.
func (s *documentsScreen) close() tea.Cmd {
	s.cancelPages()
	s.cancelReaderRender()
	s.cancelReaderSearch()
	s.stopDocumentAutosave()
	return closeEditor(s.recoveryStore, s.path)
}

// requestClose closes the document, first asking for confirmation when
// edits are unsaved. It works from either tab.
func (s *documentsScreen) requestClose(again string) tea.Cmd {
	if s.dirty() && !s.discardWarning {
		s.discardWarning = true
		s.discardFocus.reset()
		s.status = discardStatus(s.discardFocus.focus, s.width)
		return nil
	}
	s.cancelPages()
	return s.close()
}

// handleDiscardKey answers Tab/Enter while a discard confirmation is shown.
// It reports whether the key was consumed.
func (s *documentsScreen) handleDiscardKey(key string) (tea.Cmd, bool) {
	if !s.discardWarning {
		return nil, false
	}
	switch key {
	case "tab", "right", "down":
		s.discardFocus.move(1)
		s.status = discardStatus(s.discardFocus.focus, s.width)
		return nil, true
	case "shift+tab", "left", "up":
		s.discardFocus.move(-1)
		s.status = discardStatus(s.discardFocus.focus, s.width)
		return nil, true
	case "enter", "space", " ":
		s.discardWarning = false
		if s.discardFocus.focus == 1 {
			s.cancelPages()
			return s.close(), true
		}
		return nil, true
	}
	return nil, false
}

// restoreRecovery opens the editor with an autosaved draft, keeping the saved
// state the draft started from so saving still detects later edits.
func (s *documentsScreen) restoreRecovery(data documentRecoveryData) (tea.Cmd, bool) {
	snapshot, draft, err := data.expand()
	if err != nil {
		s.errMessage = "Decode autosaved document: " + err.Error()
		return nil, false
	}
	snapshot.Path = s.path
	cmd, ok := s.startEdit(snapshot)
	if !ok {
		return nil, false
	}
	if !s.setDocumentBody(draft.Body) {
		s.errMessage = "Autosaved document contains text the editor cannot preserve"
		return nil, false
	}
	s.setBodyBaseline(snapshot.Body)
	s.draftStored = true
	s.layout, s.images, s.workbook = draft.Layout, draft.Images, draft.Workbook.Clone()
	if s.layout == (document.Layout{}) {
		s.layout = document.DefaultLayout()
	}
	s.workbookDirty = !draft.Workbook.Equal(snapshot.Workbook)
	s.imagesDirty = !sameImages(draft.Images, snapshot.Images)
	s.status = "Recovered unsaved document draft"
	return cmd, true
}

func (s *documentsScreen) startDocumentAutosaveSession() {
	s.autosaveSession++
	if s.autosaveCancel != nil {
		s.autosaveCancel()
		s.autosaveCancel = nil
	}
}

func (s *documentsScreen) stopDocumentAutosave() {
	s.autosaveSession++
	if s.autosaveCancel != nil {
		s.autosaveCancel()
		s.autosaveCancel = nil
	}
}

func (s *documentsScreen) scheduleDocumentAutosave(session uint64) tea.Cmd {
	if s.recoveryStore == nil || s.autosaveScheduler == nil {
		return nil
	}
	return s.autosaveScheduler(session)
}

func (s *documentsScreen) saveDocumentRecovery(session uint64) tea.Cmd {
	if s.recoveryStore == nil || !s.editLoaded {
		return nil
	}
	if !s.dirty() {
		if !s.draftStored {
			return s.scheduleDocumentAutosave(session)
		}
		// The edits were reverted after a draft was autosaved; remove it so a
		// crash does not offer changes the user already undid.
		store, path := s.recoveryStore, s.path
		return func() tea.Msg {
			return documentAutosaveFinishedMsg{session: session, err: store.DeleteRecovery(context.Background(), path), cleared: true}
		}
	}
	current := s.currentDraft()
	body, err := s.body.Source()
	if err != nil {
		s.errMessage = "Autosave document: " + err.Error()
		return s.scheduleDocumentAutosave(session)
	}
	if s.embeddedEditor != nil && s.embeddedRef != "" {
		if strings.ContainsRune(body, '\r') {
			model := editor.NewWithUndoLimit(1)
			if err := model.SetDocument(notetext.Split(body)); err != nil {
				s.errMessage = "Autosave document: " + err.Error()
				return s.scheduleDocumentAutosave(session)
			}
			model.SetCursorAtRow(s.body.Cursor, 0)
			insertEmbeddedReference(&model, s.embeddedRef, "")
			body, err = model.Source()
			if err != nil {
				s.errMessage = "Autosave document: " + err.Error()
				return s.scheduleDocumentAutosave(session)
			}
		} else {
			body = current.body
		}
	}
	state := documentAutosaveState{
		snapshot: s.snapshot,
		draft: document.Draft{
			Body: body, Layout: current.layout, Images: s.images, Workbook: current.workbook,
		},
	}
	if s.lastAutosave != nil && s.lastAutosave.equal(state) {
		return s.scheduleDocumentAutosave(session)
	}
	state.draft.Images = cloneDocumentImages(s.images)
	s.draftStored = true
	data := newDocumentRecoveryData(state)
	ctx, cancel := context.WithCancel(context.Background())
	s.autosaveCancel = cancel
	store := s.recoveryStore
	draft := recovery.Draft{
		Path: s.path, Kind: string(artifact.DocumentKind), UpdatedAt: time.Now().UTC(),
	}
	return func() tea.Msg {
		encoded, err := json.Marshal(data)
		if err == nil {
			draft.Data = encoded
			err = store.SaveRecovery(ctx, draft)
		}
		return documentAutosaveFinishedMsg{session: session, err: err, state: state}
	}
}

func cloneDocumentImages(source []artifact.Image) []artifact.Image {
	images := make([]artifact.Image, len(source))
	for i, image := range source {
		images[i] = image
		images[i].Data = append([]byte(nil), image.Data...)
	}
	return images
}

func (s *documentsScreen) focusBody() tea.Cmd {
	s.focus = focusBody
	return s.body.Focus()
}

func (s *documentsScreen) focusToolbar() {
	s.focus = focusToolbar
	s.body.Blur()
}

func (s *documentsScreen) focusOutline() {
	s.focus = focusOutline
	s.body.Blur()
}

func (s *documentsScreen) promptRows() int {
	switch s.prompt {
	case promptPDF, promptPDFOverwrite:
		return 2
	case promptNone:
		return 0
	default:
		return 1
	}
}

// choiceRows bounds the picker to the content budget, leaving one row for
// the editor body.
func (s *documentsScreen) choiceRows() int {
	if s.choice == nil {
		return 0
	}
	budget := s.height - s.toolbarRows() - 5
	return min(len(s.choice.options)+1, max(1, budget-1))
}

func (s *documentsScreen) layoutEditor() {
	if s.width == 0 {
		return
	}
	width := s.width - 4
	if s.outlineVisible && s.wideReader() {
		outlineWidth, _ := s.readerPaneWidths()
		width -= outlineWidth
	}
	s.body.SetWidth(max(width, 1))
	if s.prompt == promptBreak {
		s.promptInput.Prompt = breakPromptLabel(s.body.Width)
	}
	height := s.height - s.toolbarRows() - 5
	height -= s.promptRows()
	if s.choice != nil {
		height -= s.choiceRows()
	}
	s.body.SetHeight(max(height, 1))
}

func (s *documentsScreen) editorDocument() document.Document {
	d := document.Document{
		Body: s.body.Value(), Layout: s.layout, Images: s.images, Workbook: s.workbook.Clone(),
	}
	d.Title = s.snapshot.Title
	return d
}

func (s *documentsScreen) updatePagesKey(msg tea.KeyPressMsg) tea.Cmd {
	if s.find.active {
		return s.updatePreviewFindKey(msg)
	}
	key := msg.String()
	if s.find.visible {
		if id, ok := matchHelpID(msg, filterHelp(documentPagesBindings(), "nextMatch", "prevMatch")); ok {
			if id == "nextMatch" {
				s.movePreviewMatch(1)
			} else {
				s.movePreviewMatch(-1)
			}
			return nil
		}
		if key == "esc" {
			s.find.close()
			s.searchPreview("")
			return nil
		}
	}
	if _, ok := matchHelpID(msg, filterHelp(documentPagesBindings(), "find")); ok {
		s.searchPreview(s.find.query())
		return s.find.open(s.width)
	}
	if id, ok := matchHelpID(msg, documentPagesBindings()); ok {
		switch id {
		case "edit":
			if key == "esc" && s.homeIsPreview() {
				return s.requestClose("Esc")
			}
			return s.enterEdit()
		case "quit":
			return s.requestClose("q")
		case "continuous":
			s.pagesMode = false
		case "nextPage":
			s.editPage, s.editPageLine = min(s.editPage+1, len(s.editPages)-1), 0
		case "prevPage":
			s.editPage, s.editPageLine = max(s.editPage-1, 0), 0
		case "scrollDown":
			s.editPageLine++
		case "scrollUp":
			s.editPageLine--
		case "firstLine":
			s.editPageLine = 0
		case "lastLine":
			s.editPageLine = len(s.previewPage().Lines)
		case "pdf":
			return s.openPDFPrompt()
		}
		s.clampPreviewLine()
		return nil
	}
	return nil
}

func (s *documentsScreen) searchPreview(query string) {
	s.previewMatches = nil
	for page, content := range s.editPages {
		s.previewMatches = append(s.previewMatches, renderedMatches(content.Lines, query, page)...)
	}
	s.previewMatch = -1
	if len(s.previewMatches) > 0 {
		s.previewMatch = 0
		s.gotoPreviewMatch()
	}
}

// previewActiveOrdinal returns the active match's ordinal within the visible
// rows first:last of the current page, or -1 when it is not visible.
func (s *documentsScreen) previewActiveOrdinal(first, last int) int {
	if s.previewMatch < 0 || s.previewMatch >= len(s.previewMatches) {
		return -1
	}
	match := s.previewMatches[s.previewMatch]
	if match.page != s.editPage || match.row < first || match.row >= last {
		return -1
	}
	// Matches are ordered by page then row, so the first visible match is
	// the lower bound for (editPage, first); the ordinal is the distance
	// from there. Binary search keeps redraws independent of earlier pages.
	firstVisible := sort.Search(len(s.previewMatches), func(i int) bool {
		m := s.previewMatches[i]
		return m.page > s.editPage || m.page == s.editPage && m.row >= first
	})
	return s.previewMatch - firstVisible
}

func (s *documentsScreen) gotoPreviewMatch() {
	if s.previewMatch < 0 || s.previewMatch >= len(s.previewMatches) {
		return
	}
	match := s.previewMatches[s.previewMatch]
	s.editPage, s.editPageLine = match.page, max(match.row-1, 0)
	s.clampPreviewLine()
}

func (s *documentsScreen) movePreviewMatch(step int) {
	if len(s.previewMatches) == 0 {
		return
	}
	s.previewMatch = (s.previewMatch + step) % len(s.previewMatches)
	if s.previewMatch < 0 {
		s.previewMatch += len(s.previewMatches)
	}
	s.gotoPreviewMatch()
}

func (s *documentsScreen) updatePreviewFindKey(msg tea.Msg) tea.Cmd {
	action, cmd := s.find.update(msg)
	switch action {
	case findChanged:
		s.searchPreview(s.find.query())
	case findNext:
		s.movePreviewMatch(1)
	case findPrevious:
		s.movePreviewMatch(-1)
	case findClosed:
		s.searchPreview("")
	}
	return cmd
}

func (s *documentsScreen) updateEditorShortcuts(msg tea.KeyPressMsg, key string) (tea.Cmd, bool) {
	if id, ok := matchHelpID(msg, filterHelp(documentEditorBindings(), "save", "sheet", "tracking", "changes", "preview", "pdf", "outline", "toggleOutline", "undo", "redo", "quit", "toolbar")); ok {
		switch id {
		case "save":
			return s.save(), true
		case "sheet":
			return s.openEmbeddedSpreadsheet(), true
		case "tracking":
			return s.toggleTracking(), true
		case "changes":
			return s.loadChanges(), true
		case "preview":
			return s.toggleTab(), true
		case "pdf":
			return s.openPDFPrompt(), true
		case "outline":
			s.focusOutline()
			return nil, true
		case "toggleOutline":
			s.outlineVisible = !s.outlineVisible
			return nil, true
		case "undo":
			if s.body.CanUndo() {
				s.body.Undo()
				return nil, true
			}
			return s.history(true), true
		case "redo":
			if s.body.CanRedo() {
				s.body.Redo()
				return nil, true
			}
			return s.history(false), true
		case "quit":
			if key == "ctrl+c" && s.body.Selection.Active {
				var cmd tea.Cmd
				s.body, cmd = s.body.Update(msg)
				return cmd, true
			}
			if key == "esc" && s.focus == focusToolbar {
				return s.focusBody(), true
			}
			return s.requestClose("Esc"), true
		case "toolbar":
			s.focusToolbar()
			return nil, true
		}
	}
	return nil, false
}

func (s *documentsScreen) openChoice(action, title string, options []pickerOption, current string) {
	p := &picker{title: title, options: options}
	for i, opt := range options {
		if opt.value == current {
			p.selected = i
		}
	}
	s.choice, s.choiceAction, s.choicePending = p, action, ""
	s.body.Blur()
}

func (s *documentsScreen) closeChoice() {
	s.choice, s.choiceAction, s.choicePending = nil, "", ""
}

func (s *documentsScreen) updateChoiceKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	value, selected, handled := s.choice.handleKey(key)
	if !handled {
		return nil
	}
	if key == "esc" {
		s.closeChoice()
		return s.focusBody()
	}
	if !selected {
		return nil
	}
	action := s.choiceAction
	s.closeChoice()
	switch action {
	case "break":
		return s.applyBreak(value)
	case "margins":
		for _, preset := range marginPresets {
			if preset.name == value {
				s.layout.Margins = document.Margins{Top: preset.mm, Right: preset.mm, Bottom: preset.mm, Left: preset.mm}
			}
		}
	case "size":
		s.layout.PageSize = value
	case "orientation":
		s.layout.Orientation = value
	case "font":
		s.layout.Font = value
	case "numbers-pos":
		s.layout.PageNumbers = value
	}
	return s.focusBody()
}

func (s *documentsScreen) updateChoiceMouse(msg mouseEvent) tea.Cmd {
	if msg.Action != mousePress {
		return nil
	}
	top := toolbarTop + s.toolbarRows() + 1
	if s.outlineVisible && s.wideReader() {
		outlineWidth, _ := s.readerPaneWidths()
		if msg.X < outlineWidth+3 {
			return nil
		}
	}
	switch msg.Button {
	case mouseWheelDown:
		s.choice.move(1)
		return nil
	case mouseWheelUp:
		s.choice.move(-1)
		return nil
	case mouseLeft:
		idx := s.choice.windowStart + msg.Y - top - 1
		if idx >= 0 && idx < len(s.choice.options) {
			s.choice.selected = idx
			return s.updateChoiceKey(tea.KeyPressMsg{Code: tea.KeyEnter})
		}
	}
	return nil
}

func (s *documentsScreen) promptButtonOrigin() (x, row int) {
	x, row = 2, toolbarTop+s.toolbarRows()+2
	if s.reading {
		row = 4
		if s.wideReader() {
			outlineWidth, _ := s.readerPaneWidths()
			x = outlineWidth + 3
		}
		return x, row
	}
	if s.outlineVisible && s.wideReader() {
		outlineWidth, _ := s.readerPaneWidths()
		x = outlineWidth + 3
	}
	return x, row
}

func (s *documentsScreen) updatePromptMouse(msg mouseEvent) tea.Cmd {
	if msg.Action != mousePress || msg.Button != mouseLeft || s.pagesMode {
		return nil
	}
	originX, row := s.promptButtonOrigin()
	if s.prompt == promptPDFOverwrite {
		action, ok := buttonHitAt(msg.X, msg.Y, row, originX, []string{"Cancel", "Overwrite"}, []string{"cancel", "confirm"}, s.pdfConfirm.focus, s.theme)
		if !ok {
			return nil
		}
		if action == "confirm" {
			path := s.pdfOverwritePath
			s.pdfOverwritePath = ""
			s.prompt = promptNone
			s.promptInput.Blur()
			return s.exportPDF(path, true)
		}
		s.pdfOverwritePath = ""
		s.prompt = promptNone
		s.promptInput.Blur()
		s.status = "PDF export cancelled"
		return nil
	}
	if s.prompt == promptPDF {
		action, ok := buttonHitAt(msg.X, msg.Y, row, originX, []string{"Export", "Cancel"}, []string{"export", "cancel"}, s.pdfFocus, s.theme)
		if !ok {
			return nil
		}
		if action == "cancel" {
			s.prompt = promptNone
			s.promptInput.Blur()
			s.status = "PDF export cancelled"
			return nil
		}
		value := strings.TrimSpace(s.promptInput.Value())
		s.prompt = promptNone
		s.promptInput.Blur()
		return s.finishPrompt(promptPDF, value)
	}
	return nil
}

func (s *documentsScreen) openBreakChoice() {
	s.openChoice("break", "Insert break", []pickerOption{
		{label: "Page break", value: "p", accelerator: "p"},
		{label: "Next column", value: "cb", accelerator: "cb"},
		{label: "Continuous break, 1 column", value: "1c", accelerator: "1c"},
		{label: "Continuous break, 2 columns", value: "2c", accelerator: "2c"},
		{label: "Continuous break, 3 columns", value: "3c", accelerator: "3c"},
		{label: "Continuous break, 4 columns", value: "4c", accelerator: "4c"},
	}, "p")
}

func (s *documentsScreen) openPageChoice(action string) {
	switch action {
	case "margins":
		var options []pickerOption
		accelerators := map[string]string{"Narrow": "n", "Normal": "o", "Wide": "w"}
		for _, preset := range marginPresets {
			acc, ok := accelerators[preset.name]
			if !ok {
				acc = strings.ToLower(preset.name[:1])
			}
			options = append(options, pickerOption{label: preset.name, value: preset.name, accelerator: acc})
		}
		s.openChoice(action, "Margins", options, s.marginName())
	case "size":
		s.openChoice(action, "Page size", []pickerOption{
			{label: "Letter", value: document.PageLetter, accelerator: "l"},
			{label: "A4", value: document.PageA4, accelerator: "a"},
			{label: "Legal", value: document.PageLegal, accelerator: "g"},
		}, s.layout.PageSize)
	case "orientation":
		s.openChoice(action, "Orientation", []pickerOption{
			{label: "Portrait", value: document.Portrait, accelerator: "p"},
			{label: "Landscape", value: document.Landscape, accelerator: "l"},
		}, s.layout.Orientation)
	case "font":
		s.openChoice(action, "Font", []pickerOption{
			{label: "Courier", value: "courier", accelerator: "c"},
			{label: "Helvetica", value: "helvetica", accelerator: "h"},
			{label: "Times", value: "times", accelerator: "t"},
		}, s.layout.Font)
	case "numbers-pos":
		s.openChoice(action, "Page number position", []pickerOption{
			{label: "None", value: document.NumbersNone, accelerator: "n"},
			{label: "Left", value: document.NumbersLeft, accelerator: "l"},
			{label: "Center", value: document.NumbersCenter, accelerator: "c"},
			{label: "Right", value: document.NumbersRight, accelerator: "r"},
		}, s.layout.PageNumbers)
	}
}

func (s *documentsScreen) updateEditorKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if cmd, handled := s.handleDiscardKey(key); handled {
		return cmd
	}
	if s.choice != nil {
		return s.updateChoiceKey(msg)
	}
	if s.prompt != promptNone {
		return s.updatePrompt(msg)
	}
	if s.find.active {
		return s.updateFindKey(msg)
	}
	if key == "ctrl+f" {
		s.body.Blur()
		s.body.SetSearch(s.find.query())
		return s.find.open(s.width)
	}
	if key != "esc" && key != "ctrl+c" {
		s.discardWarning = false
	}
	if cmd, handled := s.updateEditorShortcuts(msg, key); handled {
		return cmd
	}
	if s.focus == focusOutline {
		if id, ok := matchHelpID(msg, filterHelp(documentEditorBindings(), "outlineUp", "outlineDown", "outlineJump")); ok {
			switch id {
			case "outlineUp":
				s.changeEditorOutlineSelection(-1)
			case "outlineDown":
				s.changeEditorOutlineSelection(1)
			case "outlineJump":
				s.jumpToEditorOutlineSelection()
			}
			return nil
		}
		if key == "tab" {
			return s.focusBody()
		}
		return nil
	}
	if id, ok := matchHelpID(msg, filterHelp(documentEditorBindings(), "bold", "italic", "code", "h1", "h2", "h3", "bullets", "numbers", "quote", "link", "image", "pagebreak", "break")); ok {
		return s.act(id)
	}
	if s.focus == focusToolbar {
		return s.updateToolbarKey(key)
	}
	var cmd tea.Cmd
	s.body, cmd = s.body.Update(msg)
	if err := s.body.TakeInputError(); err != nil {
		s.errMessage = err.Error()
	}
	return cmd
}

func (s *documentsScreen) updateFindKey(msg tea.Msg) tea.Cmd {
	action, cmd := s.find.update(msg)
	switch action {
	case findChanged:
		s.body.SetSearch(s.find.query())
	case findNext:
		s.body.MoveToMatch(1)
	case findPrevious:
		s.body.MoveToMatch(-1)
	case findClosed:
		s.body.ClearSearch()
		return tea.Batch(cmd, s.focusBody())
	}
	return cmd
}

func (s *documentsScreen) updateToolbarKey(key string) tea.Cmd {
	count := len(s.toolbarButtons())
	if id, ok := matchHelpKey(key, filterHelp(documentEditorBindings(), "toolbarPrev", "toolbarNext", "toolbarHome", "toolbarEnd", "toolbarActivate")); ok {
		switch id {
		case "toolbarPrev":
			s.toolbarIndex = (s.toolbarIndex + count - 1) % count
		case "toolbarNext":
			s.toolbarIndex = (s.toolbarIndex + 1) % count
		case "toolbarHome":
			s.toolbarIndex = 0
		case "toolbarEnd":
			s.toolbarIndex = count - 1
		case "toolbarActivate":
			return s.act(s.toolbarButtons()[s.toolbarIndex].action)
		}
	}
	return nil
}

func (s *documentsScreen) updateMouse(msg mouseEvent) tea.Cmd {
	if s.pending || s.showChanges || s.prompt != promptNone || s.pagesMode {
		return nil
	}
	if handled, cmd := s.clickTab(msg); handled {
		return cmd
	}
	placed, _ := s.buttonLayout(max(s.width, 20))
	buttons := s.toolbarButtons()
	if msg.Action == mousePress && msg.Button == mouseLeft {
		for _, p := range placed {
			if msg.Y == toolbarTop+p.row && msg.X >= p.x && msg.X < p.x+p.width {
				s.toolbarIndex = p.index
				return s.act(buttons[p.index].action)
			}
		}
	}
	editorY := msg.Y - (toolbarTop + s.toolbarRows() + 1)
	editorLeft := 2
	if s.outlineVisible && s.wideReader() {
		outlineWidth, _ := s.readerPaneWidths()
		editorLeft += outlineWidth
		if msg.X >= 2 && msg.X < editorLeft && editorY >= 0 && editorY < s.body.Height {
			if msg.Action == mousePress && msg.Button == mouseLeft {
				s.clickEditorOutline(msg.X, editorY)
				return nil
			}
			if msg.Action == mousePress {
				switch msg.Button {
				case mouseWheelDown:
					s.scrollEditorOutline(3)
				case mouseWheelUp:
					s.scrollEditorOutline(-3)
				}
				return nil
			}
		}
	}
	editorX := msg.X - editorLeft
	inside := editorX >= 0 && editorX < s.body.Width && editorY >= 0 && editorY < s.body.Height
	if msg.Action == mousePress && (!inside || msg.Button != mouseLeft) &&
		msg.Button != mouseWheelUp && msg.Button != mouseWheelDown {
		return nil
	}
	if !inside && msg.Action == mousePress {
		return nil
	}
	mouseMsg := msg
	mouseMsg.X = min(max(editorX, 0), s.body.Width-1)
	mouseMsg.Y = min(max(editorY, 0), s.body.Height-1)
	var focusCmd tea.Cmd
	if inside && msg.Action == mousePress && msg.Button == mouseLeft {
		focusCmd = s.focusBody()
	}
	var cmd tea.Cmd
	s.body, cmd = s.body.Update(toTeaMouseMessage(mouseMsg))
	return tea.Batch(cmd, focusCmd)
}

func (s *documentsScreen) save() tea.Cmd {
	if s.pending {
		return nil
	}
	s.stopDocumentAutosave()
	body, err := s.body.Source()
	if err != nil {
		s.errMessage = "Save document: " + err.Error()
		return s.resumeAutosave()
	}
	draft := document.Draft{Body: body, Layout: s.layout, Images: s.images, Workbook: s.workbook.Clone()}
	s.pending = true
	s.errMessage = ""
	ctx := s.startOperation()
	tick := s.activity.start("Saving…", "Ctrl+C cancels")
	service, snapshot, store, path := s.service, s.snapshot, s.recoveryStore, s.path
	op := func() tea.Msg {
		d, err := service.Save(ctx, snapshot, draft)
		var cleanupErr error
		if err == nil && store != nil {
			cleanupErr = store.DeleteRecovery(context.Background(), path)
		}
		return documentSavedMsg{
			document: d, history: queryHistoryAvailability(ctx, service.HistoryAvailability),
			err: err, cleanupErr: cleanupErr,
		}
	}
	return tea.Batch(op, tick)
}

func (s *documentsScreen) toggleTracking() tea.Cmd {
	if s.pending {
		return nil
	}
	if s.dirty() {
		s.status = "Save or discard edits before changing tracking"
		return nil
	}
	service, snapshot := s.service, s.snapshot
	enabled := !snapshot.Tracking
	return s.reload(false, func(ctx context.Context) (string, error) {
		_, err := service.SetTrackingExpected(ctx, snapshot, enabled)
		if enabled {
			return "Change tracking on", err
		}
		return "Change tracking off", err
	})
}

func (s *documentsScreen) clickPreviewLink(x, y int) {
	if s.editPage >= len(s.editPages) {
		return
	}
	pageRow := (y - 2) + s.editPageLine
	pageCol := x
	for _, box := range s.editLinks {
		if box.page == s.editPage && box.row == pageRow && pageCol >= box.startCol && pageCol < box.endCol {
			s.navigateToTargetPreview(box.target)
			return
		}
	}
}

func (s *documentsScreen) navigateToTargetPreview(target string) {
	clean := strings.TrimPrefix(target, "#")
	if clean == "" {
		return
	}
	targetPage := -1
	targetTitle := ""
	for _, sec := range s.outline {
		if strings.EqualFold(sec.Slug, clean) {
			targetPage = sec.Page - 1
			targetTitle = sec.Title
			break
		}
	}
	if targetPage < 0 || targetPage >= len(s.editPages) {
		return
	}
	s.editPage = targetPage
	s.editPageLine = 0
	if targetTitle != "" {
		for r, line := range s.editPages[targetPage].Lines {
			if strings.Contains(ansi.Strip(line), targetTitle) {
				s.editPageLine = max(0, r-1)
				break
			}
		}
	}
	s.clampPreviewLine()
}

func (s *documentsScreen) previewPage() document.Page {
	if s.editPage < 0 || s.editPage >= len(s.editPages) {
		return document.Page{}
	}
	return s.editPages[s.editPage]
}

// previewRows is the number of page lines that fit below the application
// header, preview title, and status line.
func (s *documentsScreen) previewRows() int {
	return max(s.height-3, 1)
}

func (s *documentsScreen) clampPreviewLine() {
	last := max(len(s.previewPage().Lines)-s.previewRows(), 0)
	s.editPageLine = min(max(s.editPageLine, 0), last)
}

// act runs one toolbar action. Layout changes modify editor state only; they
// are persisted with the document when it is saved.
func (s *documentsScreen) act(action string) tea.Cmd {
	s.errMessage, s.status = "", ""
	if cmd, handled := s.actDocument(action); handled {
		return cmd
	}
	switch action {
	case "margins", "size", "orientation", "font", "numbers-pos":
		s.openPageChoice(action)
		return nil
	case "header":
		return s.openPrompt(promptHeader, "Header (left|center|right; {title} {page} {pages}): ", s.layout.Header)
	case "footer":
		return s.openPrompt(promptFooter, "Footer (left|center|right; {title} {page} {pages}): ", s.layout.Footer)
	case "link":
		return s.openPrompt(promptLink, "Link URL: ", "https://")
	case "break":
		s.openBreakChoice()
		return nil
	case "pagebreak":
		s.insertBlock(document.PageBreakMarkup)
	case "columnbreak":
		start, end, selected := s.body.SelectedSpan()
		if !selected {
			start, end = s.body.Cursor, s.body.Cursor
		}
		before := make([]string, 0, start.Line+1)
		for _, line := range s.body.Lines[:start.Line] {
			before = append(before, string(line))
		}
		before = append(before, string(s.body.Lines[start.Line][:start.Col]))
		after := []string{string(s.body.Lines[end.Line][end.Col:])}
		for _, line := range s.body.Lines[end.Line+1:] {
			after = append(after, string(line))
		}
		if err := document.ValidateColumnBreakInsertion(strings.Join(before, "\n"), strings.Join(after, "\n")); err != nil {
			s.errMessage = err.Error()
			return s.focusBody()
		}
		s.insertText("\n\n" + document.ColumnBreakMarkup + "\n\n")
	case "rule":
		s.insertBlock("---")
	default:
		if s.actFormat(action) {
			break
		}
	}
	if textAction(action) {
		return s.focusBody()
	}
	return nil
}

func (s *documentsScreen) actFormat(action string) bool {
	switch action {
	case "bold":
		s.wrap("**", "**")
	case "italic":
		s.wrap("*", "*")
	case "strike":
		s.wrap("~~", "~~")
	case "code":
		s.wrap("`", "`")
	case "h1":
		s.linePrefix("# ")
	case "h2":
		s.linePrefix("## ")
	case "h3":
		s.linePrefix("### ")
	case "bullets":
		s.linePrefix("- ")
	case "numbers":
		s.linePrefix("1. ")
	case "quote":
		s.linePrefix("> ")
	default:
		return false
	}
	return true
}

func (s *documentsScreen) actDocument(action string) (tea.Cmd, bool) {
	switch action {
	case "save":
		return s.save(), true
	case "spreadsheet":
		return s.openEmbeddedSpreadsheet(), true
	case "tracking":
		return s.toggleTracking(), true
	case "changes":
		return s.loadChanges(), true
	case "image":
		return s.openPrompt(promptImage, "Image file path (PNG, JPEG, GIF): ", ""), true
	case "pdf":
		return s.openPDFPrompt(), true
	case "preview":
		return s.toggleTab(), true
	case "close":
		return s.requestClose("Close"), true
	}
	return nil, false
}

func (s *documentsScreen) openEmbeddedSpreadsheet() tea.Cmd {
	if s.snapshot.Tracking && len(s.snapshot.TrackedChanges) > 0 {
		s.status = "Review pending document changes before editing embedded spreadsheets"
		return nil
	}
	selection, err := selectEmbeddedSheet(s.workbook, sourceLineAt(s.body))
	if err != nil {
		s.status, s.errMessage = "", err.Error()
		return nil
	}
	s.embeddedEditor = newEmbeddedSpreadsheetModel(selection.workbook, selection.activeSheet, s.theme, 100)
	s.embeddedEditor.width, s.embeddedEditor.height = s.width, s.height
	s.embeddedRef = selection.insertReference
	s.body.Blur()
	_, cmd := s.embeddedEditor.Update(tea.WindowSizeMsg{Width: s.width, Height: s.height})
	return cmd
}

func (s *documentsScreen) openPDFPrompt() tea.Cmd {
	return s.openPrompt(promptPDF, "PDF output path: ", pdfDefaultPath(s.path, s.lastPDFPath))
}

func textAction(action string) bool {
	switch action {
	case "bold", "italic", "strike", "code", "h1", "h2", "h3", "bullets", "numbers", "quote", "rule", "pagebreak", "columnbreak":
		return true
	}
	return false
}

func breakPromptLabel(width int) string {
	switch {
	case width >= 84:
		return "Break: p=page break, cb=next column, 1c-4c=continuous break with 1-4 columns: "
	case width >= 64:
		return "p=page cb=next col 1c-4c=continuous (1-4 columns): "
	default:
		return "p=page cb=col 1c-4c=cont cols"
	}
}

func (s *documentsScreen) openPrompt(kind promptKind, label, value string) tea.Cmd {
	s.prompt = kind
	s.pdfFocus = -1
	if kind == promptPDFOverwrite {
		s.pdfConfirm.reset()
	}
	s.promptInput.CharLimit = document.MaxRunningTextLength * 2
	if kind == promptPDF {
		s.promptInput.CharLimit = 64 << 10
	}
	s.promptInput.Prompt = label
	s.promptInput.SetValue(value)
	s.promptInput.CursorEnd()
	return s.promptInput.Focus()
}

func (s *documentsScreen) promptView() string {
	if s.prompt == promptPDFOverwrite {
		line, _ := renderOverwriteButtons(s.pdfConfirm.focus, s.theme)
		return "PDF exists. Overwrite?\n" + line
	}
	if s.prompt == promptPDF {
		line, _ := renderPDFButtons(s.pdfFocus, s.theme)
		return s.promptInput.View() + "\n" + line
	}
	return s.promptInput.View()
}

func (s *documentsScreen) updatePrompt(msg tea.KeyPressMsg) tea.Cmd {
	if s.prompt == promptPDFOverwrite {
		if action, handled := s.pdfConfirm.handleKey(msg.String()); handled {
			if action == 1 {
				path := s.pdfOverwritePath
				s.pdfOverwritePath = ""
				s.prompt = promptNone
				s.promptInput.Blur()
				return s.exportPDF(path, true)
			}
			s.pdfOverwritePath = ""
			s.prompt = promptNone
			s.promptInput.Blur()
			s.status = "PDF export cancelled"
		}
		return nil
	}
	if s.prompt == promptPDF {
		switch msg.String() {
		case "tab":
			if s.pdfFocus < 1 {
				s.pdfFocus++
			} else {
				s.pdfFocus = -1
			}
			return nil
		case "shift+tab":
			if s.pdfFocus >= 0 {
				s.pdfFocus--
			} else {
				s.pdfFocus = 1
			}
			return nil
		case "left":
			if s.pdfFocus >= 0 {
				if s.pdfFocus == 1 {
					s.pdfFocus = 0
				}
				return nil
			}
		case "right":
			if s.pdfFocus >= 0 {
				if s.pdfFocus == 0 {
					s.pdfFocus = 1
				}
				return nil
			}
		case "enter":
			if s.pdfFocus == 1 {
				s.prompt = promptNone
				s.promptInput.Blur()
				s.status = "PDF export cancelled"
				return nil
			}
		}
		if s.pdfFocus >= 0 && msg.String() != "enter" && msg.String() != "esc" {
			return nil
		}
	}
	switch msg.String() {
	case "esc":
		s.prompt = promptNone
		s.promptInput.Blur()
		return nil
	case "enter":
		kind, value := s.prompt, strings.TrimSpace(s.promptInput.Value())
		s.prompt = promptNone
		s.promptInput.Blur()
		return s.finishPrompt(kind, value)
	}
	var cmd tea.Cmd
	s.promptInput, cmd = s.promptInput.Update(msg)
	return cmd
}

func (s *documentsScreen) finishPrompt(kind promptKind, value string) tea.Cmd {
	switch kind {
	case promptHeader, promptFooter:
		if hasControl(value) {
			s.errMessage = "Text contains control characters"
			return nil
		}
		old := s.layout
		if kind == promptHeader {
			s.layout.Header = value
		} else {
			s.layout.Footer = value
		}
		if err := s.layout.Validate(); err != nil {
			s.layout, s.errMessage = old, err.Error()
		}
	case promptLink:
		if value == "" {
			return nil
		}
		if sel := s.body.SelectedText(); sel != "" {
			s.body.InsertString("[" + sel + "](" + value + ")")
		} else {
			s.insertText("[](" + value + ")")
			s.moveLeft(len([]rune(value)) + 3)
		}
		return s.focusBody()
	case promptImage:
		if value == "" {
			return nil
		}
		s.pending = true
		tick := s.activity.start("Loading image…", "Ctrl+C cancels")
		return tea.Batch(readImageCommand(s.startOperation(), value), tick)
	case promptPDF:
		return s.exportPDF(value, false)
	case promptBreak:
		return s.applyBreak(value)
	}
	return nil
}

// applyBreak inserts the break named by a code such as p, cb, or 2c. The
// picker shows these as visible choices; the codes remain as accelerators.
func (s *documentsScreen) applyBreak(value string) tea.Cmd {
	value = strings.ToLower(value)
	switch value {
	case "p":
		return s.act("pagebreak")
	case "cb":
		return s.act("columnbreak")
	}
	trimmed := strings.TrimSuffix(value, "c")
	continuous := trimmed != value
	columns, err := strconv.Atoi(trimmed)
	if err != nil || columns < 1 || columns > document.MaxColumns {
		s.errMessage = "Choose a page break, a column break, or a continuous break with 1-4 columns"
		return nil
	}
	if !continuous {
		s.errMessage = "Continuous breaks use 1c, 2c, 3c, or 4c"
		return nil
	}
	s.insertBlock(document.SectionBreakMarkup(columns, continuous))
	return s.focusBody()
}

func (s *documentsScreen) moveLeft(n int) {
	for range n {
		s.body, _ = s.body.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	}
}

// prepareBody focuses the body widget itself, not just the focus marker, so
// cursor movement and later typing reach the editor.
func (s *documentsScreen) prepareBody() {
	if s.focus != focusBody || !s.body.Focused {
		s.focusBody()
	}
}

func (s *documentsScreen) insertText(text string) {
	s.prepareBody()
	s.body.InsertString(text)
}

// wrap inserts paired markers with the cursor between them, or around selected text.
func (s *documentsScreen) wrap(open, close string) {
	s.prepareBody()
	if sel := s.body.SelectedText(); sel != "" {
		s.body.InsertString(open + sel + close)
	} else {
		s.body.InsertString(open + close)
		s.moveLeft(len([]rune(close)))
	}
}

// linePrefix starts the current line (or selected lines) with a Markdown marker.
func (s *documentsScreen) linePrefix(prefix string) {
	s.prepareBody()
	if sel := s.body.SelectedText(); sel != "" {
		lines := strings.Split(sel, "\n")
		for i, l := range lines {
			lines[i] = prefix + l
		}
		s.body.InsertString(strings.Join(lines, "\n"))
	} else {
		s.body.Cursor.Col = 0
		s.body.StickyCol = 0
		s.body.InsertString(prefix)
	}
}

// insertBlock places a block on its own paragraph.
func (s *documentsScreen) insertBlock(text string) {
	s.prepareBody()
	prefix := "\n\n"
	if s.body.Value() == "" || (s.body.Cursor.Col == 0 && s.currentLineEmpty()) {
		prefix = ""
	}
	s.body.InsertString(prefix + text + "\n\n")
}

func (s *documentsScreen) currentLineEmpty() bool {
	return strings.TrimSpace(s.body.LineText(s.body.Cursor.Line)) == ""
}

func (s *documentsScreen) editorView(header string) string {
	header = ansi.Truncate(header, max(s.width, 1), "…")
	var content strings.Builder
	if s.choice != nil {
		content.WriteString(s.choice.view(s.theme, max(s.width-4, 1), s.choiceRows()) + "\n")
	} else if s.prompt != promptNone {
		content.WriteString(s.promptView() + "\n")
	}
	content.WriteString(s.body.View())

	shortcuts := s.documentStrip() + "\n" + s.toolbarView()

	var renderedPane string
	if s.outlineVisible && s.wideReader() {
		outlineWidth, _ := s.readerPaneWidths()
		lines, _ := s.editorOutlineLines()
		if len(lines) > s.body.Height {
			lines = lines[:s.body.Height]
		}
		for i, line := range lines {
			lines[i] = runewidth.Truncate(line, max(outlineWidth-2, 1), "…")
		}
		outlineHeight := s.body.Height + s.promptRows()
		outlinePane := lipgloss.NewStyle().
			Width(outlineWidth-1).
			Height(outlineHeight).
			Border(lipgloss.NormalBorder(), false, true, false, false).
			BorderForeground(s.theme.BorderColor).
			PaddingRight(1).
			Render(strings.Join(lines, "\n"))
		renderedPane = lipgloss.JoinHorizontal(lipgloss.Top, outlinePane, content.String())
	} else {
		renderedPane = content.String()
	}
	status := ansi.Truncate(s.statusLine(), max(s.width, 1), "…")
	if s.find.active {
		status = s.find.view(s.body.MatchCount(), s.body.ActiveMatch(), s.width)
	}
	return chromeLayout(s.width, s.height, header, shortcuts, renderedPane, status, s.theme.BorderColor)
}

func (s *documentsScreen) editorOutline() []document.Section {
	revision := s.body.ContentRevision()
	if s.editorOutlineCached &&
		s.editorOutlineRev == revision &&
		s.editorOutlineLayout == s.layout {
		return s.editorOutlineCache
	}
	if s.editorOutlineCached && s.editorOutlineLayout == s.layout &&
		s.editorOutlineLinesUnchangedOutline() {
		s.editorOutlineRev = revision
		return s.editorOutlineCache
	}
	outline, _ := document.ReaderOutline(document.Document{
		Body: s.body.Value(), Layout: s.layout,
	})
	s.editorOutlineCache = outline
	s.editorOutlineSnapshot = cloneEditorLines(s.body.Lines)
	s.editorOutlineRev = revision
	s.editorOutlineLayout = s.layout
	s.editorOutlineCached = true
	return s.editorOutlineCache
}

func cloneEditorLines(lines [][]rune) [][]rune {
	cloned := make([][]rune, len(lines))
	for i, line := range lines {
		cloned[i] = append([]rune(nil), line...)
	}
	return cloned
}

// editorOutlineLinesUnchangedOutline reports whether the buffer differs from
// the last parsed snapshot by a single non-structural line, so the cached
// outline stays valid without rebuilding the whole document.
func (s *documentsScreen) editorOutlineLinesUnchangedOutline() bool {
	prev, cur := s.editorOutlineSnapshot, s.body.Lines
	if len(prev) == 0 || len(prev) != len(cur) {
		return false
	}
	diff := -1
	for i := range cur {
		if !slices.Equal(prev[i], cur[i]) {
			if diff >= 0 {
				return false
			}
			diff = i
		}
	}
	if diff < 0 {
		return false
	}
	if outlineRelevantLine(prev[diff]) || outlineRelevantLine(cur[diff]) {
		return false
	}
	s.editorOutlineSnapshot = cloneEditorLines(cur)
	return true
}

func outlineRelevantLine(line []rune) bool {
	text := string(line)
	if strings.Contains(text, "parchment-") {
		return true
	}
	trimmed := strings.TrimLeft(text, " \t")
	if trimmed == "" {
		return false
	}
	switch trimmed[0] {
	case '#', '`', '~', '>', '-', '*', '+', '=', '_':
		return true
	}
	return trimmed[0] >= '0' && trimmed[0] <= '9'
}

func (s *documentsScreen) changeEditorOutlineSelection(step int) {
	outline := s.editorOutline()
	if len(outline) == 0 {
		return
	}
	revision := s.body.ContentRevision()
	current := -1
	if s.editorOutlineSelectionSet {
		if s.editorOutlineSelectionRev == revision {
			current = s.editorOutlineSelection
		} else {
			for i, section := range outline {
				if section.Slug == s.editorOutlineSelectionSlug {
					current = i
					s.editorOutlineSelection = i
					s.editorOutlineSelectionRev = revision
					break
				}
			}
			if current < 0 {
				s.editorOutlineSelectionSet = false
			}
		}
	}
	if current < 0 {
		current = s.currentSection()
	}
	if current < 0 {
		current = 0
	}
	next := current + step
	if next >= len(outline) {
		next = len(outline) - 1
	}
	s.gotoEditorSection(max(next, 0))
}

func (s *documentsScreen) gotoEditorSection(index int) {
	outline := s.editorOutline()
	if index < 0 || index >= len(outline) {
		return
	}
	if line, ok := findSourceLineForSection(s.body.Value(), outline, index); ok {
		s.body.SetCursorAtRow(editor.Point{Line: line}, 0)
		s.editorOutlineSelection = index
		s.editorOutlineSelectionRev = s.body.ContentRevision()
		s.editorOutlineSelectionSlug = outline[index].Slug
		s.editorOutlineSelectionSet = true
		room := max(s.body.Height-1, 0)
		if room > 0 {
			start := s.editorOutlineStart(len(outline))
			if index < start {
				start = index
			} else if index >= start+room {
				start = index - room + 1
			}
			s.editorOutlineOffset = min(max(start, 0), max(len(outline)-room, 0))
		}
	}
}

func (s *documentsScreen) jumpToEditorOutlineSelection() {
	s.focusBody()
}

func (s *documentsScreen) clickEditorOutline(x, row int) {
	if !s.wideReader() {
		return
	}
	outlineWidth, _ := s.readerPaneWidths()
	if x < 1 || x > outlineWidth+1 {
		return
	}
	_, targets := s.editorOutlineLines()
	if row >= 0 && row < len(targets) && targets[row] >= 0 {
		s.gotoEditorSection(targets[row])
		s.focusOutline()
	}
}

func (s *documentsScreen) editorOutlineStart(total int) int {
	room := max(s.body.Height-1, 0)
	return min(max(s.editorOutlineOffset, 0), max(total-room, 0))
}

func (s *documentsScreen) scrollEditorOutline(step int) {
	total := len(s.editorOutline())
	room := max(s.body.Height-1, 0)
	s.editorOutlineOffset = min(max(s.editorOutlineStart(total)+step, 0), max(total-room, 0))
}

func (s *documentsScreen) editorOutlineLines() (lines []string, targets []int) {
	outline := s.editorOutline()
	add := func(line string, target int) {
		lines = append(lines, line)
		targets = append(targets, target)
	}
	add("Outline", -1)
	if len(outline) == 0 {
		add("  No headings", -1)
		return lines, targets
	}
	room := max(s.body.Height-len(lines), 0)
	current := -1
	start := s.editorOutlineStart(len(outline))
	for i := start; i < min(start+room, len(outline)); i++ {
		section := outline[i]
		marker := "  "
		if i == current {
			marker = "› "
		}
		indent := strings.Repeat("  ", min(max(section.Level-1, 0), 4))
		add(marker+indent+sanitizeTerminalLine(section.Title), i)
	}
	return lines, targets
}
