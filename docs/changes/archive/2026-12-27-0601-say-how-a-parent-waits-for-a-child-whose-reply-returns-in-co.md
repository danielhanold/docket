---
id: 601
slug: 'say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co'
title: 'Give every docket dispatch one rule for waiting on a child agent'
status: 'done'
priority: 'high'
type: 'fix'
deliverable: 'pr'
created: '2026-12-25'
updated: '2026-12-27'
depends_on: []
stacked_on:
related: [281, 412, 597, 602]
discovered_from: []
adrs: [24, 85, 167, 168]
spec: 'docs/superpowers/specs/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-design.md'
plan: 'docs/superpowers/plans/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md'
results: 'docs/results/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'fix/say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co'
pr: 'https://github.com/danielhanold/docket/pull/466'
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
| Spec | [2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-design.md](../../superpowers/specs/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-design.md) |
| Spec (merged) | [2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-design.md) |
| Plan | [2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md](../../superpowers/plans/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md) |
| Results | [2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-results.md](../../results/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-results.md) |
| ADRs | [ADR-0024](../../adrs/0024-claude-context-fork-skill-dispatch.md), [ADR-0085](../../adrs/0085-critic-verdict-travels-on-one-channel-the-foreground-return.md), [ADR-0167](../../adrs/0167-memory-harvest-at-fresh-closeout-and-workflow-kills-run-by-c.md), [ADR-0168](../../adrs/0168-a-parent-may-end-its-turn-to-wait-for-a-child-agent-a-dispat.md) |
<!-- docket:artifacts:end -->

## Why

Docket's convention tells a parent to block on every child agent and never end its turn to wait. In a Claude Code terminal session a dispatch does not block: it returns at once and the reply arrives later as a message. Nothing says what to do then. This started as a finalize problem, but every skill that dispatches an agent has it.

**Callers mistake a waiting run for a finished one.** A run that pauses on its own background command sends its caller a "waiting on its own background work" notice. The managed instructions say to check the run tracker on any notification, and that check acts on a run that is still alive:

- **#597:** the check took the running test suite away from the live agent. The change halted and had to be resumed.
- **#598:** the same, and the agent had to run a second full suite.
- **2026-11-28:** the check allowed a second agent while the first was alive. The caller chose not to start it.

**Parents invent their own way to wait.** All six local finalize runs that dispatched the memory writer either slept, polled, or reported before the reply arrived. Seven of 17 implement-next runs ran `sleep` commands. Sleeping delays the reply, and leftover commands cause the notices above.

The never-yield rule rests on ADR-0024's 2026-07-12 update: a dispatched agent has no channel to receive a notification. Probes on 2026-12-27 showed that this no longer holds for child agents on current Claude Code, typed forked skills included.

## What changes

- One waiting rule in the convention, used by every dispatch: ask for a dispatch that blocks; otherwise end the turn without reporting, and let the child's report wake the parent.
- Say what to do when something else wakes the parent: a paused child, a failed child, or a message from the person.
- Tell callers not to check the run tracker until the run's final report has arrived.
- In finalize, move the memory step to the very end, after the merge, archive, cleanup, sync and rebuild, so the memory writer cannot block any of them.
- Remove or limit the sentences in other skills that contradict the rule.
- Record the decision in a new ADR and correct the docket memory that rests on the old premise.

## Acceptance criteria

- No docket agent sleeps, polls, or reads a transcript to wait for a child agent.
- A parent sends one final report, after its last child has reported. If the harness forces an earlier one, it says the child is still running.
- A caller does not run `run.verdict` on a notice that the run has not reported yet.
- A paused child finishes its whole task and is never replaced by a second agent.
- In finalize, a memory writer that is slow, fails or never replies does not delay or change the merge, archive, cleanup, integration sync or rebuild. The final report names which memories were saved.
- Checked on real finalize, implement-next and auto-groom runs in a fresh terminal session.

## Out of scope

- How a run waits for the test suite or another command. The gate driver's rules stay as they are; #412 covers the open problem there.
- Changes to the run tracker's verdicts, retry counting, or the dispatch-fallback table.
- A timeout for a child that never replies.
- OpenCode's limit on nested agents, which #602 covers.
- What the memory writer proposes, and its model.

## Reconcile log

### 2026-12-27

Unchanged against `236553f69`. Every quoted sentence and site the spec names was found in current code, #412 is deferred, and #602 (OpenCode nesting) and #603 (post-merge log review) stay separate.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 9c84951a2db5fb0417f3f241ab4278ce4f6c8c03
ran_at:   2026-12-27T07:14:11Z
<!-- docket:build-evidence:end -->
