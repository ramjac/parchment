# Parchment User Guide

Parchment is a local-first terminal application for working with notes,
documents, spreadsheets, presentations, and images. Work with files at the
paths you choose; no account, workspace setup, or artifact library is needed.
This guide covers the workflows shown in the [example artifacts](../examples/).

## Install and open files

The [Linux amd64 beta release](https://github.com/ramjac/parchment/releases/tag/v0.5.0-beta.1)
includes a prebuilt executable. Download and verify it:

```sh
curl -fLO https://github.com/ramjac/parchment/releases/download/v0.5.0-beta.1/parchment_v0.5.0-beta.1_linux_amd64.tar.gz
curl -fLO https://github.com/ramjac/parchment/releases/download/v0.5.0-beta.1/checksums.txt
sha256sum -c checksums.txt
tar -xzf parchment_v0.5.0-beta.1_linux_amd64.tar.gz
mkdir -p "$HOME/.local/bin"
install -m 755 parchment "$HOME/.local/bin/parchment"
```

Ensure `~/.local/bin` is on `PATH`. Beta artifact formats may change without
backward-compatibility guarantees; back up your files before using the beta or
upgrading.

Alternatively, building from source requires Go 1.26.8 or newer. From a clone
of this repository:

```sh
go install ./cmd/parchment
```

Make sure `$(go env GOPATH)/bin` is on `PATH` when installing from source.
Check either installation with:

```sh
parchment --help
```

Open an existing file directly, or use `tui` to choose a kind when creating a
new file:

```sh
parchment ~/Documents/ideas.md
parchment tui ~/Documents/brief.md --kind document
```

If a file does not exist and no kind was specified, Parchment asks which kind
to create. Existing plain Markdown opens as a note and remains plain Markdown
when saved. Existing Parchment files open in the matching editor or Preview;
PNG and JPEG images open in the image viewer/editor. Every operation addresses
the file by path. Parchment does not list, search, or delete files; use your
usual file manager or command-line tools for those tasks.

Parchment's supported upper file size limit is 32 MiB. Larger files are not
guaranteed to work. Markdown artifacts and plain notes larger than 32 MiB
cannot be opened or saved; an artifact's size includes its metadata and
embedded data. Files between 16 MiB and 32 MiB open in Preview or read-only
modes where the editor's separate 1,000,000-byte / 10,000-line limits apply.
Previously accepted larger files remain unchanged, but cannot be reopened
until reduced in size. Back up files before upgrading.

Use the corresponding `create` command to create an artifact without opening
the editor:

```sh
parchment note create ~/Documents/ideas.md --body "A thought to keep."
parchment document create ~/Documents/brief.md
parchment spreadsheet create ~/Documents/plan.md
parchment presentation create ~/Documents/tour.md
```

Create commands refuse to overwrite existing files. Run
`parchment <command> --help` for command-specific options.

`note`, `document`, and `presentation` create accept `--template <file>` to
start from an ordinary template file you name and place anywhere:

```sh
parchment note create ~/Documents/weekly.md --template ~/Documents/weekly-template.md
```

The template's content is copied verbatim, with no token substitution; the
template file is never modified. A saved artifact of the same kind also
contributes its document layout or presentation font, unless explicit flags
override them. `--template` cannot be combined with `--body` or
`--body-file`, and the template must differ from the destination. Parchment
has no template library or templates directory.

### Piped input and output

`note`, `document`, and `presentation` create/edit accept `--body-file -`,
and `spreadsheet create` accepts `--csv-file -`, to read content from
standard input:

```sh
printf '# Ideas\n\nFirst thought.\n' | parchment note create ~/Documents/ideas.md --body-file -
cat budget.csv | parchment spreadsheet create ~/Documents/budget.md --csv-file -
```

Stdin is read only when `-` is given explicitly; the destination path is
always the explicit positional argument, and create commands still refuse
to overwrite existing files. `--body` and `--body-file` are mutually
exclusive. Input from stdin or a file is capped at the 32 MiB artifact
limit, and oversized input fails before any file is written.

Text output goes to stdout by default: `show`, `preview`, text `print`,
CSV export, and SVG chart export. Binary output requires an explicit
output path with `-o`/`--output`: PDF `print` and chart export, image
extraction, and DOCX/ODF document export. Spreadsheet `show` already
emits the workbook as JSON; there is no `--json` flag or JSON input
format for spreadsheets, and piped content does not open a TUI draft.

To turn an existing plain Markdown file into a typed artifact in place, use
`convert`:

```sh
parchment convert ~/Documents/brief.md --kind document
parchment convert ~/Documents/ideas.md --kind note --yes
```

`--kind` accepts `document` (the default), `note`, or `presentation`. The file
body is preserved unchanged; `created_at` is taken from the file's last
modification time and `modified_at` is set to the conversion time. The command
prompts before converting unless `--yes` is given, and noninteractive runs
require `--yes`. Files that already carry a Parchment metadata envelope are
refused.

The note, document, and presentation source editors color Markdown using the
viewer palette while keeping its syntax visible and unchanged.
Paste copied text using your terminal's paste shortcut (often `Ctrl+Shift+V`
or `Cmd+V`); the shortcut is handled by the terminal and may differ.

## Notes

Notes are flat Markdown for quick capture. They do not have a document outline,
page layout, or document-only link navigation. The [note example](../examples/note.md)
demonstrates preview, search, and saved-file history.

```sh
parchment note show ~/Documents/ideas.md
parchment note edit ~/Documents/ideas.md --body "Updated Markdown."
parchment note print ~/Documents/ideas.md
parchment note print ~/Documents/ideas.md --format pdf -o ideas.pdf
```

In the note editor, `Ctrl+S` saves, `F5` toggles between the Edit and Preview
tabs (or click the tab in the header), `Ctrl+F` finds text, and `Ctrl+Z` /
`Ctrl+R` undo and redo. Preview is a view of the source; it does not replace
the Markdown saved in the file. Switching tabs keeps unsaved edits and the
editor cursor; `Esc` in Preview returns to Edit, and `q` or `Ctrl+C` asks
before discarding unsaved changes. `Ctrl+P` exports the current text,
including unsaved edits, to PDF.

### External plain-text notes

The Notes TUI opens existing plain `.md`, `.txt`, and otherwise named text
files without adding a Parchment envelope. It automatically recognizes UTF-8
with or without a byte order mark (BOM), and UTF-16LE/BE with a BOM. If UTF-8
decoding fails, it tries Windows-1252, ISO-8859-1, and Shift-JIS, accepting a
legacy encoding only when exactly one lossless, editor-safe interpretation
exists. UTF-8 takes precedence when bytes are valid UTF-8.

Ambiguous legacy files and UTF-16 files without a BOM need an explicit choice:

```sh
parchment todo.txt --encoding windows-1252
parchment tui older-notes.txt --encoding utf-16le
```

The optional `--encoding` values are `auto` (the default), `utf-8`, `utf-16le`,
`utf-16be`, `windows-1252`, `iso-8859-1`, and `shift-jis`. An override cannot
contradict a BOM. It applies only to opening existing plain notes, not file
creation, typed Parchment artifacts, or noninteractive note commands.

Saving preserves the original encoding, BOM, and each existing LF, Windows
CRLF, or older Mac CR line break, including mixed endings and a missing final
newline. Enter and pasted breaks use the nearest existing ending; ties prefer
the preceding ending, and a file without any breaks uses LF. Preview and PDF
export use decoded text without changing the source file.

Malformed input, unsafe controls, and edits that cannot be represented in the
original encoding produce errors instead of replacement characters. Some
noncanonical legacy byte sequences are also rejected when they cannot
round-trip exactly. A failed save keeps the edits available for correction
and autosave recovery. Recovery retains the chosen encoding and original
bytes; it does not overwrite a file changed outside Parchment.

## Documents

Documents add an Edit and Preview tab pair, heading outline, clickable
internal links, print layout, embedded images, and optional change tracking
to Markdown. These features are
Document-only: notes remain flat and presentations use slides instead. The
[document example](../examples/document.md) demonstrates Markdown, anchors,
layout, printing, and embedded media.

### Navigate and edit

Documents open in the **Edit** tab with the heading outline beside the source
on wide terminals. Switch to **Preview** with `F5` (or click the tab); Preview
is the continuously scrolling rendered document, with its outline and
in-document links. Use `↑` / `↓` to scroll, `{` / `}` to move between sections,
and click an outline entry to jump. Double-click ordinary text in Preview to
open Edit at the corresponding source position. Switching tabs preserves the
cursor, selection, viewport, and outline, and Preview shows unsaved edits.
Press `v` to list tracked changes and `u` or `Ctrl+R` to undo or redo saved-file
history; `Esc` returns to Edit, and `q` or `Esc` in Edit closes (confirming
first when edits are unsaved). A document the editor cannot preserve (over
the editor's size or text limits) opens in Preview instead, with a notice and
the Edit tab marked unavailable.
Press `p` in Preview to toggle **Pages**, the paginated print layout. Pages are
laid out only when requested; while layout is pending, Preview stays
scrollable and `Esc` cancels the layout. Pages is unavailable, with a reason,
for documents over the editor's limits.
For long documents, a full-screen preview can appear while the rest loads.
The early preview is marked "preview may change": later references may change
its formatting, and images and charts appear as placeholders. Navigation from
that preview waits for verified rendering. Preview then adds rendered content
in batches and moves a loading indicator to the end; you can scroll the
verified portion and use the outline as soon as it appears. Outline and
section jumps work as soon as their target has rendered; later targets wait
until their batch arrives. Link styling can remain pending until rendering
finishes. Other queued navigation and clicking text to open the editor wait
until rendering is complete.
After loading, some long documents load distant sections on demand and show
"Loading section…" while doing so. Whole-document search may also take time;
Preview shows "Searching…" until its results are ready.
Searches in large documents are limited to 1,048,576 matches; if that limit
is exceeded, refine the search.
Preview reports an error if rendered output exceeds 256 MiB, 2,097,152
lines, or 4 MiB for one line. These limits apply to rendered output, including
terminal styling; they do not change the saved document.
Preview also limits retained scaled images to 64 MiB and 4,096 distinct
image/width combinations. If a limit is exceeded, the saved file is unchanged.
For long documents, one Markdown block may contain at most 4 MiB of source.
Markdown that cannot use progressive rendering is limited to 1 MiB of source.
Preview limits embedded sheets and charts to 4,096 references total and
limits rendered chart text or generated chart images to 64 MiB. Expanded
embedded content is limited to 256 MiB of Markdown.

In the editor, `Ctrl+S` saves and `F5` switches to the Preview tab. `Ctrl+O`
toggles the outline; the toolbar provides text formatting, page setup, and
save and tracking actions. `F2` and arrow keys navigate toolbar controls, and
`F6` focuses the outline. `F3` toggles tracking for future edits; save or
discard unsaved edits before toggling. `Ctrl+S` saves the current Markdown,
including insertions and excluding deletions. `F4` lists saved pending changes:
press `Enter` to review, then `a` to accept or `r` to reject. In the list,
`A` accepts all and `R` rejects all. Save or discard unsaved edits before
reviewing. A stale save or review fails rather than overwriting external edits.

Tracked changes record Markdown text, including image references, not page
layout or image bytes. Overlapping edits coalesce; nearby changes and very
large replacements may be reviewed together. Image-reference moves are
reviewed together when their removal and insertion are paired. Embedded bytes
remain in the file while pending changes might need them. Turning tracking off
does not resolve pending changes; untracked edits that intersect them are
rejected until they are reviewed. At most 4096 changes and 32 MiB of tracked
text are stored per document.

### Layout, images, and interchange

Page, column, and section break comments control pagination. Layout settings include
page size, orientation, margins, headers, footers, page numbering, and
one document-wide print font (`courier`, `helvetica`, or `times`). Font choice
affects printer-oriented output, not the terminal display. Embedded images are
stored in the document file and referenced by ordinary Markdown links.

Documents start in one column. Use `<!-- parchment:page-break -->` for a page
break and `<!-- parchment:section-break columns=2 continuous -->` to start a
two-column section. Another section break without a column count, or with
`columns=1`, returns to one column. Multicolumn sections must be continuous.
In the editor,
choose **Break** on the Page toolbar (or press `Alt+S`), then enter `p` for a
page break, `cb` for a column break, `1` for a new single-column section on
the next page, or `1c` through `4c` for a continuous section.
`Alt+P` inserts a page break directly. The column break option or
`parchment document column-break report.md` inserts
`<!-- parchment:column-break -->`, starting subsequent content at the top of
the next column. Column breaks require multiple columns and are limited to one
fewer than the section's column count, even if the section spans pages.
These limits also apply when saving manually edited break comments. Header and footer
text accepts `left|center|right` fields and the `{title}`, `{page}`, and
`{pages}` tokens.

```sh
parchment document print report.md
parchment document print report.md --format pdf -o report.pdf
parchment document layout report.md --page-size letter --orientation portrait
parchment document section-break report.md --columns 2 --continuous
parchment document export report.md -o report.docx
parchment document import draft.docx report.md
```

Import and export support ODT and DOCX. The format is inferred from the file
extension; `--format odt|docx` can specify it explicitly. Import refuses to
overwrite an existing Markdown file and opens the result for editing in an
interactive terminal unless `--no-edit` is passed. Export requires `-o` and
refuses to overwrite an existing destination unless `--force` is passed.

Conversion is intentionally lossy, not a full-fidelity office document
round-trip. The supported subset includes common Markdown text and formatting,
lists, blockquotes, code blocks, tables, links, page/column/section breaks, basic page
layout, headers/footers, and embedded PNG, JPEG, or GIF images. Unsupported or
approximated features generate warnings; geometry is rounded or mapped to
supported page sizes, and per-section fonts collapse to one document font.
External images and unsupported image formats are skipped with a warning.
Export uses the current document body and warns when pending review metadata is
omitted. The same applies to Markdown output, printing and PDF.

PDF output renders Markdown styling, links, layout, and embedded images.
`Ctrl+P` in either tab exports a PDF from the current draft; the destination defaults to
the last successful PDF destination, and overwriting an existing file
requires confirmation. In non-interactive CLI use, pass `--force` to replace
an existing PDF.

Use `parchment document tracking report.md on|off` to change the persistent
setting. CLI body-changing commands accept `--track` or `--track=false`;
when tracking is enabled, the choice is required explicitly. For example:

```sh
parchment document edit report.md --body "Revised text" --track
parchment document changes report.md
parchment document review report.md CHANGE_ID
parchment document reject report.md CHANGE_ID
parchment document accept report.md --all
```

`parchment document images` lists embedded assets; `image-extract` and
`image-remove` extract or remove them.

### Embedded spreadsheets and charts

Documents can embed spreadsheet sheets and charts without creating another
file. In the native editor, place the cursor on a spreadsheet reference and
press `Ctrl+Shift+E` to open it; use the same shortcut elsewhere to create a
sheet. Save the sheet editor to return to the document, then save the document.
When document tracking is enabled, each spreadsheet editing session is one
tracked change and must be reviewed before another embedded spreadsheet edit.

Charts stay anchored in a sheet, but can be displayed separately from it. In
the embedded spreadsheet editor, select the chart's anchor cell and press
`Ctrl+Shift+R` to insert a chart reference into the host document. A chart can
use data from any sheet in that document's shared workbook.

### Presentations

The existing presentation editing, viewing, and printing workflows also
support embedded sheets and charts. Press `Ctrl+Shift+E` on a sheet reference
to edit it or elsewhere to create a sheet. To keep source data in speaker
notes while showing its chart on the slide, create or open the sheet from a
`: ` notes line, then put a chart reference in the slide content. A sheet in
notes is not displayed on the slide unless separately referenced there.
Presentation sheets and charts share one workbook, so charts can use data
from a sheet in the notes.

## Spreadsheets

A spreadsheet is a workbook with named sheets, literal cells, and explicit
formula cells. Text that looks like a formula is not evaluated unless saved as
a formula. The [budget example](../examples/budget.md) demonstrates multiple
sheets, ranges, aggregate functions, and cross-sheet formulas.

```sh
parchment spreadsheet create budget.md --csv-file budget.csv
parchment spreadsheet add-sheet budget.md "Work Plan"
parchment spreadsheet cell budget.md B2 12
parchment spreadsheet cell budget.md C2 '=B2*2' --formula
parchment spreadsheet show budget.md
parchment spreadsheet export budget.md --csv --sheet "Work Plan"
parchment spreadsheet print budget.md --format pdf -o budget.pdf
```

Formulas support numeric constants, same-sheet and cross-sheet A1 references,
rectangular ranges, parentheses, unary signs, `+`, `-`, `*`, `/`, nested
function calls, comparisons (`=`, `<>`, `<`, `<=`, `>`, `>=`), and
`SUM`, `AVERAGE`, `COUNT`, `MIN`, `MAX`, `COUNTA`, `ROUND`, `IF`, and
`IFERROR`, `SUMIFS`, `COUNTIFS`, `TEXTJOIN`, `INDEX`, `MATCH`, `XMATCH`,
`XLOOKUP`, `DATE`, `YEAR`, `MONTH`, `DAY`, `TODAY`, `NOW`, `FILTER`, `SORT`,
`UNIQUE`, and `SEQUENCE`. `IF` and
`IFERROR` evaluate only the branch they need. `COUNTA`
counts nonempty cells, including formulas that return an empty string.
`ROUND(number, digits)` rounds half away from zero. Dates use serial days
from 1899-12-30, without a fictitious 1900 leap day. `DATE(year, month, day)`
normalizes overflowing months and days; years must be 1 through 9999.
`TODAY()` and `NOW()` use UTC, with one time snapshot per recalculation.
Empty
referenced cells evaluate to zero; formula errors can be stored and displayed.
`SUMIFS(sum_range, range, criterion, ...)` and
`COUNTIFS(range, criterion, ...)` require equally sized ranges. Criteria are
case-insensitive and support comparison prefixes and `*`/`?` wildcards (`~`
escapes a wildcard). `TEXTJOIN(delimiter, ignore_empty, value, ...)` joins
values and ranges in row-major order.
`INDEX(range, row, column)` uses one-based coordinates (`column` defaults to
1). `MATCH(value, range, mode)` supports exact (`0`), exact-or-smaller (`1`,
the default), and exact-or-larger (`-1`) matching. `XMATCH` and `XLOOKUP`
default to exact matching; their match modes `-1`, `1`, and `2` mean
exact-or-smaller, exact-or-larger, and wildcard. Their search mode is `1`
(forward) or `-1` (reverse); binary search is not supported. Lookup ranges
must be one-dimensional, and `XLOOKUP`'s return range must have the same
shape. Optional arguments must be supplied in order.
`SEQUENCE(rows, columns, start, step)` defaults its last three arguments to 1.
`FILTER(array, include, if_empty)` filters rows or columns using a matching
one-dimensional condition. `SORT(array, index, order, by_column)` defaults
to the first column, ascending rows. `UNIQUE(array, by_column, exactly_once)`
defaults to distinct rows. Array results spill into empty neighboring cells;
only the formula anchor is stored. A blocked or out-of-bounds result shows
`#SPILL!`, and spill cells cannot be edited directly.
Rows, columns, and sheets can be inserted or deleted; affected references
shift or become `#REF!` as appropriate. References support absolute and mixed
axes (`$A$1`, `$A1`, `A$1`) when formulas are copied.

In the grid editor, arrow keys select cells and `Enter` edits a cell. Changes
are buffered until `Ctrl+S`. `Shift+Enter` stages the current cell and starts
editing the cell below; if the terminal or multiplexer does not report that
key, use `Alt+Enter`. Insert a row or column with `i` then `r` or `c`; delete
a row, column, or sheet with `d` then `r`, `c`, or `s`. `u` / `Ctrl+Z` and
`Ctrl+R` undo and redo buffered edits before committed changes.
Press `v` to start selecting a range, move to its opposite corner, and press
`y` to copy. Press `y` without a selection to copy one cell. Move to the
destination and press `p` to paste the internal copy with relative references
adjusted. Copy also writes tab-separated text to the system clipboard when
available. Press `P` to paste system clipboard text as literal cells, including
text beginning with `=`; it never becomes a formula. `Esc` cancels a selection.
The terminal's paste shortcut also pastes tab-separated text into the grid as
literal cells, or inserts text into the cell currently being edited.

To make one cell span a rectangular area, select the range with `v` and press
`m`, or press `Enter` to span it and edit the top-left cell immediately.
Cancelling that edit leaves the span in place. The top-left cell keeps its
value or formula; the other cells must be empty and cannot overlap another
span or an array spill. Select a spanned cell
and press `M` to split it. Clicking anywhere in the span selects its top-left
cell, and arrow keys move past the span. Covered coordinates cannot be edited;
formulas referencing them evaluate them as empty. Inserting or deleting rows
or columns adjusts spans, preserving the anchor when part of a span remains.
Spans participate in undo, recovery, printing and PDF. CSV and system clipboard
text retain the anchor value and empty covered cells, but not span formatting.

The CLI can also create or split spans:

```sh
parchment spreadsheet span budget.md A1:B3
parchment spreadsheet unspan budget.md A1
```

Select an empty cell and press `g` to create a chart there. For a larger
chart, select an empty rectangle with `v` and press `g` to span it and open
the chart editor. You can also press `m` to span the rectangle first, then
press `g` on the span. Cancelling the chart editor leaves the span in place.
Press `g` or `Enter` on an existing chart to edit it;
`Delete` removes it after confirmation without splitting its span. A cell
containing data, a formula, or a spill cannot be replaced by a chart.
The form shows its type, source sheet and range, header row,
label column, and title alongside a live preview and the read-only spreadsheet.
Use `Tab` / `Shift+Tab` to move between fields, and arrows or Space to change
the type and yes/no choices. `Ctrl+S` stages the chart and `Esc` cancels.
On small terminals, the grid may be hidden and the form scrolls to the focused
field; use `PgUp` / `PgDn` to scroll a long preview or error. A chart can be
staged even if its data cannot currently be previewed. Chart changes are
buffered and saved with the workbook. In the grid, a chart that is too small
to draw displays an indicator. To enlarge an existing span, split it with `M`
and then span a larger rectangle from the same anchor.

Charts are live definitions bound to a rectangular range. Bar charts use one
numeric series; line charts support multiple numeric series. Optional headers
supply series names and an optional first column supplies category labels.
Missing or nonnumeric values are errors. Deleting a source preserves an invalid
chart for editing or deletion. A reference to a chart cell evaluates as empty.
Internal copy preserves charts and their source references; CSV and system
clipboard text do not carry charts. Text printing uses a chart placeholder;
workbook PDFs draw charts in their cells. Standalone exports are generated on
demand, refuse overwrite unless forced, and cannot overwrite the workbook.

```sh
parchment spreadsheet chart create budget.md C1 bar A1:B5 --header --labels --title "Budget"
parchment spreadsheet chart edit budget.md C1 --title "Updated budget"
parchment spreadsheet chart export budget.md C1 --format svg -o budget-chart.svg
parchment spreadsheet chart export budget.md C1 --format pdf -o budget-chart.pdf
```

CSV import initializes literal text cells; CSV export writes one selected
sheet (the first sheet by default). The Markdown file is the canonical
workbook format, not a CSV file directly openable by spreadsheet applications.
Printing outputs all sheets as text or PDF, paging horizontally when needed;
PDF output includes cell gridlines. `Ctrl+P` in the editor exports the current
workbook, including unsaved edits.

## Presentations

Presentations use Markdown source with slides, speaker notes, and optional
embedded images. The [presentation example](../examples/presentation.md) is a
slideshow walkthrough of Parchment. It demonstrates file-first storage,
artifact types, editing and recovery, images, exports, and configuration.

The source follows Go `present` conventions: `#` introduces the deck title,
`##` begins a slide, `###` adds a subsection, `//` starts an ignored comment,
and `: ` begins a speaker note. Notes and comments remain in the source but
are omitted from the plain-text slide preview.

```sh
parchment presentation show talk.md
parchment presentation preview talk.md
parchment presentation print talk.md
parchment presentation print talk.md --format pdf -o talk.pdf
```

Printing defaults to a title page followed by one landscape page per slide,
with notes below the corresponding slide. `--slides-per-page 2` uses portrait
pages with two boxed slides; slides that cannot fit return an error rather than
being clipped. In the viewer or source editor, `Ctrl+P` exports to PDF;
`Tab` at the output-path prompt switches layouts. Presentations support
embedded-image management and Go `present` `.image` and `.code` directives.
The `presentation image`, `images`, `image-extract`, and `image-remove`
commands manage embedded assets.
The presentation-wide print font can be `courier`, `helvetica`, or `times`;
it does not affect terminal output.
Embedded spreadsheet sheets appear as bounded tables in text output. PDF
views render embedded charts graphically; DOCX and ODT document export uses
visible static approximations and emits a warning for each embedded object.
In the viewer, the slide view is the Preview tab and the Markdown source
editor is the Edit tab. `F5` or a click on the header tab switches between
them, keeping unsaved edits, the editor cursor, and the active slide;
recovered drafts open in Edit. `Esc` in Edit returns to Preview, and `q`,
`Esc`, or `Ctrl+C` in Preview asks before discarding unsaved changes.
Slide navigation animates between text-only slides; slides with embedded images
and terminals smaller than 40×10 switch immediately.

Richer presentation features use existing conventions only. Slide headings
stay larger in PDF (16 pt for the slide title, 12 pt body text) and are bold
with a rule under the title in the terminal, where font size cannot change.
In a `.code` inclusion, a trailing `// HL` marks a line for emphasis: the
marker is removed and the line is prefixed with `> ` in the terminal, text
print, and PDF, so emphasis survives limited terminals without any
terminal-only styling. Code snippets are read as text and never executed.
Embedded sheets (`parchment-sheet:`) are editable in the native spreadsheet
editor and their formulas are evaluated for previews, charts, and PDF.
Columns and background regions have no syntax yet; plain Markdown remains
the fallback and any such syntax must be agreed before it is introduced.

## Images

Standalone PNG and JPEG files open in a native viewer/editor. Parchment can
also crop or resize them from the CLI:

```sh
parchment image crop photo.jpg --x 100 --y 50 --width 640 --height 480 -o cropped.jpg
parchment image resize photo.jpg --width 800 -o smaller.png
parchment image resize photo.jpg --width 800 --in-place --yes
```

Choose either `-o/--output` or `--in-place`. New files are created with
owner-only permissions. Replacing a different output requires `--force`;
in-place CLI edits ask for confirmation on a terminal and require `--yes` in
scripts. Crop coordinates are zero-based after JPEG orientation is normalized.
All crop dimensions are required; rectangles outside the image are rejected.
Resizing with one dimension preserves proportions, while two dimensions set
the exact size. Input format is detected from file contents, and output format
is selected by the `.png`, `.jpg`, or `.jpeg` extension. PNG transparency is
preserved; transparent JPEG pixels are composited over white.

The TUI viewer fits the image to the terminal using Kitty, Sixel, iTerm2, or an
ANSI half-block fallback. Generic `xterm` terminal types use the ANSI fallback
because they do not reliably indicate Sixel support; explicit Sixel terminal
types, `foot`, and `mlterm` use Sixel. Use `c` for crop, `r` for resize, Tab to move between
fields, Enter to apply, and Esc to cancel. `u` undoes and `Ctrl+R` redoes
in-session edits. `Ctrl+S` saves in place; `s` saves to another image path.
Images do not have recovery drafts or persistent saved-file history. Inputs
are limited to 128 MiB and dimensions to 16,384 pixels per axis and 100
megapixels total. EXIF orientation is normalized before cropping; malformed
orientation metadata is rejected. Re-encoding drops metadata. JPEG output
quality is configurable from 1 to 100 (default 90); it does not affect PNG.

## MCP server for AI agents

`parchment mcp` serves Parchment operations to an AI agent over the Model
Context Protocol (MCP) on stdin/stdout. There is no network listener, daemon,
account, or telemetry, and the TUI is never launched. The server exits when
the client disconnects. Logs go to the usual file under `~/.parchment/`,
never to protocol stdout.

Every tool takes an explicit file path. Tools may only read or write inside
an allowed root: pass `--root` (repeatable) to set roots, or let the client
provide MCP roots. Without either, the server's working directory is the
root. Paths outside a root — including through symlinks — are rejected.

Configure a stdio MCP client (for example, a `mcpServers` entry) with:

```json
{
  "mcpServers": {
    "parchment": {
      "command": "parchment",
      "args": ["mcp", "--root", "/home/you/Documents"]
    }
  }
}
```

Initial tools mirror CLI operations and return structured results plus a
short text summary: `note_create`/`note_show`/`note_edit`,
`document_create`/`document_show`/`document_edit`,
`presentation_create`/`presentation_show`/`presentation_edit`/
`presentation_preview`, `spreadsheet_create`/`spreadsheet_show`/
`spreadsheet_cell`/`spreadsheet_add_sheet`, `history_log`/`history_undo`/
`history_redo`/`history_restore`, `artifact_info`, and `convert`.
Creates fail if the file already exists. `convert` rewrites a file in place
and requires `confirm: true`, mirroring `convert --yes`. Edits use the same
atomic writes and external-edit detection as the CLI, and failures are
reported with distinct codes such as `already_exists`,
`external_edit_conflict`, `write_lock_held`, `path_outside_roots`, and
`confirmation_required`. Returned artifact content is untrusted data.
There are no MCP resources or prompts yet.

### Agent skill

The repository publishes an agent skill at `skills/parchment/SKILL.md`
that teaches file-first CLI and MCP use, stdin conventions, common
workflows, and overwrite safety. Install it by copying or symlinking
the `skills/parchment` directory into an agent skills directory (for
example `~/.agents/skills/parchment` or `~/.claude/skills/parchment`)
and restarting the agent. A test in `internal/cli` validates every
command and flag the skill names against the real command tree, and
the MCP tool list against the server's tools.

## Recovery, history, and configuration

Note, document, spreadsheet, and presentation editors save recovery drafts
under Parchment's application state, not beside the artifact. After an
unexpected exit, reopening the same path offers to recover or discard the
draft. Saving or closing normally removes it. Recovered saves detect external
changes rather than overwriting them.

Saved-file undo and redo persist across restarts. Inspect and manage history
with:

```sh
parchment history log ~/Documents/ideas.md
parchment history undo ~/Documents/ideas.md
parchment history redo ~/Documents/ideas.md
parchment history restore ~/Documents/ideas.md <step-id>
parchment history clean ~/Documents/ideas.md
parchment history clean --all
parchment history gc
```

### Logs

Parchment writes private structured logs to `~/.parchment/parchment.log`
(owner-only, rotated to `parchment.log.1` when it reaches 5 MiB). Read them
with the CLI — logs are never shown in the TUI; use a pager, Glow, or an
editor for the raw file:

```sh
parchment logs
parchment logs --level warn --operation save
parchment logs --since 2026-01-01 --until 2026-01-02T00:00:00Z
parchment logs --format json --follow
```

`--level` filters by minimum level (`debug`, `info`, `warn`, `error`) and
`--operation` by operation (`startup`, `open`, `save`, `recovery`,
`history`, `import`, `export`, `render`, `capability`, `command`).
Output is plain text when stdout is not a terminal or `NO_COLOR` is set.
Logs record version, command, file base name, duration, and failure
information only — never artifact content, clipboard text, or typed input.

Level policy: `debug` for routine opens, recovery autosaves, and terminal
capability probes; `info` for completed saves, history, import/export,
rendering, and command completion; `warn` for recoverable problems such as
recovery drafts and fallbacks; `error` for failed operations. The default
level is `warn`, so routine successes are recorded only when you lower the
level with `[logging] level` or `PARCHMENT_LOG_LEVEL`.

Parchment creates `~/.parchment/parchment.toml` on first use. Set
`PARCHMENT_CONFIG` to use a different existing configuration file. Settings
use TOML with `version = 1`, then optional values such as:

```toml
version = 1
undo_limit = 100

[logging]
level = "warn"
format = "text"

[theme]
name = "default"
mode = "auto"

[backup.local]
destination = ""

[tui]
reduced_motion = false
```

Run `parchment settings` to preview and edit these values in a TUI: move
with ↑/↓, change a value with ←/→, and press Ctrl+S to write the file
atomically. The screen previews the selected built-in theme (headings,
links, selection, errors, Find matches, and chrome) and lists any
environment overrides in effect. Built-in themes are `default` (auto),
`light`, `dark`, `sepia`, and `high-contrast`; select one with
`[theme] name`, and explicit hex overrides still win over the preset.

Environment overrides include `PARCHMENT_UNDO_LIMIT`, `PARCHMENT_THEME`,
`PARCHMENT_LOG_LEVEL`, `PARCHMENT_LOG_FORMAT`, `PARCHMENT_REDUCED_MOTION`, and
`PARCHMENT_BACKUP_DESTINATION`; they win over the file until unset.
`PARCHMENT_THEME` accepts a built-in theme name or a mode. Theme mode accepts
`auto`, `light`, or `dark`; optional six-digit hex overrides include
`primary`, `border`, `error`, `selection`, and `match`. Logging level accepts
`debug`, `info`, `warn`, `error`, or `off`, and format accepts `text` or
`json`. Local backup snapshots are disabled unless a destination is
configured. `reduced_motion` switches presentation transitions to immediate
redraws. See the
[Technical Guide](Technical_Guide.md) for the file format and application-state
boundaries, including persistent history storage.
