package tui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/spreadsheet"
	tuitheme "github.com/ramjac/parchment/internal/tui/theme"
)

func TestTUIRenderGoldens(t *testing.T) {
	previousProfile := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() {
		terminalColorProfile = previousProfile
	})

	darkTheme := config.Theme{Mode: "dark"}

	t.Run("note-editor", func(t *testing.T) {
		h := newHarness(t, artifact.NoteKind)
		saved, err := h.notes.Get(context.Background(), h.path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.notes.UpdateExpected(context.Background(), saved,
			"# A Short Note\n\nText with **emphasis** and `code`.\n"); err != nil {
			t.Fatal(err)
		}
		h.openWithTheme(artifact.NoteKind, false, darkTheme)
		prepareGoldenView(h, 80, 24)
		assertTUIViewGolden(t, "note-editor", h.m.View().Content, 80, 24)
	})

	t.Run("note-preview", func(t *testing.T) {
		h := newHarness(t, artifact.NoteKind)
		saved, err := h.notes.Get(context.Background(), h.path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.notes.UpdateExpected(context.Background(), saved,
			"# A Short Note\n\nText with **emphasis** and `code`.\n\n[Reference](https://example.com)\n\n![Diagram](diagram.png)\n\n- A useful item\n"); err != nil {
			t.Fatal(err)
		}
		h.openWithTheme(artifact.NoteKind, false, darkTheme)
		h.key("f5")
		prepareGoldenView(h, 80, 24)
		assertTUIViewGolden(t, "note-preview", h.m.View().Content, 80, 24)
	})

	t.Run("document-reader", func(t *testing.T) {
		h := newHarness(t, "")
		body := "# Getting Started\n\nA paragraph with **emphasis**, a [link](https://example.com), and `code`.\n\n> A quoted thought.\n\n## Next Steps\n\n- One\n- Two\n\n```go\nfmt.Println(\"ordinary code\")\n```\n\n```parchment-example\nhidden payload\n```\n"
		if _, err := h.docs.Create(context.Background(), h.path, document.Draft{Body: body}); err != nil {
			t.Fatal(err)
		}
		h.openWithTheme(artifact.DocumentKind, false, darkTheme)
		h.key("f5")
		assertRenderedDocumentMarkdown(t, []document.Page{{Lines: h.m.documents.readerLines}})
		prepareGoldenView(h, 120, 40)
		assertTUIViewGolden(t, "document-reader", h.m.View().Content, 120, 40)
	})

	for _, mode := range []string{"editor", "reader", "preview", "small-reader"} {
		t.Run("document-image-"+mode, func(t *testing.T) {
			documentImageEnv(t, "")
			img := documentTestImage(t)
			h := newHarness(t, "")
			body := "# Illustrated Document\n\n![Color diagram](" + img.Name + ")\n\n[Continue](#next)\n\n## Next\n\nText after the diagram."
			if _, err := h.docs.Create(context.Background(), h.path, document.Draft{
				Body: body, Images: []artifact.Image{img},
			}); err != nil {
				t.Fatal(err)
			}
			h.openWithTheme(artifact.DocumentKind, false, darkTheme)
			width, height := 96, 30
			if mode == "small-reader" {
				width, height = 60, 16
			}
			prepareGoldenView(h, width, height)
			s := h.m.documents
			switch mode {
			case "editor":
				s.stopDocumentAutosave()
			case "preview":
				h.key("f5")
				h.key("p")
				_, row := firstDocumentImageRow(t, s, s.editPages)
				s.editPageLine = max(row-5, 0)
			default:
				h.key("f5")
				_, row := firstDocumentImageRow(t, s, []document.Page{{Lines: s.readerLines}})
				s.reader.SetYOffset(max(row-5, 0))
			}
			view := h.m.View().Content
			if mode == "preview" {
				if got := tuiScreenWidth(view); got != width {
					t.Fatalf("preview width = %d, want %d", got, width)
				}
				width = 0 // The print preview intentionally has no border.
			} else if mode == "editor" {
				view = strings.ReplaceAll(view, img.Name, "image-<hash>.png")
			}
			assertTUIViewGolden(t, "document-image-"+mode, view, width, height)
		})
	}

	t.Run("spreadsheet-grid", func(t *testing.T) {
		h := newHarness(t, artifact.SpreadsheetKind)
		h.openWithTheme(artifact.SpreadsheetKind, false, darkTheme)
		prepareGoldenView(h, 80, 24)
		assertTUIViewGolden(t, "spreadsheet-grid", h.m.View().Content, 80, 24)
	})

	t.Run("spreadsheet-spans", func(t *testing.T) {
		m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "A cell spanning columns"}, {}, {Value: "next"}}})
		m.path = "fixtures/example.md"
		m.theme = resolveTheme(darkTheme)
		if !m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
			return spreadsheet.SpanCellsInBook(book, "Sheet1", spreadsheet.CellSpan{FirstRow: 1, FirstColumn: 1, LastRow: 3, LastColumn: 2})
		}) {
			t.Fatal(m.errMessage)
		}
		driveSheet(t, m, tea.WindowSizeMsg{Width: 80, Height: 16})
		assertTUIViewGolden(t, "spreadsheet-span", m.View().Content, 80, 16)
		driveSheet(t, m, tea.WindowSizeMsg{Width: 30, Height: 10})
		m.rowOffset, m.columnOffset = 1, 1
		assertTUIViewGolden(t, "spreadsheet-span-small", m.View().Content, 30, 10)
	})

	t.Run("spreadsheet-chart-grid", func(t *testing.T) {
		m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "3"}}, {{Value: "4"}}})
		m.path = "fixtures/example.md"
		m.theme = resolveTheme(darkTheme)
		if !m.editWorkbook(func(book *spreadsheet.Spreadsheet) error {
			if err := spreadsheet.SpanCellsInBook(book, "Sheet1", spreadsheet.CellSpan{FirstRow: 1, FirstColumn: 3, LastRow: 8, LastColumn: 5}); err != nil {
				return err
			}
			_, err := spreadsheet.AddChartToBook(book, spreadsheet.Chart{
				ID: "chart-one", Title: "Sales", Type: "bar", Sheet: "Sheet1",
				PlaceSheet: "Sheet1", PlaceRow: 1, PlaceColumn: 3,
				FirstRow: 1, LastRow: 2, FirstColumn: 1, LastColumn: 1,
			})
			return err
		}) {
			t.Fatal(m.errMessage)
		}
		m.row, m.column = 0, 2
		driveSheet(t, m, tea.WindowSizeMsg{Width: 80, Height: 16})
		assertTUIViewGolden(t, "spreadsheet-chart-grid", m.View().Content, 80, 16)
		driveSheet(t, m, tea.WindowSizeMsg{Width: 30, Height: 10})
		m.rowOffset, m.columnOffset = 2, 3
		assertTUIViewGolden(t, "spreadsheet-chart-grid-clipped", m.View().Content, 30, 10)
	})

	t.Run("spreadsheet-chart-form", func(t *testing.T) {
		m, _, _, _ := newSheetModel(t, [][]spreadsheet.Cell{
			{{Value: "Month"}, {Value: "Sales"}},
			{{Value: "Jan"}, {Value: "2"}},
			{{Value: "Feb"}, {Value: "4"}},
		})
		m.path = "fixtures/example.md"
		m.theme = resolveTheme(darkTheme)
		driveSheet(t, m, tea.WindowSizeMsg{Width: 100, Height: 24})
		m.column = 2
		assertTUIViewGolden(t, "spreadsheet-chart-form-before", m.View().Content, 100, 24)
		driveSheet(t, m, sheetKey("g"))
		m.charts.fields[2].SetValue("A1:B3")
		for i := range m.charts.fields {
			setTextInputCursorStatic(&m.charts.fields[i])
		}
		for i := 0; i < 3; i++ {
			driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		}
		driveSheet(t, m, sheetKey("right"))
		driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		driveSheet(t, m, sheetKey("right"))
		assertTUIViewGolden(t, "spreadsheet-chart-form-after", m.View().Content, 100, 24)
		driveSheet(t, m, tea.WindowSizeMsg{Width: 35, Height: 12})
		assertTUIViewGolden(t, "spreadsheet-chart-form-small", m.View().Content, 35, 12)
	})

	t.Run("presentation", func(t *testing.T) {
		h := newHarness(t, artifact.PresentationKind)
		item, err := h.decks.Get(context.Background(), h.path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.decks.Update(context.Background(), item,
			"# A Short Deck\n\n## First Slide\n\nA paragraph with **emphasis** and `code`.\n"); err != nil {
			t.Fatal(err)
		}
		h.openWithTheme(artifact.PresentationKind, false, darkTheme)
		h.m.deck.goToPage(1)
		prepareGoldenView(h, 120, 40)
		assertTUIViewGolden(t, "presentation", h.m.View().Content, 120, 40)
	})

	t.Run("presentation-transition", func(t *testing.T) {
		h := newHarness(t, artifact.PresentationKind)
		item, err := h.decks.Get(context.Background(), h.path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.decks.Update(context.Background(), item,
			"# A Short Deck\n\n## First Slide\n\nA paragraph with **emphasis** and `code`.\n"); err != nil {
			t.Fatal(err)
		}
		h.openWithTheme(artifact.PresentationKind, false, darkTheme)
		prepareGoldenView(h, 120, 40)
		deck := h.m.deck
		_, _ = deck.Update(sheetKey("right"))
		for range 12 {
			_, _ = deck.Update(presentationTransitionTickMsg{generation: deck.generation})
		}
		assertTUIViewGolden(t, "presentation-transition", h.m.View().Content, 120, 40)
	})

	t.Run("presentation-image", func(t *testing.T) {
		t.Setenv("KITTY_WINDOW_ID", "")
		t.Setenv("TERM_PROGRAM", "")
		t.Setenv("LC_TERMINAL", "")
		t.Setenv("TERM", "dumb")
		h := newHarness(t, artifact.PresentationKind)
		h.openWithTheme(artifact.PresentationKind, false, darkTheme)
		var encoded bytes.Buffer
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				img.Set(x, y, color.RGBA{R: 220, G: 90, B: 150, A: 255})
			}
		}
		if err := png.Encode(&encoded, img); err != nil {
			t.Fatal(err)
		}
		embedded, err := artifact.NewImage(encoded.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		h.m.deck.setItem(presentation.Presentation{
			Source: "# A Short Deck\n\n## First Slide\n\nA diagram:\n\n.image " + embedded.Name + " 4 20",
			Images: []artifact.Image{embedded},
		})
		h.m.deck.goToPage(1)
		prepareGoldenView(h, 80, 24)
		assertTUIViewGolden(t, "presentation-image", h.m.View().Content, 80, 24)
	})

	t.Run("small-terminal", func(t *testing.T) {
		h := newHarness(t, artifact.NoteKind)
		prepareGoldenView(h, 80, 9)
		view := h.m.View().Content
		if !strings.Contains(view, "terminal too small") {
			t.Fatalf("small terminal did not show the size warning:\n%s", view)
		}
		assertTUIViewGolden(t, "small-terminal", view, 0, 0)
	})

	t.Run("note-discard-confirmation", func(t *testing.T) {
		h := newHarness(t, artifact.NoteKind)
		h.openWithTheme(artifact.NoteKind, false, darkTheme)
		h.typeText("unsaved content")
		h.key("esc")
		prepareGoldenView(h, 80, 24)
		assertTUIViewGolden(t, "note-discard-confirmation", h.m.View().Content, 0, 0)
	})

	t.Run("open-error", func(t *testing.T) {
		h := newHarness(t, artifact.NoteKind)
		h.openWithTheme(artifact.NoteKind, false, darkTheme)
		h.m.stage = stageFailed
		prepareGoldenView(h, 80, 24)
		assertTUIViewGolden(t, "open-error", h.m.View().Content, 0, 0)
	})
}

func TestMarkdownContentColors(t *testing.T) {
	previousProfile := terminalColorProfile
	t.Cleanup(func() { terminalColorProfile = previousProfile })

	for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI256, colorprofile.ANSI} {
		terminalColorProfile = profile
		for _, mode := range []string{"light", "dark"} {
			styles := tuitheme.Resolve(config.Theme{Mode: mode})
			for _, tt := range []struct {
				name, source, text string
				color              *string
			}{
				{"heading", "# Title", "Title", styles.Markdown.H1.Color},
				{"link", "[Reference](https://example.com)", "Reference", styles.Markdown.LinkText.Color},
				{"image", "![Diagram](diagram.png)", "Diagram", styles.Markdown.ImageText.Color},
				{"inline code", "`value`", "value", styles.Markdown.Code.Color},
				{"bullet", "- Item", "Item", styles.Markdown.Item.Color},
				{"number", "1. Item", "Item", styles.Markdown.Enumeration.Color},
			} {
				if tt.color == nil {
					t.Fatalf("%s has no semantic color", tt.name)
				}
				rendered := renderMarkdown(tt.source, 60, styles)
				expectedColor := glamourColorProfile(profile).FromColor(lipgloss.Color(*tt.color)).Sequence(false)
				colorParams := strings.TrimSuffix(strings.TrimPrefix(expectedColor, "\x1b["), "m")
				if colorParams == "" || !strings.Contains(rendered, colorParams) ||
					!strings.Contains(ansi.Strip(rendered), tt.text) {
					t.Errorf("%s, mode %s, profile %v: expected color %s and text %q in %q",
						tt.name, mode, profile, colorParams, tt.text, rendered)
				}
			}
		}
	}
}

func TestArtifactEditorsUseViewerMarkdownColors(t *testing.T) {
	previousProfile := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previousProfile })
	styles := tuitheme.Resolve(config.Theme{Mode: "dark", Primary: "#123456"})

	note := newNoteEditor(10, styles)
	document := newDocumentEditorState(10, styles)
	presentation := newPresentationModel(nil, "", styles)
	for _, tt := range []struct {
		name string
		set  func(string)
		view func() string
	}{
		{"note", note.bodyInput.SetValue, func() string { return note.bodyInput.View() }},
		{"document", document.body.SetValue, func() string { return document.body.View() }},
		{"presentation", presentation.editor.SetValue, func() string { return presentation.editor.View() }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.set("# Colored heading")
			// The cursor line keeps the viewer foreground under the
			// cursor-line background.
			want := styles.CursorLine.Foreground(lipgloss.Color(*styles.Markdown.H1.Color)).Render(" Colored heading")
			if view := tt.view(); !strings.Contains(view, want) {
				t.Fatalf("heading does not use viewer color: %q", view)
			}
		})
	}
}

func assertRenderedDocumentMarkdown(t *testing.T, pages []document.Page) {
	t.Helper()
	var rendered strings.Builder
	for _, page := range pages {
		for _, line := range page.Lines {
			rendered.WriteString(ansi.Strip(line))
			rendered.WriteByte('\n')
		}
	}
	text := rendered.String()
	for _, want := range []string{"◆ Getting Started", "emphasis", "A quoted thought.", "▌ Next Steps", "One", "fmt.Println(\"ordinary code\")"} {
		if !strings.Contains(text, want) {
			t.Errorf("rendered document is missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"## Next Steps", "**emphasis**", "> A quoted thought.", "```", "hidden payload"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("rendered document contains source markup %q:\n%s", unwanted, text)
		}
	}
}

func TestMarkdownHeadingsRemainDistinctWithoutColor(t *testing.T) {
	previousProfile := terminalColorProfile
	terminalColorProfile = colorprofile.Ascii
	t.Cleanup(func() {
		terminalColorProfile = previousProfile
	})

	rendered := renderMarkdown("# Title\n\n## Section\n\nBody text.", 40, tuitheme.Resolve(config.Theme{Mode: "dark"}))
	plain := ansi.Strip(rendered)
	if strings.Contains(rendered, "\x1b[38;") || strings.Contains(rendered, "\x1b[48;") ||
		!strings.Contains(plain, "◆ Title") ||
		!strings.Contains(plain, "▌ Section") {
		t.Fatalf("monochrome Markdown rendering lost hierarchy or emitted color: rendered=%q plain=%q", rendered, plain)
	}
}

func prepareGoldenView(h *harness, width, height int) {
	h.t.Helper()
	h.m.path = "fixtures/example.md"
	h.m.status, h.m.errMessage = "", ""
	if h.m.documents != nil {
		h.m.documents.path = h.m.path
		h.m.documents.status, h.m.documents.errMessage = "", ""
	}
	if h.m.sheet != nil {
		h.m.sheet.path = h.m.path
		h.m.sheet.status, h.m.sheet.errMessage, h.m.sheet.loadedStatus = "", "", ""
	}
	if h.m.deck != nil {
		h.m.deck.path = h.m.path
		h.m.deck.status, h.m.deck.errMessage, h.m.deck.loadedStatus = "", "", ""
	}
	h.send(tea.WindowSizeMsg{Width: width, Height: height})
}

func assertTUIViewGolden(t *testing.T, name, got string, width, height int) {
	t.Helper()
	gotWidth := tuiScreenWidth(got)
	if width > 0 && gotWidth != width {
		t.Fatalf("rendered width = %d, want %d", gotWidth, width)
	}
	gotHeight := strings.Count(ansi.Strip(got), "\n") + 1
	if height > 0 && gotHeight != height {
		t.Fatalf("rendered height = %d, want %d", gotHeight, height)
	}
	if width > 0 {
		plain := ansi.Strip(got)
		if !strings.Contains(plain, "┌") || !strings.Contains(plain, "└") {
			t.Fatal("bordered view is missing fixed top or bottom chrome")
		}
		if !strings.Contains(got, "\x1b[") {
			t.Fatal("forced truecolor rendering produced no ANSI styles")
		}
	}

	path := filepath.Join("testdata", name+".golden")
	if os.Getenv("UPDATE_TUI_GOLDENS") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s: %v (regenerate explicitly with UPDATE_TUI_GOLDENS=1)", path, err)
	}
	if !bytes.Equal(want, []byte(got)) {
		t.Fatalf("render differs from %s: %s (regenerate explicitly with UPDATE_TUI_GOLDENS=1)",
			path, firstGoldenDifference(want, []byte(got)))
	}
}

func firstGoldenDifference(want, got []byte) string {
	wantLines, gotLines := strings.Split(string(want), "\n"), strings.Split(string(got), "\n")
	for i := 0; i < max(len(wantLines), len(gotLines)); i++ {
		var wantLine, gotLine string
		if i < len(wantLines) {
			wantLine = wantLines[i]
		}
		if i < len(gotLines) {
			gotLine = gotLines[i]
		}
		if wantLine == gotLine {
			continue
		}
		wantText, gotText := ansi.Strip(wantLine), ansi.Strip(gotLine)
		if wantText == gotText {
			return fmt.Sprintf("ANSI styles differ on row %d (want %d bytes, got %d)", i+1, len(wantLine), len(gotLine))
		}
		return fmt.Sprintf("row %d differs: want %q; got %q", i+1, wantText, gotText)
	}
	return "contents differ"
}

func tuiScreenWidth(view string) int {
	width := 0
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		width = max(width, runewidth.StringWidth(line))
	}
	return width
}
