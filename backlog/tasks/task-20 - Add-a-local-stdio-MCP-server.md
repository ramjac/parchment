---
id: TASK-20
title: Add a local stdio MCP server
status: To Do
assignee: []
created_date: '2026-12-25T04:58:31Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/Technical_Guide.md
  - docs/User_Guide.md
priority: medium
type: feature
ordinal: 20000
workflow_history:
  - at: '2026-12-25T04:58:31Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
AI agents need access to existing Parchment operations through MCP without launching the CLI, a network listener, daemon, account, or telemetry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add parchment mcp over stdin/stdout using the official Go SDK after evaluation; exit when the client disconnects
- [ ] #2 Expose agreed CLI-supported operations through the same services, with structured results and readable summaries
- [ ] #3 Require explicit paths, enforce provided MCP roots on every input/output, and mirror overwrite/in-place confirmation rules
- [ ] #4 Use atomic writes, external-edit detection, and history; distinguish held write locks from external-edit conflicts
- [ ] #5 Never launch the TUI/editor; keep logs off protocol stdout and treat returned artifact content as untrusted
- [ ] #6 Test with in-memory transport, temporary directories, and HOME; document client configuration
- [ ] #7 Agree on initial tools and whether MCP resources or prompts are included
<!-- AC:END -->
