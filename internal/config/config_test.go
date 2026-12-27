package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestDirectory(t *testing.T) {
	t.Run("valid home directory", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)

		dir, err := Directory()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := filepath.Join(home, ".parchment")
		if dir != expected {
			t.Fatalf("got %q, want %q", dir, expected)
		}
	})

	t.Run("error finding home directory", func(t *testing.T) {
		t.Setenv("HOME", "")
		t.Setenv("USERPROFILE", "")
		t.Setenv("HOMEDRIVE", "")
		t.Setenv("HOMEPATH", "")

		dir, err := Directory()
		if err == nil {
			t.Fatalf("expected error when home dir cannot be found, got dir: %q", dir)
		}
		if dir != "" {
			t.Fatalf("expected empty directory string on error, got %q", dir)
		}
		if !strings.Contains(err.Error(), "find home directory") {
			t.Fatalf("unexpected error message: %v", err)
		}
	})
}

func clearEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"PARCHMENT_UNDO_LIMIT",
		"PARCHMENT_LOG_LEVEL",
		"PARCHMENT_LOG_FORMAT",
		"PARCHMENT_CONFIG",
		"PARCHMENT_THEME",
		"PARCHMENT_REDUCED_MOTION",
	}
	for _, k := range keys {
		if val, ok := os.LookupEnv(k); ok {
			os.Unsetenv(k)
			v := val
			key := k
			t.Cleanup(func() { os.Setenv(key, v) })
		}
	}
}

func TestLoadEmptyPathAndMissingFile(t *testing.T) {
	clearEnv(t)
	_, _ = Directory()
	expectedDefaults := Settings{
		UndoLimit:   100,
		LogLevel:    "warn",
		LogFormat:   "text",
		LocalBackup: "",
		Theme:       Theme{Mode: "auto"},
	}

	t.Run("empty path", func(t *testing.T) {
		settings, err := Load("")
		if err != nil {
			t.Fatalf("unexpected error loading empty path: %v", err)
		}
		if settings != expectedDefaults {
			t.Fatalf("got settings %+v, want %+v", settings, expectedDefaults)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		nonExistentPath := filepath.Join(t.TempDir(), "nonexistent.toml")
		settings, err := Load(nonExistentPath)
		if err != nil {
			t.Fatalf("unexpected error loading missing file: %v", err)
		}
		if settings != expectedDefaults {
			t.Fatalf("got settings %+v, want %+v", settings, expectedDefaults)
		}
	})
}

func TestLoadFileParsingAndErrors(t *testing.T) {
	clearEnv(t)

	t.Run("full toml config", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "parchment.toml")
		content := `
version = 1
undo_limit = 50

[logging]
level = "debug"
format = "json"

[backup.local]
destination = "/tmp/backup"

[theme]
mode = "dark"
primary = "#ffffff"
border = "#000000"
error = "#ff0000"
selection = "#00ff00"
match = "#0000ff"
`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		settings, err := Load(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := Settings{
			UndoLimit:   50,
			LogLevel:    "debug",
			LogFormat:   "json",
			LocalBackup: "/tmp/backup",
			Theme: Theme{
				Mode:      "dark",
				Primary:   "#ffffff",
				Border:    "#000000",
				Error:     "#ff0000",
				Selection: "#00ff00",
				Match:     "#0000ff",
			},
		}
		if settings != expected {
			t.Fatalf("got %+v, want %+v", settings, expected)
		}
	})

	t.Run("invalid toml", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "parchment.toml")
		if err := os.WriteFile(path, []byte("version = 1\n[invalid toml ==="), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for invalid TOML, got nil")
		}
	})

	t.Run("unreadable file directory", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := Load(dir); err == nil {
			t.Fatal("expected error when path is a directory, got nil")
		}
	})
}

func TestLoadEnvironmentOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("PARCHMENT_UNDO_LIMIT", "200")
	t.Setenv("PARCHMENT_BACKUP_DESTINATION", "")
	t.Setenv("PARCHMENT_LOG_LEVEL", "DEBUG")
	t.Setenv("PARCHMENT_LOG_FORMAT", "JSON")
	t.Setenv("PARCHMENT_THEME", "LIGHT")

	settings, err := Load("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, _ = Directory()
	expected := Settings{
		UndoLimit:   200,
		LogLevel:    "debug",
		LogFormat:   "json",
		LocalBackup: "",
		Theme:       Theme{Name: "light", Mode: "light"},
	}

	if settings != expected {
		t.Fatalf("got %+v, want %+v", settings, expected)
	}
}

func TestLoadUndoLimitValidation(t *testing.T) {
	clearEnv(t)

	tests := []struct {
		name    string
		limit   string
		wantErr bool
	}{
		{name: "lower bound valid", limit: "1", wantErr: false},
		{name: "upper bound valid", limit: "10000", wantErr: false},
		{name: "too low invalid", limit: "0", wantErr: true},
		{name: "too high invalid", limit: "10001", wantErr: true},
		{name: "negative invalid", limit: "-5", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PARCHMENT_UNDO_LIMIT", tt.limit)
			settings, err := Load("")
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && settings.UndoLimit != func() int {
				var v int
				for _, ch := range tt.limit {
					v = v*10 + int(ch-'0')
				}
				return v
			}() {
				t.Fatalf("settings.UndoLimit = %d, want %s", settings.UndoLimit, tt.limit)
			}
		})
	}
}

func TestLoadPrecedenceAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "parchment.toml")
	if err := os.WriteFile(path, []byte("version = 1\nundo_limit = 12\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if settings.UndoLimit != 12 {
		t.Fatalf("settings = %+v", settings)
	}
	t.Setenv("PARCHMENT_UNDO_LIMIT", "16")
	settings, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if settings.UndoLimit != 16 {
		t.Fatalf("settings = %+v", settings)
	}
	t.Setenv("PARCHMENT_UNDO_LIMIT", "invalid")
	if _, err := Load(path); err == nil {
		t.Fatal("invalid environment setting did not fail validation")
	}
	if err := os.WriteFile(path, []byte("version = 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("unsupported config version did not fail")
	}
}

func TestLoadUnreadableFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file permissions differ on windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root user bypasses file read permissions")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "unreadable.toml")
	if err := os.WriteFile(path, []byte("version = 1\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("file permission 000 is not enforced in this environment")
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error when reading unreadable config file, got nil")
	}
}

func TestPathAndEnsureDefault(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PARCHMENT_CONFIG", "")
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".parchment", "parchment.toml"); path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}
	if err := EnsureDefault(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != defaultFile {
		t.Fatalf("default config = %q, %v", data, err)
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o700) {
		t.Fatalf("config directory = %v, %v", info, err)
	}
	if err := os.WriteFile(path, []byte("version = 1\nundo_limit = 50\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDefault(path); err != nil {
		t.Fatal(err)
	}
	if settings, err := Load(path); err != nil || settings.UndoLimit != 50 {
		t.Fatalf("existing config was replaced: %+v, %v", settings, err)
	}
	override := filepath.Join(t.TempDir(), "custom.toml")
	t.Setenv("PARCHMENT_CONFIG", override)
	if path, err := Path(); err != nil || path != override {
		t.Fatalf("override path = %q, %v", path, err)
	}

	t.Run("error finding home directory", func(t *testing.T) {
		t.Setenv("PARCHMENT_CONFIG", "")
		t.Setenv("HOME", "")
		t.Setenv("USERPROFILE", "")
		t.Setenv("HOMEDRIVE", "")
		t.Setenv("HOMEPATH", "")

		path, err := Path()
		if err == nil {
			t.Fatalf("expected error from Path when home dir cannot be found, got path: %q", path)
		}
		if path != "" {
			t.Fatalf("expected empty path on error, got %q", path)
		}
	})
}

func TestEnsureDefaultRestrictsExistingDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	dir := filepath.Join(t.TempDir(), ".parchment")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDefault(filepath.Join(dir, "parchment.toml")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("config directory mode = %v, %v", info.Mode().Perm(), err)
	}
}

func TestEnsureDefaultConcurrentLaunchesSeeCompleteFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".parchment")
	path := filepath.Join(dir, "parchment.toml")
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := EnsureDefault(path); err != nil {
				errs <- err
				return
			}
			if _, err := Load(path); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("config directory entries = %v, %v", entries, err)
	}
}

func TestLoadThemeValidation(t *testing.T) {
	clearEnv(t)

	t.Run("invalid mode", func(t *testing.T) {
		t.Setenv("PARCHMENT_THEME", "invalid")
		if _, err := Load(""); err == nil {
			t.Fatal("expected error for invalid theme mode, got nil")
		} else if !strings.Contains(err.Error(), "invalid theme mode") {
			t.Fatalf("unexpected error message: %v", err)
		}
	})

	t.Run("invalid hex colors", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "parchment.toml")
		content := "version = 1\n[theme]\nprimary = \"invalid\"\n"
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for invalid hex color, got nil")
		} else if !strings.Contains(err.Error(), "invalid theme color") {
			t.Fatalf("unexpected error message: %v", err)
		}

		content = "version = 1\n[theme]\nprimary = \"#fffffg\"\n"
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for invalid hex color, got nil")
		}
	})
}

func TestLoadLoggingValidation(t *testing.T) {
	clearEnv(t)
	tests := []struct {
		name    string
		level   string
		format  string
		wantErr bool
	}{
		{name: "valid debug text", level: "debug", format: "text", wantErr: false},
		{name: "valid info json", level: "info", format: "json", wantErr: false},
		{name: "valid warn json", level: "warn", format: "json", wantErr: false},
		{name: "valid error text", level: "error", format: "text", wantErr: false},
		{name: "valid off text", level: "off", format: "text", wantErr: false},
		{name: "invalid level", level: "trace", format: "text", wantErr: true},
		{name: "invalid format", level: "debug", format: "xml", wantErr: true},
		{name: "empty level", level: "", format: "text", wantErr: true},
		{name: "empty format", level: "debug", format: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PARCHMENT_LOG_LEVEL", tt.level)
			t.Setenv("PARCHMENT_LOG_FORMAT", tt.format)
			settings, err := Load("")
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if settings.LogLevel != tt.level {
					t.Fatalf("settings.LogLevel = %s, want %s", settings.LogLevel, tt.level)
				}
				if settings.LogFormat != tt.format {
					t.Fatalf("settings.LogFormat = %s, want %s", settings.LogFormat, tt.format)
				}
			}
		})
	}
}

func TestLoadReducedMotion(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "parchment.toml")
	if err := os.WriteFile(path, []byte("version = 1\n[tui]\nreduced_motion = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := Load(path)
	if err != nil || !settings.ReducedMotion {
		t.Fatalf("file reduced_motion: settings=%+v err=%v", settings, err)
	}
	t.Setenv("PARCHMENT_REDUCED_MOTION", "false")
	settings, err = Load(path)
	if err != nil || settings.ReducedMotion {
		t.Fatalf("env override reduced_motion: settings=%+v err=%v", settings, err)
	}
	t.Setenv("PARCHMENT_REDUCED_MOTION", "sometimes")
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "PARCHMENT_REDUCED_MOTION") {
		t.Fatalf("invalid env reduced_motion err = %v", err)
	}
}
