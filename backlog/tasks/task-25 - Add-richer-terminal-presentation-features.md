---
id: TASK-25
title: Add richer terminal presentation features
status: To Do
assignee: []
created_date: '2026-12-25T04:58:35Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/TUI_Design.md
  - docs/Technical_Guide.md
priority: low
type: feature
ordinal: 25000
workflow_history:
  - at: '2026-12-25T04:58:35Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Terminal slideshows could support more expressive layouts, but every feature must keep plain Markdown readable and degrade cleanly for limited terminals and PDF output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Evaluate larger headings, background regions, columns, code highlighting/line emphasis, and editable/evaluated embedded sheets for capable terminals
- [ ] #2 Provide fallbacks per the terminal-capabilities contract and keep canonical Markdown and Go present conventions readable and sensible in PDF
- [ ] #3 Do not execute code snippets
- [ ] #4 Agree on syntax, layout/emphasis, and feature ordering before implementation
<!-- AC:END -->
