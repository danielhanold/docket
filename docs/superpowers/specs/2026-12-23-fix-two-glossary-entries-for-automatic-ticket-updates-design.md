<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0593 — Fix two glossary entries for automatic ticket updates](../../changes/archive/2026-12-23-0593-fix-two-glossary-entries-for-automatic-ticket-updates.md)**
<!-- docket:backlink:end -->

# Fix two glossary entries for automatic ticket updates — design

## Intent

Docket workflows can post a ticket update by themselves after an event whose `tickets.auto.*` switch is on. Two glossary entries, and one clause in the install docs, still describe only the update a person asks for. A reader could conclude that every update comes from their own session. This change corrects the wording and the test that pins the old sentence.

## Goals

- *Ticket context* names every reader of the bundle.
- *Interactive vs autonomous skills* and `docs/install/models-and-effort.md` say whose tools `docket-update-ticket` posts with.
- The old wording cannot come back unnoticed.

## Not goals

- Any change to how automatic updates behave, to the switches, or to `context.ticket`.
- Running or waiting for the live ticket checks, or saying whether a dispatched agent can reach a connector.
- Other glossary entries. The *docket-update-ticket* entry is already right.

## Approaches

1. **Neutral wording now (chosen).** Say whose tools are used, not whether those tools include a connector. This is true whatever the live check shows, and it matches the *docket-update-ticket* glossary entry and *The connector* on `docs/concepts/tickets.md`.
2. **Wait for the live check.** The entry could then say more about connector reach. Rejected: no record shows the check was run, the glossary would stay wrong until it is, and the answer depends on the harness and its version, which no test here can check.

## Wording

Line wrapping is the builder's choice. The words are settled.

### `docs/reference/glossary.md`, *Ticket context*

> The read-only bundle behind a ticket update: the change's ticket link, the repository's visibility, whether the event has happened, the facts behind it, and spec and results links pinned to the metadata commit the read took. `docket-update-ticket` reads it before posting. After an event, `docket-groom-next`, `docket-auto-groom`, `docket-implement-next`, and `docket-finalize-change` read it first, to see whether that event's switch is on and the change has a ticket.

The command example below it stays. These four workflows hold five sites, because `docket-implement-next` has two; the entry names workflows, not sites.

### `docs/reference/glossary.md`, *Interactive vs autonomous skills*

Replace the sentence "`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline, because they post with your session's own tools." with:

> `docket-export` and `docket-link-ticket` also stay inline, because they post with your session's own tools. `docket-update-ticket` runs inline in whichever session or workflow agent invokes it, and posts with that agent's tools.

### `docs/install/models-and-effort.md`

In the sentence listing the skills that do not carry the fork frontmatter, replace "nor `docket-update-ticket`, which posts through it too" with:

> nor `docket-update-ticket`, which runs in whichever session or workflow agent invokes it and posts with that agent's tools

## Tests

All in `internal/repoguard`, in the same commit as the wording.

- **`prose_contracts_test.go`:** in the `change_0585_update_ticket_skill` row for the glossary, remove the pinned "`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline…" phrase. Keep the row's other phrases.
- **`ticket_auto_updates_contracts_test.go`:** `autoTicketContracts` matches with whitespace collapsed, so re-wrapping does not break it. Extend its glossary row and add a row for `docs/install/models-and-effort.md`:
  - Present, glossary: the sentence naming the four workflows as readers, the `docket-export` and `docket-link-ticket` sentence, and the `docket-update-ticket` sentence, each as a whole phrase so the skill stays tied to its own claim.
  - Absent, glossary: "The read-only bundle `docket-update-ticket` reads before posting" and "`docket-export`, `docket-link-ticket`, and `docket-update-ticket` also stay inline".
  - Present and absent, install page: the new clause and "which posts through it too".
  - Raise the check floor by the number of phrases added.
- **Prove each check:** put each old wording back and delete each new phrase, one at a time. Confirm the edit landed and the test goes red.

Then run the full suite.

## Left to the builder

Line wrapping, and the order of the new test phrases.
