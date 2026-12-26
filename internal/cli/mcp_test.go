package cli

import (
	"strings"
	"testing"
)

func TestMCPCommandHelp(t *testing.T) {
	c := newCLI(t)
	out, err := c.run("mcp", "--help")
	if err != nil {
		t.Fatalf("mcp --help: %v", err)
	}
	for _, want := range []string{"stdin/stdout", "--root", "exits when the client", "disconnects"} {
		if !strings.Contains(out, want) {
			t.Errorf("mcp --help missing %q\n%s", want, out)
		}
	}
}

func TestMCPCommandRegistered(t *testing.T) {
	cmd := New(nil, nil)
	for _, sub := range cmd.Commands() {
		if sub.Name() == "mcp" {
			if sub.Flags().Lookup("root") == nil {
				t.Fatal("mcp command missing --root flag")
			}
			return
		}
	}
	t.Fatal("mcp command not registered")
}
