---
id: TASK-7
title: Add Edit and Preview tabs to Notes and Presentations
status: Done
assignee: []
created_date: '2026-12-25T04:58:22Z'
updated_date: '2026-12-26T01:10:19Z'
field_updated_at:
  status: '2026-12-26T01:10:19.511Z'
  content: '2026-12-26T01:09:58.267Z'
labels: []
milestone: m-0
dependencies:
  - TASK-6
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/tabs.go
  - internal/tui/note_tabs_test.go
  - internal/tui/presentation_tabs_test.go
  - internal/tui/model.go
  - internal/tui/note_editor.go
  - internal/tui/presentation.go
  - internal/tui/model_test.go
  - internal/tui/presentation_test.go
  - internal/tui/presentation_saved_state_test.go
  - docs/User_Guide.md
  - .github/copilot-instructions.md
priority: medium
type: enhancement
ordinal: 7000
workflow_history:
  - at: '2026-12-25T04:58:23Z'
    status: To Do
  - at: '2026-12-26T00:18:11Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T00:41:00Z'
    checked: {ac: [1]}
  - at: '2026-12-26T01:09:58Z'
    checked: {ac: [2, 3, 4, 5]}
  - at: '2026-12-26T01:10:19Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Notes and Presentations should share the Edit/Preview interaction established for Documents while preserving each artifact's home view and unsaved state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ship Notes first, switching between the editor and existing Markdown preview
- [x] #2 Keep Presentations' slide view as Preview and source editor as Edit; recovered drafts open in Edit and tab switches retain unsaved edits
- [x] #3 Route Presentation q through shared Close confirmation
- [x] #4 Demonstrate keyboard and mouse switching with unsaved edits and non-default cursor/slide position, including narrow terminals
- [x] #5 Verify normal open, save, and exit paths and review visual evidence before starting Presentation work
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Notes first: shared Edit/Preview tab helper (header label + hit test), header tabs on note view, F5/esc/q/ctrl+c semantics (q/ctrl+c via requestClose from either tab), header mouse clicks; tests + goldens, verify open/save/exit paths
2. Presentations: tab switch preserves editor buffer/cursor/workbook/autosave (enterEdit/switchToPreview/toggleTab, editLoaded gate for dirty), F5 + header mouse, e/double-click restore, Esc=home tab switch, q/esc/ctrl+c via requestClose, block saved-file actions (history/font/reload) while retained edits dirty; recovered drafts already open in Edit via restoreDraft
3. Tests: keyboard+mouse switching with unsaved edits and non-default cursor/slide, narrow terminals (40x10), normal open/save/exit; regenerate goldens and inspect diffs; update User Guide/AGENTS if needed; run ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Notes shipped first: shared tabs helper (internal/tui/tabs.go), header Edit/Preview tabs on note view, F5/Esc tab switch preserving editor state, q/ctrl+c via requestClose from either tab, header mouse clicks. Goldens regenerated and inspected: only header/shortcut rows change, current tab bracketed. Full internal/tui suite passes. Visual evidence for AC5 reviewed via golden diffs before Presentation work.

Presentations: enterEdit/switchToPreview/toggleTab preserve editor buffer, cursor, workbook and recovery state (editLoaded gate); F5 and header-tab mouse switching; Esc=home tab switch, q/esc/ctrl+c via requestClose; saved-file actions blocked while retained edits dirty. Goldens regenerated and inspected (header/help rows only). ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->
