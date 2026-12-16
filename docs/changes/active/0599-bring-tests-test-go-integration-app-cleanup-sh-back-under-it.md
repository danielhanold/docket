---
id: 599
slug: 'bring-tests-test-go-integration-app-cleanup-sh-back-under-it'
title: 'Bring tests/test_go_integration_app_cleanup.sh back under its time budget'
status: 'proposed'
priority: 'low'
type: 'perf'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-16'
depends_on: []
stacked_on:
related: []
discovered_from: [595]
adrs: []
spec:
plan:
results:
auto_groomable:
hold:
branch_prefix:
branch:
pr:
ticket_provider:
ticket_id:
ticket_url:
blocked_by:
reconciled: false
---

## Artifacts

<!-- docket:artifacts:start (generated — do not hand-edit) -->
<!-- docket:artifacts:end -->

## Why

The suite's budget report prints "SERIAL CONFIRMED OVER BUDGET" for tests/test_go_integration_app_cleanup.sh: it takes 82s when run alone against a 60s threshold. It was seen during change 595's build but that change did not cause it. A budget line never fails the run, so nothing else will force a fix, and the test slows every full suite run.

## What changes

Find where the test spends its time and cut it under the threshold, for example by trimming redundant setup or splitting the test. If the test genuinely needs the time, raise its budget with a recorded reason. Re-run the budget report to confirm the line is gone.

## Out of scope

Changing the suite runner's budget policy for other tests.
