---
id: 598
slug: 'stop-testcapabilitysurface-flagging-prose-that-follows-docke'
title: 'Stop TestCapabilitySurface flagging prose that follows "docket memory"'
status: 'proposed'
priority: 'low'
type: 'fix'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-16'
depends_on: []
stacked_on:
related: []
discovered_from: [595]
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

Change 595 made `memory` a real docket command family. The TestCapabilitySurface guard now treats any "docket memory <word>" in skills, agents, or AGENTS.md as a hard-coded CLI call, so ordinary prose such as "docket memory index" fails the suite. The 595 build reworded 16 phrases just to get past it. Every future doc or skill edit that mentions docket memory in a sentence can trip the same false positive.

## What changes

Narrow the guard so it flags "docket memory <word>" only when the word is one of the family's real subcommands (record, update), or otherwise tell a command invocation from prose. Check whether the other command families (for example `docket change`, `docket adr`) share the same weakness and fix them the same way. Keep the guard's ability to catch a real hard-coded call, and prove it with a mutation test.

## Acceptance criteria

Prose like "docket memory index" passes the guard. A hard-coded `docket memory record` in a skill still fails it.

## Out of scope

Restoring the 16 reworded phrases. Redesigning how the capability catalog is read.
