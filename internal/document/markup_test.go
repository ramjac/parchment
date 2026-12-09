package document

import (
	"testing"
)

func TestSectionBreakMarkup(t *testing.T) {
	tests := []struct {
		name       string
		columns    int
		continuous bool
		want       string
	}{
		{
			name:       "default columns, not continuous",
			columns:    1,
			continuous: false,
			want:       "<!-- parchment:section-break columns=1 -->",
		},
		{
			name:       "multiple columns, not continuous",
			columns:    2,
			continuous: false,
			want:       "<!-- parchment:section-break columns=2 -->",
		},
		{
			name:       "default columns, continuous",
			columns:    1,
			continuous: true,
			want:       "<!-- parchment:section-break columns=1 continuous -->",
		},
		{
			name:       "multiple columns, continuous",
			columns:    3,
			continuous: true,
			want:       "<!-- parchment:section-break columns=3 continuous -->",
		},
		{
			name:       "zero columns, not continuous",
			columns:    0,
			continuous: false,
			want:       "<!-- parchment:section-break columns=0 -->",
		},
		{
			name:       "zero columns, continuous",
			columns:    0,
			continuous: true,
			want:       "<!-- parchment:section-break columns=0 continuous -->",
		},
		{
			name:       "negative columns, not continuous",
			columns:    -1,
			continuous: false,
			want:       "<!-- parchment:section-break columns=-1 -->",
		},
		{
			name:       "negative columns, continuous",
			columns:    -1,
			continuous: true,
			want:       "<!-- parchment:section-break columns=-1 continuous -->",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SectionBreakMarkup(tt.columns, tt.continuous)
			if got != tt.want {
				t.Errorf("SectionBreakMarkup(%d, %v) = %q; want %q", tt.columns, tt.continuous, got, tt.want)
			}
		})
	}
}

func TestParseDirective(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantOk   bool
		wantKind directiveKind
		wantCols int
		wantCont bool
	}{
		{
			name:     "column break",
			line:     ColumnBreakMarkup,
			wantOk:   true,
			wantKind: columnBreak,
		},
		{
			name:     "page break",
			line:     "<!-- parchment:page-break -->",
			wantOk:   true,
			wantKind: pageBreak,
		},
		{
			name:     "page break with spaces",
			line:     "  <!--   parchment:page-break   -->  ",
			wantOk:   true,
			wantKind: pageBreak,
		},
		{
			name:     "section break default",
			line:     "<!-- parchment:section-break -->",
			wantOk:   true,
			wantKind: sectionBreak,
		},
		{
			name:     "section break columns",
			line:     "<!-- parchment:section-break columns=2 -->",
			wantOk:   true,
			wantKind: sectionBreak,
			wantCols: 2,
		},
		{
			name:     "section break continuous",
			line:     "<!-- parchment:section-break continuous -->",
			wantOk:   true,
			wantKind: sectionBreak,
			wantCont: true,
		},
		{
			name:     "section break columns and continuous",
			line:     "<!-- parchment:section-break columns=3 continuous -->",
			wantOk:   true,
			wantKind: sectionBreak,
			wantCols: 3,
			wantCont: true,
		},
		{
			name:     "section break continuous and columns",
			line:     "<!-- parchment:section-break continuous columns=2 -->",
			wantOk:   true,
			wantKind: sectionBreak,
			wantCols: 2,
			wantCont: true,
		},
		{
			name:     "invalid columns (too high clamped to MaxColumns)",
			line:     "<!-- parchment:section-break columns=10 -->",
			wantOk:   true,
			wantKind: sectionBreak,
			wantCols: MaxColumns,
		},
		{
			name:     "invalid columns (too low clamped to 1)",
			line:     "<!-- parchment:section-break columns=0 -->",
			wantOk:   true,
			wantKind: sectionBreak,
			wantCols: 1,
		},
		{
			name:   "invalid columns string (regex fail)",
			line:   "<!-- parchment:section-break columns=foo -->",
			wantOk: false,
		},
		{
			name:   "unknown attribute (regex fail)",
			line:   "<!-- parchment:section-break unknown=true -->",
			wantOk: false,
		},
		{
			name:     "unknown attribute matching regex",
			line:     "<!-- parchment:section-break unknown -->",
			wantOk:   true,
			wantKind: sectionBreak,
		},
		{
			name:   "invalid directive",
			line:   "<!-- parchment:invalid -->",
			wantOk: false,
		},
		{
			name:   "ordinary comment",
			line:   "<!-- just a comment -->",
			wantOk: false,
		},
		{
			name:   "ordinary text",
			line:   "hello world",
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseDirective(tt.line)
			if ok != tt.wantOk {
				t.Fatalf("parseDirective(%q) ok = %v; want %v", tt.line, ok, tt.wantOk)
			}
			if !ok {
				return
			}
			if got.kind != tt.wantKind {
				t.Errorf("parseDirective(%q) kind = %v; want %v", tt.line, got.kind, tt.wantKind)
			}
			if got.columns != tt.wantCols {
				t.Errorf("parseDirective(%q) columns = %d; want %d", tt.line, got.columns, tt.wantCols)
			}
			if got.continuous != tt.wantCont {
				t.Errorf("parseDirective(%q) continuous = %v; want %v", tt.line, got.continuous, tt.wantCont)
			}
		})
	}
}

func TestValidateColumnBreakInsertion(t *testing.T) {
	tests := []struct {
		name, before, after string
		wantErr             bool
	}{
		{"single column", "text", "", true},
		{"section columns", SectionBreakMarkup(3, true), ColumnBreakMarkup, false},
		{"later break counts", SectionBreakMarkup(2, true), ColumnBreakMarkup, true},
		{"earlier break counts", SectionBreakMarkup(2, true) + "\n" + ColumnBreakMarkup, "", true},
		{"page does not reset section", SectionBreakMarkup(2, true) + "\n" + ColumnBreakMarkup + "\n" + PageBreakMarkup, "", true},
		{"new section resets count", SectionBreakMarkup(2, true) + "\n" + ColumnBreakMarkup + "\n" + SectionBreakMarkup(2, true), "", false},
		{"fenced break ignored", SectionBreakMarkup(2, true) + "\n```\n" + ColumnBreakMarkup + "\n```\n", "", false},
		{"inside fence", SectionBreakMarkup(2, true) + "\n```\ntext", "\n```", true},
		{"directive inside long fence", SectionBreakMarkup(2, true) + "\n\n````\n```\n" + ColumnBreakMarkup + "\n```\n````", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateColumnBreakInsertion(tt.before, tt.after)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

func TestSectionColumnRules(t *testing.T) {
	body := "one\n" + SectionBreakMarkup(2, true) + "\ntwo\n" +
		"<!-- parchment:section-break continuous -->\nthree\n" +
		SectionBreakMarkup(3, true) + "\nfour\n" + SectionBreakMarkup(1, false) + "\nfive"
	runs := splitRuns(body)
	for i, want := range []int{1, 2, 1, 3, 1} {
		if runs[i].columns != want {
			t.Fatalf("run %d has %d columns, want %d", i, runs[i].columns, want)
		}
	}
	if err := ValidateBreaks(body); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBreaks(SectionBreakMarkup(2, false)); err == nil {
		t.Fatal("accepted a non-continuous multicolumn section")
	}
	if err := ValidateBreaks("```\n" + SectionBreakMarkup(2, false) + "\n```"); err != nil {
		t.Fatalf("rejected a fenced example: %v", err)
	}
	fencedExample := "````markdown\n```\n" + ColumnBreakMarkup + "\n```\n````"
	if err := ValidateBreaks(fencedExample); err != nil {
		t.Fatalf("rejected a directive example inside a longer fence: %v", err)
	}
	if runs := splitRuns(fencedExample); len(runs) != 1 {
		t.Fatalf("splitRuns broke a longer fence into %d runs", len(runs))
	}
}

func TestFenceOpener(t *testing.T) {
	tests := []struct {
		name       string
		line       string
		wantMarker string
		wantOk     bool
	}{
		{
			name:       "backticks",
			line:       "```go",
			wantMarker: "```",
			wantOk:     true,
		},
		{
			name:       "backticks with leading spaces",
			line:       "  ```",
			wantMarker: "```",
			wantOk:     true,
		},
		{
			name:       "tildes",
			line:       "~~~bash",
			wantMarker: "~~~",
			wantOk:     true,
		},
		{
			name:       "tildes with leading spaces",
			line:       "  ~~~",
			wantMarker: "~~~",
			wantOk:     true,
		},
		{
			name:       "four backticks",
			line:       "````go",
			wantMarker: "````",
			wantOk:     true,
		},
		{
			name:       "five tildes",
			line:       "~~~~~",
			wantMarker: "~~~~~",
			wantOk:     true,
		},
		{
			name:   "not a fence (fewer backticks)",
			line:   "``go",
			wantOk: false,
		},
		{
			name:   "not a fence (fewer tildes)",
			line:   "~~bash",
			wantOk: false,
		},
		{
			name:   "ordinary text",
			line:   "hello world",
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fenceOpener(tt.line)
			if ok != tt.wantOk {
				t.Fatalf("fenceOpener(%q) ok = %v; want %v", tt.line, ok, tt.wantOk)
			}
			if got != tt.wantMarker {
				t.Errorf("fenceOpener(%q) = %q; want %q", tt.line, got, tt.wantMarker)
			}
		})
	}
}

func TestFenceCloser(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		marker string
		want   bool
	}{
		{name: "exact close", line: "```", marker: "```", want: true},
		{name: "longer close", line: "````", marker: "```", want: true},
		{name: "shorter close", line: "```", marker: "````", want: false},
		{name: "info string close", line: "```go", marker: "```", want: false},
		{name: "other character", line: "~~~", marker: "```", want: false},
		{name: "surrounding spaces", line: "  ~~~  ", marker: "~~~", want: true},
		{name: "empty line", line: "", marker: "```", want: false},
		{name: "mixed characters", line: "```~~~", marker: "```", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fenceCloser(tt.line, tt.marker); got != tt.want {
				t.Fatalf("fenceCloser(%q, %q) = %v; want %v", tt.line, tt.marker, got, tt.want)
			}
		})
	}
}

func TestSplitRuns(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantLen  int
		wantRuns []run
	}{
		{
			name: "empty body",
			body: "",
			wantRuns: []run{
				{columns: 1, lines: []string{""}},
			},
		},
		{
			name: "no directives",
			body: "line 1\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1", "line 2"}},
			},
		},
		{
			name: "page break",
			body: "line 1\n<!-- parchment:page-break -->\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1"}, end: pageBreak},
				{columns: 1, lines: []string{"line 2"}},
			},
		},
		{
			name: "section break default columns",
			body: "line 1\n<!-- parchment:section-break -->\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1"}, end: sectionBreak},
				{columns: 1, lines: []string{"line 2"}},
			},
		},
		{
			name: "section break custom columns",
			body: "line 1\n<!-- parchment:section-break columns=3 continuous -->\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1"}, end: sectionBreak, continuous: true},
				{columns: 3, lines: []string{"line 2"}},
			},
		},
		{
			name: "section break continuous",
			body: "line 1\n<!-- parchment:section-break continuous -->\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1"}, end: sectionBreak, continuous: true},
				{columns: 1, lines: []string{"line 2"}},
			},
		},
		{
			name: "directive inside fenced block",
			body: "```markdown\n<!-- parchment:page-break -->\n```\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"```markdown", "<!-- parchment:page-break -->", "```", "line 2"}},
			},
		},
		{
			name: "windows line endings",
			body: "line 1\r\n<!-- parchment:page-break -->\r\nline 2",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1"}, end: pageBreak},
				{columns: 1, lines: []string{"line 2"}},
			},
		},
		{
			name: "multiple directives",
			body: "part 1\n<!-- parchment:section-break columns=2 continuous -->\npart 2\n<!-- parchment:page-break -->\npart 3",
			wantRuns: []run{
				{columns: 1, lines: []string{"part 1"}, end: sectionBreak, continuous: true},
				{columns: 2, lines: []string{"part 2"}, end: pageBreak},
				{columns: 2, lines: []string{"part 3"}}, // columns persists until next section-break
			},
		},
		{
			name: "trailing directive",
			body: "line 1\n<!-- parchment:page-break -->",
			wantRuns: []run{
				{columns: 1, lines: []string{"line 1"}, end: pageBreak},
				{columns: 1, lines: nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitRuns(tt.body)
			if len(got) != len(tt.wantRuns) {
				t.Fatalf("splitRuns() returned %d runs; want %d", len(got), len(tt.wantRuns))
			}
			for i := range got {
				if got[i].columns != tt.wantRuns[i].columns {
					t.Errorf("run %d columns = %d; want %d", i, got[i].columns, tt.wantRuns[i].columns)
				}
				if len(got[i].lines) != len(tt.wantRuns[i].lines) {
					t.Errorf("run %d lines length = %d; want %d", i, len(got[i].lines), len(tt.wantRuns[i].lines))
				} else {
					for j := range got[i].lines {
						if got[i].lines[j] != tt.wantRuns[i].lines[j] {
							t.Errorf("run %d line %d = %q; want %q", i, j, got[i].lines[j], tt.wantRuns[i].lines[j])
						}
					}
				}
				if got[i].end != tt.wantRuns[i].end {
					t.Errorf("run %d end = %v; want %v", i, got[i].end, tt.wantRuns[i].end)
				}
				if got[i].continuous != tt.wantRuns[i].continuous {
					t.Errorf("run %d continuous = %v; want %v", i, got[i].continuous, tt.wantRuns[i].continuous)
				}
			}
		})
	}
}
