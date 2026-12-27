package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ramjac/parchment/internal/artifactfile"
)

// runStdin executes the command with injected stdin. newCLI already points
// HOME at a temporary directory and t.Chdir's into a temporary working
// directory, so tests stay independent of the real home directory.
func (c cliRunner) runStdin(stdin string, args ...string) (string, error) {
	c.t.Helper()
	defer Close()
	var stdout, stderr bytes.Buffer
	cmd := New(&stdout, &stderr)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return stdout.String(), err
}

func (c cliRunner) mustStdin(stdin string, args ...string) string {
	c.t.Helper()
	out, err := c.runStdin(stdin, args...)
	if err != nil {
		c.t.Fatalf("%v: %v", args, err)
	}
	return out
}

func TestRunStdinReturnsCommandOutput(t *testing.T) {
	c := newCLI(t)
	out, err := c.runStdin("body", "note", "create", "piped.md", "--body-file", "-")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out); got != filepath.Join(c.dir, "piped.md") {
		t.Fatalf("runStdin stdout = %q, want created path", out)
	}
}

func TestNoteBodyFileFromStdin(t *testing.T) {
	c := newCLI(t)
	c.mustStdin("piped note body", "note", "create", "piped.md", "--body-file", "-")
	if got := c.must("note", "show", "piped.md"); got != "piped note body" {
		t.Fatalf("note from stdin = %q", got)
	}
	c.mustStdin("replaced body", "note", "edit", "piped.md", "--body-file", "-")
	if got := c.must("note", "show", "piped.md"); got != "replaced body" {
		t.Fatalf("edited note from stdin = %q", got)
	}
	// Stdin is read only for an explicit "-"; a named file wins.
	source := "from-file.md"
	if err := os.WriteFile(source, []byte("file body"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.mustStdin("ignored stdin", "note", "edit", "piped.md", "--body-file", source)
	if got := c.must("note", "show", "piped.md"); got != "file body" {
		t.Fatalf("named --body-file = %q", got)
	}
	if _, err := c.runStdin("x", "note", "create", "other.md", "--body", "a", "--body-file", "-"); err == nil {
		t.Fatal("--body and --body-file together succeeded")
	}
	// Overwrite protection still applies to piped creates.
	if _, err := c.runStdin("overwrite", "note", "create", "piped.md", "--body-file", "-"); err == nil {
		t.Fatal("piped create overwrote an existing note")
	}
	if got := c.must("note", "show", "piped.md"); got != "file body" {
		t.Fatalf("refused piped create changed note: %q", got)
	}
}

func TestBodyFileStdinEnforcesArtifactLimitBeforeWrite(t *testing.T) {
	oversized := strings.Repeat("x", artifactfile.MaxFileSize+1)
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"note create", []string{"note", "create", "big.md", "--body-file", "-"}},
		{"document create", []string{"document", "create", "big.md", "--body-file", "-"}},
		{"presentation create", []string{"presentation", "create", "big.md", "--body-file", "-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newCLI(t)
			if _, err := c.runStdin(oversized, tc.args...); err == nil || !strings.Contains(err.Error(), "larger than 16 MiB") {
				t.Fatalf("oversized stdin = %v", err)
			}
			if _, err := os.Stat("big.md"); !os.IsNotExist(err) {
				t.Fatalf("oversized stdin created big.md: %v", err)
			}
		})
	}
}

func TestDocumentAndPresentationBodyFileFromStdin(t *testing.T) {
	c := newCLI(t)
	c.mustStdin("# Piped\n\nHello.", "document", "create", "doc.md", "--body-file", "-")
	if got := c.must("document", "show", "doc.md"); got != "# Piped\n\nHello." {
		t.Fatalf("document from stdin = %q", got)
	}
	c.mustStdin("# Edited", "document", "edit", "doc.md", "--body-file", "-")
	if got := c.must("document", "show", "doc.md"); got != "# Edited" {
		t.Fatalf("edited document from stdin = %q", got)
	}
	c.mustStdin("# Talk\n\n## One\n\nHi\n", "presentation", "create", "deck.md", "--body-file", "-")
	if got := c.must("presentation", "show", "deck.md"); got != "# Talk\n\n## One\n\nHi\n" {
		t.Fatalf("presentation from stdin = %q", got)
	}
	c.mustStdin("# Renamed\n\n## Slide 1\n\nHi\n", "presentation", "edit", "deck.md", "--body-file", "-")
	if got := c.must("presentation", "show", "deck.md"); got != "# Renamed\n\n## Slide 1\n\nHi\n" {
		t.Fatalf("edited presentation from stdin = %q", got)
	}
}

func TestSpreadsheetCSVFileFromStdin(t *testing.T) {
	c := newCLI(t)
	c.mustStdin("Item,Count\nApples,4\n", "spreadsheet", "create", "fruit.md", "--csv-file", "-")
	if got := strings.TrimSpace(c.must("spreadsheet", "cell", "fruit.md", "B2")); got != "4" {
		t.Fatalf("cell B2 from piped CSV = %q", got)
	}
	// Overwrite protection still applies to piped creates.
	if _, err := c.runStdin("X\n1\n", "spreadsheet", "create", "fruit.md", "--csv-file", "-"); err == nil {
		t.Fatal("piped CSV create overwrote an existing spreadsheet")
	}
	// Oversized piped CSV fails before writing.
	oversized := strings.Repeat("x", artifactfile.MaxFileSize+1)
	if _, err := c.runStdin(oversized, "spreadsheet", "create", "big.md", "--csv-file", "-"); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("oversized piped CSV = %v", err)
	}
	if _, err := os.Stat("big.md"); !os.IsNotExist(err) {
		t.Fatalf("oversized piped CSV created big.md: %v", err)
	}
}

func TestImageExtractRequiresOutputPath(t *testing.T) {
	c := newCLI(t)
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\xff\xff?\x00\x05\xfe\x02\xfe\xa7\x35\x81\x84\x00\x00\x00\x00IEND\xaeB`\x82")
	if err := os.WriteFile("pixel.png", png, 0o600); err != nil {
		t.Fatal(err)
	}
	c.must("document", "create", "doc.md", "--body", "body")
	name := strings.TrimSpace(c.must("document", "image", "doc.md", "pixel.png"))
	if _, err := c.run("document", "image-extract", "doc.md", name); err == nil || !strings.Contains(err.Error(), "requires an output file") {
		t.Fatalf("image-extract without -o = %v", err)
	}
	c.must("document", "image-extract", "doc.md", name, "-o", "extracted.png")
	if data, err := os.ReadFile("extracted.png"); err != nil || !bytes.Equal(data, png) {
		t.Fatalf("extracted image = %v, %v", data, err)
	}
}

func TestBinaryOutputsRequireOutputPath(t *testing.T) {
	c := newCLI(t)
	c.must("spreadsheet", "create", "chart.md")
	c.must("spreadsheet", "cell", "chart.md", "A1", "3")
	c.must("spreadsheet", "cell", "chart.md", "A2", "4")
	id := strings.TrimSpace(c.must("spreadsheet", "chart", "create", "chart.md", "C1", "bar", "A1:A2"))
	if _, err := c.run("spreadsheet", "chart", "export", "chart.md", id, "--format", "pdf"); err == nil || !strings.Contains(err.Error(), "requires an output file") {
		t.Fatalf("chart PDF without -o = %v", err)
	}
	if svg := c.must("spreadsheet", "chart", "export", "chart.md", id); !strings.HasPrefix(svg, "<svg") {
		t.Fatalf("SVG chart export to stdout = %q", svg[:min(20, len(svg))])
	}
}
