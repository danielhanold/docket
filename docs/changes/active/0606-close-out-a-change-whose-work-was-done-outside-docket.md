---
id: 606
slug: 'close-out-a-change-whose-work-was-done-outside-docket'
title: 'Close out a change whose work was done outside docket'
status: 'proposed'
priority: 'medium'
type: 'feat'
deliverable: 'pr'
created: '2026-12-29'
updated: '2026-12-29'
depends_on: []
stacked_on:
related: [559, 583, 587]
discovered_from: []
adrs: [151]
spec:
plan:
results:
auto_groomable:
hold:
branch_prefix:
branch:
pr:
ticket_provider:
ticket_id:
ticket_url:
blocked_by:
reconciled: false
---

## Artifacts

<!-- docket:artifacts:start (generated — do not hand-edit) -->
| Artifact | Link |
|---|---|
| ADRs | [ADR-0151](../../adrs/0151-a-change-s-deliverable-decides-how-it-reaches-done-done-no-l.md) |
<!-- docket:artifacts:end -->

## Why

A change is sometimes only a placeholder: a stub that tracks work someone else will do, often linked to a ticket but not always. That work is then done entirely outside docket, with no docket spec, claim, branch, or recorded PR. When it is finished, there is no proper way to close the change.

Today's endings do not fit:

- **Finalize** closes a change through its recorded, merged PR. A stub that is still `proposed`, with no branch or PR on record, is refused. Merging the outside PR does not close the change either, because docket does not know about it.
- **`change.complete`** accepts only `results-artifact` changes with an attached results file, and a `proposed` change must also be build-ready, which requires a spec.
- **`change.kill`** archives the change, but as abandoned, which is wrong for work that shipped.

In a typical case, the outside work was finished and its PR was approved, but finalize halted. The agent then proposed a workaround: switch the deliverable to `results-artifact`, write a short results file pointing at the outside PR, and complete the change. That leaves a misleading record and creates paperwork only to satisfy the operation. This comes up often.

## What changes

Add a supported way to close a change as finished when its work was done outside docket. The person says the work is done, and docket archives the change with an honest record that it was completed elsewhere, without requiring a spec, plan, branch, docket-built PR, or made-up results file.

It should work with or without a linked ticket, and with or without an outside PR to point to.

This is a stub. The mechanism is not decided. Questions for grooming:

- Should this extend an existing ending, such as `change.complete`, or be its own operation? ADR-0151 gives each deliverable exactly one legal ending and rejected a separate final status, so the design must fit that decision or revise it.
- What should the record keep: a short note, a link to the outside PR or other evidence, who did the work? Is any of it required?
- If an outside PR is given and has not merged yet, should docket refuse, warn, or accept the person's word?
- Which statuses can be closed this way: only `proposed`, or also `in-progress`, `blocked`, and `deferred`?
- How should the board and archive distinguish these changes from ones built through docket?
- Should closing this way post an update to a linked ticket? The existing automatic ticket events cover a merged PR and completed results, not this case.
- When finalize is asked to close such a change, should it point to the new path instead of only halting?

## Out of scope

- Detecting on its own that outside work has finished, for example by watching tickets or PRs.
- Changing how changes built through docket are finalized, completed, or killed.
- Changing the status of the linked ticket.
