---
id: TASK-4
title: Make Find matches visibly track the active result
status: Done
assignee:
  - '@Grady-Fields'
created_date: '2026-12-25T04:58:20Z'
updated_date: '2026-12-25T16:29:31Z'
field_updated_at:
  status: '2026-12-25T16:29:31.403Z'
  assignee: '2026-12-25T15:21:38.244Z'
  content: '2026-12-25T16:29:31.138Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/theme/theme.go
  - internal/tui/theme/theme_test.go
  - internal/tui/editor/editor.go
  - internal/tui/editor/editor_test.go
  - internal/tui/findbar.go
  - internal/tui/note_editor.go
  - internal/tui/documents_editor.go
  - internal/tui/documents_reader.go
  - internal/tui/viewer_search_test.go
priority: high
type: enhancement
ordinal: 4000
workflow_history:
  - at: '2026-12-25T04:58:21Z'
    status: To Do
  - at: '2026-12-25T15:21:38Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T16:29:31Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-25T16:29:31Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In Notes and Documents, several visible matches are not clearly distinguished, and jumps from rendered views can move focus away from Find. The shared prompt and matching conventions should remain consistent.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Highlight the active occurrence distinctly, including in monochrome, and keep it synchronized with the result counter through next/previous wraparound
- [x] #2 Test multiple hits on one line and an offscreen hit in both directions, including dismissal and stale asynchronous results
- [x] #3 Keep navigation among known matches from rescanning or restyling the whole artifact
- [x] #4 Preserve the shared prompt and do not change Find behavior for other artifact types
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add Theme.ActiveMatch (reverse-video + bold, same match colors) and editor ActiveMatchStyle with active-match overlay taking precedence over other matches/selection/cursor; render uses binary search, no rescan.
2. Add active-aware highlighting in findbar (highlightLinesActive, active ordinal within the visible slice); wire note preview (restyle only old/new active rows on move), document print preview and reader (visible window only, ordinal derived from stored match list).
3. Remove find.blur() on next/previous in note preview, document preview and reader handlers so focus stays in the shared prompt; keep n/N fallback when blurred.
4. Tests: editor same-line multiple hits + wraparound counter sync + monochrome reverse cue; rendered views same-line/offscreen both directions, dismissal clearing styling, stale async reader results ignored; verify no whole-artifact rescan on navigation (existing match lists reused).
5. Run go test ./... and gofmt; check ACs, finalize.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added Theme.ActiveMatch (reverse-video) and editor active overlay; active-aware highlighting in note preview, document print preview and reader using stored match lists (visible window only, note preview restyles only old/new active rows); next/previous in rendered views no longer blur Find. Tests added for same-line, offscreen both directions, dismissal, counter sync; stale async covered by existing TestDocumentReaderSearchIgnoresStaleResults.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Active Find match now uses a distinct Theme.ActiveMatch reverse-video style (monochrome-safe) in the source editor and all rendered views (note preview, document print preview, reader), with the counter derived from the same stored match lists; next/previous in rendered views keep focus in the shared prompt. Navigation reuses stored matches: editor uses binary search per visible char, reader/preview highlight only the visible window, note preview restyles only the old/new active rows. Verification: go test ./... passes; new tests cover same-line hits, offscreen wraparound in both directions, dismissal, and counter sync, with stale async results covered by existing TestDocumentReaderSearchIgnoresStaleResults.
<!-- SECTION:FINAL_SUMMARY:END -->
