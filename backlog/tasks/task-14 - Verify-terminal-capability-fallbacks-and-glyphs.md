---
id: TASK-14
title: Verify terminal capability fallbacks and glyphs
status: To Do
assignee: []
created_date: '2026-12-25T04:58:27Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: task
ordinal: 14000
workflow_history:
  - at: '2026-12-25T04:58:27Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Non-ASCII glyphs and terminal protocols need deliberate fallbacks across capable, basic, and multiplexed terminals.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Audit non-ASCII glyphs in internal/tui and add ASCII-profile fallbacks
- [ ] #2 Reuse terminalColorProfile and termimg.DetectProtocol instead of adding terminal queries; use glyph catalogs only as lookup aids, not dependencies
- [ ] #3 Record a short manual check in a capable terminal, a basic terminal, and tmux, covering graphics, keyboard, and color behavior
<!-- AC:END -->
