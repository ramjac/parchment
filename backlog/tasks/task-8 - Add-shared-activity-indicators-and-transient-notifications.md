---
id: TASK-8
title: Add shared activity indicators and transient notifications
status: To Do
assignee: []
created_date: '2026-12-25T04:58:23Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 8000
workflow_history:
  - at: '2026-12-25T04:58:23Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Long operations show static status text, and successful operations have no transient notification. Use one shared component rather than duplicating feedback across screens.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Inventory long-running typed-result operations, including open, save, PDF export, reader render/search, chart previews, and image processing
- [ ] #2 Evaluate bubbles/spinner and bubbles/progress before implementing a shared indicator and notification component
- [ ] #3 Test fast work, idle ticks, cancellation hints, self-dismissing successes, and persistent failures with explicit tick messages and controlled time
- [ ] #4 Replace existing success status messages rather than duplicate them, and update status assertions without deleting coverage
<!-- AC:END -->
