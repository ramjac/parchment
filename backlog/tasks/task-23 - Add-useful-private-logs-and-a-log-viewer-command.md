---
id: TASK-23
title: Add useful private logs and a log viewer command
status: To Do
assignee: []
created_date: '2026-12-25T04:58:33Z'
updated_date: '2026-12-25T04:59:26Z'
field_updated_at:
  content: '2026-12-25T04:59:26.719Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/User_Guide.md
  - docs/TUI_Design.md
decisions:
  - decision-2
priority: low
type: feature
ordinal: 23000
workflow_history:
  - at: '2026-12-25T04:58:34Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logging is configured but currently produces no records. Add structured, useful events and a readable command without leaking artifact content or slowing editing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Record version/command and relevant open/save/recovery/history/import/export/rendering/capability/failure events with durations and consistent levels
- [ ] #2 Keep logs plain text or JSON with no terminal escapes, never log artifact content, clipboard text, or typed input, and retain 5 MiB rotation
- [ ] #3 Add parchment logs to render parsed records, follow new records, and filter by level, operation, and time; output plain text off-terminal or with NO_COLOR
- [ ] #4 Test operations, privacy, both formats, rotation, and plain output; document command and level policy
- [ ] #5 Keep logs out of the TUI; use the CLI, pager, Glow, or an editor to read them
<!-- AC:END -->
