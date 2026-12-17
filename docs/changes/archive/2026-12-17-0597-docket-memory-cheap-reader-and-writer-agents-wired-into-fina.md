---
id: 597
slug: 'docket-memory-cheap-reader-and-writer-agents-wired-into-fina'
title: 'Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next, and grooming'
status: 'done'
priority: 'medium'
type: 'feat'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-17'
depends_on: [596]
stacked_on:
related: [6, 67, 576]
discovered_from: []
adrs: [5, 41, 45, 12, 167]
spec: 'docs/superpowers/specs/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md'
plan: 'docs/superpowers/plans/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md'
results: 'docs/results/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'feat/docket-memory-cheap-reader-and-writer-agents-wired-into-fina'
pr: 'https://github.com/danielhanold/docket/pull/462'
ticket_provider:
ticket_id:
ticket_url:
blocked_by:
reconciled: true
---

## Artifacts

<!-- docket:artifacts:start (generated — do not hand-edit) -->
| Artifact | Link |
|---|---|
| Spec | [2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md](../../superpowers/specs/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md) |
| Spec (merged) | [2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md) |
| Plan | [2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md](../../superpowers/plans/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md) |
| Results | [2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-results.md](../../results/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-results.md) |
| ADRs | [ADR-0005](../../adrs/0005-close-out-only-harvest.md), [ADR-0041](../../adrs/0041-learnings-findings-directory-and-promotion-valve.md), [ADR-0045](../../adrs/0045-auto-capture-is-best-effort.md), [ADR-0012](../../adrs/0012-docket-status-script-vs-model-boundary.md), [ADR-0167](../../adrs/0167-memory-harvest-at-fresh-closeout-and-workflow-kills-run-by-c.md) |
<!-- docket:artifacts:end -->

## Why

The Bash version wrote lessons automatically at close-out; the Go port dropped that, and since then almost nothing has been recorded. Reading is also expensive: plan-writer (Opus, high effort) reads the store, implement-next reads it again at review, auto-groom reads it on Opus, and groom-next at the session model.

Choosing relevant memories and distilling a lesson from a PR thread are small, bounded jobs. Running both on a cheap pinned agent that loads no docket skill brings automatic memory back and cuts what reading costs today.

## What changes

- Two new agents, `docket-memory-reader` and `docket-memory-writer`: no skills, metadata-scoped, pinned on every harness to the cheap model each harness already uses for `status`.
- The writer runs after a fresh finalize closeout (reading the archived record, results file, spec and the PR thread the parent fetched) and after an applied `change.kill` by a docket agent; it returns proposed memories as JSON, and the parent submits them through `memory.record` / `memory.update`.
- The reader runs once per piece of work (implement-next before planning, reused at review; groom-next and auto-groom before brainstorming) and returns relevant memories verbatim; no expensive agent reads the store directly any more.
- Memory work is best-effort everywhere: a new fallback posture and one shared rule, so a failure costs one report line and never changes how a run ends.
- A new ADR supersedes ADR-0005's close-out-only harvest; prose that forbids automatic memory writes changes with it.

## Out of scope

- Harvesting changes closed without a docket agent present (hand-merged PRs closed by the sweep, shell-typed kills) or a finalize run that crashed before the harvest.
- Automatic promotion and merging existing memories; both stay human.
- Any further change to what `memory.record` / `memory.update` accept.

## Reconcile log

### 2026-12-16

Unchanged against main d3ba02159: #596 has landed (memoryNotice still carries the deferred-harvest text, 17 agents in agents/). One scope note: docs/reference/skills-and-agents.md also states the seventeen-agent count and is updated with the other count sites.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 03c8d489eba049e203690615033076d864978976
ran_at:   2026-12-17T00:33:22Z
<!-- docket:build-evidence:end -->
