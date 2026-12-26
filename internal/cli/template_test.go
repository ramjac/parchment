package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemplateFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTemplateNoteFromPlainFileCopiesVerbatim(t *testing.T) {
	c := newCLI(t)
	content := "# {{title}}\n\nverbatim {{date}} body\n"
	template := writeTemplateFile(t, c.dir, "tpl.md", content)
	c.must("note", "create", "new.md", "--template", template)
	if got := c.must("note", "show", "new.md"); got != content {
		t.Fatalf("note show = %q, want template verbatim %q", got, content)
	}
	if data, err := os.ReadFile(template); err != nil || string(data) != content {
		t.Fatalf("template changed: %q, %v", data, err)
	}
}

func TestTemplateNoteFromSavedNote(t *testing.T) {
	c := newCLI(t)
	c.must("note", "create", "seed.md", "--body", "seed body")
	c.must("note", "create", "copy.md", "--template", "seed.md")
	if got := c.must("note", "show", "copy.md"); got != "seed body" {
		t.Fatalf("note show = %q, want %q", got, "seed body")
	}
}

func TestTemplateNoteErrors(t *testing.T) {
	c := newCLI(t)
	writeTemplateFile(t, c.dir, "tpl.md", "x")
	if _, err := c.run("note", "create", "a.md", "--template", "tpl.md", "--body", "y"); err == nil {
		t.Fatal("--template with --body should fail")
	}
	if _, err := c.run("note", "create", "tpl.md", "--template", "tpl.md"); err == nil {
		t.Fatal("--template equal to destination should fail")
	}
	if _, err := c.run("note", "create", "b.md", "--template", "missing.md"); err == nil {
		t.Fatal("missing --template should fail")
	}
	if _, err := os.Stat(filepath.Join(c.dir, "a.md")); !os.IsNotExist(err) {
		t.Fatal("failed create should not write a file")
	}
}

func TestTemplateDocumentFromPlainFile(t *testing.T) {
	c := newCLI(t)
	content := "# Heading\n\nplain template body\n"
	template := writeTemplateFile(t, c.dir, "tpl.md", content)
	c.must("document", "create", "new.md", "--template", template)
	if got := c.must("document", "show", "new.md"); got != content {
		t.Fatalf("document show = %q, want %q", got, content)
	}
}

func TestTemplateDocumentCopiesLayout(t *testing.T) {
	c := newCLI(t)
	c.must("document", "create", "seed.md", "--body", "seed body", "--page-size", "a4")
	c.must("document", "create", "copy.md", "--template", "seed.md")
	if out := c.must("document", "layout", "copy.md"); !strings.Contains(out, "page-size: a4") {
		t.Fatalf("layout = %q, want a4 inherited from template", out)
	}
	if got := c.must("document", "show", "copy.md"); got != "seed body" {
		t.Fatalf("document show = %q, want %q", got, "seed body")
	}
}

func TestTemplatePresentationFromPlainFile(t *testing.T) {
	c := newCLI(t)
	content := "# Deck\n\n## Slide 1\n\nhello\n"
	template := writeTemplateFile(t, c.dir, "slides.md", content)
	c.must("presentation", "create", "new.md", "--template", template)
	if got := c.must("presentation", "show", "new.md"); got != content {
		t.Fatalf("presentation show = %q, want %q", got, content)
	}
}

func TestTemplatePresentationCopiesFont(t *testing.T) {
	c := newCLI(t)
	writeTemplateFile(t, c.dir, "slides.md", "# Deck\n\n## Slide 1\n\nhello\n")
	c.must("presentation", "create", "seed.md", "--body-file", "slides.md", "--font", "times")
	c.must("presentation", "create", "copy.md", "--template", "seed.md")
	if out := c.must("presentation", "layout", "copy.md"); !strings.Contains(out, "font: times") {
		t.Fatalf("layout = %q, want times inherited from template", out)
	}
	if _, err := c.run("presentation", "create", "other.md", "--template", "seed.md", "--body-file", "slides.md"); err == nil {
		t.Fatal("--template with --body-file should fail")
	}
}
