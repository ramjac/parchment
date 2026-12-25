---
id: TASK-12
title: Reduce hidden and modal interactions
status: To Do
assignee: []
created_date: '2026-12-25T04:58:25Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: spike
ordinal: 12000
workflow_history:
  - at: '2026-12-25T04:58:26Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Several actions depend on hidden modes, single-letter commands, or multi-key sequences. The alternatives should be agreed before implementation and existing shortcuts must not disappear without agreement.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Inventory spreadsheet multi-key and selection commands, Document reader actions and break codes, and Presentation navigation letters
- [ ] #2 Propose visible alternatives such as menus, toolbar buttons, or labeled choices, and identify pending states that need on-screen continuations
- [ ] #3 Reach agreement before implementation and retain existing shortcuts unless their removal is explicitly agreed
<!-- AC:END -->
