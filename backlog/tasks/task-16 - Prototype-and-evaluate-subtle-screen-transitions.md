---
id: TASK-16
title: Prototype and evaluate subtle screen transitions
status: To Do
assignee: []
created_date: '2026-12-25T04:58:28Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: low
type: spike
ordinal: 16000
workflow_history:
  - at: '2026-12-25T04:58:28Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Reader, editor, and preview switches currently redraw immediately. Explore a focused transition without assuming animation is always useful; Parchment already uses Harmonica for slide transitions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Identify candidate transitions and prototype one while preserving focus, cursor, selection, and view state
- [ ] #2 Keep input responsive and handle resize, rapid navigation, graphics, and small terminals safely; assess reduced-motion or immediate alternatives
- [ ] #3 Review recordings and real-terminal behavior together and agree where transitions help and whether animation controls are needed
- [ ] #4 Implement only agreed changes with deterministic completion, cancellation, and state-preservation tests; keep immediate switching where animation harms usability
<!-- AC:END -->
