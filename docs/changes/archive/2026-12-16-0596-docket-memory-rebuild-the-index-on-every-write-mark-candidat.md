---
id: 596
slug: 'docket-memory-rebuild-the-index-on-every-write-mark-candidat'
title: 'Docket memory: rebuild the index on every write, mark candidates, and show pending promotions'
status: 'done'
priority: 'medium'
type: 'feat'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-16'
depends_on: [595]
stacked_on:
related: [6, 67]
discovered_from: []
adrs: [41, 12, 32]
spec: 'docs/superpowers/specs/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-design.md'
plan: 'docs/superpowers/plans/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat.md'
results: 'docs/results/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'feat/docket-memory-rebuild-the-index-on-every-write-mark-candidat'
pr: 'https://github.com/danielhanold/docket/pull/461'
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
| Spec | [2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-design.md](../../superpowers/specs/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-design.md) |
| Spec (merged) | [2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-design.md) |
| Plan | [2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat.md](../../superpowers/plans/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat.md) |
| Results | [2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-results.md](../../results/2026-12-16-docket-memory-rebuild-the-index-on-every-write-mark-candidat-results.md) |
| ADRs | [ADR-0041](../../adrs/0041-learnings-findings-directory-and-promotion-valve.md), [ADR-0012](../../adrs/0012-docket-status-script-vs-model-boundary.md), [ADR-0032](../../adrs/0032-positive-off-state-empty-is-a-wiring-bug.md) |
<!-- docket:artifacts:end -->

## Why

Docket memory lost every mechanical part it had in the Bash version. Nothing rebuilds its index, so the index is already wrong: two updates on 2026-10-16 changed hooks that `README.md` never picked up. The record operation can't mark a memory `candidate`, no skill can tell whether docket memory is on, and nothing reports how many memories wait for a human to promote them (65 today).

This change brings those parts back as deterministic Go, with no agents and no skill wiring, so the follow-up agents change lands on an index that is already kept fresh.

## What changes

- A pure Go index renderer, keeping the Bash renderer's row format with a new header; `memory.record` and `memory.update` rebuild `docs/changes/memory/README.md` in the same commit (update only when the bytes change).
- `memory.record` and `memory.update` accept an optional `promotion_state` of `retained` or `candidate`; `promoted` stays a human edit.
- `repository.prepare`'s startup context says whether docket memory is on.
- `docket status` shows how many memories await promotion, as visibility only.
- The standing "deferred" notice narrows to the automatic harvest.

## Out of scope

- The reader and writer agents and every skill change (the follow-up change).
- A cap, index-drift detection or repair, and any automatic promotion.
- An earlier-harvest check: each change is harvested at most once, so it would guard nothing.

## Reconcile log

### 2026-12-16

Unchanged against `main` 135be6fe7: #595 rename has landed; spec names (memory_ops.go memoryRecordOp/memoryUpdateOp, memory.enabled, memoryNotice) match current code.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 192cd30740e7ae54946817bfe4dc84ed88492623
ran_at:   2026-12-16T20:13:03Z
<!-- docket:build-evidence:end -->
