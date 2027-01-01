---
id: TASK-10
title: Refresh forms, dialogs, and controls
status: To Do
assignee: []
created_date: '2026-12-25T04:58:24Z'
updated_date: '2026-12-31T23:34:50Z'
field_updated_at:
  status: '2026-12-31T23:20:05.532Z'
  content: '2026-12-31T23:34:50.799Z'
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
Glyph fix (redo):
1. Build one glyph catalog: enumerate every glyph-bearing surface from docs/TUI_Design.md (controls: dropdown cue, glyph+text toggles, focus markers; frames/borders; help arrows; activity check; editor focus bar; Markdown heading prefixes) with ASCII equivalents, owned in one place instead of scattered literals.
2. Implement the missing glyphs: the collapsed-selector dropdown cue (currently in the design doc only, no Go code) and any control whose glyph was dropped; route renderToggle, renderChoiceRow, picker, confirms, chart form and toolbar pickers through the catalog.
3. Decouple glyph capability from the color profile: NO_COLOR must not strip glyphs, and NoTTY/dumb terminals must get the ASCII set. Compute the decision once at startup behind a test seam, not from a package-init colorprofile.Detect.
4. Prove it in output, not just code: goldens under TrueColor, ANSI256, Ascii and NO_COLOR/dumb, plus a PTY check that frame borders, toggles and the focus bar actually appear; regenerate goldens intentionally.
5. Re-check acceptance criteria only after a human visual check on a capable terminal.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Shared controls in controls.go: visible choice/toggle rows, two-button confirms with hit areas, picker, discard/recovery button rendering. Chart form uses Bar/Line choice and On/Off toggles; Break and page-setup toolbar actions open visible pickers; PDF prompts in all four hosts show Export/Cancel and Overwrite buttons; image crop/resize shows field-specific errors and Apply/Cancel; discard/recovery show Keep/Discard and Recover/Discard/Quit buttons. Typed codes and cycling retained as accelerators (b/l, y/n, p/cb/1c-4c, first letters, second quit press). Evidence: regenerated goldens (spreadsheet-chart-form-after/small, image-crop-small) plus TestControls* integration tests covering narrow terminals (35x12 chart, 40x12 image) and validation focus; hit-area tests assert rects cover exactly the drawn brackets. ./scripts/check.sh passes.

Diagnosis (2026-12-31): glyphs are present in code and goldens (frame borders, toggles, focus bar) and tests pass, but tests force terminalColorProfile=TrueColor, so real detection is unexercised; the dropdown cue is missing from Go code entirely. Likely why glyphs are invisible in testing: NO_COLOR caps the color profile at Ascii, which transliterates every glyph, or glyphs are too sparse/subtle on default screens.
<!-- SECTION:NOTES:END -->

## Comments

<!-- COMMENTS:BEGIN -->
created: 2026-12-31T23:20:05Z

---

Returned to To Do: Glyphs are not present in testing. This task should have implemented the glyph-bearing controls (dropdown cue, glyph+text toggles, focus markers); all acceptance criteria unchecked.

---
<!-- COMMENTS:END -->
