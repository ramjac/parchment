package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsCommandHelpAndRegistration(t *testing.T) {
	c := newCLI(t)
	out := c.must("settings", "--help")
	if !strings.Contains(out, "settings") || !strings.Contains(out, "Ctrl+S") {
		t.Fatalf("settings help missing expected text:\n%s", out)
	}
	if _, err := c.run("settings", "extra"); err == nil {
		t.Fatal("settings should reject arguments")
	}
}

func TestSettingsCommandRejectsMissingPARCHMENT_CONFIG(t *testing.T) {
	c := newCLI(t)
	t.Setenv("PARCHMENT_CONFIG", filepath.Join(c.home, "missing.toml"))
	if _, _, err := c.runWithStderr("settings"); err == nil {
		t.Fatal("settings with missing PARCHMENT_CONFIG should fail")
	} else if !strings.Contains(err.Error(), "PARCHMENT_CONFIG") {
		t.Fatalf("error = %v, want PARCHMENT_CONFIG mention", err)
	}
	if _, err := os.Stat(filepath.Join(c.home, "missing.toml")); !os.IsNotExist(err) {
		t.Fatalf("settings created the PARCHMENT_CONFIG file (stat err %v)", err)
	}
}
