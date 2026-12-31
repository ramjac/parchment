package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/note"
)

// largeNoteModel opens the plain-text novel fixture as a note, now within
// the raised editor limits.
func largeNoteModel(tb testing.TB, width, height int) (*Model, string, string) {
	tb.Helper()
	// Use the novel's body as plain text (no Parchment envelope), so it
	// opens as a note.
	data := []byte(loadNovelFixture(tb).Body)
	path := filepath.Join(tb.TempDir(), "novel.md")
	if err := os.WriteFile(path, data, 0600); err != nil {
		tb.Fatal(err)
	}
	repo, err := filerepo.New(tb.TempDir(), filerepo.Options{})
	if err != nil {
		tb.Fatal(err)
	}
	model := NewModel(Config{Path: path, Kind: artifact.NoteKind, Notes: note.NewService(repo, 10), UndoLimit: 10})
	model.recoveryStore = repo
	_, _ = model.Update(tea.WindowSizeMsg{Width: width, Height: height})
	_, _ = model.Update(firstCmdMsg(model.Init()))
	if model.stage != stageNote || model.pending || model.errMessage != "" {
		tb.Fatalf("novel note did not open: %s", model.errMessage)
	}
	return &model, path, string(data)
}

func BenchmarkLargeNoteWorkflow(b *testing.B) {
	b.Run("Open80x24", func(b *testing.B) {
		base, path, _ := largeNoteModel(b, 80, 24)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m := NewModel(Config{Path: path, Kind: artifact.NoteKind, Notes: base.service, UndoLimit: 10})
			_, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			_, _ = m.Update(firstCmdMsg(m.Init()))
			_ = m.View().Content
			if m.stage != stageNote || m.errMessage != "" {
				b.Fatalf("novel note did not open: %s", m.errMessage)
			}
		}
	})
	b.Run("Preview80x24", func(b *testing.B) {
		m, _, _ := largeNoteModel(b, 80, 24)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyF5})
			_ = m.View().Content
			_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
			_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyF5})
		}
	})
	b.Run("EditSave", func(b *testing.B) {
		m, path, _ := largeNoteModel(b, 80, 24)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if i%2 == 0 {
				_, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
			} else {
				_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
			}
			saveGuideNote(b, m)
		}
		b.StopTimer()
		saved, err := os.ReadFile(path)
		if err != nil || string(saved) != m.bodyInput.Value() {
			b.Fatalf("saved novel note did not match editor: %v", err)
		}
	})
	b.Run("UndoRedo", func(b *testing.B) {
		m, _, _ := largeNoteModel(b, 80, 24)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
			_, _ = m.Update(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
			_, _ = m.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
			_, _ = m.Update(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
		}
	})
	b.Run("Autosave", func(b *testing.B) {
		m, _, _ := largeNoteModel(b, 80, 24)
		_, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			cmd := m.saveNoteRecovery(m.autosaveSession)
			if cmd != nil {
				_, _ = m.Update(firstCmdMsg(cmd))
			}
		}
	})
}
