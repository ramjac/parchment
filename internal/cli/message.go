package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/ramjac/parchment/internal/tui/theme"
)

// printWarning and printError are the single formatter for CLI warnings
// and errors. On a terminal they use a bold WARN/ERROR badge and a muted
// hint line; otherwise they print plain "warning:" / "error:" lines. All
// command output goes through these so wording stays consistent.
func printWarning(w io.Writer, message string, hints ...string) {
	printDiagnostic(w, "WARN", "warning", message, hints, outputColorEnabled(w))
}

func printError(w io.Writer, message string, hints ...string) {
	printDiagnostic(w, "ERROR", "error", message, hints, outputColorEnabled(w))
}

func printDiagnostic(w io.Writer, badge, plainBadge, message string, hints []string, styled bool) {
	if w == nil || message == "" {
		return
	}
	width := outputWidth(w)
	if !styled {
		for _, line := range wrapWords(message, width, 0, 2) {
			fmt.Fprintf(w, "%s: %s\n", plainBadge, line)
		}
		for _, hint := range hints {
			if hint != "" {
				fmt.Fprintf(w, "  %s\n", hint)
			}
		}
		return
	}
	style := helpStyle{enabled: true, dark: theme.AutoDark()}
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
		fmt.Fprintln(w, styleInlineCode(style, line))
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
