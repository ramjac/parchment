package cli

import (
	"context"
	"errors"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/mcpserver"
)

// newMCPCommand serves Parchment operations to AI agents over stdio MCP.
// It writes nothing to stdout except MCP protocol frames: logging is set
// up by openStore to a file under the state directory. The server exits
// when the client disconnects (stdin closes).
func newMCPCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve Parchment operations to an AI agent over stdio MCP",
		Long: "Serve Parchment operations to an AI agent over the Model Context Protocol on stdin/stdout.\n" +
			"No network listener, daemon, account, or telemetry is involved, and the TUI is never launched.\n" +
			"Every tool takes an explicit file path. With --root, only paths inside a root may be read or\n" +
			"written; without --root, the client's MCP roots are used when provided, falling back to the\n" +
			"current working directory. The server exits when the client disconnects.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repo, settings, err := openStore()
			if err != nil {
				return err
			}
			roots, _ := cmd.Flags().GetStringSlice("root")
			server := mcpserver.New(repo, mcpserver.Options{UndoLimit: settings.UndoLimit, Roots: roots})
			err = server.Serve(cmd.Context(), &mcp.StdioTransport{})
			if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
				return nil
			}
			return err
		},
	}
	cmd.Flags().StringSlice("root", nil, "directory tools may read or write (repeatable); when omitted, client MCP roots are used, falling back to the working directory")
	return cmd
}
