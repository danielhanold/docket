<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0606 — Close out a change whose work was done outside docket](../../changes/archive/2026-12-30-0606-close-out-a-change-whose-work-was-done-outside-docket.md)**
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
| `confirmed` | no | the token of the warning a person answered |

Its cataloged effect is `metadata-write`. GitHub is only read.

It refuses, writing nothing, when the change is not `proposed`, when `branch:` or `pr:` is recorded, or when `pr_url` is not an `http(s)` URL. A `spec:` is allowed and stays linked. The change's own unmet dependencies, readiness, and `hold` do not matter, because a person is saying the work is finished.

### Order of work

1. **Replay.** A change already archived as `done` and `external` returns the already-closed result and writes nothing.
2. **Refusals.** Status, recorded branch or PR, and request shape are refused before any GitHub call, so nobody is asked to confirm a change that cannot close.
3. **The GitHub read.** It returns facts only: whether the PR could be read, its state, its base branch, and whether it is in this repository, in another one, or unknown.
4. **The transaction.** On the state it commits to, it repeats the refusals, works out the waiting changes, picks the one outcome below, and checks the confirmation.

### The PR check

| Code | When | Confirmation |
|---|---|---|
| (verified) | the PR is merged, and none of the three merged cases below applies | none |
| `pr-open` | the PR is open; the message says whether it is approved or a draft | needed |
| `pr-closed-unmerged` | the PR was closed without merging | needed |
| `pr-merged-elsewhere` | the PR is in this repository and merged into a branch other than the integration branch | needed |
| `pr-merged-other-repo` | the PR is merged in another repository, and at least one change is waiting on this one | needed |
| `pr-merged-repo-unknown` | the PR is merged, but docket could not tell whether it is in this repository | needed, always |
| `pr-unverified` | docket could not read the PR | needed |
| `no-pr` | no `pr_url` was given | needed |

- Read the PR with one `ViewPullRequest` call. It accepts any repository and returns the state, draft and approval flags, and base branch. Build the repository from the URL (host, owner, name) and read the number through `parsePRRef`. Do not add a second merge read, which could disagree with the first.
- `pr-unverified` covers every failed or impossible read: no access, not found, `gh` missing or signed out, a timeout, or a URL that is not a GitHub PR. A failed read is never reported as "not merged" and never as merged. The message gives the reason.
- "This repository" means the discovered repository identity equals the PR's, ignoring case. Take the PR's identity from the URL GitHub returns, not the one the person typed, so a link that uses a renamed repository's old name is still judged correctly.
- Discovering this repository is a separate call that can fail on its own. A failed discovery is never read as "another repository": it gives `pr-merged-repo-unknown`, whose message names the branch the PR merged into and says docket could not tell which repository it is in.
- For another repository, the message and result name the repository and the branch the PR merged into.
- A change is waiting on this one when it is not final and names this change directly in `depends_on` or `stacked_on`. Changes further down the chain do not count: they still wait on those. Every warning lists changes by this one rule.

### Confirmation

When confirmation is needed and `confirmed` does not match, nothing is written. The result is `invalid-state` with disposition `confirmation-required`. It carries the code, a plain message, the changes waiting on this one, a confirmation token, and, for `pr-unverified` and `no-pr`, the checklist:

- Any PR for this work is merged, not just approved.
- Any code later changes need is on the main branch.
- Nothing in the change is left undone.

For `pr-merged-other-repo` the message asks one question instead of showing the checklist:

```
PR acme/api#88 is merged into main in acme/api, not in this repository.
Closing #650 unblocks #700 and #712.
Is that work ready for them to use?
```

**The token ties an answer to the warning it answers.** It is opaque and derived from the outcome code, the record revision, the PR (or its absence), the branch it merged into, and the ids of the waiting changes. The caller sends it back as `confirmed`, and the transaction recomputes it. A missing token, a bare code, or a token from any other warning does not match, and docket returns the current warning with its own token. So the warning must be issued before a close can be confirmed, and docket asks again when the PR's outcome changes, a different PR is named, or a change starts or stops waiting on this one.

The token does not prove that a person answered. That rule lives in the skills below.

Every call reads the PR again. When the fresh outcome needs no confirmation, the change closes and any `confirmed` value is ignored.

The other dispositions follow `change.complete`: closed, already closed, `contended`, and `failed`.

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

A verified close says `Merge: verified by docket, merged into <branch>` and has no confirmation line. A `pr-merged-other-repo` close carries both facts: the verified merge, naming the repository and branch, and that a person confirmed the work was ready for the listed changes. A `pr-merged-repo-unknown` close says the PR merged into the named branch and that docket could not tell whether that was this repository. For the checklist codes, the confirmation line says the checklist was confirmed. Omit the PR and note lines when there is nothing to put in them. The note is authored text, so bound and validate it as other authored fields are; it must not be able to open a section or a managed block.

### The `external` value

- `external` is a member of the stored deliverable set, so records decode and validate.
- `change.create` and `change.groom` refuse it, so what may be stored and what may be requested must be separated. Keep the published `deliverables` vocabulary as the full stored set: `TestVocabularyConstCompleteness` requires it to match the `Deliverable` constants in both directions, and that guard must not be loosened. Add a second vocabulary for the requestable values, point both request fields at it, and test that it equals the full set without `external`. The refusal text from `deliverableList` lists the requestable values.
- `change.mark-implemented` and `change.complete` already refuse any deliverable but their own. Fix the wording of mark-implemented's refusal, which assumes the only other value is `results-artifact`.
- Find every reader that tests for `DeliverableResultsArtifact` or `DeliverablePR` with a whole-repository search, and decide each one. Those that mean "ended without a docket PR" must include `external`: finalize cleanup, the sweep's PR read and its assessment, and the legacy-row rule in the artifact renderer. Those that mean "has a results file" must not: run verification and the `results_completed` ticket event.
- Cleanup and the sweep find no recorded branch on an `external` change and report nothing to clean. They make no GitHub call for it.

### Skills

- **docket-new-change** gains an outside-close sub-path beside its proposed-kill sub-path, and its description says it covers closing a change whose work was done outside docket. The agent collects the PR link and note when the person offers them, calls the operation, and on `confirmation-required` shows the message, the changes that would unblock, and the checklist. It sends the warning's token only after the person answers that warning in that conversation. It never answers for them. With no person in the conversation, it stops and reports the warning. The person never sees or types the token, and it asks nothing when the operation closed the change without needing confirmation.
- **docket-groom-next** offers this as an exit and points to that sub-path, as it does for kill.
- **docket-finalize-change** stays an agent that cannot ask questions. When it is named a `proposed` change with no PR, it still halts, and its report tells the person to ask for the change to be closed as done outside docket, which `docket-new-change` handles. The `not-finalizable` message from the finalize context says the same for a `proposed` change. Neither names the operation or its `confirmed` field, because the session that receives the report may not have loaded the rule about waiting for a person. The skill never proposes switching the deliverable and writing a results file as a workaround.
- Autonomous workflows never call the operation.
- Pin the wait-for-a-person rule, the no-person stop, and finalize's pointer in the existing `internal/repoguard` prose-contract tests.
- The convention and its close-out reference describe the third ending. No automatic ticket update runs for it.

### Memory

After a fresh close that docket verified, where the PR is in this repository, docket-new-change runs the existing harvest: it dispatches `docket-memory-writer` with outcome `merged`, following the memory reference's *Harvest*, and submits what the writer proposes. The PR to read is the one the operation checked, not `pr:`, which is empty. There is no results file, and a spec only when one is linked, so the payload omits what does not exist.

- The operation's result says whether the close was verified and whether the PR is in this repository, so the skill never works that out itself.
- Every other close harvests nothing and says nothing about it: a PR in another repository (its lessons are about other code, and could carry that repository's private details into this one), a close a person confirmed, and an already-closed replay.
- The existing best-effort rule applies unchanged. `memory.enabled: false` skips it silently, and any failure costs one report line and never affects the close.
- Update the places that list what is harvested: the convention's *Docket memory* section, the memory reference, the memory writer's own instructions if they assume a results file or a recorded PR, the memory concept page, and `docs/guide/remembering-why.md`. `internal/repoguard/memory_agents_contracts_test.go` pins some of those sentences, so update it with them.

### Docs

Update the lifecycle concept page, including its rule that a `pr` change is never done on a person's say-so (still true) and the new ending beside it. Update the CLI reference, the fields and outcomes references, the glossary, `docs/guide/capturing-work.md` (its deliverable values, lifecycle, and when a dependency clears), and the memory and ticket pages where they list the endings. Regenerate the embedded assets.

Record an ADR for the third ending. It extends ADR-0151 and does not replace it: `done` can now rest on a person's confirmation, and the record always says so.

## Verification

- One test per check outcome, plus: a token from an earlier outcome asks again, a PR merged into this repository's integration branch needs no confirmation, and a replay writes nothing.
- A PR merged in another repository: closes with no question when nothing is waiting; asks and names the changes when a `depends_on` or `stacked_on` change is waiting; ignores final changes and changes further down the chain; and still asks when a dependent is added after the PR read.
- The token: a bare outcome code on the first call is refused with the warning; a token stops matching when a waiting change is added or removed, when a different PR is named, and when the PR's outcome changes.
- A failed repository discovery with a merged PR always asks, even when nothing is waiting, and is never recorded as verified. A PR in this repository linked by the repository's old name is judged as this repository.
- Inject a failing PR read and assert `pr-unverified`, never `pr-open` or a verified close.
- Refusals for each non-`proposed` status, and for a recorded branch or PR, each with no GitHub call.
- `change.create` and `change.groom` refuse `external`, and an archived `external` record validates cleanly.
- Cleanup and the sweep on an `external` change whose section names an outside PR make no GitHub call.
- The memory step is directed only for a verified close in this repository; the result distinguishes that case from a verified close elsewhere and from a confirmed close.
- A change that depended on the closed one becomes build-ready, and the confirmation result named it.
- The capability catalog has a byte budget. One entry should fit; measure it.
- For a person, in the results file: close one change against a real PR in another repository, one against a repository the `gh` login cannot see, and one through a renamed repository's old link. No test can prove how GitHub answers those reads.

## Left to the builder

Exact Go names, message wording, disposition spellings (specific `already-*` form, per ADR-0151), and where the checklist text lives, provided it has one source.
