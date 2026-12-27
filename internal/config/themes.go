package config

// BuiltInTheme is a named preset of theme mode and color overrides. An
// explicit color override in the configuration file or environment always
// wins over the preset value for that role.
type BuiltInTheme struct {
	Name      string
	Display   string
	Mode      string
	Primary   string
	Border    string
	Error     string
	Selection string
	Match     string
}

// builtInThemes is the initial set offered by the settings screen. The
// default preset keeps the historical auto palette with no overrides.
var builtInThemes = []BuiltInTheme{
	{Name: "default", Display: "Default", Mode: "auto"},
	{Name: "light", Display: "Light", Mode: "light"},
	{Name: "dark", Display: "Dark", Mode: "dark"},
	{Name: "sepia", Display: "Sepia", Mode: "light", Primary: "#8a5a2b", Border: "#9c7a4d", Error: "#b42318", Selection: "#f0d9a8", Match: "#e8b93e"},
	{Name: "high-contrast", Display: "High Contrast", Mode: "dark", Primary: "#ffd700", Border: "#ffffff", Error: "#ff6b6b", Selection: "#ffff00", Match: "#00e5ff"},
}

// BuiltInThemes returns the built-in themes in display order.
func BuiltInThemes() []BuiltInTheme {
	return append([]BuiltInTheme(nil), builtInThemes...)
}

// LookupBuiltInTheme returns the built-in theme with the given name. The
// empty name means the default theme.
func LookupBuiltInTheme(name string) (BuiltInTheme, bool) {
	if name == "" {
		name = "default"
	}
	for _, theme := range builtInThemes {
		if theme.Name == name {
			return theme, true
		}
	}
	return BuiltInTheme{}, false
}
