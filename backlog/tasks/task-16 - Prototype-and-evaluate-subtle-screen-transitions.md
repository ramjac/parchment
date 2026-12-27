---
id: TASK-16
title: Prototype and evaluate subtle screen transitions
status: In Progress
assignee: []
created_date: '2026-12-25T04:58:28Z'
updated_date: '2026-12-26T17:27:25Z'
field_updated_at:
  status: '2026-12-26T16:55:55.579Z'
  content: '2026-12-26T17:27:25.279Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/tui/presentation.go
  - internal/tui/presentation_test.go
  - internal/tui/model.go
  - internal/config/config.go
  - internal/config/config_test.go
  - internal/cli/tui.go
  - docs/TUI_Design.md
  - docs/User_Guide.md
priority: low
type: spike
ordinal: 16000
workflow_history:
  - at: '2026-12-25T04:58:28Z'
    status: To Do
  - at: '2026-12-26T16:55:55Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T17:26:08Z'
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Reader, editor, and preview switches currently redraw immediately. Explore a focused transition without assuming animation is always useful; Parchment already uses Harmonica for slide transitions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Identify candidate transitions and prototype one while preserving focus, cursor, selection, and view state
- [x] #2 Keep input responsive and handle resize, rapid navigation, graphics, and small terminals safely; assess reduced-motion or immediate alternatives
- [ ] #3 Review recordings and real-terminal behavior together and agree where transitions help and whether animation controls are needed
- [ ] #4 Implement only agreed changes with deterministic completion, cancellation, and state-preservation tests; keep immediate switching where animation harms usability
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Evaluate candidates: reuse Harmonica horizontal wipe for presentation Edit/Preview (both sides render synchronously as text); keep Notes/Document switches immediate (async/whole-buffer preview render, graphics, editor focus risk).
2. Add reduced_motion config ([tui] reduced_motion, PARCHMENT_REDUCED_MOTION) gating all presentation transitions.
3. Generalise presentation transition state to tab switches: capture outgoing frame before switching, blend in View only, input/state untouched, generation-guarded ticks, resize/leave/non-nav keys cancel, rapid toggles retarget from visible frame.
4. Add deterministic tests: completion, cancellation on resize/quit/retarget, small-terminal/media/reduced-motion guards, cursor/selection/focus/view preservation.
5. Record evaluation in docs/TUI_Design.md; AC3 human recording/real-terminal review left for a human.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Prototype: Presentation Edit/Preview now reuses the Harmonica slide wipe; switch is immediate and only View blends the captured frame. Notes/Documents stay immediate (async/whole-buffer preview). Added [tui] reduced_motion / PARCHMENT_REDUCED_MOTION gating slide and tab transitions; guards for <40x10, image slides, pending/prompt/help/embedded editor. Deterministic tests cover completion, retarget, resize cancellation, reduced-motion/media/small, cursor/selection/focus/top preservation.

HUMAN CHECK NEEDED (AC3/AC4): review a real-terminal recording of slide + Edit/Preview transitions (incl. reduced_motion on/off, small terminal, image slide, rapid F5 toggling) and agree whether the wipe helps and whether any further animation controls are needed before treating the prototype as final. AC3 and AC4 left unchecked.

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.
<!-- SECTION:NOTES:END -->
