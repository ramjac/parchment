package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ramjac/parchment/internal/notetext"
)

// nearLimitText builds a deterministic plain-text workload just under the
// raised editor limits.
func nearLimitText() string {
	var b strings.Builder
	for i := 0; i < 90_000 && b.Len() < notetext.MaxText-1024; i++ {
		fmt.Fprintf(&b, "Line %06d: the quick brown fox jumps over the lazy dog.\n", i)
	}
	return b.String()
}

func BenchmarkNearLimitEditor(b *testing.B) {
	text := nearLimitText()
	b.Logf("near-limit: %d bytes, %d lines", len(text), strings.Count(text, "\n")+1)
	b.Run("Load", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			m := New()
			m.SetValue(text)
		}
	})
	b.Run("ViewMiddle80x24", func(b *testing.B) {
		m := New()
		m.Width, m.Height = 80, 24
		m.SetValue(text)
		m.SetCursorAtRow(Point{Line: len(m.Lines) / 2}, 0)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = m.View()
		}
	})
	b.Run("Find", func(b *testing.B) {
		m := New()
		m.SetValue(text)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.SetSearch("quick")
		}
	})
	for _, pos := range []struct {
		name string
		line func(int) int
	}{
		{"Start", func(int) int { return 0 }},
		{"Middle", func(n int) int { return n / 2 }},
		{"End", func(n int) int { return n - 1 }},
	} {
		b.Run("InsertAndUndo/"+pos.name, func(b *testing.B) {
			m := New()
			m.SetValue(text)
			m.SetCursorAtRow(Point{Line: pos.line(len(m.Lines))}, 0)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				m.InsertString("x")
				if !m.Undo() {
					b.Fatal("insert did not create an undo step")
				}
			}
			b.StopTimer()
			if m.Value() != text {
				b.Fatal("insert and undo did not restore the buffer")
			}
		})
	}
	b.Run("UndoRedoCycle", func(b *testing.B) {
		m := New()
		m.SetValue(text)
		m.SetCursorAtRow(Point{Line: len(m.Lines) / 2}, 0)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.InsertString("x")
			m.Undo()
			m.Redo()
			m.Undo()
		}
	})
	b.Run("Value", func(b *testing.B) {
		m := New()
		m.SetValue(text)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = m.Value()
		}
	})
}

// BenchmarkNovelEditor measures the plain-text novel fixture, which is now
// within the raised editor limits.
func BenchmarkNovelEditor(b *testing.B) {
	data, err := os.ReadFile(filepath.Join("..", "testdata", "war-and-peace.md"))
	if err != nil {
		b.Fatal(err)
	}
	text := string(data)
	if err := notetext.ValidateText(text); err != nil {
		b.Fatal(err)
	}
	b.Logf("novel: %d bytes, %d lines", len(text), strings.Count(text, "\n")+1)
	b.Run("Load", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			m := New()
			m.SetValue(text)
		}
	})
	b.Run("InsertAndUndoMiddle", func(b *testing.B) {
		m := New()
		m.SetValue(text)
		m.SetCursorAtRow(Point{Line: len(m.Lines) / 2}, 0)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.InsertString("x")
			if !m.Undo() {
				b.Fatal("insert did not create an undo step")
			}
		}
	})
	b.Run("Find", func(b *testing.B) {
		m := New()
		m.SetValue(text)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.SetSearch("war")
		}
	})
}
