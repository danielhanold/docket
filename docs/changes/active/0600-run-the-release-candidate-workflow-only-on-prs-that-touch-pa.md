---
id: 600
slug: 'run-the-release-candidate-workflow-only-on-prs-that-touch-pa'
title: 'Run the release-candidate workflow only on PRs that touch packaging or installation'
status: 'proposed'
priority: 'medium'
type: 'chore'
deliverable: 'pr'
created: '2026-12-23'
updated: '2026-12-27'
depends_on: []
stacked_on:
related: [317, 361]
discovered_from: [598]
adrs: []
spec: 'docs/superpowers/specs/2026-12-27-run-the-release-candidate-workflow-only-on-prs-that-touch-pa-design.md'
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
| Artifact | Link |
|---|---|
| Spec | [2026-12-27-run-the-release-candidate-workflow-only-on-prs-that-touch-pa-design.md](../../superpowers/specs/2026-12-27-run-the-release-candidate-workflow-only-on-prs-that-touch-pa-design.md) |
<!-- docket:artifacts:end -->

## Why

The `release-candidate` GitHub workflow runs on almost every PR and needs GitHub's shared Apple silicon Macs twice: once for the full suite (`source-gate`) and once for the Apple silicon smoke test. When GitHub has none free, the job gives up after 15 minutes and the PR goes red although nothing is wrong with it. This happened on 3 of the last 59 finished runs (2026-11-09, and twice on 2026-12-23).

Most of these runs add little. Docket's own gate already runs the full suite on the developer's machine before a PR opens, and few PRs change how docket is packaged or installed.

## What changes

Narrow the workflow's pull-request trigger to packaging and installer files. Over the last 70 merged PRs that would have started it 10 times instead of 65.

Keep starting it by hand before every release, where it still runs the full suite, the packaging, and all four smoke tests. Manual runs also gain the upgrade test (install an older build, then upgrade it), which today runs only on PRs.

Remove comments that cite a deleted test file.

## Acceptance criteria

- A PR that touches no packaging or installer files does not start the workflow.
- A PR that touches them still runs every job, including the upgrade test.
- The workflow can still be started by hand for a release candidate, and that run includes the upgrade test on all four platforms.

## Out of scope

- Retrying automatically when GitHub has no Mac available.
- Changing which machines the jobs use, or what the full-suite job runs.
- Moving the full suite to Linux.
