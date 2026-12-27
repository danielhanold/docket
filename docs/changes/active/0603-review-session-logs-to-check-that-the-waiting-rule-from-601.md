---
id: 603
slug: 'review-session-logs-to-check-that-the-waiting-rule-from-601'
title: 'Review session logs to check that the waiting rule from #601 works'
status: 'proposed'
priority: 'medium'
type: 'chore'
deliverable: 'results-artifact'
created: '2026-12-27'
updated: '2026-12-27'
depends_on: [601]
stacked_on:
related: [412, 597, 598]
discovered_from: [601]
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

#601 changes how every docket agent waits for a child agent, and it does so only with instructions. Its tests show that the text is there and that the model chose correctly in small samples. They cannot show that real runs follow it. The same kind of fix has failed before (#412).

Local session logs from before #601 give a baseline to compare against:

- All 6 finalize runs that dispatched the memory writer slept, polled, or reported before its reply arrived.
- 7 of 17 implement-next runs that dispatched an agent ran `sleep` commands.
- 2 of 6 pause notices from implement-next runs were followed by an early `run.verdict` (#597 and #598). #597 halted, and #598 ran its full suite twice.

## What changes

Read the local Claude Code session logs of docket runs made after #601 was merged and installed, and write the findings as a results file. For each kind of run, count how often the rule was followed and compare it with the baseline:

- **Finalize:** the memory writer starts only after the merge, archive, cleanup, sync and rebuild. No sleeping or polling, one final report, and memories saved or the reason given.
- **Implement-next:** no sleeping or polling to wait for a child agent, no replacement started for a child that is still running, and no early final report.
- **Callers:** `run.verdict` runs only after the final report arrives, or after the run fails or is stopped. Record every pause notice and what the caller did next.
- **Paused children:** whether a child that paused was told to carry on, and whether it finished its whole task.
- **Auto-groom:** one critic run per round. #601 did not test this part.

End with a clear verdict: working, partly working, or not working. If callers still check paused runs early, or pauses still cost test suites, recommend whether to revive #412, starting with the smallest code fix.

Timing: Claude Code deletes session logs after about 30 days by default. Do the review within that time, once there are enough runs to judge, including a few long builds.

## Acceptance criteria

- The results file states how many runs of each kind were reviewed and over which dates.
- Every measure is shown next to its baseline.
- Each violation is described with what it caused, or that it caused nothing.
- Kinds of runs with no logs are listed as not checked, not as passing.
- It ends with a verdict and a recommendation on #412.
- It names no other repository and quotes nothing private from the logs.

## Out of scope

- Fixing what the review finds. Fixes become their own changes.
- Automatic or recurring log checks, and any new docket command.
- Runs from before #601, except as the baseline.
