---
id: 593
slug: 'fix-two-glossary-entries-for-automatic-ticket-updates'
title: 'Fix two glossary entries for automatic ticket updates'
status: 'done'
priority: 'low'
type: 'docs'
deliverable: 'pr'
created: '2026-11-11'
updated: '2026-12-23'
depends_on: []
stacked_on:
related: [588]
discovered_from: [587]
adrs: [162, 163]
spec: 'docs/superpowers/specs/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-design.md'
plan: 'docs/superpowers/plans/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates.md'
results: 'docs/results/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-results.md'
auto_groomable: false
hold:
branch_prefix:
branch: 'docs/fix-two-glossary-entries-for-automatic-ticket-updates'
pr: 'https://github.com/danielhanold/docket/pull/463'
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
| Spec | [2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-design.md](../../superpowers/specs/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-design.md) |
| Spec (merged) | [2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-design.md) |
| Plan | [2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates.md](../../superpowers/plans/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates.md) |
| Results | [2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-results.md](../../results/2026-12-23-fix-two-glossary-entries-for-automatic-ticket-updates-results.md) |
| ADRs | [ADR-0162](../../adrs/0162-ticket-work-is-two-inline-skills-split-by-attended-linking-v.md), [ADR-0163](../../adrs/0163-automatic-ticket-updates-are-per-event-switches-ticket-creat.md) |
<!-- docket:artifacts:end -->

## Why

Change 587 (PR #457) added an automatic ticket-update path: the groom-next, auto-groom, implement-next (Step 7 and its results-only ending) and finalize-change workflows now call docket-update-ticket on their own when a tickets.auto.* switch is on. Two entries in docs/reference/glossary.md still describe only the old, manual path. "Ticket context" says the bundle is read by docket-update-ticket, but those five workflow sites now read it too. "Interactive vs autonomous skills" says docket-update-ticket stays inline because it posts "with your session's own tools"; dispatched autonomous agents now invoke it automatically, and whether they can reach the ticket connector is not yet confirmed. That sentence is pinned verbatim by an earlier prose-contract test, so the test contract has to change together with the glossary row.

## What changes

Reword the "Ticket context" glossary entry to name the four workflows that read the bundle (groom-next, auto-groom, implement-next, finalize-change) alongside docket-update-ticket. Reword the "Interactive vs autonomous skills" entry, and the matching clause in docs/install/models-and-effort.md, to say that docket-update-ticket posts with the tools of whichever session or workflow agent invokes it. Update the contract tests in the same commit: drop the pin on the old sentence, pin the new wording, and forbid the old.

The wording says whose tools are used, not whether they include a ticket connector, so this does not wait for the live ticket-integration check in change 587's results file.

## Out of scope

Any change to the automatic ticket-update behavior itself or to the tickets.auto.* switches. Running the live check, or documenting whether dispatched agents can reach a ticket connector. Glossary entries unrelated to ticket updates.

## Reconcile log

### 2026-12-23

Unchanged against origin/main 00d5aa87f: both glossary entries, the install clause, and the prose-contract pin are still in their old form.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 66e136a15c1ab3560cfc575f8c6721e660a30031
ran_at:   2026-12-23T20:59:59Z
<!-- docket:build-evidence:end -->
