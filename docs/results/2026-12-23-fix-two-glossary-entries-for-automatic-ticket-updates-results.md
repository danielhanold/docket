<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0593 — Fix two glossary entries for automatic ticket updates](../changes/active/0593-fix-two-glossary-entries-for-automatic-ticket-updates.md)**
<!-- docket:backlink:end -->

# Fix two glossary entries for automatic ticket updates — results

**Human action:** None needed. This is a wording change guarded by repository tests, and the full suite passed.

## Outcome

The *Ticket context* glossary entry now names the four workflows that read the bundle before an automatic update (`docket-groom-next`, `docket-auto-groom`, `docket-implement-next`, `docket-finalize-change`), alongside `docket-update-ticket`. The *Interactive vs autonomous skills* entry and the matching clause in `docs/install/models-and-effort.md` now say that `docket-update-ticket` runs in whichever session or workflow agent invokes it and posts with that agent's tools. The wording follows the spec word for word.

The old pin in `internal/repoguard/prose_contracts_test.go` is removed. `autoTicketContracts` in `internal/repoguard/ticket_auto_updates_contracts_test.go` now requires each new sentence and forbids each old wording on both pages, and its check floor went from 108 to 115.

## Verification performed

- The focused repoguard tests failed before the docs edit (4 missing, 3 forbidden) and passed after it.
- Seven mutation probes each put an old wording back or deleted a new phrase, confirmed the edit landed with `grep -c`, and turned `TestAutoTicketUpdateContracts` red. Each was run with `go test -count=1`.
- A whole-repo grep found no other test pinning the removed wording.
- The full suite (`go run ./cmd/docket development test`) passed at the branch head through the build gate.
- The lean-tier review returned no findings.

## Known issues and follow-ups

- **Install page opening sentence.** Near the top of `docs/install/models-and-effort.md`, "`docket-update-ticket` runs inline as well, for the same reason." still ties the skill to the session's connector. The spec did not name this sentence, so it was left unchanged. Impact: small. A reader of that one paragraph may still think every update comes from their own session, but the corrected clause later on the same page says otherwise. Confirmed. Suggested next action: reword it in a small docs follow-up if a human thinks it matters. It is an in-scope limitation of this edit, so it gets no backlog verdict.
