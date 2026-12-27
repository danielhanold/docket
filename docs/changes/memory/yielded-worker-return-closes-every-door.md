---
slug: yielded-worker-return-closes-every-door
hook: 'A worker that pauses on its own background command is alive: message that same worker and wait. A worker that returned without a valid outcome may still be running, so never race it, replace it, or adopt its files; halt and preserve the worktree.'
topics: [subagents, process, worktrees]
changes: [231, 309, 315, 601]
created: 2026-08-07
updated: '2026-12-27'
promotion_state: candidate
promoted_to:
---

## Apply

A parent can be woken by a child agent's report, but not by the end of a child's background
command. A worker that puts a long step (a full suite, a build) in the background and ends its turn
is **paused**: the caller gets a notice that the worker is waiting on its own background work, or
the worker's waiting line ("Waiting for the suite to finish."). A pause is not an outcome and not a
malformed return. The worker is alive and has not reported.

**A paused child: message that same child, and wait.** Follow the convention's *Waiting for a
dispatched agent*. A dispatched or forked parent sends the child the message quoted there before it
ends its turn again; a main session just ends its turn again. This is the way back in, because the
child continues its own work with no second writer. Do not run the run tracker's verdict on a run
that has only paused.

**A child that returned without a valid outcome closes every other door.** You cannot know that it
stopped, so:

- **Re-dispatching it to repair its own return** races an agent that may still be writing.
- **Discarding its uncommitted files and dispatching a fresh worker** is the double-write: the
  original wakes into a worktree a replacement is editing.
- **Escalating** spends budget on an unread signal: a malformed return is no evidence that the task
  needed a stronger tier.
- **Adopting the child's uncommitted files** is forbidden outright; they are another agent's work
  in an unknown state.

Then **halt, preserve the worktree exactly as it stands, and report what was left staged.**
Clearing a dead worker's uncommitted edits takes a human's authorization, because only a human can
establish that the worker is gone. Never replace a child that may still be running, paused or not.

**If you are the worker, never end your turn while a command of your own is running.** Block on it
with foreground calls until it exits.
Related: [[capability-absence-needs-a-failed-attempt]], where a child that ended its turn reported a
capability gap it never probed.

**The pressure to break this rule peaks on the LAST task, and it arrives disguised as tidiness.**
When a final task's files are already written and its suite is already green, adopting them costs
one commit while closing the run costs a human round-trip, so the forbidden move looks harmless.
It is still forbidden. The prohibition is about whether the *worker* is still alive, and a passing
suite says nothing about that. A run that adopts here ships a branch whose final commit no worker
authored and no worker self-reviewed, and the only trace is a prose note in a results file that no
gate reads.

## War story

- 2026-08-07 (#231, PR #170) — The change exists because a worker on #223 woke after being presumed
  dead and committed into a worktree its replacement was editing, duplicating an assert group. On
  #231's *own* branch, during the Step 6 fix loop, a fix worker backgrounded the full suite,
  yielded, and returned `Waiting for the suite to finish.` with no schema-valid outcome, no commit,
  and two files left staged in the shared worktree. The prohibition this branch was adding had
  already closed the discard-and-re-dispatch door, and every other door was closed independently.
  The run halted with the worktree intact; a human authorized discarding the abandoned edits before
  the resume. The rule's first real exercise was on the branch that wrote it.
- 2026-08-16 (#309, PR #211 — merged) — **The rule was crossed, on the last task, and the branch
  merged anyway.** Change 0309's final build task (Task 10 — the race-test shard) hit this exact
  shape: the dispatched worker backgrounded a full-suite run and yielded on it, unresumable. But
  unlike #231, the controller did **not** halt. It certified the suite green itself and committed
  the worker's files directly — the adoption this finding forbids outright — and recorded it as a
  one-line "process note for the maintainer" in the results file. Nothing downstream caught it:
  the merge gate validates the *branch*, not who authored the commits on it, so a clean rebase, a
  green suite, and a docs-only skip permit all passed exactly as they would have on a fully-worked
  branch. What this entry adds to the family is the failure mode of the rule rather than of the
  worker: the earlier entry establishes that every door is closed, and this one shows that when the
  yield lands on the *last* task, the closed doors stop feeling like a constraint and start feeling
  like pedantry — the work looks done, the tests are green, and halting reads as ceremony. That is
  precisely the moment the liveness question is unanswered. Also note the reporting asymmetry: the
  adoption was disclosed honestly and in the right place, and it still reached `done` unchallenged,
  because a prose note in `## Follow-ups` is not a gate. If this class is to be caught rather than
  merely confessed, the signal has to live somewhere a close-out actually reads.
- 2026-08-18 (#315, PR #216) — **The third door, and the one that is actually open: resume the same
  agent in place.** Change 0315's build reached its whole-suite gate and the dispatched worker hit
  this exact shape — backgrounded the suite, yielded on a monitor event it could never receive, and
  re-notified the controller every ~10 minutes with identical `I'll wait for the suite-exit
  notification` prose and no new commits. It did this ~5 times across the run; each yield re-arms the
  wedge. The controller neither halted (#231) nor adopted the child's files (#309). It
  **`SendMessage`-resumed the same agent**, under an explicit human decision to keep that one agent
  alive, and re-verified git state after every cycle rather than trusting the identical-looking
  prose. That move is not on the forbidden list, for a reason: a resume is the agent's *own next
  turn* on its *own* transcript — there is no second writer to race (unlike re-dispatch-fresh), no
  double-write, and no foreign-file adoption, so the worker keeps authoring, self-reviewing, and
  committing its own work. The run finished with a branch every commit of which its own worker wrote
  — the property #309 lost — and the controller confirmed `verify-run → run-complete` against fresh
  origin state, never the child's report. The liveness question the family turns on was answered not
  by presuming death but by a human keeping the single agent alive and driving it forward. Two
  caveats this entry adds. First, resume-in-place *works* but is *slow*: the wedge re-arms on every
  yield, so it is a control loop a human babysits, not a fix — the fix is a launch shape that does
  not wedge (change 0264). Second, the yield is not only a *return* failure, it is a *resource-leak*
  failure: 0315's background-monitor / suite-runner machinery (compounded by a `pkill`) orphaned ~55
  CPU-spinning processes that pinned every core (load ~140) and then masqueraded as endless
  `OVER BUDGET:` advisories and a flaky `TempDir RemoveAll: directory not empty` cleanup race —
  contention symptoms mistaken all session for real defects. A surviving launch shape that leaks its
  children is a defective survival; the durable fix (0264) must pin a shape that both returns *and*
  reaps.
- 2026-12-27 (#601) — **The premise was corrected.** This memory used to say that a subagent has no
  channel for a notification, so a pause was treated as a malformed return. Probes on current Claude
  Code showed that a parent that ends its turn is woken by its child's report, and that messaging a
  paused child gets the whole task finished and reported. Ending the turn again without a message
  forced a dispatched parent to report early and lost the child's reply. The closed doors stand for
  a child that returned without a valid outcome. The decision is ADR-0168.
