package tui

func presentationBrowseBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("next", []string{"right", "l", "n", "space", "pgdown"}, "→", "next slide", true),
		hb("prev", []string{"left", "h", "p", "pgup"}, "←", "previous slide", true),
		hb("scrollDown", []string{"down", "j"}, "↓", "scroll down", false),
		hb("scrollUp", []string{"up", "k"}, "↑", "scroll up", false),
		hb("first", []string{"home", "g"}, "g", "first slide", false),
		hb("last", []string{"end", "G"}, "G", "last slide", false),
		hb("edit", []string{"enter", "e", "f5"}, "F5", "Edit", true),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("notes", []string{"s"}, "s", "toggle notes", false),
		hb("font", []string{"f"}, "f", "font picker", false),
		hb("transport", []string{"H"}, "H", "toggle transport row", false),
		hb("find", []string{"/", "ctrl+f"}, "Ctrl+F", "find", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("undo", []string{"u", "ctrl+z"}, "u", "undo", false),
		hb("redo", []string{"ctrl+r", "ctrl+y", "ctrl+shift+z"}, "Ctrl+R", "redo", false),
		hb("reload", []string{"r"}, "r", "reload", false),
		hb("nextMatch", []string{"n"}, "n", "next match", false),
		hb("prevMatch", []string{"N"}, "N", "previous match", false),
		hb("quit", []string{"q", "esc", "ctrl+c"}, "q", "quit", false),
	}
}

func presentationEditBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("find", []string{"ctrl+f"}, "Ctrl+F", "find", true),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("preview", []string{"f5"}, "F5", "Preview", true),
		hb("sheet", []string{"ctrl+shift+e"}, "Ctrl+Shift+E", "embedded sheet", false),
		hb("undo", []string{"ctrl+z"}, "Ctrl+Z", "undo", false),
		hb("redo", []string{"ctrl+r", "ctrl+y", "ctrl+shift+z"}, "Ctrl+R", "redo", false),
		hb("previewEsc", []string{"esc"}, "Esc", "Preview", true),
		hb("quit", []string{"ctrl+c"}, "Ctrl+C", "quit", false),
	}
}

func (m *presentationModel) presentationBindings() (string, []helpBinding) {
	if m.editing {
		return "Presentation Edit", presentationEditBindings()
	}
	return "Presentation Preview", presentationBrowseBindings()
}

func (m *presentationModel) presentationStrip() string {
	_, defs := m.presentationBindings()
	if !m.editing && !m.find.visible {
		for i := range defs {
			if defs[i].id == "next" {
				defs[i].binding.SetHelp("→", "next slide (n: next match in Find)")
			}
		}
	}
	if !m.editing && !m.loaded {
		defs = filterHelp(defs, "help", "reload", "quit")
		for i := range defs {
			defs[i].short = true
		}
	}
	return shortHelpView(defs, m.width, m.theme)
}
