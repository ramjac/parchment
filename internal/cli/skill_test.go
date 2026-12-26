package cli

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func loadSkill(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../skills/parchment/SKILL.md")
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	return string(data)
}

func TestSkillFrontmatter(t *testing.T) {
	skill := loadSkill(t)
	if !strings.HasPrefix(skill, "---\n") {
		t.Fatal("skill does not start with frontmatter")
	}
	rest := skill[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		t.Fatal("skill frontmatter is not closed")
	}
	front := rest[:end]
	if !strings.Contains(front, "name: parchment\n") {
		t.Fatalf("skill frontmatter name is not parchment:\n%s", front)
	}
	if !strings.Contains(front, "description:") || !strings.Contains(front, "Parchment") {
		t.Fatalf("skill frontmatter has no usable description:\n%s", front)
	}
}

func splitShellWords(s string) []string {
	var words []string
	var cur strings.Builder
	inQuotes := false
	for _, r := range s {
		switch {
		case r == '"':
			inQuotes = !inQuotes
		case !inQuotes && (r == ' ' || r == '\t'):
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		words = append(words, cur.String())
	}
	return words
}

var backtickSpan = regexp.MustCompile("`([^`]+)`")

func skillInvocations(skill string) []string {
	var invocations []string
	inFence := false
	for _, line := range strings.Split(skill, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			if idx := strings.Index(line, "parchment "); idx >= 0 {
				invocations = append(invocations, strings.TrimSpace(line[idx:]))
			}
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "parchment ") {
			invocations = append(invocations, strings.TrimSpace(line))
		}
		for _, span := range backtickSpan.FindAllStringSubmatch(line, -1) {
			if idx := strings.Index(span[1], "parchment "); idx >= 0 {
				invocations = append(invocations, strings.TrimSpace(span[1][idx:]))
			}
		}
	}
	return invocations
}

func findChild(cmd *cobra.Command, name string) *cobra.Command {
	for _, child := range cmd.Commands() {
		if child.Name() == name {
			return child
		}
		for _, alias := range child.Aliases {
			if alias == name {
				return child
			}
		}
	}
	return nil
}

func flagSets(leaf *cobra.Command) []*pflag.FlagSet {
	var sets []*pflag.FlagSet
	for cmd := leaf; cmd != nil; cmd = cmd.Parent() {
		sets = append(sets, cmd.Flags(), cmd.PersistentFlags())
	}
	return sets
}

func TestSkillCommandsAndFlagsMatchCommandTree(t *testing.T) {
	root := New(&bytes.Buffer{}, &bytes.Buffer{})
	invocations := skillInvocations(loadSkill(t))
	if len(invocations) < 20 {
		t.Fatalf("found only %d parchment invocations in skill", len(invocations))
	}
	for _, invocation := range invocations {
		tokens := splitShellWords(invocation)
		if len(tokens) == 0 || tokens[0] != "parchment" {
			t.Fatalf("invocation does not start with parchment: %q", invocation)
		}
		leaf := root
		i := 1
		for i < len(tokens) && !strings.HasPrefix(tokens[i], "-") {
			child := findChild(leaf, tokens[i])
			if child == nil {
				break
			}
			leaf = child
			i++
		}
		for _, token := range tokens[i:] {
			if !strings.HasPrefix(token, "-") || token == "-" {
				continue
			}
			var found bool
			if strings.HasPrefix(token, "--") {
				name := strings.TrimPrefix(strings.SplitN(token, "=", 2)[0], "--")
				if name == "help" {
					continue
				}
				for _, set := range flagSets(leaf) {
					if set.Lookup(name) != nil {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: unknown flag --%s for %s", invocation, name, leaf.CommandPath())
				}
				continue
			}
			shorthand := rune(token[1])
			for _, set := range flagSets(leaf) {
				if set.ShorthandLookup(string(shorthand)) != nil {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: unknown shorthand -%c for %s", invocation, shorthand, leaf.CommandPath())
			}
		}
	}
}

func TestSkillCoversRequiredTopics(t *testing.T) {
	skill := loadSkill(t)
	for _, want := range []string{
		"--body-file -", "--csv-file -", "--no-edit", "--force",
		"--in-place", "--yes", "confirm: true", "16 MiB",
		"history log", "untrusted", "never overwrites",
		"parchment mcp", "--root", "spreadsheet_cell",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("skill does not cover %q", want)
		}
	}
}

var toolName = regexp.MustCompile(`^[a-z][a-z_]*$`)

func TestSkillMCPToolsMatchServer(t *testing.T) {
	lines := strings.Split(loadSkill(t), "\n")
	inSection := false
	found := map[string]bool{}
	for _, line := range lines {
		if strings.HasPrefix(line, "### MCP tools") {
			inSection = true
			continue
		}
		if inSection && strings.HasPrefix(line, "##") {
			break
		}
		if inSection {
			for _, span := range backtickSpan.FindAllStringSubmatch(line, -1) {
				if toolName.MatchString(span[1]) && strings.Contains(span[1], "_") || span[1] == "convert" {
					found[span[1]] = true
				}
			}
		}
	}
	want := []string{
		"note_create", "note_show", "note_edit",
		"document_create", "document_show", "document_edit",
		"presentation_create", "presentation_show", "presentation_edit", "presentation_preview",
		"spreadsheet_create", "spreadsheet_show", "spreadsheet_cell", "spreadsheet_add_sheet",
		"history_log", "history_undo", "history_redo", "history_restore",
		"artifact_info", "convert",
	}
	for _, name := range want {
		if !found[name] {
			t.Errorf("skill MCP tools section omits %s", name)
		}
	}
	for name := range found {
		known := false
		for _, w := range want {
			if name == w {
				known = true
			}
		}
		if !known {
			t.Errorf("skill MCP tools section names unknown tool %s", name)
		}
	}
}
