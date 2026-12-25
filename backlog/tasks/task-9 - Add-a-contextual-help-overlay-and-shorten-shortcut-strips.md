---
id: TASK-9
title: Add a contextual help overlay and shorten shortcut strips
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
ordinal: 9000
workflow_history:
  - at: '2026-12-25T04:58:24Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Shortcut strips truncate at ordinary widths and the spreadsheet grid lists about twenty actions. Screens need an accessible, consistent way to discover contextual bindings.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Keep one concise strip under the header with common actions and an F1 help hint; show the overlay on F1 and on ? only where it cannot be typed as content
- [ ] #2 Define each converted screen's bindings once and derive dispatch, strip, and overlay from them; evaluate bubbles/key and bubbles/help
- [ ] #3 Test all handled bindings appear, F1 never inserts text, closing restores state, and the overlay scrolls on small terminals
- [ ] #4 Treat clickable help entries as a follow-up rather than a prerequisite
<!-- AC:END -->
