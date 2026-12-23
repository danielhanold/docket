<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0593 — Fix two glossary entries for automatic ticket updates](../changes/archive/2026-12-23-0593-fix-two-glossary-entries-for-automatic-ticket-updates.md)**
<!-- docket:backlink:end -->

# Fix two glossary entries for automatic ticket updates — results

**Human action:** None needed. This is a wording change guarded by repository tests, and the full suite passed.

## Outcome

The *Ticket context* glossary entry now names the four workflows that read the bundle before an automatic update (`docket-groom-next`, `docket-auto-groom`, `docket-implement-next`, `docket-finalize-change`), alongside `docket-update-ticket`. The *Interactive vs autonomous skills* entry and both mentions in `docs/install/models-and-effort.md` (the opening paragraph and the fork-frontmatter list) now say that `docket-update-ticket` runs in whichever session or workflow agent invokes it and posts with that agent's tools. The wording follows the spec word for word, except for the install page's opening paragraph: the spec missed that sentence, and it was fixed in a follow-up commit on the same PR at the human's request.

The old pin in `internal/repoguard/prose_contracts_test.go` is removed. `autoTicketContracts` in `internal/repoguard/ticket_auto_updates_contracts_test.go` now requires each new sentence and forbids each old wording on both pages, and its check floor went from 108 to 117.

## Verification performed

- The focused repoguard tests failed before the docs edit (4 missing, 3 forbidden) and passed after it.
- Seven mutation probes each put an old wording back or deleted a new phrase, confirmed the edit landed with `grep -c`, and turned `TestAutoTicketUpdateContracts` red. Each was run with `go test -count=1`.
- Two more probes covered the follow-up sentence: putting the old one back and deleting the new one each turned the test red.
- A search of every maintained page that names `docket-update-ticket` found no other wording that ties it to the person's session.
- A whole-repo grep found no other test pinning the removed wording.
- The full suite (`go run ./cmd/docket development test`) passed through the build gate at 197ce16, and again at the follow-up commit cb0eed898.
- The lean-tier review of 197ce16 returned no findings. The follow-up commit was not reviewed again.
