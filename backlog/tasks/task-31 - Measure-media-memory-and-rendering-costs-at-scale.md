---
id: TASK-31
title: Measure media memory and rendering costs at scale
status: Done
assignee: []
created_date: '2026-12-25T04:58:40Z'
updated_date: '2026-12-27T19:03:30Z'
field_updated_at:
  status: '2026-12-27T00:42:45.442Z'
  content: '2026-12-27T19:03:30.463Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
modified_files:
  - internal/tui/media_memory_bench_test.go
  - internal/tui/termimg/termimg_memory_bench_test.go
  - docs/Performance_Baselines.md
priority: medium
type: spike
ordinal: 31000
workflow_history:
  - at: '2026-12-25T04:58:40Z'
    status: To Do
  - at: '2026-12-27T00:17:04Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T00:42:28Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-27T00:42:45Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Current image limits and lazy decoding provide some protection, but existing process RSS measurements include fixture setup and do not isolate retained application memory.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Measure peak and retained RSS in a fresh process while paging through image-heavy documents and presentations, including ANSI half-block and practical Kitty/Sixel/iTerm2 output
- [x] #2 Examine decode, scaling, protocol encoding, cache retention/eviction, and images near the per-artifact encoded-size limit
- [x] #3 Use measurements to guide bounded caches and resource-safe behavior; keep the presentation image-render cache bound as a separate 1.0 task
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Audit decode/scale/encode/cache paths (termimg, documents_images prepared cache, presentation imageRenderCache, artifact 10MiB / 16M-pixel caps)
2. Add BenchmarkMediaPaging (all protocols x sizes, pages through every image/slide, setup outside timer) and termimg decode+encode benchmarks incl. near-limit image; add retained-memory/eviction tests with GC-forced heap sampling
3. Run fresh-process /usr/bin/time -v peak RSS per protocol selector and record medians in Performance_Baselines.md
4. Fix only clear unbounded/resource-unsafe issues found; otherwise record guidance and leave presentation cache bound (TASK-17) untouched
5. Run narrow tests then ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added BenchmarkMediaPaging (pages every image/slide, 4 protocols x 80x24/120x40), BenchmarkImageDecodeAndRender incl. near-limit Noise1560 and Solid4096, TestMediaPagingRetainedMemory (GC-forced heap + cache bounds), eviction test, and pre-decode dimension-cap test. Fresh-process peak RSS 39.5-59.2 MiB; retained heap dominated by bounded caches. No unbounded retention found; presentation cache bound remains TASK-17. Recorded medians and follow-up guidance (scale before encoding in presentation path; iTerm2 wasted encode) in docs/Performance_Baselines.md. Human still needs: confirm Kitty/Sixel/iTerm2 output visually on real terminals (in-process env-forced rendering only).

Review follow-up: mediaProtocolEnv now clears TMUX so forced protocols are actually exercised; retained-memory test adds iTerm2 and reports the presentation increment against the post-document heap; added TestMediaPagingPostPagingRSS (fresh-process post-paging VmRSS for both models x four protocols) and TestMediaPagingNearArtifactLimit (28x512 workload serializing above 24 MiB, under the 32 MiB limit). Updated docs/Performance_Baselines.md with the new figures.
<!-- SECTION:NOTES:END -->
