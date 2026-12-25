---
id: TASK-7
title: Add Edit and Preview tabs to Notes and Presentations
status: To Do
assignee: []
created_date: '2026-12-25T04:58:22Z'
updated_date: '2026-12-25T05:00:12Z'
field_updated_at:
  content: '2026-12-25T05:00:12.484Z'
labels: []
milestone: m-0
dependencies:
  - TASK-6
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 7000
workflow_history:
  - at: '2026-12-25T04:58:23Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Notes and Presentations should share the Edit/Preview interaction established for Documents while preserving each artifact's home view and unsaved state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Ship Notes first, switching between the editor and existing Markdown preview
- [ ] #2 Keep Presentations' slide view as Preview and source editor as Edit; recovered drafts open in Edit and tab switches retain unsaved edits
- [ ] #3 Route Presentation q through shared Close confirmation
- [ ] #4 Demonstrate keyboard and mouse switching with unsaved edits and non-default cursor/slide position, including narrow terminals
- [ ] #5 Verify normal open, save, and exit paths and review visual evidence before starting Presentation work
<!-- AC:END -->
