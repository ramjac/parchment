---
id: decision-2
title: Keep log viewing out of the TUI
date: '2026-12-25T04:59:26Z'
status: accepted
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
Parchment's log file is intended to remain inspectable with ordinary tools, and the planned log renderer can serve users through the CLI.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
Logs are not viewable in the TUI; users read them with `parchment logs`, a pager, Glow, or a text editor.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
The log file stays plain text or JSON with no terminal escape sequences; log presentation belongs in the CLI command.
<!-- SECTION:CONSEQUENCES:END -->

