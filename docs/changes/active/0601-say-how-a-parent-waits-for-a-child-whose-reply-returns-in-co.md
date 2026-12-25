---
id: 601
slug: 'say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co'
title: 'Say how a parent waits for a child whose reply returns in-context when the harness dispatches it asynchronously'
status: 'proposed'
priority: 'low'
type: 'fix'
deliverable: 'pr'
created: '2026-12-25'
updated: '2026-12-25'
depends_on: []
stacked_on:
related: [412, 281]
discovered_from: []
adrs: [24, 85]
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
| Artifact | Link |
|---|---|
| ADRs | [ADR-0024](../../adrs/0024-claude-context-fork-skill-dispatch.md), [ADR-0085](../../adrs/0085-critic-verdict-travels-on-one-channel-the-foreground-return.md) |
<!-- docket:artifacts:end -->

## Why

The convention says an in-context dispatch is foreground: the parent actively blocks on the child's return and never yields to wait for a notification. It does not say how to do that when the harness has no blocking dispatch and returns at once with a background child.

Seen once, on 2026-12-25, in a finalize run in another repository (Claude Code reported version at capture: 2.1.358 (Claude Code)). `docket-finalize-change` dispatched `docket-memory-writer` as the skill requires. The harness launched it asynchronously, said the parent would be notified, and said not to read or tail the child's log. The parent polled the log anyway, with shell loops:

- The last loop looked for `"stop_reason":"end_turn"`, up to 40 times, 10 seconds apart. The child had ended by calling its hand-back tool, so the marker probably never appeared (inferred, not checked in the child's raw log).
- The child's reply arrived as a message about 48 seconds into that loop. The harness moved the loop to the background to deliver it.
- The parent submitted both memories and sent its final report, but never stopped the loop. It ran to its limit and kept the parent showing as "waiting on its own background work" for about five minutes after the report.

Nothing was lost: the merge, the archive and the memories were all correct. The cost was time and confusing status messages.

The "actively block" rule rests on the 2026-07-12 update to ADR-0024, that a dispatched agent has no channel to receive a notification. In this run the dispatched agent did receive its child's hand-back message mid-turn, and was later woken by its background loop's completion notice after it had already reported. So that premise may no longer hold for agent dispatch on Claude Code. The forked-skill path was not observed.

## What changes

- Re-check on current Claude Code, for both agent dispatch and forked skills, whether a parent receives a child's hand-back, and whether yielding for it still makes the caller read a half-done run as `completed`.
- State one way for a parent to wait for an in-context reply when dispatch is asynchronous. Likely shape: rely on the hand-back message, and never read or poll the child's log. Settle this against the never-yield rule instead of adding a line that contradicts it.
- Require a parent to stop any background work it started and no longer needs before its final report.
- Apply the rule to every in-context dispatch, not only the memory writer: the memory reader, the auto-groom critic, the rebase resolver and the integration repair agent.
- If the ADR-0024 premise has changed, record that through the ADR workflow.

Build trigger: wait for one more occurrence in any docket agent. If the next three to five runs that dispatch a child for an in-context reply are clean, consider killing this stub.

## Out of scope

- The suite-gate wait and its supervisor, which #412 covers.
- What the memory writer proposes, and how its proposals are submitted.
- Changes to the harness itself.
