---
id: TASK-6
title: Consolidate Document views into Edit and Preview tabs
status: Done
assignee: []
created_date: '2026-12-25T04:58:22Z'
updated_date: '2026-12-26T00:18:06Z'
field_updated_at:
  status: '2026-12-26T00:18:06.068Z'
  content: '2026-12-26T00:17:38.026Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
  - docs/User_Guide.md
  - docs/Technical_Guide.md
  - AGENTS.md
decisions:
  - decision-1
modified_files:
  - internal/tui/documents_tabs.go
  - internal/tui/documents_tabs_test.go
  - internal/tui/documents.go
  - internal/tui/documents_editor.go
  - internal/tui/documents_reader.go
  - internal/tui/documents_images.go
  - internal/tui/model.go
  - internal/tui/documents_test.go
  - internal/tui/documents_images_test.go
  - internal/tui/links_test.go
  - internal/tui/viewer_search_test.go
  - internal/tui/model_test.go
  - internal/tui/golden_test.go
  - docs/User_Guide.md
  - docs/Technical_Guide.md
  - docs/Performance_Baselines.md
  - .github/copilot-instructions.md
priority: high
type: enhancement
ordinal: 6000
workflow_history:
  - at: '2026-12-25T04:58:22Z'
    status: To Do
  - at: '2026-12-25T23:13:39Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T00:17:38Z'
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
  - at: '2026-12-26T00:18:06Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Documents currently split reading, source editing, and paginated print preview across three views. Consolidate the rendered views without losing the reader's progressive loading, search, bounded windows, or resource limits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Open existing documents in Edit with the outline; combine reader and print preview into Preview with a page-layout toggle
- [x] #2 Preserve progressive loading, bounded windows, background search, and explicit resource limits; run Pages layout as a cancellable Bubble Tea command off the update path
- [x] #3 Open the 843 KB us-history fixture in Edit and the 3.3 MB war-and-peace fixture in Preview with a notice instead of editor failure; compare first-frame times with docs/Performance_Baselines.md
- [x] #4 Verify tab switches preserve cursor, selection, viewport, and outline; Preview shows unsaved drafts; Ctrl+P exports the draft from either tab; outline/link navigation works in Preview
- [x] #5 Verify Pages is lazy, cancellable, and unavailable with an explanation for war-and-peace; Close confirmation and recovery-draft behavior work from either tab
- [x] #6 Keep saved-file actions unavailable with an explanation while edits are unsaved
- [x] #7 Update the User Guide, intentionally reviewed goldens, Technical Guide where needed, and AGENTS.md to describe the shipped behavior
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Introduce Edit/Preview tabs on documentsScreen (reading=Preview), home=Edit, oversized docs open in Preview with Edit unavailable reason; Edit opens with outline visible
2. Tab switching preserves body/cursor/viewport/outline; Preview renders current draft via previewSource; F5/click toggles; Esc returns home then Close confirmation
3. Pages toggle in Preview as cancellable async Bubble Tea command, lazy, unavailable with reason when Edit unavailable; Pages view reuses old print-preview rendering/find/mouse
4. Ctrl+P exports draft from either tab; saved-file actions (history, F4/changes, tracking) blocked with explanation when dirty; Close/recovery from either tab
5. Update tests/goldens, User Guide, Technical Guide, AGENTS.md; run benchmarks for us-history/war-and-peace first frames; run ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented Edit/Preview tabs (internal/tui/documents_tabs.go): documents open in Edit with outline; Preview combines continuous reader with lazy, cancellable, async Pages toggle (documentPagesMsg). Oversized documents open in Preview with notice and Edit unavailable. Tab switches preserve editor state; Preview renders the current draft; Ctrl+P exports the draft from either tab; saved-file actions blocked with explanation while dirty. First-frame benchmarks: ModelReaderFirstFrame 0.72/0.68/0.63 ms (baseline median 1.34 ms), OpenReader80x24 17.3/16.7/16.5 ms. Goldens regenerated for tabs. ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->
