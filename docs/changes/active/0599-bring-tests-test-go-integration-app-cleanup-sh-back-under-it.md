---
id: 599
slug: 'bring-tests-test-go-integration-app-cleanup-sh-back-under-it'
title: 'Bring tests/test_go_integration_app_cleanup.sh back under its time budget'
status: 'in-progress'
priority: 'low'
type: 'perf'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-23'
depends_on: []
stacked_on:
related: [487]
discovered_from: [595]
adrs: []
spec: 'docs/superpowers/specs/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-design.md'
plan: 'docs/superpowers/plans/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md'
results:
auto_groomable:
hold:
branch_prefix:
branch: 'perf/bring-tests-test-go-integration-app-cleanup-sh-back-under-it'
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
| Spec | [2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-design.md](../../superpowers/specs/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-design.md) |
| Plan | [2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md](../../superpowers/plans/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md) |
<!-- docket:artifacts:end -->

## Why

The suite's budget report prints "SERIAL CONFIRMED OVER BUDGET" for tests/test_go_integration_app_cleanup.sh: it takes 82s when run alone against a 60s threshold. It was seen during change 595's build but that change did not cause it. A budget line never fails the run, so nothing else will force a fix, and the test slows every full suite run.

## What changes

Split the cleanup integration tests into three files by topic: ordinary cleanup, stacked-change cleanup, and leftover-branch and results-artifact cleanup. Only test names, wrapper files and budget rows change; the tests themselves stay the same.

The file has no single slow test. It holds 22 tests that mostly build their own real git repository, about 81s in total. Split three ways, each file takes 23–29s and gets a budget of 30–35s, below the current 40s.

The budget report should then show no confirmed breach for any of the three files.

## Out of scope

- Speeding up the tests or sharing setup between them.
- Raising the budget instead of splitting.
- Changing the suite runner's budget policy, or other tests' budgets.

## Reconcile log

### 2026-12-23

Unchanged against `origin/main` 00d5aa87f: the file still holds the 22 `TestIntegrationFinalizeCleanup*` tests the spec lists, and the two new prefixes collide with no existing shard prefix.

## Run halted

### 2026-12-23

The build role halted on Task 3 of 3: its standard-tier worker returned `BLOCKED` (unsafe condition). The plan requires solo timings of each wrapper on a quiet machine (no other `docket development test` running, 1-minute load at or below 4), but other changes' full-suite gates were running throughout (from `.worktrees/stop-testcapabilitysurface-flagging-prose-that-follows-docke` and `.worktrees/fix-two-glossary-entries-for-automatic-ticket-updates`); load was 29–52 on 11 CPUs. No reading was taken.

State left for resume:

- Tasks 1 and 2 are committed on `perf/bring-tests-test-go-integration-app-cleanup-sh-back-under-it`: `fc1dd413c` (stacked-change shard, provisional 35s row) and `b90b0108f` (leftover shard, provisional 30s row). The 22 tests split 9/8/5; the name-only diff check, repoguard, and the integration contract passed.
- Task 3 Step 2 (the retitled header of `tests/test_go_integration_app_cleanup.sh`) is an uncommitted edit in the worktree; no stray commit exists. `tests/runtime-budgets.tsv` still has the old 40s cleanup row.
- The worker may still have a background wait armed for a quiet machine. Confirm it is gone (and that HEAD is still `b90b0108f`) before resuming.

To resume: on a quiet machine, re-dispatch change 599 by id; Task 3 times each wrapper serially, sizes rows with `max(10, ceil5(real)+5)`, and commits the header and TSV. No build gate, review, or PR has run.
