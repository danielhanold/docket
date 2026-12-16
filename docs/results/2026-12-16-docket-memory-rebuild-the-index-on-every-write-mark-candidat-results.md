<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0596 — Docket memory: rebuild the index on every write, mark candidates, and show pending promotions](../changes/archive/2026-12-16-0596-docket-memory-rebuild-the-index-on-every-write-mark-candidat.md)**
<!-- docket:backlink:end -->

# Results: Docket memory index on every write, candidate marking, pending promotions

**Human action:** None required. One optional walkthrough is listed below.

## Outcome

`memory.record` and `memory.update` now rebuild `docs/changes/memory/README.md` in the same commit as the memory file. The renderer is a pure Go function (`render.MemoryIndex`) whose golden comes from the old Bash renderer. An update rewrites the index only when its bytes change. Both operations accept an optional `promotion_state` of `retained` or `candidate`. Setting `promoted`, or changing the state of an already promoted memory, is refused as a human edit. `repository.prepare`'s context now carries `memory.enabled`. `docket status` shows how many memories await promotion, or says `memory off`. This is visibility only. The standing notice now says only the automatic harvest is deferred. User docs, the glossary, the convention and the status skill now describe the regenerated index.

The first memory write after merge re-renders the whole index. That fixes the two stale rows and replaces the old header.

## Human actions and testing

- **Optional: see the index regenerate.** Prerequisite: the merged binary is installed. Steps: run `docket memory update` on any memory, changing its hook, then look at `docs/changes/memory/README.md` on the `docket` branch. Expected: the new header is present, the row shows the new hook, and the index changed in the same commit as the memory. Cleanup: none needed; this is a real, intended edit.

## Verification performed

- Full suite green at `192cd3074` (`go run ./cmd/docket development test`). There were two budget-watch screening notes and no breaches.
- A new integration test drives record, a war-story-only update and a hook update through the real transaction engine. It proves the index declaration passes verify-delta.
- A deep review returned two important findings and one minor; all three were fixed in-branch (docs and skill prose, demotion refusal, line-break validation). There was no re-review.
- Backlog check: the one follow-up below was matched against the proposed and deferred changes.

## Known issues and follow-ups

- **New finding code `invalid-hook`.** A hook with a line break is now refused with this code; a topic with a line break reuses `invalid-topics`. This is confirmed and intended. Suggested next action: none.
- **Convention prose for #597.** The follow-up agents change (#597) planned to edit convention prose about memory. Part of it ("derived view that no operation refreshes") is already corrected here, and the startup-context `memory.enabled` value still needs listing in the convention. Suggested next action: Fits #597 — revise it through `docket-groom-next 597` so its prose-edit list starts from this branch's wording.
