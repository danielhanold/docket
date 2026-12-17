---
id: 597
slug: 'docket-memory-cheap-reader-and-writer-agents-wired-into-fina'
title: 'Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next, and grooming'
status: 'in-progress'
priority: 'medium'
type: 'feat'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-16'
depends_on: [596]
stacked_on:
related: [6, 67, 576]
discovered_from: []
adrs: [5, 41, 45, 12, 167]
spec: 'docs/superpowers/specs/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md'
plan: 'docs/superpowers/plans/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md'
results:
auto_groomable:
hold:
branch_prefix:
branch: 'feat/docket-memory-cheap-reader-and-writer-agents-wired-into-fina'
pr:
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
| Plan | [2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md](../../superpowers/plans/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md) |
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

## Run halted

### 2026-12-17

The Step 6 fix-pass suite gate did not reach a terminal result, so the run stopped before the PR.

- Build gate (Step 5) was green at `dccdc020aa2649bf6a946131587671c1345549e6` (drive `4cc07788c1c033601b389da1cb1de1cb`, PASSED).
- Deep review returned 9 findings (3 important, 6 minor). All were fixed in-branch: `05342c85d` (inline PR review comments in the harvest fetch), `e245b0f50` (results-artifact `change.complete` named as not harvested), `7553fd15c` (stale deferred-harvest and read-path wording in the playbook, glossary and concept docs), `03c8d489e` (minor batch: 19x4 comment and synthetic-agent wording, narrowed "No other agent reads the store", resumed-run reader trigger, archive date in the writer payload, promoted-row shape in writer dedup, "(if any)" on the brainstorm digest).
- ADR-0167 (supersedes ADR-0005) is recorded and in `adrs:`.
- Fix-pass gate drive `ecfe4102706ba5773149536a4c7039e6` returned `HALTED` / `owner-superseded`. Cause: the coordinator's shell capture of the `gate.drive.start` response failed (a caller-contract failure), and the gate contract forbids re-running start to recover. The raw run directory may still show a live supervisor; it was not stopped.

Remedy: resume this change by id. On resume, run one build-owned gate drive at the current feature head `03c8d489e`, record evidence from a PASSED disposition, then continue at Step 6.5 (results) and Step 7 (publish, PR, mark implemented). No code work remains.
