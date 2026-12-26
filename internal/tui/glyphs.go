package tui

import (
	"strings"

	"github.com/charmbracelet/colorprofile"
)

// asciiProfile reports whether the terminal is on the Ascii color profile,
// the one place glyph fallback is decided. All glyph fallbacks reuse
// terminalColorProfile; no terminal capability queries are made.
func asciiProfile() bool { return terminalColorProfile == colorprofile.Ascii }

// ellipsis returns the truncation marker for the current profile.
func ellipsis() string {
	if asciiProfile() {
		return "..."
	}
	return "…"
}

// asciiGlyphReplacements maps the UI glyphs used by chrome (never user
// content) to ASCII equivalents. Only these known glyphs are translated;
// other non-ASCII text, such as accented letters in titles or prose, is
// left untouched.
var asciiGlyphReplacements = []struct{ from, to string }{
	{"…", "..."},
	{"•", "*"},
	{"·", "-"},
	{"↑", "^"},
	{"↓", "v"},
	{"←", "<"},
	{"→", ">"},
	{"▸", ">"},
	{"›", ">"},
	{"●", "*"},
	{"○", "o"},
	{"✓", "OK"},
	{"—", "-"},
	{"–", "-"},
	{"─", "-"},
	{"│", "|"},
	{"┃", "|"},
	{"┆", "|"},
	{"┊", "|"},
	{"┌", "+"},
	{"┐", "+"},
	{"└", "+"},
	{"┘", "+"},
	{"▌", "|"},
	{"◆", "#"},
	{"“", `"`},
	{"”", `"`},
	{"×", "x"},
	{"̶", ""},
}

// glyphText transliterates known UI glyphs to ASCII when the Ascii profile
// is active, and returns s unchanged otherwise. Apply it only to chrome
// strings (headers, status, help, markers), never to user content.
func glyphText(s string) string {
	if !asciiProfile() {
		return s
	}
	for _, r := range asciiGlyphReplacements {
		s = strings.ReplaceAll(s, r.from, r.to)
	}
	return s
}

// asciiProgressBar renders a determinate fraction as an ASCII bar.
func asciiProgressBar(frac float64) string {
	const width = 20
	filled := 0
	if frac > 0 {
		filled = int(frac*width + 0.5)
	}
	filled = max(0, min(filled, width))
	return "[" + strings.Repeat("#", filled) + strings.Repeat("-", width-filled) + "]"
}

// focusMarker returns the focused-row marker for the current profile.
func focusMarker() string {
	if asciiProfile() {
		return "> "
	}
	return "▸ "
}
