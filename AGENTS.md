# Parchment: Guidelines for AI Agents

This file gives the rules, architectural conventions and constraints for any AI coding agent working on the Parchment codebase (for example Crush, Google Jules, Antigravity or GitHub Copilot). If your prompt sets different rules for scope, commits or task status (for example, an automated task runner), follow the prompt for that run. Everything else in this file still applies.

Parchment is a local-first terminal productivity suite for notes, documents, spreadsheets and presentations, with its own native TUI editors and CLI commands. Each artifact is one ordinary, human-readable file that the user names and places. Parchment works on the files the user opens or names and never takes ownership of a folder.

## Stack and layout

- Go 1.26.8 or newer.
- CLI: Cobra, with typed TOML configuration. TUI: Bubble Tea and Bubbles. Markdown rendering: Glamour. Logging, if implemented: `log/slog`.
- `cmd/parchment`: executable entry point.
- `internal/cli`: Cobra command tree; resolves settings and configuration.
- `internal/<kind>`: services that own domain rules and operations.
- `internal/filerepo`: filesystem I/O, atomic writes and locking.
- `internal/tui`: presentation; `internal/tui/editor` is the native text editor widget; `internal/tui/testdata/` holds the large-artifact fixtures.
- `docs/`: [Technical Guide](docs/Technical_Guide.md), [User Guide](docs/User_Guide.md), [TUI Design Contract](docs/TUI_Design.md), [Planning Guide](docs/Planning_Guide.md), [Performance Baselines](docs/Performance_Baselines.md).
- `backlog/`: Backlog.md tasks and decisions.

## Commands

- Build the binary: `go build ./cmd/parchment` (writes `parchment` to the repository root; never commit it).
- Run all tests: `go test ./...`
- Run tests with the race detector: `go test -race ./...`
- Run one test: `go test ./internal/note -run '^TestNoteOperationsUndoAndRedo$'`
- Run one benchmark: `go test ./internal/tui -run '^$' -bench '<BenchmarkName>'`
- Format Go code: `gofmt -w cmd internal`

## Checks (must pass before you finish)

- `./scripts/check.sh` is the full check: a gofmt check on `cmd` and `internal`, `go vet ./...`, `go build ./...` and `go test -race ./...`. There is no separate linter configuration.
- While iterating, run the narrowest test that covers your change. Run the full check once at the end.
- Changes to loading, rendering, editing, recalculation or saving also need the benchmark comparison described under Large-artifact performance.

## Core principles

### 1. Artifacts are ordinary files in shared folders

Parchment does not and will never manage a directory of artifacts. A Parchment artifact is an ordinary standalone file that lives wherever the user puts it, such as the home directory or `~/Documents`, alongside the user's other, non-Parchment files. Those folders are shared spaces, not Parchment territory. The same artifact can be opened by Parchment or by any text editor.

- Do not create or require a Parchment-owned artifact directory, store, library, vault, collection, workspace, or similar concept under any name. Renaming the concept (for example an "artifacts directory") does not make it acceptable.
- "Separating Parchment files from the user's other files" is not a goal of this repository; the opposite is intended. Do not justify designs with it.
- Do not give artifacts opaque storage paths such as `<id>/content.md` or require Parchment-specific folder layouts, marker files, lock directories, or bookkeeping files beside artifacts. A user names and places their files.
- Do not scan, index, or take ownership of a directory to find artifacts; operate on the files the user explicitly opens or names.
- `~/.parchment/` is for Parchment's own configuration and application state only (`parchment.toml`, the global write lock, autosave recovery drafts, logs, and persistent undo/redo history). It never contains artifacts.
- Do not reintroduce `list`, `search`, or `delete` commands that treat a directory as Parchment's collection. Users find, rename, move, and delete artifact files with ordinary tools.

### 2. Never launch an external editor

- **Parchment will never launch an external editor (such as `vi`, `nano`, or `$EDITOR`) from within the application.**
- Do not implement TUI process suspension (such as `tea.ExecProcess`) or editor subprocess spawning.
- Parchment is designed as an all-in-one terminal productivity suite with its own native TUI editors and CLI commands. All in-app editing occurs strictly within Parchment's native TUI components.
- If an artifact exceeds editor limits or contains unsupported content, report a clean error to the user rather than shelling out to an external editor.

### 3. Local-first modular monolith

- The file being edited is authoritative. Normal operations must work completely offline without background daemons, accounts, or telemetry. Keep data inspectable and usable with ordinary filesystem tools and other editors. Do not claim exclusive ownership of user files or move them into private application storage. Never require `init` or a workspace flag to open a file.
- Services (`internal/<kind>`) own domain rules and operations.
- Repositories (`internal/filerepo`) own filesystem I/O, atomic writes, and locking.
- Presentation (`internal/tui`) owns UI state and renders views via Bubble Tea.
- CLI (`internal/cli`) builds Cobra commands.

### 4. Scope exclusivity

- In-document Markdown link navigation, heading slugs, explicit anchors, and the left-side outline navigation pane apply **strictly and exclusively to Documents**.
- They do **not** apply to Notes (which are flat, unstructured text notes) or Presentations (which use slide sequencing).

### 5. Markdown integrity

- Persisted files retain canonical Markdown; renderers hide reserved `parchment-*` blocks while preserving ordinary code fences and user prose.
- Never alter canonical Markdown during rendering, outline parsing, or link resolution.

## Large-artifact performance

Artifacts can be book-length. Existing code does not yet meet all of these rules; open large-artifact investigations are tracked in the Backlog's Parchment 2.0 milestone. New and changed code must not add to the gap.

- **Scale work with the change, not the artifact.** Per-keystroke, per-edit, and per-frame paths must not copy, rebuild, re-render, or compare the whole buffer, document, deck, or workbook. Avoid calling a full `Value()` rebuild, full-text dirty comparisons, full-buffer undo snapshots, or whole-workbook recalculation from these paths; maintain running counts, revision markers, change-based undo, or dependent-only recalculation instead.
- **Show the first screen before doing whole-artifact work.** Opening, navigation, and resize should not require parsing, laying out, or rendering content the user cannot see. Prefer on-demand or incremental work and bounded caches. `View` runs often; keep it proportional to the visible area.
- **Do not rework unchanged content on save.** Saving, recording history, and writing recovery drafts should not decode, re-encode, or deep-copy unchanged embedded images, chart data, or other structured blocks.
- **Bound memory explicitly.** Caches, undo/redo, decoded media, and history must have limits. Size limits must be defined once and enforced consistently, refusing oversized input cleanly without altering the source.
- **Never block startup on the terminal.** Do not hold the first usable view on capability queries or other replies that a terminal may never send.
- **Measure with the saved workloads.** For changes to loading, rendering, editing, recalculation, or saving, run the relevant benchmarks against the fixtures in `internal/tui/testdata/` (`war-and-peace.md`, `us-history.md`, `mortgage-budget.md`) and the guide-based note, and compare with [Performance Baselines](docs/Performance_Baselines.md). Commit fixtures rather than regenerating them, and update recorded baselines when they change materially.
- **Every scrollable pane must stay usable at scale.** Panes such as outlines and lists must scroll by keyboard and mouse wheel and keep the selection visible, so long artifacts remain navigable.

## Architecture

- `cmd/parchment` is the executable entry point; `internal/cli` builds the Cobra command tree and resolves settings. Services in `internal/<kind>` own domain rules, `internal/filerepo` owns filesystem persistence, `internal/tui` owns presentation, and the CLI and TUI orchestrate these layers rather than duplicating domain behavior.
- Keep note behavior in the service layer and persistence in the filesystem repository; the CLI and TUI should orchestrate these rather than duplicate note rules.
- Keep architectural dependencies pointed outward: domain/application code must not depend on Cobra, Bubble Tea, terminal rendering, or provider-specific integrations. Resolve configuration at the CLI/application boundary; do not load environment or config files from domain packages.
- Use Cobra for the file-path CLI and typed TOML configuration; do not add Viper. Use the standard-library `log/slog` API if logging is implemented. Keep the CLI thin and make operations reusable by both CLI and TUI. Do not introduce ID-based commands for opening or editing files; IDs are internal metadata, not user-facing file addresses.
- Add packages only for demonstrated responsibilities; do not create empty placeholders, use Go's `plugin` package, or introduce a TUI framework besides Bubble Tea.
- Keep import/export formats separate from domain models.
- Do not add a third-party module unless the task needs it; record why in the task notes.
- For the artifact envelope and structured blocks, Markdown parsing/rendering, filesystem write and external-edit behavior, application-state layout, and persistent history details, follow the [Technical Guide](docs/Technical_Guide.md). For current commands and user workflows, see the [User Guide](docs/User_Guide.md).

## Go style

- Follow Effective Go and the patterns already used in the package you are changing.
- Wrap errors with context (`fmt.Errorf("save %s: %w", path, err)`). Do not panic outside `main`.

## Artifacts, persistence and configuration

- Keep the artifact path as the user-facing identity. Runtime IDs and titles are derived from the path, not stored in the artifact or used as file addresses. Plain Markdown without a Parchment envelope opens as a note and remains plain when saved.
- Do not require a stored artifact ID or title to open, edit, or save a file. Runtime IDs are derived from paths; they must not dictate file names or folder layout, and operations address artifacts by path, not ID.
- Persist each artifact as one human-readable file; do not add per-artifact sidecars. The artifact format and filesystem persistence invariants are specified in the [Technical Guide](docs/Technical_Guide.md).
- Follow the Technical Guide's separation between parsing structured blocks and hiding reserved blocks during rendering. Preserve canonical Markdown; do not interpret a body block as structured data or mutate source as a rendering side effect.
- Artifact timestamps are UTC. Configuration is a single versioned TOML file (`version = 1`) at `~/.parchment/parchment.toml`, or the existing file named by `PARCHMENT_CONFIG`; environment overrides are applied afterward. Do not reintroduce workspaces, collections, or per-directory config files.
- Closing a note, document, spreadsheet, or presentation editor normally (confirmed when dirty) deletes the file's recovery draft; only an abnormal exit leaves one, which is offered when the same path is reopened.
- Keep undo operations meaningful and bounded; record only successful operations and clear redo after a new operation. See the Technical Guide for saved-file history persistence and retention behavior.
- During the beta, artifact formats may change without backward-compatibility guarantees. Communicate breaking changes and advise users to back up files.

## TUI

- Follow Bubble Tea's model/update/view/command structure. Keep views free of I/O and domain mutation; represent blocking operations as commands returning typed result messages. Keep key bindings contextual and ensure text editing and confirmation states receive input before background screens. Dispatch a pending multi-key shortcut before standalone bindings for its continuation key, so the continuation is not intercepted as an unrelated action. Do not introduce a universal child-component interface until multiple real components need it.
- Follow the visual and interaction contract in [TUI Design Contract](docs/TUI_Design.md) for semantic styling, layout, focus, small-terminal behavior, state preservation, and visual evidence. Outside the native text editors, evaluate existing Bubbles components (such as `list`, `help`, `key`, `spinner`, `progress`, and `viewport`) before keeping or adding bespoke controls. Do not introduce vi-style modes or new unlabeled multi-key command sequences.
- In an unattended run, if the contract's visual evidence needs a person to capture or judge it, record what should be checked in the task notes instead of skipping it silently.
- Text editors in notes, documents, and presentations use a dedicated native editor widget (`internal/tui/editor`) with micro-style visual selections (`Lines [][]rune`, `Point {Line, Col}`, `Selection {Anchor, Active}`), rather than `bubbles/textarea`.
- Document viewing and previews render Markdown via Glamour. Differentiate image presentation: in editor mode, embedded images appear as links or placeholders; in document preview and reader modes, images render as full graphical output (via Kitty, Sixel, or iTerm2 protocols with ANSI half-block fallback).
- A document or presentation may select one font for the entire artifact, not per section. Font selection applies to printer-oriented or rendered output only. Do not apply artifact font settings to terminal output: TUI and terminal previews use the font configured by the user's terminal emulator.
- Documents, spreadsheets, and presentations may open in their reader views; notes open directly in their editor. Currently, an existing document opens in its reader (outline pane beside the rendered pages); a newly created document or a restored recovery draft opens in the editor, and leaving the document editor returns to the reader. The planned Document view consolidation (TASK-6, "Consolidate Document views into Edit and Preview tabs"; read it with `backlog task view TASK-6 --plain`) replaces the reader and print preview with Edit and Preview tabs as specified in the [TUI Design Contract](docs/TUI_Design.md#edit-and-preview-tabs); follow that specification for that work. Otherwise, do not remove reader views when changing editors.
- Documents support opt-in tracked Markdown edits: `F3` toggles tracking and `F4` reviews saved pending changes.

## Testing

- Tests use Go's `testing` package and temporary directories for filesystem behavior. CLI tests construct a command with injected output streams; TUI tests exercise the Bubble Tea model with messages rather than starting an interactive terminal, using real services over `filerepo` in temporary directories; CLI tests point `HOME` at a temporary directory and use `t.Chdir`. Keep tests independent of a real home directory, network, timezone, terminal, and machine-specific configuration.
- Put tests in `*_test.go` beside the code, and prefer table-driven tests where cases share a shape.
- New behavior comes with tests. A bug fix includes a test that fails without the fix.

## Workflow

### Branches and commits

- Changes to `main` must only be integrated by merging a Pull Request on GitHub. Never commit directly to `main` or update it outside a GitHub Pull Request merge. Work on a feature branch.
- Keep each commit to one task. Message format: `TASK-N: <summary>` for task work, or a short imperative summary otherwise.

### Task tracking (Backlog.md)

Track planned work and accepted project decisions in Backlog records under `backlog/`; use the `backlog` CLI rather than editing task or decision files directly. Durable design and architecture constraints remain in this file and the linked guides. See the [Planning Guide](docs/Planning_Guide.md) for where work is recorded.

When working a task:

1. Start from `backlog agent-instructions`, then its `task-execution` guide.
2. Find ready work with `backlog task list --ready` or `backlog task flow --json`.
3. Read the task with `backlog task view TASK-N --plain`.
4. Claim it with `backlog task edit TASK-N -s "In Progress"`, unless your prompt says a runner manages status.
5. Record the plan, progress and acceptance-criteria checks on the task via the CLI before and as you work: `--plan`, `--append-notes`, `--check-ac`.

- Check off each acceptance criterion when it is met. Backlog will not let a task be marked finished while any criterion is still open.
- Put task text that contains backticks in single quotes. Inside double quotes the shell runs backticks as commands.

### Progress notes and resuming

- Task work: the Backlog task is the record. If the task already has a plan or notes, you are resuming; continue from there.
- Work without a task: keep notes in `.scratch/<short-name>.md` (ignored by Git) with a summary of the work and your todo list. Check it first when resuming, and update it after each completed step.
- Do not keep a `scratchpad.md` in the repository root, and never record progress in this file.
