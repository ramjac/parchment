---
id: TASK-4
title: Make Find matches visibly track the active result
status: To Do
assignee: []
created_date: '2026-12-25T04:58:20Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: high
type: enhancement
ordinal: 4000
workflow_history:
  - at: '2026-12-25T04:58:21Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In Notes and Documents, several visible matches are not clearly distinguished, and jumps from rendered views can move focus away from Find. The shared prompt and matching conventions should remain consistent.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Highlight the active occurrence distinctly, including in monochrome, and keep it synchronized with the result counter through next/previous wraparound
- [ ] #2 Test multiple hits on one line and an offscreen hit in both directions, including dismissal and stale asynchronous results
- [ ] #3 Keep navigation among known matches from rescanning or restyling the whole artifact
- [ ] #4 Preserve the shared prompt and do not change Find behavior for other artifact types
<!-- AC:END -->
