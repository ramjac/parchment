package document

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ramjac/parchment/internal/artifactfile"
)

// PageBreakMarkup starts a new page. Layout directives are HTML comments so
// ordinary Markdown tools ignore them and the body stays readable.
const PageBreakMarkup = "<!-- parchment:page-break -->"

// ColumnBreakMarkup advances to the next column of a multicolumn section.
const ColumnBreakMarkup = "<!-- parchment:column-break -->"

// SectionBreakMarkup returns a section break that sets the column count for
// the text that follows. A continuous break stays on the current page.
func SectionBreakMarkup(columns int, continuous bool) string {
	markup := fmt.Sprintf("<!-- parchment:section-break columns=%d", columns)
	if continuous {
		markup += " continuous"
	}
	return markup + " -->"
}

var directiveRE = regexp.MustCompile(`^\s*<!--\s*parchment:(page-break|column-break|section-break)((?:\s+[a-z]+(?:=[0-9]+)?)*)\s*-->\s*$`)

type directiveKind int

const (
	pageBreak directiveKind = iota + 1
	sectionBreak
	columnBreak
)

type directive struct {
	kind       directiveKind
	columns    int // zero means one column
	continuous bool
}

func parseDirective(line string) (directive, bool) {
	match := directiveRE.FindStringSubmatch(line)
	if match == nil {
		return directive{}, false
	}
	d := directive{kind: pageBreak}
	if match[1] == "section-break" {
		d.kind = sectionBreak
	} else if match[1] == "column-break" {
		d.kind = columnBreak
	}
	for _, attribute := range strings.Fields(match[2]) {
		name, value, _ := strings.Cut(attribute, "=")
		switch name {
		case "columns":
			if n, err := strconv.Atoi(value); err == nil {
				d.columns = min(max(n, 1), MaxColumns)
			}
		case "continuous":
			d.continuous = true
		}
	}
	return d, true
}

// ValidateColumnBreakInsertion checks the section surrounding an insertion.
// before and after are the Markdown on either side of the replaced selection.
func ValidateColumnBreakInsertion(before, after string) error {
	before = strings.ReplaceAll(before, "\r\n", "\n")
	body := before + "\n\n" + ColumnBreakMarkup + "\n\n" + after
	insertedLine := strings.Count(before, "\n") + 2
	columns, count, targetColumns, targetCount := 1, 0, 0, 0
	fence, found, inTarget := "", false, false
	for i, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if fence != "" {
			if fenceCloser(line, fence) {
				fence = ""
			}
			continue
		}
		if marker, ok := fenceOpener(line); ok {
			fence = marker
			continue
		}
		d, ok := parseDirective(line)
		if !ok {
			continue
		}
		switch d.kind {
		case sectionBreak:
			if inTarget {
				targetCount = count
				inTarget = false
			}
			columns, count = 1, 0
			if d.continuous && d.columns > 0 {
				columns = d.columns
			}
		case columnBreak:
			count++
			if i == insertedLine {
				found, inTarget, targetColumns = true, true, columns
			}
		}
	}
	if inTarget {
		targetCount = count
	}
	if !found {
		return fmt.Errorf("column breaks cannot be inserted inside a code block")
	}
	if targetColumns < 2 {
		return fmt.Errorf("column breaks require a multicolumn section")
	}
	if targetCount >= targetColumns {
		return fmt.Errorf("a %d-column section can have at most %d column breaks", targetColumns, targetColumns-1)
	}
	return nil
}

// ValidateBreaks checks manually edited and imported layout directives.
func ValidateBreaks(body string) error {
	if !strings.Contains(body, "parchment:column-break") && !strings.Contains(body, "parchment:section-break") {
		return nil
	}
	columns, count := 1, 0
	fence := ""
	for {
		line, rest, more := strings.Cut(body, "\n")
		line = strings.TrimSuffix(line, "\r")
		if fence != "" {
			if fenceCloser(line, fence) {
				fence = ""
			}
		} else if marker, ok := fenceOpener(line); ok {
			fence = marker
		} else if d, ok := parseDirective(line); ok {
			switch d.kind {
			case sectionBreak:
				columns, count = 1, 0
				if d.columns > 1 && !d.continuous {
					return fmt.Errorf("multicolumn sections require a continuous section break")
				}
				if d.columns > 0 {
					columns = d.columns
				}
			case columnBreak:
				count++
				if columns < 2 {
					return fmt.Errorf("column breaks require a multicolumn section")
				}
				if count >= columns {
					return fmt.Errorf("a %d-column section can have at most %d column breaks", columns, columns-1)
				}
			}
		}
		if !more {
			break
		}
		body = rest
	}
	return nil
}

// fenceOpener returns the code fence marker that a line opens, if any. The
// marker is the full run of fence characters so closers can be matched by
// character and length.
func fenceOpener(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	for _, fenceChar := range []byte{'`', '~'} {
		run := 0
		for run < len(trimmed) && trimmed[run] == fenceChar {
			run++
		}
		if run >= 3 {
			return trimmed[:run], true
		}
	}
	return "", false
}

// fenceCloser reports whether a line closes the fence opened by marker. A
// closing fence uses the same character, is at least as long as the opening
// fence, and carries no info string.
func fenceCloser(line, marker string) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < len(marker) || trimmed[0] != marker[0] {
		return false
	}
	return strings.Trim(trimmed, string(marker[0])) == ""
}

// run is consecutive text laid out with one column count, followed by the
// break that ends it.
type run struct {
	columns int
	lines   []string
	// end is zero at the end of the document.
	end directiveKind
	// continuous reports that the following section starts on the same page.
	continuous bool
}

// splitRuns divides a Markdown body at layout directives. Directives inside
// fenced code blocks are ordinary text.
func splitRuns(body string) []run {
	body = artifactfile.StripPrivateBlocks(body)
	columns := 1
	current := run{columns: columns}
	var runs []run
	fence := ""
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if fence != "" {
			if fenceCloser(line, fence) {
				fence = ""
			}
			current.lines = append(current.lines, line)
			continue
		}
		if marker, ok := fenceOpener(line); ok {
			fence = marker
			current.lines = append(current.lines, line)
			continue
		}
		d, ok := parseDirective(line)
		if !ok {
			current.lines = append(current.lines, line)
			continue
		}
		current.end, current.continuous = d.kind, d.kind == sectionBreak && d.continuous
		runs = append(runs, current)
		if d.kind == sectionBreak {
			columns = 1
			if d.continuous && d.columns > 0 {
				columns = d.columns
			}
		}
		current = run{columns: columns}
	}
	return append(runs, current)
}
