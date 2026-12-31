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

// styledTabLabel renders two tab labels with the active one as a button
// (Selection background) and the inactive one muted. The visible text is
// identical to the plain label, so hit-testing by display width is
// unaffected.
func styledTabLabel(first, second string, firstActive bool, th Theme) string {
	if firstActive {
		return th.Selection.Render(first) + " " + th.Muted.Render(second)
	}
	return th.Muted.Render(first) + " " + th.Selection.Render(second)
}

func appendTabs(header string, width int, plain, styled string) string {
	tabs := "  ·  " + plain
	if width > 0 && ansi.StringWidth(header)+ansi.StringWidth(tabs) > width {
		header = ansi.Truncate(header, max(width-ansi.StringWidth(tabs), 1), "…")
	}
	return header + "  ·  " + styled
}

// withEditPreviewTabs appends the tabs to a header line, truncating the
// header so the tabs stay visible in narrow terminals.
func withEditPreviewTabs(header string, width int, editing bool, th Theme) string {
	if editing {
		return appendTabs(header, width, "[Edit] Preview", styledTabLabel("[Edit]", "Preview", true, th))
	}
	return appendTabs(header, width, "Edit [Preview]", styledTabLabel("Edit", "[Preview]", false, th))
}

// editPreviewTabHit reports whether x falls on a tab label in the header
// produced by withEditPreviewTabs, and which tab it is. The separator
// between the header and the labels is not a target.
func editPreviewTabHit(x, width int, header string, editing bool) (wantEdit bool, ok bool) {
	if width <= 0 {
		return false, false
	}
	label := editPreviewTabLabel(editing)
	separator := "  ·  "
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
