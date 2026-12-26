---
id: TASK-25
title: Add richer terminal presentation features
status: In Progress
assignee: []
created_date: '2026-12-25T04:58:35Z'
updated_date: '2026-12-26T21:08:34Z'
field_updated_at:
  status: '2026-12-26T20:44:13.123Z'
  content: '2026-12-26T21:08:34.125Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/TUI_Design.md
  - docs/Technical_Guide.md
modified_files:
  - internal/presentation/directives.go
  - internal/presentation/directives_test.go
  - internal/printing/presentation_test.go
  - internal/pdfrender/presentation_test.go
  - internal/tui/presentation_test.go
  - docs/User_Guide.md
  - docs/Technical_Guide.md
priority: low
type: feature
ordinal: 25000
workflow_history:
  - at: '2026-12-25T04:58:35Z'
    status: To Do
  - at: '2026-12-26T20:44:13Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T21:08:15Z'
    checked: {ac: [2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Terminal slideshows could support more expressive layouts, but every feature must keep plain Markdown readable and degrade cleanly for limited terminals and PDF output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Evaluate larger headings, background regions, columns, code highlighting/line emphasis, and editable/evaluated embedded sheets for capable terminals
- [x] #2 Provide fallbacks per the terminal-capabilities contract and keep canonical Markdown and Go present conventions readable and sensible in PDF
- [x] #3 Do not execute code snippets
- [ ] #4 Agree on syntax, layout/emphasis, and feature ordering before implementation
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Evaluate each listed feature against existing code (headings, code/HL, embedded sheets, background, columns) and record conclusions in docs.
2. Implement only slices using existing Go present / Parchment conventions: // HL line emphasis in .code expansion, rendered as a > marker in TUI, text print and PDF (no new syntax, no execution).
3. Verify larger headings (PDF 16pt H1 vs 12pt body; TUI bold heading + rule) and editable/evaluated embedded sheets with existing/new tests.
4. Defer new columns/background-region syntax pending human agreement (AC4); record proposed syntax and feature ordering as an open question for review.
5. Run ./scripts/check.sh; check only verified ACs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented // HL emphasis via > prefix in derived .code expansion (TUI, text print, PDF tested); verified PDF heading sizes and embedded-sheet editing with tests. Columns/background deferred pending human agreement (open Q1) — no new syntax added. Human still needs: visual check on a capable TrueColor terminal, and agreement on columns/background syntax and ordering.

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.
<!-- SECTION:NOTES:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-26T20:56:25Z by @runner

> Proposed (not yet agreed) syntax/ordering for deferred features: (1) code // HL emphasis and existing heading levels first, (2) embedded sheets already supported, (3) columns next if approved as a .columns block with one column per indented paragraph, (4) background regions last as a .background directive with named theme colors only. Should columns/background use this syntax, or stay out of scope? Human approval needed before implementing either.
<!-- SECTION:QUESTIONS:END -->
