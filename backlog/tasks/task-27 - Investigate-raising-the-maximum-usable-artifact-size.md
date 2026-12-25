---
id: TASK-27
title: Investigate raising the maximum usable artifact size
status: To Do
assignee: []
created_date: '2026-12-25T04:58:37Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
priority: medium
type: spike
ordinal: 27000
workflow_history:
  - at: '2026-12-25T04:58:37Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The 16 MiB file cap is independent of reader, editor, and expanded-content limits; increasing one limit alone would not ensure larger files are usable.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Measure first useful screen, navigation, and peak RSS for larger varied files including media and structured content; identify the limit/resource reached
- [ ] #2 Review file, rendered-output, expanded-content, line, block, media, and editor limits together and change only with evidence and clear errors
- [ ] #3 Verify open, supported editing, save, recovery, and history at and above each boundary without altering source on refusal
- [ ] #4 Keep source-position and reopen-position restoration as separate design work
<!-- AC:END -->
