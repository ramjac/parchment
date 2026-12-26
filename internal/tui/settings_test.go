package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/config"
)

func keyCode(key string) rune {
	switch key {
	case "up":
		return tea.KeyUp
	case "down":
		return tea.KeyDown
	case "left":
		return tea.KeyLeft
	case "right":
		return tea.KeyRight
	case "ctrl+s":
		return 's'
	case "ctrl+c":
		return 'c'
	case "esc":
		return tea.KeyEsc
	case "q", "j", "k", "h", "l", " ":
		return rune(key[0])
	}
	return 0
}

func keyText(key string) string {
	switch key {
	case "ctrl+s", "ctrl+c", "up", "down", "left", "right", "esc":
		return ""
	}
	return key
}

func pressKey(m *settingsModel, key string) tea.Cmd {
	msg := tea.KeyPressMsg{Code: keyCode(key), Text: keyText(key)}
	if key == "ctrl+s" {
		msg.Mod = tea.ModCtrl
	}
	if key == "ctrl+c" {
		msg.Mod = tea.ModCtrl
	}
	_, cmd := m.Update(msg)
	return cmd
}

func pinTrueColor(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
}

func TestSettingsNavigationAndThemePreview(t *testing.T) {
	pinTrueColor(t)
	m := NewSettingsModel(SettingsConfig{
		Path:     "/tmp/parchment.toml",
		Settings: config.Settings{UndoLimit: 100, LogLevel: "warn", LogFormat: "text", Theme: config.Theme{Mode: "auto"}},
		Save:     func(_ string, _ config.Settings) error { return nil },
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.dirty() {
		t.Fatal("fresh model should not be dirty")
	}
	pressKey(&m, "right") // theme -> light
	if m.draft.Theme.Name != "light" || m.draft.Theme.Mode != "light" {
		t.Fatalf("theme = %+v, want light", m.draft.Theme)
	}
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"Theme: Light (light)", "Heading — Sample Document", "Link — example.com", "Selected text", "Error: something went wrong", "Find match", "active match", "Chrome — parchment", "bordered pane", "Undo limit: 100"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
	pressKey(&m, "down") // undo
	pressKey(&m, "right")
	if m.draft.UndoLimit != 110 {
		t.Fatalf("undo = %d, want 110", m.draft.UndoLimit)
	}
	pressKey(&m, "down") // level
	pressKey(&m, "right")
	if m.draft.LogLevel != "error" {
		t.Fatalf("level = %q, want error", m.draft.LogLevel)
	}
}

func TestSettingsSaveAndQuitGuard(t *testing.T) {
	pinTrueColor(t)
	m := NewSettingsModel(SettingsConfig{
		Path:     "/tmp/parchment.toml",
		Settings: config.Settings{UndoLimit: 100, LogLevel: "warn", LogFormat: "text", Theme: config.Theme{Mode: "auto"}},
		Save:     func(_ string, _ config.Settings) error { return nil },
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressKey(&m, "down")
	pressKey(&m, "down")
	pressKey(&m, "down")
	pressKey(&m, "down") // reduced motion
	pressKey(&m, " ")
	if !m.draft.ReducedMotion {
		t.Fatal("space should toggle reduced motion")
	}
	if cmd := pressKey(&m, "q"); cmd != nil {
		t.Fatal("first q with unsaved changes should not quit")
	}
	// Save via Ctrl+S command.
	if cmd := pressKey(&m, "ctrl+s"); cmd == nil {
		t.Fatal("Ctrl+S should return a save command")
	} else if msg, ok := cmd().(settingsSavedMsg); !ok || msg.err != nil {
		t.Fatalf("save command returned %#v", msg)
	} else {
		m.Update(msg)
	}
	if m.dirty() || !m.saved.ReducedMotion {
		t.Fatalf("after save dirty=%v saved=%+v", m.dirty(), m.saved)
	}
	if cmd := pressKey(&m, "q"); cmd == nil {
		t.Fatal("q after save should quit")
	}
}

func TestSettingsSaveErrorIsShown(t *testing.T) {
	pinTrueColor(t)
	m := NewSettingsModel(SettingsConfig{
		Path:     "/tmp/parchment.toml",
		Settings: config.Settings{UndoLimit: 100, LogLevel: "warn", LogFormat: "text", Theme: config.Theme{Mode: "auto"}},
		Save:     func(_ string, _ config.Settings) error { return errors.New("boom") },
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(settingsSavedMsg{err: errors.New("boom")})
	if !strings.Contains(m.View().Content, "Save failed: boom") {
		t.Fatalf("view missing save error:\n%s", m.View().Content)
	}
}

func TestSettingsEnvOverrideNotice(t *testing.T) {
	pinTrueColor(t)
	t.Setenv("PARCHMENT_THEME", "dark")
	m := NewSettingsModel(SettingsConfig{
		Path:     "/tmp/parchment.toml",
		Settings: config.Settings{UndoLimit: 100, LogLevel: "warn", LogFormat: "text", Theme: config.Theme{Mode: "auto"}},
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Environment overrides") || !strings.Contains(view, "PARCHMENT_THEME=dark") {
		t.Fatalf("view missing env override notice:\n%s", view)
	}
}
