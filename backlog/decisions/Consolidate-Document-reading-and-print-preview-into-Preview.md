---
id: decision-1
title: Consolidate Document reading and print preview into Preview
date: '2026-12-25T04:59:16Z'
status: accepted
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
Documents currently expose a reader, source editor, and paginated print preview, with two rendered views that overlap and confuse the Edit/Preview model.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
Use one Preview tab for rendered document viewing, with a page-layout toggle, and open existing documents in Edit with the outline.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
The Preview must preserve progressive reader loading, bounded windows, background search, and resource limits. New and recovered drafts continue to open in Edit.
<!-- SECTION:CONSEQUENCES:END -->

