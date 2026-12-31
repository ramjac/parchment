package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/notetext"
)

// reading is the Preview tab; its absence is the Edit tab. The home tab is
// Edit unless the document cannot be edited, in which case Preview is home.

// previewDocument is the document Preview renders: the current draft when
// the editor holds one, otherwise the saved document.
func (s *documentsScreen) previewDocument() document.Document {
	if s.previewSourceSet {
		return s.previewSource
	}
	return s.snapshot
}

func (s *documentsScreen) homeIsPreview() bool { return s.editUnavailable != "" }

func (s *documentsScreen) tabLabel() string {
	if s.reading {
		return "[Preview] Edit"
	}
	if s.editUnavailable != "" {
		return "[Edit unavailable] Preview"
	}
	return "[Edit] Preview"
}

func (s *documentsScreen) withTabs(header string) string {
	switch {
	case s.reading:
		return appendTabs(header, s.width, "[Preview] Edit", styledTabLabel("[Preview]", "Edit", true, s.theme))
	case s.editUnavailable != "":
		return appendTabs(header, s.width, "[Edit unavailable] Preview", styledTabLabel("[Edit unavailable]", "Preview", true, s.theme))
	default:
		return appendTabs(header, s.width, "[Edit] Preview", styledTabLabel("[Edit]", "Preview", true, s.theme))
	}
}

// restoreContinuousOutline reverts the outline to the continuous reader's
// when leaving Pages, whose layout carries page numbers.
func (s *documentsScreen) restoreContinuousOutline() {
	if s.continuousOutline != nil {
		s.outline = s.continuousOutline
		s.continuousOutline = nil
	}
}

// clickTab hit-tests the header tab labels. It reports whether the click
// landed on the header row, and switches tabs when the inactive label is
// clicked. Pending operations and prompts are handled by callers.
func (s *documentsScreen) clickTab(msg mouseEvent) (bool, tea.Cmd) {
	if msg.Action != mousePress || msg.Button != mouseLeft || msg.Y != 0 || s.width <= 0 {
		return false, nil
	}
	tabs := "  ·  " + s.tabLabel()
	headerWidth := ansi.StringWidth("parchment  ·  " + sanitizeTerminalLine(s.path))
	if headerWidth+ansi.StringWidth(tabs) > s.width {
		headerWidth = max(s.width-ansi.StringWidth(tabs), 1)
	}
	label := s.tabLabel()
	close := strings.Index(label, "]")
	if close < 0 {
		return true, nil
	}
	firstEnd := headerWidth + 5 + close
	secondStart := firstEnd + 2
	if msg.X > firstEnd && msg.X < secondStart+ansi.StringWidth(label[close+2:]) {
		return true, s.toggleTab()
	}
	return true, nil
}

// toggleTab switches between the Edit and Preview tabs, preserving editor
// state, reader viewport, and outline.
func (s *documentsScreen) toggleTab() tea.Cmd {
	if s.reading {
		return s.enterEdit()
	}
	return s.enterPreview()
}

func (s *documentsScreen) enterEdit() tea.Cmd {
	if s.editUnavailable != "" {
		s.status = "Edit unavailable: " + s.editUnavailable
		return nil
	}
	s.cancelPages()
	s.cancelReaderRender()
	s.restoreContinuousOutline()
	s.pagesMode = false
	if !s.editLoaded {
		cmd, ok := s.startEdit(s.snapshot)
		if !ok {
			return nil
		}
		return cmd
	}
	s.reading = false
	s.prompt, s.showChanges, s.reviewing = promptNone, false, false
	s.layoutEditor()
	return s.focusBody()
}

// enterPreview shows the current draft in Preview without touching the
// editor's cursor, selection, or viewport.

func (s *documentsScreen) showPreviewPreamble() {
	if s.backgroundReader && len(s.previewDocument().Body) >= asyncReaderSearchBytes {
		s.readerLines, s.readerRows, s.readerLinks, s.outline = nil, nil, nil, nil
		s.readerRowIndex = nil
		s.readerSection = -1
		s.reader.SetContentLines(nil)
		s.showReaderPreamble()
	}
}

func (s *documentsScreen) enterPreview() tea.Cmd {
	s.cancelPages()
	s.restoreContinuousOutline()
	s.pagesMode = false
	if s.editLoaded {
		s.previewSource, s.previewSourceSet = s.editorDocument(), true
	} else {
		s.previewSource, s.previewSourceSet = s.snapshot, true
	}
	restoreOffset := s.backgroundReader && len(s.previewDocument().Body) >= asyncReaderSearchBytes && len(s.readerLines) > 0
	savedOffset := s.readerOffset()
	s.body.Blur()
	s.reading = true
	s.prompt, s.showChanges, s.reviewing = promptNone, false, false
	s.readerPreambleShown = false
	s.readerStreamPreview = false
	s.readerProvisional = false
	s.readerApproximate = false
	s.readerPreviewBase = 0
	s.readerWindowed = false
	if restoreOffset {
		s.readerReflowOffset, s.readerReflowTarget = savedOffset, true
	}
	s.showPreviewPreamble()
	return s.refreshReader()
}

func (s *documentsScreen) pagesAvailable() (bool, string) {
	body := s.previewDocument().Body
	if s.pagesAvailCached && s.pagesAvailBody == body && s.pagesAvailUnavail == s.editUnavailable {
		return s.pagesAvailOK, s.pagesAvailReason
	}
	var ok bool
	var reason string
	switch {
	case s.editUnavailable != "":
		reason = s.editUnavailable
	case len(body) > notetext.MaxText:
		reason = "document exceeds editor limits"
	case notetext.ValidateText(body) != nil:
		reason = "document contains text the editor cannot preserve"
	default:
		ok = true
	}
	s.pagesAvailCached, s.pagesAvailBody, s.pagesAvailUnavail = true, body, s.editUnavailable
	s.pagesAvailOK, s.pagesAvailReason = ok, reason
	return ok, reason
}

func (s *documentsScreen) togglePages() tea.Cmd {
	if s.pagesPending {
		s.cancelPages()
		s.status = "Page layout cancelled"
		return nil
	}
	if s.pagesMode {
		s.pagesMode = false
		s.restoreContinuousOutline()
		return nil
	}
	if ok, reason := s.pagesAvailable(); !ok {
		s.status = "Pages unavailable: " + reason
		return nil
	}
	s.pagesSession++
	s.pagesPending = true
	var ctx context.Context
	if s.newOperationContext != nil {
		ctx, s.pagesCancel = s.newOperationContext()
	} else {
		ctx, s.pagesCancel = context.WithCancel(context.Background())
	}
	session, doc, theme := s.pagesSession, s.previewDocument(), s.theme
	return func() tea.Msg {
		if err := ctx.Err(); err != nil {
			return documentPagesMsg{session: session, err: err}
		}
		renderer := &documentsScreen{theme: theme}
		pages, links, err := renderer.paginateDocumentWithLinksContext(ctx, doc)
		if err == nil {
			err = ctx.Err()
		}
		return documentPagesMsg{session: session, pages: pages, links: links, images: renderer.imageState, err: err}
	}
}

func (s *documentsScreen) cancelPages() {
	if s.pagesCancel != nil {
		s.pagesCancel()
		s.pagesCancel = nil
	}
	s.pagesSession++
	s.pagesPending = false
}

func (s *documentsScreen) pagesFinished(msg documentPagesMsg) tea.Cmd {
	if msg.session != s.pagesSession {
		return nil
	}
	s.pagesPending = false
	if s.pagesCancel != nil {
		s.pagesCancel()
		s.pagesCancel = nil
	}
	if !s.reading {
		return nil
	}
	switch {
	case msg.err != nil && context.Canceled == msg.err:
		s.status = "Page layout cancelled"
		return nil
	case msg.err != nil:
		s.pagesMode = false
		s.errMessage = msg.err.Error()
		return nil
	}
	s.editPages, s.editLinks = msg.pages, msg.links
	msg.images.frame = s.imageState.frame
	msg.images.graphicsUsed = msg.images.graphicsUsed || s.imageState.graphicsUsed
	if s.continuousOutline == nil {
		s.continuousOutline = s.outline
	}
	s.pagesImageState = msg.images
	s.outline = append([]document.Section(nil), s.pagesImageState.outline...)
	s.pagesMode, s.editPage, s.editPageLine, s.pagesStale = true, 0, 0, false
	s.errMessage = ""
	if s.find.query() != "" {
		s.searchPreview(s.find.query())
	}
	return nil
}

func (s *documentsScreen) pagesView(header string) string {
	page := s.previewPage()
	rows := s.previewRows()
	first := min(max(s.editPageLine, 0), max(len(page.Lines)-rows, 0))
	last := min(first+rows, len(page.Lines))
	visible := document.Page{Lines: page.Lines[first:last]}
	if s.find.visible && s.find.query() != "" {
		visible.Lines = highlightLinesActive(visible.Lines, s.find.query(), s.theme, s.previewActiveOrdinal(first, last))
	}
	position := fmt.Sprintf("Page %d/%d", s.editPage+1, len(s.editPages))
	if len(page.Lines) > rows {
		position += fmt.Sprintf(", lines %d–%d of %d", first+1, last, len(page.Lines))
	}
	if s.pagesStale {
		position += " (draft changed)"
	}
	title := ansi.Truncate("Pages  ·  "+position+"  ·  "+s.documentStrip(), max(s.width, 1), "…")
	if s.prompt != promptNone {
		help := "  ·  Enter export PDF  ·  Esc cancel"
		if s.prompt == promptPDFOverwrite {
			help = "  ·  y overwrite  ·  n/Esc cancel"
		}
		title = runewidth.Truncate(s.promptInput.View()+help, max(s.width, 1), "…")
	}
	status := ansi.Truncate(s.statusLine(), max(s.width, 1), "…")
	if s.find.visible {
		status = s.find.view(len(s.previewMatches), s.previewMatch, s.width)
	}
	return header + "\n" + title + "\n" + pageText(visible, max(s.width, 1)) + "\n" + status
}
