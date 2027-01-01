package tui

import (
	"fmt"
	"strconv"
	"strings"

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
		binding: key.NewBinding(key.WithKeys(keys...), key.WithHelp(glyphText(display), desc)),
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

// stripButtonLabel is the button text for one strip entry: its key and
// action, so a button always shows the shortcut it performs.
func stripButtonLabel(def helpBinding) string {
	return def.binding.Help().Key + " " + def.binding.Help().Desc
}

// visibleStripButtons selects the short, enabled bindings that fit in width
// after prefix, in order. Rendering and hit-testing share it so the drawn
// buttons and their hit areas cannot disagree.
func visibleStripButtons(defs []helpBinding, width int, prefix string) ([]helpBinding, string, int) {
	rendered := prefix
	if rendered != "" && runewidth.StringWidth(rendered) > width {
		rendered = runewidth.Truncate(rendered, max(width, 1), ellipsis())
	}
	prefixWidth := 0
	if rendered != "" {
		prefixWidth = runewidth.StringWidth(rendered) + runewidth.StringWidth(glyphText("  ·  "))
	}
	var out []helpBinding
	used := prefixWidth
	for _, def := range defs {
		if !def.short || !def.binding.Enabled() {
			continue
		}
		w := buttonWidth(stripButtonLabel(def))
		if len(out) > 0 && used+1+w > width {
			break
		}
		if len(out) > 0 {
			used++ // one column between buttons
		}
		out = append(out, def)
		used += w
	}
	return out, rendered, prefixWidth
}

func renderStripButtons(buttons []helpBinding, theme Theme) string {
	labels := make([]string, len(buttons))
	for i, def := range buttons {
		labels[i] = stripButtonLabel(def)
	}
	line, _ := renderButtons(labels, labels, -1, theme)
	return line
}

// shortHelpView renders the shortcut strip as a row of filled buttons, one
// per short binding, each labelled with its key and action.
func shortHelpView(defs []helpBinding, width int, theme Theme) string {
	buttons, _, _ := visibleStripButtons(defs, width, "")
	if len(buttons) == 0 {
		return ""
	}
	return renderStripButtons(buttons, theme)
}

func shortHelpWithPrefix(prefix string, defs []helpBinding, width int, theme Theme) string {
	buttons, rendered, _ := visibleStripButtons(defs, width, prefix)
	if len(buttons) == 0 {
		return rendered
	}
	if rendered == "" {
		return renderStripButtons(buttons, theme)
	}
	return rendered + glyphText("  ·  ") + renderStripButtons(buttons, theme)
}

// stripButtonHit reports which visible strip button x falls on.
func stripButtonHit(x int, defs []helpBinding, width int, prefix string) (helpBinding, bool) {
	buttons, _, prefixWidth := visibleStripButtons(defs, width, prefix)
	cx := prefixWidth
	for i, def := range buttons {
		if i > 0 {
			cx++
		}
		if x >= cx && x < cx+buttonWidth(stripButtonLabel(def)) {
			return def, true
		}
		cx += buttonWidth(stripButtonLabel(def))
	}
	return helpBinding{}, false
}

// keyPressFromString builds the key press for a binding key string such as
// "ctrl+s", "alt+b", "f5", "shift+tab", or a single rune, so a strip button
// click performs exactly what pressing that key would.
func keyPressFromString(s string) (tea.KeyPressMsg, bool) {
	parts := strings.Split(s, "+")
	var mod tea.KeyMod
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(p) {
		case "ctrl":
			mod |= tea.ModCtrl
		case "alt":
			mod |= tea.ModAlt
		case "shift":
			mod |= tea.ModShift
		case "meta":
			mod |= tea.ModMeta
		default:
			return tea.KeyPressMsg{}, false
		}
	}
	base := parts[len(parts)-1]
	msg := tea.KeyPressMsg{Mod: mod}
	switch strings.ToLower(base) {
	case "esc", "escape":
		msg.Code = tea.KeyEsc
	case "enter", "return":
		msg.Code = tea.KeyEnter
	case "tab":
		msg.Code = tea.KeyTab
	case "space":
		msg.Code = tea.KeySpace
	case "up":
		msg.Code = tea.KeyUp
	case "down":
		msg.Code = tea.KeyDown
	case "left":
		msg.Code = tea.KeyLeft
	case "right":
		msg.Code = tea.KeyRight
	case "home":
		msg.Code = tea.KeyHome
	case "end":
		msg.Code = tea.KeyEnd
	case "pgup", "pageup":
		msg.Code = tea.KeyPgUp
	case "pgdown", "pagedown":
		msg.Code = tea.KeyPgDown
	case "backspace":
		msg.Code = tea.KeyBackspace
	case "delete":
		msg.Code = tea.KeyDelete
	default:
		if len(base) == 2 && (base[0] == 'f' || base[0] == 'F') {
			if n, err := strconv.Atoi(base[1:]); err == nil {
				switch n {
				case 1:
					msg.Code = tea.KeyF1
				case 2:
					msg.Code = tea.KeyF2
				case 3:
					msg.Code = tea.KeyF3
				case 4:
					msg.Code = tea.KeyF4
				case 5:
					msg.Code = tea.KeyF5
				case 6:
					msg.Code = tea.KeyF6
				case 7:
					msg.Code = tea.KeyF7
				case 8:
					msg.Code = tea.KeyF8
				case 9:
					msg.Code = tea.KeyF9
				case 10:
					msg.Code = tea.KeyF10
				case 11:
					msg.Code = tea.KeyF11
				case 12:
					msg.Code = tea.KeyF12
				default:
					return tea.KeyPressMsg{}, false
				}
				return msg, true
			}
		}
		runes := []rune(base)
		if len(runes) != 1 {
			return tea.KeyPressMsg{}, false
		}
		msg.Code = runes[0]
		if mod == 0 {
			msg.Text = base
		}
		return msg, true
	}
	return msg, true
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

func (h *helpOverlay) view(defs []helpBinding, title string, width, height int, theme Theme) string {
	rows := max(height-5, 1)
	visible := max(rows-2, 1)
	if len(defs) > visible {
		h.scroll = min(h.scroll, len(defs)-visible)
	} else {
		h.scroll = 0
	}
	h.scroll = max(h.scroll, 0)
	var b strings.Builder
	b.WriteString(theme.Chrome.Render(runewidth.Truncate(glyphText("Help — "+title), max(width-4, 1), ellipsis())))
	for _, def := range defs[h.scroll:min(h.scroll+visible, len(defs))] {
		line := theme.Chrome.Render(def.binding.Help().Key) + "  " + theme.Muted.Render(def.binding.Help().Desc)
		b.WriteByte('\n')
		b.WriteString(ansi.Truncate(line, max(width-4, 1), ellipsis()))
	}
	position := ""
	if len(defs) > visible {
		position = fmt.Sprintf("  %d/%d", h.scroll+1, len(defs))
	}
	b.WriteByte('\n')
	b.WriteString(theme.Muted.Render(runewidth.Truncate(glyphText("↑/↓ scroll  ·  F1/Esc close")+position, max(width-4, 1), ellipsis())))
	return b.String()
}
