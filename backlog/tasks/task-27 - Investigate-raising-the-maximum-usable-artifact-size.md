---
id: TASK-27
title: Investigate raising the maximum usable artifact size
status: Done
assignee: []
created_date: '2026-12-25T04:58:37Z'
updated_date: '2026-12-26T22:14:11Z'
field_updated_at:
  status: '2026-12-26T22:14:11.021Z'
  content: '2026-12-26T22:13:29.759Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
modified_files:
  - README.md
  - docs/Performance_Baselines.md
  - docs/Technical_Guide.md
  - docs/User_Guide.md
  - internal/artifactfile/file.go
  - internal/artifactfile/file_test.go
  - internal/cli/documents.go
  - internal/cli/skill_test.go
  - internal/cli/stdin_test.go
  - internal/document/tracking.go
  - internal/document/tracking_limits_test.go
  - internal/filerepo/filerepo_internal_test.go
  - internal/filerepo/limits_test.go
  - internal/tui/documents_images.go
  - internal/tui/limits_bench_test.go
  - internal/tui/limits_test.go
  - internal/tui/reader_window.go
  - skills/parchment/SKILL.md
priority: medium
type: spike
ordinal: 27000
workflow_history:
  - at: '2026-12-25T04:58:37Z'
    status: To Do
  - at: '2026-12-26T21:36:49Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T22:13:29Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-26T22:14:11Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The 16 MiB file cap is independent of reader, editor, and expanded-content limits; increasing one limit alone would not ensure larger files are usable.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Measure first useful screen, navigation, and peak RSS for larger varied files including media and structured content; identify the limit/resource reached
- [x] #2 Review file, rendered-output, expanded-content, line, block, media, and editor limits together and change only with evidence and clear errors
- [x] #3 Verify open, supported editing, save, recovery, and history at and above each boundary without altering source on refusal
- [x] #4 Keep source-position and reopen-position restoration as separate design work
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Audit all coupled limits (file, reader caches, rendered/expanded, block/fallback, media, editor, tracking, history, recovery, spreadsheet/presentation domain limits)
2. Measure baseline: synthetic 20/32/33 MiB plain, heading-rich, embedded-media and embedded-workbook documents plus editor at 1 MiB; first frame, navigation, RSS via /usr/bin/time -v
3. Raise only limits with evidence: file cap 16->32 MiB and the reader/tracking caches tied to it (checkpoint source, search index, tracked bytes); keep editor 1,000,000 bytes/10,000 lines and other sub-limits with clear refusal
4. Add boundary tests: at/above 32 MiB file, reader cache, tracking, editor refusal, save/recovery/history, source unchanged on refusal
5. Update docs/baselines and run ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Baseline (GOMEMLIMIT=512MiB, 1x): synthetic heading-rich FullRender80 16 MiB 4.71s/2.01GB allocs, 20 MiB 5.74s, 32 MiB 9.65s/4.01GB allocs; FirstFrame80x24 ~1.5-2.0ms at all sizes (preamble-bounded); Navigation (goto last+first) ~0.75-0.81ms after render, but 32 MiB fails synchronous render at 80x24 pane width on the 1,048,576 rendered-line limit; Tables32 FullRender 13.2s; Media20 FullRender 6.05s; SingleBlock20 refused in 0.31s on 4 MiB block limit. Peak RSS (test binary, GOMEMLIMIT=1GiB): FullRender32 773 MiB, FirstFrame32 180 MiB. Editor refusal is O(1) (~0.1ms) and preserves source. Decision: raise file cap to 32 MiB and only the limits tied to it (checkpoint source, search index, tracked bytes) plus rendered lines to 2,097,152; keep editor 1,000,000 bytes/10,000 lines (full-buffer undo snapshots + Value() rebuild per insert), block 4 MiB, fallback 1 MiB, rendered bytes 256 MiB, media 10 MiB, spreadsheet/presentation domain limits.

AC4: source-position and reopen-position restoration were NOT implemented in this task; no position-restoration code was changed. They remain separate design work (editor undo is still full-buffer snapshots, so raising the editor limit is also deferred until change-based undo exists). Human still needs: visual/terminal check of a real 20-32 MiB document at 80x24 and 120x40 (first frame, outline navigation, search) on physical hardware; benchmark numbers here are model-level, not terminal transport.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Raised the artifact file cap 16 -> 32 MiB together with the limits tied to it (reader checkpoint source, search index, tracked bytes) and the rendered-line limit 1,048,576 -> 2,097,152, which 32 MiB files exceeded at narrow pane width. Kept editor (1,000,000 bytes/10,000 lines), 4 MiB block, 1 MiB non-streamable fallback, 256 MiB rendered bytes, 10 MiB image, and spreadsheet/presentation domain limits, with clear errors and source-preserving refusals. Added BenchmarkLargeArtifactLimits (headings/tables/media/single-block at 16-32 MiB, first frame, navigation, RSS) and boundary tests for file, tracking, reader caches, rendered lines, editor refusal, save/undo/recovery at 20 MiB and refusal above 32 MiB. ./scripts/check.sh passes. Source-position and reopen-position restoration left as separate design work.
<!-- SECTION:FINAL_SUMMARY:END -->
