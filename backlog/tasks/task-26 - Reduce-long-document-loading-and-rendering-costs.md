---
id: TASK-26
title: Reduce long-document loading and rendering costs
status: To Do
assignee: []
created_date: '2026-12-25T04:58:36Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
  - docs/Technical_Guide.md
priority: medium
type: spike
ordinal: 26000
workflow_history:
  - at: '2026-12-25T04:58:36Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The reader now has progressive rendering and bounded windows, but initial loading still retains a complete render and several parsing/expansion/evaluation/image paths remain unbounded or non-cancellable. Further design should be driven by saved workloads.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Measure file I/O, indexing, layout, rendering, time to first usable view, CPU, peak RSS, allocations, navigation, search, and resize across the novel and smaller fixtures at multiple terminal sizes
- [ ] #2 Evaluate incremental/on-demand parsing and rendering, bounded caching/prefetch, and cancellation without assuming a design
- [ ] #3 Preserve canonical Markdown, outline, slugs, anchors, links, search, media/charts, distant navigation, reflow position, and external-edit behavior
- [ ] #4 Verify rendering boundaries and cross-boundary Markdown/reference behavior
- [ ] #5 Record repeatable results and trade-offs against docs/Performance_Baselines.md before choosing targets or implementation
<!-- AC:END -->
