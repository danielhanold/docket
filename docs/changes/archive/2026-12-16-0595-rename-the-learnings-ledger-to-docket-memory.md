---
id: 595
slug: 'rename-the-learnings-ledger-to-docket-memory'
title: 'Rename the learnings ledger to docket memory'
status: 'done'
priority: 'medium'
type: 'refactor'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-16'
depends_on: []
stacked_on:
related: [6, 67, 372]
discovered_from: []
adrs: [129, 41, 166]
spec: 'docs/superpowers/specs/2026-12-16-rename-the-learnings-ledger-to-docket-memory-design.md'
plan: 'docs/superpowers/plans/2026-12-15-rename-the-learnings-ledger-to-docket-memory.md'
results: 'docs/results/2026-12-15-rename-the-learnings-ledger-to-docket-memory-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'refactor/rename-the-learnings-ledger-to-docket-memory'
pr: 'https://github.com/danielhanold/docket/pull/460'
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
| Spec | [2026-12-16-rename-the-learnings-ledger-to-docket-memory-design.md](../../superpowers/specs/2026-12-16-rename-the-learnings-ledger-to-docket-memory-design.md) |
| Spec (merged) | [2026-12-16-rename-the-learnings-ledger-to-docket-memory-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-16-rename-the-learnings-ledger-to-docket-memory-design.md) |
| Plan | [2026-12-15-rename-the-learnings-ledger-to-docket-memory.md](../../superpowers/plans/2026-12-15-rename-the-learnings-ledger-to-docket-memory.md) |
| Results | [2026-12-15-rename-the-learnings-ledger-to-docket-memory-results.md](../../results/2026-12-15-rename-the-learnings-ledger-to-docket-memory-results.md) |
| ADRs | [ADR-0129](../../adrs/0129-collision-free-docket-vocabulary.md), [ADR-0041](../../adrs/0041-learnings-findings-directory-and-promotion-valve.md), [ADR-0166](../../adrs/0166-config-keys-may-be-renamed-behind-an-obsolete-tombstone.md) |
<!-- docket:artifacts:end -->

## Why

Docket keeps a store of lessons from past builds, today called the "learnings ledger", one "finding" per file. Two follow-up changes bring back its automatic writing and add cheap reader and writer agents. Renaming first means nothing new (two agents, a status line, an index renderer) is born with a name that is about to change.

The new names: the store is **docket memory** ("docket's memory store"), and one item is **a memory**. It is the same concept other agent tools call memory (Claude Code, ChatGPT, Windsurf, mem0, GitHub Copilot); this one belongs to the repository. The rename also ends a clash: "finding" today means both a lesson and every validation result docket reports.

## What changes

- Mechanical rename across the CLI (`docket memory record|update`), operation ids (`memory.record|update`), wire values, finding codes, Go identifiers, skills, agents, docs and guards, following one naming rule. The spec carries the full token table.
- `learnings.enabled` and the inert `learnings.cap` become decode-only obsolete tombstones; `memory.enabled` replaces the first, and there is no cap.
- A new ADR narrows ADR-0129's Decision 9 so a config key may be renamed when the old key becomes a tombstone that names the new one.
- Retired-vocabulary seal rows for the old operation ids and CLI spellings.
- An Important human step after merge moves `docs/changes/learnings/` to `docs/changes/memory/` on the `docket` branch and deletes the `LEARNINGS.md` stub.

## Out of scope

- Any behavior: index rendering, candidate marking, agents, automatic writing (the two follow-up changes).
- Renaming memory-file frontmatter fields or agent names.
- Rewriting historical records (archived changes, specs, plans, results, Accepted ADRs, frozen legacy captures).
- Registering the already-unregistered refusal codes.

## Reconcile log

### 2026-12-16

Unchanged against main 52759996c. The rename targets (learning_ops.go, cli/learning.go, domain/learning.go, references/learnings.md) are all still present; the recent leak-check and ticket-update commits add no conflicting scope. The build re-derives the site list from a whole-repo grep, which also catches any learnings tokens those commits introduced.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: fc051e259bd9ce697bd49a1e2fc1e55d78f38ffb
ran_at:   2026-12-16T04:04:59Z
<!-- docket:build-evidence:end -->
