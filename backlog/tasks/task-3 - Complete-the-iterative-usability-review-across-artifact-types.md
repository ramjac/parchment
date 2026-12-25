---
id: TASK-3
title: Complete the iterative usability review across artifact types
status: To Do
assignee: []
created_date: '2026-12-25T04:58:20Z'
updated_date: '2026-12-25T19:53:04Z'
field_updated_at:
  labels: '2026-12-25T19:53:04.859Z'
labels:
  - manual
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: high
type: task
ordinal: 3000
workflow_history:
  - at: '2026-12-25T04:58:20Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The TUI is usable but needs focused polish based on real interaction rather than speculative redesign. Review notes, documents, spreadsheets, presentations, and images separately, then check cross-screen consistency.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Try representative open, navigation, edit, save, find, recovery, and exit workflows for each applicable artifact type and record concrete friction with visual evidence
- [ ] #2 Reproduce reported workflows and propose focused changes with keyboard, mouse, small-terminal, focus, feedback, and color-profile considerations
- [ ] #3 Agree on the 1.0 changes before implementation and defer lower-priority or new capabilities
- [ ] #4 Implement agreed changes with regression tests and before/after visual evidence while preserving editing, recovery, and accessibility behavior
- [ ] #5 Repeat the workflows in a real terminal and record unresolved or explicitly deferred issues
- [ ] #6 Review consistency across all artifact types after their individual reviews
<!-- AC:END -->
