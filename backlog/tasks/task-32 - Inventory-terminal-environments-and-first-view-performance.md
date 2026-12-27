---
id: TASK-32
title: Inventory terminal environments and first-view performance
status: Done
assignee: []
created_date: '2026-12-25T04:58:40Z'
updated_date: '2026-12-27T01:32:04Z'
field_updated_at:
  status: '2026-12-27T01:32:04.355Z'
  content: '2026-12-27T01:31:34.279Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - AGENTS.md
  - docs/Performance_Baselines.md
modified_files:
  - internal/tui/render.go
  - internal/tui/render_test.go
  - internal/tui/model.go
  - internal/tui/termimg/termimg.go
  - internal/tui/termimg/termimg_test.go
  - internal/tui/testdata/reader-open-pty.go
  - docs/Performance_Baselines.md
  - go.mod
  - go.sum
priority: low
type: spike
ordinal: 32000
workflow_history:
  - at: '2026-12-25T04:58:41Z'
    status: To Do
  - at: '2026-12-27T00:42:50Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T01:31:34Z'
    checked: {ac: [1, 2]}
  - at: '2026-12-27T01:32:04Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After 1.0 terminal validation, determine whether unresponsive terminals, multiplexers, remote sessions, or CI environments still have user-visible startup or first-view problems before changing query strategy.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Inventory unresponsive terminals, multiplexers, remote sessions, and CI environments
- [x] #2 Measure time to first usable view across artifact types and reconsider capability-query strategy only if user-visible problems are found
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Inventory capability detection: termimg.DetectProtocol (env-only, TMUX guard), colorprofile.Detect at package init and in Bubble Tea (terminfo + tmux info subprocess), tea.RequestBackgroundColor / synchronized-output queries, keyboard enhancement, CI/non-TTY path
2. Demonstrate suspected startup blocks with a hanging fake tmux in PATH and a non-TTY run; check STY/screen and SSH env handling
3. Generalize the Linux PTY harness (never replies to queries) for env variants and markers, measure first usable view for note/document/spreadsheet/presentation fixtures
4. Fix only verified user-visible problems (e.g. multiplexer guards, subprocess-free color profile), add tests, record no-query strategy decision
5. Record inventory and measurements in docs/Performance_Baselines.md; run ./scripts/check.sh
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Inventory and PTY measurements recorded in docs/Performance_Baselines.md (TASK-32 section). Harness generalized with --marker and env overrides (--term/--tmux/--sty/--ssh-tty/--term-program/--kitty-window-id/--color-term/--ci) and Ctrl+C quit (novel now opens in Edit). First content 80x24, 3 runs: note 0.30-0.36s, spreadsheet 0.30-0.33s, presentation 0.34-0.36s, novel 0.36-0.40s; dumb/tmux/screen/SSH/kitty variants 0.36-0.43s, no query wait (harness never replies).

Fixes: env-only color profile (internal/tui/render.go terminalColorProfileFor + tea.WithColorProfile in Run) removing two colorprofile.Detect calls that ran tmux info with no timeout; STY guard in termimg.DetectProtocol matching TMUX. Tests: render_test.go, termimg TestDetectProtocol STY cases.

Residual upstream issue (human/upstream follow-up, not fixed in-repo): charm.land/lipgloss/v2 package init calls colorprofile.Detect -> tmux info with no timeout, so a hanging tmux server still blocks even --help before any app code runs (verified with fake hanging tmux + SIGQUIT stack dump). Removing it needs an upstream fix or dropping lipgloss. Physical/live tmux, screen, and Kitty-over-SSH checks still need a human (see TASK-14/TASK-18).
<!-- SECTION:NOTES:END -->
