# TUI Design Contract

This guide describes how Parchment's terminal interface looks and behaves. It
applies to Note, Document, Spreadsheet, Presentation, and Image screens,
including editors, previews, forms, and dialogs, and to the command-line
output described under [CLI help](#cli-help) and [Log output](#log-output).

## Design direction

Parchment is easy to pick up. At a glance, users can tell where they are,
what has focus, what they can do next, and what an action will do. Its look
pairs Lazygit's clear multi-pane structure with Matcha's polish: restrained
color, deliberate contrast between primary and secondary text, and controls
that look operable. Notes are quieter and more spacious, closer to
circumflex. Parchment borrows patterns from these applications; its palette,
symbols, and key bindings remain its own.

- **Modeless.** Text views accept typing as soon as they have focus. Commands
  are labeled and visible, as tabs, buttons, menus, and dialogs, rather than
  depending on a remembered mode or an unlabeled key sequence. Where a
  multi-key shortcut remains, the screen shows its pending state and valid
  continuations, and the same command is available from a visible control.
- **Discoverable.** Every keyboard action appears in the shortcut strip, the
  help overlay, or a visible control.
- **Keyboard first, mouse friendly.** Everything works from the keyboard. The
  mouse is a convenient alternative, never a requirement.

## Terminal capabilities

Parchment looks its best in capable modern terminals, such as Kitty, WezTerm,
Ghostty, and iTerm2, with 24-bit color, a graphics protocol, and enhanced
keyboard reporting. Less capable terminals get a simpler presentation of the
same task.

| Capability | Enhanced | Fallback |
| --- | --- | --- |
| Color | Truecolor palette | 256- and 16-color mappings that keep roles distinct; monochrome uses bold, reverse video, underline, and text markers |
| Graphics | Kitty, iTerm2, or Sixel | ANSI half-block images and textual chart summaries, as described under [Markdown and media](#markdown-and-media) |
| Keyboard | Kitty keyboard protocol or `modifyOtherKeys` | Documented alternatives for keys a terminal may not report, such as `Alt+Enter` for `Shift+Enter` |
| Glyphs | Symbols present in common monospace fonts | ASCII equivalents |
| Motion | Short transitions and spinners | Immediate redraws and static text labels |

- The first screen appears without waiting for the terminal to answer
  capability queries.
- Symbols come from a small set that common monospace fonts include: box
  drawing, arrows, `•`, `✓`, `●`, `○`, and similar characters. Parchment
  doesn't use Nerd Font or Private Use Area glyphs, which many terminals
  render as empty boxes. Icons accompany a text label or textual state, and
  the Ascii color profile uses ASCII equivalents.
- Styling is checked under the TrueColor, ANSI256, ANSI, and Ascii profiles.

## Semantic styling

Views use semantic styles from the shared TUI theme rather than their own
colors. The theme provides roles for interface chrome, content accent, muted
text, borders, selection, errors, search matches, headings, links, images,
and code. Those roles map to legible light and dark palettes, with useful
limited-color and monochrome fallbacks. Markdown rendering and the native
editor share the same role mapping.

Roles are grouped by what they represent. Content titles and headings share
the gold/ochre family; links use violet, image labels use pink, inline code
uses orange, and list markers use green. Ordinary prose remains neutral.
Fenced code uses syntax highlighting (Monokai in dark mode). Parchment-owned
interface chrome—including screen titles, find prompts, borders, and
active-cell selection—uses a distinct family. Errors, search matches, and
code retain their semantic colors. Image styling applies to labels, not image
pixels. Default content headings are warm gold/ochre, while interface chrome
is cool teal; the two stay visibly different hues, including in 16-color
terminals, rather than neighboring shades of blue and cyan. The `primary`
configuration override affects content headings, not links or image labels.

Color, borders, help, and focus indicators are part of the design; removing
one is a deliberate, visually reviewed change. Terminal rendering is
independent of artifact printer-font settings.

The standalone `parchment settings` screen previews built-in themes
(default, light, dark, sepia, high-contrast) with live heading, link,
selection, error, Find-match, and chrome samples rendered through the
same semantic roles, alongside undo limit, log level/format, and reduced
motion. Changing a value re-renders the preview with the draft theme;
Ctrl+S writes the versioned TOML atomically and `q` asks before
discarding unsaved changes. Environment overrides are listed on the
screen because they win over the file until unset.

## Visual hierarchy

A new visual distinction, such as a focus border, an unfocused border, or the
active Find match, gets its own semantic theme role rather than a local color.

- **Text levels.** Primary text carries content and the labels the user is
  acting on. Secondary text carries metadata, descriptions, counts, and hints
  in the muted role. Anything the user must read to proceed, such as an
  error, a required value, or the active item, is never muted.
- **Key hints.** The key is emphasized and its description muted, for
  example `Ctrl+S save • Esc close`. The most common actions come first.
- **Panes.** A focused pane's border uses the focus role; unfocused borders
  use the muted border role. Each pane carries its title and position in its
  own border, as described under [Frame titles and counters](#frame-titles-and-counters).
- **Selection.** The selected row or item has the selection background and a
  non-color cue, such as a left bar (`▌`, ASCII `>`). The selection
  background differs from header, footer, and status bars, so a selection is
  never mistaken for chrome.
- **Focus without color.** In monochrome, the focused pane's title is bold or
  reverse video, and the focused field or item has the left-bar or `>`
  marker.
- **Space and alignment.** Blank rows or columns separate groups. Forms and
  settings align labels and values in two columns. Whitespace groups content
  where extra borders would only add noise.

### Frame titles and counters

Every frame says what it contains and where the user is within it, in its own
border. The main content frame, each pane of a multi-pane screen, and each
dialog follow the same pattern:

```text
┌ quarterly-report.md ─────────────────────────────── ● Unsaved ┐
│                                                               │
│ ...                                                           │
│                                                               │
└───────────────────────────────────────────── Line 120/4,031 ──┘
```

- **Upper left: the name.** The title names the content, not the mechanism:
  the artifact's name in the main frame (its file name, or the deck title for
  a Presentation), `Outline` for the outline pane, and the purpose of a dialog,
  such as `Chart C1` or `Export PDF`. It uses the chrome role, and it is
  brighter or bold when its frame has focus.
- **Upper right: optional state.** A short label for the frame's current
  state, such as an unsaved-changes marker or `Tracking changes`, in muted
  text unless the user must act on it. Leave it empty rather than repeat the
  header.
- **Lower right: position.** A counter or paginator in muted text, using the
  unit of the content: `Line 120/4,031` in an editor, `Slide 3/12` in a
  presentation, `Page 4/20` in page layout, `3/12` in a list or outline, and
  the active cell, such as `B7`, in a spreadsheet. Counts that change as work
  progresses, such as pages still being laid out, say so, for example
  `Page 4/…`.
- **One place for each fact.** The name and position appear in the frame
  border rather than in the header or status rows. The header keeps the file
  path and the Edit/Preview tabs; the status row keeps messages, undo/redo
  state, and activity.
- **Narrow frames.** Border text is measured by display width, so wide
  characters never break the corners. When space runs short, the optional
  state goes first, then the counter, then the title is shortened with `…`.
  At least one border character remains between the corners and any text.
- **Without color.** The focused frame's title is bold or reverse video;
  titles and counters stay legible in the Ascii profile, which draws borders
  with ASCII characters.

## Layout and interaction

- The top header with contextual shortcut help, the bordered content area,
  and the bottom status area are visually distinct and consistently sized.
- The content frame fills the space left after fixed chrome and terminal
  borders, without overflow, clipped controls, or unused rows.
- The focused pane and the current selection are always apparent.
- In small terminals, the current task and its essential controls remain;
  content simplifies or scrolls rather than overlapping panes or hiding
  errors.
- Cursor, selection, focus, active cell or slide, and viewport position
  survive saves, status changes, and background updates. They are clamped or
  remapped only when a resize or content change requires it. Changing views
  is always an explicit user action.

### Find in Notes and Documents

Find works the same way in the Note editor and preview and in the Document
Edit and Preview tabs. Source views search the source; rendered views search
what is shown. Matching is smart-case: a query containing an uppercase letter
is case-sensitive.

- One Find prompt serves every view. While it has focus, `Enter` or `Down`
  moves to the next match and `Up` or `Shift+Tab` to the previous one, and
  focus stays in the prompt so the user can keep stepping. Next/previous
  shortcuts outside the prompt work wherever they don't conflict with typing.
  `Esc` closes Find, clears match styling, and returns focus to the view,
  leaving the cursor or viewport at the last match.
- Navigation visits occurrences one at a time in content order, including
  several on one line, and wraps in both directions. The current match is
  always scrolled into view. The prompt shows its position and the total,
  such as `2/5`, and distinguishes a search still in progress from one with
  no results. With an empty query or no results, nothing is marked current.
- The current match looks different from the other matches: it has its own
  theme role and a non-color cue on the occurrence itself, such as reverse
  video or an underline the text doesn't already use. Users can pick out the
  exact occurrence among others on the same line, even in monochrome; a
  counter, caret, or row highlight alone isn't enough. Highlighting never
  changes text, wrapping, or alignment.
- In long documents, search runs in the background while the document
  continues loading, and results for an abandoned query never appear.
  Stepping between found matches is immediate, even in book-length documents.
  At narrow widths, shortcut hints shorten before the query or match count is
  hidden.

### Spreadsheet sheet tabs

A workbook's sheets appear as named tabs, in workbook order, along the bottom
of the grid, separate from status and shortcut help. Sheet tabs switch sheets
within the workbook; files and charts have their own controls.

- Each tab is a visible click target, and the active sheet is identifiable
  without color. It stays clear when focus moves to a cell editor or form.
- `Tab` / `Shift+Tab` in the grid and a click on a tab switch sheets the same
  way. A cell editor or dialog that has focus keeps those keys and clicks.
- When the tabs don't fit, an overflow cue shows that more exist, the active
  tab stays visible, and hidden sheets remain reachable by keyboard and mouse.
  Truncated names still leave the active sheet identifiable. The strip has
  its own row and never covers grid rows, status, or errors.
- Switching sheets is navigation: it doesn't save or edit anything, and
  buffered changes and undo history carry over. The tabs, the grid, and Find
  jumps to another sheet always agree on which sheet is active.

### Edit and Preview tabs

When an artifact has both an editable source and a rendered view, the two
appear as **Edit** and **Preview** tabs at the upper right of the header.
Choosing a tab changes what is shown; it doesn't change what keys mean the
way an editor mode would. Spreadsheets use sheet tabs instead, because the
grid is where data is both edited and viewed. Images show these tabs only if
they gain a meaningful edit/preview pair.

- The current tab is recognizable without color. Users switch with a click
  or from the keyboard; `F5` toggles where it does today. In narrow layouts,
  the current tab and a way to switch stay visible ahead of decorative
  chrome. Switching never takes input from a focused field or skips a
  confirmation.
- Preview shows the current draft, including unsaved edits. Returning to Edit
  restores the cursor, selection, focus, viewport, and, where applicable, the
  active slide. Switching tabs never saves, discards, closes the artifact, or
  clears recovery state.
- Each artifact type has a **home tab**: Edit for Notes and Documents, and
  Preview for Presentations. An oversized Document whose Edit tab is
  unavailable uses Preview as its home tab. Recovered drafts open in Edit for
  every artifact type, without changing the home tab.
- Each tabbed screen has one **Close** action, shared by both tabs. It's
  listed in the help overlay and reachable through the screen's usual close
  keys, such as `q` where `q` isn't typed text and `Ctrl+C` where that closes
  the screen. Close asks for confirmation when the draft has unsaved edits
  from either tab. Cancelling keeps the draft; confirming closes the artifact
  and deletes its recovery draft, as any normal close does. Every close path,
  including Presentation `q`, goes through this check.
- `Esc` acts in this order: it dismisses an open overlay, prompt, or Find
  bar; otherwise, it switches to the home tab; in the home tab, it invokes
  Close. For example, `Esc` in Note or Document Preview returns to Edit, and
  `Esc` in the Presentation source editor returns to the slide view.
  Returning this way is a tab switch, so unsaved edits remain.

**Documents** have a single **Preview** tab that combines continuous reading
and page layout:

- Preview is the continuously scrolling rendered document, with its outline
  and in-document links. It loads progressively, renders within bounded
  limits, and supports search and rendered images and charts.
- Page layout is a **Pages** toggle within Preview. Pages are laid out only
  when requested, the layout can be cancelled, and Preview stays scrollable
  while layout is pending or after it fails. Pages is available for documents
  within the editor's limits; for larger documents, the toggle is shown as
  unavailable with the reason.
- Existing documents, new documents, and restored recovery drafts open in
  **Edit** with the outline pane.
- A document that exceeds the editor's limits, or contains text the editor
  can't preserve, opens in Preview with a notice explaining why. Its Edit tab
  is shown as unavailable with that reason. Any document Preview can show
  opens successfully.
- In Preview, an outline click jumps to its section, and a link click follows
  the link. A double-click on ordinary text switches to Edit at the
  corresponding source position in the current draft. If the text has no
  reliable source position, Edit opens at its restored position. If Edit is
  unavailable, Preview shows the reason and stays put.
- `Ctrl+P` exports the current draft to PDF from either tab. Saved-file undo
  and redo and the tracked-change list act on the saved file, so they're
  available only when there are no unsaved edits; otherwise, Parchment
  explains that the draft must be saved or discarded first.
- When the draft is unchanged, Preview can reuse the saved document's
  rendered output. The outline and in-document links are Document-only.

**Notes** use their rendered Markdown preview as Preview. **Presentations**
use the slide view as Preview and the source editor as Edit.

### Hidden and modal interactions (TASK-12 proposal — pending agreement)

This section is a spike result, not yet a contract. No behaviour has been
changed and **no shortcut has been removed**: the alternatives below are
proposals to agree before any implementation, and the first implementation
pass must keep every key listed here working as an accelerator. The
[Modeless](#design-direction) rule already requires a pending multi-key
shortcut to show its state and continuations and to be available from a
visible control; this section records where that is not yet true.

#### Inventory

**Spreadsheet** (`internal/tui/spreadsheet_help.go`,
`internal/tui/spreadsheet.go`):

| Trigger | Continuations / effect | On screen today |
| --- | --- | --- |
| `d` (`pendingShortcut`) | `r` delete row, `c` delete column, `s` delete sheet | Strip switches to the Delete bindings and the status line reads `Delete (r)ow, (c)olumn, or (s)heet?`. No menu, dialog, or mouse target. `Esc` cancels; any other key cancels too (status `Cancelled`). |
| `i` (`pendingShortcut`) | `r` insert row, `c` insert column before the selection | As for `d`: strip switches to the Insert bindings, status asks `Insert (r)ow or (c)olumn…?`. Same cancel behaviour. |
| `v` (`selecting`) | Anchor at the cursor, arrows extend the range; `Enter` edits/spans, `g` charts, `m` spans, `y` copies; `Esc` or `v` cancels | Range cells use the same selection styling as the cursor, so the anchor is not distinguished. Entry shows one status line naming the keys. Mouse clicks only move the cursor; there is no drag selection. `m` without a range only reports `Select a range with v…`. |
| Single letters | `f` formulas, `m`/`M` span/split, `g` chart, `y` copy, `p`/`P` paste/paste text, `u` undo, `r` reload, `n`/`N` next/previous match (only while Find is open) | Listed in the strip/help overlay. The `f` state itself is shown nowhere except in the cell values. |

**Document reader and breaks** (`internal/tui/documents_help.go`,
`internal/tui/documents_reader.go`, `internal/tui/documents_editor.go`):

| Trigger | Continuations / effect | On screen today |
| --- | --- | --- |
| `Alt+S` / toolbar **Break** | Picker: Page break `p`, Next column `cb`, Continuous break `1c`–`4c` | The picker itself is visible, with accelerators shown and arrows/`Enter`/`Esc` working. But pressing `c` sets a hidden `choicePending`; the picker view does not change, `b`/`1`–`4` then select, `Esc` closes the whole picker, and any other key (including arrows) is silently swallowed. The picker's multi-character accelerators (`cb`, `1c`) can never arrive as one key press. |
| `Alt+P` | Page break directly | Toolbar **Break** and help label `line break` for `Alt+S` do not match what `Alt+S` opens (a break picker). |
| Reader letters | `e`/`F5` Edit, `p` Pages, `{`/`}` previous/next section, `g`/`G` first/last, `v`/`F4` review changes, `u` undo, `n`/`N` next/previous match (only while Find is open) | Strip and help overlay only. No clickable Pages or section controls; the outline is the only visible navigation, and only when wide. |
| Pages mode | `p` back to continuous, `[`/`]` or arrows previous/next page, `n` next page (next match while Find is open) | `pagesPending` shows `Laying out pages… Esc cancels` in the status area; `p` also cancels a pending layout. |
| Rendering in progress | Keys are queued and replayed after render; only scroll, `home`/`g`/`end`/`G`, `{`, `}`, targets and wheel are applied provisionally; `q`/`Esc` act immediately only when the queue holds navigation only, and `e` only when the queue is empty | Status shows `Rendering document… some navigation pending`, `Loading… preview may change`, `Loading… link styling pending`, or `Loading section…`, but never how many inputs are queued or that they will replay. |
| Legacy `promptBreak` | Free-text break codes (`p`, `cb`, `1c`–`4c`) via `finishPrompt` | Unreachable: no code opens `promptBreak`; only `layoutEditor`, `finishPrompt`, and tests reference it. |

**Presentation** (`internal/tui/presentation_help.go`,
`internal/tui/presentation.go`):

| Trigger | Effect | On screen today |
| --- | --- | --- |
| `→`/`l`/`n`/`Space`/`PgDn`, `←`/`h`/`p`/`PgUp` | Next / previous slide | No multi-key pending state exists. The frame counter shows `Slide X/N`. No clickable prev/next controls; mouse only switches the header Edit/Preview tabs or double-clicks into Edit. |
| `g`/`G`/`Home`/`End` | First / last slide | Strip/help only. |
| `j`/`k`/`↑`/`↓` | Scroll within the slide | Strip/help only. |
| `s` | Toggle speaker notes | State is visible only because the notes appear or disappear; nothing labels it on/off. |
| `f` | Cycle font (courier → helvetica → times) and save immediately | The current font is not shown in the browse view. |
| `n`/`N` | Next slide, or next/previous match while Find is open | The meaning of `n` depends on whether Find is open; the strip does not say so. |
| `e`/`F5`, `r`, `u`, `Ctrl+P` | Edit, reload, undo, PDF | Header tabs cover Edit/Preview by mouse; the rest are strip/help only. |

#### Proposed visible alternatives

1. **Spreadsheet `d`/`i` → labelled picker.** Replace the bare
   `pendingShortcut` state with the existing picker pattern (as used for
   Document breaks): `Delete: Row / Column / Sheet` and `Insert: Row /
   Column (before selection)`, arrow/`Enter` to choose, `Esc` to cancel,
   and `r`/`c`/`s` kept as accelerators inside the picker. An invalid key
   stays in the picker instead of silently cancelling. Whether deleting a
   whole sheet additionally needs a confirmation is an open decision (row
   and column deletes stay undoable as today).
2. **Spreadsheet `v` → visible range state.** While selecting, show a
   range line in the formula/status area, e.g. `Range A1:C3 — Span (m) ·
   Chart (g) · Copy (y) · Edit (Enter) · Esc cancel`, mark the anchor
   distinctly from the active cell, and offer the same actions as
   clickable buttons in that row. `Shift+Arrow` and mouse-drag selection
   are proposed as additional entry points; `v` and `Esc` stay. The `m`
   error path disappears because Span is only offered once a range exists.
3. **Spreadsheet single letters stay.** No toolbar is proposed for the
   grid (it would cost rows the grid needs at scale). The only addition
   is a `Formulas` indicator in the formula bar while `f` is on.
4. **Document break `c` → visible continuation.** Preferred: a two-step
   picker — first step `Page break / Next column / Continuous…`, second
   step `1 / 2 / 3 / 4 columns` — so no hidden prefix exists. If the
   single picker is kept instead, pressing `c` must change the picker
   (title or a `c…` continuation line naming `b`, `1`–`4`, `Esc`), and
   arrows/`Enter` must keep working while it is pending. Keep `cb` and
   `1c`–`4c` working as accelerators either way, rename the `Alt+S` help
   label to `Insert break`, and remove the unreachable `promptBreak`
   path only after agreement.
5. **Document reader → visible Pages and section controls.** A labelled
   `Pages` control in the Preview header area showing its current state
   (and the unavailability reason when it cannot run, instead of only a
   transient status line), plus clickable previous/next-section controls
   when the outline pane is hidden. Keep `p`, `{`, `}`, `g`, `G`, `e`,
   `v` as accelerators. While rendering, the status line should say how
   many inputs are queued and that they will replay, e.g. `Rendering…
   3 inputs queued`.
6. **Presentation → visible transport and state.** Decide between (a) a
   slim `‹ Prev · Next › · First · Last · Notes ●/○ · Font: <name> ▾`
   row in Preview, (b) clickable `‹`/`›` markers at the frame edges with
   Notes/Font state in the frame's upper-right, or (c) keyboard-only
   navigation with Notes/Font state shown in the frame. In all options
   `f` becomes a font picker showing the current font (keeping `f` as a
   cycle accelerator) and the strip states `n`'s Find-dependent meaning.
   All navigation letters stay.

Pending states needing on-screen continuations, in order of priority:
spreadsheet `d`/`i` and `v`, Document break `c`, Document `pagesPending`
and the rendering queue, and Presentation Notes/Font state. Operations
already covered by the activity indicator (save, load, PDF) are not
proposed for change.

#### Decisions needed before implementation

1. Approve the `d`/`i` picker and whether sheet deletion needs confirmation.
2. Approve the range-action row and `Shift+Arrow`/drag entry for `v`.
3. Approve the two-step break picker (or the pending-`c` display) and
   removal of the dead `promptBreak` path.
4. Approve the Preview Pages/section controls and queued-input wording.
5. Choose the Presentation transport option (a, b, or c) and the font
   picker's save timing.
6. Confirm retention: no key in the inventory above is removed in the
   first implementation pass; any removal needs its own explicit agreement.
7. State the small-terminal behaviour for each new row or control
   (hide, truncate, or scroll) before building it.

## Controls and forms

- **Visible targets.** Every clickable element shows its full extent with a
  border, a background fill, or both, and its hit area matches what is drawn.
  Large text editors are the exception: their pane border is the target.
- **Buttons.** A button is a filled or bordered box with at least one column
  of padding around its label and at least one column between adjacent
  buttons. The primary action is emphasized. Destructive actions use explicit
  wording and the error role. An optional icon precedes the label and follows
  the glyph guidance under [Terminal capabilities](#terminal-capabilities).
- **Text inputs in forms and dialogs.** Fields are bordered or shaded, with a
  muted placeholder that disappears once the user types. The focused field
  has a brighter label, a left focus bar, and the cursor.
- **Fixed choices.** Choosing among known options, such as a chart type, uses
  a list or select control that shows the available values. A collapsed
  selector shows a dropdown cue (`▾`, ASCII `v`). A toggle shows both a glyph
  and text, such as `● On` / `○ Off` (ASCII `[x] On` / `[ ] Off`).
- **Validation.** A specific message appears beside or below the invalid
  field in the error role, the user's input is kept, and the field is marked
  without relying on color. On submit, focus moves to the first invalid
  field.
- **Choosing a container.** A single value is edited inline, where it takes
  effect, with `Enter` to apply and `Esc` to cancel. Several related values
  use a dialog. Values that must stay visible beside the content they affect
  use a side pane, as the chart form does with its live preview. Dialogs show
  their title, keep focus inside, put actions at the bottom, support
  `Tab` / `Shift+Tab` and mouse focus, and cancel with `Esc`.

## Help and shortcuts

- The shortcut strip below the header shows a few common actions, followed
  by a help hint such as `F1 help`. The complete list belongs in the help
  overlay; a strip too long to fit means some entries belong only there.
  Each screen has one strip, in this position.
- `F1` opens a help overlay in every view; `?` also opens it wherever it
  isn't typed text. The overlay groups every binding available in the current
  context into aligned columns, scrolls when needed, closes with `Esc` or the
  same key, and leaves the underlying view unchanged.
- Help entries can be clickable. Clicking one closes the overlay and performs
  the action exactly as its key would, when that action is valid in the
  underlying context.
- The strip, the overlay, and the keys a screen actually handles always
  agree.

## Screen transitions

- Only Presentation slide navigation and Presentation Edit/Preview tab
  switches use a transition: a short Harmonica horizontal wipe between two
  already-rendered text frames. The switch itself is immediate — focus,
  cursor, selection, and viewport state are set before the first frame —
  and the animation only blends the content frame in `View`. Ticks are
  generation-guarded, so a resize, a new navigation, or leaving the screen
  settles on the destination instead of restarting a stale animation, and
  rapid switches retarget from the frame currently on screen.
- Note and Document Edit/Preview switches stay immediate. Their previews
  render asynchronously or rebuild the whole buffer, so blending frames
  would double that work and could show a partial render; editor focus and
  cursor feedback must not wait for an animation.
- A transition is skipped when either side uses terminal graphics (image
  slides), when the terminal is smaller than 40×10, while an operation or
  prompt owns input, and when `[tui] reduced_motion = true` (or
  `PARCHMENT_REDUCED_MOTION=true`) is set. The reduced-motion alternative
  is the same immediate switch.

## Progress and notifications

- An operation that takes noticeable time, such as opening a large artifact,
  rendering, searching, saving, exporting a PDF, importing or exporting, or
  image processing, shows an activity indicator once it runs longer than
  about 200 ms. The indicator is a spinner with a label naming the work, such
  as `Exporting PDF…`, plus a cancel hint when the work can be cancelled. A
  progress bar or an `n/m` count appears when progress is known.
- The label, not the animation, conveys the state. Spinners have an ASCII
  fallback (`|/-\`), and the reduced-motion alternative is the static label.
  The indicator animates only while work is pending, and each frame redraws
  only the indicator, not artifact content.
- Progress appears in the status area or in the pane the work affects, such
  as the reader's loading indicator, without covering content. Input stays
  responsive except where an operation must own it, such as a pending save
  that offers `Esc` to cancel.
- When a user-initiated operation, such as save, PDF export, import or
  export, or an image edit, completes, a transient notification reports it.
  The notification doesn't take focus or input and dismisses itself after a
  few seconds. Background work, such as autosave, search, and chart preview
  refresh, shows its pending state and any actionable error, but no
  completion notice. Failures stay visible until replaced or dismissed and
  name the next step. Only a few notifications are visible at once.

## Text editors

- In the focused native editor, the cursor line has a subtle background and
  a focus bar in the left gutter, so the cursor is easy to find in long text.
- Highlights take precedence in this order: the active Find match, other Find
  matches, the selection, and the cursor line. Styling never changes text,
  wrapping, or alignment.
- An unfocused editor uses the unfocused border role and shows no blinking
  cursor.

## Markdown and media

Rendering never changes canonical Markdown. Reserved `parchment-*` blocks are
hidden, while ordinary code fences and user prose are shown. The outline and
in-document links are Document-only.

Text editors show embedded images as canonical Markdown links or
placeholders. Rendered views show images graphically, using the detected
terminal protocol or the documented ANSI fallback. The standalone PNG/JPEG
image screen fits the image to its content pane with the same protocols.
Pixel edits use numeric forms, not Markdown editing.

Document change review marks deleted and inserted text explicitly, including
in monochrome terminals. Spreadsheet chart previews use the terminal graphics
pipeline and fall back to a textual summary when graphics are unavailable or
the terminal is too small.

Documents and presentations edit embedded workbook sheets in the native
spreadsheet grid. The host keeps its cursor and state while the sheet is
open, and committing or cancelling returns to the host. Presentation
references in speaker notes remain notes, while slide-body chart references
render independently of the referenced sheet. Without terminal graphics,
embedded charts use the native spreadsheet chart renderer, so titles,
category labels, and legends remain readable text instead of downsampled
image pixels.

## CLI help

`parchment --help` and each command's help share the TUI's semantic roles and
read like a well-set reference page, in the spirit of Freeze and Pop:

```text
  Create and manage multi-page documents.

  USAGE

    parchment document <command> <file> [flags]

  COMMANDS
    create      Create a document
    print       Print or export a document as PDF
    export      Export to DOCX or ODT

  FLAGS
    -o --output   Destination file
       --force    Replace an existing destination

  EXAMPLES
    parchment document print report.md --format pdf -o report.pdf
```

- **Order.** A one-line description comes first, then usage, commands, flags
  grouped by purpose, and examples. Related flags sit together under a
  heading rather than in one alphabetical list.
- **Headings and spacing.** Section headings use the chrome role in bold.
  Blank lines separate sections, and content is indented under its heading.
- **Usage.** Usage lines sit in a shaded block. The program and command names
  are emphasized; placeholders and optional parts are muted.
- **Two columns.** Commands and flags align in a name column and a
  description column. Names use primary text and descriptions the muted
  role. Short and long flag forms share the name column, with short forms
  aligned beneath one another.
- **Inline code.** Commands, flags, file names, and environment variables
  mentioned in descriptions use the inline-code style, as Pop does for its
  environment variables. File extensions and values a user types are
  distinguishable from prose.
- **Examples.** Each command shows at least one realistic example using a
  user-named file path.
- **Width.** Descriptions wrap at the terminal width and continue in the
  description column; nothing relies on terminal truncation.
- **Plain output.** When output is not a terminal, or `NO_COLOR` is set, help
  is plain text with the same order, headings, alignment, and wording and no
  escape sequences, so scripts and AI agents can read it.

### Warnings and errors

Command-line warnings and errors are as carefully set as help, and every
command formats them the same way:

```text
  WARN  2 pending tracked changes were not exported.
        Review them with parchment document changes report.md

  ERROR report.pdf already exists.
        Run again with --force to replace it.
```

- A short bold badge, `WARN` in a warm caution color or `ERROR` in the error
  role, starts the message; the badge text alone carries the meaning in
  monochrome. The message is one plain sentence in primary text.
- A muted second line, aligned under the message, names the next step when
  there is one. Commands, flags, and paths use the inline-code style.
- Several warnings from one operation are listed together, one per item,
  rather than interleaved with other output. Usage errors are short and name
  the relevant `--help` command.
- Warnings and errors go to stderr, so stdout stays clean for pipes. When
  stderr isn't a terminal or `NO_COLOR` is set, they're plain text with the
  same wording, such as `warning: ...` and `error: ...`.

## Log output

The log file is plain text or JSON for tools; `parchment logs` presents the
same records for people, in the charmbracelet/log style:

```text
21:58:03 INFO  saved document           path=report.md duration=42ms
21:58:10 WARN  image fallback           protocol=halfblock reason="no graphics"
21:59:44 ERRO  PDF export failed        path=report.pdf err="disk full"
```

- **Columns.** Each record is one line: a muted time, a fixed-width level
  badge, the message in primary text, then attributes. Messages align in one
  column so a screenful reads down, not across.
- **Levels.** Level badges are short, bold, and colored by role: debug muted,
  info in the chrome role, warn in a warm caution color, and error in the
  error role. In monochrome, the badge text alone carries the level, and
  errors are bold.
- **Attributes.** Keys are muted and values are primary, as `key=value`.
  Durations, counts, and paths are easy to scan; an `err` value uses the error
  role. Long values wrap under the message column rather than running off
  the edge.
- **Grouping.** A blank line or muted rule separates sessions, labeled with
  the start time and Parchment version, so a single run is easy to find.
- **Plain output.** When output isn't a terminal or `NO_COLOR` is set,
  records keep the same columns and wording with no escape sequences.

## Visual verification

Message-driven regression tests and deterministic, ANSI-aware rendering tests
protect TUI behavior and appearance at representative terminal sizes,
including a small terminal. These tests control theme, color profile, cursor
blink, time, and fixture paths; assert screen dimensions and important styled
regions; and avoid shared mutable renderer state in parallel tests.

TUI changes come with before/after screenshots or reproducible recordings
using the same fixture, terminal dimensions, and theme. Interaction changes
show the interaction, not only a static screen. Golden-file changes are
reviewed deliberately, never accepted just to make tests pass. Approved
reference screenshots live alongside the rendering tests.
