package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavePreservesUnmanagedKeysAndComments(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "parchment.toml")
	original := "# My config\nversion = 1 # keep me\nundo_limit = 10\ncustom_key = \"keep\"\n\n[logging]\nlevel = \"warn\" # comment\n\n[backup.local]\ndestination = \"/tmp/backups\"\n\n[theme]\nmode = \"dark\"\nprimary = \"#123456\"\n\n[future]\nthing = true\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := Settings{
		UndoLimit: 42, LogLevel: "info", LogFormat: "json",
		Theme: Theme{Name: "sepia", Mode: "light", Primary: "#8a5a2b", Border: "#9c7a4d", Error: "#b42318", Selection: "#f0d9a8", Match: "#e8b93e"},
	}
	if err := Save(path, settings); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{
		"# My config", `custom_key = "keep"`, `destination = "/tmp/backups"`, "[future]", "thing = true",
		"undo_limit = 42", `level = "info"`, `format = "json"`, `name = "sepia"`, `mode = "light"`, `primary = "#8a5a2b"`,
		"reduced_motion = false",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("saved config missing %q:\n%s", want, got)
		}
	}
	// Trailing comment on a managed line is replaced with the canonical line.
	if strings.Contains(got, "level = \"warn\"") || strings.Contains(got, `primary = "#123456"`) {
		t.Errorf("stale managed values survived:\n%s", got)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load after Save: %v", err)
	}
	if loaded.UndoLimit != 42 || loaded.LogLevel != "info" || loaded.LogFormat != "json" ||
		loaded.Theme.Name != "sepia" || loaded.Theme.Mode != "light" || loaded.LocalBackup != "/tmp/backups" {
		t.Errorf("round trip = %+v", loaded)
	}
}

func TestSaveCreatesMissingFileAndRemovesEmptyColors(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "sub", "parchment.toml")
	if err := Save(path, Settings{UndoLimit: 5, LogLevel: "warn", LogFormat: "text", Theme: Theme{Name: "dark", Mode: "dark"}}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{"version = 1", "undo_limit = 5", `name = "dark"`, `mode = "dark"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "primary") {
		t.Errorf("empty color override should not be written:\n%s", got)
	}
	loaded, err := Load(path)
	if err != nil || loaded.Theme.Name != "dark" {
		t.Errorf("Load = %+v, %v", loaded, err)
	}
}

func TestSaveRefusesInvalidSettingsAndBadExistingFile(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "parchment.toml")
	if err := Save(path, Settings{UndoLimit: 0, LogLevel: "warn", LogFormat: "text", Theme: Theme{Mode: "auto"}}); err == nil {
		t.Fatal("expected error for undo_limit 0")
	}
	if err := Save(path, Settings{UndoLimit: 1, LogLevel: "warn", LogFormat: "text", Theme: Theme{Name: "nope", Mode: "auto"}}); err == nil {
		t.Fatal("expected error for unknown theme name")
	}
	if err := os.WriteFile(path, []byte("version = 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, Settings{UndoLimit: 1, LogLevel: "warn", LogFormat: "text", Theme: Theme{Mode: "auto"}}); err == nil {
		t.Fatal("expected error for unsupported existing version")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "version = 2\n" {
		t.Errorf("bad existing file was modified: %q", data)
	}
}

func TestBuiltInThemesAndEnvPreset(t *testing.T) {
	clearEnv(t)
	if preset, ok := LookupBuiltInTheme(""); !ok || preset.Display != "Default" {
		t.Fatal("default preset missing")
	}
	if _, ok := LookupBuiltInTheme("sepia"); !ok {
		t.Fatal("sepia preset missing")
	}
	if _, ok := LookupBuiltInTheme("nope"); ok {
		t.Fatal("unknown preset reported present")
	}
	t.Setenv("PARCHMENT_THEME", "SEPIA")
	settings, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme.Name != "sepia" || settings.Theme.Mode != "light" {
		t.Errorf("PARCHMENT_THEME=SEPIA gave %+v", settings.Theme)
	}
}

func TestEnvOverridesListsSetVariables(t *testing.T) {
	clearEnv(t)
	t.Setenv("PARCHMENT_THEME", "dark")
	t.Setenv("PARCHMENT_UNDO_LIMIT", "9")
	overrides := EnvOverrides()
	if len(overrides) != 2 || overrides[0].Name != "PARCHMENT_THEME" || overrides[1].Value != "9" {
		t.Errorf("EnvOverrides = %+v", overrides)
	}
}
