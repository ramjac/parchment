package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/config"
	tuitheme "github.com/ramjac/parchment/internal/tui/theme"
)

func TestRenderFramePlacesTitleStateAndCounterInBorders(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	theme := tuitheme.Resolve(config.Theme{Mode: "dark"})
	view := renderFrame("hello", 40, 5, focusedFrame("report.md", "● Unsaved", "Line 12/1,024"), theme)
	lines := strings.Split(ansi.Strip(view), "\n")
	if len(lines) != 5 {
		t.Fatalf("frame height = %d lines, want 5:\n%s", len(lines), view)
	}
	for i, line := range lines {
		if len([]rune(line)) != 40 {
			t.Errorf("line %d width = %d, want 40: %q", i, len([]rune(line)), line)
		}
	}
	if !strings.HasPrefix(lines[0], "┌ report.md ") || !strings.HasSuffix(lines[0], "● Unsaved ┐") {
		t.Errorf("top border missing title/state: %q", lines[0])
	}
	if !strings.HasSuffix(lines[4], "Line 12/1,024 ┘") {
		t.Errorf("bottom border missing counter: %q", lines[4])
	}
	if !strings.Contains(lines[1], "hello") {
		t.Errorf("content missing: %q", lines[2])
	}
}

func TestRenderFrameDropsStateBeforeShorteningTitle(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	theme := tuitheme.Resolve(config.Theme{Mode: "dark"})
	// Width 20: title + state cannot both fit; state goes first.
	view := renderFrame("x", 20, 3, focusedFrame("a-very-long-report-name.md", "● Unsaved", "Line 1/2"), theme)
	top := strings.Split(ansi.Strip(view), "\n")[0]
	if strings.Contains(top, "Unsaved") {
		t.Errorf("state should be dropped at narrow width: %q", top)
	}
	if !strings.HasPrefix(top, "┌ ") || !strings.HasSuffix(top, "─┐") || !strings.Contains(top, "a-very") || !strings.Contains(top, "…") {
		t.Errorf("title should be shortened with ellipsis, keeping a border char: %q", top)
	}
}

func TestRenderFrameFocusUsesFocusBorderRole(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	theme := tuitheme.Resolve(config.Theme{Mode: "dark"})
	focused := renderFrame("x", 20, 3, focusedFrame("a.md", "", "1/2"), theme)
	unfocused := renderFrame("x", 20, 3, frameSpec{title: "a.md", counter: "1/2"}, theme)
	if !strings.Contains(focused, "38;2;143;216;201") {
		t.Errorf("focused frame does not use focus border color: %q", focused)
	}
	if !strings.Contains(unfocused, "38;2;100;169;154") {
		t.Errorf("unfocused frame does not use unfocused border color: %q", unfocused)
	}
	if focused == unfocused {
		t.Error("focused and unfocused frames render identically")
	}
}

func TestRenderFrameAsciiProfileUsesASCIIBorders(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.Ascii
	t.Cleanup(func() { terminalColorProfile = previous })
	theme := tuitheme.Resolve(config.Theme{Mode: "dark"})
	view := renderFrame("x", 20, 3, focusedFrame("a.md", "", "1/2"), theme)
	plain := ansi.Strip(view)
	if strings.ContainsAny(plain, "┌└┐┘─│") {
		t.Errorf("Ascii frame uses Unicode borders: %q", plain)
	}
	if !strings.HasPrefix(strings.Split(plain, "\n")[0], "+ a.md") || !strings.HasSuffix(strings.Split(plain, "\n")[2], "1/2 +") {
		t.Errorf("Ascii frame missing title/counter: %q", plain)
	}
}

func TestFormatCountGroupsThousands(t *testing.T) {
	for _, tt := range []struct {
		in   int
		want string
	}{{0, "0"}, {42, "42"}, {999, "999"}, {1000, "1,000"}, {4031, "4,031"}, {1234567, "1,234,567"}} {
		if got := formatCount(tt.in); got != tt.want {
			t.Errorf("formatCount(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRenderFrameTruncatesOverflowToHeight(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	theme := tuitheme.Resolve(config.Theme{Mode: "dark"})
	view := renderFrame("l1\nl2\nl3\nl4\nl5", 20, 3, focusedFrame("a.md", "", "1/2"), theme)
	lines := strings.Split(ansi.Strip(view), "\n")
	if len(lines) != 3 {
		t.Fatalf("frame height = %d lines, want 3:\n%s", len(lines), view)
	}
	if !strings.HasPrefix(lines[2], "└") || !strings.HasSuffix(lines[2], "1/2 ┘") {
		t.Errorf("bottom border missing after truncation: %q", lines[2])
	}
}

func TestOutlinePaneKeepsLongHeadingsOnOneRow(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	theme := tuitheme.Resolve(config.Theme{Mode: "dark"})
	rendered := outlinePane([]string{"Outline", "› A Very Long Heading That Exceeds The Pane"}, 26, theme)
	lines := strings.Split(ansi.Strip(rendered), "\n")
	if len(lines) != 2 {
		t.Fatalf("outline pane wrapped a heading:\n%s", rendered)
	}
	for _, line := range lines {
		if len([]rune(line)) != 26 {
			t.Errorf("outline row width = %d, want 26: %q", len([]rune(line)), line)
		}
	}
	if !strings.HasSuffix(lines[1], "… │") {
		t.Errorf("long heading should be truncated with an ellipsis: %q", lines[1])
	}
}
