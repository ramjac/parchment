package tui

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/spreadsheet"
	"github.com/ramjac/parchment/internal/tui/editor"
	"github.com/ramjac/parchment/internal/tui/termimg"
	tuitheme "github.com/ramjac/parchment/internal/tui/theme"
)

// drivePresentation sends a message and feeds presentation results back in.
// While editing, only a pending save command runs; textarea focus and cursor
// blink commands are skipped because executing them sleeps and repeats.
// Transition timers use immediate messages so animations stay deterministic.
// Results other than presentation messages are dropped for the same reason.
func drivePresentation(t *testing.T, m *presentationModel, message tea.Msg) tea.Msg {
	t.Helper()
	_, cmd := m.Update(message)
	var last tea.Msg
	var run func(tea.Cmd)
	run = func(c tea.Cmd) {
		if c == nil || (m.editing && !m.pending && m.embeddedEditor == nil) {
			return
		}
		switch result := c().(type) {
		case tea.BatchMsg:
			for _, inner := range result {
				run(inner)
			}
		case nil:
		case tea.QuitMsg:
			last = result
		case presentationLoadedMsg, presentationSavedMsg, presentationHistoryMsg, presentationAutosaveFinishedMsg,
			spreadsheetEmbeddedFinishedMsg,
			presentationTransitionTickMsg:
			last = result
			_, next := m.Update(result)
			run(next)
		}
	}
	run(cmd)
	return last
}

func TestPresentationEmbeddedSpreadsheetWorkflowInSpeakerNotes(t *testing.T) {
	m, service, path := newPresentationTestModel(t)
	m.editing = true
	m.editor.SetValue(m.item.Source)
	noteLine := -1
	for index, line := range m.editor.Lines {
		if strings.HasPrefix(string(line), ": ") {
			noteLine = index
			break
		}
	}
	if noteLine < 0 {
		t.Fatal("presentation fixture has no speaker note")
	}
	m.editor.SetCursorAtRow(editor.Point{Line: noteLine, Col: 2}, 0)
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl | tea.ModShift})
	if m.embeddedEditor == nil || !m.embeddedNotes {
		t.Fatal("embedded editor did not open in speaker-note context")
	}
	embeddedSheetID := m.embeddedEditor.book.Sheets[m.embeddedEditor.sheet].ID
	if !m.embeddedEditor.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
		return spreadsheet.SetCellInBook(book, spreadsheet.SetCellOptions{
			Sheet: "Sheet", Row: 1, Column: 1, Cell: spreadsheet.Cell{Value: "North"},
		})
	}) {
		t.Fatalf("edit embedded sheet: %s", m.embeddedEditor.errMessage)
	}
	sheetIndex, err := spreadsheet.SheetIndexByID(m.pendingWorkbook(), embeddedSheetID)
	if !strings.Contains(m.recoverySource(), ": ![Spreadsheet](parchment-sheet:") ||
		err != nil || m.pendingWorkbook().Sheets[sheetIndex].Rows[0][0].Value != "North" {
		t.Fatal("presentation recovery state omitted in-progress speaker-note sheet")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.embeddedEditor != nil || len(m.workbook.Sheets) != len(m.item.Workbook.Sheets)+1 {
		t.Fatalf("embedded commit did not return to presentation editor: editor=%t workbook=%+v", m.embeddedEditor != nil, m.workbook)
	}
	if !strings.Contains(m.editor.Value(), ": ![Spreadsheet](parchment-sheet:"+m.workbook.Sheets[0].ID+")") {
		t.Fatalf("speaker-note reference was not inserted: %q", m.editor.Value())
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	saved, err := service.Get(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	sheetIndex, err = spreadsheet.SheetIndexByID(saved.Workbook, embeddedSheetID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Workbook.Sheets[sheetIndex].Rows[0][0].Value != "North" {
		t.Fatalf("saved embedded cell = %+v", saved.Workbook.Sheets[sheetIndex].Rows[0][0])
	}
}

func TestPresentationChartReferenceRendersAsEmbeddedImage(t *testing.T) {
	documentImageEnv(t, "kitty")
	m, _, _ := newPresentationTestModel(t)
	sheet, err := spreadsheet.NewEmbeddedSheet("Data")
	if err != nil {
		t.Fatal(err)
	}
	book := spreadsheet.Workbook{Sheets: []spreadsheet.Sheet{sheet}}
	for row, pair := range [][2]string{{"North", "3"}, {"South", "5"}} {
		for column, value := range pair {
			if err := book.SetCell(spreadsheet.SetCellOptions{
				Sheet: "Data", Row: row + 1, Column: column + 1,
				Cell: spreadsheet.Cell{Value: value},
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	chart, err := book.AddChart(spreadsheet.Chart{
		ID: "chart-one", Type: "bar", Sheet: "Data", FirstRow: 1, LastRow: 2,
		FirstColumn: 1, LastColumn: 2, Labels: true,
		PlaceSheet: "Data", PlaceRow: 1, PlaceColumn: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	reference, err := spreadsheet.FormatReference(spreadsheet.Reference{
		Kind: spreadsheet.ChartReferenceKind, ID: chart.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	m.setItem(presentation.Presentation{
		Source:   "# Deck\n\n## Slide\n\n" + reference,
		Workbook: book,
	})
	m.goToPage(1)
	rendered := strings.Join(m.pageLines(), "\n")
	if len(m.chartImages) != 1 || strings.Contains(rendered, "parchment-chart:") {
		t.Fatalf("embedded chart was not rendered graphically: images=%d view=%q", len(m.chartImages), rendered)
	}
}

func TestPresentationChartFallbackKeepsReadableLabels(t *testing.T) {
	documentImageEnv(t, "none")
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	m, _, _ := newPresentationTestModel(t)
	m.theme = tuitheme.Resolve(config.Theme{Mode: "dark"})
	book, reference := embeddedChartTestWorkbook(t, "bar")
	m.setItem(presentation.Presentation{
		Source:   "# Deck\n\n## Results\n\n" + reference + "\n\n: Private chart notes",
		Workbook: book,
	})
	m.path = "fixtures/example.md"
	m.goToPage(1)
	drivePresentation(t, m, tea.WindowSizeMsg{Width: 80, Height: 26})
	rendered := ansi.Strip(strings.Join(m.pageLines(), "\n"))
	for _, label := range []string{"Monthly results", "Planned", "Jan", "Feb"} {
		if !strings.Contains(rendered, label) {
			t.Fatalf("presentation chart fallback lost %q: %q", label, rendered)
		}
	}
	if len(m.chartImages) != 0 || strings.Contains(rendered, "parchment-chart:") ||
		strings.Contains(rendered, "Private chart notes") {
		t.Fatalf("chart fallback used a raster or exposed notes: %q", rendered)
	}
	view := m.View().Content
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > 80 {
			t.Fatalf("chart view overflows terminal: %q", ansi.Strip(line))
		}
	}
	assertTUIViewGolden(t, "presentation-chart-fallback", view, 80, 26)
	drivePresentation(t, m, tea.WindowSizeMsg{Width: 40, Height: 14})
	view = m.View().Content
	if tuiScreenWidth(view) != 40 || strings.Count(ansi.Strip(view), "\n")+1 != 14 {
		t.Fatal("presentation chart overflowed the small-terminal view")
	}
	drivePresentation(t, m, sheetKey("s"))
	rendered = ansi.Strip(strings.Join(m.pageLines(), "\n"))
	for _, label := range []string{"Monthly results", "Planned", "Jan", "Feb", "Private chart notes"} {
		if !strings.Contains(rendered, label) {
			t.Fatalf("small presentation chart or notes lost %q: %q", label, rendered)
		}
	}
}

func newPresentationTestModel(t *testing.T) (*presentationModel, *presentation.Service, string) {
	t.Helper()
	sample, err := os.ReadFile("../../examples/presentation.md")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "deck.md")
	if err := os.WriteFile(path, sample, 0o600); err != nil {
		t.Fatal(err)
	}
	service := presentation.NewService(newTestRepository(t), 10)
	m := newPresentationModel(service, path, Theme{})
	m.transitionScheduler = func(generation uint64) tea.Cmd {
		return func() tea.Msg { return presentationTransitionTickMsg{generation: generation} }
	}
	drivePresentation(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	drivePresentation(t, m, firstCmdMsg(m.Init()))
	if !m.loaded || m.pending || m.errMessage != "" {
		t.Fatalf("model not loaded: loaded %t pending %t err %q", m.loaded, m.pending, m.errMessage)
	}
	return m, service, path
}

func TestPresentationEditorTerminalPaste(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.beginEdit()
	before := m.editor.Value()
	drivePresentation(t, m, tea.PasteMsg{Content: "pasted"})
	if !strings.Contains(m.editor.Value(), "pasted") {
		t.Fatal("paste did not reach the presentation editor")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	drivePresentation(t, m, tea.PasteMsg{Content: " more"})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.editing || !m.discardWarning {
		t.Fatal("Esc from Edit should switch to Preview retaining the draft, then Esc should warn")
	}
	if !strings.Contains(m.editor.Value(), "pasted") {
		t.Fatal("tab switch lost the pasted draft")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyF5})
	if !m.editing || m.discardWarning {
		t.Fatal("F5 should return to Edit and clear the close confirmation")
	}
	after := m.editor.Value()
	m.pending = true
	drivePresentation(t, m, tea.PasteMsg{Content: "ignored"})
	m.pending = false
	if m.editor.Value() != after || after == before {
		t.Fatal("paste changed the editor during a pending operation")
	}
	drivePresentation(t, m, tea.PasteMsg{Content: "unsafe\x1btext"})
	if m.editor.Value() != after || m.errMessage == "" {
		t.Fatal("unsafe paste was not reported and rejected")
	}
}

func TestPresentationSourceFindBarSearchAndClose(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.editing = true
	m.editor.SetValue("alpha ALPHA alpha")
	m.editor.Focus()

	drivePresentation(t, m, tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	drivePresentation(t, m, tea.KeyPressMsg{Code: []rune(string("alpha"))[0], Text: string("alpha")})
	if !m.find.active || m.editor.MatchCount() != 3 || m.editor.Cursor.Col != 0 ||
		!strings.Contains(m.View().Content, "Find: alpha") {
		t.Fatalf("presentation source search: active=%t matches=%d cursor=%+v view=%q",
			m.find.active, m.editor.MatchCount(), m.editor.Cursor, m.View().Content)
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.editor.Cursor.Col != 6 || m.editor.ActiveMatch() != 1 {
		t.Fatalf("next presentation match cursor=%+v active=%d", m.editor.Cursor, m.editor.ActiveMatch())
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.find.active || m.editor.MatchCount() != 0 || !m.editor.Focused || m.editor.Cursor.Col != 6 {
		t.Fatalf("closing presentation search did not preserve the current match: active=%t matches=%d focused=%t cursor=%+v",
			m.find.active, m.editor.MatchCount(), m.editor.Focused, m.editor.Cursor)
	}
}

func TestPresentationDoubleClickOpensEditorAtClickedWord(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Slide\n\nThis paragraph contains targetword for editing.\n",
	})
	m.goToPage(1)
	row, column := renderedWordPosition(m.pageLines(), "targetword")
	msg := mouseEvent{X: column + 2, Y: row + 2, Action: mousePress, Button: mouseLeft}
	drivePresentation(t, m, msg)
	if m.editing {
		t.Fatal("single click unexpectedly opened the editor")
	}
	msg.X += 3
	drivePresentation(t, m, msg)
	if !m.editing {
		t.Fatal("double click did not open the editor")
	}
	if got, want := m.editor.Cursor, (editor.Point{Line: 4, Col: len("This paragraph contains ")}); got != want {
		t.Fatalf("editor cursor = %+v, want %+v", got, want)
	}
}

func TestPresentationDoubleClickTargetsRepeatedWordOccurrence(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Slide\n\nalpha beta alpha\n",
	})
	m.goToPage(1)
	lines := m.pageLines()
	row, _ := renderedWordPosition(lines, "alpha")
	column := strings.LastIndex(ansi.Strip(lines[row]), "alpha")
	msg := mouseEvent{X: column + 2, Y: row + 2, Action: mousePress, Button: mouseLeft}
	drivePresentation(t, m, msg)
	msg.X += 3
	drivePresentation(t, m, msg)

	if !m.editing {
		t.Fatal("double click did not open the editor")
	}
	if got, want := m.editor.Cursor, (editor.Point{Line: 4, Col: len("alpha beta ")}); got != want {
		t.Fatalf("editor cursor = %+v, want clicked occurrence at %+v", got, want)
	}
}

func TestPresentationOpeningEditorPreservesScrolledLocation(t *testing.T) {
	for _, action := range []string{"double click", "keyboard"} {
		t.Run(action, func(t *testing.T) {
			m, _, _ := newPresentationTestModel(t)
			m.Update(tea.WindowSizeMsg{Width: 70, Height: 18})
			var source strings.Builder
			source.WriteString("# Deck\n\n## Slide\n\n")
			for i := range 60 {
				fmt.Fprintf(&source, "unique%03d content\n\n", i)
			}
			m.setItem(presentation.Presentation{Source: source.String()})
			m.goToPage(1)
			lines := m.pageLines()
			topRow, _ := renderedWordPosition(lines, "unique040")
			clickRow, column := renderedWordPosition(lines, "unique045")
			m.scroll = topRow
			m.clampScroll()
			if m.scroll != topRow {
				t.Fatal("slide did not scroll to the test location")
			}
			if action == "keyboard" {
				drivePresentation(t, m, tea.KeyPressMsg{Code: 'e', Text: "e"})
				if !strings.Contains(strings.Split(ansi.Strip(m.editor.View()), "\n")[0], "unique040") {
					t.Fatalf("editor did not preserve the slide's scrolled content: %q", m.editor.View())
				}
			} else {
				msg := mouseEvent{X: column + 2, Y: 2 + clickRow - topRow, Action: mousePress, Button: mouseLeft}
				drivePresentation(t, m, msg)
				drivePresentation(t, m, msg)
				viewLines := strings.Split(ansi.Strip(m.editor.View()), "\n")
				wantRow := min(clickRow-topRow, m.editor.Height-1)
				if wantRow >= len(viewLines) || !strings.Contains(viewLines[wantRow], "unique045") {
					t.Fatalf("clicked text is not visible in editor: %q", m.editor.View())
				}
				if got := string(m.editor.Lines[m.editor.Cursor.Line]); !strings.Contains(got, "unique045") {
					t.Fatalf("cursor landed on %q", got)
				}
			}
			if !m.editing || m.editor.TopLine == 0 {
				t.Fatalf("editor not scrolled: editing=%t top=%d", m.editing, m.editor.TopLine)
			}
		})
	}
}

func advancePresentationTransition(m *presentationModel, frames int) {
	for range frames {
		if !m.active {
			return
		}
		_, _ = m.Update(presentationTransitionTickMsg{generation: m.generation})
	}
}

func presentationPlainLines(content string) string {
	lines := strings.Split(ansi.Strip(content), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n")
}

func storedPresentation(t *testing.T, path string) presentation.Presentation {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	item, err := presentation.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestPresentationViewNavigatesSlidesAndNotes(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	view := m.View().Content
	for _, want := range []string{"Parchment: work with files, not a vault", "A local-first terminal workspace", "Slide 0/"} {
		if !strings.Contains(ansi.Strip(view), want) {
			t.Fatalf("title page missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "parchment-meta") || strings.Contains(view, "parchment-body") {
		t.Fatalf("view leaked envelope:\n%s", view)
	}
	drivePresentation(t, m, sheetKey("right"))
	view = m.View().Content
	if !strings.Contains(ansi.Strip(view), "Start with a path") || !strings.Contains(ansi.Strip(view), "Slide 1/") {
		t.Fatalf("first slide not shown:\n%s", view)
	}
	withNotes := -1
	for index, slide := range m.deck.Slides {
		if slide.Notes != "" {
			withNotes = index
			break
		}
	}
	if withNotes < 0 {
		t.Fatal("example presentation has no speaker notes")
	}
	for m.page < withNotes+1 {
		drivePresentation(t, m, sheetKey("n"))
	}
	if strings.Contains(ansi.Strip(m.View().Content), m.deck.Slides[withNotes].Notes) {
		t.Fatal("speaker notes shown before toggling")
	}
	drivePresentation(t, m, sheetKey("s"))
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Speaker notes") ||
		!strings.Contains(view, m.deck.Slides[withNotes].Notes) {
		t.Fatalf("notes not shown:\n%s", view)
	}
	drivePresentation(t, m, sheetKey("end"))
	if m.page != len(m.deck.Slides) {
		t.Fatalf("end page = %d", m.page)
	}
	drivePresentation(t, m, sheetKey("right"))
	if m.page != len(m.deck.Slides) {
		t.Fatalf("navigation passed last slide: %d", m.page)
	}
	drivePresentation(t, m, sheetKey("home"))
	drivePresentation(t, m, sheetKey("left"))
	if m.page != 0 {
		t.Fatalf("navigation passed title page: %d", m.page)
	}
	if _, ok := drivePresentation(t, m, sheetKey("esc")).(tea.QuitMsg); !ok {
		t.Fatal("esc did not quit")
	}
}

func TestPresentationSlideTransitionAnimatesAndPreservesViewState(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.showNotes = true
	m.editor.Cursor = editor.Point{Line: 3, Col: 4}
	m.editor.Focused = true
	m.scroll = 0
	outgoing := m.renderSlideContent()

	_, cmd := m.Update(sheetKey("right"))
	if cmd == nil || !m.active || m.page != 1 || m.from != outgoing {
		t.Fatalf("slide transition did not start: active=%t page=%d", m.active, m.page)
	}
	if got := m.renderSlideContent(); presentationPlainLines(got) != presentationPlainLines(outgoing) {
		t.Fatal("transition frame changed before its first animation tick")
	}

	advancePresentationTransition(m, 10)
	if !m.active || m.position <= 0 || m.renderSlideContent() == outgoing {
		t.Fatal("slide transition did not render an intermediate frame")
	}
	if !m.showNotes || m.editor.Cursor != (editor.Point{Line: 3, Col: 4}) ||
		!m.editor.Focused || m.scroll != 0 {
		t.Fatalf("transition changed unrelated view state: notes=%t cursor=%+v focused=%t scroll=%d",
			m.showNotes, m.editor.Cursor, m.editor.Focused, m.scroll)
	}

	for ticks := 0; m.active && ticks < 180; ticks++ {
		advancePresentationTransition(m, 1)
	}
	if m.active || !strings.Contains(ansi.Strip(m.View().Content), "Start with a path") {
		t.Fatal("slide transition did not settle on its destination")
	}
}

func TestPresentationSlideTransitionCanBeInterruptedAndCancelled(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	_, _ = m.Update(sheetKey("right"))
	advancePresentationTransition(m, 10)
	interruptedFrame := m.renderSlideContent()

	_, _ = m.Update(sheetKey("right"))
	if !m.active || m.page != 2 || m.from != interruptedFrame || m.position != 0 {
		t.Fatalf("retargeting did not continue from the visible frame: active=%t page=%d position=%f",
			m.active, m.page, m.position)
	}

	resizeGeneration := m.generation
	_, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.active || m.page != 2 {
		t.Fatal("resizing did not settle on the active destination slide")
	}
	_, staleCmd := m.Update(presentationTransitionTickMsg{generation: resizeGeneration})
	if staleCmd != nil {
		t.Fatal("a stale animation tick restarted a resized transition")
	}

	_, _ = m.Update(sheetKey("right"))
	if !m.active || m.page != 3 {
		t.Fatal("slide navigation did not restart after resizing")
	}
	generation := m.generation
	_, _ = m.Update(sheetKey("q"))
	if m.active || m.generation == generation {
		t.Fatal("leaving the presentation did not cancel its transition")
	}
	_, staleCmd = m.Update(presentationTransitionTickMsg{generation: generation})
	if staleCmd != nil || m.active {
		t.Fatal("a stale animation tick restarted a cancelled transition")
	}
}

func TestPresentationTabTransitionAnimatesAndPreservesEditorState(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	outgoing := m.visibleContent()
	_ = m.enterEdit()
	if !m.editing || !m.active || m.from != outgoing || m.position != 0 {
		t.Fatalf("tab transition did not start from preview: editing=%t active=%t position=%f", m.editing, m.active, m.position)
	}
	if got := m.visibleContent(); presentationPlainLines(got) != presentationPlainLines(outgoing) {
		t.Fatal("tab frame changed before its first animation tick")
	}
	advancePresentationTransition(m, 10)
	if !m.active || m.position <= 0 || m.visibleContent() == outgoing {
		t.Fatal("tab transition did not render an intermediate frame")
	}
	wantCursor := editor.Point{Line: 3, Col: 4}
	wantSelection := editor.Selection{Anchor: editor.Point{Line: 3, Col: 1}, Active: true}
	m.editor.Cursor, m.editor.Selection, m.editor.TopLine = wantCursor, wantSelection, 1
	for ticks := 0; m.active && ticks < 180; ticks++ {
		advancePresentationTransition(m, 1)
	}
	if m.active || !m.editing || !m.editor.Focused || m.editor.Cursor != wantCursor ||
		m.editor.Selection != wantSelection || m.editor.TopLine != 1 {
		t.Fatalf("tab transition changed editor state: active=%t editing=%t focused=%t cursor=%+v selection=%+v top=%d",
			m.active, m.editing, m.editor.Focused, m.editor.Cursor, m.editor.Selection, m.editor.TopLine)
	}

	editorView := m.editor.View()
	_ = m.switchToPreview()
	if m.editing || m.editor.Focused || !m.active || m.from != editorView || m.position != 0 {
		t.Fatalf("preview tab transition did not start from editor: editing=%t focused=%t active=%t position=%f", m.editing, m.editor.Focused, m.active, m.position)
	}
	advancePresentationTransition(m, 10)
	if !m.active || m.visibleContent() == editorView || m.editor.Cursor != wantCursor ||
		m.editor.Selection != wantSelection || m.editor.TopLine != 1 {
		t.Fatal("preview tab transition changed editor state")
	}
	for ticks := 0; m.active && ticks < 180; ticks++ {
		advancePresentationTransition(m, 1)
	}
	if m.active || m.editing || m.editor.Cursor != wantCursor || m.editor.Selection != wantSelection {
		t.Fatal("preview tab transition did not settle while preserving editor state")
	}
}

func TestPresentationTabTransitionRetargetsAndResizeCancels(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	_ = m.enterEdit()
	advancePresentationTransition(m, 10)
	interrupted := m.visibleContent()
	_ = m.switchToPreview()
	if !m.active || m.editing || m.from != interrupted || m.position != 0 {
		t.Fatalf("rapid tab toggle did not retarget from visible frame: active=%t editing=%t position=%f", m.active, m.editing, m.position)
	}
	generation := m.generation
	_, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.active || m.editing {
		t.Fatal("resize did not settle on the preview destination")
	}
	if _, staleCmd := m.Update(presentationTransitionTickMsg{generation: generation}); staleCmd != nil || m.active {
		t.Fatal("stale tick restarted a resized tab transition")
	}
}

func TestPresentationTabTransitionSkipsReducedMotionMediaAndSmallTerminals(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.reducedMotion = true
	_ = m.enterEdit()
	if !m.editing || m.active {
		t.Fatal("reduced-motion tab switch should remain immediate")
	}
	_ = m.switchToPreview()
	if m.editing || m.active {
		t.Fatal("reduced-motion preview switch should remain immediate")
	}

	m.reducedMotion = false
	m.setItem(presentation.Presentation{Source: "# Deck\n\n## Image\n\n.image missing 2 4\n"})
	m.goToPage(1)
	_ = m.enterEdit()
	if !m.editing || m.active {
		t.Fatal("media tab switch should remain immediate")
	}

	m.setItem(presentation.Presentation{Source: "# Deck\n\n## One\n\nText\n\n## Two\n\nMore text\n"})
	m.goToPage(0)
	_, _ = m.Update(tea.WindowSizeMsg{Width: 39, Height: 9})
	_ = m.enterEdit()
	if !m.editing || m.active {
		t.Fatal("small-terminal tab switch should remain immediate")
	}
}

func TestPresentationSlideTransitionSkipsMediaAndSmallTerminals(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.setItem(presentation.Presentation{Source: "# Deck\n\n## Image\n\n.image missing 2 4\n"})
	m.goToPage(0)
	_, _ = m.Update(sheetKey("right"))
	if m.page != 1 || m.active {
		t.Fatal("media slide transition should remain immediate")
	}

	m.setItem(presentation.Presentation{Source: "# Deck\n\n## One\n\nText\n\n## Two\n\nMore text\n"})
	m.goToPage(0)
	_, _ = m.Update(tea.WindowSizeMsg{Width: 39, Height: 9})
	_, _ = m.Update(sheetKey("right"))
	if m.page != 1 || m.active {
		t.Fatal("small-terminal slide transition should remain immediate")
	}

	m.reducedMotion = true
	m.goToPage(0)
	_, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	_, _ = m.Update(sheetKey("right"))
	if m.page != 1 || m.active {
		t.Fatal("reduced-motion slide transition should remain immediate")
	}
}

func TestPresentationViewCodeHighlightFallback(t *testing.T) {
	m, _, path := newPresentationTestModel(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "snippet.go"),
		[]byte("func f() {\n\treturn 1 // HL\n\treturn 2\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.setItem(presentation.Presentation{
		Artifact: artifact.Artifact{Path: path},
		Source:   "# Deck\n\n## Code\n\n.code snippet.go\n",
	})
	m.page = 1
	plain := ansi.Strip(m.View().Content)
	highlighted, unhighlighted := false, false
	for _, line := range strings.Split(plain, "\n") {
		if strings.Contains(line, "return 1") {
			highlighted = strings.Contains(line, ">")
		}
		if strings.Contains(line, "return 2") {
			unhighlighted = !strings.Contains(line, ">")
		}
	}
	if !highlighted || !unhighlighted || strings.Contains(plain, "// HL") {
		t.Fatalf("slide view highlight fallback missing or wrong:\n%s", plain)
	}
}

func TestPresentationViewRendersEmbeddedImages(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	var encoded bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	embedded, err := artifact.NewImage(encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	source := "# Deck\n\n## Slide\n\nBefore image\n\n.image " + embedded.Name + " 3 12\n\nAfter image\n\n## Next slide\n\nThis slide has no media."
	m.setItem(presentation.Presentation{Source: source, Images: []artifact.Image{embedded}})
	m.page = 1
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("LC_TERMINAL", "")
	t.Setenv("TERM", "dumb")

	view := m.View().Content
	plainView := ansi.Strip(view)
	if !strings.Contains(plainView, "▀") {
		t.Fatalf("presentation image was not rendered with the terminal fallback:\n%s", view)
	}
	if !strings.Contains(plainView, "Before image") || !strings.Contains(plainView, "After image") ||
		strings.Contains(plainView, ".image ") || strings.Contains(plainView, "PIMG") {
		t.Fatalf("presentation image replaced or leaked slide content:\n%s", view)
	}

	t.Setenv("KITTY_WINDOW_ID", "1")
	view = m.View().Content
	clearAt := strings.Index(view, termimg.ClearKittyPlacements())
	imageAt := strings.Index(view, "\x1b_Ga=T")
	if clearAt < 0 || imageAt < 0 || clearAt > imageAt {
		t.Fatalf("presentation did not use Kitty graphics when detected:\n%s", view)
	}
	if plainView := ansi.Strip(view); !strings.Contains(plainView, "Deck") || !strings.Contains(plainView, "Slide") {
		t.Fatalf("image rendering displaced the presentation chrome or slide title:\n%s", view)
	}
	drivePresentation(t, m, sheetKey("right"))
	view = m.View().Content
	if m.page != 2 || !strings.Contains(view, termimg.ClearKittyPlacements()) ||
		strings.Contains(view, "\x1b_Ga=T") {
		t.Fatalf("leaving an image slide did not clear its Kitty placement:\n%s", view)
	}

	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM_PROGRAM", "iTerm.app")
	m.goToPage(1)
	frame := m.imageFrame
	_, clearCmd := m.Update(sheetKey("right"))
	if clearCmd != nil || m.imageFrame == frame {
		t.Fatal("leaving an iTerm2 image slide must repaint without clearing the screen")
	}
}

func TestPresentationImageRenderCacheEvictsOldestBeyondEntryBound(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	documentImageEnv(t, "none")
	img := documentTestImage(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Slide\n\n.image " + img.Name + " 10 20\n",
		Images: []artifact.Image{img},
	})
	keyFor := func(cols int) string {
		return fmt.Sprintf("%s:%d:%d:%d", img.Name, cols, 10, termimg.ProtocolNone)
	}
	for cols := 1; cols <= maxPresentationImageCacheEntries+1; cols++ {
		rendered := m.renderPresentationImage(img.Name, "", "", 10, cols)
		if !strings.Contains(rendered.output, "▀") || rendered.rows < 1 {
			t.Fatalf("render at %d cols was not a fallback image: %+v", cols, rendered)
		}
	}
	if len(m.imageRenderCache) != maxPresentationImageCacheEntries ||
		len(m.imageRenderCacheOrder) != maxPresentationImageCacheEntries ||
		m.imageRenderCacheBytes > maxPresentationImageCacheBytes {
		t.Fatalf("cache exceeded entry/byte bound: entries %d order %d bytes %d",
			len(m.imageRenderCache), len(m.imageRenderCacheOrder), m.imageRenderCacheBytes)
	}
	if _, ok := m.imageRenderCache[keyFor(1)]; ok {
		t.Fatal("oldest cache entry was not evicted")
	}
	// A hit refreshes recency, so the next insertion evicts the next-oldest
	// entry rather than the refreshed one.
	_ = m.renderPresentationImage(img.Name, "", "", 10, 2)
	_ = m.renderPresentationImage(img.Name, "", "", 10, maxPresentationImageCacheEntries+2)
	if _, ok := m.imageRenderCache[keyFor(2)]; !ok {
		t.Fatal("refreshed cache entry was evicted")
	}
	if _, ok := m.imageRenderCache[keyFor(3)]; ok {
		t.Fatal("next-oldest cache entry was not evicted after refresh")
	}
}

func TestPresentationImageRenderCacheEnforcesByteBound(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	heavy := renderedPresentationImage{output: strings.Repeat("x", 32<<20), rows: 1}
	m.storePresentationImageRender("a", heavy)
	m.storePresentationImageRender("b", heavy)
	m.storePresentationImageRender("c", heavy)
	if len(m.imageRenderCache) != 2 || m.imageRenderCacheBytes > maxPresentationImageCacheBytes {
		t.Fatalf("byte-bound cache retained %d entries / %d bytes", len(m.imageRenderCache), m.imageRenderCacheBytes)
	}
	if _, ok := m.imageRenderCache["a"]; ok {
		t.Fatal("oldest byte-heavy entry was not evicted")
	}
	m.storePresentationImageRender("oversized", renderedPresentationImage{
		output: strings.Repeat("x", maxPresentationImageCacheBytes+1), rows: 1,
	})
	if _, ok := m.imageRenderCache["oversized"]; ok || len(m.imageRenderCache) != 2 {
		t.Fatal("entry larger than the whole cache bound was retained")
	}
	m.clearPresentationImageRenderCache()
	if len(m.imageRenderCache) != 0 || len(m.imageRenderCacheOrder) != 0 || m.imageRenderCacheBytes != 0 {
		t.Fatal("clearing the cache did not reset its accounting")
	}
}

func TestPresentationImageRenderRejectsOversizedDimensions(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	documentImageEnv(t, "none")
	img := documentTestImage(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Slide\n\n.image " + img.Name + " 10 20\n",
		Images: []artifact.Image{img},
	})
	m.width = 100000
	rendered := m.renderPresentationImage(img.Name, "", "", 10000, 100000)
	if rendered.rows != 1 || !strings.Contains(rendered.output, "too large to render") || rendered.pixels != nil {
		t.Fatalf("oversized render did not fail cleanly: %+v", rendered)
	}
	for _, cached := range m.imageRenderCache {
		if cached.pixels != nil {
			t.Fatal("oversized render retained scaled pixels")
		}
	}
	if m.imageRenderCacheBytes > maxPresentationImageCacheBytes {
		t.Fatalf("oversized render exceeded cache byte bound: %d", m.imageRenderCacheBytes)
	}
	// A header claiming dimensions beyond the decode limit also fails cleanly.
	huge := img
	data := append([]byte(nil), img.Data...)
	for i, b := range []byte{0, 1, 0x86, 0xa0} { // 100000
		data[16+i] = b
		data[24+i] = b
	}
	huge.Data = data
	m.setItem(presentation.Presentation{Source: "# Deck\n\n## Slide\n", Images: []artifact.Image{huge}})
	rendered = m.renderPresentationImage(huge.Name, "", "", 10, 20)
	if rendered.rows != 1 || !strings.Contains(rendered.output, "could not render image") {
		t.Fatalf("dimension-overflow image did not fail cleanly: %+v", rendered)
	}
}

func TestPresentationFallbackImageRowsKeepIndentation(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	img := documentTestImage(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Slide\n\n.image " + img.Name + " 4 12\n",
		Images: []artifact.Image{img},
	})
	m.page = 1
	documentImageEnv(t, "none")

	var imageRows []string
	for _, line := range strings.Split(ansi.Strip(strings.Join(m.pageLines(), "\n")), "\n") {
		if strings.ContainsRune(line, '▀') {
			imageRows = append(imageRows, line)
		}
	}
	if len(imageRows) < 2 {
		t.Fatalf("fallback image rendered in %d rows: %q", len(imageRows), imageRows)
	}
	wantIndent := strings.IndexRune(imageRows[0], '▀')
	for row, line := range imageRows[1:] {
		if got := strings.IndexRune(line, '▀'); got != wantIndent {
			t.Fatalf("fallback row %d starts at column %d, want %d: %q", row+1, got, wantIndent, line)
		}
	}
}

func TestPresentationImageUnderscoreMeansUnspecifiedDimension(t *testing.T) {
	for _, directive := range []string{"_ 12", "3 _", "_ _"} {
		t.Run(directive, func(t *testing.T) {
			m, _, _ := newPresentationTestModel(t)
			img := documentTestImage(t)
			m.setItem(presentation.Presentation{
				Source: "# Deck\n\n## Slide\n\n.image " + img.Name + " " + directive + "\n",
				Images: []artifact.Image{img},
			})
			m.page = 1
			documentImageEnv(t, "none")
			view := ansi.Strip(m.View().Content)
			if strings.Contains(view, "[invalid image") || !strings.ContainsRune(view, '▀') {
				t.Fatalf("directive .image %s did not render the image:\n%s", directive, view)
			}
		})
	}
}

func TestPresentationImageRowsRemainVisibleAfterScrollingPastTop(t *testing.T) {
	documentImageEnv(t, "kitty")
	m, _, _ := newPresentationTestModel(t)
	img := documentTestImage(t)
	m.setItem(presentation.Presentation{
		Source: "# Deck\n\n## Slide\n\nBefore image\n\n.image " + img.Name + " 4 12\n\n" +
			"After image\n\nMore text\n\nMore text\n\nMore text\n\nMore text\n\nMore text\n\nMore text\n",
		Images: []artifact.Image{img},
	})
	m.page = 1
	m.width, m.height = 80, 14
	lines := m.pageLines()
	imageTop := -1
	for row, line := range lines {
		for marker, imageRow := range m.imageRowMarkers {
			if imageRow.row == 0 && strings.ContainsRune(line, marker) {
				imageTop = row
			}
		}
	}
	if imageTop < 0 || imageTop+1 > len(lines)-m.visibleLines() {
		t.Fatalf("test image cannot be scrolled partially out of view: top=%d lines=%d", imageTop, len(lines))
	}
	m.scroll = imageTop + 1

	view := m.View().Content
	start := strings.Index(view, "\x1b_Ga=T")
	if start < 0 {
		t.Fatalf("image disappeared after its first row scrolled out of view:\n%s", view)
	}
	sequence := view[start+3:]
	end := strings.Index(sequence, "\x1b\\")
	if end < 0 {
		t.Fatal("visible image crop has no Kitty terminator")
	}
	_, payload, ok := strings.Cut(sequence[:end], ";")
	if !ok {
		t.Fatal("visible image crop has no Kitty payload separator")
	}
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("decode visible image crop: %v", err)
	}
	config, err := png.DecodeConfig(bytes.NewReader(decoded))
	if err != nil {
		t.Fatalf("decode visible image crop dimensions: %v", err)
	}
	if config.Height >= 4*2*documentImagePixelScale {
		t.Fatalf("visible crop height = %d, want less than full image height", config.Height)
	}
}

type presentationRenderModel struct{ *presentationModel }

func (m presentationRenderModel) View() tea.View {
	view := m.presentationModel.View()
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (m presentationRenderModel) Init() tea.Cmd {
	size := tea.WindowSizeMsg{Width: m.width, Height: m.height}
	return func() tea.Msg { return size }
}

func TestPresentationImagesRendererUpdates(t *testing.T) {
	previousProfile := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previousProfile })
	for _, protocol := range []string{"kitty", "iterm", "sixel"} {
		t.Run(protocol, func(t *testing.T) {
			documentImageEnv(t, protocol)
			m, _, _ := newPresentationTestModel(t)
			m.theme = tuitheme.Resolve(config.Theme{Mode: "dark"})
			for index, slide := range m.deck.Slides {
				if strings.Contains(slide.Body, ".image ") {
					m.goToPage(index + 1)
					break
				}
			}
			drivePresentation(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
			m.path = "fixtures/example.md"
			// The diff renderer resends only the changed digit in the frame counter,
			// so wait for the new slide number rather than the whole counter.
			nextStatus := fmt.Sprintf("Slide %d", m.page+1)
			prefix := map[string]string{"kitty": "\x1b_Ga=T", "iterm": "\x1b]1337;File=", "sixel": "\x1bP0;1;0q"}[protocol]
			view := m.View().Content
			paintAt := strings.Index(view, prefix)
			if paintAt < 0 {
				t.Fatal("example image was not rendered")
			}
			out := make(terminalRenderOutput, 128)
			program := tea.NewProgram(terminalModel{Model: presentationRenderModel{m}},
				tea.WithInput(nil), tea.WithOutput(keyboardOutput{out}), tea.WithoutSignals())
			done := make(chan error, 1)
			go func() {
				_, err := program.Run()
				done <- err
			}()
			defer func() {
				program.Quit()
				if err := <-done; err != nil {
					t.Error(err)
				}
			}()
			output := readTerminalOutputUntil(t, out, prefix)
			program.Send(mouseEvent{Action: mouseMotion, Button: mouseNone})
			program.Send(sheetKey("x"))
			program.Send(sheetKey("right"))
			output = readTerminalOutputUntil(t, out, nextStatus)
			if strings.Contains(output, "\x1b[2J") || strings.Contains(output, prefix) ||
				strings.Count(output, "\n") < 23 {
				t.Fatal("leaving the image slide did not repaint its old rows without clearing")
			}
			if protocol == "kitty" && !strings.Contains(m.View().Content, termimg.ClearKittyPlacements()) {
				t.Fatal("leaving the image slide did not request Kitty placement cleanup")
			}
			program.Send(sheetKey("left"))
			output = readTerminalOutputUntil(t, out, prefix)
			if strings.Count(output, prefix) != 1 {
				t.Fatal("returning to the image slide cleared the screen or duplicated the image")
			}
		})
	}
}

func TestPresentationImageRepaintState(t *testing.T) {
	for _, protocol := range []string{"kitty", "iterm", "sixel"} {
		t.Run(protocol, func(t *testing.T) {
			documentImageEnv(t, protocol)
			m, _, _ := newPresentationTestModel(t)
			img := documentTestImage(t)
			m.setItem(presentation.Presentation{
				Source: "# Deck\n\n## Diagram\n\n.image " + img.Name + " 3 12\n\n## Next slide\n\nText only.",
				Images: []artifact.Image{img},
			})
			m.goToPage(1)
			view, frame := m.View().Content, m.imageFrame
			for _, message := range []tea.Msg{
				sheetKey("x"),
				mouseEvent{Action: mouseMotion, Button: mouseNone},
				presentationAutosaveTickMsg{session: m.autosaveSession + 1},
				presentationLoadedMsg{seq: m.seq + 1},
			} {
				_, cmd := m.Update(message)
				if cmd != nil || m.imageFrame != frame || m.View().Content != view {
					t.Fatal("unrelated input or background update repainted the image")
				}
			}
			for _, message := range []tea.Msg{
				sheetKey("right"), sheetKey("left"),
				tea.WindowSizeMsg{Width: 96, Height: 32},
				presentationLoadedMsg{seq: m.seq, item: m.item},
				presentationSavedMsg{seq: m.seq, item: m.item},
			} {
				_, cmd := m.Update(message)
				if firstCmdMsg(cmd) != nil || m.imageFrame == frame {
					t.Fatal("image transition must repaint without a screen-clear command")
				}
				next := m.View().Content
				if strings.Count(next, "\n") == strings.Count(view, "\n") {
					for i, line := range strings.Split(next, "\n") {
						if line == strings.Split(view, "\n")[i] {
							t.Fatal("image transition left a cached row that could retain graphics")
						}
					}
				}
				view, frame = next, m.imageFrame
			}
			m.Update(sheetKey("e"))
			if !m.editing || m.imageFrame == frame {
				t.Fatal("entering the source editor did not invalidate the image frame")
			}
		})
	}
}

func TestExamplePresentationImageRenders(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("LC_TERMINAL", "")
	t.Setenv("TERM", "dumb")

	for index, slide := range m.deck.Slides {
		if !strings.Contains(slide.Body, ".image ") {
			continue
		}
		m.page = index + 1
		view := ansi.Strip(m.View().Content)
		if !strings.Contains(view, "▀") || strings.Contains(view, ".image ") {
			t.Fatalf("example presentation image did not render on slide %q:\n%s", slide.Title, view)
		}
		return
	}
	t.Fatal("example presentation has no image directive")
}

func TestExamplePresentationImagePaintOrder(t *testing.T) {
	previousProfile := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previousProfile })
	for _, mode := range []string{"dark", "light"} {
		for _, protocol := range []string{"kitty", "iterm", "sixel"} {
			t.Run(mode+"/"+protocol, func(t *testing.T) {
				documentImageEnv(t, protocol)
				m, _, _ := newPresentationTestModel(t)
				m.theme = tuitheme.Resolve(config.Theme{Mode: mode})
				for index, slide := range m.deck.Slides {
					if strings.Contains(slide.Body, ".image ") {
						m.goToPage(index + 1)
						break
					}
				}
				drivePresentation(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
				prefix := map[string]string{"kitty": "\x1b_Ga=T", "iterm": "\x1b]1337;File=", "sixel": "\x1bP0;1;0q"}[protocol]
				source := m.pageLines()
				firstRow, rows := -1, 0
				var pixels *image.NRGBA
				for marker, imageRow := range m.imageRowMarkers {
					if pixels == nil {
						pixels = imageRow.image.pixels
					}
					if imageRow.image.pixels == pixels {
						rows++
						if imageRow.row == 0 {
							for row, line := range source {
								if strings.ContainsRune(line, marker) {
									firstRow = row
									break
								}
							}
						}
					}
				}
				if firstRow < 0 {
					t.Fatal("example image was not prepared")
				}
				if rows < 2 {
					t.Fatal("test image must cover multiple terminal rows")
				}
				firstRow = 3 + firstRow - m.scroll
				view := m.View().Content
				paintAt := strings.Index(view, prefix)
				if paintAt < 0 {
					t.Fatal("example image disappeared during layout")
				}
				paintRow := strings.Count(view[:paintAt], "\n")
				if want := firstRow + rows - 1; paintRow != want {
					t.Fatalf("image painted on row %d, before its text rectangle ended on row %d", paintRow, want)
				}
				if !strings.Contains(view[:paintAt], fmt.Sprintf("\x1b[%dA", rows-1)) {
					t.Fatal("deferred image did not return to its original top row")
				}
				if gotRows, gotWidth := strings.Count(ansi.Strip(view), "\n")+1, tuiScreenWidth(view); gotRows != 24 || gotWidth > 80 {
					var widest string
					for _, line := range strings.Split(ansi.Strip(view), "\n") {
						if len([]rune(line)) > len([]rune(widest)) {
							widest = line
						}
					}
					t.Fatalf("painting the example image displaced terminal chrome: rows=%d width=%d line=%q",
						gotRows, gotWidth, widest)
				}
			})
		}
	}
}

func TestPresentationEditModeSeamlessUndoRedo(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("e"))
	if !m.editing {
		t.Fatal("e did not start editing")
	}
	drivePresentation(t, m, sheetKey("!"))
	if m.editor.Value() == m.item.Source {
		t.Fatal("typing ! did not edit source")
	}

	// Press Ctrl+Z with unsaved edits - should undo seamlessly
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	if m.editor.Value() != m.item.Source {
		t.Fatalf("after undo: source = %q, want %q", m.editor.Value(), m.item.Source)
	}

	// Press Ctrl+R with unsaved edits - should redo seamlessly
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if !strings.Contains(m.editor.Value(), "!") {
		t.Fatalf("after redo: source = %q, want containing !", m.editor.Value())
	}
}

func TestPresentationEditSavesSourceAndUndoes(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	m, _, path := newPresentationTestModel(t)
	original := m.item.Source
	drivePresentation(t, m, sheetKey("right"))
	drivePresentation(t, m, sheetKey("e"))
	if !m.editing {
		t.Fatal("e did not start editing")
	}
	if line := m.editor.Cursor.Line; line != slideSourceLine(original, 1) || line == 0 {
		t.Fatalf("cursor line = %d", line)
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	// Typing q while editing inserts text rather than quitting.
	if msg := drivePresentation(t, m, sheetKey(" q")); msg != nil {
		if _, quit := msg.(tea.QuitMsg); quit {
			t.Fatal("q quit while editing")
		}
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.editing || m.pending || m.errMessage != "" || !strings.Contains(m.activity.View(), "Saved") {
		t.Fatalf("save state: editing %t pending %t activity %q err %q", m.editing, m.pending, m.activity.View(), m.errMessage)
	}
	saved := storedPresentation(t, path)
	if !strings.Contains(saved.Source, "## Start with a path q\n") || m.page != 1 ||
		!strings.Contains(m.View().Content, "Start with a path q") {
		t.Fatalf("saved source = %q\nview:\n%s", saved.Source, m.View().Content)
	}
	if m.editor.CanUndo() || m.editor.CanRedo() {
		t.Fatal("successful presentation save retained keystroke history")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	if m.errMessage != "" || !strings.HasPrefix(m.activity.View(), "✓ Undid") {
		t.Fatalf("undo activity %q err %q", m.activity.View(), m.errMessage)
	}
	if storedPresentation(t, path).Source != original || m.item.Source != original {
		t.Fatal("undo did not restore original source")
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if storedPresentation(t, path).Source != saved.Source || m.item.Source != saved.Source {
		t.Fatal("redo did not reapply edit")
	}
}

func TestPresentationSaveFailureKeepsKeystrokeHistory(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("e"))
	m.editor.InsertString("draft")
	unsaved := m.editor.Value()
	drivePresentation(t, m, presentationSavedMsg{seq: m.seq, err: errors.New("save failed")})
	if !m.editing || !m.editor.CanUndo() || m.editor.Value() != unsaved {
		t.Fatal("failed presentation save discarded unsaved keystroke history")
	}
}

func TestPresentationSaveReturnsToSlideBeingEdited(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	original := m.item.Source
	drivePresentation(t, m, sheetKey("e"))
	if m.page != 0 {
		t.Fatal("test must begin on the title page")
	}
	m.moveEditorToLine(slideSourceLine(original, 3))
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	drivePresentation(t, m, sheetKey("!"))
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.editing || m.page != 3 {
		t.Fatalf("after save: editing %t, page %d, want page 3", m.editing, m.page)
	}
	drivePresentation(t, m, sheetKey("e"))
	m.moveEditorToLine(slideSourceLine(original, 1))
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.editing || m.page != 1 {
		t.Fatalf("after cancel: editing %t, page %d, want page 1", m.editing, m.page)
	}
}

func TestPresentationEditRejectsInvalidSourceAndConfirmsDiscard(t *testing.T) {
	m, _, path := newPresentationTestModel(t)
	original := m.item.Source
	drivePresentation(t, m, sheetKey("e"))
	m.editor.SetValue("not a presentation")
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if !m.editing || m.pending || !strings.Contains(m.errMessage, "Invalid presentation") {
		t.Fatalf("invalid save state: editing %t pending %t err %q", m.editing, m.pending, m.errMessage)
	}
	if storedPresentation(t, path).Source != original {
		t.Fatal("invalid source was saved")
	}
	drivePresentation(t, m, sheetKey("esc"))
	if m.editing || !m.dirty() || m.editor.Value() != "not a presentation" {
		t.Fatalf("Esc should switch to Preview retaining the draft: editing=%v dirty=%v value=%q", m.editing, m.dirty(), m.editor.Value())
	}
	drivePresentation(t, m, sheetKey("esc"))
	if !m.discardWarning {
		t.Fatal("Esc in Preview (home tab) did not ask for close confirmation")
	}
	drivePresentation(t, m, sheetKey("f5"))
	if !m.editing || m.editor.Value() != "not a presentation" {
		t.Fatal("F5 did not restore the draft in Edit")
	}
	m.editor.SetValue(m.item.Source)
	m.editor.MarkContentSaved()
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.editing || m.status != "No changes" {
		t.Fatalf("unchanged save state: editing %t status %q", m.editing, m.status)
	}
}

func TestPresentationSaveErrorKeepsDraft(t *testing.T) {
	m, _, path := newPresentationTestModel(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	trailer := strings.Index(content, "<!-- parchment-blocks -->")
	if trailer < 0 {
		t.Fatal("presentation trailing-block boundary is missing")
	}
	content = content[:trailer] + "External\n\n" + content[trailer:]
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	drivePresentation(t, m, sheetKey("e"))
	draft := m.item.Source + "\nLocal edit\n"
	m.editor.SetValue(draft)
	drivePresentation(t, m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if !m.editing || m.pending || !strings.Contains(m.activity.View(), "changed since it was loaded") {
		t.Fatalf("save error state: editing %t pending %t activity %q", m.editing, m.pending, m.activity.View())
	}
	if m.editor.Value() != draft {
		t.Fatal("save failure lost the draft")
	}
	if strings.Contains(storedPresentation(t, path).Source, "Local edit") {
		t.Fatal("external edit was overwritten")
	}
}

func TestPresentationLoadErrorsAndStaleResults(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.path = filepath.Join(t.TempDir(), "missing.md")
	drivePresentation(t, m, sheetKey("r"))
	if !strings.Contains(m.activity.View(), "Load failed: presentation not found") {
		t.Fatalf("missing load error = %q", m.activity.View())
	}
	cmd := m.load()
	drivePresentation(t, m, sheetKey("esc"))
	if m.pending || !strings.Contains(m.activity.View(), "Cancelled") {
		t.Fatalf("cancel state: pending %t activity %q", m.pending, m.activity.View())
	}
	before := m.item
	drivePresentation(t, m, firstCmdMsg(cmd))
	if !presentation.Equal(before, m.item) || !strings.Contains(m.activity.View(), "Cancelled") {
		t.Fatal("stale load result was applied")
	}
	drivePresentation(t, m, presentationSavedMsg{seq: m.seq, err: context.Canceled})
	if m.errMessage != "" {
		t.Fatalf("cancelled save error shown: %q", m.errMessage)
	}
	m.pending = true
	drivePresentation(t, m, presentationHistoryMsg{seq: m.seq, err: errors.New("boom")})
	if !strings.Contains(m.activity.View(), "History failed: boom") {
		t.Fatalf("history error = %q", m.activity.View())
	}
}

func TestPageForSourceLineAndSlideSourceLine(t *testing.T) {
	source := "# Presentation Title\n\nIntro text\n\n```markdown\n## Code block slide header inside fence\n```\n\n## Slide 1\nSlide 1 content\n\n## Slide 2\n~~~\n## Fence slide 2\n~~~\nSlide 2 content\n"

	if got := slideSourceLine(source, 0); got != 0 {
		t.Errorf("slideSourceLine(page 0) = %d, want 0", got)
	}
	if got := slideSourceLine(source, 1); got != 8 {
		t.Errorf("slideSourceLine(page 1) = %d, want 8", got)
	}
	if got := slideSourceLine(source, 2); got != 11 {
		t.Errorf("slideSourceLine(page 2) = %d, want 11", got)
	}
	if got := slideSourceLine(source, 99); got != 0 {
		t.Errorf("slideSourceLine(page 99) = %d, want 0", got)
	}

	tests := []struct {
		line int
		want int
	}{
		{-1, 0},
		{0, 0},
		{5, 0},
		{7, 0},
		{8, 1},
		{10, 1},
		{11, 2},
		{14, 2},
		{100, 2},
	}

	for _, tt := range tests {
		if got := pageForSourceLine(source, tt.line); got != tt.want {
			t.Errorf("pageForSourceLine(line %d) = %d, want %d", tt.line, got, tt.want)
		}
	}

	if got := slideSourceLine("", 0); got != 0 {
		t.Errorf("slideSourceLine(\"\", 0) = %d, want 0", got)
	}
	if got := pageForSourceLine("", 0); got != 0 {
		t.Errorf("pageForSourceLine(\"\", 0) = %d, want 0", got)
	}
	if got := pageForSourceLine("", 5); got != 0 {
		t.Errorf("pageForSourceLine(\"\", 5) = %d, want 0", got)
	}
}

func TestPageForSourceLineAndSlideSourceLineTrailingNewlines(t *testing.T) {
	source := "line 1\n## Slide 1\n"
	if got := slideSourceLine(source, 1); got != 1 {
		t.Errorf("slideSourceLine = %d, want 1", got)
	}

	if got := pageForSourceLine(source, 0); got != 0 {
		t.Errorf("pageForSourceLine(line 0) = %d, want 0", got)
	}
	if got := pageForSourceLine(source, 1); got != 1 {
		t.Errorf("pageForSourceLine(line 1) = %d, want 1", got)
	}
	if got := pageForSourceLine(source, 2); got != 1 {
		t.Errorf("pageForSourceLine(line 2) = %d, want 1", got)
	}

	multiline := "line 1\nline 2\n## Slide 1\n"
	splitLines := strings.Split(multiline, "\n")
	for i := range splitLines {
		want := 0
		if i >= 2 {
			want = 1
		}
		if got := pageForSourceLine(multiline, i); got != want {
			t.Errorf("pageForSourceLine(multiline, line %d) = %d, want %d", i, got, want)
		}
	}
}

func TestPresentationView(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	t.Run("Terminal small size boundary", func(t *testing.T) {
		service := presentation.NewService(newTestRepository(t), 10)
		m := newPresentationModel(service, "deck.md", Theme{})

		m.width, m.height = 19, 30
		if got := m.View().Content; got != "Terminal too small. Press q to quit." {
			t.Fatalf("small width view = %q, want 'Terminal too small. Press q to quit.'", got)
		}

		m.width, m.height = 80, 4
		if got := m.View().Content; got != "Terminal too small. Press q to quit." {
			t.Fatalf("small height view = %q, want 'Terminal too small. Press q to quit.'", got)
		}

		// Minimum required dimensions: width 20, height 5
		m.width, m.height = 20, 5
		if got := m.View().Content; got == "Terminal too small. Press q to quit." {
			t.Fatalf("min size (20x5) view gave terminal too small message")
		}
	})

	t.Run("Unloaded model states", func(t *testing.T) {
		service := presentation.NewService(newTestRepository(t), 10)
		m := newPresentationModel(service, "deck.md", Theme{})
		m.width, m.height = 80, 20

		view := m.View().Content
		if !strings.Contains(view, "Presentation") || !strings.Contains(view, "deck.md") || !strings.Contains(view, "r reload") {
			t.Fatalf("unloaded view missing expected strings:\n%s", view)
		}

		m.errMessage = "Failed to load"
		view = m.View().Content
		if !strings.Contains(view, "Error: Failed to load") {
			t.Fatalf("unloaded view missing error message:\n%s", view)
		}

		mNoPath := newPresentationModel(service, "", Theme{})
		mNoPath.width, mNoPath.height = 80, 20
		if viewNoPath := mNoPath.View().Content; !strings.HasPrefix(viewNoPath, "Presentation  ·  Edit [Preview]") {
			t.Fatalf("unloaded model without path view wrong:\n%s", viewNoPath)
		}
	})

	t.Run("Loaded browse mode title and slide pages", func(t *testing.T) {
		m, _, _ := newPresentationTestModel(t)
		m.width, m.height = 80, 20

		// Title page (page 0)
		view := m.View().Content
		slideCount := len(m.deck.Slides)
		wantTitleCounter := fmt.Sprintf("Slide 0/%d", slideCount)
		wantTitleStatus := "Ready"
		if !strings.Contains(view, wantTitleCounter) || !strings.Contains(view, wantTitleStatus) {
			t.Fatalf("title page status missing expected strings:\n%s", view)
		}
		if !strings.Contains(view, m.deck.Title) {
			t.Fatalf("title page missing presentation title:\n%s", view)
		}

		// Navigate to Slide 1
		drivePresentation(t, m, sheetKey("right"))
		view = m.View().Content
		wantSlideCounter := fmt.Sprintf("Slide 1/%d", slideCount)
		wantSlideStatus := "Ready"
		if !strings.Contains(view, wantSlideCounter) || !strings.Contains(view, wantSlideStatus) {
			t.Fatalf("slide 1 status missing expected strings:\n%s", view)
		}
		if !strings.Contains(view, m.deck.Slides[0].Title) {
			t.Fatalf("slide 1 missing slide title:\n%s", view)
		}
	})

	t.Run("Speaker notes rendering", func(t *testing.T) {
		previous := terminalColorProfile
		terminalColorProfile = colorprofile.TrueColor
		t.Cleanup(func() { terminalColorProfile = previous })
		m, _, _ := newPresentationTestModel(t)
		m.width, m.height = 80, 20

		// Set slide source with one slide having notes and another with empty notes
		src := "# Title\n\n## Slide With Notes\nBody 1\n\n: Some speaker notes\n\n## Slide Empty Notes\nBody 2\n"
		m.setItem(presentation.Presentation{Source: src})

		// Slide 1 with notes
		m.goToPage(1)
		m.showNotes = true
		view := m.View().Content
		if !strings.Contains(ansi.Strip(view), "── Speaker notes ──") || !strings.Contains(ansi.Strip(view), "Some speaker notes") {
			t.Fatalf("slide 1 notes not rendered:\n%s", view)
		}

		// Slide 2 with empty notes
		m.goToPage(2)
		view = m.View().Content
		if !strings.Contains(ansi.Strip(view), "── Speaker notes ──") || !strings.Contains(ansi.Strip(view), "(none)") {
			t.Fatalf("slide 2 empty notes not rendered as '(none)':\n%s", view)
		}
	})

	t.Run("Status bar precedence and scroll windowing", func(t *testing.T) {
		m, _, _ := newPresentationTestModel(t)
		m.width, m.height = 80, 10 // small height to test scrolling

		m.goToPage(1)
		viewInitial := m.View().Content

		// Scrolling down alters content pane view
		drivePresentation(t, m, sheetKey("down"))
		viewScrolled := m.View().Content
		if viewScrolled == viewInitial {
			t.Fatalf("scrolling down did not change view output")
		}

		// Custom status overrides default status
		m.status = "Saved successfully"
		viewStatus := m.View().Content
		if !strings.Contains(viewStatus, "Saved successfully") {
			t.Fatalf("custom status did not override default status:\n%s", viewStatus)
		}

		// Error message overrides custom status
		m.errMessage = "Critical operation error"
		viewErr := m.View().Content
		if !strings.Contains(viewErr, "Error: Critical operation error") {
			t.Fatalf("error message did not override custom status:\n%s", viewErr)
		}
	})

	t.Run("Edit mode rendering", func(t *testing.T) {
		m, _, _ := newPresentationTestModel(t)
		m.width, m.height = 80, 20

		drivePresentation(t, m, sheetKey("e"))
		if !m.editing {
			t.Fatal("failed to enter edit mode")
		}

		view := m.View().Content
		if !strings.Contains(view, "Line ") {
			t.Fatalf("edit mode frame missing line counter:\n%s", view)
		}
		if !strings.Contains(view, "Ctrl+S save") {
			t.Fatalf("edit mode help text missing:\n%s", view)
		}
	})
}

func TestPresentationViewSmallTerminal(t *testing.T) {
	service := presentation.NewService(newTestRepository(t), 10)
	m := newPresentationModel(service, "deck.md", Theme{})

	m.width, m.height = 19, 30
	if got := m.View().Content; got != "Terminal too small. Press q to quit." {
		t.Fatalf("small width view = %q, want 'Terminal too small. Press q to quit.'", got)
	}

	m.width, m.height = 80, 4
	if got := m.View().Content; got != "Terminal too small. Press q to quit." {
		t.Fatalf("small height view = %q, want 'Terminal too small. Press q to quit.'", got)
	}
}

func TestPresentationViewUnloadedAndErrorStates(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	service := presentation.NewService(newTestRepository(t), 10)
	m := newPresentationModel(service, "deck.md", Theme{})
	m.width, m.height = 80, 20

	view := m.View().Content
	if !strings.Contains(view, "Presentation") || !strings.Contains(view, "deck.md") || !strings.Contains(view, "r reload") {
		t.Fatalf("unloaded view missing expected strings:\n%s", view)
	}

	m.errMessage = "Failed to load"
	view = m.View().Content
	if !strings.Contains(view, "Error: Failed to load") {
		t.Fatalf("unloaded view missing error message:\n%s", view)
	}

	// Model without path
	mNoPath := newPresentationModel(service, "", Theme{})
	mNoPath.width, mNoPath.height = 80, 20
	if viewNoPath := mNoPath.View().Content; !strings.HasPrefix(viewNoPath, "Presentation  ·  Edit [Preview]") {
		t.Fatalf("unloaded model without path view wrong:\n%s", viewNoPath)
	}
}

func TestPresentationViewEditMode(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("e"))
	if !m.editing {
		t.Fatal("expected model to be in editing mode")
	}

	view := m.View().Content
	if !strings.Contains(view, "Line ") {
		t.Fatalf("edit mode frame missing line counter:\n%s", view)
	}
	if !strings.Contains(view, "Ctrl+S save") || !strings.Contains(view, "F5 Preview") || !strings.Contains(view, "F1 help") {
		t.Fatalf("edit mode help text missing:\n%s", view)
	}
}

func TestPresentationViewBrowseModeAndScrolling(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.width, m.height = 80, 10 // small height so visibleLines is small

	// Title page (page 0)
	view := m.View().Content
	slideCount := len(m.deck.Slides)
	wantTitleCounter := fmt.Sprintf("Slide 0/%d", slideCount)
	wantTitleStatus := "Ready"
	if !strings.Contains(view, wantTitleCounter) || !strings.Contains(view, wantTitleStatus) {
		t.Fatalf("title page status missing expected strings:\n%s", view)
	}

	// Go to Slide 1
	drivePresentation(t, m, sheetKey("right"))
	view = m.View().Content
	wantSlideCounter := fmt.Sprintf("Slide 1/%d", slideCount)
	wantSlideStatus := "Ready"
	if !strings.Contains(view, wantSlideCounter) || !strings.Contains(view, wantSlideStatus) {
		t.Fatalf("slide 1 status missing expected strings:\n%s", view)
	}

	// Scroll down
	drivePresentation(t, m, sheetKey("down"))
	viewScrolled := m.View().Content
	if viewScrolled == view {
		t.Fatalf("scrolling down did not alter View() output")
	}

	// Custom status overrides default slide status
	m.status = "Saved"
	if view := m.View().Content; !strings.Contains(view, "Saved") {
		t.Fatalf("custom status 'Saved' not displayed properly:\n%s", view)
	}

	// Error message overrides status
	m.errMessage = "Something went wrong"
	if view := m.View().Content; !strings.Contains(view, "Error: Something went wrong") {
		t.Fatalf("error message not displayed properly in view:\n%s", view)
	}
}

func TestPresentationUpdateMouseAndGenericMessages(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)

	// In browse mode: MouseMsg and generic msg return (m, nil)
	mouseMsg := mouseEvent{X: 10, Y: 10, Action: mousePress, Button: mouseLeft}
	updatedModel, cmd := m.Update(mouseMsg)
	if updatedModel != m || cmd != nil {
		t.Fatalf("browse mode MouseMsg returned model %v, cmd %v", updatedModel, cmd)
	}

	type dummyMsg struct{}
	updatedModel, cmd = m.Update(dummyMsg{})
	if updatedModel != m || cmd != nil {
		t.Fatalf("browse mode generic msg returned model %v, cmd %v", updatedModel, cmd)
	}

	// In edit mode: MouseMsg and generic msg are forwarded to m.editor
	drivePresentation(t, m, sheetKey("e"))
	if !m.editing {
		t.Fatal("e did not enter edit mode")
	}

	updatedModel, _ = m.Update(mouseMsg)
	if updatedModel != m {
		t.Fatal("edit mode MouseMsg did not return model")
	}

	updatedModel, _ = m.Update(dummyMsg{})
	if updatedModel != m {
		t.Fatal("edit mode generic msg did not return model")
	}
}

func TestPresentationUpdateStaleAndPendingOperations(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)

	// Stale presentationSavedMsg and presentationHistoryMsg (msg.seq != m.seq)
	m.seq = 5
	updatedModel, cmd := m.Update(presentationSavedMsg{seq: 1, err: nil})
	if updatedModel != m || cmd != nil {
		t.Fatalf("stale presentationSavedMsg returned model %v, cmd %v", updatedModel, cmd)
	}

	updatedModel, cmd = m.Update(presentationHistoryMsg{seq: 1, err: nil})
	if updatedModel != m || cmd != nil {
		t.Fatalf("stale presentationHistoryMsg returned model %v, cmd %v", updatedModel, cmd)
	}

	// Pending state in browse mode: key press sets "Working… (esc cancels)"
	m.pending = true
	m.Update(sheetKey("x"))
	if m.status != "Working… (esc cancels)" {
		t.Fatalf("status = %q, want 'Working… (esc cancels)'", m.status)
	}
	m.cancelPending()

	// Pending state in edit mode: esc cancels, other key shows "Saving… (esc cancels)"
	drivePresentation(t, m, sheetKey("e"))
	m.pending = true
	m.Update(sheetKey("x"))
	if m.status != "Saving… (esc cancels)" {
		t.Fatalf("status = %q, want 'Saving… (esc cancels)'", m.status)
	}

	m.Update(sheetKey("esc"))
	if m.pending || !strings.Contains(m.activity.View(), "Save cancelled") {
		t.Fatalf("after esc while pending in edit mode: pending %t, activity %q", m.pending, m.activity.View())
	}
}

func TestPresentationUpdateEditKeysAndSelection(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	drivePresentation(t, m, sheetKey("e"))

	// Ctrl+C with active selection forwards to editor instead of quitting
	m.editor.Selection.Anchor = m.editor.Cursor
	m.editor.Selection.Active = true
	msg := drivePresentation(t, m, sheetKey("ctrl+c"))
	if _, quit := msg.(tea.QuitMsg); quit {
		t.Fatal("ctrl+c with active selection quit the app")
	}

	// Ctrl+Y and Ctrl+Shift+Z when editor can redo
	m.editor.Selection.Active = false
	drivePresentation(t, m, sheetKey("a"))
	m.editor.Undo()
	drivePresentation(t, m, sheetKey("ctrl+y"))
	if !strings.Contains(m.editor.Value(), "a") {
		t.Fatalf("after ctrl+y redo: source = %q", m.editor.Value())
	}
	m.editor.Undo()
	drivePresentation(t, m, sheetKey("ctrl+shift+z"))
	if !strings.Contains(m.editor.Value(), "a") {
		t.Fatalf("after ctrl+shift+z redo: source = %q", m.editor.Value())
	}

	// Ctrl+Z / Ctrl+R when editor cannot undo/redo triggers backend service history
	m.editor.SetValue(m.item.Source) // Fresh editor state with empty undo/redo stacks
	m.Update(sheetKey("ctrl+z"))
	if !m.pending {
		t.Fatal("ctrl+z when editor cannot undo did not trigger service undo")
	}
	m.cancelPending()

	m.Update(sheetKey("ctrl+r"))
	if !m.pending {
		t.Fatal("ctrl+r when editor cannot redo did not trigger service redo")
	}
	m.cancelPending()
}

func TestPresentationUpdateBrowseKeysAndNavigation(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)

	// Test key aliases in browse mode: 'n' / 'p', 'j' / 'k', 'g' / 'G', pgup / pgdown
	drivePresentation(t, m, sheetKey("n"))
	if m.page != 1 {
		t.Fatalf("after 'n': page = %d, want 1", m.page)
	}
	drivePresentation(t, m, sheetKey("p"))
	if m.page != 0 {
		t.Fatalf("after 'p': page = %d, want 0", m.page)
	}

	drivePresentation(t, m, sheetKey("n")) // go to slide 1
	m.height = 6                           // reduce height so visibleLines() = 1 and scroll limit > 0
	drivePresentation(t, m, sheetKey("j"))
	if m.scroll == 0 {
		t.Fatalf("after 'j': scroll = %d, want > 0", m.scroll)
	}
	drivePresentation(t, m, sheetKey("k"))
	if m.scroll != 0 {
		t.Fatalf("after 'k': scroll = %d, want 0", m.scroll)
	}
	m.height = 30 // restore height

	drivePresentation(t, m, sheetKey("G"))
	if m.page != len(m.deck.Slides) {
		t.Fatalf("after 'G': page = %d, want %d", m.page, len(m.deck.Slides))
	}
	drivePresentation(t, m, sheetKey("g"))
	if m.page != 0 {
		t.Fatalf("after 'g': page = %d, want 0", m.page)
	}

	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.page != 1 {
		t.Fatalf("after pgdown: page = %d, want 1", m.page)
	}
	drivePresentation(t, m, tea.KeyPressMsg{Code: tea.KeyPgUp})
	if m.page != 0 {
		t.Fatalf("after pgup: page = %d, want 0", m.page)
	}

	// Redo key aliases in browse mode: ctrl+y and ctrl+shift+z
	m.Update(sheetKey("ctrl+y"))
	if !m.pending {
		t.Fatal("ctrl+y in browse mode did not trigger redo")
	}
	m.cancelPending()

	m.Update(sheetKey("ctrl+shift+z"))
	if !m.pending {
		t.Fatal("ctrl+shift+z in browse mode did not trigger redo")
	}
	m.cancelPending()

	// Keys when !m.loaded (other than 'r', 'esc', 'q', 'ctrl+c') are ignored
	m.loaded = false
	drivePresentation(t, m, sheetKey("n"))
	if m.page != 0 {
		t.Fatalf("key press when !m.loaded modified state: page = %d", m.page)
	}
}

func TestPresentationUpdateMessageHandlers(t *testing.T) {
	m, service, _ := newPresentationTestModel(t)

	t.Run("WindowSizeMsg", func(t *testing.T) {
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 25})
		if m.width != 80 || m.height != 25 {
			t.Fatalf("width = %d, height = %d, want 80, 25", m.width, m.height)
		}
		if gotW := m.editor.Width; gotW != 76 {
			t.Fatalf("editor width = %d, want 76", gotW)
		}
		if gotH := m.editor.Height; gotH != 20 {
			t.Fatalf("editor height = %d, want 20", gotH)
		}

		// Small window dimensions to test max(1, ...)
		m.Update(tea.WindowSizeMsg{Width: 2, Height: 2})
		if gotW := m.editor.Width; gotW != 1 {
			t.Fatalf("small window editor width = %d, want 1", gotW)
		}
		if gotH := m.editor.Height; gotH != 1 {
			t.Fatalf("small window editor height = %d, want 1", gotH)
		}
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 25})
	})

	t.Run("presentationLoadedMsg", func(t *testing.T) {
		// Stale sequence
		seq := m.seq
		staleSeq := seq - 1
		m.loadedStatus = ""
		m.Update(presentationLoadedMsg{seq: staleSeq, item: presentation.Presentation{Source: "# Stale"}})
		if m.item.Source == "# Stale" {
			t.Fatal("stale presentationLoadedMsg updated item source")
		}

		// Valid sequence with error
		m.seq++
		currSeq := m.seq
		m.Update(presentationLoadedMsg{seq: currSeq, err: errors.New("load error")})
		if !strings.Contains(m.activity.View(), "Load failed: load error") {
			t.Fatalf("activity = %q, want containing 'Load failed: load error'", m.activity.View())
		}

		// Valid sequence without error
		validItem := presentation.Presentation{Source: "# Loaded Title\n\n## Slide 1\nContent"}
		m.seq++
		currSeq = m.seq
		m.loadedStatus = "Loaded status test"
		m.Update(presentationLoadedMsg{seq: currSeq, item: validItem})
		if m.item.Source != validItem.Source || !strings.Contains(m.activity.View(), "Loaded status test") {
			t.Fatalf("item.Source = %q, activity = %q", m.item.Source, m.activity.View())
		}
	})

	t.Run("presentationSavedMsg", func(t *testing.T) {
		// Stale sequence
		m.editing = true
		currSeq := m.seq
		m.Update(presentationSavedMsg{seq: currSeq - 1, item: presentation.Presentation{Source: "# Stale"}})
		if !m.editing {
			t.Fatal("stale presentationSavedMsg exited edit mode")
		}

		// Valid sequence with error
		m.Update(presentationSavedMsg{seq: currSeq, err: errors.New("save error")})
		if !m.editing {
			t.Fatal("presentationSavedMsg with error exited edit mode")
		}
		if !strings.Contains(m.activity.View(), "Save failed: save error") {
			t.Fatalf("activity = %q, want containing 'Save failed: save error'", m.activity.View())
		}

		// Valid sequence without error
		validItem := presentation.Presentation{Source: "# Saved Title\n\n## Slide 1\nContent"}
		m.seq++
		currSeq = m.seq
		m.Update(presentationSavedMsg{seq: currSeq, item: validItem})
		if m.editing {
			t.Fatal("presentationSavedMsg without error did not exit edit mode")
		}
		if !strings.Contains(m.activity.View(), "Saved") || m.item.Source != validItem.Source {
			t.Fatalf("activity = %q, item.Source = %q", m.activity.View(), m.item.Source)
		}
	})

	t.Run("presentationHistoryMsg", func(t *testing.T) {
		// Stale sequence
		currSeq := m.seq
		m.Update(presentationHistoryMsg{seq: currSeq - 1, description: "Stale history"})
		if m.loadedStatus == "Stale history" {
			t.Fatal("stale presentationHistoryMsg updated loadedStatus")
		}

		// Valid sequence with error
		m.Update(presentationHistoryMsg{seq: currSeq, err: errors.New("history error")})
		if !strings.Contains(m.activity.View(), "History failed: history error") {
			t.Fatalf("activity = %q, want containing 'History failed: history error'", m.activity.View())
		}

		// Valid sequence without error
		m.seq++
		currSeq = m.seq
		_, cmd := m.Update(presentationHistoryMsg{seq: currSeq, description: "Undid action"})
		if cmd == nil {
			t.Fatal("presentationHistoryMsg without error returned nil cmd")
		}
		if m.loadedStatus != "Undid action" {
			t.Fatalf("loadedStatus = %q, want 'Undid action'", m.loadedStatus)
		}
		m.cancelPending()
	})

	t.Run("MouseMsg edge cases", func(t *testing.T) {
		// Browse mode mouse message is no-op
		m.editing = false
		mouseMsg := mouseEvent{X: 10, Y: 10, Action: mousePress, Button: mouseLeft}
		retModel, cmd := m.Update(mouseMsg)
		if retModel != m || cmd != nil {
			t.Fatalf("browse mode MouseMsg returned model %v, cmd %v", retModel, cmd)
		}

		// Edit mode while pending is no-op
		m.editing = true
		m.pending = true
		retModel, cmd = m.Update(mouseMsg)
		if retModel != m || cmd != nil {
			t.Fatalf("pending edit mode MouseMsg returned model %v, cmd %v", retModel, cmd)
		}

		// Edit mode while not pending adjusts coordinates (X-2, Y-2) and updates editor
		m.pending = false
		retModel, _ = m.Update(mouseMsg)
		if retModel != m {
			t.Fatalf("edit mode MouseMsg returned model %v", retModel)
		}
		m.editing = false
	})

	t.Run("Fallback generic message", func(t *testing.T) {
		type customMsg struct{}

		// Browse mode fallback
		m.editing = false
		retModel, cmd := m.Update(customMsg{})
		if retModel != m || cmd != nil {
			t.Fatalf("browse mode customMsg returned model %v, cmd %v", retModel, cmd)
		}

		// Edit mode fallback
		m.editing = true
		retModel, _ = m.Update(customMsg{})
		if retModel != m {
			t.Fatalf("edit mode customMsg returned model %v", retModel)
		}
		m.editing = false
	})

	_ = service
}

func TestPresentationFencedCodeBlocksAndEmptyNotes(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)

	// Source with fenced code blocks containing headings and slide with empty speaker notes
	sourceWithFence := "# Fenced Title\n\n```\n# Code Heading inside backtick fence\n## Code Slide Heading inside backtick fence\n```\n\n~~~\n# Code Heading inside tilde fence\n## Code Slide Heading inside tilde fence\n~~~\n\n## Real Slide 1\n\nBody of slide 1\n\n<!-- parchment-notes\n-->\n"
	m.setItem(presentation.Presentation{Source: sourceWithFence})

	if m.pageCount() != 2 {
		t.Fatalf("pageCount = %d, want 2 (fenced headings should be ignored)", m.pageCount())
	}

	line := slideSourceLine(sourceWithFence, 1)
	if line <= 0 {
		t.Fatalf("slideSourceLine for slide 1 = %d, want > 0", line)
	}

	page := pageForSourceLine(sourceWithFence, line)
	if page != 1 {
		t.Fatalf("pageForSourceLine = %d, want 1", page)
	}

	// Toggle speaker notes on slide with empty notes
	drivePresentation(t, m, sheetKey("n"))
	drivePresentation(t, m, sheetKey("s"))
	view := m.View().Content
	if !strings.Contains(view, "(none)") {
		t.Fatalf("empty speaker notes did not render '(none)':\n%s", view)
	}
}

func TestPresentationUpdateEscWhilePendingInBrowseMode(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.editing = false
	m.pending = true
	m.seq = 10

	_, cmd := m.Update(sheetKey("esc"))
	if cmd != nil {
		t.Fatalf("expected nil cmd when esc pressed while pending in browse mode, got %v", cmd)
	}
	if m.pending {
		t.Fatal("expected pending to be false after esc in browse mode")
	}
	if !strings.Contains(m.activity.View(), "Cancelled") {
		t.Fatalf("activity = %q, want 'Cancelled'", m.activity.View())
	}

	// 'q' in browse mode quits
	m.pending = true
	_, cmd = m.Update(sheetKey("q"))
	if cmd == nil {
		t.Fatal("expected quit cmd for 'q' in browse mode")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected tea.QuitMsg for 'q' in browse mode")
	}
	if m.pending {
		t.Fatal("expected pending to be false after quit in browse mode")
	}

	// 'ctrl+c' in browse mode quits
	m.pending = true
	_, cmd = m.Update(sheetKey("ctrl+c"))
	if cmd == nil {
		t.Fatal("expected quit cmd for 'ctrl+c' in browse mode")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected tea.QuitMsg for 'ctrl+c' in browse mode")
	}

	// 'ctrl+c' in edit mode without active selection goes through Close
	// confirmation when the draft is dirty.
	m.editing, m.editLoaded = true, true
	m.editor.SetValue(m.item.Source)
	m.pending = true
	_, cmd = m.Update(sheetKey("ctrl+c"))
	if cmd != nil || !m.discardWarning {
		t.Fatalf("expected close confirmation for dirty 'ctrl+c' in edit mode: cmd=%v warning=%v", cmd, m.discardWarning)
	}
	_, cmd = m.Update(sheetKey("ctrl+c"))
	if cmd == nil {
		t.Fatal("expected quit cmd for second 'ctrl+c' in edit mode")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected tea.QuitMsg for second 'ctrl+c' in edit mode")
	}
}

func TestPresentationSetItemInvalidSource(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	invalidItem := presentation.Presentation{Source: "invalid source without title"}
	m.setItem(invalidItem)

	if !strings.Contains(m.errMessage, "Invalid presentation:") {
		t.Fatalf("errMessage = %q, want containing 'Invalid presentation:'", m.errMessage)
	}
}

func TestPresentationMoveEditorToLineEmptyEditor(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)
	m.editor.Lines = nil
	m.moveEditorToLine(5)

	if m.editor.Cursor.Line != 0 {
		t.Fatalf("cursor line = %d, want 0 when editor lines are empty", m.editor.Cursor.Line)
	}
}

func TestPresentationSetErrorVariants(t *testing.T) {
	m, _, _ := newPresentationTestModel(t)

	// ErrNotFound
	m.setError("Load failed", presentation.ErrNotFound)
	if !strings.Contains(m.activity.View(), "Load failed: presentation not found") || m.status != "" {
		t.Fatalf("ErrNotFound state: status=%q, activity=%q", m.status, m.activity.View())
	}

	// context.Canceled
	m.setError("Save failed", context.Canceled)
	if !strings.Contains(m.activity.View(), "Cancelled") || m.errMessage != "" {
		t.Fatalf("Canceled state: activity=%q, errMessage=%q", m.activity.View(), m.errMessage)
	}

	// Generic error
	m.setError("Action failed", errors.New("network failure"))
	if !strings.Contains(m.activity.View(), "Action failed: network failure") || m.status != "" {
		t.Fatalf("Generic error state: status=%q, activity=%q", m.status, m.activity.View())
	}
}

func TestPresentationAutosaveAndRecoveryLifecycle(t *testing.T) {
	repo := newTestRepository(t)
	service := presentation.NewService(repo, 10)
	sample, err := os.ReadFile("../../examples/presentation.md")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "deck.md")
	if err := os.WriteFile(path, sample, 0o600); err != nil {
		t.Fatal(err)
	}

	m := newPresentationModel(service, path, Theme{})
	m.recoveryStore = repo
	drivePresentation(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	drivePresentation(t, m, firstCmdMsg(m.Init()))

	// Initially not editing, not dirty
	if m.dirty() {
		t.Fatal("expected dirty = false initially")
	}

	// Begin edit
	m.beginEdit()
	if !m.editing {
		t.Fatal("expected editing = true")
	}
	if m.dirty() {
		t.Fatal("expected dirty = false before changes")
	}

	// Modify editor content
	m.editor.InsertString("\n---\n\n## Extra Slide\n")
	if !m.dirty() {
		t.Fatal("expected dirty = true after change")
	}

	// Trigger autosave
	cmd := m.saveRecovery(m.autosaveSession)
	if cmd == nil {
		t.Fatal("expected non-nil cmd from saveRecovery")
	}
	msg := cmd()
	finMsg, ok := msg.(presentationAutosaveFinishedMsg)
	if !ok || finMsg.err != nil {
		t.Fatalf("unexpected autosave msg: %+v", msg)
	}
	m.Update(finMsg)
	if !m.draftStored {
		t.Fatal("expected draftStored = true")
	}

	// Check recovery draft exists in repo
	draft, hasDraft, err := repo.LoadRecovery(context.Background(), path)
	if err != nil || !hasDraft {
		t.Fatalf("draft not saved in store: err=%v, hasDraft=%t", err, hasDraft)
	}
	if draft.Kind != string(artifact.PresentationKind) {
		t.Fatalf("draft kind = %q, want presentation", draft.Kind)
	}

	// Clean edits revert and autosave clears draft
	m.editor.Undo()
	if m.dirty() {
		t.Fatal("expected dirty = false after reverting")
	}
	cmdClear := m.saveRecovery(m.autosaveSession)
	if cmdClear == nil {
		t.Fatal("expected non-nil cmdClear")
	}
	finClear := cmdClear().(presentationAutosaveFinishedMsg)
	if !finClear.cleared {
		t.Fatal("expected cleared = true")
	}
	m.Update(finClear)
	if m.draftStored {
		t.Fatal("expected draftStored = false after clearing")
	}

	// Verify draft deleted from store
	_, hasDraft, err = repo.LoadRecovery(context.Background(), path)
	if err != nil || hasDraft {
		t.Fatalf("draft still in store after clear: err=%v, hasDraft=%t", err, hasDraft)
	}
}
