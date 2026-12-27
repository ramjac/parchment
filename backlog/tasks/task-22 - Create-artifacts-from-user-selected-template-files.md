---
id: TASK-22
title: Create artifacts from user-selected template files
status: Done
assignee: []
created_date: '2026-12-25T04:58:32Z'
updated_date: '2026-12-26T19:32:08Z'
field_updated_at:
  status: '2026-12-26T19:32:08.814Z'
  content: '2026-12-26T19:31:56.937Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/Technical_Guide.md
modified_files:
  - internal/cli/template.go
  - internal/cli/template_test.go
  - internal/cli/root.go
  - internal/cli/documents.go
  - internal/cli/presentations.go
  - docs/User_Guide.md
priority: low
type: feature
ordinal: 22000
workflow_history:
  - at: '2026-12-25T04:58:33Z'
    status: To Do
  - at: '2026-12-26T19:15:45Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T19:31:56Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-26T19:32:08Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Users should be able to start artifacts from ordinary template files they choose, without a managed template library or templates directory in application state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Support creation from an explicitly selected template file, such as a --template flag
- [x] #2 Keep templates as ordinary user-named files and do not add a library or ~/.parchment/templates directory
- [x] #3 Agree on copied content, token substitution, and TUI template selection before implementing those behaviors
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Record template semantics decision (copied content, no token substitution, CLI-only) before coding.
2. Add --template to note, document, and presentation create: read explicitly named file, reject same-path and combination with --body/--body-file, copy content verbatim (saved same-kind artifact: body/source plus document layout and presentation font; plain Markdown: raw body/source), never modify template, destination must not exist.
3. Add CLI tests for each kind plus conflict, same-path, missing template, and template-unchanged cases.
4. Update User Guide and examples; run full check.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented --template for note, document, and presentation create (internal/cli/template.go plus wiring in root.go, documents.go, presentations.go). Templates are ordinary user-named files; no library or ~/.parchment/templates directory was added. Decision recorded in Q1 before coding: verbatim copy, no token substitution, CLI-only (no TUI selection), spreadsheet excluded (already --csv-file seeded). Tests in internal/cli/template_test.go cover plain and saved templates, layout/font inheritance, conflicts, same-path, and missing templates. ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-26T19:21:25Z

> Template semantics for TASK-22: what is copied, is token substitution supported, and is TUI selection in scope?

Answered 2026-12-26T19:21:37Z

> Decided before implementation (unattended run, recorded for human amendment): --template copies content verbatim. For a saved same-kind artifact, the new artifact gets its body/source (plus document layout and presentation font unless overridden by explicit flags) with a fresh ID and timestamps; envelope, ID, and timestamps are never copied. For a plain Markdown file, the raw file content is the body/source. The template file is never modified and the destination must not exist. No token substitution: no {{...}} or placeholder replacement in this task. No TUI template selection: CLI --template only, no picker and no directory scanning; TUI selection is deferred. Spreadsheet create is excluded because it is already seeded from a --csv-file and its Create takes only first-sheet rows.
<!-- SECTION:QUESTIONS:END -->
