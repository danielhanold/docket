---
id: 168
slug: 'a-parent-may-end-its-turn-to-wait-for-a-child-agent-a-dispat'
title: 'A parent may end its turn to wait for a child agent; a dispatched agent never does so to wait for a command'
status: 'Accepted'
date: '2026-12-27'
supersedes: []
reverses: []
relates_to: [24, 85, 167]
change: 601
---

## Context

Docket's rule was that a dispatched or forked parent never ends its turn to wait for a child, because it has no channel to receive a notification (ADR-0024, first "Update — 2026-07-12"). In a Claude Code terminal session that rule cannot be followed: a dispatch does not block, and nothing said what to do instead.

What the harnesses do, from local transcripts (Claude Code 2.1.330 to 2.1.358) and throwaway probes on 2026-12-27:

| Where | What a dispatch does | Ending the turn to wait for a live child |
|---|---|---|
| Claude Code terminal, dispatched agent | returns at once | works: about 100 real turns, no reply lost |
| Claude Code terminal, typed forked skill | returns at once | works: woken by the reply, one correct final report |
| Claude Code desktop app, from the main session | returns at once | works |
| Claude Code desktop app, from inside an agent | blocks, returns the reply | not needed |
| Claude Code headless (`claude -p`), from inside an agent | blocks, returns the reply | not needed |
| Cursor | docket requests a blocking launch | not needed (read from the rule files, not run) |
| OpenCode 1.19.6, once nested agents are allowed (#602) | blocks, returns the reply | not needed |
| OpenCode 1.19.6, experimental background subagents on | returns at once if background is requested | loses the reply: the waiting line becomes the final report |

One case breaks on Claude Code. A child that ends its turn while only its own background command is running is no longer counted as active, so a dispatched parent that ends its turn again is forced to report immediately. This halted a real run on 2026-11-29 while its build worker was still active in the worktree. In the probes, a parent that ended its turn again lost the child's reply to the wrong session. A parent that messaged the child first and then ended its turn received the reply. A main session is not affected: it can always end its turn.

Two kinds of harm followed from the old rule:

- Callers ran the run tracker's verdict on live runs, because a pause notice looked like a completion notice. For change 597 (2026-12-17) the verdict took the running test suite away from the live agent, and the change halted. For change 598 (2026-12-23) it did the same, and the agent was then refused its own worktree and started a second full suite. On 2026-11-28 a verdict granted `run-retry-once` while the first run was alive; the caller chose not to use it.
- Parents invented ways to wait. Among local runs that dispatched a child, all 6 finalize runs slept, polled, or reported before the reply arrived, and 7 of 17 implement-next runs ran `sleep` commands.

## Decision

A parent may end its turn to wait for a child agent. A dispatched or forked agent never ends its turn to wait for a command.

There is one waiting rule for every docket dispatch, owned by the convention's *Waiting for a dispatched agent*. A child has returned when its final report has reached the parent; a launch acknowledgement or a notice that it has not reported yet is not a return.

1. Ask for a blocking dispatch wherever the harness offers one.
2. If the child was launched in the background, end the turn without sending a final report and let the child's report wake the parent.
3. A dispatched or forked agent, parent or child, never ends its turn while a command of its own is running.
4. When a child pauses on its own background work, a dispatched or forked parent messages that child to carry on before ending its turn again. A main session just ends its turn again.
5. Never sleep, poll, or read the child's transcript to wait, and never start a second child for one that has not reported.
6. A caller runs `run.verdict` only after the run's final report has reached it, or after a notice that the run failed or was stopped.
7. Finalize runs the memory writer last, after the rebuild, so a writer that is slow or never replies holds up nothing else but the final report.

What this replaces:

- ADR-0024's first "Update — 2026-07-12": the never-yield rule for a parent waiting on a child, and its premise that a fork has no channel to receive a notification. The rest of ADR-0024 stands.
- The "while the dispatcher actively blocks" part of ADR-0085's decision. Its single channel (the critic's final report), its ban on message-back as a verdict channel, and its bounded no-verdict posture stand.

Both ADRs stay Accepted. A caller still never treats a bare `completed` as proof and never adopts a child's uncommitted files.

## Consequences

- Every dispatch waits the same way on every supported harness, without sleeping, polling, or transcript reading.
- A caller no longer mistakes a paused run for a finished one, so it does not take away a live run's test suite or spend its only retry.
- In finalize, merge, archive, cleanup, integration sync, and rebuild are finished before the memory writer starts.
- Prose-contract tests prove the rule's text is present, not that agents follow it. Agent behavior is checked in fresh sessions after merge.

Known limits:

- A child that hangs without failing holds up the final report. There is no timeout; a blocking dispatch had none either. In finalize it also holds up the memories of any later change in the same run.
- OpenCode with experimental background subagents loses the reply if an agent requests background anyway. Asking for a blocking dispatch avoids it. OpenCode's development docs say subagents will always run in the background, so #602 re-runs the probe on that version.
- In headless mode, a workflow launched as a skill instead of an agent can return its waiting line as its result. Such a run is untracked, and this decision does not address it.
- Codex is best-effort. There the end of a role's turn is the end of its run, so only the blocking path works.

## Alternatives considered

- **Change only how the memory writer is waited for.** Smaller, but it leaves the run-tracker harm in place and two rules that contradict each other.
- **Report first and send the memories later.** Two reports per finalize, and a caller may stop at the first.
- **Run the memory writer during cleanup, before the sync and rebuild.** A writer that hangs would hold up the sync and rebuild, and on harnesses where a dispatch blocks, the cleanup too.
- **Take the memory writer out of finalize.** Every caller would need an extra step, or the writer would submit its own proposals, which ADR-0167 rejected.
- **Ignore a paused child and keep waiting.** The first draft of this rule. The probe showed that a dispatched parent loses the reply.
