package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const Version = 1

// Theme defines the visual color mode and palette overrides. Name selects
// a built-in preset; explicit color fields override the preset.
type Theme struct {
	Name      string
	Mode      string
	Primary   string
	Border    string
	Error     string
	Selection string
	Match     string
}

// Settings is the fully resolved application configuration.
type Settings struct {
	UndoLimit     int
	LogLevel      string
	LogFormat     string
	LocalBackup   string
	Theme         Theme
	ReducedMotion bool
}

type fileConfig struct {
	Version   int  `toml:"version"`
	UndoLimit *int `toml:"undo_limit"`
	Logging   struct {
		Level  *string `toml:"level"`
		Format *string `toml:"format"`
	} `toml:"logging"`
	Backup struct {
		Local struct {
			Destination *string `toml:"destination"`
		} `toml:"local"`
	} `toml:"backup"`
	Theme struct {
		Name      *string `toml:"name"`
		Mode      *string `toml:"mode"`
		Primary   *string `toml:"primary"`
		Border    *string `toml:"border"`
		Error     *string `toml:"error"`
		Selection *string `toml:"selection"`
		Match     *string `toml:"match"`
	} `toml:"theme"`
	TUI struct {
		ReducedMotion *bool `toml:"reduced_motion"`
	} `toml:"tui"`
}

const defaultFile = "version = 1\n"

// Load resolves built-in defaults, the TOML file at path, and environment
// overrides. A missing file leaves the defaults in place.
func Load(path string) (Settings, error) {
	defaultBackup := ""
	settings := Settings{
		UndoLimit: 100, LogLevel: "warn", LogFormat: "text",
		LocalBackup: defaultBackup,
		Theme:       Theme{Mode: "auto"},
	}
	if path != "" {
		cfg, err := read(path)
		if err != nil {
			return Settings{}, err
		}
		apply(&settings, cfg)
	}
	if err := applyEnvironment(&settings); err != nil {
		return Settings{}, err
	}
	if err := validateSettings(settings); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func validateSettings(settings Settings) error {
	if settings.UndoLimit < 1 || settings.UndoLimit > 10000 {
		return errors.New("undo_limit must be between 1 and 10000")
	}
	if settings.Theme.Name != "" {
		if _, ok := LookupBuiltInTheme(settings.Theme.Name); !ok {
			return fmt.Errorf("invalid theme name %q", settings.Theme.Name)
		}
	}
	if settings.Theme.Mode != "auto" && settings.Theme.Mode != "light" && settings.Theme.Mode != "dark" {
		return fmt.Errorf("invalid theme mode %q (must be auto, light, or dark)", settings.Theme.Mode)
	}
	for _, hex := range []string{settings.Theme.Primary, settings.Theme.Border, settings.Theme.Error, settings.Theme.Selection, settings.Theme.Match} {
		if hex != "" && !isValidHexColor(hex) {
			return fmt.Errorf("invalid theme color %q (must be a 6-digit hex code like #RRGGBB)", hex)
		}
	}
	switch settings.LogLevel {
	case "debug", "info", "warn", "error", "off":
	default:
		return fmt.Errorf("invalid logging.level %q (want debug, info, warn, error, off)", settings.LogLevel)
	}
	switch settings.LogFormat {
	case "text", "json":
	default:
		return fmt.Errorf("invalid logging.format %q (want text, json)", settings.LogFormat)
	}
	return nil
}

func isValidHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, c := range s[1:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// Directory returns the per-user Parchment directory, ~/.parchment. It holds
// the configuration file and application state such as autosave recovery
// drafts. It never holds artifacts.
func Directory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, ".parchment"), nil
}

// Path returns the configuration file path: PARCHMENT_CONFIG when set,
// otherwise parchment.toml in Directory.
func Path() (string, error) {
	if value := os.Getenv("PARCHMENT_CONFIG"); value != "" {
		return filepath.Abs(value)
	}
	dir, err := Directory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "parchment.toml"), nil
}

// EnsureDefault creates a minimal versioned configuration file at path, and
// its parent directory with owner-only permissions, when the file is missing.
func EnsureDefault(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	// MkdirAll leaves an existing directory's mode unchanged; keep
	// Parchment's state directory owner-only even if it was pre-created.
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("inspect config directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("restrict config directory permissions: %w", err)
		}
	}
	if _, err := os.Lstat(path); err == nil {
		return nil
	}
	// Write and sync a temporary file, then link it into place without
	// replacing anything, so a concurrent launch never reads a partial file.
	temp, err := os.CreateTemp(dir, ".parchment-*.toml")
	if err != nil {
		return fmt.Errorf("create config %s: %w", path, err)
	}
	tempPath := temp.Name()
	defer func() { _ = os.Remove(tempPath) }()
	_, err = temp.WriteString(defaultFile)
	if err == nil {
		err = temp.Chmod(0o600)
	}
	if err == nil {
		err = temp.Sync()
	}
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	switch err := os.Link(tempPath, path); {
	case err == nil, errors.Is(err, os.ErrExist):
		return nil
	}
	// Filesystems without hard links: fall back to an exclusive create.
	return createExclusive(path)
}

func createExclusive(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create config %s: %w", path, err)
	}
	_, err = file.WriteString(defaultFile)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write config %s: %w", path, err)
	}
	return nil
}

func read(path string) (fileConfig, error) {
	var cfg fileConfig
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.Version != Version {
		return cfg, fmt.Errorf("config %s has unsupported version %d (want %d)", path, cfg.Version, Version)
	}
	return cfg, nil
}

func apply(settings *Settings, cfg fileConfig) {
	if cfg.UndoLimit != nil {
		settings.UndoLimit = *cfg.UndoLimit
	}
	if cfg.Logging.Level != nil {
		settings.LogLevel = *cfg.Logging.Level
	}
	if cfg.Logging.Format != nil {
		settings.LogFormat = *cfg.Logging.Format
	}
	if cfg.Backup.Local.Destination != nil {
		settings.LocalBackup = *cfg.Backup.Local.Destination
	}
	if cfg.Theme.Name != nil {
		settings.Theme.Name = *cfg.Theme.Name
	}
	if cfg.Theme.Mode != nil {
		settings.Theme.Mode = *cfg.Theme.Mode
	}
	if cfg.Theme.Primary != nil {
		settings.Theme.Primary = *cfg.Theme.Primary
	}
	if cfg.Theme.Border != nil {
		settings.Theme.Border = *cfg.Theme.Border
	}
	if cfg.Theme.Error != nil {
		settings.Theme.Error = *cfg.Theme.Error
	}
	if cfg.Theme.Selection != nil {
		settings.Theme.Selection = *cfg.Theme.Selection
	}
	if cfg.Theme.Match != nil {
		settings.Theme.Match = *cfg.Theme.Match
	}
	if cfg.TUI.ReducedMotion != nil {
		settings.ReducedMotion = *cfg.TUI.ReducedMotion
	}
}

func applyEnvironment(settings *Settings) error {
	if value, ok := os.LookupEnv("PARCHMENT_BACKUP_DESTINATION"); ok {
		settings.LocalBackup = value
	}
	if value, ok := os.LookupEnv("PARCHMENT_UNDO_LIMIT"); ok {
		if limit, err := strconv.Atoi(value); err == nil {
			settings.UndoLimit = limit
		} else {
			settings.UndoLimit = 0
		}
	}
	if value, ok := os.LookupEnv("PARCHMENT_LOG_LEVEL"); ok {
		settings.LogLevel = strings.ToLower(value)
	}
	if value, ok := os.LookupEnv("PARCHMENT_LOG_FORMAT"); ok {
		settings.LogFormat = strings.ToLower(value)
	}
	if value, ok := os.LookupEnv("PARCHMENT_THEME"); ok {
		if preset, ok := LookupBuiltInTheme(strings.ToLower(value)); ok {
			settings.Theme.Name, settings.Theme.Mode = preset.Name, preset.Mode
		} else {
			settings.Theme.Mode = strings.ToLower(value)
		}
	}
	if value, ok := os.LookupEnv("PARCHMENT_REDUCED_MOTION"); ok {
		parsed, err := strconv.ParseBool(strings.ToLower(value))
		if err != nil {
			return fmt.Errorf("invalid PARCHMENT_REDUCED_MOTION %q (want true or false)", value)
		}
		settings.ReducedMotion = parsed
	}
	return nil
}
