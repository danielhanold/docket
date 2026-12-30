---
id: 606
slug: 'close-out-a-change-whose-work-was-done-outside-docket'
title: 'Close out a change whose work was done outside docket'
status: 'done'
priority: 'medium'
type: 'feat'
deliverable: 'pr'
created: '2026-12-29'
updated: '2026-12-30'
depends_on: []
stacked_on:
related: [559, 583, 587]
discovered_from: []
adrs: [151, 169]
spec: 'docs/superpowers/specs/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-design.md'
plan: 'docs/superpowers/plans/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket.md'
results: 'docs/results/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'feat/close-out-a-change-whose-work-was-done-outside-docket'
pr: 'https://github.com/danielhanold/docket/pull/468'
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
| Spec | [2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-design.md](../../superpowers/specs/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-design.md) |
| Spec (merged) | [2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-design.md) |
| Plan | [2026-12-29-close-out-a-change-whose-work-was-done-outside-docket.md](../../superpowers/plans/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket.md) |
| Results | [2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-results.md](../../results/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-results.md) |
| ADRs | [ADR-0151](../../adrs/0151-a-change-s-deliverable-decides-how-it-reaches-done-done-no-l.md), [ADR-0169](../../adrs/0169-work-finished-outside-docket-closes-as-done-through-its-own.md) |
<!-- docket:artifacts:end -->

## Why

A change is sometimes only a placeholder: a stub that tracks work someone else will do, often linked to a ticket but not always. That work is then done entirely outside docket, with no docket spec, claim, branch, or recorded PR. When it is finished, there is no proper way to close the change.

Today's endings do not fit:

- **Finalize** closes a change through its recorded, merged PR. A stub that is still `proposed`, with no branch or PR on record, is refused. Merging the outside PR does not close the change either, because docket does not know about it.
- **`change.complete`** accepts only `results-artifact` changes with an attached results file, and a `proposed` change must also be build-ready, which requires a spec.
- **`change.kill`** archives the change, but as abandoned, which is wrong for work that shipped.

In a typical case, the outside work was finished and its PR was approved, but finalize halted. The agent then proposed a workaround: switch the deliverable to `results-artifact`, write a short results file pointing at the outside PR, and complete the change. That leaves a misleading record and creates paperwork only to satisfy the operation. This comes up often.

## What changes

Add `docket change close-external`, which closes a `proposed` change as `done` when its work was done outside docket. It needs no spec, plan, branch, docket PR, or results file, and works with or without a linked ticket. The person may give a link to the outside PR and a short note.

- **Docket checks the PR first.** If it is merged into this repository's main branch, the change closes with no questions.
- **If it is merged in another repository,** docket asks once whether the work is ready to use, but only when other changes are waiting on this one, and it names them. Otherwise the change closes with no questions.
- **If the PR is not merged, merged into another branch here, or merged somewhere docket cannot identify, docket warns** and names the changes that closing would unblock. The person can close anyway.
- **If docket cannot read the PR, or there is none,** it shows a short checklist for the person to confirm: any PR is merged, needed code is on the main branch, and nothing is left undone.
- **An answer counts only for the warning it was given to.** If the PR's state or the waiting changes differ by then, docket asks again.
- **The record says how docket knows:** merge verified, or confirmed by a person. The outside PR link lives in its own section, never in `pr:`.

When docket verified the merge and the PR is in this repository, the usual memory step runs after the close, so lessons from its review are kept. No other outside close saves memories.

The change gets a third deliverable value, `external`, which only this command sets. This extends ADR-0151 and adds no new final status. A person asks for it in plain words through docket-new-change or while grooming; finalize points to it instead of only halting. Agents never confirm on a person's behalf.

## Acceptance criteria

- A change whose outside PR merged into this repository's main branch closes in one step, and its record says docket verified the merge.
- A change whose PR merged in another repository closes in one step when no unfinished change directly depends on or is stacked on it. Otherwise docket lists those changes and needs one confirmation, and the record keeps both the verified merge and the confirmation.
- An open or closed-without-merging PR produces a warning that names the dependent changes; nothing is written until a person confirms.
- A PR docket cannot read, or no PR at all, produces the checklist and can still be closed. A failed read is never reported as "not merged".
- A PR merged into another branch of this repository, or merged where docket cannot tell the repository, always needs a confirmation.
- A change cannot be confirmed before its warning was issued. An answer stops counting when the PR, its state, or the waiting changes differ from the warning.
- `change.create` and `change.groom` refuse `external`; changes that are not `proposed` are refused.
- Cleanup and the sweep never touch or look up the outside PR.
- Memories are saved only after a close docket verified against a PR in this repository; a memory failure never affects the close.
- When named such a change, finalize's report points the person to docket-new-change, not to the raw command.

## Out of scope

- Detecting on its own that outside work has finished, for example by watching tickets or PRs.
- Changing how changes built through docket are finalized, completed, or killed.
- Changing the status of the linked ticket, or posting to it automatically.
- Closing in-progress, blocked, or deferred changes this way.
- Showing on the board how a change ended.

## Reconcile log

### 2026-12-30

Unchanged against `8ce35a016` (main). The spec was groomed against this tip: the deliverable readers it names (cleanup, the sweep's PR read and assessment, the legacy-row rule, run verification, the `results_completed` ticket event), `ViewPullRequest`, `parsePRRef`, `TestVocabularyConstCompleteness`, and `change.complete` are all present as described. ADR-0151 is still Accepted, and related changes 559, 583, and 587 are done.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 6c86d22573c79709fe7b975d7891b9a89b44e8cf
ran_at:   2026-12-30T03:03:22Z
<!-- docket:build-evidence:end -->
