---
id: TASK-1
title: Validate native macOS and Windows support
status: To Do
assignee: []
created_date: '2026-12-25T04:58:19Z'
updated_date: '2026-12-25T19:53:04Z'
field_updated_at:
  labels: '2026-12-25T19:53:04.509Z'
labels:
  - manual
milestone: m-0
dependencies: []
documentation:
  - AGENTS.md
priority: high
type: task
ordinal: 1000
workflow_history:
  - at: '2026-12-25T04:58:19Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cross-platform file handling, terminal behavior, and CI have compile coverage, but native macOS and Windows execution and interactive terminal validation remain open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Build and run tests natively on macOS and Windows, as well as Linux
- [ ] #2 Exercise paths, configuration, locking, atomic saves, recovery, history, terminal input/rendering, and clipboard behavior on each platform
- [ ] #3 Add macOS and Windows CI coverage and document supported environments and remaining limitations
<!-- AC:END -->
