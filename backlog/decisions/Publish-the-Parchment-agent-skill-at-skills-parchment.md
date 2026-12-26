---
id: decision-3
title: Publish the Parchment agent skill at skills/parchment
date: '2026-12-26T19:00:51Z'
status: proposed
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
TASK-21 needs a user-facing agent skill teaching CLI and MCP use. The existing .agents/skills directory holds developer-only review skills for this repository, not installable user content.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
Publish one Agent-Skills file at skills/parchment/SKILL.md in the repository root. Users install it by copying or symlinking the skills/parchment directory into their agent skills directory (for example ~/.agents/skills/parchment or ~/.claude/skills/parchment, or a project-level equivalent).
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
The skill is versioned with the CLI/MCP surface it documents and validated by a test against the real command tree. Installation is a plain copy/symlink with no installer, package, or Parchment subcommand; the skill must be re-copied or re-linked after updating the checkout.
<!-- SECTION:CONSEQUENCES:END -->

## Alternatives

<!-- SECTION:ALTERNATIVES:BEGIN -->
Rejected: .agents/skills/parchment (developer-only, not a user install target); a parchment skill subcommand or release archive (extra surface before a demonstrated need); embedding the skill in the binary (no demonstrated need, and plain files stay inspectable).
<!-- SECTION:ALTERNATIVES:END -->

