---
id: TASK-9
title: Add a contextual help overlay and shorten shortcut strips
status: Done
assignee: []
created_date: '2026-12-25T04:58:24Z'
updated_date: '2026-12-26T04:10:05Z'
field_updated_at:
  status: '2026-12-26T04:10:05.481Z'
  content: '2026-12-26T04:09:45.943Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/help.go
  - internal/tui/help_test.go
  - internal/tui/note_help.go
  - internal/tui/spreadsheet_help.go
  - internal/tui/presentation_help.go
  - internal/tui/image_help.go
  - internal/tui/documents_help.go
priority: medium
type: enhancement
ordinal: 9000
workflow_history:
  - at: '2026-12-25T04:58:24Z'
    status: To Do
  - at: '2026-12-26T03:04:14Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T04:09:45Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-26T04:10:05Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Shortcut strips truncate at ordinary widths and the spreadsheet grid lists about twenty actions. Screens need an accessible, consistent way to discover contextual bindings.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Keep one concise strip under the header with common actions and an F1 help hint; show the overlay on F1 and on ? only where it cannot be typed as content
- [x] #2 Define each converted screen's bindings once and derive dispatch, strip, and overlay from them; evaluate bubbles/key and bubbles/help
- [x] #3 Test all handled bindings appear, F1 never inserts text, closing restores state, and the overlay scrolls on small terminals
- [x] #4 Treat clickable help entries as a follow-up rather than a prerequisite
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add help.go: single-source helpBinding definitions (bubbles/key), strip via bubbles/help ShortHelpView, custom scrollable overlay, F1/? interception state.
2. Convert Note (edit/preview), Spreadsheet (browse/edit), Presentation (browse/edit), Image (browse/form/confirm), Documents (editor/reader/pages/changes) dispatch + strips to those definitions.
3. Add help_test.go covering all converted bindings appear in overlay, F1 never inserts, closing restores state, small-terminal scrolling, ? typing rules.
4. Regenerate affected goldens, run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented single-source helpBinding definitions (bubbles/key) for Note, Spreadsheet, Presentation, Image and Document (editor/reader/pages/changes); strips via bubbles/help ShortHelpView, overlay custom scrollable (FullHelpView drops columns and cannot scroll, so not used for overlay). F1 everywhere in converted screens, ? only in non-typing contexts. Goldens regenerated: each changed exactly one strip line. Visual evidence: overlay layout judged only via model tests in this unattended run; capture a terminal screenshot of F1 overlay on a small terminal for human review.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added single-source helpBinding definitions (bubbles/key) for Note, Spreadsheet, Presentation, Image and Document editor/reader/pages/changes; strips derived via bubbles/help ShortHelpView with F1 hint, dispatch via matchHelpID on the same definitions, and a custom scrollable overlay (bubbles/help FullHelpView drops columns and cannot scroll). F1 opens help in all converted screens without inserting text; ? opens only in non-typing contexts. Tests: help_test.go covers every binding appearing in its overlay, F1 non-insertion, ? typing rules, state restoration, and 40x10 scrolling; goldens regenerated with one strip line changed each. ./scripts/check.sh passes (gofmt, vet, build, go test -race ./...). Clickable help entries intentionally left as follow-up (AC4). Visual screenshot of overlay on a real terminal still needs human capture.
<!-- SECTION:FINAL_SUMMARY:END -->
