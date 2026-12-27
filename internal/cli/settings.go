package cli

import (
	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/tui"
)

// settingsCommand opens the standalone settings and theme screen. It takes
// no artifact file, so it never interrupts an editor session.
func settingsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "settings",
		Short: "Preview and edit settings and themes",
		Long: "Opens the settings screen for the versioned TOML configuration\n" +
			"(~/.parchment/parchment.toml, or PARCHMENT_CONFIG). Built-in themes\n" +
			"are previewed live; Ctrl+S writes the file atomically, preserving\n" +
			"unmanaged keys and comments. Environment overrides win over the\n" +
			"file until they are unset.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Path()
			if err != nil {
				return err
			}
			_, settings, err := openStore()
			if err != nil {
				return err
			}
			return tui.RunSettings(cmd.Context(), tui.SettingsConfig{Path: path, Settings: settings})
		},
	}
}
