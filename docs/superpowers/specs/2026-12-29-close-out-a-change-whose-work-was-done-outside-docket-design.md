<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0606 — Close out a change whose work was done outside docket](../../changes/active/0606-close-out-a-change-whose-work-was-done-outside-docket.md)**
<!-- docket:backlink:end -->

# Close out a change whose work was done outside docket

## Intent

Some changes are placeholders: they track work that someone does entirely outside docket, sometimes linked to a ticket. When that work is finished, a person needs to close the change as finished, with a record that says honestly how docket knows.

No ending fits today. Finalize needs a recorded PR. `change.complete` needs a results file and a build-ready change. `change.kill` records the work as abandoned. In the case that prompted this change, a person believed the work was done, but its PR was only approved, not merged. The agent then proposed a made-up results file to get past the refusal.

## Goals

- Close a placeholder as `done` with no spec, plan, branch, docket PR, or results file.
- Catch the "approved but not merged" mistake before closing.
- Always let the person close anyway, including when docket cannot read the PR or there is none.
- Record whether docket verified the merge or a person confirmed it.
- Keep the lessons from an outside PR that merged in this repository.

## Non-goals

- Detecting on its own that outside work finished.
- Working out whether outside work is usable here: no deployment or release checks, no reading of code to judge it, and no new integrations.
- Changing how `pr` and `results-artifact` changes end.
- Changing the linked ticket's status, or posting to it automatically.
- Closing `in-progress`, `blocked`, or `deferred` changes this way.
- Showing the ending on the board.

## The risk, and how it is handled

`done` satisfies `depends_on`. Closing too early therefore leaves a wrong record and also makes dependent changes buildable against code that may not be on the integration branch. Docket normally proves the merge itself. Here it proves what it can, names the changes that would be unblocked, and otherwise asks a person. A merge in another repository proves less than one here: this repository may still need a release, a version bump, or a deploy before it can use that code. Docket cannot know that, so it asks when another change is waiting on the answer. It never refuses permanently because of a PR's state.

## Approaches

1. **A separate operation and a new `external` deliverable (chosen).** ADR-0151 already says the deliverable decides a change's one ending, so a third value extends that rule and adds no final status. Cost: one more operation and one more value.
2. **Extend `change.complete`.** No new operation, but one command would carry two rule sets: one needs a results file and never asks, the other needs no file and may ask.
3. **Keep `deliverable: pr` and put the outside PR in `pr:`.** Smallest on paper, but cleanup, the sweep, and the PR-backlink repair would treat that PR as docket's own, and docket could edit its description.

## Design

### The operation

`change.close-external` (`docket change close-external --request <file> [--repo-dir <dir>]`) takes:

| Field | Required | Meaning |
|---|---|---|
| `change_id`, `path`, `revision` | yes | pins the record, as every lifecycle operation does |
| `pr_url` | no | the outside PR or merge request, a full `http(s)` URL |
| `note` | no | short text about the outside work |
| `confirmed` | no | the confirmation code a person answered |

Its cataloged effect is `metadata-write`. GitHub is only read.

It refuses, writing nothing, when the change is not `proposed`, when `branch:` or `pr:` is recorded, or when `pr_url` is not an `http(s)` URL. A `spec:` is allowed and stays linked. The change's own unmet dependencies, readiness, and `hold` do not matter, because a person is saying the work is finished.

### The PR check

The check runs before the transaction and has exactly one outcome:

| Code | When | Confirmation |
|---|---|---|
| (verified) | the PR is merged, and neither merged case below applies | none |
| `pr-open` | the PR is open; the message says whether it is approved or a draft | needed |
| `pr-closed-unmerged` | the PR was closed without merging | needed |
| `pr-merged-elsewhere` | the PR is in this repository and merged into a branch other than the integration branch | needed |
| `pr-merged-other-repo` | the PR is merged in another repository, and at least one change is waiting on this one | needed |
| `pr-unverified` | docket could not read the PR | needed |
| `no-pr` | no `pr_url` was given | needed |

- Use the existing GitHub client. `ViewPullRequest` and `ProbeMerged` already accept any repository, so build the repository from the URL (host, owner, name) instead of from the checkout. Read the number through `parsePRRef`.
- `pr-unverified` covers every failed or impossible read: no access, not found, `gh` missing or signed out, a timeout, or a URL that is not a GitHub PR. A failed read is never reported as "not merged" and never as merged. The message gives the reason.
- "This repository" means the discovered repository identity equals the URL's, ignoring case. When discovery fails, treat the PR as being in another repository. For another repository, the message and result name the repository and the branch the PR merged into.
- A change is waiting on this one when it is not final and names this change directly in `depends_on` or `stacked_on`. Changes further down the chain do not count: they still wait on those. Every warning lists changes by this one rule.
- Decide `pr-merged-other-repo` on the state the transaction commits to, so a dependent added after the PR check still causes the question.

### Confirmation

When confirmation is needed and `confirmed` does not equal the current code, nothing is written. The result is `invalid-state` with disposition `confirmation-required`, and it carries the code, a plain message, the changes waiting on this one, and, for `pr-unverified` and `no-pr`, the checklist:

- Any PR for this work is merged, not just approved.
- Any code later changes need is on the main branch.
- Nothing in the change is left undone.

For `pr-merged-other-repo` the message asks one question instead of showing the checklist:

```
PR acme/api#88 is merged into main in acme/api, not in this repository.
Closing #650 unblocks #700 and #712.
Is that work ready for them to use?
```

Every call checks the PR again. If the code changed since the person answered (the PR was open and has now been closed without merging), the old answer does not count and docket asks again. A PR that has merged in the meantime is judged as merged: it closes with no confirmation, ignoring any `confirmed` value, unless one of the two merged cases applies, which asks its own question.

The other dispositions follow `change.complete`: closed, already closed (a safe replay for a `done` `external` change), `contended`, and `failed`.

### The record

One transaction, modelled on `change.kill` and `change.complete`, does the following:

- sets `status: done`, `deliverable: external`, and `updated:`;
- adds `## Closed outside docket`;
- moves the record to `archive/`, dated by the transaction's UTC clock;
- re-renders `## Artifacts`, repoints a linked spec's backlink, and re-renders the board.

`pr:` stays empty. The outside link appears only in the new section:

```
## Closed outside docket

- PR: https://github.com/acme/api/pull/88
- Merge: not verified. The PR was open when this was closed.
- Confirmed by a person: close anyway
- Note: Platform team shipped this in their own repo.
```

A verified close says `Merge: verified by docket, merged into <branch>` and has no confirmation line. A `pr-merged-other-repo` close carries both facts: the verified merge, naming the repository and branch, and that a person confirmed the work was ready for the listed changes. For the checklist codes, the confirmation line says the checklist was confirmed. Omit the PR and note lines when there is nothing to put in them. The note is authored text, so bound and validate it as other authored fields are; it must not be able to open a section or a managed block.

### The `external` value

- `external` is a member of the stored deliverable set, so records decode and validate.
- `change.create` and `change.groom` refuse it. Their published schema vocabulary lists only `pr` and `results-artifact`. The two uses of `AllDeliverables` and `ParseDeliverable` (what may be stored, what may be requested) must therefore be separated.
- `change.mark-implemented` and `change.complete` already refuse any deliverable but their own. Fix the wording of mark-implemented's refusal, which assumes the only other value is `results-artifact`.
- Find every reader that tests for `DeliverableResultsArtifact` or `DeliverablePR` with a whole-repository search, and decide each one. Those that mean "ended without a docket PR" must include `external`: finalize cleanup, the sweep's PR read and its assessment, and the legacy-row rule in the artifact renderer. Those that mean "has a results file" must not: run verification and the `results_completed` ticket event.
- Cleanup and the sweep find no recorded branch on an `external` change and report nothing to clean. They make no GitHub call for it.

### Skills

- **docket-new-change** gains an outside-close sub-path beside its proposed-kill sub-path, and its description says it covers closing a change whose work was done outside docket. The agent collects the PR link and note when the person offers them, calls the operation, and on `confirmation-required` shows the message, the changes that would unblock, and the checklist. It sends `confirmed` only after the person answers in that conversation. It never answers for them, and it asks nothing when the operation closed the change without needing confirmation.
- **docket-groom-next** offers this as an exit and points to that sub-path, as it does for kill.
- **docket-finalize-change** stays an agent that cannot ask questions. When it is named a `proposed` change with no PR, it still halts, and its report says how to close a change whose work was done outside docket. The `not-finalizable` message from the finalize context says the same for a `proposed` change. The skill never proposes switching the deliverable and writing a results file as a workaround.
- Autonomous workflows never call the operation.
- The convention and its close-out reference describe the third ending. No automatic ticket update runs for it.

### Memory

After a fresh close that docket verified, where the PR is in this repository, docket-new-change runs the existing harvest: it dispatches `docket-memory-writer` with outcome `merged`, following the memory reference's *Harvest*, and submits what the writer proposes. The PR to read is the one the operation checked, not `pr:`, which is empty. There is no results file, and a spec only when one is linked, so the payload omits what does not exist.

- The operation's result says whether the close was verified and whether the PR is in this repository, so the skill never works that out itself.
- Every other close harvests nothing and says nothing about it: a PR in another repository (its lessons are about other code, and could carry that repository's private details into this one), a close a person confirmed, and an already-closed replay.
- The existing best-effort rule applies unchanged. `memory.enabled: false` skips it silently, and any failure costs one report line and never affects the close.
- Update the places that list what is harvested: the convention's *Docket memory* section, the memory reference, the memory writer's own instructions if they assume a results file or a recorded PR, and the memory concept page.

### Docs

Update the lifecycle concept page, including its rule that a `pr` change is never done on a person's say-so (still true) and the new ending beside it. Update the CLI reference, the fields and outcomes references, the glossary, and the memory and ticket pages where they list the endings. Regenerate the embedded assets.

Record an ADR for the third ending. It extends ADR-0151 and does not replace it: `done` can now rest on a person's confirmation, and the record always says so.

## Verification

- One test per check outcome, plus: a stale `confirmed` code asks again, a PR merged into this repository's integration branch needs no confirmation, and a replay writes nothing.
- A PR merged in another repository: closes with no question when nothing is waiting; asks and names the changes when a `depends_on` or `stacked_on` change is waiting; ignores final changes and changes further down the chain; and is treated as another repository when discovery fails.
- Inject a failing PR read and assert `pr-unverified`, never `pr-open` or a verified close.
- Refusals for each non-`proposed` status, and for a recorded branch or PR.
- `change.create` and `change.groom` refuse `external`, and an archived `external` record validates cleanly.
- Cleanup and the sweep on an `external` change whose section names an outside PR make no GitHub call.
- The memory step is directed only for a verified close in this repository; the result distinguishes that case from a verified close elsewhere and from a confirmed close.
- A change that depended on the closed one becomes build-ready, and the confirmation result named it.
- The capability catalog has a byte budget. One entry should fit; measure it.
- For a person, in the results file: close one change against a real PR in another repository, and one against a repository the `gh` login cannot see. No test can prove how GitHub answers those reads.

## Left to the builder

Exact Go names, message wording, disposition spellings (specific `already-*` form, per ADR-0151), and where the checklist text lives, provided it has one source.
