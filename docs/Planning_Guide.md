# Planning Guide

## Source of truth

Open and planned work is tracked in the [Backlog](../backlog/). Its tasks
contain work scope, status, acceptance criteria, and release milestone
assignments. Accepted project-wide choices belong in Backlog decisions.
Use the `backlog` CLI to create and update these records; do not edit task or
decision Markdown directly.

The `Parchment 1.0` and `Parchment 2.0` milestones distinguish release
readiness and improvements to existing capabilities from deferred features
and large-artifact investigations.

## Durable project guidance

Keep requirements that apply across future work in the appropriate durable
reference rather than duplicating them in task records:

- [Agent and contributor guidelines](../AGENTS.md) define architecture,
  safety, performance, and repository conventions.
- [TUI Design Contract](TUI_Design.md) defines interaction and visual
  behavior.
- [Technical Guide](Technical_Guide.md) defines artifact formats and
  persistence invariants.
- [Performance Baselines](Performance_Baselines.md) records saved workloads,
  measurements, and their limitations.

## Recording new work

Search the Backlog before creating a record. Create one task per distinct
actionable item, with self-contained context and testable acceptance criteria.
Use task questions and answers for unresolved choices specific to that task,
and use drafts for ideas that are not yet ready to plan. Record a project
decision only after a choice has been accepted and will guide future work.
