package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/artifactfile"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/filerepo"
)

// BenchmarkLongDocumentLoadingStages decomposes novel loading into its
// stages so the cost of file I/O, decoding, indexing and layout/rendering
// can be compared without assuming which stage dominates. FullRender
// includes StripPrivateBlocks, ReaderOutline, row mapping and link
// styling; FormatterLayout runs the same formatter state as FullRender
// (navigation markers and the streaming cursor) and excludes only those
// surrounding stages. Neither builds a search index: with readerProgress
// nil, the formatter does not capture a window source, so the residual
// between the two is not search-index construction.
func BenchmarkLongDocumentLoadingStages(b *testing.B) {
	path := filepath.Join("testdata", "war-and-peace.md")
	info, err := os.Stat(path)
	if err != nil {
		b.Fatal(err)
	}
	doc := loadNovelFixture(b)
	b.Run("RawRead", func(b *testing.B) {
		b.SetBytes(info.Size())
		b.ReportAllocs()
		for range b.N {
			data, err := os.ReadFile(path)
			if err != nil || len(data) == 0 {
				b.Fatal(err)
			}
		}
	})
	b.Run("RepositoryLoad", func(b *testing.B) {
		repo, err := filerepo.New(b.TempDir(), filerepo.Options{})
		if err != nil {
			b.Fatal(err)
		}
		b.SetBytes(info.Size())
		b.ReportAllocs()
		for range b.N {
			if _, err := repo.GetDocument(context.Background(), path); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("StripPrivateBlocks", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if got := artifactfile.StripPrivateBlocks(doc.Body); len(got) == 0 {
				b.Fatal("stripped body is empty")
			}
		}
	})
	b.Run("ReaderOutline", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			sections, err := document.ReaderOutline(doc)
			if err != nil || len(sections) != 382 {
				b.Fatalf("outline = %d sections, err = %v", len(sections), err)
			}
		}
	})
	outline, err := document.ReaderOutline(doc)
	if err != nil {
		b.Fatal(err)
	}
	for _, width := range []int{60, 80, 120} {
		b.Run(fmt.Sprintf("FormatterLayout%d", width), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
				// Match the reader state renderReaderIndexedContext sets
				// before invoking the formatter, so the streaming cursor
				// and navigation markers behave as in FullRender.
				screen.readerSource = nil
				screen.imageState.rows = make(map[rune]documentImageRow)
				screen.imageState.pendingRows = nil
				screen.imageState.prepared = make(map[string][]string)
				screen.imageState.nextMarker = 0
				screen.imageState.usedMarkers = nil
				screen.imageState.err = nil
				screen.imageState.outline = outline
				screen.imageState.navigation = make(map[rune]int)
				screen.imageState.source = doc.Body
				screen.imageState.markNavigation = true
				format := screen.documentMarkdownSourceFormatterContext(context.Background(), doc)
				if lines := format(doc.Body, width); len(lines) == 0 {
					b.Fatal("formatter produced no lines")
				}
			}
		})
		b.Run(fmt.Sprintf("FullRender%d", width), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
				if _, _, _, _, err := screen.renderReaderDocumentContext(context.Background(), doc, width); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("CancelledRender", func(b *testing.B) {
		screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, _, _, _, err := screen.renderReaderDocumentContext(ctx, doc, 80); !errors.Is(err, context.Canceled) {
				b.Fatalf("cancelled render error = %v", err)
			}
		}
	})
	for _, size := range []struct{ width, height int }{{60, 24}, {120, 40}} {
		b.Run(fmt.Sprintf("ModelFirstFrame%dx%d", size.width, size.height), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				model := NewModel(Config{Kind: artifact.DocumentKind, Documents: document.NewService(nil, 10)})
				_, _ = model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
				_, cmd := model.Update(fileOpenedMsg{kind: artifact.DocumentKind, document: doc})
				if cmd == nil || !strings.Contains(model.View().Content, "Gutenberg") {
					b.Fatal("novel did not expose a first frame while rendering")
				}
			}
		})
	}
}

// BenchmarkSmallDocumentStages measures the same operations on the small
// synthetic document used by BenchmarkSmallDocumentReader, at the same
// terminal sizes, so long-document costs can be compared with a document
// that takes the synchronous (non-background) reader path.
func BenchmarkSmallDocumentStages(b *testing.B) {
	body := "# Overview\n\nA [reference][details] and an [internal link](#details).\n\n" +
		strings.Repeat("A short paragraph with **emphasis** and `code`.\n\n", 12) +
		"## Details\n\n| A | B |\n| --- | --- |\n| one | two |\n\n[details]: https://example.com\n"
	doc := document.Document{Body: body, Layout: document.DefaultLayout()}
	for _, size := range []struct{ width, height int }{{60, 24}, {80, 24}, {120, 40}} {
		name := fmt.Sprintf("%dx%d", size.width, size.height)
		b.Run("Search/"+name, func(b *testing.B) {
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			screen.resize(size.width, size.height)
			screen.startReading(doc)
			if screen.errMessage != "" {
				b.Fatal(screen.errMessage)
			}
			b.ReportAllocs()
			for range b.N {
				if cmd := screen.searchReader("emphasis"); cmd != nil {
					b.Fatal("small-document search should be synchronous")
				}
				_ = screen.view("")
			}
			if len(screen.readerMatches) == 0 || screen.snapshot.Body != body {
				b.Fatal("small-document search failed or changed the source")
			}
		})
		b.Run("Resize/"+name, func(b *testing.B) {
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			screen.resize(size.width, size.height)
			screen.startReading(doc)
			if screen.errMessage != "" {
				b.Fatal(screen.errMessage)
			}
			b.ReportAllocs()
			for range b.N {
				screen.resize(size.width+40, size.height+16)
				_ = screen.view("")
				screen.resize(size.width, size.height)
			}
			if screen.errMessage != "" || screen.snapshot.Body != body {
				b.Fatalf("small-document resize failed or changed the source: %s", screen.errMessage)
			}
		})
		b.Run("Navigation/"+name, func(b *testing.B) {
			screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
			screen.resize(size.width, size.height)
			screen.startReading(doc)
			if screen.errMessage != "" || len(screen.outline) != 2 {
				b.Fatalf("small-document outline failed: %s", screen.errMessage)
			}
			b.ReportAllocs()
			for range b.N {
				screen.gotoSection(1)
				_ = screen.view("")
				screen.gotoSection(0)
			}
			if screen.currentSection() != 0 || screen.snapshot.Body != body {
				b.Fatal("small-document navigation changed content or lost its position")
			}
		})
	}
}
