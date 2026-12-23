<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0599 — Bring tests/test_go_integration_app_cleanup.sh back under its time budget](../../changes/archive/2026-12-23-0599-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md)**
<!-- docket:backlink:end -->

# Split the cleanup integration shard into three — design

## Problem

`tests/test_go_integration_app_cleanup.sh` has a `40 parallel` row in `tests/runtime-budgets.tsv`, so the runner confirms a breach above 60s solo. It has measured 82–87s solo since October (results for #514, #589 and #595). Nothing fails, so the finding repeats on builds that did not cause it.

## Measurements (2026-12-23, main 00d5aa87f, load about 2)

`go test -tags integration -count=1 -json -run '^TestIntegrationFinalizeCleanup' ./internal/app`: 22 tests, all passing, 80.8s. The tests are serial, so the file's time is the sum of its tests. There is no single slow test: nearly every case builds its own real-git fixture, at roughly 1–2.6s each, and recent changes kept adding cases.

## Decision

Split the shard into three files by topic, following #487. Test bodies, fixtures and assertions do not change; only test names, wrappers and budget rows do.

| Wrapper | `SHARD_PREFIX` | Tests | Measured | Row |
|---|---|---|---|---|
| `tests/test_go_integration_app_cleanup.sh` (existing) | `TestIntegrationFinalizeCleanup` | 9 | 29.1s | 35 |
| `tests/test_go_integration_app_stackcleanup.sh` (new) | `TestIntegrationFinalizeStackCleanup` | 8 | 28.4s | 35 |
| `tests/test_go_integration_app_leftovercleanup.sh` (new) | `TestIntegrationFinalizeLeftoverCleanup` | 5 | 23.4s | 30 |

**Stays under `TestIntegrationFinalizeCleanup`:** `BranchDeletion`, `InjectedProbeErrors`, `NeverTouchesForeignTrees`, `OnlyAfterFinal`, `Retryable`, `KilledRetained`, `WorkspaceRemnant`, `WorkspaceBlockedNamesPath`, `PRBacklinkRetry`.

**Renamed to `TestIntegrationFinalizeStackCleanup…`** (each keeps its remaining suffix): `CarriedChildTwoLevel`, `CarriedChildThreeLevel`, `CarriedChildFailClosed`, `CarriedChildBranchMoved`, `CarriedChildOpenStackedPR`, `PRBacklinkRetryCarriedDescendant`, `StackedRetained`, `ChildRemoteBranchIdentity`.

**Renamed to `TestIntegrationFinalizeLeftoverCleanup…`:** `ResultsArtifactRealGit`, `ResultsArtifactPrivate`, `ResultsArtifactNeverPrepared`, `LeftoverLocalBranchSweepRetry`, `LeftoverBranchFullSweep`. The suffix may drop a repeated "Leftover".

Details:

- The three prefixes are disjoint from each other and from every other shard's `SHARD_PREFIX`. `tests/test_go_integration_contract.sh` proves each tagged test matches exactly one runner, and must stay green unmodified.
- Each new wrapper is an executable copy of the existing one with `SHARD_MODE="normal"`, its own prefix, and a header describing its topic. Update the existing wrapper's header to match what remains.
- Update doc comments that name a renamed test. Plans, specs and results that mention the old names are historical records and stay as they are.
- Leave the tests in `internal/app/finalize_cleanup_integration_test.go`.
- Rows follow the table's rule: round the serial solo reading up to the next multiple of 5, then add 5s. The build re-measures each wrapper solo and sizes the rows from those readings. No row may exceed today's 40s; if one would, rebalance the groups.

## Approaches considered

- **Three files by topic (chosen).** Every file lands below the current 40s row with room for new cases.
- **Two files.** The total is twice the 40s row, so a topical split gives about 36s and 45s. One row would have to rise to 50s, against the rule in `tests/README.md` ("Never grow a file past its budget and raise the number").
- **Share one fixture across subtests.** Estimated to save about 14s, leaving about 67s, so a split would still be needed. It also lets one case's leftovers affect the next, in tests that check what gets deleted.
- **Raise the row to about 90s.** Rejected by the same README rule; the file can be split.

## Acceptance

1. The full suite passes at the build gate, including the unmodified integration contract and `TestRuntimeBudgetsCorrespondence`.
2. The same 22 tests run across the three shards, with no change to test bodies.
3. Each wrapper, run solo on a quiet machine, finishes within its own row. The three readings, their rows and the load average are in the results file.
4. The budget report has no `SERIAL CONFIRMED OVER BUDGET` line for any of the three files.

## Out of scope

- Speeding up the tests, sharing fixtures, or using `t.Parallel()`.
- The runner's budget policy, thresholds or report wording.
- Other files' budget rows.
