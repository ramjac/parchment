---
id: TASK-19
title: Make piped CLI input and output consistent
status: Done
assignee: []
created_date: '2026-12-25T04:58:30Z'
updated_date: '2026-12-26T18:08:29Z'
field_updated_at:
  status: '2026-12-26T18:08:29.474Z'
  content: '2026-12-26T18:08:06.637Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/User_Guide.md
modified_files:
  - internal/cli/documents.go
  - internal/cli/root.go
  - internal/cli/presentations.go
  - internal/cli/spreadsheets.go
  - internal/cli/spreadsheet_charts.go
  - internal/cli/stdin_test.go
  - internal/cli/documents_test.go
  - internal/cli/notes_print_test.go
  - internal/cli/presentations_print_test.go
  - internal/cli/spreadsheets_print_test.go
  - docs/User_Guide.md
priority: medium
type: feature
ordinal: 19000
workflow_history:
  - at: '2026-12-25T04:58:30Z'
    status: To Do
  - at: '2026-12-26T17:44:00Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T18:08:06Z'
    checked: {ac: [1, 2, 3, 4, 5]}
  - at: '2026-12-26T18:08:29Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Several create/edit commands accept stdin while others do not, and content-producing commands differ in stdout behavior. Scripts need predictable explicit-path semantics and consistent limits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Add --body-file - to note create/edit and accept --csv-file - for spreadsheet create; keep equivalent input limits and enforce the 16 MiB artifact limit before writes
- [x] #2 Read stdin only when '-' is explicitly given; destination paths remain explicit and overwrite protections remain in force
- [x] #3 Audit content-producing commands for stdout defaults while binary formats still require output paths
- [x] #4 Decide whether spreadsheet JSON input, --json show forms, and piped-content TUI drafts are in scope before implementing them
- [x] #5 Test injected stdin, temporary HOME, and t.Chdir; document the resulting behavior
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Unify stdin/file input helpers on artifactfile.MaxFileSize (16 MiB) with LimitReader; add --body-file to note create/edit via shared bodyFromFlags; accept --csv-file - for spreadsheet create.
2. Audit stdout: text stays on stdout; PDF and image-extract require -o (print, chart export, document/presentation image-extract).
3. Record AC4 decisions (JSON input, --json show, piped TUI drafts: out of scope) as Q&A; add injected-stdin tests with temp HOME/t.Chdir; update User_Guide.
4. Run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Unified --body-file/--csv-file "-" on readLimitedInput (16 MiB LimitReader, stdin only for "-"); note create/edit now share bodyFromFlags; presentation and spreadsheet caps lowered from 32 MiB to 16 MiB. Binary outputs (print/chart PDF, image-extract) now require -o; text stays on stdout. AC4 decision recorded as Q1 answer: spreadsheet JSON input, --json show forms, and piped TUI drafts are out of scope.
<!-- SECTION:NOTES:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-26T17:52:37Z by @runner

> Is spreadsheet JSON input, --json show forms, or piped-content TUI drafts in scope for TASK-19?

Answered 2026-12-26T17:52:37Z by @runner

> No. Spreadsheet create accepts CSV only (JSON input would be a new import format); show commands already emit plain text (spreadsheet show emits a Markdown artifact with an embedded JSON workbook block, not a JSON document) and no --json flag exists to add; the TUI is interactive and stdin is its terminal, so piped content never becomes a TUI draft. All three are deferred; TASK-19 covers --body-file/--csv-file "-" plus the stdout audit only.
<!-- SECTION:QUESTIONS:END -->
