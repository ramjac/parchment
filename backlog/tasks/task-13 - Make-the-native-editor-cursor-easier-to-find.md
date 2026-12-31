---
id: TASK-13
title: Make the native editor cursor easier to find
status: Done
assignee: []
created_date: '2026-12-25T04:58:26Z'
updated_date: '2026-12-26T15:45:51Z'
field_updated_at:
  status: '2026-12-26T15:45:51.240Z'
  content: '2026-12-26T15:45:38.395Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/editor/editor.go
  - internal/tui/editor/cursor_line_test.go
  - internal/tui/editor/editor_test.go
  - internal/tui/theme/theme.go
  - internal/tui/model_test.go
  - internal/tui/mouse_cursor_test.go
  - internal/tui/documents_test.go
  - internal/tui/golden_test.go
  - internal/tui/testdata/note-editor.golden
  - internal/tui/testdata/note-discard-confirmation.golden
  - internal/tui/testdata/document-image-editor.golden
priority: medium
type: enhancement
ordinal: 13000
workflow_history:
  - at: '2026-12-25T04:58:26Z'
    status: To Do
  - at: '2026-12-26T15:09:15Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T15:45:38Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-26T15:45:51Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The native editor needs a cursor-line background and gutter focus bar without obscuring selections or Find matches or making rendering scale with the whole buffer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Add cursor-line and gutter focus styling in internal/tui/editor
- [x] #2 Test precedence with Find matches and selections
- [x] #3 Benchmark BenchmarkGuideNoteEditor and confirm View cost remains proportional to visible rows
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Baseline BenchmarkGuideNoteEditor View timings before change.
2. Add CursorLineStyle/FocusBarStyle (editor fields, defaults, SetTheme via new theme roles CursorLine/FocusBar); gutter width 2 inside the width budget (textWidth, pointFromVisual offset).
3. View: prepend gutter, overlay 5 cursor-line background below active/other Find matches and selection; empty cursor line gets a padded background space. Only when focused.
4. Tests: cursor-line + gutter, unfocused, precedence vs Find (active/other) and selection; update two wrap tests for gutter width.
5. Re-run benchmark, compare View cost vs visible rows; run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented: focused-only 2-column gutter inside the width budget (textWidth, pointFromVisual offset), FocusBarStyle bar on the cursor line, CursorLineStyle background as overlay 5 below active/other Find matches and selection (markdown foreground preserved), empty cursor line padded with cursor-line background. New semantic theme roles CursorLine/FocusBar in internal/tui/theme. Tests: internal/tui/editor/cursor_line_test.go (gutter, unfocused, Find/selection precedence, active-over-selection, empty line, SetTheme); updated wrap/mouse/pane/golden tests for gutter width; goldens regenerated and inspected (gutter-only diffs). Benchmark (count=3 medians, before -> after): View 80x24 Start 246->210us, Middle 442->342us, End 336->290us; 120x40 Start 441->365us, Middle 671->594us, End 543->561us; allocs/op up slightly (+5..+44). Cost remains proportional to viewport rows, not buffer size. ./scripts/check.sh passes. Human still to check: appearance of the focus bar and cursor-line background in a real terminal at 80x24 and 120x40 (goldens cover ANSI output, not perceived subtlety).
<!-- SECTION:NOTES:END -->
