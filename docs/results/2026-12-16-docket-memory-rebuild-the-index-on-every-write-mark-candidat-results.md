<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0596 — Docket memory: rebuild the index on every write, mark candidates, and show pending promotions](../changes/active/0596-docket-memory-rebuild-the-index-on-every-write-mark-candidat.md)**
<!-- docket:backlink:end -->

# Results: Docket memory index on every write, candidate marking, pending promotions

**Human action:** Assessment pending; the review fix pass is in progress.

## Outcome

The build is green at cd65dbcb7. A deep review returned three findings (two important, one minor), and fixes are being applied in-branch.

## Known issues and follow-ups

- Review findings in progress: (1) user docs, glossary and convention/status skills still say the memory index is hand-maintained; (2) `memory.update` can demote a `promoted` memory; (3) a newline in a hook or topic would break the generated index.
