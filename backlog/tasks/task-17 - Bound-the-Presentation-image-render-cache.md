---
id: TASK-17
title: Bound the Presentation image render cache
status: Done
assignee: []
created_date: '2026-12-25T04:58:28Z'
updated_date: '2026-12-26T17:43:56Z'
field_updated_at:
  status: '2026-12-26T17:43:56.625Z'
  content: '2026-12-26T17:43:48.364Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - AGENTS.md
priority: high
type: task
ordinal: 17000
workflow_history:
  - at: '2026-12-25T04:58:29Z'
    status: To Do
  - at: '2026-12-26T17:27:30Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T17:43:48Z'
    checked: {ac: [1, 2]}
  - at: '2026-12-26T17:43:56Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Before 1.0, the presentation imageRenderCache must have an explicit safe bound; unlike broader media optimization, this is a resource-safety gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bound presentation imageRenderCache and enforce the bound during rendering
- [x] #2 Verify rendered output remains correct and oversized/resource-heavy artifacts fail cleanly
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Bound imageRenderCache with LRU entry-count (64) and byte (64 MiB) limits defined once in presentation.go; track order/bytes, evict oldest on insert, refresh on hit, reset accounting on all clears. Pre-check scaled-pixel/output size from CellSize before RenderPixels/scaled allocation and return a placeholder without caching oversized renders. Add tests: normal render still caches/hits and View correct; inserting >limit evicts oldest and keeps bounds; byte-heavy entries evict; huge dimensions return placeholder and do not allocate/cache oversized entry. Run presentation/termimg tests and ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Bounded imageRenderCache to 64 entries / 64 MiB (output + retained pixels), LRU eviction on store, recency refresh on hit, accounting reset on all clears including theme reset. renderPresentationImage pre-checks scaled-pixel size from CellSize before RenderPixels/scaled allocation and returns a placeholder for oversized renders; single entries over the byte bound are not retained. New tests cover entry eviction/LRU refresh, byte-bound eviction and oversized-entry rejection, huge terminal dimensions, and dimension-overflow headers, plus existing embedded-image View tests. ./scripts/check.sh passes (go test -race ./...).
<!-- SECTION:NOTES:END -->
