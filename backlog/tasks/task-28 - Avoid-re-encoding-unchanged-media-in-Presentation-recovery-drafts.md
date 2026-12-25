---
id: TASK-28
title: Avoid re-encoding unchanged media in Presentation recovery drafts
status: To Do
assignee: []
created_date: '2026-12-25T04:58:37Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
priority: medium
type: enhancement
ordinal: 28000
workflow_history:
  - at: '2026-12-25T04:58:38Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source-only saves now reuse unchanged structured data, but recovery-draft writes still JSON-marshal the baseline presentation including embedded images and workbook data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Measure recovery-draft behavior and avoid copying or encoding unchanged embedded images, chart data, or other structured blocks where practical
- [ ] #2 Preserve single-file atomic writes, canonical Markdown, external-edit detection, and history behavior
- [ ] #3 Record relevant save/recovery measurements against the existing benchmarks
<!-- AC:END -->
