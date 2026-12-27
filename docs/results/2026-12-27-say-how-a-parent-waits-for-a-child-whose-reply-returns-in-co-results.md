<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0601 — Give every docket dispatch one rule for waiting on a child agent](../changes/archive/2026-12-27-0601-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md)**
<!-- docket:backlink:end -->

# Give every docket dispatch one rule for waiting on a child agent: results

**Human action:** Yes, after the merge. The tests only prove that the new instructions are in place, so watch the first real finalize, implement-next, and auto-groom runs in a fresh terminal session. Nothing needs doing before the merge beyond the usual review.

## Outcome

In a Claude Code terminal session, starting a child agent returns at once and the child's report arrives later. Docket's instructions said the parent must block, which it could not do there. Parents slept, polled, or reported early, and callers checked runs that were still working. Twice that took the test suite away from a live run.

Docket now has one rule for every agent it starts:

- **Waiting:** a parent asks for a call that blocks. If the child was started in the background, the parent ends its turn without reporting, and the child's report wakes it. It never sleeps, polls, or starts a second child.
- **Paused children:** a child that stopped to wait for its own command is alive. A parent that is itself a child agent messages it to carry on, then waits again.
- **Callers:** the run tracker is asked for a verdict only once the run's final report has arrived, or once the run has failed or been stopped.
- **Finalize:** the memory writer runs last, after the merge, archive, cleanup, sync, and rebuild, so a slow or stuck writer cannot hold those up.

Sentences elsewhere that contradicted the rule were limited or replaced. ADR-0168 records the decision, with pointers from ADR-0024 and ADR-0085. The docket memory `yielded-worker-return-closes-every-door`, which rested on the old premise, is corrected.

Small additions beyond the design: auto-groom no longer says "never an indefinite wait", because the rule sets no timeout, and `docs/concepts/skills-agents-dispatch.md` now says that a child's result comes back in its final report.

## Human actions and testing

### Important — Watch the first real runs

The wording was tried before the build with stand-ins, but no real run has used it. Until these checks are done, it is unknown whether agents follow the rule in real work. Do them on the next runs you would start anyway.

Setup: merge the PR, rebuild and install the docket binary, and start a new terminal session. Sessions that are already open keep the old instructions.

1. Finalize a change with a merged or approved PR.
   Expected: the memory writer starts only after the rebuild. The agent runs no `sleep` or polling command. You get one final report that names the saved memories or says why none were saved, and nothing is left running.
2. Run implement-next on a build-ready change.
   Expected: the agent ends its turn with one waiting line for each child and continues when the child reports. The session that started the run asks for `run.verdict` once, after the final report.
3. Run auto-groom on a stub that has `auto_groomable: true`.
   Expected: one critic run per review round, and no second critic while the first is still working.
4. During the first few long builds, look for a notice that an agent is waiting on its own background work. This cannot be scheduled.
   Expected: the agent finishes its whole task, and nobody runs `run.verdict` before the final report.

If a check fails, revert the whole change, rebuild and install the binary, and start a new session. Reverting only the paragraph in the convention would leave other files pointing at nothing. Change #603 is already planned to review the session logs of these runs.

## Verification performed

- The full suite passed on the final code: 92 of 92 files. Its timing notes were screening notes from running in parallel, which need no action.
- Each new text check was seen failing when the sentence it guards was removed.
- Whole-branch review (standard tier): 1 minor finding, fixed in-branch; full table in the PR body.
- Before the build, the finalize step and the run-tracker step were tried with stand-in agents. The design spec has the results. Not covered there: real merges, a real memory writer, a run that halts partway through a batch, and Cursor.

## Known issues and follow-ups

### A child that hangs still holds up the final report

If a child agent never replies and never fails, its parent waits without a limit, as it did before. In finalize this delays only the final report and the memories, because everything else is already done. This is a known limit of the design. The workaround is to stop the stuck agent by hand; the parent then treats it as failed. No action is suggested unless it happens in practice.
