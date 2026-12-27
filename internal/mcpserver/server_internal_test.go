package mcpserver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWithinRootFilesystemRoot(t *testing.T) {
	if !withinRoot("/tmp/note.md", "/") {
		t.Fatal("root / should contain every absolute path")
	}
	if !withinRoot("/tmp/note.md", "/tmp/") {
		t.Fatal("trailing separator on root should be normalized")
	}
	if withinRoot("/tmp2/note.md", "/tmp") {
		t.Fatal("prefix without separator boundary must not match")
	}
	if !withinRoot("/tmp", "/tmp") {
		t.Fatal("root itself should be within itself")
	}
}

func TestRootURIToPathKeepsPercentSequences(t *testing.T) {
	if got, ok := rootURIToPath("file:///tmp/project%252Fsecret"); !ok || got != "/tmp/project%2Fsecret" {
		t.Fatalf("rootURIToPath = %q, %v; want /tmp/project%%2Fsecret", got, ok)
	}
	if got, ok := rootURIToPath("file:///tmp/100%25"); !ok || got != "/tmp/100%" {
		t.Fatalf("rootURIToPath = %q, %v; want /tmp/100%%", got, ok)
	}
	if _, ok := rootURIToPath("https://example.com/tmp"); ok {
		t.Fatal("non-file URI should be rejected")
	}
	if _, ok := rootURIToPath("file://host/tmp"); ok {
		t.Fatal("non-localhost host should be rejected")
	}
}

func TestVerifyWithinRootRejectsSymlinkComponent(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "sub")); err != nil {
		t.Fatal(err)
	}
	if err := verifyWithinRoot(root, filepath.Join(root, "sub", "note.md")); err == nil {
		t.Fatal("symlinked directory component inside root should be rejected")
	}
	if err := verifyWithinRoot(root, filepath.Join(root, "new.md")); err != nil {
		t.Fatalf("new file in root should verify: %v", err)
	}
}
