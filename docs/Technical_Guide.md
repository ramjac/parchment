# Parchment Technical Guide

This guide describes Parchment's file format and implementation boundaries.
User-facing commands and workflows are in the [User Guide](User_Guide.md);
complete working samples are in [`examples/`](../examples/).

## Design and file ownership

Parchment is local-first. The artifact file is authoritative, ordinary
filesystem tools can inspect and edit it, and normal operations work offline.
Each artifact is one standalone, user-named file in the location selected by
its owner. Parchment does not own artifact directories, require a workspace,
or create per-artifact sidecars.

The file path is the user-facing identity. Runtime IDs and titles are derived
from the path and are not persisted in the artifact envelope. Moving or
renaming a file moves or renames the artifact; opening it by its new path
continues to work. A standalone PNG/JPEG is a binary image file, not a
Markdown artifact.

`~/.parchment/` is reserved for Parchment application state, such as its
configuration, write lock, recovery drafts, logs, and persistent undo/redo
history. Recovery and history data are exceptions to the one-file-per-artifact
rule; neither stores the artifact itself as the authoritative copy.

## Markdown artifact envelope

A Parchment note, document, spreadsheet, or presentation is UTF-8 Markdown
with an embedded envelope. The format is deliberately readable and
line-oriented:

````markdown
```parchment-meta
{
  "parchment_format": "parchment-single-file-v2",
  "kind": "note",
  "format_version": 2,
  "created_at": "2026-01-15T09:00:00Z",
  "modified_at": "2026-01-15T09:00:00Z"
}
```

<!-- parchment-body -->

The artifact's canonical Markdown body is here.
```
````

The metadata fence is the first Markdown block (leading blank lines are
allowed). It is JSON and currently contains exactly:

| Field | Meaning |
| --- | --- |
| `parchment_format` | Envelope discriminator; currently `parchment-single-file-v2`. |
| `kind` | One of `note`, `document`, `spreadsheet`, or `presentation`. |
| `format_version` | Shared artifact format version; currently `2`. |
| `created_at` | Creation timestamp in UTC RFC 3339 form. |
| `modified_at` | Last-modified timestamp in UTC RFC 3339 form. |

Do not add an ID, title, path, tags, or links to shared metadata. The file
name is the user-visible name; runtime identity is derived from the path.
During the beta, artifact formats may change without backward-compatibility
guarantees. Back up files before using the beta or upgrading.

The exact `<!-- parchment-body -->` line separates the envelope from the
canonical body. The body is retained as Markdown source; renderers must not
replace it with rendered output or otherwise mutate it. The explicit separator
allows the body itself to begin with a fence whose info string starts
`parchment-`, without mistaking that body fence for structured artifact data.
Plain Markdown without a metadata envelope can be opened as a note and remains
plain Markdown when saved.

## Structured blocks and code fences

Kind-specific data is stored after the body, preceded by the exact
`<!-- parchment-blocks -->` line:

````markdown
<!-- parchment-body -->

Human-authored Markdown remains here.

<!-- parchment-blocks -->

```parchment-document
{
  "layout": { "version": 1 },
  "images": []
}
```
````

Each structured payload is a fenced code block with a `parchment-*` info
string and valid JSON content. Several structured blocks may follow the marker.
The marker is significant: the parser only interprets blocks in this trailing
region, never a similarly named fence among body paragraphs. This preserves
literal examples and lets authors discuss Parchment syntax in ordinary
Markdown. A reserved-looking fence in the body is source text, not artifact
data.

Parchment's renderer hides fenced blocks whose info string begins with
`parchment-`, wherever they occur, but leaves ordinary fenced code blocks and
user prose visible. Rendering behavior is not a parsing rule: a reserved
fence can be hidden from a view without being interpreted as structured data.
Code fences use Markdown fence delimiters; the parser recognizes backtick or
tilde fences and requires a matching closing fence. Preserve the delimiter and
payload when editing an artifact, and do not use reserved `parchment-*` info
strings for ordinary code samples unless the goal is to hide that sample in
Parchment's rendered views.

Structured data is JSON, normally pretty-printed. The shared writer sorts
block names when encoding for deterministic output. A trailing block sequence
may contain only reserved `parchment-*` fences; duplicate block names,
duplicate metadata, malformed JSON, and invalid metadata are errors. Unknown
reserved blocks can be preserved by artifact readers that do not own them.
The implementation caps complete Markdown artifacts at 32 MiB, including
metadata and structured blocks. The same file-read cap applies to plain notes.
The editor's separate 4 MiB / 100,000-line limits (defined once in `internal/notetext`) apply: larger
bodies open in Preview only and are refused by the editor without changing
the source.

### Kind-specific data

The body and trailing data serve distinct purposes: body text is the
human-authored canonical content, while blocks hold typed data needed by the
application.

| Kind | Body | Structured blocks |
| --- | --- | --- |
| Note | Canonical Markdown note text. | No kind-specific block is required. |
| Document | Canonical Markdown including anchors, links, page/column/section break comments, image references, and embedded spreadsheet/chart references. | `parchment-document`: layout, embedded image bytes, and versioned pending tracked changes; `parchment-workbook`: optional versioned shared sheets and charts. |
| Spreadsheet | Optional human-readable workbook description. | `parchment-spreadsheet`: versioned sheets, cell arrays, spans, explicit literal/formula cells, and chart definitions with separate placement anchors and source ranges. |
| Presentation | Go `present`-style Markdown source: title, slides, notes, image/code directives, and embedded spreadsheet/chart references. | `parchment-presentation`: versioned presentation settings and embedded image bytes; `parchment-workbook`: optional versioned shared sheets and charts. |

The [`document.md`](../examples/document.md) example shows `parchment-document`
with layout and embedded image content. [`budget.md`](../examples/budget.md)
shows multiple sheets and formula cells in `parchment-spreadsheet`.
[`presentation.md`](../examples/presentation.md) shows slide source, speaker
notes, an image directive, embedded presentation image data, and a chart on a
slide sourced from a sheet in the speaker notes.

Documents begin in one column. Only a continuous section break with an
explicit count can introduce multiple columns; a section break without a
count returns to one column. Column counts are not document layout settings.

Documents and presentations share one optional `parchment-workbook` payload.
It contains the existing spreadsheet sheet and chart data model, with stable
sheet IDs for Markdown references. References use the complete block-level
forms `![Spreadsheet](parchment-sheet:<sheet-id>)` and
`![Chart](parchment-chart:<chart-id>)`; in presentations, a leading `: ` puts
the reference in speaker notes. The references determine placement, while a
chart's existing `sheet` and range fields determine its source. Thus a chart
can be placed on a slide and use data from a sheet referenced only in that
slide's notes. All sheets and charts belong to the host's shared workbook, so
normal cross-sheet formula evaluation and chart range adjustments apply.
Embedded workbooks may contain up to 32 sheets, and hosts without embedded
sheets omit this payload. Rendering resolves only complete references outside
fenced code blocks and does not rewrite canonical Markdown.

Embedded sheets render as bounded previews in document and presentation
views/prints; embedded charts use chart rendering in graphical views and PDFs.
Text output and DOCX/ODT document export use visible approximations. Office
export reports a warning per embedded object because those approximations are
not editable spreadsheet/chart objects.

In JSON, binary image data is encoded as base64 strings. The image name used
by a body reference or presentation directive must match the name stored in
the block. Document image references use ordinary Markdown links. Presentation
slides use Go `present` syntax: `#` for the deck title, `##` for slide
headings, `###` for subsections, `//` for comments, `: ` for speaker notes,
and `.image` / `.code` directives for media and source excerpts. `.code`
expansion is derived only: it reads a bounded file inside the presentation's
directory, drops `// OMIT` lines, and turns a trailing `// HL` into a `> `
prefix on the expanded line so TUI, text-print, and PDF renderers all show
the emphasis without terminal-only styling. Snippets are never executed.
Slide columns and background regions have no syntax; plain Markdown is the
fallback until a syntax is agreed, and new presentation syntax must not
alter canonical Markdown.

Spreadsheet cell objects distinguish literal content from formulas. A literal
uses `value`; a formula uses `formula`. A string beginning with `=` is not
automatically treated as a formula. Formula parsing, evaluation, and reference
adjustment belong to the spreadsheet domain layer, not Markdown rendering.
Each sheet may also contain `spans`, rectangular ranges with one-based
`first_row`, `first_column`, `last_row`, and `last_column`. Only the top-left
anchor stores a cell value or formula. Covered cells are empty and cannot be
edited or occupied by another span or an array spill; formula references to
covered coordinates evaluate as empty. Spans are workbook data, not separate
files or per-cell sidecars.

Document tracking uses version 1 metadata in the `parchment-document` block.
Each pending replacement stores a stable ID, UTC timestamp, UTF-8 byte offset,
deleted text and inserted text; inserted text is part of the current body.
Anchors are validated against that body on load, transformed during edits, and
coalesced when edits overlap. Review removes metadata on acceptance or reverses
the replacement on rejection. Image-reference moves can link multiple
replacements for atomic review; embedded bytes are retained while any change
is pending. Layout changes are not tracked.

## ODT and DOCX interchange

Document import and export use pure-Go adapters over ZIP archives and XML;
they require no office suite or external conversion process. Import accepts
ODT and DOCX archives up to 64 MiB, with at most 1000 entries and 128 MiB of
total uncompressed data. XML external entities and document types are not
expanded. Each imported embedded image is limited to 10 MiB; PNG, JPEG, and
GIF are supported.

Conversion maps a defined subset rather than promising lossless office-format
round-trips: headings, paragraphs, inline emphasis/code, links, lists,
blockquotes, code blocks, GFM tables, page, column and section breaks, common page
geometry, columns, headers/footers, page numbers, document-wide fonts, and
supported embedded images. Page dimensions are mapped to supported sizes;
margins and column counts are clamped or rounded. Per-run and per-section
fonts collapse to one document font. Unsupported content and approximations
are reported as warnings. External images and unsupported image formats are
skipped; their fallback text is retained where available. Export uses the
current Document body and omits pending review metadata with a warning.

## Persistence and external edits

Services in `internal/note`, `internal/document`, `internal/spreadsheet`, and
`internal/presentation` own domain behavior. The filesystem repository in
`internal/filerepo` owns file I/O, locking, encoding, and atomic writes.
`internal/artifactfile` reads and writes the shared envelope and
`internal/artifact` defines common metadata. The CLI and TUI orchestrate these
layers rather than duplicating domain rules.

The dependency direction between those layers is intentional: each domain
package defines its own repository interface, and `internal/filerepo` imports
the domain packages to satisfy them. Inverting that direction would move
repository interfaces into the domain packages and create a real import cycle
because the services also need envelope and encoding helpers.

Writes use a temporary file in the artifact's directory, sync it, then rename
it into place. Existing permissions are preserved, new artifact files are
owner-only, and symbolic links are preserved by updating their targets.
Parchment compares the current file with the version loaded before writing and
rejects an external edit instead of silently overwriting it. The global write
lock and Parchment-owned state stay under `~/.parchment/`; no other files are
placed beside artifacts.

The Document screen (`internal/tui/documents*.go`) holds one editor draft and
one rendered Preview. `reading` selects the Preview tab; the editor body is
never cleared on a tab switch, so Preview renders the current draft and Edit
restores cursor, selection, and viewport. Preview keeps the reader's
progressive, windowed rendering and background search. The Pages layout is a
cancellable Bubble Tea command (`documentPagesMsg`) run off the update path
and is only started on request; it is unavailable, with a reason, when Edit
is unavailable for the document. Saved-file actions (history, tracked-change
review, tracking toggles) are blocked with an explanation while the draft is
dirty, while `Ctrl+P` exports the current draft from either tab.

Recovery drafts protect unsaved editor work and are keyed to the artifact
path. Persistent undo/redo records successful saved service operations in
application state. These mechanisms do not change which file is canonical:
the ordinary artifact at its user-selected path remains authoritative.
History retention is bounded twice: by the configured entry limit
(`undo_limit`) and by a fixed 256 MiB budget on the summed snapshot sizes per
artifact, which drops the oldest entries first. Because snapshots share
content-addressed chunks, that budget is an upper bound on recorded bytes
rather than exact disk usage.

### Plain-note text sessions

Existing plain-text notes opened in the Notes TUI use a separate lossless text
session. `internal/notetext` provides strict codecs and logical LF text with
per-boundary LF/CRLF/CR metadata. The filesystem repository retains original
bytes and format information, performs encoding at the persistence boundary,
and compares raw bytes under the existing write lock before saving. Typed
artifacts keep their UTF-8 envelope format; noninteractive note commands keep
their existing semantics.

Automatic detection honors supported BOMs, then valid UTF-8, then a single
unambiguous lossless legacy encoding. Ambiguous encodings require an opening
override, and BOM-less UTF-16 requires explicit byte order. Decode and encode
round-trip checks reject substitution, unsupported mappings, and unintended
BOM changes.

The native editor opts into boundary preservation only for plain notes.
Line-ending metadata participates in edits and keystroke undo/redo; rendering,
search, and PDF export consume logical Unicode text. Plain-note recovery
stores its original baseline as byte-safe JSON data together with the format,
draft Unicode text, and boundary metadata. A recovery baseline is never
replaced with externally changed file contents. These runtime details do not
add metadata or sidecars to the user's file.

### Persistent history storage

History is stored under `~/.parchment/history/`, outside artifact directories.
Each file's history directory is keyed by the SHA-256 hash of its resolved
canonical path, so opening a symlink and its target uses the same history.
History reads and writes coordinate through Parchment's global write lock.

Each per-file `index.json` manifest records a bounded sequence of snapshots,
the current head, and the configured undo limit. A new artifact starts at a
non-undoable initial baseline. Snapshot data is stored in immutable,
content-addressed SHA-256 blobs: envelope metadata, the Markdown body,
structured blocks, and embedded image bytes can be shared across snapshots.
When a snapshot cannot be re-encoded to the exact original bytes, history
stores the full raw file instead. Garbage collection removes blobs no longer
referenced by any manifest.

Artifact and history changes use a journaled transition. The repository first
stages `index.pending.json` and a `journal.json` containing source and target
file digests and the staged manifest digest. It then atomically writes the
artifact, commits the manifest, and removes the journal and pending manifest.
On the next history operation, recovery compares the on-disk artifact digest:
the target digest commits the staged manifest, the source digest leaves the
old manifest in place, and any other digest is reported as an external-change
conflict. Cleanup and garbage-collection failures after a successful commit
are warnings rather than failed saves.

Undo and redo refuse to replace a file that differs from the history head.
When a user saves a new Parchment edit over externally modified content, that
content is checkpointed as an `"External edit"` entry. Restore also preserves
the external checkpoint and requested restore target while applying bounded
retention.

## MCP server

`internal/mcpserver` exposes a fixed initial set of tools over a local
stdio MCP transport using the official Go SDK
(`github.com/modelcontextprotocol/go-sdk`, v1.8.0). The CLI entry point
`parchment mcp [--root dir]...` builds the server from the same
`filerepo` and kind services as the CLI, so MCP writes get atomic
replacement, expected-snapshot external-edit detection, the global write
lock, and persistent history for free. The server never launches the TUI,
listens on a network, or writes logs to protocol stdout.

Every tool requires an explicit path. Paths are canonicalized (symlinks in
existing components evaluated, parent evaluated for new files) and checked
against the allowed roots on every call: `--root` flags first, then
client-provided MCP roots fetched per call, then the working directory.
Creates refuse existing files; `convert` requires `confirm: true` to
rewrite in place. Domain failures are returned as tool errors with a
machine-readable code prefix — `already_exists`, `not_found`,
`kind_mismatch`, `external_edit_conflict` (from `filerepo.ErrChanged`),
`write_lock_held` (from `filerepo.ErrLockHeld`), `path_outside_roots`,
`confirmation_required`, `invalid_argument` — so a held write lock is
distinguishable from an external-edit conflict. Successful calls return a
typed structured result plus a text summary; artifact bodies in results are
untrusted data. No MCP resources or prompts are registered initially.

## Related documentation

- [User Guide](User_Guide.md) — commands, editors, printing, recovery, and examples.
- [TUI Design Contract](TUI_Design.md) — interaction and rendering conventions.
