---
id: TASK-19
title: Make piped CLI input and output consistent
status: To Do
assignee: []
created_date: '2026-12-25T04:58:30Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/User_Guide.md
priority: medium
type: feature
ordinal: 19000
workflow_history:
  - at: '2026-12-25T04:58:30Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Several create/edit commands accept stdin while others do not, and content-producing commands differ in stdout behavior. Scripts need predictable explicit-path semantics and consistent limits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add --body-file - to note create/edit and accept --csv-file - for spreadsheet create; keep equivalent input limits and enforce the 16 MiB artifact limit before writes
- [ ] #2 Read stdin only when '-' is explicitly given; destination paths remain explicit and overwrite protections remain in force
- [ ] #3 Audit content-producing commands for stdout defaults while binary formats still require output paths
- [ ] #4 Decide whether spreadsheet JSON input, --json show forms, and piped-content TUI drafts are in scope before implementing them
- [ ] #5 Test injected stdin, temporary HOME, and t.Chdir; document the resulting behavior
<!-- AC:END -->
