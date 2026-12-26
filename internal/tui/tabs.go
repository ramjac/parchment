package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// editPreviewTabLabel renders the Edit/Preview tabs for a header, marking
// the current tab in brackets so it is identifiable without color.
func editPreviewTabLabel(editing bool) string {
	if editing {
		return "[Edit] Preview"
	}
	return "Edit [Preview]"
}

// withEditPreviewTabs appends the tabs to a header line, truncating the
// header so the tabs stay visible in narrow terminals.
func withEditPreviewTabs(header string, width int, editing bool) string {
	tabs := glyphText("  ·  ") + editPreviewTabLabel(editing)
	if width > 0 && ansi.StringWidth(header)+ansi.StringWidth(tabs) > width {
		header = ansi.Truncate(header, max(width-ansi.StringWidth(tabs), 1), ellipsis())
	}
	return header + tabs
}

// editPreviewTabHit reports whether x falls on a tab label in the header
// produced by withEditPreviewTabs, and which tab it is. The separator
// between the header and the labels is not a target.
func editPreviewTabHit(x, width int, header string, editing bool) (wantEdit bool, ok bool) {
	if width <= 0 {
		return false, false
	}
	label := editPreviewTabLabel(editing)
	separator := glyphText("  ·  ")
	start := ansi.StringWidth(header)
	if start+ansi.StringWidth(separator)+ansi.StringWidth(label) > width {
		start = max(width-ansi.StringWidth(separator)-ansi.StringWidth(label), 0)
	}
	rel := x - start - ansi.StringWidth(separator)
	if rel < 0 || rel >= ansi.StringWidth(label) {
		return false, false
	}
	first := strings.IndexByte(label, ' ')
	if rel <= first {
		return true, true
	}
	return false, true
}
