## Run tracker — bracket a dispatched implement-next run with the run tracker

A dispatched run that stops early returns a report that reads as success; a completion
notification is the CHILD's claim, not your report. The run tracker owns attribution, durable
state, and retry accounting: never hand-reimplement them, and never infer permission from child
prose, launch shape, timestamps, ids, or exit codes. The `docket` binary is on `PATH`. An
operation id below, such as `run.start`, is not a command: look up its entry in
`docket capabilities --json` and run that entry's `argv`. If the binary is missing, the install is
broken: surface it, never rebuild the run tracker by hand.

1. Before dispatching `docket-implement-next`, run `run.start` with `implement-next`. It prints
   `run-started <key> <run-context>`; keep both (they won't survive the next tool call) and copy
   the `<run-context>` into the dispatch prompt. Add `--resume <id>` to
   start a run that resumes an already-in-progress change. `run-untracked` still lets you dispatch,
   but keyless (step 2's fallback) and can never authorize a re-dispatch.
2. The run has returned when its **final report has reached you**. Then run `run.verdict` with
   `<key>`, even if the notice also mentions leftover background work. A notice that the agent
   failed or was stopped counts as a return too. A notice that the agent has **not reported yet**, or
   is waiting on its own background work, is not a return: the run is alive and wakes itself. End
   your turn again and leave it alone, because a verdict on a live run can take its test suite away
   or spend its only retry. If the person asks before the report arrives, say the run has not
   reported yet. Without a key, run the verdict with `--unattributed` plus any change id the report
   names. Obey the resulting `run-*` report line exactly, never its exit code or the child's prose.
3. Only `run-retry-once` authorizes another dispatch: the same `docket-implement-next`, once, for
   the id and unmet conditions it names, keeping the same key. `run-continue <key> run-waiting
   <change-id> <continuation-id> <phase>` is **nonterminal**: the same attempt still owns tracked
   work, so it keeps the same key, spends no retry, and is distinct from `run-retry-once` (a
   continuation, not a second attempt). On it, resume the existing implement-next agent,
   or dispatch `docket-implement-next` again with the explicit change id, the continuation id, and the
   same key, and run `run.verdict` with `<key>` again. Every `run-stop` and every
   `run-observe` forbids re-dispatch; `run-halted` means a human is needed.
   `run-next <key> run-halted <id>` also forbids re-dispatching that change; only a loop driver
   (`/loop`) may go on to its next run, with a fresh `run.start`; a single dispatch stops, as on
   `run-stop`.

## Stopping a dispatched run — there is no automatic Stop button

A run you dispatched has **no automatic Stop**: closing a tab, interrupting the coordinator, or
killing a process does not tell the run tracker the run is over, and `run.start` prints a one-line
stop note saying so. That note is for you, not a finding: do not repeat it in your dispatch report,
and bring up `run.cancel` only when the human asks how to stop a run or a run actually needs
stopping. To stop a dispatched run deliberately, invoke the explicit `run.cancel` operation (argv
resolved from the capability catalog) with the key `run.start` gave you, plus a human reason —
`--key <key> --reason <why>`.

It fences the run, then stops the run's registered native tasks and processes and reports one
disposition:

- `cancelled` — the run was fenced and everything the cancel tracks is accounted for.
- `cancellation-pending` — the fence is durably held but teardown is not fully accounted for yet
  (a process or in-flight action still resolving). Cleanup is safe to resume: **re-run the same
  cancel** to finish it; a repeat never restores the run.
- `already-cancelled` — the run was already cancelled (or the cancel already completed); a no-op.
- `refused` — the key or repository did not match; nothing was touched.

Cancelling is never a test failure and never earns a retry: it charges no suite attempt and resets
no deadline, budget, or retry state. Completed work is never rolled back.

## Resuming after a stop or interruption

Start a resume with `run.start … --resume <id>`. Because one worktree carries at most one live
run, `run.start` refuses to start a second run over one that has not verifiably stopped, and tells
you what to do instead:

- `resume-active-run` — the prior run is still **active** (nothing has confirmed it
  stopped). `run.start` prints a locator naming the change and key, plus the exact remedy:
  **cancel it** via the `run.cancel` operation (`--key <key> --reason <why>`) and
  resume after confirmed cancellation, **or** continue the live run via `run.verdict`. Do not
  force a fresh claim over a run that may still be live.
- `cancellation-pending` — a cancellation is still finishing. The resume only observes that
  cleanup; it does not admit a replacement. Finish the cancel (re-run it until `cancelled`), then
  resume.
- `resume-replacement-reserved` — the prior run was already confirmed-cancelled and superseded,
  and **exactly one** replacement dispatch is reserved. A repeat start (or one recovering a lost
  response) returns that same reserved key rather than minting a second run — dispatch the reserved
  replacement; never start a parallel one.

Resume admits **exactly one** replacement, and only after cancellation is confirmed. `run-continue`
is unchanged by any of this: it stays nonterminal, keeps the same key, spends no retry, and resumes
the existing agent (or re-dispatches with the change id and continuation id) as in step 3 above.
