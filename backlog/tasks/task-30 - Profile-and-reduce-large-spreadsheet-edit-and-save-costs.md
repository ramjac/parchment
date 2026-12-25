---
id: TASK-30
title: Profile and reduce large-spreadsheet edit and save costs
status: To Do
assignee: []
created_date: '2026-12-25T04:58:39Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
priority: medium
type: spike
ordinal: 30000
workflow_history:
  - at: '2026-12-25T04:58:39Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Scalar formula spill discovery and aggregate evaluation improved the mortgage-budget workload, but active-sheet recalculation still re-evaluates broadly and save still clones or re-encodes workbook data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Profile recalculation, rendering, serialization, history, and atomic persistence separately
- [ ] #2 Evaluate dependent-only recalculation and reducing unnecessary workbook copies/re-encoding
- [ ] #3 Preserve formula results, cross-sheet references, span semantics, cycle/depth errors, undo/redo, persistent history, and canonical files
- [ ] #4 Measure scrolling separately from sheet switching and verify against independently calculated mortgage and budget values
<!-- AC:END -->
