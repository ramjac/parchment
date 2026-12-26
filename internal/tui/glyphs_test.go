package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func withProfile(t *testing.T, profile colorprofile.Profile) {
	t.Helper()
	previous := terminalColorProfile
	terminalColorProfile = profile
	t.Cleanup(func() { terminalColorProfile = previous })
}

func TestGlyphTextAsciiProfileTransliteratesChromeGlyphs(t *testing.T) {
	withProfile(t, colorprofile.Ascii)
	got := glyphText("↑/↓ scroll  ·  ● Unsaved  ·  Working…  ·  “Saved”  ·  40×10  ·  ▸ focus")
	want := "^/v scroll  -  * Unsaved  -  Working...  -  \"Saved\"  -  40x10  -  > focus"
	if got != want {
		t.Errorf("glyphText = %q, want %q", got, want)
	}
	if got := ellipsis(); got != "..." {
		t.Errorf("Ascii ellipsis = %q, want %q", got, "...")
	}
	if got := focusMarker(); got != "> " {
		t.Errorf("Ascii focusMarker = %q, want %q", got, "> ")
	}
	if got := asciiProgressBar(0.5); got != "[##########----------]" {
		t.Errorf("asciiProgressBar(0.5) = %q", got)
	}
}

func TestGlyphTextLeavesOtherProfilesAndUserTextAlone(t *testing.T) {
	withProfile(t, colorprofile.TrueColor)
	if got := glyphText("↑/↓ ● …"); got != "↑/↓ ● …" {
		t.Errorf("TrueColor glyphText changed input: %q", got)
	}
	if got := ellipsis(); got != "…" {
		t.Errorf("TrueColor ellipsis = %q", got)
	}
	withProfile(t, colorprofile.Ascii)
	// Accented prose is not a chrome glyph and must survive.
	if got := glyphText("café résumé"); got != "café résumé" {
		t.Errorf("glyphText altered user text: %q", got)
	}
}

func TestAsciiProfileUnsavedStateAndHelp(t *testing.T) {
	withProfile(t, colorprofile.Ascii)
	if got := unsavedState(true); got != "* Unsaved" {
		t.Errorf("unsavedState = %q, want %q", got, "* Unsaved")
	}
	def := hb("up", []string{"up", "k"}, "↑/k", "move up", true)
	if got := def.binding.Help().Key; got != "^/k" {
		t.Errorf("help display = %q, want ^/k", got)
	}
	plain := ansi.Strip(shortHelpView([]helpBinding{def}, 40, testTheme()))
	if strings.ContainsAny(plain, "↑•…") {
		t.Errorf("Ascii short help contains non-ASCII glyphs: %q", plain)
	}
}

func TestAsciiProfileActivitySuccessAndToggle(t *testing.T) {
	withProfile(t, colorprofile.Ascii)
	a := newActivity()
	a.notify(activitySuccess, "Saved", 0)
	if got := a.View(); got != "OK Saved" {
		t.Errorf("Ascii activity success = %q, want %q", got, "OK Saved")
	}
	if got := renderToggle("Tracking", true, false, testTheme()); strings.Contains(ansi.Strip(got), "●") {
		t.Errorf("Ascii toggle uses ●: %q", got)
	}
	if got := discardStatus(0); strings.Contains(got, "▸") || !strings.Contains(got, "> [ Keep") {
		t.Errorf("Ascii discardStatus = %q", got)
	}
}
