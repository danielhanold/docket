<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0601 — Give every docket dispatch one rule for waiting on a child agent](../changes/active/0601-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md)**
<!-- docket:backlink:end -->

# Give every docket dispatch one rule for waiting on a child agent: results

**Human action:** The final assessment is pending; review has not run yet. Checks in a fresh terminal session after the merge are expected.

## Outcome

The five planned tasks are built and committed. The convention has one waiting rule, the run-tracker block tells callers to wait for the final report, finalize runs the memory writer last, and the sentences that contradicted the rule are limited or replaced.

## Verification performed

- The full suite passed on the built branch: 92 of 92 files. The runner printed one watch note, for `test_go_integration_app_concurrency.sh` at 89 seconds under parallel load (streak 1 of 5).
- Each task's new checks were seen failing before the edit, and failing again when the guarded sentence was removed.
