package editor

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2/compat"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/tui/theme"
)

func themedEditor(t *testing.T) (Model, theme.Theme) {
	t.Helper()
	previousProfile := compat.Profile
	compat.Profile = colorprofile.TrueColor
	t.Cleanup(func() { compat.Profile = previousProfile })
	styles := theme.Resolve(config.Theme{Mode: "dark"})
	ed := New()
	ed.SetTheme(styles)
	return ed, styles
}

func TestCursorLineBackgroundAndGutterFocusBar(t *testing.T) {
	ed, styles := themedEditor(t)
	ed.SetWidth(40)
	ed.SetHeight(3)
	ed.SetValue("one\ntwo\nthree")
	ed.Cursor = Point{Line: 1, Col: 3}

	view := ed.View()
	lines := strings.Split(ansi.Strip(view), "\n")
	if len(lines) != 3 || lines[0] != "  one" || lines[1] != "▌ two " || lines[2] != "  three" {
		t.Fatalf("gutter layout = %q, want blank gutter except focus bar on cursor line", lines)
	}
	if got := strings.Count(ansi.Strip(view), "▌"); got != 1 {
		t.Fatalf("focus bars = %d, want exactly 1", got)
	}
	if !strings.Contains(view, styles.CursorLine.Render("two")) {
		t.Fatalf("cursor line lacks cursor-line background: %q", view)
	}
	if strings.Contains(view, styles.CursorLine.Render("one")) || strings.Contains(view, styles.CursorLine.Render("three")) {
		t.Fatalf("non-cursor lines gained cursor-line background: %q", view)
	}
	if !strings.Contains(view, styles.FocusBar.Render("▌")) {
		t.Fatalf("focus bar lacks focus-bar style: %q", view)
	}
}

func TestBlurKeepsViewportAtTinySize(t *testing.T) {
	ed, _ := themedEditor(t)
	ed.SetWidth(7)
	ed.SetHeight(1)
	ed.SetValue("abcde")
	ed.Cursor = Point{Line: 0, Col: 5}
	_ = ed.Focus()
	ed.Blur()
	if ed.TopRowOffset != 0 {
		t.Fatalf("blur scrolled viewport: TopRowOffset=%d", ed.TopRowOffset)
	}
	if got := ansi.Strip(ed.View()); !strings.Contains(got, "abc") {
		t.Fatalf("blurred tiny editor rendered blank: %q", got)
	}
}

func TestCursorLineOnlyWhenFocused(t *testing.T) {
	ed, styles := themedEditor(t)
	ed.SetWidth(40)
	ed.SetHeight(3)
	ed.SetValue("one\ntwo\nthree")
	ed.Blur()

	view := ed.View()
	if got := ansi.Strip(view); got != "  one\n  two\n  three" {
		t.Fatalf("unfocused view = %q, want blank gutter prefix", got)
	}
	if strings.Contains(view, styles.CursorLine.Render("two")) || strings.Contains(view, styles.FocusBar.Render("▌")) {
		t.Fatalf("unfocused view gained cursor-line styling: %q", view)
	}
}

func TestCursorLinePrecedenceFindMatches(t *testing.T) {
	ed, styles := themedEditor(t)
	ed.SetWidth(40)
	ed.SetHeight(2)
	ed.SetValue("alpha beta alpha")
	if got := ed.SetSearch("alpha"); got != 2 {
		t.Fatalf("matches = %d, want 2", got)
	}
	// SetSearch activates the first match and puts the cursor on its line.
	view := ed.View()
	if !strings.Contains(view, styles.ActiveMatch.Render("alpha")) {
		t.Fatalf("active match did not win over cursor line: %q", view)
	}
	if !strings.Contains(view, styles.Match.Render("alpha")) {
		t.Fatalf("other match did not win over cursor line: %q", view)
	}
	if !strings.Contains(view, styles.CursorLine.Render(" beta ")) {
		t.Fatalf("unmatched text on cursor line lacks cursor-line background: %q", view)
	}
	if strings.Contains(view, styles.CursorLine.Render("alpha")) {
		t.Fatalf("cursor-line background obscured a Find match: %q", view)
	}
}

func TestCursorLinePrecedenceSelection(t *testing.T) {
	ed, styles := themedEditor(t)
	ed.SetWidth(40)
	ed.SetHeight(1)
	ed.SetValue("hello world")
	ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
	ed.Cursor = Point{Line: 0, Col: 5}

	view := ed.View()
	if !strings.Contains(view, styles.Selection.Render("hello")) {
		t.Fatalf("selection did not win over cursor line: %q", view)
	}
	if !strings.Contains(view, styles.CursorLine.Render(" world")) {
		t.Fatalf("unselected text on cursor line lacks cursor-line background: %q", view)
	}
	if strings.Contains(view, styles.CursorLine.Render("hello")) {
		t.Fatalf("cursor-line background obscured the selection: %q", view)
	}
}

func TestActiveMatchPrecedenceOverSelection(t *testing.T) {
	ed, styles := themedEditor(t)
	ed.SetWidth(40)
	ed.SetHeight(1)
	ed.SetValue("alpha beta")
	if got := ed.SetSearch("alpha"); got != 1 {
		t.Fatalf("matches = %d, want 1", got)
	}
	// Select the active match; the active match must still win.
	ed.Selection = Selection{Anchor: Point{Line: 0, Col: 0}, Active: true}
	ed.Cursor = Point{Line: 0, Col: 5}

	view := ed.View()
	if !strings.Contains(view, styles.ActiveMatch.Render("alpha")) {
		t.Fatalf("active match did not win over selection: %q", view)
	}
	if strings.Contains(view, styles.Selection.Render("alpha")) {
		t.Fatalf("selection obscured the active match: %q", view)
	}
}

func TestCursorLineEmptyLineShowsFocusBar(t *testing.T) {
	ed, _ := themedEditor(t)
	ed.SetWidth(40)
	ed.SetHeight(3)
	ed.SetValue("a\n\nb")
	ed.Cursor = Point{Line: 1, Col: 0}

	lines := strings.Split(ansi.Strip(ed.View()), "\n")
	if len(lines) != 3 || lines[1] != "▌  " {
		t.Fatalf("empty cursor line = %q, want focus bar row", lines)
	}
}

func TestSetThemeAppliesCursorLineAndFocusBarStyles(t *testing.T) {
	ed, styles := themedEditor(t)
	if ed.CursorLineStyle.Render("x") != styles.CursorLine.Render("x") {
		t.Fatalf("CursorLineStyle not applied from theme")
	}
	if ed.FocusBarStyle.Render("▌") != styles.FocusBar.Render("▌") {
		t.Fatalf("FocusBarStyle not applied from theme")
	}
}

func TestAsciiThemeUsesASCIIFocusBar(t *testing.T) {
	ed, _ := themedEditor(t)
	styles := theme.ResolveASCII(config.Theme{Mode: "dark"}, true)
	ed.SetTheme(styles)
	ed.SetWidth(40)
	ed.SetHeight(3)
	ed.SetValue("one\ntwo")
	if view := ansi.Strip(ed.View()); strings.Contains(view, "▌") || !strings.HasPrefix(strings.Split(view, "\n")[0], "| one") {
		t.Errorf("ASCII editor focus bar = %q", view)
	}
}
