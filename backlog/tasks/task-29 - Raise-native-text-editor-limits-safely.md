---
id: TASK-29
title: Raise native text editor limits safely
status: Done
assignee: []
created_date: '2026-12-25T04:58:38Z'
updated_date: '2026-12-26T23:47:21Z'
field_updated_at:
  status: '2026-12-26T23:47:21.222Z'
  content: '2026-12-26T23:47:05.898Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
  - docs/Technical_Guide.md
modified_files:
  - internal/tui/editor/editor.go
  - internal/tui/editor/text.go
  - internal/notetext/text.go
  - internal/tui/editor/change_undo_test.go
  - internal/tui/editor/large_bench_test.go
  - internal/tui/large_note_bench_test.go
  - docs/Performance_Baselines.md
priority: high
type: spike
ordinal: 29000
workflow_history:
  - at: '2026-12-25T04:58:38Z'
    status: To Do
  - at: '2026-12-26T22:44:00Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T23:47:04Z'
    checked: {ac: [1]}
  - at: '2026-12-26T23:47:04Z'
    checked: {ac: [2]}
  - at: '2026-12-26T23:47:05Z'
    checked: {ac: [3]}
  - at: '2026-12-26T23:47:05Z'
    checked: {ac: [4]}
  - at: '2026-12-26T23:47:05Z'
    checked: {ac: [5]}
  - at: '2026-12-26T23:47:05Z'
    checked: {ac: [6]}
  - at: '2026-12-26T23:47:21Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The shared editor's 1,000,000-byte/10,000-line limits protect against whole-buffer costs in undo, insertion checks, dirty detection, recovery, and save. Remove or bound those costs before raising limits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Evaluate change-based undo/redo with cursor/selection restoration, line-ending preservation, redo clearing, and bounded history
- [x] #2 Make insertion size checks and unsaved-change detection proportional to changes while remaining correct after undo to the saved revision
- [x] #3 Measure whether the line-of-runes buffer should change without altering native visual-selection behavior
- [x] #4 Measure and improve whole-text recovery, save, find, preview, and history paths as justified; bound memory and define limits once across notes/documents/presentations
- [x] #5 Add near/over-limit workloads including the plain-text novel and measure open, edits across the buffer, undo/redo, find, preview, autosave, save, CPU, RSS, and allocations
- [x] #6 Verify canonical text, encoding, and line endings round-trip and oversized input is refused without source alteration; record results before selecting limits
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Replace full-buffer undo snapshots with change-based entries (affected line range + endings + cursor/selection, typing coalescing, entry-count and byte-budget bounds)
2. Maintain incremental UTF-8 byte count; insertion checks use only insertion/selection size and dirty fingerprint stays incremental; verify undo-to-saved clean
3. Keep line-of-runes buffer after measuring; add near/over-limit benchmarks (synthetic 4MiB/100k-line and novel excerpt) for open/edit/undo/find/preview/autosave/save
4. Raise notetext limits once (4 MiB / 100k lines) across notes/documents/presentations, update error text/docs/baselines; verify round-trip encodings/line endings and oversized refusal without source change
5. Run editor/notetext/tui tests and ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented change-based undo/redo (affected line range + endings + cursor/selection, typing coalescing, entry-count and 8 MiB byte-budget bounds), incremental UTF-8 byte count for insertion checks, and single-line in-place undo. Raised notetext limits once to 4 MiB / 100,000 lines (shared by notes/documents/presentations). Added BenchmarkNearLimitEditor, BenchmarkNovelEditor, BenchmarkLargeNoteWorkflow and change-undo/oversized tests; measurements recorded in docs/Performance_Baselines.md (TASK-29 section). ./scripts/check.sh passes. Human still needs: physical-terminal check of editing a near-limit (3-4 MiB) note/document (first frame, typing, undo, preview) — model-level benchmarks do not measure terminal transport. Note preview still renders whole document on toggle (measured 1.39 s for the novel).
<!-- SECTION:NOTES:END -->
