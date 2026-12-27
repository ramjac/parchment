---
id: TASK-23
title: Add useful private logs and a log viewer command
status: Done
assignee: []
created_date: '2026-12-25T04:58:33Z'
updated_date: '2026-12-26T20:07:56Z'
field_updated_at:
  status: '2026-12-26T20:07:56.916Z'
  content: '2026-12-26T20:07:42.720Z'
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
  - at: '2026-12-26T19:32:14Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T20:07:42Z'
    checked: {ac: [1, 2, 3, 4, 5]}
  - at: '2026-12-26T20:07:56Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logging is configured but currently produces no records. Add structured, useful events and a readable command without leaking artifact content or slowing editing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Record version/command and relevant open/save/recovery/history/import/export/rendering/capability/failure events with durations and consistent levels
- [x] #2 Keep logs plain text or JSON with no terminal escapes, never log artifact content, clipboard text, or typed input, and retain 5 MiB rotation
- [x] #3 Add parchment logs to render parsed records, follow new records, and filter by level, operation, and time; output plain text off-terminal or with NO_COLOR
- [x] #4 Test operations, privacy, both formats, rotation, and plain output; document command and level policy
- [x] #5 Keep logs out of the TUI; use the CLI, pager, Glow, or an editor to read them
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Extend internal/logging: rotation constant, validated Setup, sanitized Event helper with durations/levels, Record parsing (text+JSON), filters, ReadFrom for follow, plain/colored formatting.
2. Instrument filerepo open/save/recovery/history/export/convert/image ops via slog.Default (basename only, no content); wrap CLI RunE for command/version/duration/failure and startup/capability events.
3. Add parchment logs command (level/operation/since/until filters, --follow, text/json output, plain off-terminal or NO_COLOR, no openStore side effects) and register in help/examples.
4. Tests: logging parse/filter/format/rotation/privacy, CLI logs end-to-end + follow, operation logging after note create/edit/history. Document command and level policy in User Guide.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented: logging.Event with sanitized attrs/durations/levels; filerepo open/save/recovery/history/export/image events; CLI command wrapper (version, duration, failure) + startup and one-shot capability probe; parchment logs with level/operation/since/until filters, --follow, text/JSON, plain off-terminal or NO_COLOR, no openStore side effects; 5 MiB startup rotation retained. Tests: internal/logging record_test.go, internal/cli/logs_test.go (privacy, both formats, rotation, plain output, follow, history/open). Docs: User Guide Logs section with level policy. ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->
