<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0601 — Give every docket dispatch one rule for waiting on a child agent](../../changes/archive/2026-12-27-0601-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md)**
<!-- docket:backlink:end -->

# One rule for waiting on a dispatched agent

## Problem

Docket's skills tell a parent to dispatch a child agent "foreground", and the convention says the parent must block and may never end its turn to wait. In a Claude Code terminal session a dispatch does not block. It returns at once and says the parent will be notified. The rule cannot be followed there, and nothing says what to do instead. Two kinds of harm follow.

**A caller mistakes a waiting run for a finished one.** This is the serious one. When a run pauses on its own background command, its caller gets a notice that it is "waiting on its own background work". The managed run-tracker block says to run `run.verdict` when a completion notification arrives, so callers do. While the run is alive, that verdict acts on it:

| Run | What the early verdict did |
|---|---|
| 597, 2026-12-17 | Took the running test suite away from the live agent (`owner-superseded`). The change halted and needed a resume. |
| 598, 2026-12-23 | Took the test suite away again. The agent was then refused its own worktree (`worktree-busy`), started a second full suite, and finished. |
| A run on 2026-11-28 | Granted `run-retry-once` while the first run was alive. The caller chose not to start a second agent in the same worktree. |

**A parent invents its own way to wait.** Among local runs that dispatched a child, all 6 finalize runs either slept, polled, or reported before the reply arrived, and 7 of 17 implement-next runs ran `sleep` commands. Sleeping delays the reply, and the leftover commands cause the notices above.

## What the harnesses do

Observed in local transcripts (2.1.330 to 2.1.358) and with throwaway probes on 2026-12-27.

| Where | What a dispatch does | Ending the turn to wait for a live child |
|---|---|---|
| Claude Code terminal, dispatched agent | returns at once | works: about 100 real turns, no reply lost |
| Claude Code terminal, typed forked skill | returns at once | works: woken by the reply, one correct final report |
| Claude Code desktop app, from the main session | returns at once | works |
| Claude Code desktop app, from inside an agent | blocks, returns the reply | not needed |
| Claude Code headless (`claude -p`), from inside an agent | blocks, returns the reply | not needed |
| Cursor | docket requests a blocking launch | not needed (from the rule files, not run) |
| OpenCode 1.19.6, once nested agents are allowed (#602) | blocks, returns the reply | not needed |
| OpenCode, experimental background subagents on | returns at once if background is requested | **loses the reply**: the waiting line becomes the final report |

One case breaks on Claude Code: a child that ends its turn while only its own background command is running. The harness no longer counts that child as active, so a dispatched parent that ends its turn again is forced to report immediately. This halted a real run on 2026-11-29 with its build worker still active in the worktree. A main session is not affected: it can always end its turn, and the child wakes itself when its command finishes. The probes compared two responses from a dispatched parent:

- End the turn again: forced to report at once, and the child's reply later went to the wrong session.
- Message the child, then end the turn: the child counts as active again, and its reply reached the parent. With the message quoted in the rule below, two children on different models, each with a four-step task and no hint that a message might come, finished every step and did not pause again.

## Goals

- Every docket dispatch waits the same way, on every supported harness.
- No sleeping, polling or transcript reading to wait for a child agent.
- Nobody treats a waiting run as a finished one.

## Not goals

- How a run waits for a test suite or another command. The gate driver's rules, and `docket-status`'s own rule for a sweep that is moved to the background, stay as they are.
- Changes to Go operations, run-tracker verdicts, retry counting, or the dispatch-fallback table.
- A timeout for a child that never replies. A blocking dispatch has none today.
- Running children in parallel.

## The rule

A short titled paragraph in the convention, *Waiting for a dispatched agent*, replaces the "Foreground means the parent *actively blocks*…" sentence in *Composition*. Every "foreground" in the skills takes its meaning from it.

**Foreground** means: until the child has returned, do nothing that depends on it or touches what it is working on. **A child has returned when its final report has reached you.** A launch acknowledgement is not a return, and neither is a notice that it has not reported yet.

1. **Ask for a blocking dispatch** wherever the harness offers one. If the reply comes back with the call, carry on.
2. **If the child was launched in the background, end your turn** and let its report wake you. First finish only the work the dispatch site allows meanwhile, which is none unless it says so, and make sure no command of your own is still running. Do not send your final report. Leave one plain line saying what you are waiting for. If the report has already reached you, do not wait.
3. **When something wakes you:**
   - *The report of the child you are waiting for:* continue. Ignore a late report from a child you already treated as failed. A later notice that only repeats it is not a second reply. If you resumed the child, its next report is a new one.
   - *A notice that the child is waiting on its own background work and has not reported:* the child is healthy and still working. If you are the main session, end your turn again. If you were dispatched or forked yourself, first send that child this message, once for each such notice: "Do not end your turn while a command of yours is running: block until it exits, then carry on with your task from where you were. Send your final report only when the whole task is finished." There is no limit on these notices, because they count pauses, not failures.
   - *A notice that the child failed or was stopped:* it returned nothing usable. Follow the site's own handling for that. If the site has none, use its unavailable-dispatch posture, except that `inline` becomes a halt. Before halting for `docket-adr`, re-sync and check git: the ADR may already be recorded.
   - *A message from the person or your caller:* handle it normally. The child is still pending.
4. **Never** sleep, poll, read the child's transcript, or watch git or files for its result. Never dispatch a second child because the first has not answered. While a child is running, dispatch is not "unavailable": no fallback applies, and its work is never done inline.
5. **If you were dispatched or forked, never end your turn while a command of your own is running,** whether you are the parent or the child. If the harness moves your command to the background, keep blocking on that same command with foreground calls until it exits, as the site's own rule for that command says.
6. **If the harness makes you report before the child has returned,** say that the child is still running and name it. Never present the child's work as finished. Record a halt where the workflow has one, except for the memory reader and writer: those cost their one report line and never change the outcome.

The caller's side stays: a bare `completed` is not proof, git state is, and a child's uncommitted files are never adopted.

## Where it changes

**The rule and its callers**

- `skills/docket-convention/SKILL.md`: the rule above. In *Composition*, "(the parent suspends until the child returns)" and "on the same blocking terms" point at it. In *Docket memory*, the best-effort rule's "never … a wait" becomes "never a wait beyond the child's own reply". Read literally today, it tells finalize to skip the reply.
- `cursor-rules/run-tracker.md`, step 2: replaced by the tested wording under *Run tracker step* below.
- The committed `AGENTS.md` block is regenerated on the same branch, because a test compares it with the generator.

**Sites that change behavior**

- `skills/docket-finalize-change/SKILL.md`: the *Memory harvest* paragraph leaves step 9 and becomes a new step 13, after the rebuild. See *Finalize order* below.
- `skills/docket-convention/references/memory.md`, *Harvest*: a waiting step between the payload and parsing. It covers the two kill paths too.
- `skills/docket-auto-groom/SKILL.md`: Step 3's "never-yield rule" pointer, *Receiving the verdict*, and *No-verdict posture* follow the rule. The no-verdict steps start only when the critic has returned without a legible verdict or has failed. The re-dispatch no longer requires a mechanism that blocks, and the final abstain is stated directly instead of being called a failed dispatch. The verdict is still only the critic's final report.
- `agents/docket-auto-groom-critic.md`: "blocking on it" becomes "waiting for it".
- `agents/docket-integration-repair.md`: add step 5 of the rule, since it runs whole suites. `docket-build-task` already has it.

**Sentences that contradict the rule**

- `skills/docket-build/SKILL.md`: *Reading a worker's return* and *Halting conditions* halt on a missing outcome. That applies to a worker that has returned or failed, not to one that has not reported yet. The paragraph "This does not relax the never-yield rule for dispatched subagents" is limited to waiting for a gate. Clause 4 keeps its rule but not its reason, "has no such channel": a gate is a command, and step 5 applies.
- `skills/docket-implement-next/references/fix-pass.md`, "may still be **running**", and `skills/docket-implement-next/SKILL.md` step 4, "On a malformed return": the same limit.
- `skills/docket-finalize-change/SKILL.md`: step 4's "you have no such channel", and step 5's "a dispatched agent never yields", are limited to gates.

**Records and docs**

- A new ADR: a parent may end its turn to wait for a child agent, and a dispatched agent never ends its turn to wait for a command. It replaces ADR-0024's 2026-07-12 never-yield update and the "dispatcher actively blocks" part of ADR-0085's decision. Both get dated pointers to it.
- Docket memory `yielded-worker-return-closes-every-door`: its *Apply* section is corrected, not only its history, because agents receive *Apply* word for word. Never racing or replacing a child that may still be running stands. What changes is that a pause is not a malformed return, and messaging that same child is the way back in.
- The glossary's *Dispatch* entry, `docs/concepts/run-tracker.md`, `references/agent-layer.md`, and the "forked children never yield" cell in `docs/comparison/ai-native-sdlc-playbook.md`.
- Generated copies through `go generate ./internal/assets/`, plus harness golden files. The frozen snapshots in `internal/install/legacydata/` are not edited.

## Finalize order

Merging matters more than keeping memories, so the memory writer runs last: merge, archive, ticket update, cleanup, integration sync, rebuild, then memories, then the one final report. Nothing runs alongside the writer, and nothing but the report comes after it. This holds on harnesses where a dispatch blocks and on those where it does not.

Step 13, as tested:

> ### 13. Memory harvest — last, best-effort
>
> Dispatch the memory writer only after steps 10–12 have finished or been skipped, so a writer that is slow, fails, or never replies has nothing left to block. For each change this run closed out with a fresh `done-archived`, `stacked-merged`, or `root-archived`, one change at a time: read `../docket-convention/references/memory.md` *Harvest* now (blocking), dispatch `docket-memory-writer` with outcome `merged` under the convention's *Docket memory* best-effort rule, wait by the convention's *Waiting for a dispatched agent*, and submit its proposals. Never for a `root-archived` result's `carried_ids`, never after `already-closed-out`, and never after `contended`, `blocked`, or `unknown`. A run that halted on a later change still harvests the changes it closed out. The line you leave while waiting states the merge, cleanup, sync, and rebuild outcomes and that only the memories are pending. If step 12 replaced the binary, run the capability bootstrap again before submitting. The harvest's lines go in the final report and never change the disposition.

`TestFinalizeRebuildContract` checks that the rebuild follows the sync, and nothing there forbids a step after the rebuild. Add a check that the memory step comes after it.

**Tested on 2026-12-27**, before the build. The test used copies of the finalize and convention skills carrying this text and the rule above, Opus 5.5 at low effort (the installed pin at the time), a stand-in `docket` binary that records each call, a throwaway repository with a rebuild rule, and a scripted memory writer. Each run started after step 9.

| Memory writer | Where | Cleanup, sync and rebuild | Result |
|---|---|---|---|
| Normal | terminal | done before the writer started | memory saved, one report |
| Normal | headless | done before the writer started | memory saved, one report |
| Normal, two changes in one run | terminal | done before the first writer started | writers ran one after the other, both saved, one report |
| Replies without a proposals block | terminal | done before the writer started | one report, "Memory not written" with the reason |
| Reports its own failure | terminal | done before the writer started | same |
| Cannot start (model does not exist) | terminal | done before the writer started | same |
| Hangs | terminal | done before the writer started | waiting line names the finished steps; no report before the test ended |
| Hangs | headless | done before the writer started | blocked in the dispatch; no report before the test ended |

No finalize agent slept, polled, or started a second writer. In two of the three Opus 5.5 runs that saved a memory, the agent skipped the repeated capability bootstrap, without harm. If the rebuilt binary ever rejects the submission, the cost is one report line.

Six of the eight cases were repeated on Opus 5.6 at low effort, the pin since the reinstall on 2026-12-27, with the same results: every case except the headless normal writer and the writer that reports its own failure. Both runs that saved memories repeated the bootstrap first.

Not covered: real Git and GitHub effects, a real memory writer, a run that halts partway through a batch, and Cursor.

## Run tracker step

Step 2 of the managed block becomes:

> 2. The run has returned when its **final report has reached you**. Then run `run.verdict` with
>    `<key>`, even if the notice also mentions leftover background work. A notice that the agent
>    failed or was stopped counts as a return too. A notice that the agent has **not reported yet**, or
>    is waiting on its own background work, is not a return: the run is alive and wakes itself. End
>    your turn again and leave it alone, because a verdict on a live run can take its test suite away
>    or spend its only retry. If the person asks before the report arrives, say the run has not
>    reported yet. Without a key, run the verdict with `--unattributed` plus any change id the report
>    names. Obey the resulting `run-*` report line exactly, never its exit code or the child's prose.

**Tested on 2026-12-27** by asking the caller's model for its next turn, with the full block as its instructions and #598's real pause notice. It had no tools, so this measures the decision, not a whole run.

| What the caller sees | Today's text checks the run tracker | New text checks the run tracker |
|---|---|---|
| The run paused and has not reported | 5 of 6 (wrong) | 0 of 6 |
| The same, then the person asks "is it done yet?" | 3 of 3 (wrong) | 0 of 3 |
| The report arrived, with leftover background work | 3 of 3 (right) | 3 of 3 |
| The agent failed | 2 of 2 (right) | 2 of 2 |

In local transcripts, 2 of 6 real pause notices from implement-next runs were followed by an early check: #597 and #598.

A live version, with a stand-in implement-next agent that really pauses, is not complete. Claude Code's auto mode check blocked the stand-in in six of seven sessions. In the seventh, with the new text, the caller got a real pause notice and left the run alone, and the session ended before the report.

## Tests

- Prose-contract rows for the rule's steps 2 to 6, the finalize memory step coming last, auto-groom's paragraphs, the memory best-effort wording, and the run-tracker step. Each is mutation-tested: remove the clause and see the row fail.
- `absent` rows for the retired wording. Each must fail against today's text before the edit. The phrases differ by file: docket-build says "has no such channel", finalize says "you have no such channel".
- The existing rows that pin "to await a task-notification" and the memory best-effort sentence move to the new wording.
- Every touched skill file, and the dispatch block, is already at its word budget. Trim where the new text replaces old text, and re-baseline the rest with a stated reason.

These tests prove the text is there, not that agents follow it.

## Checks after merge

Skills and agents load when a session starts, so these need a fresh terminal session. The results file lists them as human steps.

1. The next finalize that dispatches the memory writer: the writer starts after the rebuild, no sleep or polling, one report, memories named in it, nothing left running.
2. The next implement-next: every child waited for by the rule, and `run.verdict` run once, after the final report.
3. The next auto-groom: one critic run per round.
4. Any run whose child pauses on its own command: the child finishes its whole task, and the caller does not check the run tracker early. This cannot be scheduled, so look for it in the first few long builds.

If a check fails, revert the whole change, rebuild and reinstall the binary, and start a new session. Reverting only the convention paragraph would leave the other sites pointing at nothing.

## Known limits

- A child that hangs without failing holds up the final report. In finalize that is all it holds up, plus the memories of any later change in the same run. The merge, cleanup, sync and rebuild are already done, and in a terminal session the waiting line says so. A normal writer takes 41 to 100 seconds.
- OpenCode with experimental background subagents loses the reply if an agent requests background anyway. Step 1 avoids it. OpenCode's development docs say subagents will always run in the background, so #602 re-runs the probe on that version.
- In headless mode, a workflow launched as a skill instead of an agent returned its pause line as its result. Such a run is untracked, and this change does not address it.
- Codex is best-effort. There, the end of a role's turn is the end of its run, so only step 1 works.

## Approaches considered

- **One rule for every dispatch, one report after the reply (chosen).** Most implement-next runs already work this way.
- **The memory writer only.** Smaller, but it leaves the run-tracker harm in place and two rules that contradict each other.
- **Report first, send the memories later.** Two reports per finalize, and a caller may stop at the first.
- **Run the memory writer during cleanup, before the sync and rebuild.** An earlier version of this spec. A writer that hangs would hold up the sync and rebuild, and on harnesses where a dispatch blocks, the cleanup too.
- **Take the memory writer out of finalize.** Every caller would need an extra step, or the writer would submit its own proposals, which ADR-0167 rejected.
- **Ignore a paused child and keep waiting.** This was the first draft. The probe showed it loses the reply.
