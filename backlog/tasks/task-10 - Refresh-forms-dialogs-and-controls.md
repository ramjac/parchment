---
id: TASK-10
title: Refresh forms, dialogs, and controls
status: To Do
assignee: []
created_date: '2026-12-25T04:58:24Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 10000
workflow_history:
  - at: '2026-12-25T04:58:24Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Existing forms and prompts rely on cycled text values and typed codes. Apply the controls contract while preserving familiar accelerators where useful.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Apply the contract to spreadsheet chart type, Document Break, page setup and toolbar controls, PDF path prompts, image crop/resize, and discard/overwrite/recovery confirmations
- [ ] #2 Replace typed codes and cycled values with visible choices while retaining existing codes as optional accelerators
- [ ] #3 Provide before/after evidence for each form, including validation errors and a narrow terminal
- [ ] #4 Test mouse hit areas against the controls' drawn extents
<!-- AC:END -->
