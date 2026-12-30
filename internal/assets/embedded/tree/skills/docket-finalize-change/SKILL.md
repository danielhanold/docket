---
name: docket-finalize-change
description: Use when a change's PR is approved or merged and you want to close it out to done promptly rather than waiting for the safety-net sweep — merging if approved, verifying the merge landed, archiving the change, cleaning up its branch and worktree, and refreshing the board. The human's closing bookend; mirrors docket-new-change.
---

# docket-finalize-change — close out a change (Claude-owned sequencer)

## Overview

`docket-finalize-change` drives a verified `implemented` change through its closing half: it reads one authoritative finalize context, retargets authorized open children, rebases onto the current effective base through resolver rounds and repair attempts, runs the local gate, publishes the rebased head with its evidence, merges the PR exactly once against an authoritative verification, archives the records, and cleans only Docket-owned resources. The skill is the **workflow controller**: every mechanical effect is one named Docket operation (argv resolved from the capability catalog) that reloads fresh authority, submits exact identities, and returns one protocol-v1 document with a closed disposition. It never merges, rebases, deletes, force-pushes, or writes metadata by hand — it sequences the operations and keys on their tokens.

**Closeout notes ride the invocation, not a pause.** The finalize request may carry already-known
verification outcomes or late findings; step 9 routes them into the closeout operation's structured
request. The skill never pauses after merge and never asks a mid-run question — it records only the
context supplied at invocation and the facts of a repair this run authored (step 6). Post-merge observations belong in the archived record's `## Closeout
notes` section, never the frozen merged `results:` file.

## When to use

- A PR was approved (merge + close out in one step), or was merged out of band and you want it archived — with branch/worktree cleanup and a board refresh — now rather than at the next `maintenance.sweep`.

## Convention (load first — blocking)

Invoke `docket-convention` first (unless already loaded this session) and follow its **Startup check (every operating skill)**: load the convention, run the capability bootstrap, then run the `repository.prepare` operation with `--repo-dir <dir> --json` as its own Bash call and validate the protocol-v1 envelope, carrying its typed context values forward as literals (it resolves config, enforces the bootstrap guard fail-closed, and ensures + syncs the metadata working tree). Everything below uses its vocabulary — build-ready, record revision, effective base, integration branch, final transition — without redefinition.

## How every operation is invoked

Each effect is one named operation — argv resolved from the capability catalog, never hard-coded — emitting exactly one protocol-v1 JSON document; automation keys on the document's closed `result`/`disposition`/`reason` fields, **never** the process exit code and never prose. Scalar identities (`--id`, `--revision`, `--head`, `--attempt`, `--pr-number`) ride on flags; the exact `--revision` is always the opaque record revision the context read returned for that record. Authored content — a resolver report, a repair's evidence, a block report — crosses the CLI through a request file or stdin (`--input`, `--evidence`), never a command-line argument and never into a Git or `gh` argument string. Read a returned `unknown` as "state unobservable, retain": it authorizes no merge, overwrite, create, retarget, or delete. Read a `contended` as a lost race the next context read resolves. Read an `unsupported-config` as a repo requesting a deferred capability: every mutating operation returns it before any effect, and the run stops with `halted` naming the blockers.

## Selection — from the authoritative context

Read the candidate set once with the `context.finalize` operation (read-only; no metadata write, no Git mutation):

- **Explicit id** — the `context.finalize` operation with `--id <id>`. Inspects exactly that record even when it carries a skip reason, reporting it as a candidate with an `override_note`. A named id **is** the human authorization: it overrides the `approval-required` skip reason (the "I looked at it, merge" signal). It never overrides a real blocker — `malformed`, `pr-closed`, `dependency-unmerged`, `not-implemented`, `pr-unknown`, `draft` — each of which surfaces as its own closed skip-reason token and yields `halted`, never a forced merge. A named change that is still `proposed` with no PR is refused with reason `not-finalizable`, and the run is `halted`: the report tells the person that if its work was done outside docket, they can ask for it to be closed as done outside docket, which `docket-new-change` handles. Never propose switching the deliverable and writing a results file to get it closed.
- **Id allowlist** — the `context.finalize` operation with `--allowlist <ids>` bounds membership without reordering the survivors; naming the ids is the same authorization a single explicit id carries. A scoped id that is not eligible is surfaced with its skip reason, never force-merged.
- **Auto-detect** — the `context.finalize` operation with neither flag applies the selection policy, returning candidates already ordered by `SelectFinalizeQueue` — merged-recovery first (closeout work with no merge to perform), then dependency-eligible open PRs, `MERGEABLE` before `CONFLICTING`/`UNKNOWN`, then smaller changed-files and diff lines, then priority/created/id. Take the head. Every skipped candidate is surfaced with its closed skip-reason token — nothing is omitted or guessed.

**Re-selection replaces sequencing.** Each invocation re-reads `context.finalize` against the current integration tip, so no precomputed order goes stale — every merge moves the base.

From the chosen candidate, carry forward: the exact `revision`, the verified feature `head`, the resolved effective base, the canonical PR number, the descendant relations with each child's lifecycle and PR destination, the open-child PR set, and the resolved gate/approval policy. No later step re-reads the change file; the context bundle is the authority every operation keys on.

## Terminal disposition (driver contract)

Every run ends by declaring exactly **one** of four dispositions — the **same four words** `docket-implement-next` uses, so one driver keys on both skills without knowing which it is driving:

| Disposition | Meaning | Driver action |
|---|---|---|
| `advanced` | A close-out advanced — this run merged a change and closed it out, **or** it archived an already-merged PR (real close-out work ran, just no merge by this run). | continue |
| `contended` | Another writer got there first — a concurrent sweep or finalize archived or merged between the context read and the effect, so an operation returned `contended` and **nothing this run merged remains to redo**. If *this* run performed the merge, it is `advanced` regardless of who archived it. | continue — re-select next |
| `drained` | `context.finalize` returned no eligible `implemented` candidate in scope. | **stop** |
| `halted` | Any abort-and-report point fired (see below), **or** every member of a non-empty eligible set needs a human. | **stop + surface** |

The driver's decision is binary: **continue on `advanced`/`contended`, stop on `drained`/`halted`.** The contract is **driver-agnostic** — Docket owns it, never the driver.

**One merge per invocation.** A run merges **exactly one** change through the `finalize.merge` operation and exits `advanced`; it **never batches**. Consecutive close-outs come from the driver re-invoking, not a repeat within one run. Archiving several already-merged changes (merged-recovery candidates with no merge to perform) does not violate this: no merge occurred, so there is no blast radius to bound.

**A blocked-but-non-empty set is `halted`, never `drained`.** There is work; it just needs a human. A candidate in scope but skipped for a human-requiring skip-reason token counts toward the non-empty set and yields `halted`. `drained` requires that `context.finalize` surfaced no `implemented` candidate at all.

The final report enumerates the change merged (if any), each change skipped with its closed reason, and the disposition that ended the run.

## The sequence

The steps below run for the one selected change. Each is one operation; read its document and route on the token.

### 1. Authoritative context

The `context.finalize` operation with `[--id <id> | --allowlist <ids>]`. Read-only. Select per *Selection* above. A candidate whose only skip reason is `approval-required` on an explicitly named or allowlisted run carries an `override_note` and proceeds; any other skip reason on the selected candidate is `halted`.

**Local checkout.** When the selected candidate's PR is open, put the change into its own workspace on this machine before any step that reads it, in every gate mode (`finalize.merge` compares the local head even when `finalize.gate` is `off`): the `workspace.checkout` operation with `--id <id> --revision <revision> --head <feature head>`. It adopts the pushed branch only at the head the PR and the remote agree on, and removes a foreign worktree only when it is provably clean at that head. Route on `disposition`: `existing`/`attached` - continue, naming any `foreign-worktree-removed` finding's path in the final report; `blocked` with `workspace-dirty`, `local-head-mismatch`, or `workspace-not-ready` - the workspace is already docket's own (an owned rebase may be in flight), so continue and let `finalize.rebase` recover or refuse it; any other `blocked` is `halted`, relaying the message verbatim; `contended` - re-read `context.finalize` (the run is `contended`); `unknown`, or any other result, is `halted`. A candidate whose PR already merged skips this.

### 2. Retarget authorized children (only when open children exist)

If the candidate has open child PRs targeting this change's branch, they must be retargeted onto its effective base **before** the merge, or the merge refuses with `not-mergeable`/an open-children condition.

- **Attended run:** author the exact authorized child set the human confirmed into a request file — `{id, pr_number, pr_revision}` per child, taken from the context bundle — and run the `finalize.retarget-children` operation with `--id <id> --revision <revision> --input <file>`. It probes/acts/verifies each authorized PR onto the effective base, adopting an already-retargeted exact PR as a no-op. A child open in the live graph but **absent from the authorized set** returns `contended` with zero edits — a new child appeared; re-read context. Revision drift, an ambiguous head, or a probe error returns `contended`/`unknown` and enables no parent merge. It writes no metadata and never touches `stacked_on:`.
- **Autonomous run:** retargeting an open child re-points work the human never authorized. An autonomous run does **not** author one: an eligible change carrying open unauthorized children is `halted` — record a `## Finalize blocked` marker (step 8's mechanism) and stop. Closed-out children (`stacked-merged`/`done`) neither block nor retarget.

### 3. Rebase onto the effective base (resolver rounds)

The `finalize.rebase` operation with `--id <id> --revision <revision> --head <feature head>`. It writes an ownership-scoped receipt before any Git mutation, rebases the feature branch onto the exact effective base under owned refs, then composes the local gate. Route on `disposition`:

- `unchanged` / `rebased` — the rebase completed and the gate was satisfied (skipped on exact-head record evidence for a no-op, or run and passed). Carry forward the returned `attempt` token, the resulting `head`, and the gate report's `evidence` block (present when the suite ran; otherwise reuse the exact-head evidence from the change record's `## Build evidence` section). Go to step 6.
- `conflicted` — the rebase stopped at the reported `unmerged_paths`. Enter the resolver rounds below.
- `waiting` with `reason: gate-waiting` — the rebase completed and the local suite is still running under the detached supervisor; the owned receipt now carries the drive continuation. Re-run the **identical** `finalize.rebase` invocation (same `--id --revision --head`); it recovers the completed rebase from the receipt and advances the **same** drive — on `passed` it mints the evidence block and returns `unchanged`/`rebased` as a single-slice run does. Never re-enter through `gate drive advance`, mint a run root, or carry the continuation yourself — the receipt does. Repeat until a terminal disposition; the driver's observation budget bounds the polling, and expiry surfaces as `blocked` with `reason: gate-halted`. A `waiting` from `finalize.rebase-continue` re-enters the same way: through `finalize.rebase`, never another `rebase-continue`.
- `failed` with `reason: gate-failed` — the rebase completed but the local suite is **red** at the rebased head. Enter the repair path (step 5).
- `contended` — a lost race (the base or remote head moved, or the record revision drifted). Re-read `context.finalize`; the disposition is `contended`, never `halted`.
- `blocked` — retained foreign rebase state, an unresolved effective base, a dirty workspace, or a precondition failure the receipt was **not** written for. A human is needed: `halted`.

When the effective base merely advances under a **completed, clean** owned rebase, re-running `finalize.rebase` with the same identity forward-rebases the current head onto the new base — never a reset. Prior resolutions and committed work carry forward; conflicts take the ordinary reserve/resolve/continue flow on the attempt's remaining budget (movement replenishes nothing); the full suite re-runs under a fresh `attempt` token superseding the old.

- **Unpublished** owned rebase (`--id --revision --head` unchanged): a `base-moved-under-receipt` `blocked` means the base **diverged** (was rewritten) or recorded-attempt resolver work is unsettled — retained, `halted`; never permission to reset or abort a completed rewrite.
- **After finalize published the result** — the remote feature head and open PR both name the tested head — re-entry refreshes the **same owned attempt** rather than refusing: the receipt's completed-gate checkpoint and matching local, remote, and PR heads prove the moved remote is docket's own published result, so the lease is re-keyed to it and the suite re-runs before the next exact-lease publish. Re-enter with the **current** `--revision --head` from `context finalize` — the published head, never the pre-rebase head, which now fails the PR-head check. A moved remote **not** provably docket's own — a missing or mismatched checkpoint, unverifiable evidence, or foreign edits — stays retained (`remote-head-mismatch`, `blocked`): never overwritten or adopted.

<!-- docket:feature-dispatch:start targets=docket-rebase-resolver -->
**Resolver rounds (Go-enforced budget).** On `conflicted`, first run the `finalize.resolver-reserve` operation with `--id <id> --attempt <attempt>` — it durably admits one resolver dispatch under the owned attempt, before anything launches, and alone authorizes a dispatch. Route on its `disposition`:

- `reserved` — authorizes exactly ONE resolver dispatch. Its payload includes the returned `reservation` token and contains:
Dispatch `docket-rebase-resolver` foreground at the model/effort its wrapper resolves.
Feature worktree: <absolute canonical feature-worktree root>
Visibility: <shared|private>
The resolver echoes the token back as the report's `resolver_reservation` field. It edits only the conflicted regions in the returned workspace and returns a versioned `ResolverReport` (fields in step 3 of *The two agents* in `references/gate-failure.md`) — it never runs the rebase mechanics or the suite. In Docket's own repository, conflicts under `internal/assets/embedded/` are derived outputs the controller clears by regenerating the bundle: generated-only stops never reach this reserve step (the operation clears them itself, spending no budget), and on a mixed stop the resolver reports only the authored paths while `finalize.rebase-continue` regenerates and stages the bundle in the same continue.
- `pending` — a reservation is already outstanding: dispatch NOTHING new. If the child it belongs to is yours and identifiable, wait for it or feed its matching report to `finalize.rebase-continue`; if you cannot establish dispatch ownership, this is `halted` with the reservation retained.
- `exhausted` (`resolver-budget-exhausted`) — the configured `finalize.resolver_max_attempts` budget (default 10) is spent: `halted` via the abort flow below. Raising the limit takes effect on the next explicit finalize attempt, never this receipt.
- `blocked` / `contended` — `blocked` is `halted` (`resolver-budget-unavailable` marks a pre-budget receipt: the abort flow remains available, a resolver dispatch does not); `contended` is a lost race — re-read `context.finalize` and re-enter.

Feed the resolver's report back with the `finalize.rebase-continue` operation with `--id <id> --attempt <attempt> --input <report>`, which validates the reported paths against the live unmerged set (paths outside it → refusal `report-not-resolved`), stages exactly them, and continues. A continue may return `conflicted` again (the next commit's conflict — return to the reserve step above; the next dispatch requires a fresh reservation), `unchanged`/`rebased` (completed, gate composed), `failed`/`gate-failed` (completed, suite red → step 5), or `blocked` with `resolver-budget-exhausted` (the last permitted continuation surfaced another conflict → enter the abort flow). Never count resolver dispatches yourself, and never abort-and-restart to replenish a budget.

A resolver that returns `disposition: stuck`, or a resolver dispatch that is unavailable (the `no-fallback` posture below), is `halted` through the abort flow. **Abort flow:** before running the `finalize.rebase-abort` operation on a workspace that might still hold a live resolver child, establish that child's completion through the harness — inability to establish it is itself `halted`, with the workspace retained. Then run the `finalize.rebase-abort` operation with `--id <id> --attempt <attempt> --input <report>` to restore the recorded original head under the owned attempt, record the `## Finalize blocked` marker (step 8), and stop. `rebase-abort` verifies restoration; a failed restoration is itself `halted`.

**Reconciliation-write exception (not an abort case).** A `finalize.rebase-continue` refusal (`receipt-write-failed`) whose message says Git advanced to another conflict or completed the owned rebase but the reservation reconciliation could not be persisted means the work is done and only the durable bookkeeping is behind: preserve the workspace, receipt, and original resolver report, and re-run `finalize.rebase-continue` with the same `--id <id> --attempt <attempt> --input <report>` — it rechecks live state and reconciles the outstanding continuation without authorizing another resolver dispatch. It must never route this persistence failure to `finalize.rebase-abort`, restart the rebase, reserve or dispatch another resolver, fabricate a replacement report, or edit the receipt; a generic `blocked` or the `receipt-write-failed` token alone does not diagnose this window — read the message. If persistence still fails or the original report is unavailable, this is `halted` with the workspace retained (record the block per step 8 where possible; a failed block recording never authorizes abort). Follow the recovery's actual result as usual — a new conflict re-enters the reserve step, `waiting` re-enters through `finalize.rebase`, and a successful reconciliation consumes the reservation, so stop replaying the old report. Full flow: *The reconciliation-write exception* in `references/gate-failure.md`.
<!-- docket:feature-dispatch:end -->

### 4. The local gate

The gate is composed into `finalize.rebase`/`rebase-continue`: a completed rebase runs the full resolved suite unless the rebase was a **no-op and** the change record's `## Build evidence` section carries **green** build-evidence for the **exact** current head **whose recorded command equals the resolved `finalize.test_command`**, in which case the run is skipped and the permit named in the gate report. A **skipped** (`build-gate-off`) build-evidence record never waives finalize's gate — the build role's gate policy is independent of finalize's, so skipped build evidence, or green evidence recorded against a different command, forces the suite to run. There is no strict-ancestor or results-only skip. A passing gate records evidence through the landed `evidence.record` seam with the finalize owner, so the block names `finalize.test_command`, and returns the block in the rebase document; a red gate returns `failed`/`gate-failed` (step 5).

`docket gate` owns the gate's mechanics — the supervised run outliving any foreground call, the durable run directory, completion established from that artifact, and the bounded `gate_observation_budget` that fails closed when spent. **One clause of `docket-build`'s *Gate run posture* it cannot own is yours to obey:** whether you may **yield** while the gate runs is decided by *your own* dispatch posture, never by the gate's. Only a top-level session agent, able to receive a resumption signal, may yield and then make short observations. Running as a dispatched or forked child you may **never** yield to wait for a gate — a gate is a command (the convention's *Waiting for a dispatched agent*, step 5) — so observe by *blocking* instead, in repeated short foreground reads, control never handed back to your caller mid-gate. Neither a `finalize.rebase` re-entry nor a `gate.drive.advance` slice can tell which you are; a child that yields here parks until a human notices.

### 5. Repair a red gate

<!-- docket:feature-dispatch:start targets=docket-integration-repair -->
A red suite after the rebase is repair work, regardless of cause.
Dispatch `docket-integration-repair` foreground at the model/effort its wrapper resolves. Its payload contains:
Feature worktree: <absolute canonical feature-worktree root>
Visibility: <shared|private>
Repair-attempt budget: <finalize.repair_max_attempts from the startup-check prepared context> (initial attempt included)
Both `Visibility` lines carry the startup-check prepared context's `visibility`. Red-test root cause, feature-branch fix bounded to the dispatched repair-attempt budget, and claimed commits plus `repaired`/`stuck`; it never rebases, merges, or transitions metadata.
<!-- docket:feature-dispatch:end -->

Then re-gate the repaired head through the gate driver — a drive you start yourself, separate from the gate `finalize.rebase` composes: the `gate.drive.start` operation with `--repo-dir <feature worktree> --owner finalize --change-id <id> --run-root <dir> --json`. Capture that first JSON response into `gate_reply` and read the drive id and owner generation from it — never into a zsh read-only special parameter such as `status`. Then run the `gate.drive.advance` operation with `--drive-id <id> --owner-gen <gen>`, one slice per call, until a terminal disposition, under `docket-build`'s gate-run posture (a dispatched agent never yields to wait for a gate). The `--owner finalize` drive runs `finalize.test_command` and charges no build attempt. A `PASSED` drive whose head equals the repaired head feeds the `evidence.record` operation with `--owner finalize --id <id> --run <raw run dir from the PASSED document> --head <repaired head>`, which records `finalize.test_command` (the command that ran) and returns the immutable block — no agent-supplied `passed` boolean. `FAILED` returns to repair within the configured `finalize.repair_max_attempts` budget; `HALTED`, a repair that cannot reach green within that budget, or unavailable repair dispatch is `halted`. The raw `gate.launch`/`gate.observe` operations are operator primitives, never this re-gate.

### 6. A green repair merges

A repair that turns the rebased suite green publishes and merges like any other green change, on autonomous and attended runs alike: continue to step 7 and step 8 with the repaired head and its recorded evidence. Finalize adds no stop of its own here — no `finalize.block`, no prompt, no `finalize.clear-block`. Approval stays the repository's policy: when branch protection requires approvals and dismisses stale approvals on new commits, publishing the repair removes the PR's approval and the merge waits for a fresh one (`references/gate-failure.md`). The repair stays visible: the run's final report names what broke, the claimed repair commits, and the attempts used, and step 9 records the same facts in the archived record's `## Closeout notes`. A run that publishes a repair and then halts before closeout (a denied merge, an `unknown`, a `record-invalid`) names the repair in its `finalize.block` request: the `report` and the `remedy` each carry what broke, the claimed repair commits, and the attempts used, the remedy (the part the `## Finalize blocked` section records) opening with `Authored repair:`.

A pass with **no** authored repair (an exact-head-evidence skip, or a clean first-try rebase) has nothing to record here.

### 7. Publish the rebased head

The `finalize.publish` operation with `--id <id> --attempt <attempt> --head <head> --evidence <evidence file>`. It probes the remote first (a no-op when already at `head`), pushes exactly `head` under the receipt's exact old-value lease, then records that head's evidence in the change record's `## Build evidence` section. The PR body is not touched. It never creates a second PR. A reprobe `unknown` returns `rewrite-unknown`/`pr-probe-failed` and stops with no second mutation (`halted`); a moved remote returns `rewrite-contended` (re-read context, `contended`); an attempt token not matching the receipt is refused before any push. `leak-detected` (`blocked`): record it with `finalize.block` (reason `leak-detected`, the hit list as the report) and stop `halted`; never reword or force-push past it.

### 8. Merge exactly once

The `finalize.merge` operation with `--id <id> --revision <revision> --head <head>`. It reloads fresh authority and rechecks every merge condition immediately before the effect — implemented, PR link, heads agree, base is the effective base, gate satisfied, approval satisfied, no open children, not superseded — refusing with that condition's token (`not-mergeable`, `pr-not-open`, `unresolved-base`, a child condition, …) and issuing **no** merge call when any fails. It then selects the best merge method the repository settings and the base branch's active rules permit, in the fixed order rebase → merge commit → squash, and attempts exactly that one; the document's `method` field reports it (absent on already-merged recovery). A cleanly observed empty permitted set refuses `blocked` with reason `merge-method-unavailable` before any merge — fix the repository or branch-rule merge settings; it is not `merge-denied` and is never retried with another method. On a private repository whose GitHub plan offers no branch rules, GitHub's plan-gate answer means the branch has no rules: the method comes from the repository settings alone and the result carries a `branch-rules-unavailable` warning finding (only from the run that probed the policy, never on already-merged recovery); any other unreadable branch-rules response stays `unknown`. Before any GitHub call it also validates the change and the records it structurally requires — its `depends_on` targets and stack ancestors (and any other record carrying its id), never `related`, `discovered_from`, or ADR links — and refuses `invalid-state`/`blocked` with reason `record-invalid` (the run is `halted`) when any carries a validation error; the result's `findings` name each bad record's code and path. No merge call was made: repair exactly the records `findings` name — never guess, never edit an unnamed record; no override exists — then re-run finalize. Because this check precedes already-merged recovery, a PR merged outside docket whose scope holds a defective record reports `record-invalid`, not `already-merged`; that is expected (closeout would refuse the same defect), and once repaired the re-run takes the merged-recovery path. It merges at the exact expected head, never requests a branch delete, and verifies the merge authoritatively: a reprobe returns the exact `mergedAt`/merge-commit facts and a Git fetch proves the merge commit reachable from the destination tip. An open PR on reprobe is not merged; a different head/base is `contended`; an unobservable result is `unknown` — none permits closeout. An already-merged exact PR is a verified no-op regardless of who merged it, never a second merge.

`--admin` is honored **only** on an attended, explicitly-named run where a sole maintainer forces past an otherwise-unsatisfiable required review; it is never inferred from an approval absence or a permission error, and a `merge-denied` stays `denied` (`halted`). A named id overrides the `approval-required` skip (step 1); it never overrides malformed state, a wrong PR identity, or an unsafe stack.

### 9. Closeout — archive the records

Every mutating Go transaction re-renders `BOARD.md` in the same commit as the record it reflects, so it needs no separate pass and stays fresh by construction. The board is the live planning view, **never** published to the integration branch.

The `finalize.closeout` operation with `--id <id> [--input <request-file>]`. When the finalize invocation supplied
verification outcomes or late findings, translate that prose into two structured lists — `verification_outcomes`
and `late_findings`, each an array of strings — in a bounded JSON request file passed via `--input`; closeout
renders them under `## Closeout notes` in the same transaction that archives the record, an identical-notes retry
replays as `already-closed-out`, and different notes against an archived record are refused (`final-notes-frozen`). With no
notes, call the unchanged no-input form and archive immediately — no post-merge pause or second user step.
A run that authored a repair (step 6) always sends notes: one `late_findings` entry naming what broke, the claimed
repair commits, and the attempts used, alongside any notes from the invocation. A run whose change carries a `## Finalize blocked` section with an `Authored repair:` remedy from an earlier run sends that repair's facts the same way, one `late_findings` entry per repair — closeout strips the section, so the note is the repair's only surviving trace. A `finalize.merge` result carrying a `branch-rules-unavailable` finding likewise sends one `late_findings` entry recording that the merge method came from the repository settings alone. If closeout refuses that notes request
for any reason, re-run it once without `--input` and route on that result, and the run's final report names every note
that fallback dropped — a lost note never stops the closeout. No
caller-supplied done boolean or archive date: it reloads metadata, reprobes the PR and its destination, derives the
UTC archive date from the verified `mergedAt`, and applies one atomic transaction. Route on `disposition`:

- `done-archived` — an ordinary change merged to the integration branch: marked `done` (only after the merge-commit reachability proof), relocated to the dated archive path, artifact block + spec, plan, and results backlinks + inline board rerendered, validated, committed by explicit path, lease-pushed. Then, outside that transaction, a best-effort follow-up repoints the merged PR's backlink at the archived record.
- `stacked-merged` — the PR merged into a live parent's branch: marked `stacked-merged` in place, not archived, branch and workspace retained until the root lands.
- `root-archived` — a stack root reached integration and every carried descendant is proven. A descendant is carried only when its PR merged into its parent's branch, whether it reads `stacked-merged` or still `implemented`; any other child is left alone and never blocks the root. Proof: its chain of merged PR destinations establishes the carry relationship AND its merged work is verified still present in Git — reachable in the pinned integration history, or exact-content at the root's merge result — since a merged destination alone is a relationship, never proof the content shipped. One transaction archives the root and every descendant using the root's merge date, one board render over the final population. One unproven descendant leaves the root recoverable, zero descendant writes. The same follow-up then repoints the root's and each descendant's PR.
- `already-closed-out` — the promised final state already exists (a response-lost success): a keyed no-op, never a duplicate transition.
- `contended` / `blocked` / `unknown` — a lost race, an illegal source status or destination mismatch, or an unobservable probe; re-read context (`contended`) or stop (`halted`). Close-out is one metadata commit plus the best-effort PR-description backlink repoint; nothing touches the integration branch. A PR description that could not be repointed is a `pr-backlink-pending` warning on an otherwise-final result: report it, never redo the merge; cleanup (step 10) and the maintenance sweep retry it.

**Ticket update.** After `finalize.closeout` returns `done-archived`, `stacked-merged`, `root-archived`, or `already-closed-out` for a change this run closed out, follow the convention's *Automatic ticket updates* for `tickets.auto.pr_merged`; at its third step, invoke `docket-update-ticket` **DIRECTED to:** post the PR-merged update for this change as an automatic update; ask nothing, so anything the skill would ask is answered by posting nothing and reporting one line; then return here. Post once for each change a closeout call was made for, never for a `root-archived` result's `carried_ids`, and never after `contended`, `blocked`, or `unknown`. The line goes in the final report, and the update's outcome never changes the run's disposition.

### 10. Cleanup — Docket-owned resources only

The `finalize.cleanup` operation with `--id <id>`. An ordered, independently retryable suffix: repair the PR description's backlink first when it is pending, remove the workspace from manifest facts, delete the local branch only when its exact recorded tip is worktree-detached and contained in the verified merge chain, and delete the remote ref only under the exact lease after a fresh probe shows no open child PR targets it. Every probe treats present, cleanly absent, and unknown as three outcomes — an injected or real probe error retains the resource with a pending result and `children-retarget-required`/a retention reason, never a destroy. A non-final change refuses (the one pre-final exception is restoring an aborted owned rebase). Stacked-merged changes retain their workspace and branches until the root closes. After `root-archived`, run cleanup for the root, then for each id in its `carried_ids`, reporting each result like the root's; a child's result never changes another's. A carried child's folder and branches go only once its work is proven on the integration branch through its stack; otherwise it keeps everything and reports `pending` (`carry-unproven`, or `destination-mismatch` for an unproven stack relationship), with no delete advice. Cleanup failure never unwinds the merge. Once the workspace leg finishes, any disposition (`cleaned`, `pending`, `children-retarget-required`) may carry a `workspace-remnant` warning naming a leftover folder to delete by hand — name it in the final report; a `workspace-blocked` finding names what blocked the workspace.

### 11. Integration sync — best-effort, end-of-run

After the batch's closeout and cleanup attempts (including already-merged recovery and any pending-retained cleanup), run the `repository.sync-integration` operation once (resolve its argv from the capability catalog) with `--repo-dir <primary checkout path from the startup-check `repository.prepare` context>` and `--json` — not a feature or `.docket` worktree, since it must survive cleanup (step 10) having already deleted the change's own worktree. Surface its outcome separately from the merge/closeout report. Posture: **best-effort.** A sync refusal or failure is reported but never undoes or replaces a completed merge, closeout, or cleanup result, never writes a `## Finalize blocked` marker, and never suppresses unrelated work. If the batch halted after earlier verified merges, still run this suffix when the repository context is valid and execution is not cancelled, and preserve the original halt verdict — the sync outcome never changes it. Never run it through a failed bootstrap or an unknown repository identity. A stacked child never makes its parent branch the target: the operation always resolves the configured integration branch itself. Do **not** add this sync to the per-change merge or closeout steps (8–9); it is the whole run's single end-of-run suffix, run once regardless of how many changes the run closed out.

### 12. Repository-required post-merge rebuild — after sync, verified

Some repositories' agent-instruction files require rebuilding or reinstalling a tool after a merge to the integration
branch. When such a requirement applies, it runs **after** step 11's integration sync — never before it, and never
per-change inside steps 8–9 — and a rebuild is authorized only when that sync's document reported disposition
`advanced` or `already-current` with valid `primary_path` / `integration_branch` / target facts. A `skipped`,
`refused`, or `failed` sync, missing facts, malformed output, or an unobservable outcome leaves the rebuild not
performed — a clean process exit on a deliberate skip is not authorization.

Retain the actual merge-commit ids from step 8's authoritative merge verification (including already-merged
recovery); a feature branch's original head is never a substitute — rebase and squash change commit identity. A
stacked-only merge into a live parent's branch triggers no integration-merge rebuild rule.

Before installing, verify the exact source directory the repository policy names for the install:

- Its canonical identity must be the synced primary checkout, on the expected integration branch,
  with no unfinished Git operation and a clean index and worktree including non-ignored untracked
  files. Read and retain its full HEAD commit id `S`; require `S` to equal the sync document's
  target/after commit ids. Unknown or changed state does not authorize installation.
- Prove every retained merge commit is contained in that source: run
  `git merge-base --is-ancestor <merge-commit> <S>` in the source repository, treating a
  negative answer and a failed probe as two distinct outcomes — neither permits the rebuild. This
  proves the source install reads, not merely a remote-tracking ref or a feature worktree.

Then run the repository's named install operation (argv resolved from the capability catalog) with its stated source
argument; a single successful rebuild may satisfy every verified integration merge in the batch, and a failed install
is never silently retried through another build method. After a successful install, re-check that the source branch,
cleanliness, and HEAD still equal the observations for `S`, then read the installed executable's own identity — the
version operation of the binary at the destination the install actually updated. Require its full, clean commit
identity to equal `S` exactly. A timestamp, version label, short-prefix comparison, or the identity of an older
running process proves nothing; unknown, dirty, mismatching, or unreadable identity is verification failure. The
success report names the verified installed commit; observed source movement is reported honestly as an unverified
rebuild — an installation may already have changed, so never claim it was untouched and never attempt a rollback.

**Failure posture — report separately, reverse nothing.** Any unmet condition keeps every verified merged change
`done` and is reported separately as **binary rebuild incomplete**, naming the failed condition and the source
path. A failed rebuild never reverses a merge, revives a closed change, writes a `## Finalize blocked` marker,
rewrites frozen records or closeout notes, or changes an earlier halt verdict. Never stash, switch branches, reset,
discard files, or build from another checkout to force it. State the obstacle and the recovery sequence: resolve
the reported source state, rerun integration sync, then repeat the proof, install, and identity check — the bare
install command alone is never a sufficient remedy for stale source. A repository whose instructions carry no such
requirement skips this step entirely.

### 13. Memory harvest — last, best-effort

Dispatch the memory writer only after steps 10–12 have finished or been skipped, so a writer that is slow, fails, or never replies has nothing left to block. For each change this run closed out with a fresh `done-archived`, `stacked-merged`, or `root-archived`, one change at a time: read `../docket-convention/references/memory.md` *Harvest* now (blocking), dispatch `docket-memory-writer` with outcome `merged` under the convention's *Docket memory* best-effort rule, wait by the convention's *Waiting for a dispatched agent*, and submit its proposals. Never for a `root-archived` result's `carried_ids`, never after `already-closed-out`, and never after `contended`, `blocked`, or `unknown`. A run that halted on a later change still harvests the changes it closed out. The line you leave while waiting states the merge, cleanup, sync, and rebuild outcomes and that only the memories are pending. If step 12 replaced the binary, run the capability bootstrap again before submitting. The harvest's lines go in the final report and never change the disposition.

## Link check

Two skip reasons from `context.finalize` name a mismatch between the recorded `branch:` and the PR's identity, not an ordinary blocker. Each is `halted` for a non-interactive caller and a human-gated relink for an attended one. **Never reconstruct a branch name and never search for a likely branch or PR** — the only names offered come from the recorded field and the exact PR the prober read.

- **`branch-pr-head-mismatch`** — the recorded `branch:` and the exact PR's reported head disagree. Present the evidence — change id + revision, the recorded `branch:`, the exact PR number and state, and the reported head — and offer exactly three choices:
  - **Trust the PR** — adopt the PR's head as the record: the `change.relink` operation with `--id N --expect-revision V --adopt-pr-head --expect-pr M --expect-head H`.
  - **Trust the record** — keep `branch:` and re-point the record at the correct PR the human supplies: the `change.relink` operation with `--id N --expect-revision V --adopt-pr <ref> --expect-branch B`.
  - **Abort** — no writes.
- **`branch-missing`** — the recorded `branch:` resolves to no remote ref. Offer **only** the exact PR's reported head (the relink op itself proves that remote branch exists); confirm it or abort. Never search for a likely branch or PR.

After a successful relink, **reload and re-probe from scratch** — run the `context.finalize` operation with `--id N` again before any finalize effect; the relinked record is authority only once re-read. A `stale-evidence` / `workspace-conflict` / `pr-unknown` / `candidate-branch-absent` refusal from the relink op is reported to the human **verbatim** and stops the flow, never retried around.

**Non-interactive callers** (implement-next's finalize sweep) never relink autonomously: they `halt` with the structured evidence for a human.

## Abort and the blocked marker

The full abort-and-report set, the two-agent split, the green-repair rule, and the `## Finalize blocked` marker's write shape and lifecycle live in **`references/gate-failure.md`** — **read it at any abort** (a conflict, a red gate, an unavailable dispatch, a denied merge) before recording or reporting. Every abort-and-report point maps to `halted`, leaves the PR open and the change `implemented`, and records the `## Finalize blocked` marker via the `finalize.block` operation (comment first, then the single upserted section; in a private repository no PR comment is posted; the marker is recorded on the change only); the `finalize.clear-block` operation removes it after a successful reprobe. The marker is a visible note: it never stops selection or merge, so the next run retries the change.

## Dispatch unavailability — no fallback

Both gate dispatches (`docket-rebase-resolver`, `docket-integration-repair`) sit outside the convention's dispatch-fallback table as `no-fallback`. Read the convention's *Dispatch-capability resolution* section for when unavailability is established at all — resolution first, then one trivial attempt, and **never** from a tool name. A conflicted rebase whose resolver, or a red gate whose repair, cannot be dispatched takes the `no-fallback` posture: `halted`, exactly as an ambiguous conflict or a stuck repair does. Neither agent is ever substituted inline — reconciling hunks, or authoring a repair, in the same run that then merges that work is the self-approval shape `no-fallback` forbids.
