---
id: TASK-21
title: Publish and validate a Parchment agent skill
status: In Progress
assignee: []
created_date: '2026-12-25T04:58:32Z'
updated_date: '2026-12-26T19:15:40Z'
field_updated_at:
  status: '2026-12-26T18:51:11.780Z'
  content: '2026-12-26T19:15:40.664Z'
labels: []
milestone: m-1
dependencies: []
documentation:
  - docs/User_Guide.md
decisions:
  - decision-3
modified_files:
  - skills/parchment/SKILL.md
  - internal/cli/skill_test.go
  - docs/User_Guide.md
priority: low
type: feature
ordinal: 21000
workflow_history:
  - at: '2026-12-25T04:58:32Z'
    status: To Do
  - at: '2026-12-26T18:51:11Z'
    from: To Do
    status: In Progress
  - at: '2026-12-26T19:11:01Z'
    checked: {ac: [2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
An agent skill can teach reliable CLI and MCP use, but its location and installation method require a project decision.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Agree on where the skill lives and how users install it
- [x] #2 Cover file-first rules, stdin conventions, common workflows, and overwrite safety
- [x] #3 Test skill command and flag references against the actual command tree
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Decide location/installation: publish single-file skill at skills/parchment/SKILL.md (not developer-only .agents/skills), install by copying or symlinking into an agent skills directory; record as a proposed backlog decision and link it.
2. Write SKILL.md covering file-first rules, stdin conventions, common CLI/MCP workflows, and overwrite safety, using only verified command/flag/MCP-tool references.
3. Add internal/cli/skill_test.go that parses SKILL.md and validates every parchment invocation against the real Cobra tree (command path, aliases, flags/shorthands) and the MCP tool list.
4. Document installation in docs/User_Guide.md next to the MCP section; run narrow tests then ./scripts/check.sh.
5. Check AC #2 and #3 only if verified; leave AC #1 unchecked pending human acceptance of the proposed location decision.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Proposed location decision recorded as decision-3 (proposed, not accepted): skills/parchment/SKILL.md, installed by copy/symlink. AC #1 left unchecked pending human acceptance.

Published skills/parchment/SKILL.md covering file-first rules, stdin conventions, common CLI/MCP workflows, and overwrite safety; added internal/cli/skill_test.go validating frontmatter, every parchment invocation/flag against the Cobra tree (including aliases/inherited flags), required topics, and the 20 MCP tool names. Negative-tested the validator with a bogus flag (fails as expected). Smoke-tested the skill examples end-to-end with the built binary in a temp HOME. Documented install in docs/User_Guide.md. AC #1 left unchecked: location decision is recorded only as proposed decision-3; a human must accept it (or choose another location) before it counts as agreed.

Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task In Progress. Review the open acceptance criteria.
<!-- SECTION:NOTES:END -->
