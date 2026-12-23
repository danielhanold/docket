<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0599 — Bring tests/test_go_integration_app_cleanup.sh back under its time budget](../changes/archive/2026-12-23-0599-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md)**
<!-- docket:backlink:end -->

# Results: Bring tests/test_go_integration_app_cleanup.sh back under its time budget

**Human action:** None needed. The split is mechanical, the full suite passed, and the budget report shows no confirmed breach for any of the three cleanup shards.

## Outcome

The 22 cleanup integration tests now run in three shards: `tests/test_go_integration_app_cleanup.sh` (9 tests), `tests/test_go_integration_app_stackcleanup.sh` (8 stacked-change tests) and `tests/test_go_integration_app_leftovercleanup.sh` (5 leftover-branch and results-artifact tests). Only test names, two doc comments, the wrappers and budget rows changed; test bodies are byte-identical.

Solo readings (11 CPUs, 1-minute load at or below 3.25 for each kept reading), sized with `max(10, ceil5(real)+5)`:

| Wrapper | Tests | Solo real | Row | Margin to row | Margin to confirmed-breach line |
|---|---|---|---|---|---|
| cleanup | 9 | 31.77s | 40 (unchanged) | 8.23s | 28.23s (line 60) |
| stackcleanup | 8 | 30.01s | 40 | 9.99s | 29.99s (line 60) |
| leftovercleanup | 5 | 23.93s | 30 | 6.07s | 21.07s (line 45) |

Two rows came out at 40 rather than the 35 the spec estimated: the tests run about 10% slower than the estimate. Both stay at the 40s ceiling the spec allows, so no rebalance was needed. Before the split the one file took 82s against a 60s breach line.

## Verification performed

- Membership: `go test -tags integration -count=1 -list` counts 9 / 8 / 5 (22 total); a diff filter against the spec commit shows no changed line other than test names and comments.
- `tests/test_go_integration_contract.sh` (unmodified) and `go test -count=1 ./internal/repoguard/` (including `TestRuntimeBudgetsCorrespondence`) pass.
- One stackcleanup reading (54.44s) was discarded because an unrelated full suite started during it; it was re-measured on a quiet machine.
- Full suite (`go run ./cmd/docket development test`) passed at the branch head. Its budget report has no `SERIAL CONFIRMED OVER BUDGET` line and no budget line for any cleanup shard.
- Review: standard tier, no findings.

## Known issues and follow-ups

- The rows rest on one solo reading each on this 11-CPU machine. The smallest margin is leftovercleanup's 6.07s to its row; a slower machine could reach a row, but a confirmed breach needs at least 21s more. This is an in-scope note, not new work.
