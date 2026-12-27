package tui

func documentEditorBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("find", []string{"ctrl+f"}, "Ctrl+F", "find", true),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("preview", []string{"f5"}, "F5", "Preview", true),
		hb("toolbar", []string{"f2"}, "F2", "toolbar", true),
		hb("outline", []string{"f6"}, "F6", "outline", true),
		hb("toggleOutline", []string{"ctrl+o"}, "Ctrl+O", "toggle outline", false),
		hb("tracking", []string{"f3"}, "F3", "toggle tracking", true),
		hb("changes", []string{"f4"}, "F4", "review changes", true),
		hb("sheet", []string{"ctrl+shift+e"}, "Ctrl+Shift+E", "embedded sheet", false),
		hb("undo", []string{"ctrl+z"}, "Ctrl+Z", "undo", false),
		hb("redo", []string{"ctrl+r", "ctrl+y", "ctrl+shift+z"}, "Ctrl+R", "redo", false),
		hb("quit", []string{"esc", "ctrl+c"}, "Esc", "quit", false),
		hb("bold", []string{"alt+b"}, "Alt+B", "bold", false),
		hb("italic", []string{"alt+i"}, "Alt+I", "italic", false),
		hb("code", []string{"alt+c"}, "Alt+C", "inline code", false),
		hb("h1", []string{"alt+1"}, "Alt+1", "heading 1", false),
		hb("h2", []string{"alt+2"}, "Alt+2", "heading 2", false),
		hb("h3", []string{"alt+3"}, "Alt+3", "heading 3", false),
		hb("bullets", []string{"alt+l"}, "Alt+L", "bullets", false),
		hb("numbers", []string{"alt+n"}, "Alt+N", "numbered list", false),
		hb("quote", []string{"alt+q"}, "Alt+Q", "quote", false),
		hb("link", []string{"alt+k"}, "Alt+K", "link", false),
		hb("image", []string{"alt+m"}, "Alt+M", "image", false),
		hb("pagebreak", []string{"alt+p"}, "Alt+P", "page break", false),
		hb("break", []string{"alt+s"}, "Alt+S", "line break", false),
		hb("outlineUp", []string{"up", "k"}, "↑/k", "outline up", false),
		hb("outlineDown", []string{"down", "j"}, "↓/j", "outline down", false),
		hb("outlineJump", []string{"enter"}, "Enter", "jump to section", false),
		hb("toolbarPrev", []string{"left", "shift+tab", "up"}, "←", "previous toolbar item", false),
		hb("toolbarNext", []string{"right", "down"}, "→", "next toolbar item", false),
		hb("toolbarHome", []string{"home"}, "Home", "first toolbar item", false),
		hb("toolbarEnd", []string{"end"}, "End", "last toolbar item", false),
		hb("toolbarActivate", []string{"enter", "space"}, "Enter", "activate toolbar item", false),
	}
}

func documentReaderBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("edit", []string{"f5", "e"}, "F5", "Edit", true),
		hb("pages", []string{"p"}, "p", "Pages", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("find", []string{"/", "ctrl+f"}, "Ctrl+F", "find", true),
		hb("scrollDown", []string{"down", "j", "pgdown", "space"}, "↓", "scroll down", false),
		hb("scrollUp", []string{"up", "k", "pgup"}, "↑", "scroll up", false),
		hb("prevSection", []string{"{"}, "{", "previous section", false),
		hb("nextSection", []string{"}"}, "}", "next section", false),
		hb("first", []string{"home", "g"}, "g", "first", false),
		hb("last", []string{"end", "G"}, "G", "last", false),
		hb("changes", []string{"v", "f4"}, "v", "review changes", false),
		hb("undo", []string{"u", "ctrl+z"}, "u", "undo", false),
		hb("redo", []string{"ctrl+r"}, "Ctrl+R", "redo", false),
		hb("toggleOutline", []string{"ctrl+o"}, "Ctrl+O", "toggle outline", false),
		hb("nextMatch", []string{"n"}, "n", "next match", false),
		hb("prevMatch", []string{"N"}, "N", "previous match", false),
		hb("quit", []string{"esc", "q", "ctrl+c"}, "Esc", "home/quit", false),
	}
}

func documentPagesBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("edit", []string{"f5", "esc"}, "F5", "Edit", true),
		hb("continuous", []string{"p"}, "p", "continuous", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("find", []string{"/", "ctrl+f"}, "Ctrl+F", "find", true),
		hb("nextPage", []string{"right", "pgdown", "n", "]"}, "→", "next page", false),
		hb("prevPage", []string{"left", "pgup", "["}, "←", "previous page", false),
		hb("scrollDown", []string{"down", "j"}, "↓", "scroll down", false),
		hb("scrollUp", []string{"up", "k"}, "↑", "scroll up", false),
		hb("firstLine", []string{"home", "g"}, "g", "first line", false),
		hb("lastLine", []string{"end", "G"}, "G", "last line", false),
		hb("nextMatch", []string{"n"}, "n", "next match", false),
		hb("prevMatch", []string{"N"}, "N", "previous match", false),
		hb("quit", []string{"q", "ctrl+c"}, "q", "quit", false),
	}
}

func documentChangesListBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("back", []string{"esc", "left", "f4", "v", "q"}, "Esc", "back", true),
		hb("up", []string{"up", "k"}, "↑/k", "previous change", true),
		hb("down", []string{"down", "j"}, "↓/j", "next change", true),
		hb("review", []string{"enter"}, "Enter", "review", true),
		hb("acceptAll", []string{"A"}, "A", "accept all", false),
		hb("rejectAll", []string{"R"}, "R", "reject all", false),
	}
}

func documentChangesReviewBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("back", []string{"esc", "left", "q"}, "Esc", "back", true),
		hb("accept", []string{"a"}, "a", "accept", true),
		hb("reject", []string{"r"}, "r", "reject", true),
		hb("reviewScroll", []string{"up", "down", "j", "k", "pgup", "pgdown", "home", "end"}, "↑/↓", "scroll review", false),
	}
}

func documentChangesBindings() []helpBinding {
	return documentChangesListBindings()
}

func (s *documentsScreen) documentBindings() (string, []helpBinding) {
	switch {
	case s.showChanges:
		if s.reviewing {
			return "Document Change Review", documentChangesReviewBindings()
		}
		return "Document Changes", documentChangesListBindings()
	case s.reading && s.pagesMode:
		return "Document Pages", documentPagesBindings()
	case s.reading:
		return "Document Preview", documentReaderBindings()
	default:
		return "Document Edit", documentEditorBindings()
	}
}

func (s *documentsScreen) documentStrip() string {
	_, defs := s.documentBindings()
	if !s.reading && !s.showChanges {
		state := "Editing document"
		if s.dirty() {
			state += " • unsaved"
		}
		tracking := "off"
		if s.snapshot.Tracking {
			tracking = "on"
		}
		state += "  ·  tracking " + tracking
		return shortHelpWithPrefix(state, defs, s.width, s.theme)
	}
	if s.reading && !s.pagesMode {
		if s.prompt != promptNone {
			return "Enter export PDF  ·  Esc cancel"
		}
	}
	return shortHelpView(defs, s.width, s.theme)
}
