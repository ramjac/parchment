package presentation

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramjac/parchment/internal/artifact"
)

func TestValidateDirectives_Image(t *testing.T) {
	now := time.Now().UTC()
	p := Presentation{
		Artifact: artifact.Artifact{
			ID: "p1", Kind: artifact.PresentationKind, FormatVersion: artifact.FormatVersion,
			CreatedAt: now, ModifiedAt: now,
		},
		Version: FileVersion,
		Images: []artifact.Image{
			{Name: "valid.png", Data: []byte("pngdata")},
		},
		Source: "# Title\n\n## Slide\n\n.image valid.png 100 200\n",
	}

	if err := Validate(p); err != nil {
		t.Fatalf("expected valid presentation with .image, got error: %v", err)
	}

	// Missing image
	p.Source = "# Title\n\n## Slide\n\n.image missing.png 100 200\n"
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "presentation image \"missing.png\" not found") {
		t.Fatalf("expected missing image validation error, got: %v", err)
	}
}

func TestValidateDirectives_CodeSecurity(t *testing.T) {
	now := time.Now().UTC()
	p := Presentation{
		Artifact: artifact.Artifact{
			ID: "p1", Kind: artifact.PresentationKind, FormatVersion: artifact.FormatVersion,
			CreatedAt: now, ModifiedAt: now,
		},
		Version: FileVersion,
		Source:  "# Title\n\n## Slide\n\n.code /etc/passwd\n",
	}

	// Absolute paths (Unix and Windows)
	for _, absPath := range []string{"/etc/passwd", `C:\Windows\win.ini`} {
		p.Source = "# Title\n\n## Slide\n\n.code " + absPath + "\n"
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), "must not be absolute") {
			t.Fatalf("expected absolute path error for %q, got: %v", absPath, err)
		}
	}

	// Directory traversal
	p.Source = "# Title\n\n## Slide\n\n.code ../secret.go\n"
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "cannot traverse outside") {
		t.Fatalf("expected traversal error, got: %v", err)
	}

	// Parent steps that end inside the presentation directory are safe.
	p.Source = "# Title\n\n## Slide\n\n.code src/../sample.go\n"
	if err := Validate(p); err != nil {
		t.Fatalf("in-directory parent step should be allowed, got: %v", err)
	}

	// Net upward steps still escape the parent directory.
	for _, escaper := range []string{"a/../../b.go", `a\..\..\b.go`, ".."} {
		p.Source = "# Title\n\n## Slide\n\n.code " + escaper + "\n"
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), "cannot traverse outside") {
			t.Fatalf("expected traversal error for %q, got: %v", escaper, err)
		}
	}
}

func TestExpandDirectives_Image(t *testing.T) {
	images := []artifact.Image{
		{Name: "diagram.png", Data: []byte("data")},
	}
	src := "## Slide\n\n.image diagram.png 400 300\n\nSome caption"
	got, err := ExpandDirectives(src, "/some/dir", images)
	if err != nil {
		t.Fatalf("ExpandDirectives failed: %v", err)
	}
	want := "## Slide\n\n![diagram.png](diagram.png)\n\nSome caption"
	if got != want {
		t.Fatalf("ExpandDirectives = %q, want %q", got, want)
	}
}

func TestExpandDirectivesWithImageRenderer(t *testing.T) {
	source := "## Slide\n\n.image diagram.png 12 30\n\n````text\n.image fenced.png\n````"
	var gotName, gotHeight, gotWidth string
	got, err := ExpandDirectivesContextWithImageRenderer(
		context.Background(), source, t.TempDir(), nil,
		func(name, height, width string) string {
			gotName, gotHeight, gotWidth = name, height, width
			return "IMAGE_SLOT"
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if gotName != "diagram.png" || gotHeight != "12" || gotWidth != "30" {
		t.Fatalf("image renderer arguments = (%q, %q, %q)", gotName, gotHeight, gotWidth)
	}
	want := "## Slide\n\nIMAGE_SLOT\n\n````text\n.image fenced.png\n````"
	if got != want {
		t.Fatalf("expanded source = %q, want %q", got, want)
	}
}

func TestExpandDirectivesPreservesFencedExamples(t *testing.T) {
	source := "````markdown\n.code missing.go\n.image missing.png\n````\n\n~~~text\n.code also-missing.go\n~~~"
	got, err := ExpandDirectives(source, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != source {
		t.Fatalf("fenced directives changed:\n got: %q\nwant: %q", got, source)
	}
}

func TestExpandDirectives_Code(t *testing.T) {
	dir := t.TempDir()
	codeContent := `package main

import "fmt"

func main() {
	fmt.Println("Hello") // HL
	fmt.Println("Omitted") // OMIT
	fmt.Println("World")
}
`
	codePath := filepath.Join(dir, "sample.go")
	if err := os.WriteFile(codePath, []byte(codeContent), 0o600); err != nil {
		t.Fatal(err)
	}

	// Full file inclusion
	src := ".code sample.go"
	got, err := ExpandDirectives(src, dir, nil)
	if err != nil {
		t.Fatalf("ExpandDirectives failed: %v", err)
	}
	if !strings.Contains(got, "```go") || !strings.Contains(got, "fmt.Println(\"Hello\")") {
		t.Fatalf("unexpected code output:\n%s", got)
	}
	if strings.Contains(got, "Omitted") {
		t.Fatalf("// OMIT line was not stripped:\n%s", got)
	}
	if strings.Contains(got, "// HL") {
		t.Fatalf("// HL marker was not removed:\n%s", got)
	}
	if !strings.Contains(got, "> \tfmt.Println(\"Hello\")") || strings.Contains(got, "> \tfmt.Println(\"World\")") {
		t.Fatalf("highlighted line was not marked with > and only:\n%s", got)
	}

	// Parent steps that end inside the presentation directory resolve.
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	srcParent := ".code sub/../sample.go"
	gotParent, err := ExpandDirectives(srcParent, dir, nil)
	if err != nil {
		t.Fatalf("ExpandDirectives with in-directory parent step failed: %v", err)
	}
	if !strings.Contains(gotParent, "fmt.Println(\"Hello\")") {
		t.Fatalf("in-directory parent step did not resolve sample.go:\n%s", gotParent)
	}

	// Line number range
	srcRange := ".code sample.go 5,7"
	gotRange, err := ExpandDirectives(srcRange, dir, nil)
	if err != nil {
		t.Fatalf("ExpandDirectives range failed: %v", err)
	}
	if !strings.Contains(gotRange, "func main() {") || strings.Contains(gotRange, "package main") {
		t.Fatalf("line range not honored:\n%s", gotRange)
	}

	// Regex bounds /START/,/END/
	srcRegex := ".code sample.go /func main/,/}/"
	gotRegex, err := ExpandDirectives(srcRegex, dir, nil)
	if err != nil {
		t.Fatalf("ExpandDirectives regex failed: %v", err)
	}
	if !strings.Contains(gotRegex, "func main() {") || strings.Contains(gotRegex, "package main") {
		t.Fatalf("regex range not honored:\n%s", gotRegex)
	}

	// Single line regex
	srcSingle := ".code sample.go /package main/"
	gotSingle, err := ExpandDirectives(srcSingle, dir, nil)
	if err != nil {
		t.Fatalf("ExpandDirectives single regex failed: %v", err)
	}
	if !strings.Contains(gotSingle, "package main") || strings.Contains(gotSingle, "func main") {
		t.Fatalf("single regex not honored:\n%s", gotSingle)
	}
}

func TestExpandDirectives_CodeSecuritySymlinkAndSize(t *testing.T) {
	dir := t.TempDir()
	outsideDir := t.TempDir()

	secretFile := filepath.Join(outsideDir, "secret.go")
	if err := os.WriteFile(secretFile, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	// File size exceeding 1 MiB
	largeFile := filepath.Join(dir, "large.go")
	largeData := make([]byte, 1024*1024+10)
	if err := os.WriteFile(largeFile, largeData, 0o600); err != nil {
		t.Fatal(err)
	}

	srcLarge := ".code large.go"
	if _, err := ExpandDirectives(srcLarge, dir, nil); err == nil || !strings.Contains(err.Error(), "exceeds maximum allowed size") {
		t.Fatalf("expected size limit error, got: %v", err)
	}

	// Symlink pointing outside dir
	symlinkPath := filepath.Join(dir, "escaped.go")
	if err := os.Symlink(secretFile, symlinkPath); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}

	src := ".code escaped.go"
	if _, err := ExpandDirectives(src, dir, nil); err == nil || !strings.Contains(err.Error(), "escapes directory") {
		t.Fatalf("expected symlink escape error, got: %v", err)
	}
}

func TestExpandDirectives_CodeHighlightEdges(t *testing.T) {
	dir := t.TempDir()
	content := "func f() {\n\treturn 1 // HL with a note\n// HL\n\treturn 2\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "edge.go"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ExpandDirectives(".code edge.go", dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "> \treturn 1") || strings.Contains(got, "with a note") ||
		strings.Contains(got, "> \treturn 2") || strings.Contains(got, "// HL") {
		t.Fatalf("highlight edges not handled:\n%s", got)
	}
	// A marker-only line must not gain a stray "> " marker.
	for _, line := range strings.Split(got, "\n") {
		if strings.TrimSpace(line) == ">" {
			t.Fatalf("marker-only HL line produced a bare > line:\n%s", got)
		}
	}
}

func TestExpandDirectives_CodeIsNeverExecuted(t *testing.T) {
	dir := t.TempDir()
	// If this snippet were ever run, it would create a side-effect file.
	content := "package main\n\nimport \"os\"\n\nfunc main() { _ = os.WriteFile(\"executed.txt\", nil, 0o600) }\n"
	if err := os.WriteFile(filepath.Join(dir, "evil.go"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ExpandDirectives(".code evil.go", dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "os.WriteFile") {
		t.Fatalf("snippet was not included as text:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "executed.txt")); !os.IsNotExist(err) {
		t.Fatalf("code snippet appears to have been executed: %v", err)
	}
}
