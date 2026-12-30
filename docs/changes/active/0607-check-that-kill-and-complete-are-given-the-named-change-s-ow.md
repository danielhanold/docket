---
id: 607
slug: 'check-that-kill-and-complete-are-given-the-named-change-s-ow'
title: 'Check that kill and complete are given the named change''s own file'
status: 'proposed'
priority: 'medium'
type: 'fix'
deliverable: 'pr'
created: '2026-12-30'
updated: '2026-12-30'
depends_on: []
stacked_on:
related: [606]
discovered_from: [606]
adrs: []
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
<!-- docket:artifacts:end -->

## Why

`docket change kill` and `docket change complete` each take a change id and the path of that change's file. Neither compares the two. If a request names change A's id with change B's path, the command decides whether the action is allowed from change A, but edits and archives the text of change B's file.

Agents build both values from the same record, so this should not happen in normal use. The missing check is confirmed by reading the code. Whether docket's later validation stops the bad write has not been tested.

Change #606 added this check to the new `docket change close-external` command, which refuses with `path-mismatch`. That is where the gap in the two older commands was noticed.

## What changes

- First, test what `kill` and `complete` do today when the id and the path name two different changes.
- If the write is not already stopped cleanly, refuse the request with `path-mismatch` before anything is written, as `close-external` does.
- While grooming, check whether other commands that take both an id and a path have the same gap.

## Out of scope

- Changing the request format, for example dropping the path.
- Any change to when a change may be killed or completed.
