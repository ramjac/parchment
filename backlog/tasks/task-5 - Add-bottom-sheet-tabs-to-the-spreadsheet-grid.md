---
id: TASK-5
title: Add bottom sheet tabs to the spreadsheet grid
status: Done
assignee: []
created_date: '2026-12-25T04:58:21Z'
updated_date: '2026-12-25T21:59:53Z'
field_updated_at:
  status: '2026-12-25T21:59:53.008Z'
  content: '2026-12-25T21:59:38.763Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/spreadsheet.go
  - internal/tui/spreadsheet_charts.go
  - internal/tui/spreadsheet_tabs_test.go
  - internal/tui/spreadsheet_test.go
  - internal/tui/testdata/spreadsheet-grid.golden
  - internal/tui/testdata/spreadsheet-span.golden
  - internal/tui/testdata/spreadsheet-span-small.golden
  - internal/tui/testdata/spreadsheet-chart-grid.golden
  - internal/tui/testdata/spreadsheet-chart-grid-clipped.golden
  - internal/tui/testdata/spreadsheet-chart-form-before.golden
priority: medium
type: enhancement
ordinal: 5000
workflow_history:
  - at: '2026-12-25T04:58:21Z'
    status: To Do
  - at: '2026-12-25T21:24:48Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T21:59:38Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-25T21:59:53Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Sheets are already reachable by keyboard, but the grid does not expose them as visible tabs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Expose sheets using an existing suitable Bubbles component where practical
- [x] #2 Verify keyboard and mouse select the same sheet; long names and narrow terminals keep the active tab visible and hidden sheets reachable
- [x] #3 Verify switching with a buffered edit neither loses it nor writes the file; Find jumps and sheet deletion leave the correct tab active
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Evaluate Bubbles components (no tabs in v2; paginator/list unsuitable) and implement a bespoke bottom sheet-tab strip in spreadsheet view with overflow chevrons, windowing, and active-tab visibility.
2. Centralize sheet switching so Tab, mouse clicks, Find jumps, and sheet deletion agree on the active sheet; keep switching navigation-only (no save, buffered edits and undo preserved, editor focus keeps Tab/clicks).
3. Add tests for keyboard/mouse equivalence, long names/narrow widths, buffered edits, Find jumps, and deletion; update spreadsheet goldens and run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Bubbles v2 has no tabs component; paginator renders only dots/arabic page numbers and list is vertical, so neither exposes named bottom tabs with mouse hit-testing. Implemented a bespoke theme-styled tab strip in internal/tui/spreadsheet.go with a pure layout shared by rendering and mouse hit-testing, overflow chevrons that select the adjacent sheet, windowing that keeps the active tab visible, and name truncation. All sheet changes go through switchSheet; Find jumps and book/undo/redo paths sync the tab window. Verified with new spreadsheet_tabs_test.go tests plus regenerated spreadsheet goldens; ./scripts/check.sh passes (go test -race ./...).
<!-- SECTION:NOTES:END -->
