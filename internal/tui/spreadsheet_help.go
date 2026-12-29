package tui

func spreadsheetBrowseBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("up", []string{"up", "k"}, "↑/k", "move up", true),
		hb("down", []string{"down", "j"}, "↓/j", "move down", true),
		hb("left", []string{"left", "h"}, "←/h", "move left", false),
		hb("right", []string{"right", "l"}, "→/l", "move right", false),
		hb("pageUp", []string{"pgup"}, "PgUp", "page up", false),
		hb("pageDown", []string{"pgdown"}, "PgDn", "page down", false),
		hb("home", []string{"home"}, "Home", "first column", false),
		hb("end", []string{"end"}, "End", "last column", false),
		hb("edit", []string{"enter", "e"}, "Enter", "edit cell", true),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("undo", []string{"u", "ctrl+z"}, "u", "undo", false),
		hb("redo", []string{"ctrl+r", "ctrl+y", "ctrl+shift+z"}, "Ctrl+R", "redo", false),
		hb("clear", []string{"delete", "backspace"}, "Del", "clear cell", false),
		hb("sheet", []string{"tab", "shift+tab"}, "Tab", "next sheet", false),
		hb("formulas", []string{"f"}, "f", "toggle formulas", false),
		hb("select", []string{"v"}, "v", "range select", false),
		hb("span", []string{"m"}, "m", "span range", false),
		hb("split", []string{"M"}, "M", "split span", false),
		hb("chart", []string{"g"}, "g", "chart", false),
		hb("copy", []string{"y"}, "y", "copy", false),
		hb("paste", []string{"p"}, "p", "paste", false),
		hb("pasteText", []string{"P"}, "P", "paste text", false),
		hb("delete", []string{"d"}, "d", "delete…", false),
		hb("insert", []string{"i"}, "i", "insert…", false),
		hb("find", []string{"/", "ctrl+f"}, "Ctrl+F", "find", false),
		hb("nextMatch", []string{"n"}, "n", "next match", false),
		hb("prevMatch", []string{"N"}, "N", "previous match", false),
		hb("reload", []string{"r"}, "r", "reload", false),
		hb("chartRef", []string{"ctrl+shift+r"}, "Ctrl+Shift+R", "insert chart reference", false),
		hb("quit", []string{"esc", "q", "ctrl+c"}, "Esc", "quit", false),
	}
}

func spreadsheetEditBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("commit", []string{"enter"}, "Enter", "stage cell", true),
		hb("commitDown", []string{"shift+enter", "alt+enter"}, "Shift+Enter", "stage and move down", false),
		hb("save", []string{"ctrl+s"}, "Ctrl+S", "save", true),
		hb("pdf", []string{"ctrl+p"}, "Ctrl+P", "PDF", true),
		hb("cancel", []string{"esc"}, "Esc", "cancel edit", true),
		hb("quit", []string{"ctrl+c"}, "Ctrl+C", "quit", false),
	}
}

func spreadsheetDeleteBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("delRow", []string{"r"}, "r", "delete row", true),
		hb("delCol", []string{"c"}, "c", "delete column", true),
		hb("delSheet", []string{"s"}, "s", "delete sheet", true),
		hb("cancel", []string{"esc"}, "Esc", "cancel", true),
	}
}

func spreadsheetInsertBindings() []helpBinding {
	return []helpBinding{
		helpBindingDef("help"),
		hb("insRow", []string{"r"}, "r", "insert row", true),
		hb("insCol", []string{"c"}, "c", "insert column", true),
		hb("cancel", []string{"esc"}, "Esc", "cancel", true),
	}
}

func (m *spreadsheetModel) spreadsheetBindings() (string, []helpBinding) {
	switch {
	case m.pendingShortcut == "d":
		return "Spreadsheet Delete", spreadsheetDeleteBindings()
	case m.pendingShortcut == "i":
		return "Spreadsheet Insert", spreadsheetInsertBindings()
	case m.editing:
		return "Spreadsheet Edit", spreadsheetEditBindings()
	case m.embedded:
		defs := filterHelp(spreadsheetBrowseBindings(), "help", "chartRef", "up", "down", "left", "right", "edit", "save", "sheet", "quit")
		for i := range defs {
			defs[i].short = true
		}
		return "Spreadsheet (embedded)", defs
	case !m.loaded:
		defs := filterHelp(spreadsheetBrowseBindings(), "help", "reload", "quit")
		for i := range defs {
			defs[i].short = true
		}
		return "Spreadsheet", defs
	case m.selecting:
		defs := helpByIDs(spreadsheetBrowseBindings(), "help", "edit", "chart", "span", "copy", "quit", "up", "down", "left", "right")
		for i := range defs {
			defs[i].short = true
		}
		return "Spreadsheet Range", defs
	default:
		return "Spreadsheet", spreadsheetBrowseBindings()
	}
}

func (m *spreadsheetModel) spreadsheetStrip() string {
	_, defs := m.spreadsheetBindings()
	return shortHelpView(defs, m.width, m.theme)
}
