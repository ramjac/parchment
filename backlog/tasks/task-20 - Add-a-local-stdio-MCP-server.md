---
id: TASK-20
title: Add a local stdio MCP server
status: Done
assignee: []
created_date: '2026-12-25T04:58:31Z'
updated_date: '2026-12-26T18:51:05Z'
field_updated_at:
  status: '2026-12-26T18:51:05.592Z'
  content: '2026-12-26T18:50:29.239Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/Technical_Guide.md
  - docs/User_Guide.md
modified_files:
  - internal/mcpserver/server.go
  - internal/mcpserver/tools.go
  - internal/mcpserver/mcpserver_test.go
  - internal/cli/mcp.go
  - internal/cli/mcp_test.go
  - internal/cli/root.go
  - internal/cli/examples.go
  - internal/filerepo/filerepo.go
  - internal/filerepo/create_internal_test.go
  - docs/User_Guide.md
  - docs/Technical_Guide.md
  - go.mod
  - go.sum
priority: medium
type: feature
ordinal: 20000
workflow_history:
  - at: '2026-12-25T04:58:31Z'
    status: To Do
  - at: '2026-12-26T18:08:34Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T18:50:24Z'
    checked: {ac: [1]}
  - at: '2026-12-26T18:50:24Z'
    checked: {ac: [2]}
  - at: '2026-12-26T18:50:24Z'
    checked: {ac: [3]}
  - at: '2026-12-26T18:50:25Z'
    checked: {ac: [4]}
  - at: '2026-12-26T18:50:25Z'
    checked: {ac: [5]}
  - at: '2026-12-26T18:50:25Z'
    checked: {ac: [6]}
  - at: '2026-12-26T18:50:25Z'
    checked: {ac: [7]}
  - at: '2026-12-26T18:51:05Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
AI agents need access to existing Parchment operations through MCP without launching the CLI, a network listener, daemon, account, or telemetry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Add parchment mcp over stdin/stdout using the official Go SDK after evaluation; exit when the client disconnects
- [x] #2 Expose agreed CLI-supported operations through the same services, with structured results and readable summaries
- [x] #3 Require explicit paths, enforce provided MCP roots on every input/output, and mirror overwrite/in-place confirmation rules
- [x] #4 Use atomic writes, external-edit detection, and history; distinguish held write locks from external-edit conflicts
- [x] #5 Never launch the TUI/editor; keep logs off protocol stdout and treat returned artifact content as untrusted
- [x] #6 Test with in-memory transport, temporary directories, and HOME; document client configuration
- [x] #7 Agree on initial tools and whether MCP resources or prompts are included
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Evaluate official Go MCP SDK (v1.8.0, cached, stdio + in-memory transports); add dependency, record why.
2. Add filerepo sentinels ErrChanged/ErrLockHeld so MCP can distinguish external-edit conflicts from held write locks.
3. Implement internal/mcpserver: explicit paths, --root/client-roots enforcement on every path, confirm for in-place convert, creates refuse overwrite, edits via expected-snapshot services (atomic writes/history), structured outputs + text summaries, no TUI, logs via file logger only.
4. Initial tools only (no resources/prompts): note/document/presentation create+show+edit, presentation preview, spreadsheet create/show/cell/add-sheet, history log/undo/redo/restore, artifact_info, convert. Wire parchment mcp [--root ...] over StdioTransport.
5. Tests with in-memory transport + temp dirs/stateDir: CRUD round-trips, root enforcement, convert confirm, conflict vs lock codes, history undo.
6. Document client config in User Guide + Technical Guide; run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented parchment mcp (official Go SDK v1.8.0) in internal/mcpserver over StdioTransport; 20 tools, no resources/prompts (decision recorded in Q1). Roots: --root flags, then client MCP roots, then cwd; canonicalized incl. symlink escape. Errors carry codes: external_edit_conflict (filerepo.ErrChanged) vs write_lock_held (filerepo.ErrLockHeld). convert requires confirm=true. Tests: in-memory transport + temp dirs, real-binary stdio handshake smoke-tested. ./scripts/check.sh passed except one help-example test, fixed by adding parchment mcp example; affected packages re-verified.
<!-- SECTION:NOTES:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-26T18:44:33Z

> Which initial MCP tools, and should resources or prompts be included?

Answered 2026-12-26T18:44:33Z

> Tools only, no resources or prompts initially. 20 tools: note/document/presentation create+show+edit, presentation_preview, spreadsheet create/show/cell/add-sheet, history log/undo/redo/restore, artifact_info, convert. Rationale: explicit paths (no directory ownership/enumeration), same services as CLI; resources/prompts add surface without a demonstrated need. Revisit after agent feedback.
<!-- SECTION:QUESTIONS:END -->
