package tui

func imageBrowseBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("crop", []string{"c"}, "c", "crop", true),
		hb("resize", []string{"r"}, "r", "resize", true),
		hb("saveAs", []string{"s"}, "s", "save as", true),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("undo", []string{"u"}, "u", "undo", false),
		hb("redo", []string{"ctrl+r"}, "Ctrl+R", "redo", false),
		hb("quit", []string{"q", "esc", "ctrl+c"}, "q", "quit", false),
	}
}

func imageFormBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("fieldNext", []string{"tab"}, "Tab", "next field", true),
		hb("fieldPrev", []string{"shift+tab"}, "Shift+Tab", "previous field", true),
		hb("submit", []string{"enter"}, "Enter", "submit", true),
		hb("cancel", []string{"esc", "ctrl+c"}, "Esc", "cancel", true),
	}
}

func imageConfirmBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("focus", []string{"tab", "left", "right"}, "Tab", "focus button", true),
		hb("activate", []string{"enter", "space"}, "Enter", "activate button", true),
		hb("confirm", []string{"y", "Y"}, "y", "confirm", true),
		hb("cancel", []string{"n", "N", "esc", "ctrl+c"}, "n", "cancel", true),
	}
}

func (m *imageModel) imageBindings() (string, []helpBinding) {
	switch {
	case m.prompt == imageConfirmSave || m.prompt == imageConfirmQuit:
		return "Image Confirm", imageConfirmBindings()
	case len(m.fields) > 0:
		return "Image Form", imageFormBindings()
	default:
		return "Image", imageBrowseBindings()
	}
}

func (m *imageModel) imageStrip() string {
	_, defs := m.imageBindings()
	return shortHelpView(defs, m.width, m.theme)
}
