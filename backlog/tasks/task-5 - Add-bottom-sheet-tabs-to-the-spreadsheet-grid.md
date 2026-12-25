---
id: TASK-5
title: Add bottom sheet tabs to the spreadsheet grid
status: To Do
assignee: []
created_date: '2026-12-25T04:58:21Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 5000
workflow_history:
  - at: '2026-12-25T04:58:21Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Sheets are already reachable by keyboard, but the grid does not expose them as visible tabs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Expose sheets using an existing suitable Bubbles component where practical
- [ ] #2 Verify keyboard and mouse select the same sheet; long names and narrow terminals keep the active tab visible and hidden sheets reachable
- [ ] #3 Verify switching with a buffered edit neither loses it nor writes the file; Find jumps and sheet deletion leave the correct tab active
<!-- AC:END -->
