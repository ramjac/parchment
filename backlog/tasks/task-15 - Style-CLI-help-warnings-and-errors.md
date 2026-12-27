---
id: TASK-15
title: Style CLI help, warnings, and errors
status: Done
assignee: []
created_date: '2026-12-25T04:58:27Z'
updated_date: '2026-12-26T16:55:51Z'
field_updated_at:
  status: '2026-12-26T16:55:51.050Z'
  content: '2026-12-26T16:55:31.389Z'
labels: []
milestone: m-0
dependencies: []
documentation:
  - docs/TUI_Design.md
modified_files:
  - internal/cli/help.go
  - internal/cli/message.go
  - internal/cli/examples.go
  - internal/cli/help_test.go
  - internal/cli/root.go
  - internal/cli/documents.go
  - internal/cli/tui.go
  - cmd/parchment/main.go
  - go.mod
  - go.sum
priority: medium
type: enhancement
ordinal: 15000
workflow_history:
  - at: '2026-12-25T04:58:27Z'
    status: To Do
  - at: '2026-12-26T16:18:40Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T16:55:31Z'
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-26T16:55:51Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cobra's default help is ungrouped and can exceed terminal width; warning/error output is inconsistent. Improve presentation while keeping scripts and AI agents' non-terminal output plain.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Style root help and every subcommand, group flags, wrap long descriptions, and add examples where missing
- [x] #2 Route warnings and errors through one shared formatter and evaluate Fang against custom Cobra templates without replacing Cobra or adding Viper
- [x] #3 Keep help plain when output is non-terminal or NO_COLOR is set
- [x] #4 Test terminal and plain output with injected streams
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Custom Cobra help renderer (no Fang: it replaces Execute and ignores injected streams; adds unwanted completion/manpage/version commands). HelpFunc on root, inherited by subcommands; manual ANSI from theme palette; NO_COLOR/non-tty plain; wrap at terminal width via x/term + COLUMNS fallback 80.
2. Shared warning/error formatter in internal/cli; route drainWarnings, tracking/export/import/PDF warnings, TUI warnings through it; Run() formats returned errors (usage errors get --help hint) and main uses Run.
3. Root command groups (Artifacts/Utilities), flag grouping by purpose, Examples for every leaf command via post-build map, Long for group commands.
4. Tests with injected buffers (plain) plus forced-terminal rendering via detection seam; assert no ANSI in plain, ANSI + wrapping + grouping in styled, every command has example.
5. Run ./scripts/check.sh.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fang evaluated (v1.0.0 in module cache): rejected — fang.Execute takes over execution, ignores injected SetOut/SetErr streams used by tests, and adds completion/manpage/version commands plus signal handling. Custom Cobra HelpFunc/FlagErrorFunc templates keep Cobra, injected streams, and no new dependency (lipgloss/x/term already present).

Verified: ./scripts/check.sh passes (gofmt, vet, build, race tests). Plain help/error output checked with injected buffers; styled help checked under a pseudo-TTY via script(1) and NO_COLOR=1 under the same TTY. Examples verified for every command by TestEveryCommandHasExampleAndShort.
<!-- SECTION:NOTES:END -->
