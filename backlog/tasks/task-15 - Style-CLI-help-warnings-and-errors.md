---
id: TASK-15
title: Style CLI help, warnings, and errors
status: To Do
assignee: []
created_date: '2026-12-25T04:58:27Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
priority: medium
type: enhancement
ordinal: 15000
workflow_history:
  - at: '2026-12-25T04:58:27Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cobra's default help is ungrouped and can exceed terminal width; warning/error output is inconsistent. Improve presentation while keeping scripts and AI agents' non-terminal output plain.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Style root help and every subcommand, group flags, wrap long descriptions, and add examples where missing
- [ ] #2 Route warnings and errors through one shared formatter and evaluate Fang against custom Cobra templates without replacing Cobra or adding Viper
- [ ] #3 Keep help plain when output is non-terminal or NO_COLOR is set
- [ ] #4 Test terminal and plain output with injected streams
<!-- AC:END -->
