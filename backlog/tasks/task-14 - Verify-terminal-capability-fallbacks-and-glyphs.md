---
id: TASK-14
title: Verify terminal capability fallbacks and glyphs
status: To Do
assignee: []
created_date: '2026-12-25T04:58:27Z'
updated_date: '2026-12-31T23:35:16Z'
field_updated_at:
  status: '2026-12-31T23:19:49.112Z'
  content: '2026-12-31T23:35:16.718Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/glyphs.go
  - internal/tui/glyphs_test.go
  - internal/tui/frame.go
  - internal/tui/activity.go
  - internal/tui/help.go
  - internal/tui/controls.go
  - internal/tui/tabs.go
  - internal/tui/theme/theme.go
  - internal/tui/editor/editor.go
  - internal/tui/termimg/termimg.go
  - internal/tui/spreadsheet.go
  - internal/tui/documents.go
  - internal/tui/presentation.go
  - internal/tui/model.go
priority: medium
type: task
ordinal: 14000
workflow_history:
  - at: '2026-12-25T04:58:27Z'
    status: To Do
  - at: '2026-12-26T15:45:59Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T16:16:33Z'
    checked: {ac: [1, 2]}
  - at: '2026-12-31T23:19:39Z'
    unchecked: {ac: [1, 2]}
  - at: '2026-12-31T23:19:49Z'
    from: In Progress
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Non-ASCII glyphs and terminal protocols need deliberate fallbacks across capable, basic, and multiplexed terminals.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Audit non-ASCII glyphs in internal/tui and add ASCII-profile fallbacks
- [ ] #2 Reuse terminalColorProfile and termimg.DetectProtocol instead of adding terminal queries; use glyph catalogs only as lookup aids, not dependencies
- [ ] #3 Record a short manual check in a capable terminal, a basic terminal, and tmux, covering graphics, keyboard, and color behavior
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Glyph fix (redo):
1. Fix the fallback decision: asciiProfile() must cover NoTTY as well as Ascii, and glyph fallback must not be driven by NO_COLOR (color and glyph capability are separate). Add an injectable detection seam so tests exercise real env combinations instead of forcing TrueColor.
2. Complete the audit: route every remaining raw non-ASCII chrome literal through the glyph catalog (help state lines, reader/status strings, tab help, saved/status text, editor toolbar labels, activity labels); add a test/grep guard so no new raw glyph literal lands outside the catalog.
3. Add detection-matrix tests: TERM=xterm-256color, COLORTERM=truecolor, NO_COLOR=1, TERM=dumb and non-TTY each produce the expected glyph or ASCII output for frame, controls, help and theme prefixes.
4. Do the manual check (AC3) on a capable terminal (Kitty/Ghostty/iTerm2), a basic terminal (TERM=xterm) and tmux, recording graphics, keyboard and color results on this task.
5. Land after TASK-10 (glyph implementation); re-check acceptance criteria only with that evidence.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Audit: 31 distinct non-ASCII glyphs / 227 occurrences in internal/tui (excluding tests). Added internal/tui/glyphs.go: glyphText/ellipsis/focusMarker/asciiProgressBar keyed solely on terminalColorProfile==Ascii; applied at frame, activity, help, controls, tabs, status lines, headers, outlines, toolbar, charts, spreadsheet grid/tabs, theme markdown prefixes (ResolveASCII), and editor focus bar. User content is not transliterated (only known chrome glyphs).

Capability reuse: no terminal queries added. termimg.DetectProtocol gains env-only Ghostty->Kitty and TMUX->ProtocolNone guards; keyboard already sends Kitty/modifyOtherKeys unconditionally and normalizes both. Graphics fallback (half-blocks/text summaries) and color profiles were already in place.

Manual check still needed by a human (AC3, left unchecked): 1) Capable terminal (Kitty/WezTerm/Ghostty/iTerm2, TrueColor): open a document with embedded image and a presentation slide; confirm graphics protocol, Shift+Enter/Alt+Enter, Ctrl+Shift+Z, truecolor chrome. 2) Basic terminal (TERM=xterm, 16 colors or TERM=dumb): confirm ASCII borders/markers, no tofu boxes, half-block or textual image fallback, keyboard navigation works. 3) tmux (TERM=tmux-256color, TMUX set): confirm half-block fallback (no Kitty escape garbage), ASCII/256-color presentation, first screen appears without waiting.

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.

Diagnosis (2026-12-31): this task only added a passthrough fallback (glyphText is a no-op unless profile==Ascii) and added no glyphs; the fallback keyed solely on colorprofile.Ascii misses NoTTY and conflates NO_COLOR with glyph capability. Glyphs exist in code/goldens but may be transliterated away before display.
<!-- SECTION:NOTES:END -->

## Comments

<!-- COMMENTS:BEGIN -->
created: 2026-12-31T23:19:49Z

---

Returned to To Do: Glyphs are not present in testing. All acceptance criteria unchecked; the glyph fallback work does not show glyphs in use.

---
<!-- COMMENTS:END -->
