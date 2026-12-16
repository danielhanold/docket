---
id: 167
slug: 'memory-harvest-at-fresh-closeout-and-workflow-kills-run-by-c'
title: 'Memory harvest at fresh closeout and workflow kills, run by cheap reader and writer agents'
status: 'Accepted'
date: '2026-12-16'
supersedes: [5]
reverses: []
relates_to: [41, 45, 12]
change: 597
---

## Context

ADR-0005 limited docket memory harvest to close-out, with the status sweep acting as a harvest driver. Expensive workflow agents also read the memory store directly. Change 597 moves harvest and reading onto cheap pinned agents, adds kills as a harvest moment, and drops the sweep as a driver.

## Decision

Harvest moments are (a) a fresh finalize closeout (done-archived, stacked-merged, or root-archived for a change the run itself closed out; never already-closed-out or carried ids) and (b) a change.kill that applied, run by a docket workflow (docket-new-change's proposed-kill sub-path, which docket-groom-next delegates to, and docket-implement-next's reconcile-kill). The status sweep is no longer a harvest driver: hand-merged PRs closed by the sweep, shell-typed kills, and crashed finalize runs produce no memories, and nothing catches up.

Harvesting and reading run on two pinned cheap agents with no docket skill or convention loaded: docket-memory-writer and docket-memory-reader. Both are metadata-scoped and pinned per harness to the cheap model the status agent uses.

The writer reads files only and returns proposals as JSON; the parent submits each through memory.record / memory.update, so Go operations validate every request. The reader selects relevant memories and quotes their `## Apply` sections verbatim (never paraphrases), once per piece of work; expensive agents no longer read the store directly.

Memory work is best-effort (precedent ADR-0045): unavailable dispatch, an unparseable reply, or a refused submission costs one report line, never a halt, blocked marker, retry, or changed disposition. A new `skip — best-effort` posture joins the dispatch-capability table.

ADR-0012 boundary: selection and distillation are judgment, so they stay in an agent; validation stays in Go.

## Consequences

Memory work becomes cheap and cannot block a run. Every write is validated by Go operations. Kills, including mid-build kills, now yield lessons. Cost: changes closed by the sweep, shell kills, and crashed finalize runs produce no memories, with no catch-up. The dispatch-capability table gains a fourth posture.

## Alternatives considered

- Run the writer at the end of implement-next: rejected, it misses human PR review comments.
- Let the writer submit itself: rejected, it would need docket knowledge and its fumbles would go unvalidated.
- One two-mode agent: rejected, short single-purpose contracts keep small models reliable.
- Keep excluding kills: rejected, mid-build kills are the best "what not to do" lessons.
- A catch-up harvest for sweep-closed changes: rejected during grooming.
