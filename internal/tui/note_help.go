package tui

func noteEditBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("find", []string{"ctrl+f"}, "Ctrl+F", "find", true),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("preview", []string{"f5"}, "F5", "Preview", true),
		hb("undo", []string{"ctrl+z"}, "Ctrl+Z", "undo", false),
		hb("redo", []string{"ctrl+r", "ctrl+y", "ctrl+shift+z"}, "Ctrl+R", "redo", false),
		hb("quit", []string{"esc", "ctrl+c"}, "Esc", "quit", false),
	}
}

func notePreviewBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("find", []string{"/", "ctrl+f"}, "Ctrl+F", "find", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("edit", []string{"f5", "esc"}, "F5", "Edit", true),
		hb("scroll", []string{"up", "down", "pgup", "pgdown", "home", "end"}, "↑/↓", "scroll", false),
		hb("nextMatch", []string{"n"}, "n", "next match", false),
		hb("prevMatch", []string{"N"}, "N", "previous match", false),
		hb("quit", []string{"q", "ctrl+c"}, "q", "quit", false),
	}
}

func (m *Model) noteBindings() (string, []helpBinding) {
	if m.previewing {
		return "Note Preview", notePreviewBindings()
	}
	return "Note Edit", noteEditBindings()
}

func (m *Model) noteStripParts() ([]helpBinding, string) {
	if m.previewing {
		return notePreviewBindings(), ""
	}
	state := "Editing note"
	if m.dirty() {
		state += " • unsaved"
	}
	return noteEditBindings(), state
}

func (m *Model) noteStrip() string {
	defs, prefix := m.noteStripParts()
	if prefix == "" {
		return shortHelpView(defs, m.width, m.theme)
	}
	return shortHelpWithPrefix(prefix, defs, m.width, m.theme)
}
