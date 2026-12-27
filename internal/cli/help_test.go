package cli

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"
)

func findCommand(t *testing.T, root *cobra.Command, path ...string) *cobra.Command {
	t.Helper()
	cmd := root
	for _, name := range path {
		var next *cobra.Command
		for _, child := range cmd.Commands() {
			if child.Name() == name {
				next = child
			}
		}
		if next == nil {
			t.Fatalf("command %v not found under %s", path, cmd.CommandPath())
		}
		cmd = next
	}
	return cmd
}

func TestHelpPlainWithInjectedStreams(t *testing.T) {
	c := newCLI(t)
	t.Setenv("COLUMNS", "")
	t.Setenv("NO_COLOR", "")
	out, errOut, err := c.runWithStderr("--help")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "\x1b[") || strings.Contains(errOut, "\x1b[") {
		t.Fatalf("plain help contains ANSI escapes: %q", out)
	}
	for _, want := range []string{"USAGE", "ARTIFACTS", "UTILITIES", "FLAGS", "EXAMPLES", "parchment note create"} {
		if !strings.Contains(out, want) {
			t.Fatalf("root help missing %q:\n%s", want, out)
		}
	}
	out, _, err = c.runWithStderr("document", "create", "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Content", "Layout", "EXAMPLES", "--body-file", "parchment document create"} {
		if !strings.Contains(out, want) {
			t.Fatalf("document create help missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("subcommand help contains ANSI escapes: %q", out)
	}
}

func TestEveryCommandHasExampleAndShort(t *testing.T) {
	root := New(&bytes.Buffer{}, &bytes.Buffer{})
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		if cmd.Name() != "help" && cmd.Name() != "completion" {
			if cmd.Short == "" {
				t.Errorf("%s has no Short", cmd.CommandPath())
			}
			if cmd.Example == "" {
				t.Errorf("%s has no Example", cmd.CommandPath())
			}
		}
		for _, child := range cmd.Commands() {
			walk(child)
		}
	}
	walk(root)
}

func TestRenderHelpWrapsAndStyles(t *testing.T) {
	root := New(&bytes.Buffer{}, &bytes.Buffer{})
	cmd := findCommand(t, root, "document", "create")
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	var plain, styled bytes.Buffer
	renderHelp(&plain, cmd, 48, false)
	renderHelp(&styled, cmd, 48, true)
	for _, rendered := range []struct {
		out    string
		styled bool
	}{{plain.String(), false}, {styled.String(), true}} {
		body := rendered.out
		if idx := strings.Index(body, "  EXAMPLES"); idx >= 0 {
			body = body[:idx] // examples are code lines and are not wrapped
		}
		for _, line := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
			if rendered.styled {
				line = ansi.ReplaceAllString(line, "")
			}
			if len(line) > 48 {
				t.Fatalf("line exceeds width 48: %q", line)
			}
		}
	}
	if strings.Contains(plain.String(), "\x1b[") {
		t.Fatalf("plain render contains ANSI: %q", plain.String())
	}
	if !strings.Contains(styled.String(), "\x1b[") || !strings.Contains(styled.String(), "USAGE") {
		t.Fatalf("styled render missing ANSI or USAGE: %q", styled.String())
	}
}

func TestColorEnabledRespectsNoColorAndTerminal(t *testing.T) {
	term := func(*os.File) bool { return true }
	unset := func(string) (string, bool) { return "", false }
	set := func(string) (string, bool) { return "", true }
	if !colorEnabled(os.Stdin, unset, term) {
		t.Fatal("terminal without NO_COLOR should be styled")
	}
	if colorEnabled(os.Stdin, set, term) {
		t.Fatal("NO_COLOR should disable styling")
	}
	if colorEnabled(os.Stdin, unset, func(*os.File) bool { return false }) {
		t.Fatal("non-terminal should not be styled")
	}
	if colorEnabled(&bytes.Buffer{}, unset, term) {
		t.Fatal("injected buffer should not be styled")
	}
}

func TestDiagnosticsPlainAndStyled(t *testing.T) {
	var plain bytes.Buffer
	printWarning(&plain, "2 pending tracked change(s) not exported", "Review them with parchment document changes report.md")
	if got := plain.String(); got != "warning: 2 pending tracked change(s) not exported\n  Review them with parchment document changes report.md\n" {
		t.Fatalf("plain warning = %q", got)
	}
	var styled bytes.Buffer
	printDiagnostic(&styled, "WARN", "warning", "2 pending tracked change(s) not exported", []string{"Review them with parchment document changes report.md"}, true)
	if !strings.Contains(styled.String(), "\x1b[") || !strings.Contains(styled.String(), "WARN") {
		t.Fatalf("styled warning missing badge or ANSI: %q", styled.String())
	}
	var errPlain bytes.Buffer
	printError(&errPlain, "report.pdf already exists.")
	if got := errPlain.String(); got != "error: report.pdf already exists.\n" {
		t.Fatalf("plain error = %q", got)
	}
}

func TestReportErrorFormatsUsageAndRuntimeErrorsPlainly(t *testing.T) {
	newCLI(t)
	defer Close()
	var out, errOut bytes.Buffer
	root := New(&out, &errOut)
	root.SetArgs([]string{"note", "create", "x.md", "--bogus"})
	cmd, err := root.ExecuteC()
	if err == nil {
		t.Fatal("unknown flag did not fail")
	}
	reportError(&errOut, cmd, err)
	if got := errOut.String(); !strings.Contains(got, "error: unknown flag") || !strings.Contains(got, "parchment note create --help") || strings.Contains(got, "\x1b[") {
		t.Fatalf("usage error output = %q", got)
	}

	errOut.Reset()
	root = New(&out, &errOut)
	root.SetArgs([]string{"note", "show", "missing.md"})
	cmd, err = root.ExecuteC()
	if err == nil {
		t.Fatal("missing note did not fail")
	}
	reportError(&errOut, cmd, err)
	if got := errOut.String(); !strings.HasPrefix(got, "error: ") || strings.Contains(got, "--help") || strings.Contains(got, "\x1b[") {
		t.Fatalf("runtime error output = %q", got)
	}
}

func TestPlainDiagnosticPreservesMessageVerbatim(t *testing.T) {
	var out bytes.Buffer
	printError(&out, "open Annual  Report.md: no such file\nsecond line")
	if got, want := out.String(), "error: open Annual  Report.md: no such file\nsecond line\n"; got != want {
		t.Fatalf("plain diagnostic = %q, want %q", got, want)
	}
}

func TestStyledDiagnosticKeepsBackticksLiteral(t *testing.T) {
	var out bytes.Buffer
	printDiagnostic(&out, "ERROR", "error", "open `Annual` Report.md: no such file", nil, true)
	got := out.String()
	if !strings.Contains(got, "`Annual`") {
		t.Fatalf("styled diagnostic stripped backticks: %q", got)
	}
	if strings.Contains(got, "38;2;") && !strings.Contains(got, "Annual") {
		t.Fatalf("styled diagnostic lost text: %q", got)
	}
}

func TestUsageErrorClassificationUsesSourceMarking(t *testing.T) {
	newCLI(t)
	defer Close()
	cases := []struct {
		args  []string
		usage bool
		hint  string
	}{
		{[]string{"note", "create"}, true, "parchment note create --help"},
		{[]string{"document", "export", "report.md"}, true, "parchment document export --help"},
		{[]string{"note", "show", "unknown flag.md"}, false, ""},
	}
	for _, tc := range cases {
		var out, errOut bytes.Buffer
		root := New(&out, &errOut)
		root.SetArgs(tc.args)
		cmd, err := root.ExecuteC()
		if err == nil {
			t.Fatalf("%v did not fail", tc.args)
		}
		if got := isUsageError(err); got != tc.usage {
			t.Fatalf("%v isUsageError=%v, want %v (err=%v)", tc.args, got, tc.usage, err)
		}
		errOut.Reset()
		reportError(&errOut, cmd, err)
		if tc.usage && !strings.Contains(errOut.String(), tc.hint) {
			t.Fatalf("%v output missing %q: %q", tc.args, tc.hint, errOut.String())
		}
		if !tc.usage && strings.Contains(errOut.String(), "--help") {
			t.Fatalf("%v runtime error gained help hint: %q", tc.args, errOut.String())
		}
	}
}

func TestHelpStyleFallsBackByProfile(t *testing.T) {
	for _, tc := range []struct {
		profile colorprofile.Profile
		forbid  string
		allow   string
	}{
		{colorprofile.TrueColor, "", "38;2;"},
		{colorprofile.ANSI256, "38;2;", "38;5;"},
		{colorprofile.ANSI, "38;", "31m"},
		{colorprofile.Ascii, "38;", "\x1b[1m"},
	} {
		style := helpStyle{enabled: true, profile: tc.profile}
		got := style.color("#a63d00", true)("x")
		if tc.forbid != "" && strings.Contains(got, tc.forbid) {
			t.Fatalf("profile %v emitted %q: %q", tc.profile, tc.forbid, got)
		}
		if tc.allow != "" && !strings.Contains(got, tc.allow) {
			t.Fatalf("profile %v missing %q: %q", tc.profile, tc.allow, got)
		}
	}
}

func TestRootHelpListsBuiltinsAndWrapsAtNarrowWidth(t *testing.T) {
	c := newCLI(t)
	t.Setenv("COLUMNS", "48")
	out, _, err := c.runWithStderr("--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"completion", "help"} {
		if !strings.Contains(out, want) {
			t.Fatalf("root help missing builtin %q:\n%s", want, out)
		}
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if len(ansi.ReplaceAllString(line, "")) > 48 {
			t.Fatalf("root help line exceeds 48: %q", line)
		}
	}
}

func TestFlagDescriptionsStackAtNarrowWidth(t *testing.T) {
	root := New(&bytes.Buffer{}, &bytes.Buffer{})
	cmd := findCommand(t, root, "document", "create")
	var out bytes.Buffer
	renderHelp(&out, cmd, 40, false)
	lines := strings.Split(out.String(), "\n")
	for i, line := range lines {
		if strings.Contains(line, "--margin-right") {
			if i+1 < len(lines) && !strings.Contains(lines[i+1], "millimeters") && !strings.Contains(lines[i+1], "mm") {
				t.Fatalf("margin-right description not on next line at 40 cols:\n%s", out.String())
			}
			return
		}
	}
	t.Fatalf("margin-right flag missing:\n%s", out.String())
}
