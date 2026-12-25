---
id: TASK-13
title: Make the native editor cursor easier to find
status: To Do
assignee: []
created_date: '2026-12-25T04:58:26Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 13000
workflow_history:
  - at: '2026-12-25T04:58:26Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The native editor needs a cursor-line background and gutter focus bar without obscuring selections or Find matches or making rendering scale with the whole buffer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add cursor-line and gutter focus styling in internal/tui/editor
- [ ] #2 Test precedence with Find matches and selections
- [ ] #3 Benchmark BenchmarkGuideNoteEditor and confirm View cost remains proportional to visible rows
<!-- AC:END -->
