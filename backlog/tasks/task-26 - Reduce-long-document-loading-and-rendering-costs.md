---
id: TASK-26
title: Reduce long-document loading and rendering costs
status: Done
assignee: []
created_date: '2026-12-25T04:58:36Z'
updated_date: '2026-12-26T21:36:44Z'
field_updated_at:
  status: '2026-12-26T21:36:44.089Z'
  content: '2026-12-26T21:36:29.530Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
  - docs/Technical_Guide.md
modified_files:
  - internal/tui/loading_bench_test.go
  - internal/tui/novel_bench_test.go
  - internal/tui/reader_stream_test.go
  - docs/Performance_Baselines.md
priority: medium
type: spike
ordinal: 26000
workflow_history:
  - at: '2026-12-25T04:58:36Z'
    status: To Do
  - at: '2026-12-26T21:08:38Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T21:36:29Z'
    checked: {ac: [1, 2, 3, 4, 5]}
  - at: '2026-12-26T21:36:44Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The reader now has progressive rendering and bounded windows, but initial loading still retains a complete render and several parsing/expansion/evaluation/image paths remain unbounded or non-cancellable. Further design should be driven by saved workloads.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Measure file I/O, indexing, layout, rendering, time to first usable view, CPU, peak RSS, allocations, navigation, search, and resize across the novel and smaller fixtures at multiple terminal sizes
- [x] #2 Evaluate incremental/on-demand parsing and rendering, bounded caching/prefetch, and cancellation without assuming a design
- [x] #3 Preserve canonical Markdown, outline, slugs, anchors, links, search, media/charts, distant navigation, reflow position, and external-edit behavior
- [x] #4 Verify rendering boundaries and cross-boundary Markdown/reference behavior
- [x] #5 Record repeatable results and trade-offs against docs/Performance_Baselines.md before choosing targets or implementation
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Audit existing benchmarks, PTY harness and checkpoint/boundary tests against AC1-AC5; identify missing stage measurements.
2. Add a unified loading benchmark decomposing file I/O, repository load, private-block stripping, outline indexing, formatter/layout/render, first frame, cancellation, navigation, search and resize for the novel plus a smaller synthetic document at 60x24, 80x24 and 120x40.
3. Run benchmarks (count=3, benchtime=1x for heavy stages) and PTY first-screen/End-Home runs with peak RSS; record medians in docs/Performance_Baselines.md with machine conditions.
4. Verify preservation/boundary behavior with existing checkpoint, link, media, slug/anchor, external-edit tests; add tests only for gaps found.
5. Record design evaluation (incremental/on-demand parsing, bounded cache/prefetch, cancellation) and trade-offs without choosing targets or implementation; run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added BenchmarkLongDocumentLoadingStages and BenchmarkSmallDocumentStages (internal/tui/loading_bench_test.go) decomposing raw read, repository load, stripping, outline, formatter/layout, full render, cancellation, first frame, search, resize and navigation at 60x24/80x24/120x40. Formatter/layout dominates (~85-90% of full render, ~1s/330MB for the novel); I/O+decode+outline <2%. PTY first-screen 0.30-0.33s, End/Home round trip 4.26/4.30s peak 175,448 KiB; /usr/bin/time FullRender80 user 1.03s sys 0.06s max RSS 97,800 KiB. Fixed pre-existing ReaderSearch80x24 bench failure (BatchMsg unwrapping). Added TestReaderCheckpointWindowsCrossMarkdownBoundaries (every 16-row window, lists/fences/late reference definitions, widths 20 and 80). Recorded results, evaluation of incremental parsing / bounded cache+prefetch / cancellation, and explicit no-targets decision in docs/Performance_Baselines.md (TASK-26 section). ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->
