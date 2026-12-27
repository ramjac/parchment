package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// EnvOverride describes one environment variable currently overriding a
// file setting.
type EnvOverride struct {
	Name  string
	Value string
	Field string
}

// EnvOverrides lists the Parchment environment overrides that are set, in
// a stable order. A set variable wins over the corresponding file value
// until it is unset.
func EnvOverrides() []EnvOverride {
	known := []struct{ name, field string }{
		{"PARCHMENT_THEME", "theme"},
		{"PARCHMENT_UNDO_LIMIT", "undo_limit"},
		{"PARCHMENT_LOG_LEVEL", "logging.level"},
		{"PARCHMENT_LOG_FORMAT", "logging.format"},
		{"PARCHMENT_REDUCED_MOTION", "tui.reduced_motion"},
		{"PARCHMENT_BACKUP_DESTINATION", "backup.local.destination"},
		{"PARCHMENT_CONFIG", "configuration file path"},
	}
	var overrides []EnvOverride
	for _, known := range known {
		if value, ok := os.LookupEnv(known.name); ok {
			overrides = append(overrides, EnvOverride{Name: known.name, Value: value, Field: known.field})
		}
	}
	return overrides
}

// Save writes settings to the versioned TOML file at path atomically. The
// existing file is patched line by line, so unmanaged keys, sections, and
// comments are preserved verbatim; only managed keys are replaced, added,
// or (for empty theme color overrides) removed. The write goes through a
// synced temporary file in the same directory followed by a rename, so a
// reader never sees a partial file.
func Save(path string, settings Settings) error {
	if err := validateSettings(settings); err != nil {
		return err
	}
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read config %s: %w", path, err)
	}
	if err == nil {
		if _, err := read(path); err != nil {
			return err
		}
	} else {
		existing = []byte(defaultFile)
	}
	patched, err := patchConfig(string(existing), settings)
	if err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	var check fileConfig
	if err := toml.Unmarshal([]byte(patched), &check); err != nil || check.Version != Version {
		return fmt.Errorf("write config %s: generated configuration is invalid", path)
	}
	dir := filepath.Dir(path)
	if err := ensureConfigDir(dir); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".parchment-*.toml")
	if err != nil {
		return fmt.Errorf("create config %s: %w", path, err)
	}
	tempPath := temp.Name()
	defer func() { _ = os.Remove(tempPath) }()
	_, err = temp.WriteString(patched)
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
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace config %s: %w", path, err)
	}
	return nil
}

func ensureConfigDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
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
	return nil
}

type managedKey struct {
	section string
	key     string
	line    string // empty means delete the key
}

func patchConfig(content string, settings Settings) (string, error) {
	themeName := settings.Theme.Name
	if themeName == "" {
		themeName = "default"
	}
	keys := []managedKey{
		{key: "version", line: "version = 1"},
		{key: "undo_limit", line: fmt.Sprintf("undo_limit = %d", settings.UndoLimit)},
		{section: "logging", key: "level", line: "level = " + strconv.Quote(settings.LogLevel)},
		{section: "logging", key: "format", line: "format = " + strconv.Quote(settings.LogFormat)},
		{section: "theme", key: "name", line: "name = " + strconv.Quote(themeName)},
		{section: "theme", key: "mode", line: "mode = " + strconv.Quote(settings.Theme.Mode)},
		{section: "theme", key: "primary", line: colorLine("primary", settings.Theme.Primary)},
		{section: "theme", key: "border", line: colorLine("border", settings.Theme.Border)},
		{section: "theme", key: "error", line: colorLine("error", settings.Theme.Error)},
		{section: "theme", key: "selection", line: colorLine("selection", settings.Theme.Selection)},
		{section: "theme", key: "match", line: colorLine("match", settings.Theme.Match)},
		{section: "tui", key: "reduced_motion", line: fmt.Sprintf("reduced_motion = %t", settings.ReducedMotion)},
	}
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	for _, managed := range keys {
		lines = patchKey(lines, managed)
	}
	return strings.Join(lines, "\n") + "\n", nil
}

func colorLine(key, value string) string {
	if value == "" {
		return ""
	}
	return key + " = " + strconv.Quote(value)
}

var (
	headerPattern = regexp.MustCompile(`^\s*\[([^\]]+)\]\s*(?:#.*)?$`)
	keyPattern    = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)\s*=`)
)

// sectionRange returns the index of the first line belonging to section
// (its header, or 0 for the top level) and the index just past its last
// line. ok is false when a named section is absent.
func sectionRange(lines []string, section string) (start, end int, ok bool) {
	if section == "" {
		for i, line := range lines {
			if headerPattern.MatchString(line) {
				return 0, i, true
			}
		}
		return 0, len(lines), true
	}
	for i, line := range lines {
		match := headerPattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		if strings.Join(strings.Fields(match[1]), "") == section {
			end = len(lines)
			for j := i + 1; j < len(lines); j++ {
				if headerPattern.MatchString(lines[j]) {
					end = j
					break
				}
			}
			return i + 1, end, true
		}
	}
	return 0, 0, false
}

func patchKey(lines []string, managed managedKey) []string {
	start, end, ok := sectionRange(lines, managed.section)
	if !ok {
		if managed.line == "" {
			return lines
		}
		lines = append(lines, "", "["+managed.section+"]", managed.line)
		return lines
	}
	var found []int
	for i := start; i < end; i++ {
		if match := keyPattern.FindStringSubmatch(lines[i]); match != nil && match[1] == managed.key {
			found = append(found, i)
		}
	}
	if managed.line == "" {
		for i := len(found) - 1; i >= 0; i-- {
			lines = append(lines[:found[i]], lines[found[i]+1:]...)
		}
		return lines
	}
	if len(found) > 0 {
		lines[found[0]] = managed.line
		for i := len(found) - 1; i >= 1; i-- {
			lines = append(lines[:found[i]], lines[found[i]+1:]...)
		}
		return lines
	}
	if managed.section == "" {
		return append([]string{managed.line}, lines...)
	}
	return insertAt(lines, end, managed.line)
}

func insertAt(lines []string, index int, line string) []string {
	lines = append(lines, "")
	copy(lines[index+1:], lines[index:])
	lines[index] = line
	return lines
}
