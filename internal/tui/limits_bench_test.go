package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/document"
)

// syntheticLimitBody builds a deterministic heading-rich body of about target
// bytes. With tables, a small Markdown table is inserted periodically so the
// workload is structured rather than plain prose only.
func syntheticLimitBody(target int, tables bool) string {
	var b strings.Builder
	chunk := "The quick brown fox jumps over the lazy dog while the reader checks that navigation, search and rendering stay bounded.\n\n"
	i := 0
	for b.Len() < target {
		if i%50 == 0 {
			fmt.Fprintf(&b, "## Section %d\n\n", i/50+1)
		}
		if tables && i%20 == 10 {
			b.WriteString("| Name | Value | Note |\n| --- | ---: | --- |\n| alpha | 1 | first |\n| beta | 2 | second |\n| gamma | 3 | third |\n\n")
		}
		b.WriteString(chunk)
		i++
	}
	body := b.String()
	if len(body) > target {
		if idx := strings.LastIndexByte(body[:target], '\n'); idx > 0 {
			body = body[:idx+1]
		}
	}
	return body
}

// drainReaderCmd executes a reader command chain, feeding each resulting
// message back into the screen, until no command remains.
func drainReaderCmd(s *documentsScreen, cmd tea.Cmd) {
	for cmd != nil {
		msg := cmd()
		switch m := msg.(type) {
		case tea.BatchMsg:
			for _, sub := range m {
				drainReaderCmd(s, sub)
			}
			return
		case documentReaderEarlyMsg:
			cmd = s.readerEarlyFinished(m)
		case documentReaderIndexMsg:
			cmd = s.readerIndexFinished(m)
		case documentReaderPreviewMsg:
			cmd = s.readerPreviewFinished(m)
		case documentReaderRenderMsg:
			cmd = s.readerRenderFinished(m)
		case documentReaderWindowMsg:
			s.readerWindowFinished(m)
			cmd = nil
		default:
			cmd = nil
		}
	}
}

// drainReaderWindow completes any window load queued by a navigation.
func drainReaderWindow(s *documentsScreen) {
	drainReaderCmd(s, s.dispatchReaderWindow())
}

func BenchmarkLargeArtifactLimits(b *testing.B) {
	for _, tc := range []struct {
		name   string
		target int
		tables bool
	}{
		{"Headings16MiB", 16 << 20, false},
		{"Headings20MiB", 20 << 20, false},
		{"Headings32MiB", 32 << 20, false},
		{"Tables20MiB", 20 << 20, true},
		{"Tables32MiB", 32 << 20, true},
	} {
		doc := document.Document{Body: syntheticLimitBody(tc.target, tc.tables), Layout: document.DefaultLayout()}
		b.Run(tc.name+"/FullRender80", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
				lines, outline, _, _, err := screen.renderReaderDocumentContext(context.Background(), doc, 80)
				if err != nil || len(lines) == 0 || len(outline) == 0 {
					b.Fatalf("render failed: lines=%d outline=%d err=%v", len(lines), len(outline), err)
				}
			}
		})
		b.Run(tc.name+"/FirstFrame80x24", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				model := NewModel(Config{Kind: artifact.DocumentKind, Documents: document.NewService(nil, 10)})
				_, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
				_, cmd := model.Update(fileOpenedMsg{kind: artifact.DocumentKind, document: doc})
				if cmd == nil || !strings.Contains(ansi.Strip(model.View().Content), "Section 1") {
					b.Fatal("large document did not expose a first frame while rendering")
				}
			}
		})
		b.Run(tc.name+"/Navigation80x24", func(b *testing.B) {
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			screen.resize(80, 24)
			screen.backgroundReader = true
			drainReaderCmd(screen, screen.startReading(doc))
			if screen.errMessage != "" || len(screen.readerRows) == 0 {
				b.Fatalf("background reader setup failed: %s rows=%d", screen.errMessage, len(screen.readerRows))
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				screen.gotoSection(len(screen.readerRows) - 1)
				drainReaderWindow(screen)
				_ = screen.view("")
				screen.gotoSection(0)
				drainReaderWindow(screen)
				_ = screen.view("")
			}
			if screen.snapshot.Body != doc.Body {
				b.Fatal("navigation changed the source")
			}
		})
		b.Run(tc.name+"/EditorRefusal", func(b *testing.B) {
			before := doc.Body
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			b.ReportAllocs()
			for range b.N {
				if _, ok := screen.startEdit(doc); ok {
					b.Fatal("oversized document unexpectedly entered the editor")
				}
			}
			b.StopTimer()
			if screen.errMessage == "" || doc.Body != before {
				b.Fatal("editor refusal did not report an error or preserve the source")
			}
		})
	}
	// A single Markdown block larger than the 4 MiB block limit must be
	// refused cleanly, independently of the file-size cap.
	b.Run("SingleBlock20MiB/FullRender80", func(b *testing.B) {
		doc := document.Document{Body: strings.Repeat("word ", 4_000_000), Layout: document.DefaultLayout()}
		b.ReportAllocs()
		for range b.N {
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			if _, _, _, _, err := screen.renderReaderDocumentContext(context.Background(), doc, 80); err == nil {
				b.Fatal("single oversized block unexpectedly rendered")
			}
		}
	})
	// Media workload: eight 512x512 images plus prose to about 20 MiB.
	if os.Getenv("PARCHMENT_BENCH_MEDIA") == "1" {
		images := benchmarkMediaImages(b)
		var body strings.Builder
		body.WriteString("# Illustrated large document\n\n")
		for _, img := range images {
			fmt.Fprintf(&body, "## Image %s\n\n![Illustration](%s)\n\n", img.Name, img.Name)
		}
		body.WriteString(syntheticLimitBody(20<<20, false))
		doc := document.Document{Body: body.String(), Images: images, Layout: document.DefaultLayout()}
		b.Run("Media20MiB/FullRender80", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
				lines, _, _, _, err := screen.renderReaderDocumentContext(context.Background(), doc, 80)
				if err != nil || len(lines) == 0 {
					b.Fatalf("media render failed: lines=%d err=%v", len(lines), err)
				}
			}
		})
	}
}
