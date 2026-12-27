<!-- docket:dispatch:start (managed by docket — do not hand-edit) -->
## Docket agents — dispatch, don't run inline

When a requested Docket workflow has a registered same-name `docket-*` agent, dispatch that agent
instead of running the workflow inline: the agent carries that workflow's dispatch contract, its
skill preload, and whatever model and reasoning effort your config layers pin for it. Your
harness's native agent registry is authoritative for agent names, descriptions, and availability —
this block does not restate it. If no same-name agent is registered, do not invent one; follow the
workflow's own inline or unavailable-capability contract. Dispatch through the harness's native
named-agent dispatch, and pass the request through unchanged, including any change or ADR id.
Never reroute a registered workflow through a shell runner, another harness, a generic agent, or
an inline reconstruction of its contract — a missing registration is a visible capability
failure, not a fallback trigger.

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
<!-- docket:dispatch:end -->
# AGENTS.md — always-in-context rules for this repo

These rules must fire unprompted — they guide ad hoc agent actions before any repository test
could catch a mistake. Promotion into this file is a human decision; detailed history lives in
docket memory (on the `docket` branch), and the docket-convention skill's *Docket memory*
section owns the promotion mechanics.


## Guidelines for Grooming and Auto-Grooming
- Follow the YAGNI principle.
- Trace the existing implementation and review relevant prior changes and architecture decisions before proposing a design.
- Treat the stub’s proposed solution as a hypothesis.
- Prefer extending established machinery; recommend a new mechanism or policy only when concrete evidence shows why the existing approach is insufficient.

## Rebuild the binary after a merge to main

- Whenever a PR is successfully merged into `main`, rebuild the installed `docket` binary from
  a source tree proven to contain the merge, never blindly. First run the
  `repository.sync-integration` operation (argv resolved from the capability catalog) with
  `--repo-dir /Users/homer/dev/docket --json`; proceed only on disposition `advanced` or
  `already-current` — a `skipped`, `refused`, or `failed` sync leaves the rebuild incomplete.
  Confirm the checkout is clean on `main` with its full HEAD equal to the sync target, and
  prove each merge landed in it: `git merge-base --is-ancestor <landed-commit> HEAD`, where
  `<landed-commit>` is the commit the merge produced on `main` — the rebased or squashed tip,
  never the PR's feature-branch head. A negative answer and a failed probe are different
  outcomes; neither permits the install. Then resolve the `development.install` operation from
  the capability catalog, run it with `--source /Users/homer/dev/docket`, and confirm the
  installed binary's `version` operation reports the same full, clean commit id as that HEAD —
  a fresh timestamp, a short prefix, or an older running process proves nothing. On any failed
  condition, report `binary rebuild incomplete` naming it, keep the merged change done, and
  never stash, reset, or switch branches to force the rebuild — fix the reported source state,
  re-sync, and repeat.
- A merged change that extends the `.docket.yml` schema does not block this: the install path
  tolerates unknown configuration keys (surfaced as warnings), so the tracked
  `development.install` reinstall works directly with the pre-schema binary.

## Shell

- Under `set -o pipefail`, never pipe a producer into an early-exiting consumer such as
  `grep -q`, `head`, or `head -n1`: the producer takes SIGPIPE and the 141 becomes an
  intermittent failure. Capture into a variable first, then `grep <<<"$var"`.
- Declare a grep pattern that leads with `--`: `grep -E -e "<pat>"` or `grep -qF -- "<pat>"`.
  A bare leading `--` parses as an option (exit 2), and inside a negated assert (`! grep …`)
  that error inverts into a permanently green, vacuous guard.
- awk indent classes are `[^[:space:]]`, never `[^ ]` — a literal-space class silently drops
  tab-indented input.
- Always `mv -f` on install/replace paths: BSD `mv` on an unwritable destination with a tty
  prompts, self-answers `n` at EOF, and exits 0, so `|| die` guards never fire and the write is
  silently lost. `git mv` is excepted — there `-f` means force-overwrite a tracked target.
- Always template `mktemp`, with or without `-d`: `"${TMPDIR:-/tmp}/<name>.XXXXXX"` — bare
  macOS `mktemp` ignores `TMPDIR`. When the temp file must sit beside its destination for a
  same-filesystem atomic rename, template it there instead.

## Frontmatter and generated blocks

- Anchor a frontmatter-field edit to the first `---…---` block, never a bare column-0 line
  match: change/ADR bodies discuss `status:`/`updated:` in prose.
- The docket writer guarantees YAML validity by construction (ADR-0071), single-quoting every
  unsafe scalar at the write boundary — so trust it rather than pre-quoting fields it owns.
  Hand-editing, the trap is the inverse: a flow collection (`depends_on: [3]`, `adrs: [71]`) is
  a sequence, not a scalar; quoting it is a defect that retypes it to a string.
- Before rewriting a marker-delimited managed block by hand, validate marker order and
  balance — refuse on dangling/out-of-order/nested markers and leave the file untouched.
  Presence alone is not enough; an unbounded range consumes to EOF and eats the user's content.

## Guards and tests

- A guard is code: mutation-test it — strip the thing it guards, watch it redden — or it is
  decoration. A mutation that leaves an assert green is a defect until proven otherwise.
- Key a guard on syntactic shape, never an enumerated list of spellings. The spelling you miss
  is the target file's own house idiom.
- Never hand-list the sites of a literal or an operation you are gating — derive them from a
  whole-repo grep, then sort them into prose vs executable; only the executable ones can
  violate a gate.
- Run the whole suite at the build gate, never only the tests the spec enumerated. The BUILD
  gate's command is whatever `build.test_command` resolves to and finalize's is whatever
  `finalize.test_command` resolves to — read each from config, never from a second copy —
  entered from source so the gate tests the exact checkout under review. The Go runner
  (`internal/suiterunner`) is the sole channel; there is no separate Bash oracle.
  `tests/README.md` covers how to run the suite and where a new test belongs.
- Read the budget report even on a green run: no budget line fails the run, so nothing else
  will catch a real breach. `tests/README.md` says which lines are screening notes, which are
  breaches to act on, and which need nothing.

## Comments and cross-references

- A cross-reference in maintained source anchors on a symbol name or a verbatim-quoted
  clause — never a line number, which nothing can check and which rots fastest in the files
  that move most (ADR-0054). `TestCommentAnchorStyle` (`internal/repoguard/anchors_test.go`)
  rejects the filename-plus-line-number form only; the bare colon-number and prose "line N"
  forms rest on this rule.
- This binds maintained source only. Point-in-time records — results files, archived changes,
  specs, and Accepted ADRs — keep whatever pointer was true when written; rewriting them
  falsifies history.
