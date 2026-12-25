---
id: TASK-24
title: Add a TUI settings and theme screen
status: To Do
assignee: []
created_date: '2026-12-25T04:58:34Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/TUI_Design.md
  - docs/Technical_Guide.md
priority: low
type: feature
ordinal: 24000
workflow_history:
  - at: '2026-12-25T04:58:34Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Parchment already has a versioned TOML configuration but no native screen to preview and edit it. The initial entry point and theme set need agreement.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Provide a screen for built-in themes with live previews of headings, links, selection, errors, Find matches, and chrome, plus selected settings
- [ ] #2 Write the existing versioned TOML configuration atomically, preserve unmanaged keys and comments where supported, and explain environment overrides
- [ ] #3 Agree on how to open the screen and which built-in themes to include
<!-- AC:END -->
