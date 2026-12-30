---
id: 169
slug: 'work-finished-outside-docket-closes-as-done-through-its-own'
title: 'Work finished outside docket closes as done through its own external deliverable, on a verified merge or a person''s confirmation'
status: 'Accepted'
date: '2026-12-30'
supersedes: []
reverses: []
relates_to: [151]
change: 606
---

## Context

Some changes are placeholders for work done entirely outside docket, with no spec, claim, branch, or recorded PR. No ending fit: finalize needs a recorded PR, `change.complete` needs a results file, and killing records shipped work as abandoned. In practice agents proposed switching the deliverable and inventing a results file. `done` satisfies `depends_on`, so a wrong close also makes dependent changes buildable too early.

## Decision

This extends ADR-0151; it does not supersede or reverse it.

- A third deliverable value, `external`, that only `change.close-external` writes; it cannot be requested through `change.create` or `change.groom`. It ends a `proposed` change as `done`. No new final status.
- `done` can now rest on a person's confirmation instead of a merge or a results file, and the record always says which: `## Closed outside docket` names what docket verified, what a person confirmed, and the outside PR. `pr:` stays empty, so cleanup, the sweep, and backlink repair never treat the outside PR as docket's own.
- Docket proves what it can with one PR read. It closes without asking only for a PR merged into this repository's integration branch, or merged in another repository when no unfinished change directly depends on or is stacked on this one. Everything else, a failed read included, is a warning a person must answer. A failed read is never reported as "not merged", and an undiscoverable repository is never read as "another repository". Docket never refuses permanently because of a PR's state.
- A confirmation is bound to the warning it answers by an opaque token derived from the outcome code, the record revision, the PR, the branch it merged into, and the ids of the waiting changes, recomputed inside the transaction. The token does not prove a person answered; that rule lives in the skills, and autonomous workflows never call the operation.
- Memories are harvested only from a close docket verified against a PR in this repository.

## Consequences

Placeholders close honestly without invented paperwork.

`done` no longer implies the code is on the integration branch: a child stacked on an external parent still bases on the integration branch, but readers must check the deliverable and the section.

Every reader of the deliverable must decide whether it means "ended without a docket PR" (includes external) or "has a results file" (does not).

Cost: one more operation and value, and an extra confirmation step when dependents wait.

## Alternatives considered

- Extending `change.complete`: one command with two rule sets, one needing a file and never asking, the other the reverse.
- Keeping `deliverable: pr` and storing the outside PR in `pr:`: cleanup, the sweep, and backlink repair would treat it as docket's own, and docket could edit its description.
- A plain `confirmed: true` flag: it could be sent before any warning was issued, or answer a warning that has since changed.
