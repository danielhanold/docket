---
id: 598
slug: 'stop-testcapabilitysurface-flagging-prose-that-follows-docke'
title: 'Stop TestCapabilitySurface flagging prose that follows "docket memory"'
status: 'done'
priority: 'low'
type: 'fix'
deliverable: 'pr'
created: '2026-12-16'
updated: '2026-12-23'
depends_on: []
stacked_on:
related: [394, 395]
discovered_from: [595]
adrs: [104]
spec: 'docs/superpowers/specs/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-design.md'
plan: 'docs/superpowers/plans/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke.md'
results: 'docs/results/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'fix/stop-testcapabilitysurface-flagging-prose-that-follows-docke'
pr: 'https://github.com/danielhanold/docket/pull/464'
ticket_provider:
ticket_id:
ticket_url:
blocked_by:
reconciled: true
---

## Artifacts

<!-- docket:artifacts:start (generated — do not hand-edit) -->
| Artifact | Link |
|---|---|
| Spec | [2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-design.md](../../superpowers/specs/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-design.md) |
| Spec (merged) | [2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-design.md) |
| Plan | [2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke.md](../../superpowers/plans/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke.md) |
| Results | [2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-results.md](../../results/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-results.md) |
| ADRs | [ADR-0104](../../adrs/0104-the-capability-catalog-is-the-authoritative-executable-cli-s.md) |
<!-- docket:artifacts:end -->

## Why

Change 595 made `memory` a real docket command family. The TestCapabilitySurface guard now treats any "docket memory <word>" in skills, agents, or AGENTS.md as a hard-coded CLI call, so ordinary prose such as "docket memory index" fails the suite. The 595 build reworded 16 phrases just to get past it. Every future doc or skill edit that mentions docket memory in a sentence can trip the same false positive.

## What changes

Narrow the guard for every docket command family, not only `memory`:

- In code (backticks or a fenced block), nothing changes: any word after `docket <family>` is flagged.
- In prose, the next word is flagged only when it is a flag or a real subcommand of that family, read from the capability catalog.

The guard's header comment names the gaps this leaves, and mutation tests prove each half of the rule.

## Acceptance criteria

- Prose like "docket memory index", "a docket change record", or "docket status report" passes the guard.
- A hard-coded `docket memory record` in a skill still fails it, in backticks or in prose.
- A nonexistent subcommand in backticks or a fenced block still fails it.
- The exemption counts are unchanged.

## Out of scope

Restoring the 16 reworded phrases. Redesigning how the capability catalog is read.

## Reconcile log

### 2026-12-23

Unchanged against main at 00d5aa87f: the guard in internal/repoguard/capability_surface_test.go still matches docket <family> <word> everywhere, as the spec describes.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 89079a8b7fb8df29474ace4ea5cdd5bcd139892a
ran_at:   2026-12-23T18:16:31Z
<!-- docket:build-evidence:end -->

## Closeout notes

### Verification

- Merged with the GitHub summary check red only because the smoke (macos-15, darwin, arm64) job was never picked up by a hosted runner and ran no steps; every job that ran passed, including the full suite in source-gate. The human authorized the merge knowing this.
