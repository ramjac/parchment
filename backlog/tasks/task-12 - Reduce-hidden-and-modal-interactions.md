---
id: TASK-12
title: Reduce hidden and modal interactions
status: Done
assignee: []
created_date: '2026-12-25T04:58:25Z'
updated_date: '2026-12-29T23:11:04Z'
field_updated_at:
  status: '2026-12-29T23:11:04.810Z'
  content: '2026-12-29T23:11:04.810Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - docs/TUI_Design.md
  - internal/tui/controls.go
  - internal/tui/documents.go
  - internal/tui/documents_editor.go
  - internal/tui/documents_help.go
  - internal/tui/documents_reader.go
  - internal/tui/documents_tabs_test.go
  - internal/tui/documents_test.go
  - internal/tui/presentation.go
  - internal/tui/presentation_help.go
  - internal/tui/presentation_test.go
  - internal/tui/spreadsheet.go
  - internal/tui/spreadsheet_tabs_test.go
  - internal/tui/spreadsheet_test.go
  - internal/tui/viewer_search_test.go
  - internal/tui/testdata/document-image-small-reader.golden
  - internal/tui/testdata/presentation-chart-fallback.golden
  - internal/tui/testdata/presentation-image.golden
  - internal/tui/testdata/presentation-transition.golden
  - internal/tui/testdata/presentation.golden
priority: medium
type: spike
ordinal: 12000
workflow_history:
  - at: '2026-12-25T04:58:26Z'
    status: To Do
  - at: '2026-12-26T14:51:24Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T15:08:42Z'
    checked: {ac: [1, 2]}
  - at: '2026-12-29T22:14:41Z'
    checked: {ac: [3]}
  - at: '2026-12-29T23:11:04Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Several actions depend on hidden modes, single-letter commands, or multi-key sequences. The alternatives should be agreed before implementation and existing shortcuts must not disappear without agreement.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Inventory spreadsheet multi-key and selection commands, Document reader actions and break codes, and Presentation navigation letters
- [x] #2 Propose visible alternatives such as menus, toolbar buttons, or labeled choices, and identify pending states that need on-screen continuations
- [x] #3 Reach agreement before implementation and retain existing shortcuts unless their removal is explicitly agreed
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Inventory spreadsheet pendingShortcut (d/i) and selecting (v) plus single-letter browse keys, Document reader/Pages keys and the break picker/choicePending/promptBreak paths, and Presentation browse letters, from help bindings and handlers (no code changes).
2. Write the inventory and visible-alternative proposals as a clearly-marked pending-agreement section in docs/TUI_Design.md, identifying pending states that need on-screen continuations and stating that all existing shortcuts are retained until removal is explicitly agreed.
3. Run ./scripts/check.sh, check AC #1 and #2 only, leave AC #3 open, and record the human decisions still needed in task notes.

4. Implement as proposed: spreadsheet d/i picker (sheet-delete confirmation), v range row + Shift+Arrow/drag + Formulas indicator; Document single break picker with visible pending-c, remove promptBreak, Pages/section controls, queued-input wording; Presentation option (a) transport row toggled by H, font picker saving on selection, Find-dependent n in strip. Retain every inventoried shortcut. Run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Spike only: no code or shortcut changes. Inventory and proposals recorded in docs/TUI_Design.md under "Hidden and modal interactions (TASK-12 proposal — pending agreement)": spreadsheet d/i pendingShortcut and v selection, Document break picker/choicePending and reader/Pages/rendering-queue states, Presentation navigation letters. AC #3 left unchecked: agreement is a human decision.
Human still needs to decide (see Decisions needed in the doc): (1) d/i picker + sheet-delete confirmation, (2) range-action row and Shift+Arrow/drag entry for v, (3) two-step break picker vs pending-c display + dead promptBreak removal, (4) Preview Pages/section controls and queued-input wording, (5) Presentation transport option (a/b/c) and font-picker save timing, (6) retention confirmation — no inventoried key removed in first pass, (7) small-terminal behaviour for new controls. ./scripts/check.sh passes (exit 0).

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.

Decision recorded (human): sheet deletion needs a confirmation dialog. The d/i picker approval itself is still open, as are decisions 2-7.

Decisions recorded (human): (2) Shift+Arrow and mouse-drag entry points for spreadsheet v approved. (3) Document breaks: keep a single picker (visible pending-c continuation, not two-step); remove the dead promptBreak path. (5) Presentation: option (a) slim transport row, plus a toggle to show/hide the row — CONFLICT: h is currently previous-slide (presentation_help.go:7, presentation.go:758), and retention (6) was confirmed, so the toggle key needs re-choosing; font-picker save timing still open. (6) Retention confirmed: no inventoried key removed in first pass. (7) Small-terminal behaviour deprioritised — do not block on it. Still open: d/i picker approval, decision 4 (Preview Pages/section controls + queued-input wording), h-toggle key, font-picker save timing.

Agreement reached: implement as proposed. Remaining sub-decisions resolved by proposal defaults: d/i labelled picker approved, v range-action row approved, Presentation transport row toggle on H (Shift+H) + clickable control (h stays previous-slide), font picker saves on selection. AC #3 agreement satisfied; checking it now, implementation follows in this task.

Implemented as agreed. Spreadsheet: d/i use a labelled picker (invalid keys stay), sheet deletion confirms, v shows a range line with distinct anchor, Shift+Arrow and mouse-drag entry, Formulas indicator. Document: single break picker with visible pending-c continuation (arrows/Enter work), promptBreak removed, narrow Preview shows Pages/section controls in the shortcuts row, queued-input wording. Presentation: slim transport row toggled by H, font picker saving on selection, n Find meaning annotated in the strip. No inventoried shortcut removed. ./scripts/check.sh passes.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented TASK-12 visible alternatives as agreed: spreadsheet d/i picker with sheet-delete confirmation and v range row/Shift+Arrow/drag, Document pending-c continuation + promptBreak removal + Pages/section controls + queued-input wording, Presentation transport row (H toggle) + font picker. No shortcut removed. Verification: ./scripts/check.sh passes (gofmt, vet, build, go test -race ./...); new tests cover picker invalid-key, sheet-delete confirmation, Shift+Arrow/drag, pending-c arrows, control line, transport H/font picker. Visual evidence: goldens regenerated for transport row, strip annotation, and narrow-reader control line.
<!-- SECTION:FINAL_SUMMARY:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-26T15:08:49Z

> Agree the TASK-12 visible alternatives in docs/TUI_Design.md (d/i picker, v range row, two-step break picker, Preview Pages/section controls, Presentation transport a/b/c and font picker) and confirm no inventoried shortcut is removed in the first implementation pass?

Answered 2026-12-29T22:14:25Z

> Approved as proposed, with the sub-decisions below. No inventoried shortcut is removed in the first implementation pass.

### Q2

Asked 2026-12-29T21:13:41Z

> Decision 4 (Document Preview Pages/section controls + queued-input wording): approve the proposal as written — labelled Pages control in the Preview header showing current state and unavailability reason, clickable previous/next-section controls only when the outline pane is hidden, and Rendering… N inputs queued wording? Or choose: (i) Pages control only, no section buttons; (ii) section buttons always visible, not only when outline is hidden; (iii) keep unavailability as a transient status line only, no persistent reason; (iv) different queued wording (count only / no count / different text).

Answered 2026-12-29T22:14:25Z

> Approved as proposed: labelled Pages control in the Preview header (state + persistent unavailability reason), clickable prev/next-section controls only when the outline pane is hidden, and Rendering… N inputs queued wording.

### Q3

Asked 2026-12-29T21:13:51Z

> Presentation transport-row toggle: h cannot be used — it is already previous-slide (retention confirmed in decision 6). Pick a toggle key (e.g. H, t, or Ctrl+H) or drop the keyboard toggle and keep only a clickable hide/show control on the row? Also: font-picker save timing — save on selection (as f does today) or only on explicit apply?

Answered 2026-12-29T22:14:25Z

> h is taken by previous-slide, so the transport-row toggle uses H (Shift+H) plus a clickable hide/show control on the row. Font picker saves on selection, as f does today.
<!-- SECTION:QUESTIONS:END -->
