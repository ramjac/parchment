package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	tuitheme "github.com/ramjac/parchment/internal/tui/theme"
)

// frameSpec carries the facts a frame border shows: the content name in the
// upper left, an optional short state in the upper right, and a position
// counter in the lower right. Focused frames use the focus border role and a
// bold title; unfocused frames use the muted border role.
type frameSpec struct {
	title   string
	state   string
	counter string
	focused bool
}

func focusedFrame(title, state, counter string) frameSpec {
	return frameSpec{title: title, state: state, counter: counter, focused: true}
}

func unsavedState(dirty bool) string {
	if dirty {
		return "● Unsaved"
	}
	return ""
}

// renderFrame draws content inside a bordered frame of exactly width by
// height cells, placing the spec's title, state, and counter in the borders.
// Content taller than the frame is truncated so the frame always occupies
// exactly height rows; callers size their content to the pane instead of
// relying on overflow. Border text is measured by display width; when space
// runs short the state goes first, then the counter, then the title is
// shortened with an ellipsis. At least one border character remains between
// the corners and any text.
func renderFrame(content string, width, height int, spec frameSpec, th tuitheme.Theme) string {
	if width < 4 || height < 2 {
		return ansi.Truncate(content, max(width, 0), "…")
	}
	ascii := terminalColorProfile == colorprofile.Ascii
	topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical := "┌", "┐", "└", "┘", "─", "│"
	if ascii {
		topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical = "+", "+", "+", "+", "-", "|"
	}
	borderColor := th.UnfocusedBorder
	titleStyle := th.Muted
	if spec.focused {
		borderColor = th.FocusBorder
		titleStyle = th.Chrome
		if ascii {
			titleStyle = titleStyle.Reverse(true)
		}
	}
	border := lipgloss.NewStyle().Foreground(borderColor)
	inner := width - 2

	left := ""
	if title := sanitizeTerminalLine(spec.title); title != "" {
		left = " " + title + " "
	}
	right := ""
	if state := sanitizeTerminalLine(spec.state); state != "" {
		right = state + " "
	}
	if runewidth.StringWidth(left)+runewidth.StringWidth(right) > inner-1 {
		right = ""
	}
	if runewidth.StringWidth(left) > inner-1 {
		left = " " + runewidth.Truncate(sanitizeTerminalLine(spec.title), max(inner-3, 0), "…") + " "
	}
	fill := inner - runewidth.StringWidth(left) - runewidth.StringWidth(right)
	if fill < 1 {
		fill = 1
	}
	var top strings.Builder
	top.WriteString(border.Render(topLeft))
	if left != "" {
		top.WriteString(titleStyle.Render(left))
	}
	top.WriteString(border.Render(strings.Repeat(horizontal, fill)))
	if right != "" {
		top.WriteString(th.Muted.Render(right))
	}
	top.WriteString(border.Render(topRight))

	counter := ""
	if c := sanitizeTerminalLine(spec.counter); c != "" {
		counter = c + " "
		if runewidth.StringWidth(counter) > inner-1 {
			counter = runewidth.Truncate(c, max(inner-2, 0), "…") + " "
		}
	}
	bottomFill := inner - runewidth.StringWidth(counter)
	if bottomFill < 1 {
		bottomFill = 1
	}
	var bottom strings.Builder
	bottom.WriteString(border.Render(bottomLeft))
	bottom.WriteString(border.Render(strings.Repeat(horizontal, bottomFill)))
	if counter != "" {
		bottom.WriteString(th.Muted.Render(counter))
	}
	bottom.WriteString(border.Render(bottomRight))

	rows := strings.Split(content, "\n")
	lines := make([]string, 0, height)
	lines = append(lines, top.String())
	for i := 0; i < height-2; i++ {
		var row string
		if i < len(rows) {
			row = rows[i]
		}
		row = ansi.Truncate(row, inner-2, "…")
		if pad := inner - 2 - ansi.StringWidth(row); pad > 0 {
			row += strings.Repeat(" ", pad)
		}
		lines = append(lines, border.Render(vertical)+" "+row+" "+border.Render(vertical))
	}
	lines = append(lines, bottom.String())
	return strings.Join(lines, "\n")
}

// frameTitle returns the file name for a frame title, falling back to the
// full path when the path has no base name.
func frameTitle(path string) string {
	if path == "" {
		return ""
	}
	if idx := strings.LastIndexAny(path, `/\`); idx >= 0 && idx+1 < len(path) {
		return path[idx+1:]
	}
	return path
}

// formatCount renders a counter number with thousands separators.
func formatCount(n int) string { return groupedCount(n) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func groupedCount(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	digits := itoa(n)
	var out strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(r)
	}
	if neg {
		return "-" + out.String()
	}
	return out.String()
}
