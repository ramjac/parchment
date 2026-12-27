package cli

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/filerepo"
)

// addTemplateFlag adds --template to a create command. The template is an
// ordinary file the user names; Parchment keeps no template library or
// templates directory. Content is copied verbatim: no token substitution.
func addTemplateFlag(cmd *cobra.Command) {
	cmd.Flags().String("template", "", "create from an existing file, copying its content verbatim")
	// Reject --template combined with inline body input at flag validation
	// time, before any handler reads stdin or a body file.
	var bodyFlags []string
	for _, name := range []string{"body", "body-file"} {
		if cmd.Flags().Lookup(name) != nil {
			bodyFlags = append(bodyFlags, name)
		}
	}
	if len(bodyFlags) > 0 {
		cmd.MarkFlagsMutuallyExclusive(append([]string{"template"}, bodyFlags...)...)
	}
}

// templateChanged reports whether --template was supplied.
func templateChanged(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("template")
}

// resolveTemplate returns the absolute template path, rejecting standard
// input and a template identical to the destination. The destination must
// not exist; that is enforced by the service Create call.
func resolveTemplate(cmd *cobra.Command, dest string) (string, error) {
	path, _ := cmd.Flags().GetString("template")
	if path == "-" {
		return "", fmt.Errorf("--template requires a file path, not standard input")
	}
	templatePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	destPath, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	if templatePath == destPath {
		return "", fmt.Errorf("--template and the destination must be different files")
	}
	return templatePath, nil
}

// readTemplateRaw returns the raw bytes of a plain (non-artifact) template
// file, capped at the artifact size limit.
func readTemplateRaw(cmd *cobra.Command, templatePath string) (string, error) {
	data, err := readLimitedInput(cmd, templatePath, "template")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// isPlainTemplate reports whether err means the template file has no
// Parchment envelope and should be used as raw Markdown content.
func isPlainTemplate(err error) bool {
	return errors.Is(err, filerepo.ErrNotArtifact)
}
