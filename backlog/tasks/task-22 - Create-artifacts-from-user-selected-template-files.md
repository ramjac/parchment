---
id: TASK-22
title: Create artifacts from user-selected template files
status: To Do
assignee: []
created_date: '2026-12-25T04:58:32Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/Technical_Guide.md
priority: low
type: feature
ordinal: 22000
workflow_history:
  - at: '2026-12-25T04:58:33Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Users should be able to start artifacts from ordinary template files they choose, without a managed template library or templates directory in application state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Support creation from an explicitly selected template file, such as a --template flag
- [ ] #2 Keep templates as ordinary user-named files and do not add a library or ~/.parchment/templates directory
- [ ] #3 Agree on copied content, token substitution, and TUI template selection before implementing those behaviors
<!-- AC:END -->
