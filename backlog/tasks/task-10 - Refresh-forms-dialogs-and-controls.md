---
id: TASK-10
title: Refresh forms, dialogs, and controls
status: To Do
assignee: []
created_date: '2026-12-25T04:58:24Z'
updated_date: '2026-12-31T23:20:05Z'
field_updated_at:
  status: '2026-12-31T23:20:05.532Z'
  content: '2026-12-31T23:20:05.532Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/controls.go
  - internal/tui/controls_test.go
  - internal/tui/controls_integration_test.go
  - internal/tui/spreadsheet_charts.go
  - internal/tui/spreadsheet_charts_test.go
  - internal/tui/spreadsheet.go
  - internal/tui/spreadsheet_print.go
  - internal/tui/documents.go
  - internal/tui/documents_editor.go
  - internal/tui/documents_reader.go
  - internal/tui/documents_test.go
  - internal/tui/note_print.go
  - internal/tui/note_editor.go
  - internal/tui/model.go
  - internal/tui/presentation.go
  - internal/tui/presentation_print.go
  - internal/tui/images.go
  - internal/tui/image_help.go
  - internal/tui/testdata/spreadsheet-chart-form-after.golden
  - internal/tui/testdata/spreadsheet-chart-form-small.golden
  - internal/tui/testdata/image-crop-small.golden
priority: medium
type: enhancement
ordinal: 10000
workflow_history:
  - at: '2026-12-25T04:58:24Z'
    status: To Do
  - at: '2026-12-26T04:10:10Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T05:27:01Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-26T05:32:56Z'
    from: In Progress
    status: Done
  - at: '2026-12-31T23:19:56Z'
    unchecked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-31T23:20:05Z'
    from: Done
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Existing forms and prompts rely on cycled text values and typed codes. Apply the controls contract while preserving familiar accelerators where useful.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Apply the contract to spreadsheet chart type, Document Break, page setup and toolbar controls, PDF path prompts, image crop/resize, and discard/overwrite/recovery confirmations
- [ ] #2 Replace typed codes and cycled values with visible choices while retaining existing codes as optional accelerators
- [ ] #3 Provide before/after evidence for each form, including validation errors and a narrow terminal
- [ ] #4 Test mouse hit areas against the controls' drawn extents
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add shared controls: visible choice/toggle rows, confirm buttons with hit areas, field-error helpers (controls.go + tests)
2. Chart form: replace typed type/yes-no fields with choice/toggle rows, keep b/l and y/n accelerators, focus first invalid field
3. Document Break and page-setup toolbar: visible pickers replacing typed codes/cycling, retaining p/cb/1c-4c and first-letter accelerators
4. PDF prompts: visible Export/Cancel and Overwrite confirm buttons in all four hosts, y/n accelerators retained
5. Image crop/resize: field-specific validation, focus first invalid, Apply/Cancel buttons; confirm dialogs use buttons
6. Discard and recovery: visible Keep/Discard and Recover/Discard/Quit choices with accelerators retained
7. Tests: mouse hit areas vs drawn extents, narrow-terminal and validation-error Views for each form; regenerate goldens; run ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Shared controls in controls.go: visible choice/toggle rows, two-button confirms with hit areas, picker, discard/recovery button rendering. Chart form uses Bar/Line choice and On/Off toggles; Break and page-setup toolbar actions open visible pickers; PDF prompts in all four hosts show Export/Cancel and Overwrite buttons; image crop/resize shows field-specific errors and Apply/Cancel; discard/recovery show Keep/Discard and Recover/Discard/Quit buttons. Typed codes and cycling retained as accelerators (b/l, y/n, p/cb/1c-4c, first letters, second quit press). Evidence: regenerated goldens (spreadsheet-chart-form-after/small, image-crop-small) plus TestControls* integration tests covering narrow terminals (35x12 chart, 40x12 image) and validation focus; hit-area tests assert rects cover exactly the drawn brackets. ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->

## Comments

<!-- COMMENTS:BEGIN -->
created: 2026-12-31T23:20:05Z

---

Returned to To Do: Glyphs are not present in testing. This task should have implemented the glyph-bearing controls (dropdown cue, glyph+text toggles, focus markers); all acceptance criteria unchecked.

---
<!-- COMMENTS:END -->
