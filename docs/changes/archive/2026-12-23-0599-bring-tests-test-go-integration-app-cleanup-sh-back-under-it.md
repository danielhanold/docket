---
id: 599
slug: 'bring-tests-test-go-integration-app-cleanup-sh-back-under-it'
title: 'Bring tests/test_go_integration_app_cleanup.sh back under its time budget'
status: 'done'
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
results: 'docs/results/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'perf/bring-tests-test-go-integration-app-cleanup-sh-back-under-it'
pr: 'https://github.com/danielhanold/docket/pull/465'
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
| Spec (merged) | [2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-design.md) |
| Plan | [2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md](../../superpowers/plans/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md) |
| Results | [2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-results.md](../../results/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-results.md) |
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

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: bf2b38c7e4440173dab2cec56399fa3d57857001
ran_at:   2026-12-23T21:24:36Z
<!-- docket:build-evidence:end -->
