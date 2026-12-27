package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ramjac/parchment/internal/config"
)

// SettingsConfig configures the standalone settings screen. Save defaults
// to config.Save; tests inject a fake.
type SettingsConfig struct {
	Path     string
	Settings config.Settings
	Save     func(path string, settings config.Settings) error
}

type settingsSavedMsg struct{ err error }

type settingsModel struct {
	path    string
	saved   config.Settings
	draft   config.Settings
	save    func(path string, settings config.Settings) error
	cursor  int
	width   int
	height  int
	status  string
	confirm bool
}

var settingsFields = []struct{ id, label string }{
	{"theme", "Theme"},
	{"undo", "Undo limit"},
	{"level", "Log level"},
	{"format", "Log format"},
	{"motion", "Reduced motion"},
}

var logLevels = []string{"debug", "info", "warn", "error", "off"}

func NewSettingsModel(cfg SettingsConfig) settingsModel {
	save := cfg.Save
	if save == nil {
		save = config.Save
	}
	draft := cfg.Settings
	if draft.Theme.Name == "" {
		if preset, ok := config.LookupBuiltInTheme(draft.Theme.Name); ok {
			draft.Theme.Name = preset.Name
		}
	}
	if draft.UndoLimit < 1 {
		draft.UndoLimit = 100
	}
	return settingsModel{path: cfg.Path, saved: draft, draft: draft, save: save}
}

func (m settingsModel) Init() tea.Cmd { return nil }

func (m *settingsModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case settingsSavedMsg:
		if msg.err != nil {
			m.status = "Save failed: " + msg.err.Error()
		} else {
			m.saved, m.status, m.confirm = m.draft, "Saved "+m.path, false
		}
	case tea.KeyPressMsg:
		return m, m.updateKey(msg)
	}
	return m, nil
}

func (m *settingsModel) updateKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	switch key {
	case "ctrl+c":
		return tea.Quit
	case "ctrl+s":
		path, draft, save := m.path, m.draft, m.save
		return func() tea.Msg { return settingsSavedMsg{err: save(path, draft)} }
	case "q", "esc":
		if m.dirty() && !m.confirm {
			m.confirm, m.status = true, "Unsaved changes — press q again to discard, or Ctrl+S to save"
			return nil
		}
		return tea.Quit
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
		m.confirm = false
	case "down", "j", "tab":
		m.cursor = min(m.cursor+1, len(settingsFields)-1)
		m.confirm = false
	case "shift+tab":
		m.cursor = max(m.cursor-1, 0)
		m.confirm = false
	case "left", "h":
		m.adjust(-1)
	case "right", "l", " ", "space":
		m.adjust(1)
	}
	return nil
}

func (m *settingsModel) adjust(dir int) {
	m.confirm = false
	switch settingsFields[m.cursor].id {
	case "theme":
		themes := config.BuiltInThemes()
		index := 0
		for i, theme := range themes {
			if theme.Name == m.draft.Theme.Name {
				index = i
			}
		}
		index = min(max(index+dir, 0), len(themes)-1)
		preset := themes[index]
		m.draft.Theme = config.Theme{
			Name: preset.Name, Mode: preset.Mode, Primary: preset.Primary,
			Border: preset.Border, Error: preset.Error, Selection: preset.Selection, Match: preset.Match,
		}
	case "undo":
		m.draft.UndoLimit = min(max(m.draft.UndoLimit+dir*10, 1), 10000)
	case "level":
		index := 0
		for i, level := range logLevels {
			if level == m.draft.LogLevel {
				index = i
			}
		}
		m.draft.LogLevel = logLevels[min(max(index+dir, 0), len(logLevels)-1)]
	case "format":
		if m.draft.LogFormat == "text" && dir > 0 || m.draft.LogFormat == "json" && dir < 0 {
			if m.draft.LogFormat == "text" {
				m.draft.LogFormat = "json"
			} else {
				m.draft.LogFormat = "text"
			}
		}
	case "motion":
		m.draft.ReducedMotion = !m.draft.ReducedMotion
	}
}

func (m settingsModel) dirty() bool { return m.draft != m.saved }

func (m settingsModel) value(field string) string {
	switch field {
	case "theme":
		if preset, ok := config.LookupBuiltInTheme(m.draft.Theme.Name); ok {
			return preset.Display + " (" + m.draft.Theme.Mode + ")"
		}
		return "Custom (" + m.draft.Theme.Mode + ")"
	case "undo":
		return strconv.Itoa(m.draft.UndoLimit)
	case "level":
		return m.draft.LogLevel
	case "format":
		return m.draft.LogFormat
	case "motion":
		if m.draft.ReducedMotion {
			return "on"
		}
		return "off"
	}
	return ""
}

func (m settingsModel) View() tea.View {
	view := tea.NewView(m.viewContent())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (m settingsModel) viewContent() string {
	preview := resolveTheme(m.draft.Theme)
	header := preview.Chrome.Render(glyphText("parchment  ·  Settings"))
	if m.tooSmall() {
		return glyphText("parchment — terminal too small (minimum 40×10)\nResize the terminal, or press q to quit.")
	}
	var rows []string
	for i, field := range settingsFields {
		marker := "  "
		style := preview.Muted
		if i == m.cursor {
			marker, style = "▸ ", preview.Chrome
		}
		rows = append(rows, style.Render(glyphText(marker+field.label+": "+m.value(field.id))))
	}
	rows = append(rows, "", preview.Chrome.Render(glyphText("Preview — "+m.value("theme"))))
	rows = append(rows,
		preview.Heading.Render("Heading — Sample Document"),
		preview.Link.Render("Link — example.com"),
		preview.Selection.Render("Selected text"),
		preview.Error.Render("Error: something went wrong"),
		preview.Match.Render("Find match")+"  "+preview.ActiveMatch.Render("active match"),
		preview.Chrome.Render(glyphText("Chrome — parchment · file.md")),
		preview.Muted.Render("Muted note"),
		preview.Code.Render("code sample"),
		lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(preview.FocusBorder).Render("bordered pane"),
	)
	if overrides := config.EnvOverrides(); len(overrides) > 0 {
		rows = append(rows, "", preview.Error.Render(glyphText("Environment overrides (win over the file until unset):")))
		for _, override := range overrides {
			rows = append(rows, preview.Muted.Render(glyphText(fmt.Sprintf("  %s=%s overrides %s", override.Name, override.Value, override.Field))))
		}
	}
	rows = append(rows, "", preview.Muted.Render(glyphText("Config: "+sanitizeTerminalLine(m.path))))
	content := strings.Join(rows, "\n")
	status := m.status
	if status == "" {
		status = "Ready"
	}
	if m.dirty() {
		status += "  ·  Unsaved changes"
	}
	return chromeLayout(m.width, m.height, header,
		glyphText("↑/↓ select  ·  ←/→ change  ·  Ctrl+S save  ·  q quit"),
		content, glyphText(status), focusedFrame("Settings", unsavedState(m.dirty()), ""), preview)
}

func (m settingsModel) tooSmall() bool { return m.width < 40 || m.height < 10 }

// RunSettings starts the standalone settings screen.
func RunSettings(ctx context.Context, cfg SettingsConfig) error {
	model := NewSettingsModel(cfg)
	options := []tea.ProgramOption{tea.WithContext(ctx)}
	program := tea.NewProgram(&model, options...)
	_, err := program.Run()
	return err
}
