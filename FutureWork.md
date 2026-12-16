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
