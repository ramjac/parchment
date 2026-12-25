---
id: TASK-17
title: Bound the Presentation image render cache
status: To Do
assignee: []
created_date: '2026-12-25T04:58:28Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - AGENTS.md
priority: high
type: task
ordinal: 17000
workflow_history:
  - at: '2026-12-25T04:58:29Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Before 1.0, the presentation imageRenderCache must have an explicit safe bound; unlike broader media optimization, this is a resource-safety gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Bound presentation imageRenderCache and enforce the bound during rendering
- [ ] #2 Verify rendered output remains correct and oversized/resource-heavy artifacts fail cleanly
<!-- AC:END -->
