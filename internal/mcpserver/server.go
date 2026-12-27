// Package mcpserver exposes Parchment operations to AI agents over the
// Model Context Protocol (MCP) using a local stdio transport. It uses the
// same services and filerepo as the CLI, so writes are atomic, checked
// against the loaded snapshot for external edits, and recorded in history.
//
// The server never launches the TUI or an external editor, never listens on
// a network, and never writes to protocol stdout except through the MCP
// transport. Artifact content returned to clients is untrusted data: tools
// report it verbatim in structured results, and summaries never echo it.
//
// Initial scope (agreed for TASK-20): tools only. No MCP resources or
// prompts are registered; every operation takes an explicit file path.
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/note"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

// Options configure an MCP server.
type Options struct {
	// UndoLimit bounds per-artifact in-memory undo history for the services.
	UndoLimit int
	// Roots, when non-empty, are the only directories tools may read or
	// write. When empty, the client's MCP roots are used if the client
	// provides them, falling back to the server's working directory.
	Roots []string
}

// Server holds the services shared by every tool. Tool calls are serialized
// because the services track an active path for history.
type Server struct {
	repo   *filerepo.Repository
	notes  *note.Service
	docs   *document.Service
	pres   *presentation.Service
	sheets *spreadsheet.Service
	roots  []string
	cwd    string
	mu     sync.Mutex
	// snapshots holds the last artifact returned by a read or write for
	// each path, so edits can be checked against what the client last
	// saw instead of silently overwriting intervening external edits.
	snapshots     map[string]any
	snapshotOrder []string
}

const maxSnapshots = 32

func (s *Server) rememberSnapshot(path string, value any) {
	if s.snapshots == nil {
		s.snapshots = make(map[string]any)
	}
	if _, ok := s.snapshots[path]; !ok {
		s.snapshotOrder = append(s.snapshotOrder, path)
		for len(s.snapshotOrder) > maxSnapshots {
			delete(s.snapshots, s.snapshotOrder[0])
			s.snapshotOrder = s.snapshotOrder[1:]
		}
	}
	s.snapshots[path] = value
}

func snapshotOf[T any](s *Server, path string) (T, bool) {
	if value, ok := s.snapshots[path]; ok {
		if typed, ok := value.(T); ok {
			return typed, true
		}
	}
	var zero T
	return zero, false
}

// New returns a server backed by repo.
func New(repo *filerepo.Repository, opts Options) *Server {
	limit := opts.UndoLimit
	if limit < 1 {
		limit = 100
	}
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	var roots []string
	for _, root := range opts.Roots {
		if root = strings.TrimSpace(root); root != "" {
			roots = append(roots, root)
		}
	}
	return &Server{
		repo:   repo,
		notes:  note.NewService(repo, limit),
		docs:   document.NewService(repo, limit),
		pres:   presentation.NewService(repo, limit),
		sheets: spreadsheet.NewService(repo, limit),
		roots:  roots,
		cwd:    cwd,
	}
}

// MCPServer builds the MCP server with all initial tools registered.
func (s *Server) MCPServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "parchment", Version: "1.0.0"}, nil)
	s.registerTools(server)
	return server
}

// Serve runs the MCP server over transport until the client disconnects or
// ctx is cancelled.
func (s *Server) Serve(ctx context.Context, transport mcp.Transport) error {
	return s.MCPServer().Run(ctx, transport)
}

// textResult builds a result carrying only a readable summary; the typed
// output returned alongside it carries the structured payload.
func textResult(summary string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}}}
}

// codedError renders a domain error as a machine-readable code prefix so
// clients can distinguish, for example, an external-edit conflict from a
// held write lock without parsing prose.
func codedError(err error) error {
	switch {
	case errors.Is(err, filerepo.ErrChanged):
		return fmt.Errorf("external_edit_conflict: %w", err)
	case errors.Is(err, filerepo.ErrLockHeld):
		return fmt.Errorf("write_lock_held: %w", err)
	case errors.Is(err, filerepo.ErrExists):
		return fmt.Errorf("already_exists: %w", err)
	case errors.Is(err, note.ErrNotFound), errors.Is(err, document.ErrNotFound),
		errors.Is(err, presentation.ErrNotFound), errors.Is(err, spreadsheet.ErrNotFound),
		errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("not_found: %w", err)
	case errors.As(err, new(*filerepo.KindError)):
		return fmt.Errorf("kind_mismatch: %w", err)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("cancelled: %w", err)
	default:
		if msg := strings.ToLower(err.Error()); strings.Contains(msg, "not found") {
			return fmt.Errorf("not_found: %w", err)
		}
		return fmt.Errorf("error: %w", err)
	}
}

// resolvePath makes raw absolute, canonicalizes existing path components
// (so symlinks cannot escape a root), and verifies the result is inside an
// allowed root. It is applied to every input and output path.
func (s *Server) resolvePath(ctx context.Context, req *mcp.CallToolRequest, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("invalid_argument: path is required")
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", fmt.Errorf("invalid_argument: resolve %q: %w", raw, err)
	}
	canonical, err := canonicalize(abs)
	if err != nil {
		return "", fmt.Errorf("invalid_argument: resolve %q: %w", raw, err)
	}
	roots, err := s.allowedRoots(ctx, req)
	if err != nil {
		return "", err
	}
	for _, root := range roots {
		if withinRoot(canonical, root) {
			if err := verifyWithinRoot(root, canonical); err != nil {
				return "", err
			}
			return canonical, nil
		}
	}
	return "", fmt.Errorf("path_outside_roots: %s is outside the allowed roots", canonical)
}

// withinRoot reports whether canonical is root itself or a descendant of
// it. A root of "/" matches every absolute path.
func withinRoot(canonical, root string) bool {
	root = filepath.Clean(root)
	if root == string(filepath.Separator) {
		return filepath.IsAbs(canonical)
	}
	root = strings.TrimSuffix(root, string(filepath.Separator))
	return canonical == root || strings.HasPrefix(canonical, root+string(filepath.Separator))
}

// verifyWithinRoot re-checks containment through a directory handle opened
// on the root, so a directory component swapped for an out-of-root symlink
// after canonicalization is rejected instead of followed.
func verifyWithinRoot(root, canonical string) error {
	rootHandle, err := os.OpenRoot(root)
	if err != nil {
		return fmt.Errorf("path_outside_roots: cannot open root %q: %w", root, err)
	}
	defer rootHandle.Close()
	rel, err := filepath.Rel(root, canonical)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path_outside_roots: %s is outside the allowed roots", canonical)
	}
	if rel == "." {
		return nil
	}
	info, err := rootHandle.Lstat(rel)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("path_outside_roots: %s: %w", canonical, err)
		}
		// New file: its parent must exist inside the root and not be a link.
		parent, err := rootHandle.Lstat(filepath.Dir(rel))
		if err != nil || !parent.IsDir() || parent.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("path_outside_roots: %s has no in-root parent directory", canonical)
		}
		return nil
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("path_outside_roots: %s is a symbolic link", canonical)
	}
	return nil
}

// allowedRoots resolves the root set for one call: explicit --root flags
// win, then client-provided MCP roots, then the working directory.
func (s *Server) allowedRoots(ctx context.Context, req *mcp.CallToolRequest) ([]string, error) {
	if len(s.roots) > 0 {
		roots := make([]string, 0, len(s.roots))
		for _, root := range s.roots {
			canonical, err := canonicalizeRoot(root)
			if err != nil {
				return nil, fmt.Errorf("invalid_argument: root %q: %w", root, err)
			}
			roots = append(roots, canonical)
		}
		return roots, nil
	}
	if req != nil && req.Session != nil {
		caps := req.ClientCapabilities()
		if caps != nil && caps.RootsV2 != nil {
			fetchCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			result, err := req.Session.ListRoots(fetchCtx, nil)
			cancel()
			if err != nil {
				// A roots-capable client whose roots request failed must
				// not silently fall back to the working directory.
				return nil, fmt.Errorf("roots_unavailable: %w", err)
			}
			if len(result.Roots) > 0 {
				roots := make([]string, 0, len(result.Roots))
				for _, root := range result.Roots {
					if path, ok := rootURIToPath(root.URI); ok {
						if canonical, err := canonicalizeRoot(path); err == nil {
							roots = append(roots, canonical)
						}
					}
				}
				if len(roots) == 0 {
					return nil, errors.New("invalid_argument: client supplied roots but none are usable file paths")
				}
				return roots, nil
			}
			// A successful empty roots response means the client has no
			// roots to restrict to; fall through to the working directory.
		}
		// Clients without roots support fall back to the working directory.
	}
	canonical, err := canonicalizeRoot(s.cwd)
	if err != nil {
		return nil, fmt.Errorf("invalid_argument: working directory root: %w", err)
	}
	return []string{canonical}, nil
}

// canonicalize evaluates symlinks in the longest existing prefix of path
// and rejoins the remainder, so not-yet-created files are still checked
// against the real location of their parent directory.
func canonicalize(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	// Walk up to the nearest existing ancestor.
	remainder := ""
	current := abs
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("no existing ancestor for %s", abs)
		}
		if remainder == "" {
			remainder = filepath.Base(current)
		} else {
			remainder = filepath.Join(filepath.Base(current), remainder)
		}
		if resolved, err := filepath.EvalSymlinks(parent); err == nil {
			return filepath.Join(resolved, remainder), nil
		}
		current = parent
	}
}

func canonicalizeRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	return abs, nil
}

// rootURIToPath converts a file:// root URI to a local path. url.Parse
// already unescapes Path, so it is used directly: unescaping again would
// corrupt roots containing literal percent sequences.
func rootURIToPath(uri string) (string, bool) {
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Scheme != "file" {
		return "", false
	}
	path := parsed.Path
	if path == "" {
		return "", false
	}
	if parsed.Host != "" && parsed.Host != "localhost" {
		return "", false
	}
	return path, true
}

func requireBody(body *string) (string, error) {
	if body == nil {
		return "", errors.New("invalid_argument: body is required")
	}
	return *body, nil
}
