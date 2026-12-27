package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"log/slog"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/config"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/logging"
	"github.com/ramjac/parchment/internal/note"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

type output struct {
	out io.Writer
	err io.Writer
}

// lastCommand records which command ran, so Run can format an error
// with the relevant --help hint. It is reset by New and updated by the
// root's persistent pre-run hook.
var lastCommand *cobra.Command

// usageError marks a failure caused by how the command was invoked
// (bad arguments or flags, or a required flag omitted), so the error
// formatter can point at the command's --help instead of treating it
// as a runtime failure.
type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

func isUsageError(err error) bool {
	var target *usageError
	return errors.As(err, &target)
}

// Run builds the command tree, executes it, and formats any error
// through the shared error formatter. It returns the execution error.
func Run(stdout, stderr io.Writer) error {
	root := New(stdout, stderr)
	cmd, err := root.ExecuteC()
	if err != nil {
		reportError(stderr, cmd, err)
	}
	return err
}

func reportError(w io.Writer, cmd *cobra.Command, err error) {
	if err == nil || errors.Is(err, pflag.ErrHelp) {
		return
	}
	if isUsageError(err) {
		path := "parchment"
		if cmd != nil {
			path = cmd.CommandPath()
		} else if lastCommand != nil {
			path = lastCommand.CommandPath()
		}
		printError(w, err.Error(), fmt.Sprintf("Run '%s --help' for usage.", path))
		return
	}
	printError(w, err.Error())
}

// New creates the parchment command tree.
func New(stdout, stderr io.Writer) *cobra.Command {
	lastCommand = nil
	streams := output{out: stdout, err: stderr}
	root := &cobra.Command{
		Use:   "parchment [file]",
		Short: "Local-first notes, documents, spreadsheets, and presentations",
		Long: "Each Parchment artifact is an ordinary Markdown file that you name and place anywhere.\n" +
			"`parchment <file>` opens the file in the interactive editor, like `parchment tui <file>`.\n" +
			"Plain Markdown files open as notes and stay plain Markdown.\n" +
			"Existing PNG/JPEG files open in the native image viewer/editor.\n" +
			"Configuration is read from ~/.parchment/parchment.toml, which is created on first use.",
		Example:       "  parchment ~/Documents/ideas.md\n  parchment note create ~/Documents/ideas.md\n  parchment note show ~/Documents/ideas.md",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			lastCommand = cmd
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return runTUI(cmd, args[0], "", false)
		},
	}
	root.AddGroup(
		&cobra.Group{ID: "artifacts", Title: "Artifacts"},
		&cobra.Group{ID: "utilities", Title: "Utilities"},
	)
	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		out := cmd.OutOrStdout()
		renderHelpWithStyle(out, cmd, outputWidth(out), outputStyle(out))
	})
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		lastCommand = cmd
		return &usageError{err: err}
	})
	root.SetOut(stdout)
	root.SetErr(stderr)
	addEncodingFlag(root)

	notes := &cobra.Command{Use: "note", Short: "Create and manage Markdown notes"}
	root.AddCommand(groupCommand(notes))
	create := &cobra.Command{
		Use: "create <file>", Short: "Create a note file", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, service, err := open(cmd)
			if err != nil {
				return err
			}
			path, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			body, _ := cmd.Flags().GetString("body")
			n, err := service.Create(cmd.Context(), path, body)
			if err != nil {
				return err
			}
			drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			return finishCreate(cmd, streams, n.Path, artifact.NoteKind)
		},
	}
	create.Flags().String("body", "", "initial Markdown content")
	addEditFlag(create)
	notes.AddCommand(create)
	notes.AddCommand(&cobra.Command{
		Use: "show <file>", Short: "Show a note", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := open(cmd)
			if err != nil {
				return err
			}
			n, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			_, err = io.WriteString(streams.out, n.Body)
			return err
		},
	})
	edit := &cobra.Command{
		Use: "edit <file>", Short: "Replace a note's Markdown body", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, service, err := open(cmd)
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("body") {
				return fmt.Errorf("nothing to change: pass --body")
			}
			body, _ := cmd.Flags().GetString("body")
			_, err = service.Update(cmd.Context(), args[0], body)
			if err == nil {
				drainWarnings(repo, streams)
			}
			return err
		},
	}
	edit.Flags().String("body", "", "new Markdown content")
	notes.AddCommand(edit)
	notes.AddCommand(newPrintCmd(artifact.NoteKind, streams))
	addDocumentCommands(root, streams)
	addSpreadsheetCommands(root, streams)
	addPresentationCommands(root, streams)
	addImageCommands(root, streams)

	root.AddCommand(newConvertCmd(streams))
	root.AddCommand(newHistoryCmd())
	root.AddCommand(tuiCommand())
	styleCommandTree(root)
	return root
}

// styleCommandTree silences per-command usage/error printing (Run
// formats errors instead), assigns root command groups, and fills in
// Long descriptions and examples supplied centrally.
func styleCommandTree(root *cobra.Command) {
	groups := map[string]string{
		"note": "artifacts", "document": "artifacts", "spreadsheet": "artifacts",
		"presentation": "artifacts", "image": "artifacts",
		"convert": "utilities", "history": "utilities", "tui": "utilities",
	}
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		if cmd.Args != nil {
			validator := cmd.Args
			cmd.Args = func(c *cobra.Command, args []string) error {
				if err := validator(c, args); err != nil {
					return &usageError{err: err}
				}
				return nil
			}
		}
		if cmd.Parent() == root {
			if group, ok := groups[cmd.Name()]; ok {
				cmd.GroupID = group
			}
		}
		if cmd.Long == "" {
			if long, ok := commandLongs[cmd.CommandPath()]; ok {
				cmd.Long = long
			}
		}
		if cmd.Example == "" {
			if example, ok := commandExamples[cmd.CommandPath()]; ok {
				cmd.Example = example
			}
		}
		for _, child := range cmd.Commands() {
			walk(child)
		}
	}
	walk(root)
}

func open(cmd *cobra.Command) (*filerepo.Repository, *note.Service, error) {
	repo, settings, err := openStore()
	if err != nil {
		return nil, nil, err
	}
	return repo, note.NewService(repo, settings.UndoLimit), nil
}

func openDocuments(cmd *cobra.Command) (*filerepo.Repository, *document.Service, error) {
	repo, settings, err := openStore()
	if err != nil {
		return nil, nil, err
	}
	return repo, document.NewService(repo, settings.UndoLimit), nil
}

func openSpreadsheets(cmd *cobra.Command) (*filerepo.Repository, *spreadsheet.Service, error) {
	repo, settings, err := openStore()
	if err != nil {
		return nil, nil, err
	}
	return repo, spreadsheet.NewService(repo, settings.UndoLimit), nil
}

func openPresentations(cmd *cobra.Command) (*filerepo.Repository, *presentation.Service, error) {
	repo, settings, err := openStore()
	if err != nil {
		return nil, nil, err
	}
	return repo, presentation.NewService(repo, settings.UndoLimit), nil
}

// openStore resolves ~/.parchment/parchment.toml (or PARCHMENT_CONFIG) and
// returns a repository for standalone artifact files and application history.
func openStore() (*filerepo.Repository, config.Settings, error) {
	configPath, err := config.Path()
	if err != nil {
		return nil, config.Settings{}, err
	}
	if os.Getenv("PARCHMENT_CONFIG") == "" {
		if err := config.EnsureDefault(configPath); err != nil {
			return nil, config.Settings{}, err
		}
	} else if _, err := os.Stat(configPath); err != nil {
		return nil, config.Settings{}, fmt.Errorf("PARCHMENT_CONFIG: %w", err)
	}
	settings, err := config.Load(configPath)
	if err != nil {
		return nil, config.Settings{}, err
	}
	stateDir, err := config.Directory()
	if err != nil {
		return nil, config.Settings{}, err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, config.Settings{}, fmt.Errorf("ensure state directory: %w", err)
	}
	logger, closer, err := logging.Setup(stateDir, settings.LogLevel, settings.LogFormat)
	if err != nil {
		return nil, config.Settings{}, err
	}
	if globalCloser != nil {
		_ = globalCloser()
	}
	globalCloser = closer
	slog.SetDefault(logger)

	repo, err := filerepo.New(stateDir, filerepo.Options{
		LocalBackup: settings.LocalBackup,
		UndoLimit:   settings.UndoLimit,
	})
	if err != nil {
		return nil, config.Settings{}, err
	}
	return repo, settings, nil
}

// groupCommand makes a command group report unknown subcommands as errors
// instead of printing help and exiting successfully.
func groupCommand(group *cobra.Command) *cobra.Command {
	group.Args = cobra.NoArgs
	group.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
	return group
}

var globalCloser func() error

// Close cleans up resources held by the CLI (like open log files).
func Close() {
	if globalCloser != nil {
		closer := globalCloser
		globalCloser = nil
		_ = closer()
	}
}

func drainWarnings(repo *filerepo.Repository, streams output) {
	if repo == nil {
		return
	}
	for _, w := range repo.Warnings() {
		printWarning(streams.err, w.Error())
	}
}
