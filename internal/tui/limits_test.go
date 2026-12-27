package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/ramjac/parchment/internal/document"
)

func TestReaderCheckpointSourceAcceptsNewFileLimit(t *testing.T) {
	source := &readerWindowSource{}
	if !source.setSource(context.Background(), make([]byte, maxReaderCheckpointSource), nil) {
		t.Fatal("checkpoint source at the new limit was rejected")
	}
	if source.setSource(context.Background(), make([]byte, maxReaderCheckpointSource+1), nil) {
		t.Fatal("checkpoint source above the new limit was accepted")
	}
	if maxReaderCheckpointSource != 32<<20 {
		t.Fatalf("maxReaderCheckpointSource = %d, want %d", maxReaderCheckpointSource, 32<<20)
	}
}

func TestReaderSearchIndexAcceptsBetweenOldAndNewLimits(t *testing.T) {
	source := &readerWindowSource{}
	// 20,000 lines of 1,000 bytes: above the old 16 MiB index cap, below the new one.
	lines := make([]string, 20000)
	for i := range lines {
		lines[i] = strings.Repeat("a", 1000)
	}
	source.setSearchIndex(context.Background(), lines)
	if source.search == nil {
		t.Fatal("search index above the old 16 MiB cap was not built")
	}
	if maxReaderSearchIndexBytes != 32<<20 {
		t.Fatalf("maxReaderSearchIndexBytes = %d, want %d", maxReaderSearchIndexBytes, 32<<20)
	}
}

func TestRenderedLineBudgetAcceptsBetweenOldAndNewLimits(t *testing.T) {
	limits := defaultReaderRenderLimits()
	if limits.lines != 2<<20 {
		t.Fatalf("default rendered-line limit = %d, want %d", limits.lines, 2<<20)
	}
	budget := readerLineBudget{maxBytes: limits.bytes, maxLines: limits.lines, maxLineLen: limits.lineBytes}
	budget.lines = 1 << 20
	if err := budget.accept("line"); err != nil {
		t.Fatalf("accept at the old line limit: %v", err)
	}
	budget.lines = 2<<20 - 1
	if err := budget.accept("line"); err != nil {
		t.Fatalf("accept just below the new line limit: %v", err)
	}
	if err := budget.accept("line"); err == nil {
		t.Fatal("accept at the new line limit succeeded")
	}
}

func TestLargeDocumentEditorRefusalPreservesSource(t *testing.T) {
	body := strings.Repeat("word ", 4_000_000) // 20 MiB, above the editor limit
	doc := document.Document{Body: body, Layout: document.DefaultLayout()}
	screen := newDocumentsScreen(nil, "", nil, Theme{}, 10)
	if _, ok := screen.startEdit(doc); ok {
		t.Fatal("20 MiB document unexpectedly entered the editor")
	}
	if screen.errMessage == "" {
		t.Fatal("editor refusal reported no error")
	}
	if doc.Body != body {
		t.Fatal("editor refusal altered the source")
	}
}
