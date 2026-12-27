---
id: 605
slug: 'test-docket-s-whole-workflow-on-opencode-v2'
title: 'Test docket''s whole workflow on OpenCode v2'
status: 'proposed'
priority: 'medium'
type: 'chore'
deliverable: 'results-artifact'
created: '2026-12-27'
updated: '2026-12-27'
depends_on: [604]
stacked_on:
related: [195, 513, 604]
discovered_from: [604]
adrs: []
spec: 'docs/superpowers/specs/2026-12-27-test-docket-s-whole-workflow-on-opencode-v2-design.md'
plan:
results:
auto_groomable:
hold: true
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
| Spec | [2026-12-27-test-docket-s-whole-workflow-on-opencode-v2-design.md](../../superpowers/specs/2026-12-27-test-docket-s-whole-workflow-on-opencode-v2-design.md) |
<!-- docket:artifacts:end -->

## Why

Making docket's OpenCode files work on v2 (#604) was checked only up to loading: the plugin loads and the agents are listed. No model request has gone through docket's files and no docket workflow has run on v2, so we do not know whether it works.

## What changes

- Run the whole lifecycle (capture, auto-groom, implement, finalize, status, ADR) on OpenCode v2 in two throwaway repositories, one shared and one private, driven by an agent.
- Record the model and effort each agent actually ran with.
- Have a human check the interactive skills in the OpenCode terminal app.
- Report each failure as a follow-up.

## Acceptance criteria

- A results file says pass, fail or not tested for every lifecycle step, in both a shared and a private repository.
- It lists all 19 agents as ran, with the model and effort seen, or as not exercised.
- Every failure is listed with its message and as a follow-up.
- The private repository's PR and branch are checked for anything naming docket.
- The interactive checks are written as human actions with exact steps.

## Out of scope

- Fixing what the run finds.
- Forcing agents the lifecycle does not reach.
- The upgrade guide, release and tested claim that #513 covers.
- Model tuning (#195), OpenCode v1 and Codex.

## Why on hold

Needs a person first: after #604 merges, reinstall docket and restart OpenCode's service.
