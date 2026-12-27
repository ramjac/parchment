---
id: TASK-30
title: Profile and reduce large-spreadsheet edit and save costs
status: Done
assignee: []
created_date: '2026-12-25T04:58:39Z'
updated_date: '2026-12-27T00:17:00Z'
field_updated_at:
  status: '2026-12-27T00:17:00.272Z'
  content: '2026-12-27T00:16:44.683Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
modified_files:
  - internal/spreadsheet/spreadsheet.go
  - internal/tui/spreadsheet.go
  - internal/spreadsheet/stage_bench_test.go
  - internal/spreadsheet/seeded_test.go
  - docs/Performance_Baselines.md
priority: medium
type: spike
ordinal: 30000
workflow_history:
  - at: '2026-12-25T04:58:39Z'
    status: To Do
  - at: '2026-12-26T23:47:26Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T00:16:44Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-27T00:17:00Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Scalar formula spill discovery and aggregate evaluation improved the mortgage-budget workload, but active-sheet recalculation still re-evaluates broadly and save still clones or re-encodes workbook data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Profile recalculation, rendering, serialization, history, and atomic persistence separately
- [x] #2 Evaluate dependent-only recalculation and reducing unnecessary workbook copies/re-encoding
- [x] #3 Preserve formula results, cross-sheet references, span semantics, cycle/depth errors, undo/redo, persistent history, and canonical files
- [x] #4 Measure scrolling separately from sheet switching and verify against independently calculated mortgage and budget values
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Profile stages separately: decode/validate, encode, clone/DeepEqual, single-cell vs full-sheet recalc, service SetCell/Update, TUI computeValues vs render vs scroll vs sheet-switch, history/atomic write.
2. Implement dependent-only formula validation for single-cell edits and avoid double-clones/redundant Normalize+Encode passes; keep full validation on decode/structural edits.
3. Make TUI computeValues incremental/visible-bounded or reuse evaluator cache across edits where safe; measure scroll vs switch separately.
4. Verify correctness: existing tests + new tests for dependent-only cycle detection, cross-sheet, spans, undo/redo, persistent history, canonical bytes; independent mortgage/budget values.
5. Add stage benchmarks, update Performance_Baselines.md, run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Profiled stages separately (BenchmarkSpreadsheetStages): decode 17.1ms, encode 20.9ms, normalize 11.9ms, clone 0.32ms, DeepEqual negligible, full-sheet eval 3.62ms. Implemented dependent-only NormalizeCell for single-cell edits (service SetCellInSheet + TUI commitCell): set-cell+validate 7.78ms -> 1.50ms. Removed clone from Normalize and SheetIndex, single-clone cloneSpreadsheet, reduced Update clones. TUI caches computed values per sheet until book changes; SwitchSheets 8.34 -> 5.80ms at 120x40. Remaining edit/save cost is decode/encode + history hashing (profiled); retained for external-edit detection and history integrity.
<!-- SECTION:NOTES:END -->
