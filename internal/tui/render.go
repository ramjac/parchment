package tui

import (
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/term"
	"github.com/muesli/termenv"

	"github.com/ramjac/parchment/internal/tui/theme"
)

// terminalColorProfile is derived from environment variables only. It must
// not run colorprofile.Detect: on a TTY that shells out to `tmux info`
// (with no timeout) and reads terminfo, so an unresponsive tmux server
// blocks startup before the first view. The trade-off is that a terminal
// whose TrueColor support is visible only in terminfo (no COLORTERM, TERM
// suffix, or known TERM name) is reported at its environment level.
var terminalColorProfile = detectTerminalColorProfile(os.Stdout, os.Environ())

func detectTerminalColorProfile(output *os.File, env []string) colorprofile.Profile {
	isTTY := output != nil && term.IsTerminal(output.Fd())
	for _, entry := range env {
		if key, value, ok := strings.Cut(entry, "="); ok && key == "TTY_FORCE" {
			if forced, err := strconv.ParseBool(value); err == nil && forced {
				isTTY = true
			}
		}
	}
	return terminalColorProfileFor(env, isTTY)
}

func terminalColorProfileFor(env []string, isTTY bool) colorprofile.Profile {
	if isTTY {
		return colorprofile.Env(env)
	}
	// Redirected output is NoTTY unless CLICOLOR_FORCE requests color,
	// matching colorprofile.Detect's env-only result for non-TTY output.
	// Env assumes a TTY, so it would let NO_COLOR override the forced
	// profile; Detect's NO_COLOR check is TTY-gated, so drop NO_COLOR
	// before delegating to Env in the forced case.
	if !envBool(env, "CLICOLOR_FORCE") {
		return colorprofile.NoTTY
	}
	forced := env[:0:0]
	for _, entry := range env {
		if key, _, ok := strings.Cut(entry, "="); !ok || key != "NO_COLOR" {
			forced = append(forced, entry)
		}
	}
	return colorprofile.Env(forced)
}

func envBool(env []string, key string) bool {
	// Last occurrence wins, matching colorprofile's environ map.
	parsed, found := false, false
	for _, entry := range env {
		if name, value, ok := strings.Cut(entry, "="); ok && name == key {
			parsed, _ = strconv.ParseBool(value)
			found = true
		}
	}
	return found && parsed
}

func repaintImageFrame(view string, frame uint64) string {
	tag := "\x1b_PARCHMENT-REFRESH:" + strconv.FormatUint(frame, 10) + "\x1b\\"
	lines := strings.Split(view, "\n")
	for i := range lines {
		lines[i] += tag
	}
	return strings.Join(lines, "\n")
}

func renderMarkdown(content string, width int, theme theme.Theme) string {
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(theme.Markdown),
		glamour.WithPreservedNewLines(),
		glamour.WithColorProfile(glamourColorProfile(terminalColorProfile)),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return content
	}

	out, err := r.Render(content)
	if err != nil {
		return content
	}

	return strings.TrimRight(out, "\n")
}

func glamourColorProfile(profile colorprofile.Profile) termenv.Profile {
	switch profile {
	case colorprofile.TrueColor:
		return termenv.TrueColor
	case colorprofile.ANSI256:
		return termenv.ANSI256
	case colorprofile.ANSI:
		return termenv.ANSI
	default:
		return termenv.Ascii
	}
}
