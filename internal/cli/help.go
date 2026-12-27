package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"

	"github.com/ramjac/parchment/internal/tui/theme"
)

// helpStyle renders help text with manual ANSI escapes so output is
// deterministic for a given width and styling decision. It mirrors the
// dark/light palette in internal/tui/theme without depending on Lip
// Gloss's global renderer, which sniffs the real stdout.
type helpStyle struct {
	enabled bool
	dark    bool
	profile colorprofile.Profile
}

func (s helpStyle) color(hex string, bold bool) func(string) string {
	if !s.enabled {
		return func(v string) string { return v }
	}
	r, g, b := hexToRGB(hex)
	var code string
	switch s.profile {
	case colorprofile.TrueColor:
		code = fmt.Sprintf("\x1b[%s38;2;%d;%d;%dm", map[bool]string{true: "1;", false: ""}[bold], r, g, b)
	case colorprofile.ANSI256:
		code = fmt.Sprintf("\x1b[%s38;5;%dm", map[bool]string{true: "1;", false: ""}[bold], hexToANSI256(r, g, b))
	case colorprofile.ANSI:
		code = fmt.Sprintf("\x1b[%s%dm", map[bool]string{true: "1;", false: ""}[bold], hexToANSI16(r, g, b))
	default:
		if !bold {
			return func(v string) string { return v }
		}
		code = "\x1b[1m"
	}
	return func(v string) string { return code + v + "\x1b[0m" }
}

// hexToANSI256 quantizes a color to the xterm 256-color cube or grayscale ramp.
func hexToANSI256(r, g, b int) int {
	if r == g && g == b {
		if r < 8 {
			return 16
		}
		if r > 248 {
			return 231
		}
		return 232 + (r-8)*24/247
	}
	quant := func(v int) int { return (v*5 + 127) / 255 }
	return 16 + 36*quant(r) + 6*quant(g) + quant(b)
}

// hexToANSI16 returns the nearest of the 16 basic ANSI foreground codes.
func hexToANSI16(r, g, b int) int {
	palette := [][3]int{{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0}, {0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229}, {127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0}, {92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255}}
	best, bestDist := 30, 1<<30
	for i, p := range palette {
		d := (r-p[0])*(r-p[0]) + (g-p[1])*(g-p[1]) + (b-p[2])*(b-p[2])
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	if best < 8 {
		return 30 + best
	}
	return 90 + best - 8
}

func (s helpStyle) heading(v string) string { return s.color(s.pick("#3e796d", "#72bfb0"), true)(v) }
func (s helpStyle) muted(v string) string   { return s.color(s.pick("#626a67", "#adb8b3"), false)(v) }
func (s helpStyle) code(v string) string    { return s.color(s.pick("#a63d00", "#fd971f"), false)(v) }
func (s helpStyle) bold(v string) string    { return s.color(s.pick("#626a67", "#adb8b3"), true)(v) }

func (s helpStyle) pick(light, dark string) string {
	if s.dark {
		return dark
	}
	return light
}

func hexToRGB(hex string) (int, int, int) {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff
}

// colorEnabled reports whether ANSI styling is appropriate for w: w must be
// a terminal and NO_COLOR must be unset. lookup and isTerm are seams so
// tests can exercise both branches without a real terminal.
func colorEnabled(w io.Writer, lookup func(string) (string, bool), isTerm func(*os.File) bool) bool {
	if _, set := lookup("NO_COLOR"); set {
		return false
	}
	file, ok := w.(*os.File)
	return ok && isTerm(file)
}

func outputColorEnabled(w io.Writer) bool {
	return colorEnabled(w, os.LookupEnv, isTerminal)
}

// outputProfile detects the color profile for w, or Ascii for non-files.
var outputProfile = func(w io.Writer) colorprofile.Profile {
	if file, ok := w.(*os.File); ok {
		return colorprofile.Detect(file, os.Environ())
	}
	return colorprofile.Ascii
}

func outputStyle(w io.Writer) helpStyle {
	return helpStyle{enabled: outputColorEnabled(w), dark: theme.AutoDark(), profile: outputProfile(w)}
}

func outputWidth(w io.Writer) int {
	if file, ok := w.(*os.File); ok {
		if width, _, err := term.GetSize(int(file.Fd())); err == nil && width > 0 {
			return clampWidth(width)
		}
	}
	if raw, ok := os.LookupEnv("COLUMNS"); ok {
		if width, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && width > 0 {
			return clampWidth(width)
		}
	}
	return 80
}

func clampWidth(width int) int {
	if width < 40 {
		return 40
	}
	if width > 200 {
		return 200
	}
	return width
}

// renderHelp writes the styled or plain help for cmd. width is the total
// line budget; styled selects ANSI output. Plain and styled help share
// order, headings, alignment, and wording.
func renderHelp(w io.Writer, cmd *cobra.Command, width int, styled bool) {
	style := helpStyle{enabled: styled, dark: theme.AutoDark(), profile: colorprofile.TrueColor}
	renderHelpWithStyle(w, cmd, width, style)
}

func renderHelpWithStyle(w io.Writer, cmd *cobra.Command, width int, style helpStyle) {
	write := func(s string) { fmt.Fprint(w, s) }
	description := cmd.Long
	if description == "" {
		description = cmd.Short
	}
	if description != "" {
		for _, paragraph := range strings.Split(description, "\n") {
			if strings.TrimSpace(paragraph) == "" {
				continue
			}
			writeWrapped(w, style, paragraph, width, 2, 2, 2)
		}
		write("\n")
	}
	write(style.heading("  USAGE") + "\n")
	for _, line := range usageLines(cmd) {
		for _, wrapped := range wrapWords(line, width, 4, 4) {
			write("    " + styleUsage(style, wrapped) + "\n")
		}
	}
	if len(cmd.Aliases) > 0 {
		write("    Aliases: " + style.muted(strings.Join(cmd.Aliases, ", ")) + "\n")
	}
	if children := visibleCommands(cmd); len(children) > 0 {
		write("\n")
		renderCommandGroups(w, style, cmd, children, width)
	}
	if flags := flagSections(cmd.LocalFlags(), cmd); len(flags) > 0 {
		write("\n" + style.heading("  FLAGS") + "\n")
		renderFlagSections(w, style, flags, width)
	}
	if inherited := flagSections(cmd.InheritedFlags(), cmd); len(inherited) > 0 {
		write("\n" + style.heading("  INHERITED FLAGS") + "\n")
		renderFlagSections(w, style, inherited, width)
	}
	if strings.TrimSpace(cmd.Example) != "" {
		write("\n" + style.heading("  EXAMPLES") + "\n")
		for _, line := range strings.Split(cmd.Example, "\n") {
			if strings.TrimSpace(line) != "" {
				write("    " + strings.TrimSpace(line) + "\n")
			}
		}
	}
	if len(visibleCommands(cmd)) > 0 {
		write("\n")
		for _, wrapped := range wrapWords(fmt.Sprintf("Use %q for more information about a command.", cmd.CommandPath()+" [command] --help"), width, 0, 0) {
			write(style.muted(wrapped) + "\n")
		}
	}
}

func usageLines(cmd *cobra.Command) []string {
	var lines []string
	if cmd.Runnable() {
		lines = append(lines, cmd.UseLine())
	}
	if len(visibleCommands(cmd)) > 0 {
		lines = append(lines, cmd.CommandPath()+" <command> [flags]")
	}
	if len(lines) == 0 {
		lines = append(lines, cmd.CommandPath()+" [flags]")
	}
	return lines
}

func styleUsage(style helpStyle, line string) string {
	if !style.enabled {
		return line
	}
	// Bold the command path; mute placeholders and optional parts.
	parts := strings.Fields(line)
	for i, part := range parts {
		if strings.HasPrefix(part, "<") || strings.HasPrefix(part, "[") {
			parts[i] = style.muted(part)
		} else {
			parts[i] = style.bold(part)
		}
	}
	return strings.Join(parts, " ")
}

func visibleCommands(cmd *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, child := range cmd.Commands() {
		if child.IsAvailableCommand() || child.Name() == "help" || child.Name() == "completion" {
			out = append(out, child)
		}
	}
	return out
}

func renderCommandGroups(w io.Writer, style helpStyle, cmd *cobra.Command, children []*cobra.Command, width int) {
	nameWidth := 0
	for _, child := range children {
		if n := utf8.RuneCountInString(child.Name()); n > nameWidth {
			nameWidth = n
		}
	}
	groups := cmd.Groups()
	if len(groups) == 0 {
		writeCommandRows(w, style, "  COMMANDS", children, width, nameWidth)
		return
	}
	wroteHeading := false
	for _, group := range groups {
		var members []*cobra.Command
		for _, child := range children {
			if child.GroupID == group.ID {
				members = append(members, child)
			}
		}
		if len(members) == 0 {
			continue
		}
		if wroteHeading {
			fmt.Fprint(w, "\n")
		}
		writeCommandRows(w, style, "  "+strings.ToUpper(group.Title), members, width, nameWidth)
		wroteHeading = true
	}
	var ungrouped []*cobra.Command
	for _, child := range children {
		if child.GroupID == "" {
			ungrouped = append(ungrouped, child)
		}
	}
	if len(ungrouped) > 0 {
		if wroteHeading {
			fmt.Fprint(w, "\n")
		}
		writeCommandRows(w, style, "  COMMANDS", ungrouped, width, nameWidth)
	}
}

func writeCommandRows(w io.Writer, style helpStyle, heading string, children []*cobra.Command, width, nameWidth int) {
	fmt.Fprintln(w, style.heading(heading))
	descIndent := 4 + nameWidth + 2
	for _, child := range children {
		fmt.Fprintf(w, "    %s%s", child.Name(), strings.Repeat(" ", nameWidth-utf8.RuneCountInString(child.Name())+2))
		writeWrapped(w, style, child.Short, width, descIndent, descIndent, 0, true)
	}
}

// flagGroupOrder lists flag groups by purpose, in display order. Flags
// whose name is absent fall into the General group.
var flagGroupOrder = []string{"Content", "Layout", "Output", "Tracking", "Chart", "Sheet", "Image", "Confirmation", "Editor", "General"}

var flagGroups = map[string]string{
	"body": "Content", "body-file": "Content", "csv-file": "Content",
	"page-size": "Layout", "orientation": "Layout", "margin": "Layout",
	"margin-top": "Layout", "margin-right": "Layout", "margin-bottom": "Layout",
	"margin-left": "Layout", "header": "Layout", "footer": "Layout",
	"page-numbers": "Layout", "font": "Layout", "slides-per-page": "Layout",
	"output": "Output", "format": "Output", "force": "Output", "csv": "Output",
	"track": "Tracking",
	"title": "Chart", "type": "Chart", "range": "Chart", "labels": "Chart",
	"sheet": "Sheet", "source-sheet": "Sheet",
	"alt": "Image", "strip-references": "Image",
	"yes": "Confirmation", "in-place": "Confirmation",
	"kind": "Editor", "encoding": "Editor", "no-edit": "Editor",
	"width": "Image", "height": "Image", "x": "Image", "y": "Image", "quality": "Image",
	"all": "General",
}

type flagSection struct {
	title string
	flags []*pflag.Flag
}

// flagGroupFor resolves a flag's purpose group. "header" means a chart
// data header under spreadsheet chart, and page-header text elsewhere.
func flagGroupFor(name string, cmd *cobra.Command) string {
	if name == "header" && strings.Contains(cmd.CommandPath(), " chart ") {
		return "Chart"
	}
	group := flagGroups[name]
	if group == "" {
		return "General"
	}
	return group
}

func flagSections(set *pflag.FlagSet, cmd *cobra.Command) []flagSection {
	byGroup := map[string][]*pflag.Flag{}
	var order []string
	set.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		group := flagGroupFor(f.Name, cmd)
		if group == "" {
			group = "General"
		}
		if _, ok := byGroup[group]; !ok {
			order = append(order, group)
		}
		byGroup[group] = append(byGroup[group], f)
	})
	// Display groups in flagGroupOrder, then any others in visit order.
	var sections []flagSection
	seen := map[string]bool{}
	for _, title := range flagGroupOrder {
		if flags, ok := byGroup[title]; ok {
			sections = append(sections, flagSection{title: title, flags: flags})
			seen[title] = true
		}
	}
	for _, title := range order {
		if !seen[title] {
			sections = append(sections, flagSection{title: title, flags: byGroup[title]})
		}
	}
	return sections
}

func renderFlagSections(w io.Writer, style helpStyle, sections []flagSection, width int) {
	showTitles := len(sections) > 1
	nameWidth := 0
	for _, section := range sections {
		for _, f := range section.flags {
			if n := utf8.RuneCountInString(flagName(f)); n > nameWidth {
				nameWidth = n
			}
		}
	}
	for _, section := range sections {
		if showTitles {
			fmt.Fprintf(w, "    %s\n", style.heading(section.title))
		}
		names := make([]string, len(section.flags))
		for i, f := range section.flags {
			names[i] = flagName(f)
		}
		descIndent := 4 + nameWidth + 2
		for i, f := range section.flags {
			if width-descIndent < 20 {
				fmt.Fprintf(w, "    %s\n", names[i])
				writeWrapped(w, style, flagDescription(f), width, 4, 4, 4, true)
				continue
			}
			fmt.Fprintf(w, "    %s%s", names[i], strings.Repeat(" ", nameWidth-utf8.RuneCountInString(names[i])+2))
			writeWrapped(w, style, flagDescription(f), width, descIndent, descIndent, 0, true)
		}
	}
}

func flagName(f *pflag.Flag) string {
	name := "--" + f.Name
	if f.Shorthand != "" {
		name = "-" + f.Shorthand + ", " + name
	} else {
		name = "    " + name
	}
	if f.Value.Type() != "bool" {
		name += " " + f.Value.Type()
	}
	return name
}

func flagDescription(f *pflag.Flag) string {
	desc := f.Usage
	if defaultText := flagDefault(f); defaultText != "" {
		desc += " (" + defaultText + ")"
	}
	return desc
}

func flagDefault(f *pflag.Flag) string {
	switch f.Value.Type() {
	case "bool":
		if f.DefValue == "true" {
			return "default true"
		}
	case "string":
		if f.DefValue != "" {
			return fmt.Sprintf("default %q", f.DefValue)
		}
	default:
		if f.DefValue != "" && f.DefValue != "0" {
			return "default " + f.DefValue
		}
	}
	return ""
}

// writeWrapped writes text wrapped at width. firstIndent and contIndent
// budget the first line and continuations; firstPrint is the indent
// printed before the first line (0 when a name column already occupies
// that space). When inline is true, backtick spans are styled as code.
func writeWrapped(w io.Writer, style helpStyle, text string, width, firstIndent, contIndent, firstPrint int, inline ...bool) {
	lines := wrapWords(text, width, firstIndent, contIndent)
	for i, line := range lines {
		indent := firstPrint
		if i > 0 {
			indent = contIndent
		}
		if len(inline) > 0 && inline[0] && style.enabled {
			line = styleInlineCode(style, line)
		}
		fmt.Fprintf(w, "%s%s\n", strings.Repeat(" ", indent), line)
	}
}

func wrapWords(text string, width, firstIndent, contIndent int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	indent := firstIndent
	current := ""
	flush := func() {
		if current != "" {
			lines = append(lines, current)
			current = ""
		}
		indent = contIndent
	}
	for _, word := range words {
		available := width - indent
		if available < 10 {
			available = 10
		}
		if current == "" {
			current = word
		} else if utf8.RuneCountInString(current)+1+utf8.RuneCountInString(word) <= available {
			current += " " + word
		} else {
			flush()
			current = word
		}
	}
	flush()
	return lines
}

func styleInlineCode(style helpStyle, line string) string {
	var out strings.Builder
	for len(line) > 0 {
		open := strings.IndexByte(line, '`')
		if open < 0 {
			out.WriteString(line)
			break
		}
		rest := line[open+1:]
		closeIdx := strings.IndexByte(rest, '`')
		if closeIdx < 0 {
			out.WriteString(line)
			break
		}
		out.WriteString(line[:open])
		out.WriteString(style.code(rest[:closeIdx]))
		line = rest[closeIdx+1:]
	}
	return out.String()
}
