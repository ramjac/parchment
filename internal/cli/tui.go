package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"log/slog"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/imageedit"
	"github.com/ramjac/parchment/internal/note"
	"github.com/ramjac/parchment/internal/notetext"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/spreadsheet"
	"github.com/ramjac/parchment/internal/tui"
	"github.com/ramjac/parchment/internal/tui/termimg"
)

func protocolName(p termimg.GraphicsProtocol) string {
	switch p {
	case termimg.ProtocolKitty:
		return "kitty"
	case termimg.ProtocolITerm2:
		return "iterm2"
	case termimg.ProtocolSixel:
		return "sixel"
	default:
		return "none"
	}
}

var editorKinds = []artifact.Kind{
	artifact.NoteKind, artifact.DocumentKind, artifact.SpreadsheetKind, artifact.PresentationKind,
}

func tuiCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "tui <file>",
		Short: "Edit a file interactively",
		Long: "Opens one note, document, spreadsheet, presentation, or PNG/JPEG image file.\n" +
			"Plain Markdown files open as notes. A missing file is created; without --kind, the\n" +
			"editor asks which kind to create.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, _ := cmd.Flags().GetString("kind")
			return runTUI(cmd, args[0], artifact.Kind(kind), false)
		},
	}
	command.Flags().String("kind", "", "kind to create when the file is missing: note, document, spreadsheet, or presentation")
	addEncodingFlag(command)
	return command
}

func addEncodingFlag(command *cobra.Command) {
	command.Flags().String("encoding", notetext.Auto, "existing plain-note encoding: auto, utf-8, utf-16le, utf-16be, windows-1252, iso-8859-1, or shift-jis")
}

func resolveTUIEncoding(cmd *cobra.Command, path string, kind artifact.Kind) (string, error) {
	name, _ := cmd.Flags().GetString("encoding")
	encoding, err := notetext.ParseEncoding(name)
	if err != nil {
		return "", err
	}
	if cmd.Flags().Changed("encoding") {
		if kind != artifact.NoteKind {
			return "", errors.New("--encoding is only supported for existing plain-text notes")
		}
		if _, err := filerepo.Kind(path); !errors.Is(err, filerepo.ErrNotArtifact) {
			return "", errors.New("--encoding is only supported for existing plain-text notes")
		}
	}
	return encoding, nil
}

// runTUI opens arg in the interactive editor. edit opens an existing
// document in its editor instead of its reader.
func runTUI(cmd *cobra.Command, arg string, requested artifact.Kind, edit bool) error {
	path, kind, err := resolveTUITarget(arg, requested)
	if err != nil {
		return err
	}
	encoding, err := resolveTUIEncoding(cmd, path, kind)
	if err != nil {
		return err
	}
	repo, settings, err := openStore()
	if err != nil {
		return err
	}
	// One capability probe per session, not per render.
	slog.Debug("terminal capability detected", "operation", "capability", "protocol", protocolName(termimg.DetectProtocol()))
	lastPDFPath, err := repo.LastPDFPath(cmd.Context())
	if err != nil {
		printWarning(cmd.ErrOrStderr(), err.Error())
	}
	err = tui.Run(cmd.Context(), tui.Config{
		Path:          path,
		Kind:          kind,
		Edit:          edit,
		Notes:         note.NewService(repo, settings.UndoLimit),
		Documents:     document.NewService(repo, settings.UndoLimit),
		Spreadsheets:  spreadsheet.NewService(repo, settings.UndoLimit),
		Presentations: presentation.NewService(repo, settings.UndoLimit),
		Images:        imageedit.NewService(repo),
		Recovery:      repo,
		Theme:         settings.Theme,
		UndoLimit:     settings.UndoLimit,
		LastPDFPath:   lastPDFPath,
		PDFStore:      repo,
		NoteEncoding:  encoding,
		ReducedMotion: settings.ReducedMotion,
	})
	for _, w := range repo.Warnings() {
		printWarning(cmd.ErrOrStderr(), w.Error())
	}
	return err
}

// resolveTUITarget returns the absolute path and, for an existing file, its
// artifact kind. Plain Markdown files are notes. An empty kind means the file
// is missing and the editor asks which kind to create.
func resolveTUITarget(arg string, requested artifact.Kind) (string, artifact.Kind, error) {
	if requested != "" && !validEditorKind(requested) {
		return "", "", fmt.Errorf("--kind must be one of %q, %q, %q, or %q", editorKinds[0], editorKinds[1], editorKinds[2], editorKinds[3])
	}
	path, err := filepath.Abs(arg)
	if err != nil {
		return "", "", err
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return path, requested, nil
	} else if err != nil {
		return "", "", err
	}
	format, err := filerepo.ImageFormat(path)
	if err != nil {
		return "", "", err
	}
	kind := artifact.ImageKind
	if format == "" {
		kind, err = filerepo.Kind(path)
		if errors.Is(err, filerepo.ErrNotArtifact) {
			kind, err = artifact.NoteKind, nil
		}
	}
	if err != nil {
		return "", "", err
	}
	if requested != "" && requested != kind {
		return "", "", fmt.Errorf("%s is a %s, not a %s", path, kind, requested)
	}
	if !validEditorKind(kind) && kind != artifact.ImageKind {
		return "", "", fmt.Errorf("%s is a %s; the interactive editor cannot open it", path, kind)
	}
	return path, kind, nil
}

func validEditorKind(kind artifact.Kind) bool {
	for _, candidate := range editorKinds {
		if kind == candidate {
			return true
		}
	}
	return false
}

// addEditFlag adds --no-edit to a create command.
func addEditFlag(command *cobra.Command) {
	command.Flags().Bool("no-edit", false, "only create the file; do not open it in the editor")
}

// finishCreate opens a newly created file in its editor when Parchment runs
// in an interactive terminal; otherwise, as in scripts and pipelines, it
// prints the file's path.
func finishCreate(cmd *cobra.Command, streams output, path string, kind artifact.Kind) error {
	noEdit, _ := cmd.Flags().GetBool("no-edit")
	if !noEdit && streams.interactive() {
		return runTUI(cmd, path, kind, true)
	}
	_, err := fmt.Fprintf(streams.out, "%s\n", path)
	return err
}

// interactive reports whether standard input and the command's output are
// both terminals.
func (s output) interactive() bool {
	return streamsInteractive(os.Stdin, s.out)
}

func streamsInteractive(in io.Reader, out io.Writer) bool {
	input, inputOK := in.(*os.File)
	output, outputOK := out.(*os.File)
	return inputOK && outputOK && isTerminal(input) && isTerminal(output)
}

func isTerminal(file *os.File) bool {
	fd := file.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}
