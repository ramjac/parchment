# Future Work

This document lists open or undecided work only. Completed implementation
phases and merged PR checklists are intentionally omitted. See the
[User Guide](docs/User_Guide.md) for current behavior and the
[Technical Guide](docs/Technical_Guide.md) for architecture and format details.

## Cross-platform support and 1.0 releases

> **Status: Partially complete.** Lossless handling of Windows-authored
> plain-text notes (UTF-8 with/without BOM, UTF-16LE/BE, Windows-1252,
> ISO-8859-1, Shift-JIS, and per-boundary LF/CRLF/CR preservation across edits,
> undo/redo, and recovery) is implemented for the Notes TUI (`internal/notetext`,
> `internal/filerepo/note_text.go`, `internal/tui/editor/text.go`,
> `internal/tui/note_recovery.go`, and `--encoding` in `internal/cli/tui.go`),
> though it does not apply to noninteractive note CLI commands or typed
> artifacts. Platform-specific file locking and directory sync
> (`internal/filerepo/lock_*.go`, `dirsync_*.go`), `.gitattributes` LF checkout
> rules, and cross-platform test portability fixes are in place. CI
> (`.github/workflows/ci.yml`, running on `ubuntu-latest`) now runs
> `go test -race` on Linux, smoke-tests the Linux CLI binary, and cross-builds
> static binaries while compiling and vetting all production and test packages
> for `linux/amd64`, `linux/arm64`, `darwin/arm64`, `darwin/amd64`,
> `windows/amd64`, and `windows/arm64`. Linux `amd64` prerelease packaging
> exists (`.github/workflows/release.yml`,
> `.github/scripts/package-linux-release.sh`). Manual native macOS/Windows test
> execution and interactive terminal validation, multi-platform 1.0 release
> packages and checksums, and platform documentation remain open.

Make ordinary Windows-authored Markdown usable on every supported platform,
and prepare native Linux, macOS, and Windows releases for 1.0.0.

- **Validate native platform support:** Build and run tests on macOS and
  Windows as well as Linux, then exercise CLI and interactive workflows in
  their terminals. Verify paths and configuration, file locking and atomic
  saves, recovery and history, terminal input and rendering, and clipboard
  behavior. Add macOS and Windows CI and document supported environments and
  any remaining limitations.
- **Ship all three platforms by 1.0.0:** Decide which architectures to support,
  produce and verify Linux, macOS, and Windows release packages and checksums,
  and document installation and any platform-specific requirements. Keep
  existing beta releases Linux-only until the additional packages are ready.

## TUI and usability improvements

> **Priority: Before 1.0.** Improve everyday usability through a shared,
> iterative review of each artifact type. The current experience is usable
> but needs polish; identify specific friction before choosing changes.

Work through notes, documents, spreadsheets, presentations, and images
separately, then review consistency across them. For each artifact type:

1. **User: use and observe.** Try representative tasks such as opening,
   navigating, editing, saving, finding, recovering, and exiting, as applicable.
   Share confusing or cumbersome moments, desired outcomes, and screenshots
   or short recordings. Try other TUI apps if useful and share examples with
   notes about what works and why; a static screenshot cannot capture every
   interaction.
2. **Assistant: investigate and propose.** Reproduce the reported workflows,
   inspect relevant screens and controls, and identify concrete improvements
   and tradeoffs. Review focus, modes, contextual shortcuts, feedback, and
   confirmations; consider keyboard and mouse use, small terminals, and light,
   dark, and limited-color displays. Adapt external ideas to Parchment's
   file-first workflow and consider existing Bubbles components where
   appropriate outside the native text editors.
3. **Together: prioritize and decide.** Agree on a focused set of changes for
   1.0 and defer lower-priority ideas. Resolve interaction and visual design
   choices together rather than assuming a preferred design.
4. **Assistant: implement and verify.** Make the agreed changes and provide
   before/after screenshots or recordings and relevant regression tests,
   following the [TUI Design Contract](docs/TUI_Design.md). Preserve existing
   editing, recovery, and accessibility behavior.
5. **User: try the result.** Repeat the workflows in a real terminal and
   provide feedback. Iterate until the agreed 1.0 issues are resolved or
   explicitly deferred; record remaining issues and decisions here.

After all five artifact types have been reviewed, jointly check cross-screen
consistency and confirm the agreed 1.0 usability work is complete.

### Agreed 1.0 TUI work

> **Priority: Before 1.0.** These items came out of the TUI research review.
> Interface improvements for features Parchment already has belong in 1.0;
> new capabilities are listed under
> [New features: Parchment 2.0](#new-features-parchment-20).

These are separate work items, roughly in the order they should land. The
[TUI Design Contract](docs/TUI_Design.md) defines the target behavior for
each one; read the linked section, plus
[Design direction](docs/TUI_Design.md#design-direction) and
[Terminal capabilities](docs/TUI_Design.md#terminal-capabilities), before
starting. The [User Guide](docs/User_Guide.md) describes current behavior;
update it, and any other affected docs, when a change ships. Use Parchment
fixtures for screenshots and recordings; the external research screenshots
are not committed and are not needed.

1. **Fix Find in Notes and Documents.** When several results are on screen,
   the active occurrence is not visually distinct. The shared prompt also
   looks the same in source and rendered views, but a jump in rendered views
   can move focus out of Find while a jump in the editor does not. Follow
   [Find in Notes and Documents](docs/TUI_Design.md#find-in-notes-and-documents).
   Start with `internal/tui/findbar.go`, the native text editor's match
   rendering, and the Note and Document source and rendered view handlers.
   Keep the shared prompt and matching conventions; don't change other
   artifact types' Find behavior as a side effect. Extend the existing editor
   and `viewer_search_test.go` coverage: use two hits on one line and another
   offscreen, repeat next/previous through wrap in both directions, verify the
   highlighted occurrence moves with the counter even in monochrome, and
   verify dismissal and stale asynchronous results don't restore highlights.
   Moving among known matches must not rescan or restyle the whole artifact.
   Until item 3 lands, the Document reader and print preview are the
   rendered views the contract calls Preview.
2. **Add bottom sheet tabs to the spreadsheet grid.** Expose the sheets that
   are already reachable through keyboard navigation, following
   [Spreadsheet sheet tabs](docs/TUI_Design.md#spreadsheet-sheet-tabs). Start
   with the existing grid sheet-switch handling in `internal/tui/spreadsheet.go`;
   check existing components before adding a bespoke control. Verify keyboard
   and mouse select the same sheet, a narrow terminal with long sheet names
   keeps the active tab visible and hidden sheets reachable, and switching
   after a buffered edit neither loses it nor writes the file. Check that
   Find jumps and sheet deletion leave the right tab active.
3. **Consolidate Document views into Edit and Preview tabs.** Documents
   currently have three views: the reader, where existing documents open;
   the source editor; and the editor's `F5` paginated print preview. The two
   rendered views are redundant and confusing. Decision: merge them into one
   **Preview** tab with a page-layout toggle, and open existing documents in
   **Edit** with the outline. Follow the Documents rules in
   [Edit and Preview tabs](docs/TUI_Design.md#edit-and-preview-tabs).
   Start with routing in `internal/tui/model.go` and
   `internal/tui/documents.go`, the reader in `documents_reader.go`, and the
   editor and print preview in `documents_editor.go`. Preview must keep the
   reader's progressive loading, bounded windows, background search, and
   resource limits; don't regress the
   [Long-document reader](#long-document-reader-loading-and-rendering) work.
   Run Pages layout as a cancellable Bubble Tea command with explicit limits,
   off the update path.
   - `us-history.md` (843 KB) must open in Edit; `war-and-peace.md`
     (3.3 MB, over the editor's 1,000,000-byte and 10,000-line limits) must
     open in Preview with a notice instead of failing. Compare open-to-first-
     frame times with [Performance Baselines](docs/Performance_Baselines.md)
     and record material changes there.
   - Test that switching tabs with unsaved edits preserves cursor, selection,
     viewport, and outline position; that Preview shows the unsaved draft;
     that `Ctrl+P` exports the draft from either tab; that outline and link
     clicks keep working in Preview and a double-click maps to the draft
     position; and that Pages is requested lazily, cancellable, and explained
     as unavailable for `war-and-peace.md`. Test that Close from either tab
     confirms unsaved edits, keeps the draft on cancel, and removes the
     recovery draft on confirm, and that saved-file actions are unavailable,
     with an explanation, while edits are unsaved.
   - Update the Documents section of the User Guide, intentionally reviewed
     goldens such as `document-reader.golden`, and the Technical Guide if it
     describes the reader. In `AGENTS.md`, replace the transitional sentence
     about the planned Document view consolidation with the shipped rule.
4. **Add Edit and Preview tabs to Notes, then Presentations.** Reuse the tab
   control from item 3, following
   [Edit and Preview tabs](docs/TUI_Design.md#edit-and-preview-tabs). Notes
   switch between the editor and the existing `F5` Markdown preview.
   Presentations keep the slide view as their home tab, now Preview, with
   the source editor as Edit; recovered drafts still open in Edit. Leaving the
   Presentation source editor currently discards unsaved edits after a
   warning; as a tab switch, it must keep them. Presentation `q` must also go
   through the shared Close confirmation. Ship Notes first. Demonstrate keyboard and mouse
   switching with unsaved edits and a non-default cursor or slide position,
   including at a narrow size, and review that evidence before doing
   Presentations. Confirm the normal open, save, and exit paths still work.
5. **Add activity indicators and transient notifications.** Long operations
   show only static status text, such as `Saving…`, `Exporting PDF… (esc
   cancels)`, `Loading…`, and `Searching…`, and report success with a status
   message. Parchment has no spinner, progress bar, or transient notification.
   Follow
   [Progress and notifications](docs/TUI_Design.md#progress-and-notifications),
   which defines which user-initiated operations announce completion and
   which background work does not. Inventory long-running operations that
   return a typed result message, including open, save, PDF export, reader
   rendering and search, chart previews, and image processing. Then build one
   shared indicator and notification component, evaluating `bubbles/spinner`
   and `bubbles/progress` first. Test with explicit tick messages and
   controlled time: no indicator for fast work, no ticks while idle,
   cancellation hints that still work, success notices that dismiss
   themselves, and failures that persist. Notifications replace the existing
   success status messages rather than duplicating them. Update existing
   status assertions rather than deleting them.
6. **Add a help overlay and shorten the shortcut strip.** Each screen shows
   one muted strip of contextual shortcuts directly below the header, and it
   truncates at ordinary widths; the spreadsheet grid lists about twenty.
   Follow [Help and shortcuts](docs/TUI_Design.md#help-and-shortcuts): keep
   one strip in that position with only common actions and an `F1 help` hint,
   and add the overlay on `F1` everywhere, plus `?` where it cannot be typed
   text. Define each converted screen's bindings once and derive dispatch,
   the strip, and the overlay from them, evaluating `bubbles/key` and
   `bubbles/help`. Implement the keyboard overlay first; clickable entries are
   a follow-up. Test that the overlay lists every binding the screen handles,
   `F1` never inserts text, closing restores state, and a small terminal can
   scroll the overlay.
7. **Refresh forms, dialogs, and controls.** Apply
   [Controls and forms](docs/TUI_Design.md#controls-and-forms) to each
   existing form and prompt: the spreadsheet chart form, where the chart type
   is a text field cycled between `bar` and `line`; the Document Break prompt
   (`Alt+S` followed by typed codes such as `p`, `cb`, or `2c`); Document page
   setup and toolbar controls; PDF output-path prompts; image crop and resize
   forms; and discard, overwrite, and recovery confirmations. Replace typed
   codes and cycled values with visible choices, keeping existing codes as
   optional accelerators. Provide before/after evidence per form, including
   validation errors and a narrow terminal, and test mouse hit areas against
   the drawn extents.
8. **Apply the visual hierarchy across screens.** Follow
   [Visual hierarchy](docs/TUI_Design.md#visual-hierarchy) for pane focus
   borders, selection markers that differ from chrome, primary and secondary
   text, and key-hint styling, and
   [Frame titles and counters](docs/TUI_Design.md#frame-titles-and-counters)
   for frame borders. Today every frame is a plain box: names sit in the
   header row (`parchment · path`, the Presentation deck title, or the
   spreadsheet's name), and position appears in varying places, such as
   `— 1/1` in the Presentation header, and `Slide 1 of 1` and the
   spreadsheet's `1×1` below the frame. Move names and positions into frame
   borders with one shared border helper, and stop repeating them in the
   header and status rows. Add theme roles in the shared theme instead of
   local colors. Work one artifact type at a time,
   review golden changes intentionally, and check light and dark themes plus
   every color profile. The Document outline already indents headings; tree
   guides are optional.
9. **Reduce modal interactions.** Following
   [Design direction](docs/TUI_Design.md#design-direction), inventory
   commands that depend on hidden state or multi-key sequences: spreadsheet
   `i` / `d` followed by `r`, `c`, or `s`, the `v` selection state, and
   single-letter commands; Document reader letters; the Document `Alt+S`
   break codes; and presentation navigation letters. Propose, for agreement
   before implementation, which commands should get visible alternatives such
   as menus, toolbar buttons, or labeled choices, and which pending states
   need on-screen continuations. Don't remove existing shortcuts without that
   agreement.
10. **Make the editor cursor easier to find.** Add the cursor-line background
    and gutter focus bar from
    [Text editors](docs/TUI_Design.md#text-editors) to `internal/tui/editor`.
    Test highlight precedence with Find matches and selections, and benchmark
    with `BenchmarkGuideNoteEditor` to confirm view cost stays proportional
    to visible rows.
11. **Verify terminal capability fallbacks and glyphs.** Following
    [Terminal capabilities](docs/TUI_Design.md#terminal-capabilities), audit
    non-ASCII glyphs in `internal/tui` and add ASCII fallbacks for the Ascii
    profile. Reuse the existing detection (`terminalColorProfile` and
    `termimg.DetectProtocol`) rather than adding new terminal queries. Use [Glyphs](https://github.com/maaslalani/glyphs) only as a
    lookup aid for choosing symbols, not as a dependency. Record a short
    manual check of representative screens in at least one capable terminal
    (Kitty, WezTerm, or Ghostty), a basic terminal, and inside `tmux`, noting
    graphics, keyboard, and color behavior.
12. **Style CLI help.** `parchment --help` uses Cobra's default output:
    unstyled title-case sections, ungrouped flags, and long flag descriptions
    that run past the terminal width. Follow
    [CLI help](docs/TUI_Design.md#cli-help), which draws on the help of
    [Freeze](https://github.com/charmbracelet/freeze) and
    [Pop](https://github.com/charmbracelet/pop). Cover the root command and
    every subcommand, and add examples where a command has none. Warnings and
    errors on stderr get the same treatment: today some start with
    `warning:`, others are bare sentences or raw error strings (for example,
    document export warnings in `internal/cli/documents.go`). Route them
    through one shared formatter. Evaluate
    [Fang](https://github.com/charmbracelet/fang) against custom Cobra
    templates; keep Cobra and don't add Viper. Help must be plain text when
    output is not a terminal or `NO_COLOR` is set, because scripts and AI
    agents read it. Cover both forms with CLI tests using injected streams.

### Screen transitions

Explore whether subtle transitions make switching between reader, editor, and
preview views feel clearer and more polished. Most such switches currently
redraw immediately. Parchment already uses
[Harmonica](https://github.com/charmbracelet/harmonica) for presentation slide
transitions; evaluate whether it is useful for other transitions rather than
assuming every switch needs animation.

- **Assistant:** Identify candidate transitions across artifact types and
  prototype a focused example, preserving focus, cursor, selection, and view
  state. Keep input responsive and handle resize, rapid navigation, graphics,
  and small terminals safely; assess reduced-motion or immediate alternatives.
- **Together:** Review recordings and real-terminal behavior for clarity,
  speed, and distraction. Agree on where transitions improve the experience
  and whether any animation controls are needed.
- **Assistant:** Implement only agreed changes and add deterministic tests
  for completion, cancellation, and preserved state. Keep immediate switching
  where animation would interfere with usability.

## New features: Parchment 2.0

> **Priority: Parchment 2.0.** These new capabilities came out of the TUI
> research review. Interface polish for features that already exist is in
> [Agreed 1.0 TUI work](#agreed-10-tui-work).

Each feature must follow the core principles in `AGENTS.md`. Artifacts remain
ordinary files the user names and places. Do not add a managed directory, or
directory listing, scanning, or search. Work offline without daemons,
accounts, or telemetry. Never launch an external editor. Services own domain
rules, `internal/filerepo` owns persistence, and the CLI, TUI, and any new
interface only orchestrate them. Items marked **Together** need a decision
before implementation.

### Consistent piped input and output

Some commands already read standard input: `document create` / `edit` and
`presentation create` / `edit` accept `--body-file -`. Others do not: `note
create` / `edit` accept only `--body`, and `spreadsheet create --csv-file`
requires a path. `show` commands print to standard output, and `spreadsheet
export` defaults to it. Make piping consistent for scripts and AI agents:

- In scope: add `--body-file` with `-` to `note create` and `note edit`, and
  accept `--csv-file -` in `spreadsheet create`. Image, DOCX, and ODT import
  are out of scope. Standard input uses the same per-format read limit as the
  equivalent file input, such as the existing 32 MiB guard for presentation
  source and CSV. Keep enforcing the 16 MiB artifact-size limit before
  writing, and refuse oversized input without creating or changing a file.
- Read standard input only when `-` is given, never just because it isn't a
  terminal, so scripts can't hang.
- The destination is always an explicit path; piped input never names or
  creates a file implicitly, and existing overwrite protections still apply.
- Audit text output so content-producing commands can write to standard
  output when no output path is given. Binary formats such as PDF, DOCX, and
  ODT still require an output path.
- **Together:** define a JSON spreadsheet input format, such as rows of values
  or named sheets of cells, using the same literal and formula rules as CSV
  import. Decide whether `show` commands need a `--json` form, and whether
  `parchment <file>` with piped input should open the TUI with that content
  as an unsaved draft.
- Test with injected standard input, temporary `HOME`, and `t.Chdir`, like
  the existing CLI tests.

### MCP server

Make Parchment usable by AI agents through the
[Model Context Protocol](https://modelcontextprotocol.io/), alongside the CLI.

- `parchment mcp` runs a server over standard input and output. The MCP client
  starts it, and it exits when the client disconnects. Don't add a network
  listener, background daemon, account, or telemetry. Evaluate the official
  [Go SDK](https://github.com/modelcontextprotocol/go-sdk) first.
- Tools cover operations the CLI already supports: show, create, and edit for
  each artifact type; spreadsheet cells, sheets, rows, columns, spans, and
  charts; document layout and breaks; import, export, and PDF printing; and
  image crop and resize. Call the same services as the CLI rather than
  launching it, and share validation where practical. Return structured
  results with a readable summary.
- Every tool takes explicit file paths. Don't add tools that list, search,
  index, or delete directories. When the client provides MCP roots, check
  every resolved input and output path against them, including import
  sources and export or PDF destinations, and refuse paths outside them.
- Mirror each CLI operation's confirmation rules as explicit tool arguments:
  replacing a separate output requires `force`, and in-place image edits
  require explicit confirmation, as `--yes` does today. Writes go through
  `internal/filerepo` atomic writes, external-edit detection, and history.
  Report a held global write lock and an external-edit conflict as distinct,
  retryable or actionable errors.
- Never launch the TUI or an editor. Logs go to Parchment's log file, never
  to standard output, which carries the protocol. Artifact content returned
  to the model is untrusted data.
- Test through an in-memory transport with temporary directories and `HOME`.
  Document client configuration in the User Guide.
- **Together:** agree on the initial tool list and whether to expose MCP
  resources or prompts.

### Agent skill

Following [Pop](https://github.com/charmbracelet/pop#ai-agents-and-skills),
publish an agent skill that teaches AI agents to use Parchment's CLI and MCP
server: the file-first rules, standard-input conventions, common workflows,
and overwrite safety. Check it against the command tree in a test so it can't
reference commands or flags that don't exist. **Together:** decide where the
skill lives and how users install it.

### File templates

Following [Invoice](https://github.com/maaslalani/invoice), create artifacts
from a template file the user chooses, for example with a `--template` flag
on `create`. A template is an ordinary file that the user names; don't add a
template library or a templates directory under `~/.parchment/`.
**Together:** decide what is copied (body, layout, workbook, images), whether
simple tokens such as `{date}` or `{title}` are substituted at creation, and
how the TUI offers templates.

### Useful, beautiful logs

Parchment configures `log/slog` at startup and opens
`~/.parchment/parchment.log` (`internal/logging/logging.go`, set up in
`internal/cli/root.go`), but no code writes a log record, so the file stays
empty at every level. Make the log worth reading, then make it a pleasure to
read with [charmbracelet/log](https://github.com/charmbracelet/log).

- **Record useful events.** Log through the standard `log/slog` API, as
  `AGENTS.md` requires, from the CLI and TUI layers and from services where an
  operation's outcome is decided. Start each run with a record of the
  Parchment version and command, which `parchment logs` uses to separate runs.
  Cover opening and saving artifacts, autosave and recovery, external-edit
  detection, history, imports and exports, PDF rendering, image processing,
  terminal capability detection, and failures, with durations for slow
  operations. Use structured attributes such as `op`, `kind`, `duration`, and
  `err`, and a consistent level policy: `error` for failed user operations,
  `warn` for degraded behavior such as a fallback or a skipped element, `info`
  for completed operations, `debug` for detail.
- **Keep the file plain.** The file stays the configured `text` or `json`
  format with no escape sequences, so it's readable in any editor and with
  `grep`. Logging never writes to the terminal while the TUI is running, and
  never blocks or slows an edit; keep the existing 5 MiB rotation.
- **Keep it private.** Never log artifact content, clipboard text, or typed
  input. Full artifact paths appear in ordinary `info` records, so a log line
  identifies the file it concerns.
- **Render it beautifully.** Add a `parchment logs` command that reads the
  current and rotated log files and prints them styled per
  [Log output](docs/TUI_Design.md#log-output). Use charmbracelet/log as the
  renderer, replaying parsed records through its handler, and keep `slog` at
  the call sites. Support following new records and filtering by level,
  operation, and time. Output is plain when it isn't a terminal or `NO_COLOR`
  is set.
- Test with a temporary state directory and injected streams: every listed
  operation produces the expected record, no record contains artifact text,
  both formats parse and render, rotation still works, and plain output has no
  escape sequences. Document the command and level policy in the User Guide.
- **Decided:** logs aren't viewable in the TUI. People read them with
  `parchment logs`, a pager, Glow, or a text editor, which is another reason
  the file stays plain. CLI warnings and errors are styled with the CLI help
  work in [Agreed 1.0 TUI work](#agreed-10-tui-work), not here.

### Theme and settings screen

Following Matcha's settings and theme screens, add a TUI screen for existing
configuration: built-in named themes with a live preview of headings, links,
selection, errors, Find matches, and chrome, plus settings such as the undo
limit, logging, and backup destination. Lay it out per
[Controls and forms](docs/TUI_Design.md#controls-and-forms).

- Configuration stays one versioned TOML file at `~/.parchment/parchment.toml`
  or the existing `PARCHMENT_CONFIG` file. Write it atomically, preserve keys
  the screen doesn't manage, and preserve comments if the TOML library
  supports it. Show when an environment override takes precedence.
- **Together:** decide how the screen is opened, such as `parchment settings`
  or a TUI shortcut, and the initial set of built-in themes.

### Richer presentations

[presenterm](https://github.com/mfontanini/presenterm) sets the bar for
terminal slideshows. Add, for capable terminals: larger heading text, such as
through Kitty's text sizing protocol; background-colored regions; column
layouts; code highlighting with step-by-step line emphasis; and embedded
sheets that can be edited and evaluated in place on the slide instead of in a
separate grid. Every feature needs the fallbacks in
[Terminal capabilities](docs/TUI_Design.md#terminal-capabilities). Any new
syntax must keep canonical Markdown and Go `present` conventions readable in
a plain editor and must render sensibly in PDF output. Executing code
snippets is not part of this item. **Together:** agree on layout and emphasis
syntax and on which features come first.

## Large artifacts: Parchment 2.0

**Priority: Parchment 2.0.** The performance investigations and optimizations
in this epic are deferred while the project focuses on its 1.0 release; they
are not short-term goals. The common challenge is that initial implementations
generally load or materialize entire files in memory. That is a sensible 1.0
tradeoff. This epic groups the work to make large artifacts usable without
relying on whole-file in-memory operations. The presentation image-cache
resource-safety gate noted below is the exception that must be resolved for 1.0.

### Long-document reader loading and rendering

> **Status: Partially complete.** Provisional bounded preview, progressive
> ~500-source-line verified batches, bounded viewport
> (`internal/tui/documents_reader.go`), streaming document-root Glamour layout
> (`third_party/glamour`), lazy per-block image decoding, conservative preflight
> checks and explicit resource limits (`internal/tui/documents_images.go`),
> post-load checkpoint indexing with asynchronous distant-window reconstruction
> and a bounded 16 MiB search index (`internal/tui/reader_window.go`), and Linux
> benchmarks plus a PTY harness (`internal/tui/novel_bench_test.go`,
> `internal/tui/testdata/reader-open-pty.go`) are implemented. Initial loading
> still renders and retains the full document until completion (and ineligible
> documents retain it afterward), chart/sheet expansion runs before streaming,
> parsing/expanded buffers/spreadsheet evaluation/temporary image decoding are
> not yet fully bounded or cancellable, width changes repeat the full render
> but successful reflows restore the reader position. Controlled multi-size
> and physical-terminal comparisons remain open.

Investigate reducing the work and memory needed to open long documents. The
reader can show a bounded provisional full-screen preview before indexing,
then progressively render roughly 500-source-line batches with a loading
indicator and a bounded scrolling viewport, also used after loading. Section
jumps can complete as their target is rendered; End and whole-document search
wait for the entire document. Eligible documents, including those with images
and charts, retain a checkpoint index and a rendered window after loading;
distant navigation and rendered-text search run in the background. Loading
still retains the complete render until it finishes; oversized indexes and
other ineligible inputs retain it afterward. Width changes still repeat the
full render, but successful reflows restore the reader's prior position. The
cost and behavior across terminal sizes remain to be measured.
For eligible input, the document-root layout streams completed Markdown blocks,
reducing peak memory during rendering.
Rendered output, source block size, non-streaming fallback size, expanded
embedded Markdown, chart output and retained scaled images have explicit limits.
Images are prepared as their blocks are reached, but chart and sheet references are expanded before
streaming. Image reads and spreadsheet evaluation check cancellation, but
parsing, expanded block buffers, spreadsheet evaluation state and temporary
image decoding are not yet fully bounded or cancellable. A conservative
preflight rejects some oversized non-streamable sources before parsing, including
safe-to-check link rewrites; HTML and embedded references still use the later
limit check.
In an exploratory five-run Linux pseudo-terminal measurement at 80x24, the
3.3 MB *War and Peace* fixture took a median 3.86 seconds to open and reached
156 MiB peak process RSS. A sampled CPU profile pointed mainly to full-document
Markdown rendering. The model benchmark allocated about 620 MB cumulatively
per open, which is not peak live memory. See
[Performance Baselines](docs/Performance_Baselines.md) for the existing
workloads and measurement limitations.

- Evaluate incremental or on-demand loading, parsing, and rendering, and
  bounded caching or prefetching, rather than assuming a particular design.
  Separate the cost of file I/O, indexing, layout, and rendering; consider
  responsiveness during initial display, later navigation, and resize.
- Verify canonical Markdown and existing reader behavior, including the
  outline, duplicate-heading slugs, anchors, internal links, whole-document
  find, embedded media and charts, navigation to distant sections, and reader
  position restoration across reflow. Handle Markdown constructs and
  references that cross rendering boundaries, and retain existing
  external-edit handling.
- Compare against the novel fixture and smaller documents at multiple terminal
  sizes. Measure time to first usable view, CPU, peak RSS and allocations,
  plus scrolling, outline jumps, search, and resizing; verify rendered content
  and navigation against existing behavior. Record repeatable results and
  trade-offs before choosing performance targets or an implementation.

### Expanding the maximum usable file size

> **Status: Partially complete.** Reader rendered-output and expanded-content
> limits were raised from 64 MiB to 256 MiB (`internal/tui/documents_images.go`,
> `internal/printing/embedded.go`) independently of the 16 MiB
> `artifactfile.MaxFileSize` cap, explicit reader limits fail cleanly without
> altering source files, and exploratory 16 MiB repeated-novel PTY measurements
> are recorded in `docs/Performance_Baselines.md`. The 16 MiB file cap remains
> unchanged; testing larger and varied files (including media and structured
> content) across open, edit, save, recovery, and history, reviewing all file,
> reader, media, and editor limits together, and designing source/reopen
> position restoration remain open.

Investigate supporting files larger than the current 16 MiB Markdown artifact
and plain-note file cap. This cap is an application-defined safeguard, not a
Markdown or Go limit; raising the constant alone does not establish that
larger files are usable. The complete encoded artifact counts toward the cap,
including metadata and embedded data. Other independent limits can be reached
sooner, including the native editor's text limits described below.

Exploratory Linux PTY tests used temporary documents made by repeating the
saved *War and Peace* body. With the former 64 MiB rendered-output limit,
16, 32, and 60 MiB documents showed initial content but later failed on
rendered output; a 96 MiB document also hit the separate expanded-content
limit when the artifact cap was temporarily raised. Rendered terminal output
can be much larger than source Markdown because it includes styling and
wrapping. Both reader limits are now 256 MiB, independently of the 16 MiB
file cap.

With the higher reader limits, the 16 MiB document finished rendering and
navigated End/Home. Three reconstructed 80x24 first-screen samples were
0.533, 0.464, and 0.495 seconds; a separate full-render run peaked at about
690 MiB process RSS with `GOMEMLIMIT=1GiB`. These are fixture-specific,
shared-machine observations, not physical-terminal measurements or general
size guarantees. See [Performance Baselines](docs/Performance_Baselines.md)
for the setup and other reader limits.

- Measure time to the first useful full screen separately from full rendering,
  alongside navigation responsiveness and peak RSS. Test larger and varied
  files, including media and structured content, rather than only repeated
  text; identify the particular limit or resource that fails in each case.
- Review the file, rendered-output, expanded-content, line, block, media, and
  editor limits together. Change limits only with evidence, clear errors, and
  safe handling of source files; verify opening, editing where supported,
  saving, recovery, and history at and above each boundary.
- Investigate memory and rendering costs where measurements justify it.
  Retaining a complete render is not itself evidence of a problem; evaluate
  any alternatives against responsiveness and correctness.
- Keep source-position and reopen-position restoration as separate design
  work; do not assume an implementation before that feature is discussed.

### Presentation save cost

> **Status: Partially complete.** The main save path is optimized
> (`internal/presentation/presentation.go`, `internal/filerepo/presentations.go`,
> `internal/filerepo/filerepo.go`, `internal/filerepo/history.go`): source-only
> saves reuse the raw `parchment-presentation` JSON block via a fingerprint,
> redundant workbook/image copies were removed, `updateCanonical` skips the
> redundant history re-encode check, and save/recovery benchmarks are in
> `internal/tui/history_bench_test.go`. Optimizing recovery-draft writes
> (`internal/tui/presentation.go:saveRecovery` and
> `internal/tui/recovery.go:presentationRecoveryData` still JSON-marshal the
> full baseline presentation, including embedded images, and workbook on
> autosave) remains open.

For the 251-slide history presentation, three single-iteration Linux
benchmarks now measure a service save at a 31.1 ms median and 33.6 MB/op with
embedded media, and 12.1 ms and 3.24 MB/op without media. The editor edit/save
median is 35.6 ms and 37.8 MB/op with media. These are lower than the earlier
86 ms and 48 MB exploratory service-save result, but allocations remain
cumulative totals rather than peak memory. Source-only saves now reuse the
unchanged presentation metadata block; redundant workbook/image copies and a
history re-encode check of the newly encoded target were also removed while
retaining exact history snapshot reconstruction checks.

- Determine whether unchanged embedded images, chart data, or other structured
  blocks can be kept from being copied or encoded during recovery-draft writes.
  Current recovery-draft measurements are 4.10 ms and 7.33 MB/op with media,
  and 0.91 ms and 1.02 MB/op without media.
- Continue preserving single-file atomic writes, canonical Markdown,
  external-edit detection, and history behavior.

### Raising text editor size limits

> **Status: Not started.** The shared native editor
> (`internal/tui/editor/editor.go`, `internal/tui/editor/text.go`) still stores
> full `Lines [][]rune` snapshots for undo/redo (`undoStack`), rebuilds
> `Value()` on every insertion in `allowInsertion`, and processes full text for
> save, recovery, find, preview, and history. Although `editor.Model` maintains
> a `contentRevision` counter (used for document editor outline caching in
> `internal/tui/documents_editor.go`), `dirty()` in notes
> (`internal/tui/model.go`), documents (`internal/tui/documents.go`), and
> presentations (`internal/tui/presentation.go`) still compares full text; the
> 1,000,000-byte / 10,000-line limits remain duplicated between
> `internal/notetext/text.go` and `internal/tui/model.go:isUnpreservableText`
> (and are not checked up front by `internal/tui/presentation.go` on
> `SetValue`); and large-note workloads beyond the 42 KB guide note remain to
> be added.

The shared native text editor refuses text over 1,000,000 UTF-8 bytes or
10,000 lines. That prevents opening long plain-text files as notes; for
example, a 3.36 MB, 66,032-line plain-text *War and Peace* cannot be opened.
The limits exist because several editor costs grow with the whole buffer on
every edit, rather than with the size of the change. Investigate removing
those costs, then raise the limits based on measurements while keeping an
explicit cap that protects memory.

- **Undo and redo:** Each edit currently stores a full copy of the buffer as
  runes (about 4 bytes per character), and up to the undo limit of copies is
  retained. For a file of this size that could reach gigabytes. Evaluate
  recording only each change, with grouping of related keystrokes, while
  preserving cursor and selection restoration, line-ending preservation,
  redo clearing, and the undo limit.
- **Per-keystroke size checks:** Inserting text rebuilds the full buffer to
  check its byte size and counts lines across it. Evaluate maintaining
  running byte and line counts so checks are proportional to the edit.
- **Unsaved-change detection:** Dirty checks compare the full buffer with the
  saved text. Evaluate a change counter or saved-revision marker, keeping
  correct results when edits are undone back to the saved state.
- **Buffer representation:** Evaluate whether the line-of-runes buffer should
  change (for example to a piece table or rope) so edits, selections, and
  clipboard operations avoid copying unrelated text, without changing the
  editor's visual-selection behavior or introducing a non-native editor.
- **Whole-text operations:** Recovery drafts, save, find, Markdown preview,
  and persistent history currently process the entire text. Measure them at
  larger sizes and evaluate incremental, bounded, or deferred approaches,
  including preview rendering only what is visible, consistent with the
  long-document reader work.
- **Consistent limits:** The limits are enforced in several places, including
  `internal/notetext/text.go`, the editor's insertion check, and the TUI's
  unpreservable-text check. Define them once and apply them consistently to
  notes and to documents and presentations that use the same editor; keep
  clear refusal messages for text over the new limits without altering the
  source.
- **Validation:** Add near-limit and over-limit note workloads, including the
  plain-text novel, and measure open, editing at the beginning, middle and end,
  undo/redo, find, preview, autosave, and save, with CPU, peak RSS, and
  allocations. Confirm canonical text, line endings, and encoding round-trip
  unchanged, and record results before choosing new limits.

### Spreadsheet edit, recalculation, and save

> **Status: Partially complete.** Scalar-formula spill discovery
> (`internal/spreadsheet/spill.go`) and streaming aggregate evaluation
> (`internal/spreadsheet/formula.go`) reduced the mortgage-budget edit,
> recalculate, and save benchmark median from ~151 ms / 84 MB to 50.3 ms /
> 47.6 MB/op, and separate scrolling and sheet-switching benchmarks exist
> (`internal/tui/large_spreadsheet_bench_test.go`,
> `internal/spreadsheet/workload_bench_test.go`). Separate profiling of
> recalculation, rendering, serialization, history, and atomic persistence,
> dependent-only recalculation (`internal/tui/spreadsheet.go:computeValues`
> still re-evaluates the active sheet with a fresh evaluator), and reducing
> full workbook cloning/re-encoding on save (`internal/spreadsheet/spreadsheet.go`,
> `internal/filerepo/spreadsheets.go`) remain open.

Investigate the cost of a single cell edit in large workbooks. An earlier
exploratory model benchmark on the mortgage-and-budget fixture measured about
151 ms and 84 MB cumulatively for editing an input, recalculating, and saving.
After reducing scalar-formula work during spill discovery and streaming
aggregate calculation, the same saved-fixture workflow measured a 50.3 ms
median and 47.6 MB/op over three single-iteration benchmark runs. Allocations
are cumulative totals, not peak live memory; opening and remaining save-path
costs still warrant separate profiling.

- Profile recalculation, rendering, serialization, history, and atomic
  persistence separately to determine where the remaining time and allocation
  go.
- Evaluate recalculating only affected dependents and reducing unnecessary
  workbook copying or re-encoding, rather than assuming a particular design.
- Preserve formula results, cross-sheet references, span semantics, cycle and
  depth errors, undo/redo and persistent history, and canonical file contents.
- Continue measuring scrolling separately from sheet switching, and verify
  results against independently calculated mortgage and budget values.

### Embedded media memory

> **Status: Partially complete (early progress).** The document reader caps
> retained scaled image data (`maxReaderImageBytes = 64 MiB`,
> `maxReaderImages = 4,096` in `internal/tui/documents_images.go`) and decodes
> images lazily during streaming, `termimg.DecodeImage` bounds pixel dimensions
> (16M pixels) before decoding, `BenchmarkEmbeddedMedia`
> (`internal/tui/media_bench_test.go`) exercises ANSI half-block rendering, and
> `internal/artifactfile/file_test.go` verifies rejection above the 16 MiB cap.
> Fresh-process peak and retained RSS measurements while paging through media
> (isolated from fixture setup), measurements under Kitty/Sixel/iTerm2 and near
> the 16 MiB artifact cap, and broader cache behavior measurements remain open.
> Before 1.0, bound the presentation `imageRenderCache`
> (`internal/tui/presentation.go`) or establish and enforce an explicit safe
> bound.

For the Parchment 2.0 investigation, measure real application memory while
navigating image-heavy documents and presentations before optimizing. Existing
benchmarks reported about 140-153 MiB test-process RSS, which includes fixture
setup and does not isolate the running application.

- **Parchment 2.0:** Measure peak and retained RSS in a fresh process while
  paging through media, using the ANSI half-block fallback and, where
  practical, Kitty, Sixel, and iTerm2 output.
- **Parchment 2.0:** Examine decode, scaling, and protocol-encoding costs,
  cache retention and eviction, and images near the per-artifact encoded-size
  limit.
- **Before 1.0:** Bound the presentation image cache and verify rendered output
  and clean refusal of oversized artifacts.

## Startup with unresponsive terminals

> **Status: Partially complete.** Blocking startup background-color detection
> (`lipgloss.HasDarkBackground`) was replaced by nonblocking `theme.AutoDark()`
> (using `COLORFGBG` with a dark fallback) plus asynchronous
> `tea.RequestBackgroundColor` in `terminalModel.Init()` and live re-theming
> via `Model.updateBackgroundTheme` (`internal/tui/theme/theme.go`,
> `internal/tui/model.go`). Image protocol detection
> (`internal/tui/termimg/termimg.go:DetectProtocol`) is environment-variable-only,
> and keyboard enhancement sequences (`internal/tui/keyboard.go`) do not block
> on queries. In Linux PTY runs with no terminal replies
> (`internal/tui/testdata/reader-open-pty.go`), *War and Peace* first visible
> content dropped from ~15 s (including the earlier ~4 s wait noted below) to
> ~0.22–0.43 s (`docs/Performance_Baselines.md`). Before 1.0, representative
> terminal validation remains to confirm Bubble Tea v2 queries and asynchronous
> theme updates. Comprehensive environment discovery and cross-artifact
> performance measurements are deferred.

When a terminal does not answer capability queries (the background-color OSC
11 query and the DA1 device-attributes query), startup waited about 4 seconds
before showing any artifact in pseudo-terminal measurements. With replies,
every artifact type except the novel opened in about 0.3 seconds.

- **Before 1.0:** Validate startup, theme updates, keyboard enhancement, and
  image rendering in representative terminals on supported platforms,
  including a terminal that does not answer capability queries. Fix any
  release-blocking behavior found.
- **Parchment 2.0:** Inventory unresponsive terminals, multiplexers, remote
  sessions, and CI environments, and measure time to first usable view across
  artifact types. Reconsider query strategy only if that investigation finds
  user-visible problems.
