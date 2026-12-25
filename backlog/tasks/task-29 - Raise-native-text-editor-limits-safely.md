---
id: TASK-29
title: Raise native text editor limits safely
status: To Do
assignee: []
created_date: '2026-12-25T04:58:38Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
  - docs/Technical_Guide.md
priority: high
type: spike
ordinal: 29000
workflow_history:
  - at: '2026-12-25T04:58:38Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The shared editor's 1,000,000-byte/10,000-line limits protect against whole-buffer costs in undo, insertion checks, dirty detection, recovery, and save. Remove or bound those costs before raising limits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Evaluate change-based undo/redo with cursor/selection restoration, line-ending preservation, redo clearing, and bounded history
- [ ] #2 Make insertion size checks and unsaved-change detection proportional to changes while remaining correct after undo to the saved revision
- [ ] #3 Measure whether the line-of-runes buffer should change without altering native visual-selection behavior
- [ ] #4 Measure and improve whole-text recovery, save, find, preview, and history paths as justified; bound memory and define limits once across notes/documents/presentations
- [ ] #5 Add near/over-limit workloads including the plain-text novel and measure open, edits across the buffer, undo/redo, find, preview, autosave, save, CPU, RSS, and allocations
- [ ] #6 Verify canonical text, encoding, and line endings round-trip and oversized input is refused without source alteration; record results before selecting limits
<!-- AC:END -->
