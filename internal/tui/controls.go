package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

// hitRect is one clickable extent. x and y are relative to the origin of the
// string that drew it; width and height are in cells. Hit areas are returned
// alongside rendering so mouse handling cannot disagree with what is drawn.
type hitRect struct {
	x, y, width, height int
	action              string
}

func hitAt(areas []hitRect, x, y int) (string, bool) {
	for _, a := range areas {
		if x >= a.x && x < a.x+a.width && y >= a.y && y < a.y+a.height {
			return a.action, true
		}
	}
	return "", false
}

func buttonText(label string) string { return "[ " + label + " ]" }

func buttonWidth(label string) int { return runewidth.StringWidth(label) + 4 }

// renderButtons draws a row of padded buttons with one column between them.
// focus is the highlighted button index; actions identify each button.
func renderButtons(labels []string, actions []string, focus int, theme Theme) (string, []hitRect) {
	var b strings.Builder
	var areas []hitRect
	x := 0
	for i, label := range labels {
		if i > 0 {
			b.WriteByte(' ')
			x++
		}
		style := theme.Selection
		if i == focus {
			style = theme.Selection.Reverse(true).Bold(true)
		}
		b.WriteString(style.Render(buttonText(label)))
		areas = append(areas, hitRect{x: x, y: 0, width: buttonWidth(label), height: 1, action: actions[i]})
		x += buttonWidth(label)
	}
	return b.String(), areas
}

// renderChoiceRow draws a fixed choice as visible options. The selected
// option is bracketed and reversed; focused rows get a left focus bar.
func renderChoiceRow(label string, options []string, selected int, focused bool, theme Theme) (string, []hitRect) {
	marker := "  "
	if focused {
		marker = "▸ "
	}
	var b strings.Builder
	prefix := marker + label + ": "
	b.WriteString(prefix)
	x := len([]rune(prefix))
	var areas []hitRect
	for i, opt := range options {
		if i > 0 {
			b.WriteByte(' ')
			x++
		}
		style := theme.Selection
		if i == selected {
			style = theme.Selection.Reverse(true).Bold(true)
		}
		text := buttonText(opt)
		b.WriteString(style.Render(text))
		areas = append(areas, hitRect{x: x, y: 0, width: runewidth.StringWidth(text), height: 1, action: opt})
		x += runewidth.StringWidth(text)
	}
	return b.String(), areas
}

// renderToggle draws a boolean as glyph plus text, never color alone.
func renderToggle(label string, on bool, focused bool, theme Theme) string {
	marker := "  "
	if focused {
		marker = "▸ "
	}
	text := "○ Off"
	if on {
		text = "● On"
	}
	style := theme.Selection
	if focused {
		style = theme.Selection.Reverse(true).Bold(true)
	}
	return marker + label + ": " + style.Render(text)
}

// confirmFocus tracks which button of a two-button confirmation is focused.
// The cancel button is focused by default, so Enter never confirms a
// destructive action by accident. y/n remain accelerators.
type confirmFocus struct{ focus int }

func (c *confirmFocus) move(delta int) {
	c.focus = (c.focus + delta + 2) % 2
}

// handleKey returns (action, handled): action 0 cancels, 1 confirms.
// Navigation moves focus and returns handled=false so callers do not
// treat it as cancellation.
func (c *confirmFocus) handleKey(key string) (int, bool) {
	switch key {
	case "tab", "right", "down":
		c.move(1)
	case "shift+tab", "left", "up":
		c.move(-1)
	case "enter", "space", " ":
		return c.focus, true
	case "esc", "ctrl+c", "n", "N":
		return 0, true
	case "y", "Y":
		return 1, true
	default:
		return 0, false
	}
	return 0, false
}

func (c *confirmFocus) reset() { c.focus = 0 }

// renderConfirmButtons draws Cancel and the (destructive) confirm button.
func (c *confirmFocus) render(cancelLabel, confirmLabel string, theme Theme) (string, []hitRect) {
	return renderButtons([]string{cancelLabel, confirmLabel}, []string{"cancel", "confirm"}, c.focus, theme)
}

// discardStatus renders the discard confirmation as visible buttons. The
// focused button is marked with a left bar; the original quit key remains an
// accelerator that confirms on its second press.
func discardStatus(focus int) string {
	keep, discard := "[ Keep editing ]", "[ Discard and close ]"
	if focus == 0 {
		keep = "▸ " + keep
	} else {
		discard = "▸ " + discard
	}
	return "Unsaved changes: " + keep + " " + discard + " — Tab focus, Enter confirm"
}

// pickerOption is one visible choice in a picker.
type pickerOption struct {
	label       string
	value       string
	accelerator string
}

// picker is a small visible-choice list: arrows/Tab move, Enter selects,
// Esc cancels, and the accelerator (for example p or 1c) selects directly.
type picker struct {
	title         string
	options       []pickerOption
	selected      int
	pendingNote   string
	pendingPrefix string
}

func (p *picker) move(delta int) {
	if len(p.options) == 0 {
		return
	}
	p.selected = (p.selected + delta + len(p.options)) % len(p.options)
}

// handleKey returns (value, selected, handled). selected is false when the
// key only moved the selection or was unhandled; value is set on selection.
// A leading key of a two-key accelerator (for example 2 then c, or c
// then b) is buffered until the following key completes it.
func (p *picker) handleKey(key string) (string, bool, bool) {
	if p.pendingPrefix != "" {
		pending := p.pendingPrefix
		p.pendingPrefix = ""
		if v, ok := p.acceleratorMatch(pending + key); ok {
			return v, true, true
		}
	}
	switch key {
	case "down", "tab", "right":
		p.move(1)
		return "", false, true
	case "up", "shift+tab", "left":
		p.move(-1)
		return "", false, true
	case "enter", "space", " ":
		if len(p.options) == 0 {
			return "", false, true
		}
		return p.options[p.selected].value, true, true
	case "esc":
		return "", false, true
	}
	if len(key) == 1 {
		for _, opt := range p.options {
			if len(opt.accelerator) > 1 && opt.accelerator[0] == key[0] {
				p.pendingPrefix = key
				return "", false, true
			}
		}
	}
	if v, ok := p.acceleratorMatch(key); ok {
		return v, true, true
	}
	return "", false, false
}

func (p *picker) acceleratorMatch(key string) (string, bool) {
	for _, opt := range p.options {
		if opt.accelerator != "" && strings.EqualFold(key, opt.accelerator) {
			return opt.value, true
		}
	}
	return "", false
}

// view draws the title and one row per option. The selected row is marked
// with a left bar and a non-color cue; accelerators are shown in parentheses.
func (p *picker) view(theme Theme, width int) string {
	lines := []string{theme.Heading.Render(p.title)}
	if p.pendingNote != "" {
		lines = append(lines, theme.Muted.Render(ansi.Truncate(p.pendingNote, max(width, 1), "…")))
	}
	for i, opt := range p.options {
		marker := "  "
		label := opt.label
		if opt.accelerator != "" {
			label += " (" + opt.accelerator + ")"
		}
		if i == p.selected {
			marker = "▸ "
			label = theme.Selection.Reverse(true).Bold(true).Render(label)
		}
		lines = append(lines, ansi.Truncate(marker+label, max(width, 1), "…"))
	}
	return strings.Join(lines, "\n")
}

// renderPDFButtons draws the Export/Cancel actions under a PDF path input.
// focus is -1 when the input has focus, otherwise the button index.
func renderPDFButtons(focus int, theme Theme) (string, []hitRect) {
	return renderButtons([]string{"Export", "Cancel"}, []string{"export", "cancel"}, focus, theme)
}

// renderOverwriteButtons draws Cancel/Overwrite for a PDF overwrite confirm.
// focus is the confirmFocus index (0 cancel, 1 overwrite).
func renderOverwriteButtons(focus int, theme Theme) (string, []hitRect) {
	return renderButtons([]string{"Cancel", "Overwrite"}, []string{"cancel", "confirm"}, focus, theme)
}

// buttonHitAt reports the action of a button row rendered by renderButtons
// at absolute screen row `row`, given the click's absolute x. x is first
// shifted by the pane's left border and padding (2 cells).
func buttonHitAt(x, y, row int, labels, actions []string, focus int, theme Theme) (string, bool) {
	if y != row {
		return "", false
	}
	_, areas := renderButtons(labels, actions, focus, theme)
	return hitAt(areas, x-2, 0)
}

// fieldErrorLine renders a validation message in the error role, keeping the
// text (not color) as the signal that the field is invalid.
func fieldErrorLine(message string, theme Theme) string {
	return theme.Error.Render("! " + message)
}
