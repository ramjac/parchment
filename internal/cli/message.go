package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/colorprofile"

	"github.com/ramjac/parchment/internal/tui/theme"
)

// printWarning and printError are the single formatter for CLI warnings
// and errors. On a terminal they use a bold WARN/ERROR badge and a muted
// hint line; otherwise they print plain "warning:" / "error:" lines. All
// command output goes through these so wording stays consistent.
func printWarning(w io.Writer, message string, hints ...string) {
	printDiagnosticStyled(w, "WARN", "warning", message, hints, outputStyle(w))
}

func printError(w io.Writer, message string, hints ...string) {
	printDiagnosticStyled(w, "ERROR", "error", message, hints, outputStyle(w))
}

func printDiagnostic(w io.Writer, badge, plainBadge, message string, hints []string, styled bool) {
	style := helpStyle{enabled: styled, dark: theme.AutoDark(), profile: colorprofile.TrueColor}
	printDiagnosticStyled(w, badge, plainBadge, message, hints, style)
}

func printDiagnosticStyled(w io.Writer, badge, plainBadge, message string, hints []string, style helpStyle) {
	if w == nil || message == "" {
		return
	}
	width := outputWidth(w)
	if !style.enabled {
		fmt.Fprintf(w, "%s: %s\n", plainBadge, message)
		for _, hint := range hints {
			if hint != "" {
				fmt.Fprintf(w, "  %s\n", hint)
			}
		}
		return
	}
	badgeStyle := style.color(pickHex("#b42318", "#f87171", style.dark), true)
	if badge == "WARN" {
		badgeStyle = style.color(pickHex("#805500", "#f2c66d", style.dark), true)
	}
	prefix := "  " + badgeStyle(fmt.Sprintf("%-5s", badge)) + " "
	const indent = 8 // two spaces, five-wide badge, one space
	lines := wrapWords(message, width, indent, indent)
	for i, line := range lines {
		if i == 0 {
			fmt.Fprint(w, prefix)
		} else {
			fmt.Fprint(w, strings.Repeat(" ", indent))
		}
		fmt.Fprintln(w, line)
	}
	for _, hint := range hints {
		if hint == "" {
			continue
		}
		for _, line := range wrapWords(hint, width, indent, indent) {
			fmt.Fprintf(w, "%s%s\n", strings.Repeat(" ", indent), style.muted(styleInlineCode(style, line)))
		}
	}
}

// pickHex returns the dark-background variant when dark is set.
func pickHex(light, dark string, darkBackground bool) string {
	if darkBackground {
		return dark
	}
	return light
}
