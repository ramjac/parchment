package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/tui/termimg"
)

type cancellingTestRenderer struct {
	cancel    context.CancelFunc
	textCalls *int
}

func (r cancellingTestRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindParagraph, func(_ util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			r.cancel()
		}
		return ast.WalkContinue, nil
	})
	reg.Register(ast.KindText, func(_ util.BufWriter, _ []byte, _ ast.Node, _ bool) (ast.WalkStatus, error) {
		(*r.textCalls)++
		return ast.WalkContinue, nil
	})
}

func TestDocumentRendererStopsDuringTreeWalk(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	textCalls := 0
	nodeRenderer := cancellableNodeRenderer{
		ctx: ctx, renderer: cancellingTestRenderer{cancel: cancel, textCalls: &textCalls},
	}
	md := goldmark.New()
	source := []byte("first paragraph\n\nsecond paragraph")
	root := md.Parser().Parse(text.NewReader(source))
	r := renderer.NewRenderer(renderer.WithNodeRenderers(util.Prioritized(nodeRenderer, 1000)))
	if err := r.Render(&bytes.Buffer{}, source, root); !errors.Is(err, context.Canceled) {
		t.Fatalf("render error = %v, want context.Canceled", err)
	}
	if textCalls != 0 {
		t.Fatalf("render visited %d text nodes after cancellation", textCalls)
	}
}

func TestDocumentHorizontalRulesInPreviewAndReader(t *testing.T) {
	body := "Before\n\n---\n\n***\n\n___\n\n```text\n---\n```\n\nAfter"
	doc := document.Document{Body: body, Layout: document.DefaultLayout()}
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			s := newDocumentsScreen(nil, "", nil, resolveTheme(config.Theme{Mode: mode}), 10)
			pages, _, err := s.paginateDocumentWithLinks(doc)
			if err != nil {
				t.Fatal(err)
			}
			var preview []string
			for _, page := range pages {
				preview = append(preview, page.Lines...)
			}
			reader, _, _, _, err := s.renderReaderDocument(doc, 80)
			if err != nil {
				t.Fatal(err)
			}
			for name, lines := range map[string][]string{"preview": preview, "reader": reader} {
				text := ansi.Strip(strings.Join(lines, "\n"))
				if strings.Count(text, "────────") != 3 || !strings.Contains(text, "---") {
					t.Errorf("%s did not render rules and preserve fenced code: %q", name, text)
				}
			}
			if doc.Body != body {
				t.Fatal("rendering changed Markdown source")
			}
		})
	}
}

func TestLargeReaderStreamingFormatterMatchesWholeDocument(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	img := documentTestImage(t)
	body := strings.Repeat("# Repeated\n\nA **bold** paragraph with Unicode 世界 and [link](https://example.com).\n\n", 1800) +
		"\n<a id=\"images\"></a>\n\n![Diagram](" + img.Name + ")\n\n" +
		"[![Linked diagram](" + img.Name + ")](https://example.com)\n\n" +
		"> ![First](" + img.Name + ") and ![Second](" + img.Name + ")\n\n" +
		"![Outer ![Inner](" + img.Name + ")](" + img.Name + ")\n\n" +
		"# Heading with ![image](" + img.Name + ")\n\n![Final](" + img.Name + ")\n"
	doc := document.Document{Body: body, Images: []artifact.Image{img}, Layout: document.DefaultLayout()}
	outline, err := document.ReaderOutline(doc)
	if err != nil {
		t.Fatal(err)
	}
	render := func(parseBody string) ([]string, map[rune]int, documentImageState) {
		s := newDocumentsScreen(nil, "", nil, resolveTheme(config.Theme{Mode: "dark"}), 10)
		s.imageState.source = body
		s.imageState.outline = outline
		s.imageState.navigation = make(map[rune]int)
		s.imageState.markNavigation = true
		doc.Body = parseBody
		lines := s.documentMarkdownSourceFormatterContext(context.Background(), doc)(body, 40)
		return lines, s.imageState.navigation, s.imageState
	}
	for _, protocol := range []string{"none", "kitty", "iterm", "sixel"} {
		t.Run(protocol, func(t *testing.T) {
			documentImageEnv(t, protocol)
			streamed, streamMarkers, streamImages := render(body)
			full, fullMarkers, fullImages := render("")
			if !reflect.DeepEqual(streamed, full) || !reflect.DeepEqual(streamMarkers, fullMarkers) ||
				!reflect.DeepEqual(streamImages, fullImages) {
				t.Fatal("streaming changed styled output, navigation markers, or images")
			}
		})
	}
}

func TestDocumentChartFallbackKeepsReadableLabels(t *testing.T) {
	documentImageEnv(t, "none")
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	book, reference := embeddedChartTestWorkbook(t, "line")
	h := newDocumentHarness(t, document.Draft{Body: reference, Workbook: book})
	h.openWithTheme(artifact.DocumentKind, false, config.Theme{Mode: "dark"})
	h.key("f5")
	prepareGoldenView(h, 80, 26)
	s := h.m.documents
	rendered := ansi.Strip(strings.Join(s.readerLines, "\n"))
	for _, label := range []string{"Monthly results", "Planned", "Completed", "Jan", "Feb"} {
		if !strings.Contains(rendered, label) {
			t.Fatalf("document chart fallback lost %q: %q", label, rendered)
		}
	}
	if len(s.imageState.rows) != 0 || strings.Contains(rendered, "parchment-chart:") {
		t.Fatalf("document chart fallback still used a raster image: %q", rendered)
	}
	assertTUIViewGolden(t, "document-chart-fallback", h.m.View().Content, 80, 26)
	prepareGoldenView(h, 40, 14)
	view := h.m.View().Content
	viewLines := strings.Split(view, "\n")
	if len(viewLines) != 14 {
		t.Fatalf("document chart view has %d rows, want 14", len(viewLines))
	}
	for _, line := range viewLines[2 : len(viewLines)-1] {
		if ansi.StringWidth(line) > 40 {
			t.Fatalf("document chart overflowed its small-terminal pane: %q", ansi.Strip(line))
		}
	}
	rendered = ansi.Strip(strings.Join(s.readerLines, "\n"))
	for _, label := range []string{"Monthly results", "Planned", "Completed", "Jan", "Feb"} {
		if !strings.Contains(rendered, label) {
			t.Fatalf("small document chart lost %q: %q", label, rendered)
		}
	}
}

type documentImageRenderModel struct{ *Model }

func (m documentImageRenderModel) Init() tea.Cmd {
	size := tea.WindowSizeMsg{Width: m.width, Height: m.height}
	return func() tea.Msg { return size }
}

func TestDocumentImagesRendererUpdates(t *testing.T) {
	for _, protocol := range []string{"kitty", "iterm", "sixel"} {
		t.Run(protocol, func(t *testing.T) {
			documentImageEnv(t, protocol)
			img := documentTestImage(t)
			h := newDocumentHarness(t, document.Draft{
				Body:   "![Diagram](" + img.Name + ")\n\n" + document.PageBreakMarkup + "\n\n" + strings.Repeat("More text.\n\n", 30) + "Text only.",
				Images: []artifact.Image{img},
			})
			h.key("f5")
			prepareGoldenView(h, 96, 30)
			s := h.m.documents
			_, row := firstDocumentImageRow(t, s, []document.Page{{Lines: s.readerLines}})
			s.reader.SetYOffset(row)
			staleSession := s.autosaveSession + 1
			out := make(terminalRenderOutput, 128)
			program := tea.NewProgram(terminalModel{Model: documentImageRenderModel{h.m}},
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
			prefix := map[string]string{"kitty": "\x1b_Ga=T", "iterm": "\x1b]1337;File=", "sixel": "\x1bP0;1;0q"}[protocol]
			readTerminalOutputUntil(t, out, prefix)
			program.Send(mouseEvent{Action: mouseMotion, Button: mouseNone})
			program.Send(documentAutosaveTickMsg{session: staleSession})
			program.Send(tea.KeyPressMsg{Code: tea.KeyDown})
			output := readTerminalOutputUntil(t, out, prefix)
			if strings.Contains(output, "\x1b[2J") || strings.Count(output, prefix) != 1 {
				t.Fatal("scrolling cleared the terminal or transmitted separate image strips")
			}
			program.Send(tea.KeyPressMsg{Code: tea.KeyEnd})
			output = readTerminalOutputUntil(t, out, "Text only.")
			if strings.Contains(output, "\x1b[2J") || strings.Contains(output, prefix) ||
				strings.Count(output, "\n") < 29 {
				t.Fatal("scrolling past the image did not repaint its old rows without clearing")
			}
		})
	}
}

func documentTestImage(t *testing.T) artifact.Image {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, 32, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 32; x++ {
			pixels.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 8), G: uint8(y * 16), B: 100, A: 255})
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, pixels); err != nil {
		t.Fatal(err)
	}
	img, err := artifact.NewImage(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func documentImageEnv(t *testing.T, protocol string) {
	t.Helper()
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("LC_TERMINAL", "")
	t.Setenv("TERM", "dumb")
	switch protocol {
	case "kitty":
		t.Setenv("KITTY_WINDOW_ID", "1")
	case "iterm":
		t.Setenv("TERM_PROGRAM", "iTerm.app")
	case "sixel":
		t.Setenv("TERM", "xterm-sixel")
	}
}

func firstDocumentImageRow(t *testing.T, s *documentsScreen, pages []document.Page) (int, int) {
	t.Helper()
	for page, content := range pages {
		for row, line := range content.Lines {
			for _, r := range line {
				if _, ok := s.imageState.rows[r]; ok {
					return page, row
				}
			}
		}
	}
	t.Fatal("document has no reserved image rows")
	return 0, 0
}

func TestDocumentImagesReaderAndDraftPreview(t *testing.T) {
	documentImageEnv(t, "")
	img := documentTestImage(t)
	body := "# Illustrated\n\n![A diagram](./" + img.Name + " \"Title\")\n\n[Continue](#next)\n\n## Next\n\nAfter image."
	h := newDocumentHarness(t, document.Draft{Body: body, Images: []artifact.Image{img}})
	h.key("f5")
	s := h.m.documents
	saved := s.snapshot
	_, row := firstDocumentImageRow(t, s, []document.Page{{Lines: s.readerLines}})
	s.reader.SetYOffset(row)
	view := h.m.View().Content
	if !strings.Contains(ansi.Strip(view), "▀") {
		t.Fatalf("reader has no graphical image:\n%s", view)
	}
	if len(s.readerLinks) != 1 || s.readerLinks[0].target != "next" {
		t.Fatalf("image broke internal links: %+v", s.readerLinks)
	}
	box := s.readerLinks[0]
	if !strings.Contains(ansi.Strip(s.readerLines[box.row]), "Continue") {
		t.Fatal("link hitbox no longer points at its label")
	}
	h.key("f5")
	if !strings.Contains(h.m.View().Content, img.Name) || strings.Contains(h.m.View().Content, "▀") {
		t.Fatal("source editor did not retain the canonical image link")
	}
	var draftData bytes.Buffer
	draftPixels := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	draftPixels.SetNRGBA(0, 0, color.NRGBA{R: 220, A: 255})
	if err := png.Encode(&draftData, draftPixels); err != nil {
		t.Fatal(err)
	}
	draftImage, err := artifact.NewImage(draftData.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	s.images = append(s.images, draftImage)
	s.body.SetValue("# Unsaved\n\n![Draft diagram][picture]\n\n[picture]: " + draftImage.Name + " \"Draft title\"")
	h.key("f5")
	h.key("p")
	page, row := firstDocumentImageRow(t, s, s.editPages)
	s.editPage, s.editPageLine = page, row
	if view := h.m.View().Content; !strings.Contains(ansi.Strip(view), "▀") {
		t.Fatalf("draft preview has no graphical image:\n%s", view)
	}
	if !reflect.DeepEqual(s.snapshot, saved) {
		t.Fatal("rendering changed the saved document")
	}
	stored, err := h.docs.Get(context.Background(), h.path)
	if err != nil || stored.Body != body {
		t.Fatalf("rendering changed canonical Markdown: %v", err)
	}
}

func TestDocumentImagesPaginationAndNavigation(t *testing.T) {
	documentImageEnv(t, "")
	img := documentTestImage(t)
	for _, columns := range []int{1, 2} {
		t.Run(fmt.Sprint(columns), func(t *testing.T) {
			h := newDocumentHarness(t, document.Draft{})
			s := h.m.documents
			layout := document.DefaultLayout()
			var body strings.Builder
			if columns > 1 {
				body.WriteString(document.SectionBreakMarkup(columns, true) + "\n\n")
			}
			body.WriteString("> ## Quoted heading\n\n")
			for i := 0; i < 20; i++ {
				fmt.Fprintf(&body, "![Diagram](%s)\n\n## Target%02d\n\n", img.Name, i)
			}
			body.WriteString("<A NAME=\"destination\"></a>\n\nAnchor destination.\n")
			doc := document.Document{Body: body.String(), Layout: layout, Images: []artifact.Image{img}}
			pages, _, err := s.paginateDocumentWithLinks(doc)
			if err != nil {
				t.Fatal(err)
			}
			if len(pages) < 2 {
				t.Fatal("images did not reserve space across pages")
			}
			imageCells := 0
			for p, page := range pages {
				for _, line := range page.Lines {
					for _, r := range line {
						if _, ok := s.imageState.rows[r]; ok {
							imageCells++
						}
						if _, ok := s.imageState.navigation[r]; ok {
							t.Fatal("navigation marker leaked into page")
						}
					}
					for _, section := range s.imageState.outline {
						if !section.Anchor && strings.Contains(ansi.Strip(line), section.Title) && section.Page != p+1 {
							t.Fatalf("%s points to page %d, displayed on %d", section.Title, section.Page, p+1)
						}
					}
				}
				rendered := s.renderDocumentImages(strings.Join(page.Lines, "\n"), 120)
				if strings.Count(rendered, "\n") != len(page.Lines)-1 {
					t.Fatal("rendering changed page height")
				}
			}
			expectedCells := 0
			for _, row := range s.imageState.rows {
				expectedCells += row.width
			}
			if imageCells != 20*expectedCells {
				t.Fatalf("page/column boundary lost image cells: %d", imageCells)
			}
			s.outline = s.imageState.outline
			s.editPages = pages
			s.navigateToTargetPreview("target19")
			if s.editPage != s.outline[19].Page-1 || s.editPage == 0 {
				t.Fatal("preview link did not navigate to the image-expanded page")
			}
			anchor := s.outline[len(s.outline)-1]
			if !anchor.Anchor || anchor.Page != len(pages) {
				t.Fatalf("anchor was not relocated after images: %+v", anchor)
			}
		})
	}
}

func TestDocumentImageHeadingMarkersAcrossPrintRuns(t *testing.T) {
	documentImageEnv(t, "")
	img := documentTestImage(t)
	body := fmt.Sprintf("# Repeat\n\n![One](%s)\n\n%s\n\n# Repeat\n\n![Two](%s)\n",
		img.Name, document.PageBreakMarkup, img.Name)
	doc := document.Document{Body: body, Layout: document.DefaultLayout(), Images: []artifact.Image{img}}
	s := newDocumentsScreen(nil, "", nil, Theme{}, 10)
	pages, _, err := s.paginateDocumentWithLinks(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.imageState.outline) != 2 || len(pages) < 2 {
		t.Fatalf("outline = %+v, pages = %d", s.imageState.outline, len(pages))
	}
	first, second := s.imageState.outline[0], s.imageState.outline[1]
	if first.Slug != "repeat" || second.Slug != "repeat-1" ||
		first.Page < 1 || second.Page <= first.Page {
		t.Fatalf("heading markers mapped to wrong pages: %+v", s.imageState.outline)
	}
}

func TestDocumentImageMarkersAvoidSourceCharacters(t *testing.T) {
	s := newDocumentsScreen(nil, "", nil, Theme{}, 10)
	s.imageState.source = string(rune(0xf0000)) + string(rune(0xf0002))
	if got := s.nextDocumentImageMarker(); got != 0xf0001 {
		t.Fatalf("first marker = %U", got)
	}
	if got := s.nextDocumentImageMarker(); got != 0xf0003 {
		t.Fatalf("second marker = %U", got)
	}
	s.imageState.nextMarker = 0x110000
	if got := s.nextDocumentImageMarker(); got != 0 || s.imageState.err == nil {
		t.Fatal("exhausted markers did not produce an error")
	}
}

func TestDocumentFormatterReusesUnchangedParse(t *testing.T) {
	documentImageEnv(t, "none")
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	img := documentTestImage(t)
	body := "# Repeated\n\nA [reference][later] and **bold**.\n\n" +
		"Inline <a id=\"anchor\"></a> anchor.\n\n![Picture](" + img.Name + ")\n\n" +
		"```go\nfmt.Println(\"code\")\n```\n\n# Repeated\n\n[later]: https://example.com\n"
	outline, err := document.ReaderOutline(document.Document{Body: body, Layout: document.DefaultLayout()})
	if err != nil {
		t.Fatal(err)
	}
	render := func(parseBody string) ([]string, map[rune]int) {
		s := newDocumentsScreen(nil, "", nil, resolveTheme(config.Theme{Mode: "dark"}), 10)
		s.imageState.source = body
		s.imageState.outline = outline
		s.imageState.navigation = make(map[rune]int)
		s.imageState.markNavigation = true
		doc := document.Document{Body: parseBody, Layout: document.DefaultLayout(), Images: []artifact.Image{img}}
		lines := s.documentMarkdownFormatter(doc)(strings.Split(body, "\n"), 40, 0, "")
		return lines, s.imageState.navigation
	}
	reused, reusedMarkers := render(body)
	reparsed, reparsedMarkers := render(body + "\n")
	if !reflect.DeepEqual(reused, reparsed) || !reflect.DeepEqual(reusedMarkers, reparsedMarkers) {
		t.Fatal("reusing the full-document AST changed rendered output or navigation")
	}
}

func TestCancellableDocumentRendererPreservesOutput(t *testing.T) {
	documentImageEnv(t, "none")
	img := documentTestImage(t)
	doc := document.Document{
		Body: "# Same\n\n[Jump](#same-1) and [reference][later].\n\n" +
			"![Image](" + img.Name + ")\n\n| A | B |\n| --- | --- |\n| *one* | two |\n\n" +
			"```go\nfmt.Println(\"code\")\n```\n\n# Same\n\n[later]: https://example.com\n",
		Layout: document.DefaultLayout(),
		Images: []artifact.Image{img},
	}
	render := func(ctx context.Context) ([]string, []document.Section, []int, []linkHitBox, documentImageState) {
		s := newDocumentsScreen(nil, "", nil, resolveTheme(config.Theme{Mode: "dark"}), 10)
		lines, outline, rows, links, err := s.renderReaderDocumentContext(ctx, doc, 40)
		if err != nil {
			t.Fatal(err)
		}
		return lines, outline, rows, links, s.imageState
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wantLines, wantOutline, wantRows, wantLinks, wantImages := render(context.Background())
	lines, outline, rows, links, images := render(ctx)
	if !reflect.DeepEqual(lines, wantLines) || !reflect.DeepEqual(outline, wantOutline) ||
		!reflect.DeepEqual(rows, wantRows) || !reflect.DeepEqual(links, wantLinks) ||
		!reflect.DeepEqual(images, wantImages) {
		t.Fatal("cancellable rendering changed output, navigation, or media")
	}
}

func TestDocumentImagesUnavailable(t *testing.T) {
	documentImageEnv(t, "")
	img := documentTestImage(t)
	for _, tt := range []struct {
		name string
		data []byte
		want string
	}{
		{"missing", nil, "[missing image: Diagram]"},
		{"corrupt", []byte("not an image"), "[unavailable image: Diagram]"},
		{"oversized", []byte("GIF89a\xff\xff\xff\xff\x00\x00\x00"), "[unavailable image: Diagram]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newDocumentHarness(t, document.Draft{})
			doc := document.Document{Body: "![Diagram](" + img.Name + ")", Layout: document.DefaultLayout()}
			if tt.data != nil {
				broken := img
				broken.Data = tt.data
				doc.Images = []artifact.Image{broken}
			}
			pages, _, err := h.m.documents.paginateDocumentWithLinks(doc)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(ansi.Strip(strings.Join(pages[0].Lines, "\n")), tt.want) {
				t.Fatalf("unavailable image did not retain a readable label: %+v", pages[0].Lines)
			}
			if len(h.m.documents.imageState.rows) != 0 {
				t.Fatal("unavailable image reserved graphical rows")
			}
		})
	}
}

func TestDocumentImagesProtocolsAndTransitions(t *testing.T) {
	for _, protocol := range []string{"kitty", "iterm", "sixel"} {
		t.Run(protocol, func(t *testing.T) {
			documentImageEnv(t, protocol)
			img := documentTestImage(t)
			h := newDocumentHarness(t, document.Draft{
				Body:   "# Image\n\n![Diagram](" + img.Name + ")\n\n" + document.PageBreakMarkup + "\n\n" + strings.Repeat("More text.\n\n", 30) + "Text only.",
				Images: []artifact.Image{img},
			})
			h.key("f5")
			s := h.m.documents
			_, row := firstDocumentImageRow(t, s, []document.Page{{Lines: s.readerLines}})
			s.reader.SetYOffset(row)
			view := h.m.View().Content
			prefix := map[string]string{"kitty": "\x1b_Ga=T", "iterm": "\x1b]1337;File=", "sixel": "\x1bP0;1;0q"}[protocol]
			if !strings.Contains(view, prefix) || !strings.Contains(view, "\x1b[s") || !strings.Contains(view, "\x1b[u") {
				t.Fatal("reader did not preserve the cursor around graphical output")
			}
			if strings.Count(view, prefix) != 1 {
				t.Fatal("reader split a contiguous image into terminal-row strips")
			}
			textFrame, placements := s.documentImagePlacements(s.documentView("header"), s.width)
			if len(placements) != 1 || placements[0].height != 8 || placements[0].sourceRow != 0 {
				t.Fatalf("image was not coalesced into one visible rectangle: %+v", placements)
			}
			placement := placements[0]
			rendered := strings.Split(s.renderDocumentImages(s.documentView("header"), s.width), "\n")
			last := placement.y + placement.height - 1
			if !strings.HasPrefix(rendered[last], strings.Split(textFrame, "\n")[last]+"\x1b[s") ||
				!strings.Contains(rendered[last], prefix) || !strings.HasSuffix(rendered[last], "\x1b[u") {
				t.Fatal("image was not painted after its complete text rectangle")
			}
			frame := s.imageState.frame
			for _, message := range []tea.Msg{
				tea.KeyPressMsg{Code: []rune(string("x"))[0], Text: string("x")},
				mouseEvent{Action: mouseMotion, Button: mouseNone},
				documentAutosaveTickMsg{session: s.autosaveSession + 1},
			} {
				_, cmd := h.m.Update(message)
				if cmd != nil || frame != s.imageState.frame || h.m.View().Content != view {
					t.Fatal("unrelated input or background update repainted the image")
				}
			}
			_, cmd := h.m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
			if cmd != nil || s.imageState.frame == frame {
				t.Fatal("scrolling must invalidate the frame without clearing the screen")
			}
			_, placements = s.documentImagePlacements(s.documentView("header"), s.width)
			if len(placements) != 1 || placements[0].sourceRow != 1 || placements[0].height != 7 {
				t.Fatalf("partial scrolling lost the contiguous source crop: %+v", placements)
			}
			if strings.Count(ansi.Strip(view), "\n")+1 != h.m.height {
				t.Fatal("graphical output changed the terminal frame height")
			}
			prepareGoldenView(h, 60, 16)
			if view := h.m.View().Content; tuiScreenWidth(view) > 60 || strings.Count(ansi.Strip(view), "\n")+1 != 16 {
				t.Fatal("resizing an image overflowed the terminal")
			}
			prepareGoldenView(h, 30, 8)
			view = h.m.View().Content
			if !strings.Contains(view, "terminal too small") || strings.Contains(view, prefix) {
				t.Fatal("undersized terminal retained graphical output")
			}
			if protocol == "kitty" && !strings.HasPrefix(view, termimg.ClearKittyPlacements()) {
				t.Fatal("undersized terminal did not clear Kitty placements")
			}
			prepareGoldenView(h, 96, 30)
			h.key("end")
			if strings.Contains(h.m.View().Content, prefix) {
				t.Fatal("scrolling to text retained image graphics")
			}
			h.key("home")
			_, cmd = h.m.Update(tea.KeyPressMsg{Code: []rune(string("e"))[0], Text: string("e")})
			h.run(cmd)
			view = h.m.View().Content
			if strings.Contains(view, prefix) {
				t.Fatal("editor retained reader image graphics")
			}
			if protocol == "kitty" && !strings.HasPrefix(view, termimg.ClearKittyPlacements()) {
				t.Fatal("editor transition did not clear Kitty placements")
			}
			h.key("f5")
			h.key("p")
			page, row := firstDocumentImageRow(t, s, s.editPages)
			s.editPage, s.editPageLine = page, row
			if !strings.Contains(h.m.View().Content, prefix) {
				t.Fatal("print preview omitted image graphics")
			}
			h.key("esc")
			if strings.Contains(h.m.View().Content, prefix) {
				t.Fatal("leaving print preview retained image graphics")
			}
		})
	}
}

func TestDocumentImagesMarkdownAndClipping(t *testing.T) {
	documentImageEnv(t, "")
	img := documentTestImage(t)
	h := newDocumentHarness(t, document.Draft{})
	s := h.m.documents
	body := "# Images\n\nBefore ![Inline](" + img.Name + ") between ![Reference][ref] after.\n\n````markdown\n![Example](" + img.Name + ")\n````\n\n![Remote](https://example.invalid/picture.png)\n\n" + document.PageBreakMarkup + "\n\n[ref]: " + img.Name
	doc := document.Document{Body: body, Layout: document.DefaultLayout(), Images: []artifact.Image{img}}
	pages, _, err := s.paginateDocumentWithLinks(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.imageState.prepared) != 1 {
		t.Fatal("repeated image was not decoded only once")
	}
	var all strings.Builder
	for _, page := range pages {
		all.WriteString(strings.Join(page.Lines, "\n"))
	}
	plain := ansi.Strip(all.String())
	if !strings.Contains(plain, "[Inline]") || !strings.Contains(plain, "[Reference]") ||
		!strings.Contains(plain, "![Example]") || !strings.Contains(plain, "Remote") {
		t.Fatalf("Markdown image parsing changed code or labels:\n%s", plain)
	}
	last := -1
	for _, text := range []string{"Before", "[Inline]", "between", "[Reference]", "after."} {
		index := strings.Index(plain, text)
		if index <= last {
			t.Fatalf("inline images lost surrounding prose or order: %s", plain)
		}
		last = index
	}
	page, row := firstDocumentImageRow(t, s, pages)
	for _, width := range []int{1, 8, 24, 80} {
		content := pageText(document.Page{Lines: pages[page].Lines[row : row+2]}, width)
		rendered := s.renderDocumentImages(content, width)
		if strings.Count(rendered, "\n") != 1 || ansi.StringWidth(strings.Split(rendered, "\n")[0]) > width {
			t.Fatalf("image overflow at width %d: %q", width, rendered)
		}
		for _, r := range rendered {
			if _, ok := s.imageState.rows[r]; ok {
				t.Fatal("internal image marker leaked into rendered content")
			}
		}
	}
}
