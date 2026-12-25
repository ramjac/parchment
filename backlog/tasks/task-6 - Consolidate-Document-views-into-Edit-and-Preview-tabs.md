---
id: TASK-6
title: Consolidate Document views into Edit and Preview tabs
status: To Do
assignee: []
created_date: '2026-12-25T04:58:22Z'
updated_date: '2026-12-25T04:59:25Z'
field_updated_at:
  content: '2026-12-25T04:59:25.408Z'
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
priority: high
type: enhancement
ordinal: 6000
workflow_history:
  - at: '2026-12-25T04:58:22Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Documents currently split reading, source editing, and paginated print preview across three views. Consolidate the rendered views without losing the reader's progressive loading, search, bounded windows, or resource limits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Open existing documents in Edit with the outline; combine reader and print preview into Preview with a page-layout toggle
- [ ] #2 Preserve progressive loading, bounded windows, background search, and explicit resource limits; run Pages layout as a cancellable Bubble Tea command off the update path
- [ ] #3 Open the 843 KB us-history fixture in Edit and the 3.3 MB war-and-peace fixture in Preview with a notice instead of editor failure; compare first-frame times with docs/Performance_Baselines.md
- [ ] #4 Verify tab switches preserve cursor, selection, viewport, and outline; Preview shows unsaved drafts; Ctrl+P exports the draft from either tab; outline/link navigation works in Preview
- [ ] #5 Verify Pages is lazy, cancellable, and unavailable with an explanation for war-and-peace; Close confirmation and recovery-draft behavior work from either tab
- [ ] #6 Keep saved-file actions unavailable with an explanation while edits are unsaved
- [ ] #7 Update the User Guide, intentionally reviewed goldens, Technical Guide where needed, and AGENTS.md to describe the shipped behavior
<!-- AC:END -->
