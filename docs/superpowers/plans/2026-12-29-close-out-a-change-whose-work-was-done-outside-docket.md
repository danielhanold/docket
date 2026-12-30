<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0606 — Close out a change whose work was done outside docket](../../changes/archive/2026-12-30-0606-close-out-a-change-whose-work-was-done-outside-docket.md)**
<!-- docket:backlink:end -->

# Close Out a Change Whose Work Was Done Outside Docket — Implementation Plan

> **For agentic workers:** `docket-build` executes this plan task by task: one worker and one commit per task, strictly in order. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `docket change close-external`, which closes a `proposed` change as `done` when its work was done outside docket, records how docket knows, and asks a person only when docket cannot prove enough itself.

**Architecture:** A third stored deliverable, `external`, that only the new operation writes. The operation reads the outside PR once before its transaction (facts only) and decides the outcome inside the transaction's `Plan`, on the tree it commits to. A token derived from the warning ties a person's answer to that exact warning. Skills carry the rule that a person must answer.

**Tech Stack:** Go (cobra CLI, `internal/domain`, `internal/app`, the transaction engine, `internal/githubcli`), Markdown skills embedded through `go generate ./internal/assets/`.

**Spec:** `docs/superpowers/specs/2026-12-29-close-out-a-change-whose-work-was-done-outside-docket-design.md` (metadata branch)

## Global Constraints

- The cataloged effect is `metadata-write`. GitHub is only read: at most one `ViewPullRequest` and one `DiscoverRepository` per call. No `ProbeMerged`, no second merge read.
- A failed read is never reported as "not merged" and never as merged. A failed repository discovery is never read as "another repository".
- `pr:` stays empty. The outside link appears only in `## Closed outside docket`.
- `TestVocabularyConstCompleteness` must not be loosened.
- Token value: opaque; derived from outcome code, record revision, PR (or its absence), the branch it merged into, and the waiting change ids.
- Skill bodies ship into other repositories: no sentence that is true only in this one. Docs and skills describe current behavior only, with no change or PR citations. ADR links in a page's existing *Decided in* list are the exception.
- After any edit under `skills/` or `agents/`, run `go generate ./internal/assets/` and commit the regenerated files in the same task.
- Mutation-check every new guard: break the thing it guards, see it fail, restore it.
- Workers run the focused tests named in their task. The full suite runs once, after the last task. New integration tests take the `TestIntegrationChangeRuntime` prefix so an existing shard runs them.
- Not build tasks: the ADR for the third ending, and the three manual GitHub checks (results file).

## Decisions for every reader of the deliverable

| Reader | Decision |
|---|---|
| `internal/domain/types.go` | Add the constant, the requestable subset, and `EndsWithoutPR` (Task 1) |
| `internal/domain/entities.go`, `internal/repository/decode.go` | No change: both go through `ParseDeliverable` |
| `internal/domain/actions.go` `MarkImplemented`, `Complete` | No change: each already refuses any value but its own |
| `internal/app/change_create.go`, `change_groom.go`, request values | Refuse `external` (Task 1) |
| `change_create.go` `validateStackParentDeliverable`, `change_groom.go` `groomStackingProblem` | No change. They refuse stacking on a `results-artifact` parent. A change may already be stacked on one that later closes `external`, and refusing would block grooming that child |
| `internal/app/change_implemented.go` | Reword the refusal (Task 1) |
| `internal/app/finalize_cleanup.go`, `maintenance.go`, `maintenance_assess.go`, `internal/render/artifacts.go` | These mean "ended without a docket PR": include `external` (Task 1) |
| `internal/app/run_verify.go`, `ticket_context.go` (`prMerged`, `ticketMerge`, `ticketEvent`) | These mean "has a results file" or "docket's own PR merged": no change. Tests pin the ticket events (Task 1) |
| `internal/app/validation_text.go` | No change: its remedy names what a person may set, and only the operation sets `external` |
| `internal/app/status.go`, `implementation_context.go`, `internal/render/record.go` | No change: they pass the stored text through; new records are never `external` |
| Stacked children (`domain.ResolveEffectiveBase`) | No change: a `done` parent resolves to the integration branch by status, whatever its deliverable. A test pins it (Task 1) |

## Review Focus

1. A PR link copied from a sub-page (`…/pull/88/files`, `…/pull/88?w=1`, `…/pull/88#issuecomment-5`) reads PR 88 (Task 2).
2. A GitLab merge-request link, or a link such as `https://example.com/x/y#12`, gives `pr-unverified` with no GitHub call, never PR 12 (Task 2).
3. `gh` is not installed: the call returns the `pr-unverified` warning, not a command error (Tasks 2 and 3).
4. A note that spans lines, or carries `<!--`, is refused before anything is read or written (Task 3).
5. An older stub with no `deliverable:` key, or one with `hold: true`, still closes (Task 3).

---

### Task 1: The `external` value and every existing reader

**Files:**
- Modify: `internal/domain/types.go`, `internal/app/schema_vocab.go`, `internal/app/change_create.go`, `internal/app/change_groom.go`, `internal/app/change_implemented.go`, `internal/app/finalize_cleanup.go`, `internal/app/maintenance.go`, `internal/app/maintenance_assess.go`, `internal/render/artifacts.go`
- Test: the existing `_test.go` beside each, plus `internal/domain/stack_test.go`, `internal/app/ticket_context_test.go`, `internal/repository/validate_test.go`

**Interfaces — Produces:**
- `domain.DeliverableExternal Deliverable = "external"`, a member of `AllDeliverables` (last) and accepted by `ParseDeliverable`.
- `domain.RequestableDeliverables []Deliverable` = `pr`, `results-artifact`; `func ParseRequestableDeliverable(s string) (Deliverable, bool)`.
- `func (d Deliverable) EndsWithoutPR() bool`: true for `results-artifact` and `external`; false for `pr` and for an unknown value (`""`).
- Schema vocabulary `requestable_deliverables`.

- [ ] **Step 1: Write the failing tests.**
  - `types_test.go`: extend the parse table with `external`; `TestRequestableDeliverables` asserts the slice equals `AllDeliverables` with `DeliverableExternal` removed, and `ParseRequestableDeliverable("external")` is false; `TestEndsWithoutPR` covers all four cases above.
  - `schema_vocab_test.go`: `TestRequestableDeliverablesVocabulary` asserts `requestable_deliverables` equals the emitted `deliverables` members minus `external`, and that the `deliverable` request field of both `change.create` and `change.groom` names `requestable_deliverables`. `TestVocabularyConstCompleteness` stays untouched.
  - `change_create_test.go`, `change_groom_test.go`: a request with `external` gets `unknown-deliverable`, no engine call, and the message ``unknown deliverable "external"; valid values are pr, results-artifact``. For groom, cover the `spec`, `revise`, and `re-enable` outcomes.
  - `validate_test.go`: add `deliverable: external` to the list of values that raise no `change-deliverable-unknown`; an archived `done` external record with no `pr:`, `results:`, or `branch:` validates with no findings.
  - `stack_test.go`: a child stacked on a `done`, `external` parent resolves to `{BaseResolved, <integration branch>}`.
  - `finalize_cleanup_test.go`: `FinalizeCleanup` on a done external record with no branch, whose body has `## Closed outside docket` naming `https://github.com/acme/api/pull/88`, returns `no-op` / `already-clean` using the `raNoGitHub` seam, which fails on any call.
  - `maintenance_assess_test.go`: the same record is `skipped` / `snapshot-no-work`, no workspace is inspected, and `gatherSweepSharedFacts` makes zero `PRBatch` calls, also when a stray `pr:` is hand-typed.
  - `artifacts_test.go`: copy `TestArtifactBlockCompletedResultsArtifactLinksMetadataBranch` for `external`.
  - `ticket_context_test.go`: on a done external record, `pr_merged` gives `ReasonTicketNoPR` and `results_completed` gives `ReasonTicketNotResultsArtifact`.
  - `change_implemented_test.go`: update the refusal text (Step 3).
- [ ] **Step 2: Run them; expect failures** (undefined names first).
  `go test ./internal/domain ./internal/render ./internal/repository && go test ./internal/app -run 'Deliverable|Vocabular|Schema|Cleanup|Sweep|Assess|TicketContext|Implemented|ChangeCreate|ChangeGroom'`
- [ ] **Step 3: Implement.**
  - `deliverableList()` lists `RequestableDeliverables`. The create and groom shape checks call `ParseRequestableDeliverable`; both request tags become `docket:"enum=requestable_deliverables"`.
  - The four "ended without a docket PR" readers replace `== domain.DeliverableResultsArtifact` with `.EndsWithoutPR()`: the `StatusDone` case of `FinalizeCleanup`, the batched PR read in `gatherSweepSharedFacts`, `completed` in `sweepAssessHistorical`, and `legacyArtifactBranch`. Update their comments to describe both endings. External changes reuse `finalizeCleanupResultsArtifact`.
  - `change_implemented.go` refusal: `change %04d has deliverable %q, not pr; only a pr change can be marked implemented`.
- [ ] **Step 4: Run the Step 2 command; expect PASS.** Mutation check: revert each `.EndsWithoutPR()` call in turn and see its test fail.
- [ ] **Step 5: Commit** `feat(change): add the external deliverable and separate it from requestable values (change 0606)`

---

### Task 2: The transition, the PR read, and the outcome decision

No command yet: this task delivers the pure parts and their tests.

**Files:**
- Modify: `internal/domain/actions.go`, `internal/domain/graph.go`, `internal/app/finding_codes.go`, `internal/app/change_lifecycle.go` (`illegalSourceVerb`)
- Create: `internal/app/external_close_check.go`
- Test: `internal/domain/actions_test.go`, `internal/domain/graph_test.go`, `internal/app/external_close_check_test.go`

**Interfaces — Produces:**

```go
// domain
func CloseExternal(c Change) (ActionResult, *PolicyFailure) // reasons: illegal-source-status, branch-recorded, pr-recorded
func DirectlyWaitingOn(s Snapshot, id ChangeID) []ChangeID  // ascending, unique

// app
type ExternalPRReader interface {
	DiscoverRepository(ctx context.Context, dir string) (githubcli.Repository, error)
	ViewPullRequest(ctx context.Context, repo githubcli.Repository, number int) (githubcli.PullRequest, error)
}
type OpenExternalPRReader func() (ExternalPRReader, error)

type externalPRPlace string // externalPRHere, externalPRElsewhere, externalPRPlaceUnknown

type externalPRFacts struct {
	Given    bool   // a pr_url was given
	URL      string // GitHub's own URL once read, else the typed one
	Read     bool
	Reason   string // why the read failed; one line
	Number   int
	RepoName string // "acme/api"; the host is prefixed when it is not github.com
	State    githubcli.State
	Draft, Approved bool
	Base     string
	Place    externalPRPlace // set only for a merged PR
}
func readExternalPR(ctx context.Context, open OpenExternalPRReader, repoDir, prURL string) externalPRFacts

type externalCloseOutcome struct {
	Code      FindingCode // "" means docket verified it and nobody is asked
	Message   string
	Waiting   []domain.ChangeID
	Token     string
	Checklist []string
}
func decideExternalClose(id domain.ChangeID, revision string, f externalPRFacts, integration string, waiting []domain.ChangeID) externalCloseOutcome
func externalCloseSection(f externalPRFacts, out externalCloseOutcome, integration, note string) string
```

New `FindingCode` constants, also added to the sorted `AllFindingCodes`: `pr-open`, `pr-closed-unmerged`, `pr-merged-elsewhere`, `pr-merged-other-repo`, `pr-merged-repo-unknown`, `pr-unverified`, `no-pr`, `branch-recorded`, `invalid-pr_url`, `invalid-note`.

- [ ] **Step 1: Write the failing domain tests.**
  - `TestCloseExternalMatrix`: `proposed` succeeds and changes exactly `status` to `done` and `deliverable` to `external`, from each starting deliverable (absent, `pr`, `results-artifact`, unknown), with an unmet dependency, with a spec, and with `hold`. Every other status is refused `illegal-source-status`. A recorded `branch:` gives `branch-recorded`; a recorded `pr:` gives `pr-recorded`. A malformed value in either field counts as recorded.
  - `TestDirectlyWaitingOn`: includes `depends_on` and `stacked_on` dependents once each (one change naming both appears once); excludes `done` and `killed` changes, changes further down the chain, and the change itself; returns ids ascending.
- [ ] **Step 2: Write the failing read tests** in `external_close_check_test.go`, with a fake `ExternalPRReader` that counts calls.
  - No URL: `Given` false, opener never called.
  - The three link shapes in Review Focus 1 call `ViewPullRequest` with `{github.com, acme, api}` and `88`.
  - `https://gitlab.com/a/b/-/merge_requests/5`, `https://example.com/x/y#12`, and `https://github.com/acme/api/issues/88` give `Read` false with the reason `it is not a GitHub pull request link`; opener never called.
  - An opener error and a `ViewPullRequest` error each give `Read` false with a one-line reason and an empty `State`.
  - Open and closed PRs never call `DiscoverRepository`.
  - Merged: identities equal ignoring case give `externalPRHere`; a different repository gives `externalPRElsewhere`; a `DiscoverRepository` error, or a returned URL that does not parse, gives `externalPRPlaceUnknown`. A typed old name whose returned URL carries the current name is `externalPRHere`.
- [ ] **Step 3: Write the failing decision tests**, one per row, change id 650, integration `main`:

| Facts | Waiting | `Code` | Message (exact) |
|---|---|---|---|
| merged here into `main` | any | `""` | `""` |
| merged elsewhere into `main` | none | `""` | `""` |
| open, approved | 700, 712 | `pr-open` | `PR acme/api#88 is open, not merged. It is approved.` |
| closed | none | `pr-closed-unmerged` | `PR acme/api#88 was closed without merging.` |
| merged here into `release-1` | 700 | `pr-merged-elsewhere` | `PR acme/api#88 is merged into release-1, not into main.` |
| merged elsewhere into `main` | 700, 712 | `pr-merged-other-repo` | the spec's three-line message, verbatim |
| merged into `main`, place unknown | none | `pr-merged-repo-unknown` | `PR acme/api#88 is merged into main, but docket could not tell which repository it is in.` |
| given, not read | none | `pr-unverified` | `Docket could not read PR <url>: <reason>.` |
| none given | none | `no-pr` | `No PR was given for this work.` |

  Every message except `pr-merged-other-repo` continues with two more lines: `Closing #650 unblocks #700 and #712.` (or `No other change is waiting on #650.`), then `Close #650 as done anyway?`. An open draft adds ` It is a draft.` after any approval sentence. `pr-merged-other-repo` with one waiting change ends `Is that work ready for it to use?`.

  `Checklist` is set only for `pr-unverified` and `no-pr`, from one package variable holding the spec's three items verbatim.

  Token tests: the same inputs give the same token; the token differs when any one of code, revision, URL, merged-into branch, or waiting ids changes; it is empty for a verified outcome; it never equals the bare code. The failure reason does not affect it.
- [ ] **Step 4: Write the failing section tests**, exact bodies. The `- PR:` and `- Note:` lines are omitted when empty.

| Outcome | `- Merge:` line | `- Confirmed by a person:` line |
|---|---|---|
| verified here | `verified by docket, merged into main` | none |
| verified elsewhere, nothing waiting | `verified by docket, merged into main in acme/api` | none |
| `pr-merged-other-repo` | `verified by docket, merged into main in acme/api` | `the work is ready for #700 and #712 to use` |
| `pr-merged-elsewhere` | `merged into release-1 in this repository, not into main` | `close anyway` |
| `pr-merged-repo-unknown` | `merged into main. Docket could not tell whether that was this repository.` | `close anyway` |
| `pr-open` | `not verified. The PR was open when this was closed.` | `close anyway` |
| `pr-closed-unmerged` | `not verified. The PR had been closed without merging.` | `close anyway` |
| `pr-unverified` | `not verified. Docket could not read the PR.` | `every item on the checklist` |
| `no-pr` | `not verified. No PR was given.` | `every item on the checklist` |

  Assert that the `pr-merged-repo-unknown` body never contains `verified by docket`, and that a failure reason never reaches the record.
- [ ] **Step 5: Run; expect failures.** `go test ./internal/domain -run 'CloseExternal|DirectlyWaitingOn'; go test ./internal/app -run 'External|FindingCode'`
- [ ] **Step 6: Implement.**
  - Accept a link for reading only when its URL path starts `/<owner>/<name>/pull/` and `parsePRRef` returns a number. The path check keeps `parsePRRef`'s `#N` form from matching a foreign link.
  - Take owner, name, and host for the comparison from the URL `ViewPullRequest` returns, never from the typed one.
  - Reason text: the `githubcli.Failure` detail when there is one, otherwise the error text, with whitespace runs collapsed to one space and a trailing period trimmed.
  - Token: lowercase hex SHA-256 over the JSON encoding of a struct holding exactly the five spec inputs.
  - `CloseExternal` uses `requireStatus(c, "close-external", StatusProposed)`; `illegalSourceVerb` returns `closed as done outside docket` for it. Add `setDeliverable` to `changeBuilder`.
- [ ] **Step 7: Run the Step 5 command plus `go test ./internal/app -run Catalog`; expect PASS.** If the finding catalog golden changed, regenerate it with its `-update` flag and read the diff. Mutation check: make a failed `ViewPullRequest` return `State: open`, and make a failed discovery return `externalPRElsewhere`; both must fail tests.
- [ ] **Step 8: Commit** `feat(change): decide how an outside PR closes a change (change 0606)`

---

### Task 3: The `change.close-external` operation and command

**Files:**
- Create: `internal/app/change_close_external.go`, `internal/app/change_close_external_test.go`, `internal/app/change_close_external_integration_test.go` (`//go:build integration`)
- Modify: `internal/app/change_complete.go` (shared archive move), `internal/app/change_kill.go` (receipt encoder), `internal/app/schema_registry.go`, `internal/app/schema_vocab.go`, `internal/cli/change.go`, `internal/cli/install.go`
- Test: also `internal/app/schema_vocab_test.go`, `schema_tags_test.go`, `schema_revision_test.go`, `shadow_test.go`, `internal/cli/change_test.go`, `internal/cli/capability_production_test.go`

**Interfaces:**
- Consumes: everything Task 2 produces; `closeoutIntegrationBranch(pin)`; `changeScope`.
- Produces:

```go
const OperationChangeCloseExternal = "change.close-external"

// vocabulary close_external_dispositions
CloseExternalDispClosed               = "closed"
CloseExternalDispAlreadyClosed        = "already-closed"
CloseExternalDispConfirmationRequired = "confirmation-required"
CloseExternalDispContended            = "contended"
CloseExternalDispFailed               = "failed"

type ChangeCloseExternalRequest struct {
	ChangeID  int    `json:"change_id" docket:"required"`
	Path      string `json:"path" docket:"required"`
	Revision  string `json:"revision" docket:"required"`
	PRURL     string `json:"pr_url,omitempty"`
	Note      string `json:"note,omitempty"`
	Confirmed string `json:"confirmed,omitempty"`
}

type ChangeCloseExternalConfirmation struct {
	Code      string   `json:"code" docket:"enum=finding_codes"`
	Message   string   `json:"message"`
	Waiting   []int    `json:"waiting"`             // [] never null
	Token     string   `json:"token"`
	Checklist []string `json:"checklist,omitempty"`
}

type ChangeCloseExternalResult struct {
	Envelope
	ID                 int    `json:"id,omitempty"`
	Disposition        string `json:"disposition,omitempty" docket:"enum=close_external_dispositions"`
	ArchivePath        string `json:"archive_path,omitempty"`
	Revision           string `json:"committed_revision,omitempty"`
	Verified           bool   `json:"verified"`              // closed on a merge docket verified, with no confirmation needed
	PRInThisRepository bool   `json:"pr_in_this_repository"`
	PRURL              string `json:"pr_url,omitempty"`        // set when docket read the PR
	PRRepository       string `json:"pr_repository,omitempty"`
	MergedInto         string `json:"merged_into,omitempty"`   // set when the PR is merged
	Confirmation       *ChangeCloseExternalConfirmation `json:"confirmation,omitempty"`
	Findings           []StatusFinding `json:"findings"`
}

func ChangeCloseExternal(ctx context.Context, deps PlanningDeps, open OpenExternalPRReader, repoDir string, req ChangeCloseExternalRequest) ChangeCloseExternalResult
```

- [ ] **Step 1: Write the failing unit tests**, modelled on `change_complete_test.go` (fake tree, `recordingEngine`, fake PR reader).
  - Shape, each `invalid-input` with no engine call and no opener call: the three pin fields; `pr_url` as `ftp://…`, relative, without a host, with user info (`https://tok@github.com/…`), with whitespace, a control character, `<` or `>`, or over 2048 bytes (`invalid-pr_url`); `note` with a line break or `<!--` (`invalid-note`), or over the authored bound (`authored-input-too-large`).
  - Refusals from the pinned corpus: each non-`proposed` status, recorded `branch:`, recorded `pr:`, and an absent id. Each is `invalid-state`, with zero opener calls and zero engine calls.
  - Replay: an archived `done` + `external` record returns `no-op` / `already-closed` with its archive path, `verified` false, no opener call, no engine call. A `done` record with another deliverable is refused, not replayed.
  - `Plan` repeats the refusals: build the op by hand and run `Plan` on a tree whose record is now `in-progress`.
  - Plan closure for a verified close: files are the archive create, the active delete, the linked spec's backlink replace, and `BOARD.md`. The record has `status: 'done'`, `deliverable: 'external'`, today's `updated`, an empty `pr:`, and `## Closed outside docket` with the exact Task 2 body.
  - Older records: one with no `deliverable:` key, and one with `hold: true`, both close.
  - Confirmation: for each of the seven codes, `Plan` refuses with no files, and the folded result is `invalid-state` / `confirmation-required` carrying code, message, waiting ids, token, and (two codes) the checklist. The same request with that token closes.
  - These never close: a missing token; the bare code as the token; the token after a dependent was added or removed; after a different PR was named; after the PR went from open to closed. Each returns the current warning with a new token.
  - A dependent added after the PR read: facts say merged elsewhere, the tree now has a `depends_on` dependent, and `Plan` asks.
  - A fresh verified outcome closes although `confirmed` holds an old token.
  - `verified` / `pr_in_this_repository` are `true/true` for merged here into `main`, `true/false` for elsewhere with nothing waiting, `false/true` for `pr-merged-elsewhere` confirmed, and `false/false` for every other confirmed close.
  - Outcome mapping: contended, failed with `Failure` set, and a receipt round trip whose branch name contains `&`.
- [ ] **Step 2: Write the failing integration tests.** Follow `TestIntegrationRecordOpsChangeKillRefusesBuiltStackedChild` for the real engine and `completeEngineDeps` for the scripted one.
  - `TestIntegrationChangeRuntimeCloseExternalUnblocksDependent`: #3 is a stub with no spec; #5 has a spec and `depends_on: [3]`. The first call (no PR) returns `confirmation-required` naming 5, and the metadata tip does not move. The call with the token closes. #5 then reads `build-ready` through `Status`. A repeat of the call returns `already-closed` and the tip does not move.
  - `TestIntegrationChangeRuntimeCloseExternalContends`: a stale revision gives `contended`.
- [ ] **Step 3: Extend the registration tests**: rows in `schema_vocab_test.go` (`byPrefix: "CloseExternalDisp"`), `schema_tags_test.go`, `schema_revision_test.go`, `shadow_test.go`, and in `change_test.go` for the reach-operation and asset-independent lists. Add a CLI test that sends `{}` with a `PATH` that has git but no `gh` and gets the operation's own `invalid-input` document, not an argument error. The opener-error unit test in Task 2 covers the `pr-unverified` outcome itself.
- [ ] **Step 4: Run; expect failures.** `go test ./internal/app -run 'CloseExternal|Schema|Vocabular|Shadow'; go test ./internal/cli -run 'TestChange|Capabilit'`
- [ ] **Step 5: Implement the operation**, in this order: shape checks; `PinContext`; `resolveBoardSurface`; one corpus read that decides replay, then `not-found` or `domain.CloseExternal` refusals; `readExternalPR`; `Discover`; one transaction pinned on `path` + `revision` with `changeScope(id, path, false)`.
  - The op holds the facts and re-derives everything else in `Plan` from `st.State.Snapshot`: `CloseExternal`, `DirectlyWaitingOn`, `decideExternalClose`, then `req.Confirmed == out.Token`.
  - A confirmation refusal is one finding whose `Code` is the outcome code and whose `Detail` holds `message`, `token`, `waiting` (comma-separated ids), `pr_url`, `pr_repository`, and `merged_into`. The folding function rebuilds `Confirmation` from it and takes the checklist from the Task 2 variable. Every refusal's finding shows its `Detail["message"]`, as `changeKillResultFromOutcome` does. Give the two recorded-field refusals a sentence each: `change 0003 records branch <branch>, so it was built through docket and cannot be closed as done outside docket.`, and the same with `pull request <pr>`.
  - Write `deliverable` and `updated` with `upsertField`. Splice the section with `render.ApplySectionEdits`, with `## Closed outside docket` added to a local copy of the owned headings; do not add it to `render.ChangeOwnedHeadings`, so grooming cannot edit it.
  - Archive move: extract the part of `changeCompleteOp.Plan` from the archive path through the board into one helper in `change_complete.go`, taking the operation's name for its error prefixes, and use it from both operations. Leave kill's copy alone.
  - Receipt: an alphabetical-key struct with `archive_path`, `id`, `merged_into`, `op`, `pr_in_this_repository`, `pr_repository`, `pr_url`, `verified`. Generalize `marshalKillReceipt` to take any receipt, because a branch name may hold `&`.
  - Commit subject: `change %04d closed as done outside docket (archived)`.
  - `HumanText`: closed, already-closed, and other results follow `ChangeCompleteResult`. For `confirmation-required`, print the message, then the checklist as `- ` lines. Never print the token there.
- [ ] **Step 6: Wire the CLI.** Add the `close-external` subcommand through `changeSubcommand`, with the short text `Close a proposed change as done when its work was done outside docket, from a JSON request` and `EffectMetadataWrite`. Pass an opener that calls `githubcli.NewClient()` when invoked: `NewClient` fails when `gh` is missing, so building it up front would turn that case into an argument error. Add `change close-external` to `assetIndependent`.
- [ ] **Step 7: Run and expect PASS:** the Step 4 command, `go test ./internal/app -run ChangeComplete`, and `go test -tags integration ./internal/app -run 'TestIntegrationChangeRuntime(CloseExternal|Complete)'`.
- [ ] **Step 8: Measure the catalog.** `go test ./internal/cli -run TestCapabilitiesPayloadWithinByteBudget -v` logged 16518 of 17408 bytes before this task. Put the new number in the commit body. Do not raise the ceiling.
- [ ] **Step 9: Commit** `feat(change): close a change whose work was done outside docket (change 0606)`

---

### Task 4: Finalize's pointer, the skills, and the memory step

**Files:**
- Modify: `internal/app/finalize_context.go` (`finalizeExplicitGuard`), `skills/docket-new-change/SKILL.md`, `skills/docket-groom-next/SKILL.md`, `skills/docket-finalize-change/SKILL.md`, `skills/docket-convention/SKILL.md`, `skills/docket-convention/references/close-out.md`, `skills/docket-convention/references/memory.md`, `agents/docket-memory-writer.md`
- Regenerate: `internal/assets/embedded/**`; the memory-writer goldens under `internal/harness/{claude,codex,cursor,opencode}/testdata/golden/`
- Test: `internal/app/finalize_context_test.go`, `internal/repoguard/prose_contracts_test.go`, `internal/repoguard/memory_agents_contracts_test.go`, `internal/repoguard/budgets_test.go`

**Interfaces — Consumes:** the operation id, request fields, dispositions, and result fields from Task 3.

- [ ] **Step 1: Write the failing finalize test.** `--id` on a `proposed` change with no PR keeps `invalid-state` / `not-finalizable`, with this message:
  `change 0650 is proposed and has no recorded pull request, so there is nothing to finalize. If its work was done outside docket, ask for it to be closed as done outside docket; docket-new-change handles that.`
  Assert it contains neither `close-external` nor `confirmed`. Final changes and other changes without a PR keep today's message.
- [ ] **Step 2: Write the failing prose contracts.** Add `alignmentContracts` rows (sentinel `external_close`). Each present phrase binds the rule to its subject. Phrases here omit the backticks around names; pin the text exactly as the skill spells it:
  - `docket-new-change`: `send the warning's token only after the person answers that warning in this conversation`; `The request to close is not an answer to a warning you have not shown yet`; `With no person in the conversation, stop and report the warning`; `Never show the person the token or ask them to type it`.
  - `docket-finalize-change`: `they can ask for it to be closed as done outside docket, which docket-new-change handles`; `Never propose switching the deliverable and writing a results file to get it closed`; absent: `change.close-external`.
  - `docket-groom-next`: `follow the outside-close sub-path in docket-new-change`.
  - `close-out.md`: `No autonomous workflow calls it`; `No automatic ticket update runs`.
  - A test that scans `skills/` and `agents/` and allows the text `change.close-external` only in `docket-new-change/SKILL.md`, `docket-convention/SKILL.md`, `close-out.md`, and `memory.md`, and requires it in `docket-new-change/SKILL.md`.
  - In `memory_agents_contracts_test.go`: `docket-new-change` present `dispatch docket-memory-writer with outcome merged` (with the skill's backticks) and `only when the disposition is closed and both verified and pr_in_this_repository are true`; the convention present `Nothing else is harvested: any other outside close`; `memory.md` present `the PR is the result's pr_url, never pr:`. Keep every existing pin.
- [ ] **Step 3: Run; expect failures.** `go test ./internal/app -run FinalizeContext; go test ./internal/repoguard -run 'Alignment|Prose|Memory|External|Budget|Capability|Ticket'`
- [ ] **Step 4: Implement the finalize message.**
- [ ] **Step 5: Edit `docket-new-change`.** Description: add `or closing a proposed change as done because its work was finished outside docket`. Add a *When to use* bullet for it. After the *Proposed-kill sub-path* add:

```markdown
## Outside-close sub-path

When a person says the work of a `proposed` change was finished outside docket (a PR docket did not open, work in another repository, or no PR at all), close it as `done` with the `change.close-external` operation. Read `../docket-convention/references/close-out.md`'s **external path** now (blocking): it owns the request and the outcomes. Never switch the deliverable or write a results file to get a change closed.

1. **Send it.** Pin the change's `path` and `revision` from the `status` operation (with `--json`). Add `pr_url` and `note` when the person gave them; do not ask for either.
2. **`closed` or `already-closed`:** report it and ask nothing. Surface any refusal; it wrote nothing.
3. **`confirmation-required`:** show the person `confirmation.message`, the `confirmation.waiting` changes by number and title, and `confirmation.checklist` when there is one. Then wait: send the warning's token only after the person answers that warning in this conversation, as `confirmed` in the same request. The request to close is not an answer to a warning you have not shown yet, and you never answer for the person. Another `confirmation-required` is a new warning and needs a new answer. If the person says no, stop; if they give another link, start again at 1. With no person in the conversation, stop and report the warning. Never show the person the token or ask them to type it.
4. **Memory.** After the close, only when the disposition is `closed` and both `verified` and `pr_in_this_repository` are true, dispatch `docket-memory-writer` with outcome `merged` under the convention's *Docket memory* best-effort rule; read `../docket-convention/references/memory.md` *Harvest* now (blocking). Every other close harvests nothing, and you say nothing about it.
```

- [ ] **Step 6: Edit the other skills.**
  - `docket-groom-next`: Step 4 becomes "one of six"; add exit 6, **Close as done outside docket**: the work was already finished elsewhere, so follow the outside-close sub-path in `docket-new-change`; it posts no ticket update. Exits 1–5 keep their numbers. Name the exit in the description.
  - `docket-finalize-change`: append to the *Explicit id* bullet that a named change still `proposed` with no PR is refused `not-finalizable` and the run is `halted`; the report tells the person that if its work was done outside docket, they can ask for it to be closed as done outside docket, which `docket-new-change` handles. Never propose switching the deliverable and writing a results file to get it closed.
  - `close-out.md`: `change.close-external` becomes the fourth `done` driver. In step 1 add an **External driver** paragraph: only `docket-new-change` calls it, with a person in the conversation; No autonomous workflow calls it; the request file (`change_id`, `path`, `revision`, optional `pr_url`, `note`, `confirmed`); what it refuses (not `proposed`, or a recorded `branch:` or `pr:`); each disposition and what the caller does next, with `contended` meaning re-sync, re-read, and send again without the old token; what the one commit owns; No automatic ticket update runs. Steps 2 and 4 list it with the other transactions. Step 3: it has no branch, so cleanup finds nothing and never looks up the outside PR. Add its row to the posture table (surface and stop).
  - Convention: the manifest's `deliverable:` comment gains `external (set only by change.close-external; never requested)`; the archive-date sentence covers it; the lifecycle diagram and the `done` row name the ending; *Change body sections* gains `## Closed outside docket`, written only by that operation; *Docket memory* → **Writers** adds the verified outside close in this repository, and the closing sentence becomes `Nothing else is harvested: any other outside close, a hand-merged PR the sweep closes, a kill typed at the shell, or a results-artifact change completed through change.complete adds no memory` (keep the backticks).
  - `memory.md` *Harvest*: step 1 sends `spec:` and `results:` only when the record has them; step 2 says that for an outside close the PR is the result's `pr_url`, never `pr:`, which is empty.
  - `docket-memory-writer.md`: the description and the opening sentence cover a verified outside close. The `merged` payload names the results file and the spec "when the payload names them", and adds `## Closed outside docket` to the change file's sections. A file the payload does not name is not a failure.
- [ ] **Step 7: Regenerate.** `go generate ./internal/assets/`, then `go test ./internal/harness/claude ./internal/harness/codex ./internal/harness/cursor ./internal/harness/opencode -update`. Check that only the memory-writer goldens changed.
- [ ] **Step 8: Set the size budgets** for the changed skill files to their exact new counts, each with a short reason in the row's existing note style. Trim the prose before raising a number.
- [ ] **Step 9: Run and expect PASS:** the Step 3 command plus `go test ./internal/assets ./internal/harness/...`. Mutation check: delete the wait-for-a-person sentence, the no-person sentence, and finalize's pointer in turn, and see each guard fail.
- [ ] **Step 10: Commit** `feat(skills): route outside work through docket-new-change (change 0606)`

---

### Task 5: Docs

**Files:**
- Modify: `docs/concepts/change-lifecycle.md`, `docs/concepts/memory.md`, `docs/concepts/tickets.md`, `docs/guide/capturing-work.md`, `docs/guide/remembering-why.md`, `docs/reference/cli.md`, `docs/reference/glossary.md`, `docs/reference/outcomes.md`, `docs/reference/fields.md`, `docs/reference/skills-and-agents.md`
- Test: `internal/repoguard/memory_agents_contracts_test.go`

- [ ] **Step 1: Update the pinned doc sentences first**, in the rows for `docs/concepts/memory.md` and `docs/guide/remembering-why.md`:
  - `a small writer agent, docket-memory-writer, proposes memories when a change merges through finalize, is killed by a docket workflow, or is closed as done outside docket on a merge docket verified in this repository, and docket records them` (backticks as today);
  - `any other outside close, a hand-merged PR, a kill typed at the shell, or a results-artifact change completed with docket change complete` (backticks as today).
  Add an `external_close` row to `alignmentContracts` for `docs/concepts/change-lifecycle.md`: present ``An `external` change becomes done only through `docket change close-external` ``.
- [ ] **Step 2: Run; expect failures.** `go test ./internal/repoguard -run 'Memory|Alignment|Docs'`
- [ ] **Step 3: Edit the docs.**
  - `change-lifecycle.md`: add the third ending to the diagram (from `proposed` to `done`) and to the deliverable bullet. Keep the invariant that a `pr` change is never done on a person's say-so, and add beside it: ``An `external` change becomes done only through `docket change close-external`: docket verifies the merge, or a person confirms a warning, and the record says which.``
  - `capturing-work.md`: the `deliverable` bullet, the lifecycle section, and both sentences on when a dependency clears. Add a short passage for the reader: ask in plain words for the change to be closed as done outside docket; docket checks the PR link if you give one, and asks you when it cannot verify the merge or, for a PR in another repository, when other changes are waiting.
  - `memory.md` (both places) and `remembering-why.md`: the two sentences from Step 1.
  - `tickets.md`: where the endings are listed, say that closing a change as done outside docket posts no automatic update, and that you can ask for one.
  - `cli.md`: the `docket change` line names closing a change whose work was done outside docket.
  - `glossary.md`: the deliverable entry (three values, `external` never requested); a **Close as done outside docket (`change close-external`)** entry after *Complete*, with its index line, covering the request keys, the warnings, the token as the caller's business, and what the record says; the `done` row; the `## Closed outside docket` section; the memory entry; the vocabulary table rows `close_external_dispositions`, `deliverables` (add `external`; reported by `status`), and `requestable_deliverables` (accepted by `change create` and `change groom`).
  - `outcomes.md`: under *Dispositions*, `confirmation-required` as the one that asks a person a question, and what the caller must not do. `fields.md`: name the `deliverable` and `## Closed outside docket` pointers in the two existing convention bullets, without copying their rules.
  - `skills-and-agents.md`: the `docket-new-change` and `docket-memory-writer` lines.
- [ ] **Step 4: Sweep for stale claims.** `git grep -nE 'results-artifact|merges through finalize|killed by a docket workflow|two endings|both endings' -- docs/concepts docs/guide docs/reference docs/comparison skills agents internal/repository internal/domain`, and fix each hit that now omits the third ending. Leave ADRs, results, specs, and release records alone.
- [ ] **Step 5: Run and expect PASS:** `go generate ./internal/assets/ && git status --short internal/assets` (no change unless Step 4 touched a skill or agent), then `go test ./internal/repoguard ./internal/assets`.
- [ ] **Step 6: Commit** `docs: describe closing a change whose work was done outside docket (change 0606)`
