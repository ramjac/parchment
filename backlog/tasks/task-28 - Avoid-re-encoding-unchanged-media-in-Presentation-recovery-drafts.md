---
id: TASK-28
title: Avoid re-encoding unchanged media in Presentation recovery drafts
status: Done
assignee: []
created_date: '2026-12-25T04:58:37Z'
updated_date: '2026-12-26T22:43:55Z'
field_updated_at:
  status: '2026-12-26T22:43:55.764Z'
  content: '2026-12-26T22:43:39.933Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
modified_files:
  - internal/tui/presentation.go
  - internal/tui/recovery.go
  - internal/tui/history_bench_test.go
  - internal/tui/presentation_recovery_draft_test.go
  - docs/Performance_Baselines.md
priority: medium
type: enhancement
ordinal: 28000
workflow_history:
  - at: '2026-12-25T04:58:38Z'
    status: To Do
  - at: '2026-12-26T22:14:16Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T22:43:39Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-26T22:43:55Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source-only saves now reuse unchanged structured data, but recovery-draft writes still JSON-marshal the baseline presentation including embedded images and workbook data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Measure recovery-draft behavior and avoid copying or encoding unchanged embedded images, chart data, or other structured blocks where practical
- [x] #2 Preserve single-file atomic writes, canonical Markdown, external-edit detection, and history behavior
- [x] #3 Record relevant save/recovery measurements against the existing benchmarks
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Measure current RecoveryDraft benchmark (with/without media).
2. Redesign presentationRecoveryData: cached baseline encoding (invalidated on setItem), baseline_blocks preserved, dirty workbook omitted when equal to baseline.
3. Skip autosave rewrite when source+workbook unchanged since last successful draft; record lastAutosave via finished msg.
4. Restore legacy drafts (baseline as struct JSON, workbook as value) and new drafts; preserve external-edit detection.
5. Update benchmark to exercise cached path; add round-trip/skip/legacy/blocks tests.
6. Run narrow tests, then ./scripts/check.sh; record measurements in Performance_Baselines.md and task notes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Baseline (1x, count=3): RecoveryDraftWithMedia median 5.0 ms / 7.33 MB; WithoutMedia 0.89 ms / 1.02 MB. Change: presentationRecoveryData now stores the baseline as a cached JSON encoding (invalidated on setItem) plus baseline_blocks; dirty workbook omitted when equal to baseline; unchanged autosaves skipped via lastAutosave. Legacy drafts (baseline as struct, workbook as value) still decode. After (benchmark warms cached baseline, 1x count=3): WithMedia 2.24 ms / 3.23 MB; WithoutMedia 0.75 ms / 0.77 MB; steady 20x WithMedia 2.20 ms / 2.96 MB. Added tests in internal/tui/presentation_recovery_draft_test.go.
<!-- SECTION:NOTES:END -->
