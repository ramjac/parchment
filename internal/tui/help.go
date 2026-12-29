package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

type helpBinding struct {
	id      string
	binding key.Binding
	short   bool
}

func hb(id string, keys []string, display, desc string, short bool) helpBinding {
	return helpBinding{
		id:      id,
		binding: key.NewBinding(key.WithKeys(keys...), key.WithHelp(display, desc)),
		short:   short,
	}
}

func helpBindingDef(id string) helpBinding {
	return hb(id, []string{"f1"}, "F1", "help", true)
}

func matchHelpKey(key string, defs []helpBinding) (string, bool) {
	for _, def := range defs {
		for _, candidate := range def.binding.Keys() {
			if candidate == key {
				return def.id, true
			}
		}
	}
	return "", false
}

func matchHelpID(msg tea.KeyPressMsg, defs []helpBinding) (string, bool) {
	for _, def := range defs {
		if key.Matches(msg, def.binding) {
			return def.id, true
		}
	}
	return "", false
}

func filterHelp(defs []helpBinding, ids ...string) []helpBinding {
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	out := make([]helpBinding, 0, len(ids))
	for _, def := range defs {
		if want[def.id] {
			out = append(out, def)
		}
	}
	return out
}

func helpByIDs(defs []helpBinding, ids ...string) []helpBinding {
	byID := make(map[string]helpBinding, len(defs))
	for _, def := range defs {
		byID[def.id] = def
	}
	out := make([]helpBinding, 0, len(ids))
	for _, id := range ids {
		if def, ok := byID[id]; ok {
			out = append(out, def)
		}
	}
	return out
}

func helpModel(theme Theme, width int) help.Model {
	m := help.New()
	m.SetWidth(width)
	m.ShortSeparator = " • "
	m.Ellipsis = "…"
	m.Styles = help.Styles{
		ShortKey:       theme.Chrome,
		ShortDesc:      theme.Muted,
		ShortSeparator: theme.Muted,
		Ellipsis:       theme.Muted,
		FullKey:        theme.Chrome,
		FullDesc:       theme.Muted,
		FullSeparator:  theme.Muted,
	}
	return m
}

func shortHelpView(defs []helpBinding, width int, theme Theme) string {
	var bindings []key.Binding
	for _, def := range defs {
		if def.short && def.binding.Enabled() {
			bindings = append(bindings, def.binding)
		}
	}
	if len(bindings) == 0 {
		return ""
	}
	return helpModel(theme, width).ShortHelpView(bindings)
}

func shortHelpWithPrefix(prefix string, defs []helpBinding, width int, theme Theme) string {
	if prefix == "" {
		return shortHelpView(defs, width, theme)
	}
	// Reserve room for the F1 hint first: the strip always gets at least
	// len("F1 help") columns, shortening the state text instead. The
	// separator "  ·  " is five columns wide.
	const separatorWidth = 5
	budget := width - separatorWidth - len("F1 help")
	if budget < 1 {
		return shortHelpView(defs, width, theme)
	}
	if runewidth.StringWidth(prefix) > budget {
		if cut := strings.LastIndex(prefix, "  ·  tracking "); cut > 0 {
			prefix = prefix[:cut]
		}
	}
	prefix = runewidth.Truncate(prefix, budget, "…")
	rest := width - runewidth.StringWidth(prefix) - separatorWidth
	if rest <= 0 {
		return prefix
	}
	strip := shortHelpView(defs, rest, theme)
	if strip == "" {
		return prefix
	}
	return prefix + "  ·  " + strip
}

type helpOverlay struct {
	open   bool
	scroll int
}

func (h *helpOverlay) handleKey(msg tea.KeyPressMsg, allowQuestion bool) bool {
	if h.open {
		switch msg.String() {
		case "f1", "esc", "?":
			h.open, h.scroll = false, 0
		case "up", "k":
			h.scroll = max(h.scroll-1, 0)
		case "down", "j":
			h.scroll++
		case "pgup":
			h.scroll = max(h.scroll-5, 0)
		case "pgdown":
			h.scroll += 5
		case "home":
			h.scroll = 0
		case "end":
			h.scroll = 1 << 30
		}
		return true
	}
	switch msg.String() {
	case "f1":
		h.open, h.scroll = true, 0
		return true
	case "?":
		if allowQuestion {
			h.open, h.scroll = true, 0
			return true
		}
	}
	return false
}

func (h *helpOverlay) handleWheel(msg mouseEvent) bool {
	if !h.open {
		return false
	}
	switch msg.Button {
	case mouseWheelDown:
		h.scroll++
	case mouseWheelUp:
		h.scroll = max(h.scroll-1, 0)
	}
	return true
}

func (h *helpOverlay) clampScroll(count, height int) {
	visible := max(max(height-5, 1)-2, 1)
	if count > visible {
		h.scroll = min(h.scroll, count-visible)
	} else {
		h.scroll = 0
	}
	h.scroll = max(h.scroll, 0)
}

func (h *helpOverlay) view(defs []helpBinding, title string, width, height int, theme Theme) string {
	rows := max(height-5, 1)
	visible := max(rows-2, 1)
	// Rendering is read-only: clamp a local copy, never mutate h.
	scroll := h.scroll
	if len(defs) > visible {
		scroll = min(scroll, len(defs)-visible)
	} else {
		scroll = 0
	}
	scroll = max(scroll, 0)
	var b strings.Builder
	b.WriteString(theme.Chrome.Render(runewidth.Truncate("Help — "+title, max(width-4, 1), "…")))
	for _, def := range defs[scroll:min(scroll+visible, len(defs))] {
		line := theme.Chrome.Render(def.binding.Help().Key) + "  " + theme.Muted.Render(def.binding.Help().Desc)
		b.WriteByte('\n')
		b.WriteString(ansi.Truncate(line, max(width-4, 1), "…"))
	}
	position := ""
	if len(defs) > visible {
		position = fmt.Sprintf("  %d/%d", scroll+1, len(defs))
	}
	b.WriteByte('\n')
	b.WriteString(theme.Muted.Render(runewidth.Truncate("↑/↓ scroll  ·  F1/Esc close"+position, max(width-4, 1), "…")))
	return b.String()
}
