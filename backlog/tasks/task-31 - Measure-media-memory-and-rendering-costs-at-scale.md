---
id: TASK-31
title: Measure media memory and rendering costs at scale
status: To Do
assignee: []
created_date: '2026-12-25T04:58:40Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
priority: medium
type: spike
ordinal: 31000
workflow_history:
  - at: '2026-12-25T04:58:40Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Current image limits and lazy decoding provide some protection, but existing process RSS measurements include fixture setup and do not isolate retained application memory.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Measure peak and retained RSS in a fresh process while paging through image-heavy documents and presentations, including ANSI half-block and practical Kitty/Sixel/iTerm2 output
- [ ] #2 Examine decode, scaling, protocol encoding, cache retention/eviction, and images near the per-artifact encoded-size limit
- [ ] #3 Use measurements to guide bounded caches and resource-safe behavior; keep the presentation image-render cache bound as a separate 1.0 task
<!-- AC:END -->
