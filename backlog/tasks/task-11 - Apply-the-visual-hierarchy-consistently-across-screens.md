---
id: TASK-11
title: Apply the visual hierarchy consistently across screens
status: To Do
assignee: []
created_date: '2026-12-25T04:58:25Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 11000
workflow_history:
  - at: '2026-12-25T04:58:25Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Frames, selection markers, pane focus, text, and key hints currently lack a shared hierarchy. A shared border helper and theme roles should make screens consistent without losing artifact-specific context.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Apply the visual hierarchy and frame-title/counter contracts with a shared border helper
- [ ] #2 Move artifact names and positions into frame borders and remove duplicate header/status labels
- [ ] #3 Use shared theme roles rather than local colors
- [ ] #4 Work one artifact type at a time, review golden changes intentionally, and check light/dark themes and every color profile
<!-- AC:END -->
