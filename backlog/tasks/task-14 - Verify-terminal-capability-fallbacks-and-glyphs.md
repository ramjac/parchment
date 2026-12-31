---
id: TASK-14
title: Verify terminal capability fallbacks and glyphs
status: To Do
assignee: []
created_date: '2026-12-25T04:58:27Z'
updated_date: '2026-12-31T23:19:49Z'
field_updated_at:
  status: '2026-12-31T23:19:49.112Z'
  content: '2026-12-31T23:19:49.112Z'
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
1. Audit non-ASCII glyphs in internal/tui (31 distinct, 227 occurrences); add internal/tui/glyphs.go central ASCII catalog keyed on terminalColorProfile==Ascii
2. Apply glyphText/ellipsis/focus-marker at rendering boundaries: frame, activity, help, controls, tabs, status lines, headers, outlines, charts, spreadsheet grid, theme markdown prefixes, editor focus bar
3. Reuse terminalColorProfile and termimg.DetectProtocol only: add Ghostty (Kitty graphics) and TMUX->ProtocolNone env guards, no terminal queries, no new dependencies
4. Add tests for glyph mapping, Ascii frame/help/activity, theme ASCII prefixes, DetectProtocol ghostty/tmux; run go test and ./scripts/check.sh
5. Record manual-check checklist in task notes (capable/basic/tmux) as human-verification item; leave AC3 unchecked until a human runs it
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Audit: 31 distinct non-ASCII glyphs / 227 occurrences in internal/tui (excluding tests). Added internal/tui/glyphs.go: glyphText/ellipsis/focusMarker/asciiProgressBar keyed solely on terminalColorProfile==Ascii; applied at frame, activity, help, controls, tabs, status lines, headers, outlines, toolbar, charts, spreadsheet grid/tabs, theme markdown prefixes (ResolveASCII), and editor focus bar. User content is not transliterated (only known chrome glyphs).

Capability reuse: no terminal queries added. termimg.DetectProtocol gains env-only Ghostty->Kitty and TMUX->ProtocolNone guards; keyboard already sends Kitty/modifyOtherKeys unconditionally and normalizes both. Graphics fallback (half-blocks/text summaries) and color profiles were already in place.

Manual check still needed by a human (AC3, left unchecked): 1) Capable terminal (Kitty/WezTerm/Ghostty/iTerm2, TrueColor): open a document with embedded image and a presentation slide; confirm graphics protocol, Shift+Enter/Alt+Enter, Ctrl+Shift+Z, truecolor chrome. 2) Basic terminal (TERM=xterm, 16 colors or TERM=dumb): confirm ASCII borders/markers, no tofu boxes, half-block or textual image fallback, keyboard navigation works. 3) tmux (TERM=tmux-256color, TMUX set): confirm half-block fallback (no Kitty escape garbage), ASCII/256-color presentation, first screen appears without waiting.

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.
<!-- SECTION:NOTES:END -->

## Comments

<!-- COMMENTS:BEGIN -->
created: 2026-12-31T23:19:49Z

---

Returned to To Do: Glyphs are not present in testing. All acceptance criteria unchecked; the glyph fallback work does not show glyphs in use.

---
<!-- COMMENTS:END -->
