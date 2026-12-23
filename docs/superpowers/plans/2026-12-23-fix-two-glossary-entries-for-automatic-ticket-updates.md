<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0593 — Fix two glossary entries for automatic ticket updates](../../changes/archive/2026-12-23-0593-fix-two-glossary-entries-for-automatic-ticket-updates.md)**
<!-- docket:backlink:end -->

# Fix two glossary entries for automatic ticket updates Implementation Plan

> **For agentic workers:** executed by `docket-build`, task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Correct the *Ticket context* and *Interactive vs autonomous skills* glossary entries and one clause in `docs/install/models-and-effort.md` so they cover automatic ticket updates, and move the prose-contract pins to the new wording.

**Architecture:** Docs plus test contract only. The old *Interactive vs autonomous skills* sentence is pinned by an exact-match row in `proseContracts` (`internal/repoguard/prose_contracts_test.go`). That pin is removed. The new wording, and bans on the old wording, go into the whitespace-collapsed `autoTicketContracts` table (`internal/repoguard/ticket_auto_updates_contracts_test.go`). Tests and docs land in one commit.

**Tech Stack:** Markdown, Go tests (`go test`), the repo suite runner.

**Spec:** `docs/superpowers/specs/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-design.md` (on the `docket` metadata branch)

## Global Constraints

- The words are settled by the spec. Only line wrapping is the builder's choice. Copy each replacement verbatim from Task 1 Step 3.
- Change only the three spots named. The *docket-update-ticket* glossary entry, the `sh` example under *Ticket context*, and every other glossary entry stay as they are.
- Do not change automatic ticket-update behavior, the `tickets.auto.*` switches, or `context.ticket`.
- Tests and wording go in the same commit.
- Full suite: `go run ./cmd/docket development test`, run from the feature worktree root.

## Review Focus

- **Re-wrapped phrases.** The builder may wrap lines anywhere. `autoTicketContracts` collapses whitespace, so all new pins go there and none go into the exact-match `proseContracts` table. Step 2's red run, and the probes in Step 5 after re-wrapping, show this works.
- **Skill name separated from its claim.** Each present phrase holds the skill name and its claim in one whole sentence. If the sentences were pinned in pieces, `docket-update-ticket` could end up back in the "stay inline … session's own tools" sentence and the tests would still pass. The Step 5 probe that restores the old sentence catches that.
- **Old wording kept alongside new.** A builder could add the new sentence and leave the old one in place. The absent phrases catch this. Step 5 proves each one goes red.
- **Other pins on the removed prose.** A whole-repo grep found only one test pin on the old wording: the `change_0585_update_ticket_skill` glossary row. No test pins the old *Ticket context* opening or "which posts through it too". Re-run the Step 1 grep before committing anyway.
- **A nearby sentence left alone.** `docs/install/models-and-effort.md` also says "`docket-update-ticket` runs inline as well, for the same reason." in its opening section. The spec does not name it, so leave it unchanged.

---

### Task 1: Reword the two glossary entries and the install clause, and move the pins

**Files:**
- Modify: `docs/reference/glossary.md` (*Ticket context* first paragraph; *Interactive vs autonomous skills*, its last sentence)
- Modify: `docs/install/models-and-effort.md` (the fork-exclusion sentence ending "nor `docket-update-ticket`, which posts through it too.")
- Test: `internal/repoguard/prose_contracts_test.go` (the `change_0585_update_ticket_skill` row for `docs/reference/glossary.md`)
- Test: `internal/repoguard/ticket_auto_updates_contracts_test.go` (`autoTicketContracts`, `TestAutoTicketUpdateContracts` floor)

**Interfaces:**
- Consumes: `autoTicketContract{file, present, absent}` and the `const floor` in `TestAutoTicketUpdateContracts`, both existing.
- Produces: nothing other tasks use.

- [ ] **Step 1: Confirm the only test pin on the removed prose**

Run, from the worktree root:
`grep -rn -E "posts through it too|also stay inline|reads before posting" --include='*.go' --include='*.sh' .`
Expected: the only test hit is `internal/repoguard/prose_contracts_test.go` (the `change_0585_update_ticket_skill` glossary row). If another test hits, update that pin in this same task and say so in the commit body.

- [ ] **Step 2: Change the tests first and watch them go red**

In `prose_contracts_test.go`, in the `change_0585_update_ticket_skill` row whose `file` is `docs/reference/glossary.md`, delete only this present entry:
`` "`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline, because they\npost with your session's own tools.", ``
Leave its other four present phrases and its `absent` as they are.

In `ticket_auto_updates_contracts_test.go`, add these to the existing `docs/reference/glossary.md` row of `autoTicketContracts`:

```go
// present
"After an event, `docket-groom-next`, `docket-auto-groom`, `docket-implement-next`, and `docket-finalize-change` read it first, to see whether that event's switch is on and the change has a ticket.",
"`docket-export` and `docket-link-ticket` also stay inline, because they post with your session's own tools.",
"`docket-update-ticket` runs inline in whichever session or workflow agent invokes it, and posts with that agent's tools.",
// absent
"The read-only bundle `docket-update-ticket` reads before posting",
"`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline",
```

Add a new row (put it after the glossary row; any order of phrases is fine):

```go
{file: "docs/install/models-and-effort.md",
	present: []string{
		"nor `docket-update-ticket`, which runs in whichever session or workflow agent invokes it and posts with that agent's tools",
	},
	absent: []string{
		"which posts through it too",
	}},
```

Raise `const floor = 108` to `const floor = 115` (7 phrases added).

Run: `go test -count=1 ./internal/repoguard -run 'TestAutoTicketUpdateContracts|TestProseContracts'`
Expected: FAIL. `TestAutoTicketUpdateContracts` reports 4 missing phrases (the three new glossary sentences and the install clause) and 3 forbidden ones (the two glossary absents and "which posts through it too"). `TestProseContracts` passes.

- [ ] **Step 3: Rewrite the docs**

`docs/reference/glossary.md`, *Ticket context*. Replace the first paragraph (it starts "The read-only bundle `docket-update-ticket` reads before posting:") with the text below, wrapped near 100 columns like the surrounding text. Keep the `sh` example that follows.

> The read-only bundle behind a ticket update: the change's ticket link, the repository's visibility, whether the event has happened, the facts behind it, and spec and results links pinned to the metadata commit the read took. `docket-update-ticket` reads it before posting. After an event, `docket-groom-next`, `docket-auto-groom`, `docket-implement-next`, and `docket-finalize-change` read it first, to see whether that event's switch is on and the change has a ticket.

`docs/reference/glossary.md`, *Interactive vs autonomous skills*. Replace the sentence "`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline, because they post with your session's own tools." with:

> `docket-export` and `docket-link-ticket` also stay inline, because they post with your session's own tools. `docket-update-ticket` runs inline in whichever session or workflow agent invokes it, and posts with that agent's tools.

`docs/install/models-and-effort.md`. In the sentence that lists the skills without the fork frontmatter, replace "nor `docket-update-ticket`, which posts through it too" with:

> nor `docket-update-ticket`, which runs in whichever session or workflow agent invokes it and posts with that agent's tools

Keep the period that ends the sentence.

- [ ] **Step 4: Run the tests and watch them go green**

Run: `go test -count=1 ./internal/repoguard -run 'TestAutoTicketUpdateContracts|TestProseContracts'`
Expected: PASS.

- [ ] **Step 5: Mutation-test each new check**

Run each probe on its own. Before the first probe, back up both docs: `cp docs/reference/glossary.md "$B/glossary.md"` and `cp docs/install/models-and-effort.md "$B/models.md"`, with `B=$(mktemp -d "${TMPDIR:-/tmp}/docket-probe.XXXXXX")`. For each probe:

1. Make the edit.
2. Confirm it landed with `grep -c` on the probed text: 1 or more for a restored old phrase, 0 for a deleted new phrase. If the phrase wraps across lines, grep a fragment that sits on one line.
3. Run `go test -count=1 ./internal/repoguard -run TestAutoTicketUpdateContracts` and see it FAIL, naming the probed phrase.
4. Restore the file with `cp -f "$B/<file>" <path>`. Never use `git checkout --`.

The probes:

- (a) Glossary: put back "The read-only bundle `docket-update-ticket` reads before posting" as the opening of *Ticket context*. Expect a forbidden-phrase failure.
- (b) Glossary: put back the old sentence "`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline, because they post with your session's own tools." in place of the two new sentences. Expect a forbidden-phrase failure plus two missing-phrase failures.
- (c) Install page: put back "which posts through it too". Expect a forbidden-phrase failure.
- (d)–(g) Delete each new present phrase, one at a time: the four-workflows sentence, the `docket-export`/`docket-link-ticket` sentence, the `docket-update-ticket` sentence, and the install clause. Expect a missing-phrase failure each time.

After the last probe, check with `git diff --stat` that both docs match the Step 3 result. Then run Step 4's command again and expect PASS.

- [ ] **Step 6: Run the full suite**

Run: `go run ./cmd/docket development test`
Expected: green. Read the budget report even on a green run.

- [ ] **Step 7: Commit**

```bash
git add docs/reference/glossary.md docs/install/models-and-effort.md internal/repoguard/prose_contracts_test.go internal/repoguard/ticket_auto_updates_contracts_test.go
git commit -m "docs: cover automatic ticket updates in two glossary entries" -m "Ticket context names the four workflows that read the bundle. The inline-skills entry and the install page say docket-update-ticket posts with the tools of whichever session or workflow agent invokes it. The old sentence's exact pin moves to whitespace-collapsed present and absent checks."
```
