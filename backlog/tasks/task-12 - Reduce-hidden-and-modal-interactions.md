---
id: TASK-12
title: Reduce hidden and modal interactions
status: In Progress
assignee: []
created_date: '2026-12-25T04:58:25Z'
updated_date: '2026-12-26T15:09:11Z'
field_updated_at:
  status: '2026-12-26T14:51:24.389Z'
  content: '2026-12-26T15:09:11.169Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - docs/TUI_Design.md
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Several actions depend on hidden modes, single-letter commands, or multi-key sequences. The alternatives should be agreed before implementation and existing shortcuts must not disappear without agreement.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Inventory spreadsheet multi-key and selection commands, Document reader actions and break codes, and Presentation navigation letters
- [x] #2 Propose visible alternatives such as menus, toolbar buttons, or labeled choices, and identify pending states that need on-screen continuations
- [ ] #3 Reach agreement before implementation and retain existing shortcuts unless their removal is explicitly agreed
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Inventory spreadsheet pendingShortcut (d/i) and selecting (v) plus single-letter browse keys, Document reader/Pages keys and the break picker/choicePending/promptBreak paths, and Presentation browse letters, from help bindings and handlers (no code changes).
2. Write the inventory and visible-alternative proposals as a clearly-marked pending-agreement section in docs/TUI_Design.md, identifying pending states that need on-screen continuations and stating that all existing shortcuts are retained until removal is explicitly agreed.
3. Run ./scripts/check.sh, check AC #1 and #2 only, leave AC #3 open, and record the human decisions still needed in task notes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Spike only: no code or shortcut changes. Inventory and proposals recorded in docs/TUI_Design.md under "Hidden and modal interactions (TASK-12 proposal — pending agreement)": spreadsheet d/i pendingShortcut and v selection, Document break picker/choicePending and reader/Pages/rendering-queue states, Presentation navigation letters. AC #3 left unchecked: agreement is a human decision.
Human still needs to decide (see Decisions needed in the doc): (1) d/i picker + sheet-delete confirmation, (2) range-action row and Shift+Arrow/drag entry for v, (3) two-step break picker vs pending-c display + dead promptBreak removal, (4) Preview Pages/section controls and queued-input wording, (5) Presentation transport option (a/b/c) and font-picker save timing, (6) retention confirmation — no inventoried key removed in first pass, (7) small-terminal behaviour for new controls. ./scripts/check.sh passes (exit 0).

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.
<!-- SECTION:NOTES:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-26T15:08:49Z

> Agree the TASK-12 visible alternatives in docs/TUI_Design.md (d/i picker, v range row, two-step break picker, Preview Pages/section controls, Presentation transport a/b/c and font picker) and confirm no inventoried shortcut is removed in the first implementation pass?
<!-- SECTION:QUESTIONS:END -->
