---
id: TASK-8
title: Add shared activity indicators and transient notifications
status: Done
assignee: []
created_date: '2026-12-25T04:58:23Z'
updated_date: '2026-12-26T03:04:08Z'
field_updated_at:
  status: '2026-12-26T03:04:08.500Z'
  content: '2026-12-26T03:03:55.110Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 8000
workflow_history:
  - at: '2026-12-25T04:58:23Z'
    status: To Do
  - at: '2026-12-26T01:10:24Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T03:03:55Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-26T03:04:08Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Long operations show static status text, and successful operations have no transient notification. Use one shared component rather than duplicating feedback across screens.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Inventory long-running typed-result operations, including open, save, PDF export, reader render/search, chart previews, and image processing
- [x] #2 Evaluate bubbles/spinner and bubbles/progress before implementing a shared indicator and notification component
- [x] #3 Test fast work, idle ticks, cancellation hints, self-dismissing successes, and persistent failures with explicit tick messages and controlled time
- [x] #4 Replace existing success status messages rather than duplicate them, and update status assertions without deleting coverage
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Inventory async typed-result ops (open, save, PDF, reader render/search, chart previews, image processing) and record evaluation of bubbles/spinner vs bubbles/progress.
2. Implement shared internal/tui/activity.go: generation-guarded activityTickMsg with explicit time, spinner for indeterminate work, progress.ViewAs only for determinate fractions, self-dismissing success/info, persistent errors, cancel hints.
3. Wire activity into note/document/spreadsheet/presentation/image status lines and save/PDF/open/load/image handlers; replace success status assignments with notifications, failures with persistent activity errors.
4. Add activity tests (fast work, idle/stale ticks, cancel hints, expiry with controlled time, persistent failures, progress) and update status assertions without deleting coverage.
5. Run narrow tests then ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Inventory: note open (fileOpenedMsg), note save/history (noteSavedMsg/historyChangedMsg), note PDF (notePDFExportedMsg); document save/reload/changes (documentSavedMsg/documentReloadedMsg/documentChangesLoadedMsg), PDF, image insert (imageLoadedMsg), reader render (documentReaderRenderMsg) and async search (documentReaderSearchMsg); spreadsheet load/save/history/PDF (spreadsheet*Msg), chart form preview (spreadsheetChartFormPreviewMsg) and grid charts (spreadsheetGridChartsMsg); presentation load/save/history/PDF; image edit/prepare/save/preview (image*Msg). All are indeterminate except reader progressive batches, which expose no determinate fraction to status, so bubbles/spinner (Line, ASCII) is the shared indicator; bubbles/progress is used only via stateless ViewAs when a determinate fraction is explicitly set. Spinner TickMsg tag is unexported, so activity owns generation-guarded activityTickMsg and drives spinner via Tick().

Resumed prior work: fixed stuck Opening activity in handleFileOpened (including Created transfer to sub-screens), history failure, stale-result guards for reader/chart/grid, and document image-insert start; fixed BatchMsg handling in guide/novel/history/large-spreadsheet bench helpers via firstCmdMsg; added existing-file-clears-opening regression test. ./scripts/check.sh passes (go test -race ./...).
<!-- SECTION:NOTES:END -->
