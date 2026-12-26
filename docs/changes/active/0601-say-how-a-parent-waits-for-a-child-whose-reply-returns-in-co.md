---
id: 601
slug: 'say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co'
title: 'Stop finalize from sleeping and polling while the memory agent runs'
status: 'proposed'
priority: 'high'
type: 'fix'
deliverable: 'pr'
created: '2026-12-25'
updated: '2026-12-26'
depends_on: []
stacked_on:
related: [412, 281, 597]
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

After a merge, `docket-finalize-change` dispatches `docket-memory-writer` and needs its reply to save the memories. The convention tells the parent to block on the child and never yield. Claude Code has no blocking dispatch here: it starts the writer in the background, returns at once, and says the parent will be notified. Nothing in the skill says what to do then, so each finalize agent makes up its own wait, usually `sleep` or a loop over the writer's transcript, which the harness says not to read.

All six finalize runs that dispatched the writer, found by searching the local transcripts on 2026-12-26 (Claude Code 2.1.355 and 2.1.358). Times are seconds after the writer was dispatched. "Other" is a second repository.

| Run | How the parent waited | Writer done | Reply reached parent | Report sent | Leftover wait ended |
|---|---|---|---|---|---|
| #598 | Three transcript polls; the last one worked | 100 | 100 | 133 | none |
| #593 | `sleep 100` | 56 | 88 | 114 | 124 |
| #599 | `sleep 5`, a message to the writer, `sleep 90` | 59 | 85 | 93 | 111 |
| Other #16 | Two short checks, then a transcript loop of up to 400 s | 81 | 98 | 124 | 435 |
| Other #18 | Did not wait; sent its report first | 41 | 41 | 10, follow-up at 57 | none |
| Other #13 | A transcript loop, one check, then `sleep 240` | 93 | 101 | 142 | 277 |

What this shows:

- **Five of six runs polled or slept.** The one that did not finished fastest.
- **Sleeping delays the reply.** In all four runs that were still sleeping or looping when the writer finished, the reply arrived 8 to 32 seconds late, each time about 64 seconds into the command. It looks as if the harness only interrupts a running command after about a minute (inferred from the timing).
- **The wait outlives the work.** In those same four runs the parent never stopped its command. It kept the finished agent showing as "waiting on its own background work" for 10 to 311 seconds after the report, then woke the agent once more for nothing.
- **Transcript polling gives false matches.** Two runs matched the `MEMORY_PROPOSALS` example in the writer's own instructions and took it for the reply.
- **Not waiting works, with one flaw.** In the #18 run the parent ended its turn, was woken by the writer's reply, and saved the memory. But its report had already gone out saying there was no memory yet.

No memory, merge or archive was lost in any run. The cost is time on every finalize, wasted turns, and a status that makes a finished run look unfinished. The writer itself needs 41 to 100 seconds, so a fixed sleep is always a guess.

The never-yield rule rests on the 2026-07-12 update to ADR-0024: a dispatched agent has no channel to receive a notification. In all six runs the dispatched finalize agent did receive its child's reply, and in the #18 run it was woken by it after ending its turn. That premise no longer holds for agent dispatch on current Claude Code. Forked skills were not observed.

## What changes

- Tell `docket-finalize-change` exactly how to handle the memory writer when dispatch returns before the writer is done: take the reply from the message the harness delivers. Never `sleep`, never poll, never read the writer's transcript.
- Do the remaining finalize work, such as cleanup and the integration sync, while the writer runs. #593 and #599 already did this on their own.
- Settle what the parent does once only the writer is left, and how its caller learns about the memories (see Open questions).
- Require the parent to stop any background command it started before it sends its final report.
- Bring the convention's never-yield rule in line with this for the memory writer, and record the changed ADR-0024 premise through the ADR workflow.
- Keep the step best-effort: a writer that never replies costs one report line and never holds up the closeout.

## Acceptance criteria

- A finalize run that dispatches the memory writer runs no `sleep`, no polling loop, and no read of the writer's transcript.
- No background command from the memory step is still running when the final report is sent.
- The writer's proposals are saved, and the caller is told which memories were recorded.
- A writer that fails or never replies does not delay or change the outcome of the merge, archive or cleanup.
- Checked on real finalize runs on current Claude Code, with the same timings recorded as in the table above.

## Out of scope

- Other agents whose reply returns in-context: the memory reader, the auto-groom critic, the rebase resolver and the integration repair agent. They may have the same gap, and need their own change if it is seen there.
- The memory writer after a kill, unless the finalize wording carries over unchanged.
- The suite-gate wait and its supervisor, which #412 covers.
- What the memory writer proposes, and its model.
- Changes to the harness itself.

## Open questions

- When only the writer is left, should finalize end its turn and be woken by the reply, or send its report at once and follow up with the memories? Ending the turn worked in the #18 run, but the caller must not read the first stop as the end of the run.
- Would it be simpler to take the writer out of finalize's path, for example by having the top-level session dispatch it after finalize reports, or by letting the writer save its own proposals? The second breaks today's rule that the writer performs no docket operations.
- What do the other supported harnesses do: does dispatch block there, and does the same wording work?
