package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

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

// lastCommand and lastFlagError record which command failed and whether
// the failure came from flag parsing, so Run can format the error with
// the relevant --help hint. They are reset by New and updated by the
// root's flag-error hook and persistent pre-run hook.
var lastCommand *cobra.Command
var lastFlagError bool

// Run builds the command tree, executes it, and formats any error
// through the shared error formatter. It returns the execution error.
func Run(stdout, stderr io.Writer) error {
	root := New(stdout, stderr)
	err := root.Execute()
	if err != nil {
		reportError(stderr, err)
	}
	return err
}

func reportError(w io.Writer, err error) {
	if err == nil || errors.Is(err, pflag.ErrHelp) {
		return
	}
	if lastFlagError || isUsageError(err) {
		path := "parchment"
		if lastCommand != nil {
			path = lastCommand.CommandPath()
		}
		printError(w, err.Error(), fmt.Sprintf("Run '%s --help' for usage.", path))
		return
	}
	printError(w, err.Error())
}

func isUsageError(err error) bool {
	message := err.Error()
	for _, marker := range []string{"unknown command", "unknown flag", "unknown shorthand", "flag needs an argument", "accepts ", "requires at least", "requires at most", "invalid argument"} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

// New creates the parchment command tree.
func New(stdout, stderr io.Writer) *cobra.Command {
	lastCommand, lastFlagError = nil, false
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
			lastCommand, lastFlagError = cmd, false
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
		renderHelp(out, cmd, outputWidth(out), outputColorEnabled(out))
	})
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		lastCommand, lastFlagError = cmd, true
		return err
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
			body, bodyChanged, err := bodyFromFlags(cmd)
			if err != nil {
				return err
			}
			if templateChanged(cmd) {
				if bodyChanged {
					return fmt.Errorf("--template cannot be combined with --body or --body-file")
				}
				templatePath, err := resolveTemplate(cmd, args[0])
				if err != nil {
					return err
				}
				template, err := service.Get(cmd.Context(), templatePath)
				if err != nil {
					return err
				}
				body = template.Body
			}
			n, err := service.Create(cmd.Context(), path, body)
			if err != nil {
				return err
			}
			drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			return finishCreate(cmd, streams, n.Path, artifact.NoteKind)
		},
	}
	addBodyFlags(create)
	addTemplateFlag(create)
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
			body, bodyChanged, err := bodyFromFlags(cmd)
			if err != nil {
				return err
			}
			if !bodyChanged {
				return fmt.Errorf("nothing to change: pass --body or --body-file")
			}
			_, err = service.Update(cmd.Context(), args[0], body)
			if err == nil {
				drainWarnings(repo, streams)
			}
			return err
		},
	}
	addBodyFlags(edit)
	notes.AddCommand(edit)
	notes.AddCommand(newPrintCmd(artifact.NoteKind, streams))
	addDocumentCommands(root, streams)
	addSpreadsheetCommands(root, streams)
	addPresentationCommands(root, streams)
	addImageCommands(root, streams)

	root.AddCommand(newConvertCmd(streams))
	root.AddCommand(newHistoryCmd())
	root.AddCommand(newMCPCommand())
	root.AddCommand(newLogsCmd())
	root.AddCommand(settingsCommand())
	root.AddCommand(tuiCommand())
	styleCommandTree(root)
	wrapCommandLogging(root)
	return root
}

// appVersion returns the build version, or "dev" for local builds.
func appVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// wrapCommandLogging times every runnable command and records its
// completion or failure. The logs command is excluded so reading logs
// does not append to them. No argument values beyond a file base name
// are recorded.
// appLogger is the application logger installed by openStore. Commands
// that never reach openStore (help, validation failures) must not log
// through Go's default logger, which writes to process stderr.
var appLogger *slog.Logger

func wrapCommandLogging(root *cobra.Command) {
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		if cmd.RunE != nil && cmd.Name() != "logs" && cmd.Name() != "help" && cmd.Name() != "completion" {
			original := cmd.RunE
			cmd.RunE = func(c *cobra.Command, args []string) error {
				start := time.Now()
				err := original(c, args)
				level := slog.LevelInfo
				message := "command completed"
				if err != nil {
					level = slog.LevelError
					message = "command failed"
				}
				attrs := []any{"command", c.CommandPath(), "version", appVersion()}
				if len(args) > 0 && (strings.Contains(args[0], "/") || strings.Contains(args[0], ".")) {
					attrs = append(attrs, "file", filepath.Base(args[0]))
				}
				if appLogger != nil {
					logging.Event(appLogger, level, logOperationFor(c), message, start, err, attrs...)
				}
				return err
			}
		}
		for _, child := range cmd.Commands() {
			walk(child)
		}
	}
	walk(root)
}

func logOperationFor(cmd *cobra.Command) string {
	parts := strings.Fields(cmd.CommandPath())
	if len(parts) == 0 {
		return "command"
	}
	verb := parts[len(parts)-1]
	parent := ""
	if len(parts) > 1 {
		parent = parts[len(parts)-2]
	}
	switch verb {
	case "import":
		return "import"
	case "export":
		return "export"
	case "print":
		return "render"
	case "convert":
		return "convert"
	case "show", "preview":
		return "open"
	case "tui":
		return "open"
	}
	if parent == "history" {
		return "history"
	}
	if len(parts) == 1 {
		return "open"
	}
	switch verb {
	case "create", "edit", "undo", "redo", "restore", "clean", "gc", "log",
		"add-sheet", "delete-sheet", "cell", "span", "unspan", "insert-row",
		"insert-column", "delete-row", "delete-column", "layout", "tracking",
		"accept", "reject", "review", "changes", "image", "images",
		"image-extract", "image-remove", "column-break", "page-break",
		"section-break", "resize", "crop":
		return "save"
	}
	return "command"
}

// styleCommandTree silences per-command usage/error printing (Run
// formats errors instead), assigns root command groups, and fills in
// Long descriptions and examples supplied centrally.
func styleCommandTree(root *cobra.Command) {
	groups := map[string]string{
		"note": "artifacts", "document": "artifacts", "spreadsheet": "artifacts",
		"presentation": "artifacts", "image": "artifacts",
		"convert": "utilities", "history": "utilities", "mcp": "utilities", "tui": "utilities", "logs": "utilities", "settings": "utilities",
	}
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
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
	start := time.Now()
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
	appLogger = logger
	slog.SetDefault(logger)
	logging.Event(logger, slog.LevelInfo, "startup", "logging configured", start, nil,
		"version", appVersion(), "log_level", settings.LogLevel, "log_format", settings.LogFormat)

	repo, err := filerepo.New(stateDir, filerepo.Options{
		LocalBackup: settings.LocalBackup,
		UndoLimit:   settings.UndoLimit,
	})
	if err != nil {
		logging.Event(logger, slog.LevelError, "startup", "repository setup failed", start, err)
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
	appLogger = nil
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
