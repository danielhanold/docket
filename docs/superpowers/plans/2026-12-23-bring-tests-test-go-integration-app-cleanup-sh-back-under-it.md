<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0599 — Bring tests/test_go_integration_app_cleanup.sh back under its time budget](../../changes/archive/2026-12-23-0599-bring-tests-test-go-integration-app-cleanup-sh-back-under-it.md)**
<!-- docket:backlink:end -->

# Split the cleanup integration shard into three — Implementation Plan

> **For agentic workers:** executed by `docket-build` task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bring `tests/test_go_integration_app_cleanup.sh` back under its time budget by splitting its 22 real-git tests across three topical shards, each with its own budget row of 40s or less.

**Architecture:** Rename 13 of the 22 `TestIntegrationFinalizeCleanup*` tests to two new disjoint prefixes. Give each prefix its own declaration-only wrapper, copied from the existing one. Add one `tests/runtime-budgets.tsv` row per new wrapper. Test bodies, fixtures and assertions stay byte-identical; only `func` names, the doc comments that name them, wrapper files and budget rows change. This repeats change 0487's closeout→archive split (commit `c84d53e09`).

**Tech Stack:** Go integration tests (`//go:build integration`) in `internal/app`, Bash shard wrappers sourcing `tests/lib/go-integration-shard.sh`, the Go suite runner (`internal/suiterunner`), `internal/repoguard`.

**Spec:** `docs/superpowers/specs/2026-12-23-bring-tests-test-go-integration-app-cleanup-sh-back-under-it-design.md`

## Global Constraints

- Test bodies, fixtures and assertions do not change. Only test names, doc comments that name a renamed test, wrappers and budget rows change.
- All 22 tests stay in `internal/app/finalize_cleanup_integration_test.go`. Do not move them to new Go files.
- Prefixes (verbatim from the spec): `TestIntegrationFinalizeCleanup` (existing, 9 tests), `TestIntegrationFinalizeStackCleanup` (8 tests), `TestIntegrationFinalizeLeftoverCleanup` (5 tests).
- Wrapper paths: `tests/test_go_integration_app_cleanup.sh` (existing), `tests/test_go_integration_app_stackcleanup.sh` (new), `tests/test_go_integration_app_leftovercleanup.sh` (new). Both new wrappers are git mode `100755` and use `SHARD_PKG="./internal/app"`, `SHARD_MODE="normal"`.
- Row rule: `max(10, ceil5(solo seconds) + 5)`, from a serial solo reading of the wrapper. No row may be above 40. Expected rows: cleanup 35, stackcleanup 35, leftovercleanup 30.
- `tests/test_go_integration_contract.sh` must stay unmodified and green.
- Do not edit plans, specs or results under `docs/` that mention the old names. They are historical records.
- Any timing or verification `go test` uses `-count=1`. The wrappers already pass it, through `run_integration_shard` in `tests/lib/go-integration-shard.sh`.
- Out of scope: speeding up the tests, sharing fixtures, `t.Parallel()`, the runner's budget policy or wording, and every other row in `tests/runtime-budgets.tsv`.

## Rename map (decided here; every task uses exactly these names)

Unchanged, keeping `TestIntegrationFinalizeCleanup`: `BranchDeletion`, `InjectedProbeErrors`, `NeverTouchesForeignTrees`, `OnlyAfterFinal`, `Retryable`, `KilledRetained`, `WorkspaceRemnant`, `WorkspaceBlockedNamesPath`, `PRBacklinkRetry`.

To `TestIntegrationFinalizeStackCleanup` (suffix kept):

| Old | New |
|---|---|
| `TestIntegrationFinalizeCleanupChildRemoteBranchIdentity` | `TestIntegrationFinalizeStackCleanupChildRemoteBranchIdentity` |
| `TestIntegrationFinalizeCleanupStackedRetained` | `TestIntegrationFinalizeStackCleanupStackedRetained` |
| `TestIntegrationFinalizeCleanupPRBacklinkRetryCarriedDescendant` | `TestIntegrationFinalizeStackCleanupPRBacklinkRetryCarriedDescendant` |
| `TestIntegrationFinalizeCleanupCarriedChildTwoLevel` | `TestIntegrationFinalizeStackCleanupCarriedChildTwoLevel` |
| `TestIntegrationFinalizeCleanupCarriedChildThreeLevel` | `TestIntegrationFinalizeStackCleanupCarriedChildThreeLevel` |
| `TestIntegrationFinalizeCleanupCarriedChildFailClosed` | `TestIntegrationFinalizeStackCleanupCarriedChildFailClosed` |
| `TestIntegrationFinalizeCleanupCarriedChildBranchMoved` | `TestIntegrationFinalizeStackCleanupCarriedChildBranchMoved` |
| `TestIntegrationFinalizeCleanupCarriedChildOpenStackedPR` | `TestIntegrationFinalizeStackCleanupCarriedChildOpenStackedPR` |

To `TestIntegrationFinalizeLeftoverCleanup` (the repeated "Leftover" is dropped):

| Old | New |
|---|---|
| `TestIntegrationFinalizeCleanupResultsArtifactRealGit` | `TestIntegrationFinalizeLeftoverCleanupResultsArtifactRealGit` |
| `TestIntegrationFinalizeCleanupResultsArtifactPrivate` | `TestIntegrationFinalizeLeftoverCleanupResultsArtifactPrivate` |
| `TestIntegrationFinalizeCleanupResultsArtifactNeverPrepared` | `TestIntegrationFinalizeLeftoverCleanupResultsArtifactNeverPrepared` |
| `TestIntegrationFinalizeCleanupLeftoverLocalBranchSweepRetry` | `TestIntegrationFinalizeLeftoverCleanupLocalBranchSweepRetry` |
| `TestIntegrationFinalizeCleanupLeftoverBranchFullSweep` | `TestIntegrationFinalizeLeftoverCleanupBranchFullSweep` |

Verified at plan time (HEAD `a5fb166`): the file holds exactly these 22 `func Test…` declarations. No other shard's `SHARD_PREFIX` is a prefix of either new name. `TestIntegrationFinalizeState` diverges from `…FinalizeStack…` at the fifth letter. No existing test starts with `TestIntegrationFinalizeStack` or `TestIntegrationFinalizeLeftover`. Runner discovery is automatic. The contract globs `tests/test_go_integration_*.sh`, and the suite runner picks up any `tests/test_*.sh` with a `# docket-suite: go` line in its first 10 lines. `TestRuntimeBudgetsCorrespondence` (`internal/repoguard/contracts_test.go`) needs one row per file, checked in both directions. No hand-kept list anywhere else names the cleanup shard.

Stale doc comments that must name the new test:
- In `internal/app/finalize_cleanup_integration_test.go`, the doc comment above `TestIntegrationFinalizeCleanupChildRemoteBranchIdentity` starts `// TestFinalizeCleanupChildRemoteBranchIdentity proves the remote-ref open-child`. This is an old pre-0333 name. Rewrite its first word to `TestIntegrationFinalizeStackCleanupChildRemoteBranchIdentity`.
- In `internal/app/finalize_cleanup_test.go`, the section divider `// --- TestFinalizeCleanupStackedRetained ---…` sits above `setupStackedMergedCleanupFixture`, whose only caller is the stacked-retained integration test. Rename it to `// --- TestIntegrationFinalizeStackCleanupStackedRetained ---…`. Trim the dashes so the line keeps its current width. Leave the file's other dividers alone, because they name tests that are not renamed.

## Review Focus

1. **Wrong-prefix rename, so a test runs in two shards or none.** The contract's "every tagged test matches exactly one runner" check catches this. Task 1 and Task 2 each run the contract both red and green.
2. **A body edit slipping in with the rename.** Task 3, Step 1 runs a diff filter that allows only `func Test…` and `// Test…` lines to differ.
3. **A new wrapper committed without the executable bit.** The suite runner runs it through bash and would not notice, but it breaks the house convention. Task 1 and Task 2 check `git ls-files -s` shows `100755`.
4. **A row sized from a loaded or cached run.** Task 3 measures one wrapper at a time, with no other `docket development test` running. It records load average before and after, and the wrapper forces `-count=1`.
5. **A row above 40.** Task 3 carries the rebalance rule. It never raises a row.

---

### Task 1: Stacked-change cleanup shard

**Files:**
- Modify: `internal/app/finalize_cleanup_integration_test.go`: the 8 stack `func` names and the doc comments that name them, including the stale `TestFinalizeCleanupChildRemoteBranchIdentity` comment.
- Modify: `internal/app/finalize_cleanup_test.go`: the `// --- TestFinalizeCleanupStackedRetained` divider.
- Create: `tests/test_go_integration_app_stackcleanup.sh` (mode `100755`)
- Modify: `tests/runtime-budgets.tsv`: add one row directly below `tests/test_go_integration_app_cleanup.sh	40	parallel`.

**Interfaces:**
- Produces: the shard prefix `TestIntegrationFinalizeStackCleanup` and wrapper `tests/test_go_integration_app_stackcleanup.sh`. Task 3 measures it.

- [ ] **Step 1: Rename the 8 stack tests and their doc comments**

Apply the Stack rows of the rename map to each `func` line and to every `// <OldName>` comment. Also fix the two stale comments listed above. Do not touch anything else.

- [ ] **Step 2: Run the contract to confirm it fails**

Run: `bash tests/test_go_integration_contract.sh; echo rc=$?`
Expected: `rc=1`, with `NOT OK - every tagged test matches exactly one runner (none unmatched)` naming the 8 `TestIntegrationFinalizeStackCleanup*` tests.

- [ ] **Step 3: Create the wrapper**

Copy `tests/test_go_integration_app_cleanup.sh` byte for byte, then change only these lines:

- The header comment. Lines 3–7 become a header in the archive-wrapper style: `tests/test_go_integration_app_stackcleanup.sh — Go integration shard (change 0599; split out of tests/test_go_integration_app_cleanup.sh): the finalize cleanup stacked-change real-repository tests (carried children at two and three levels, fail-closed, moved branch, open stacked PR, carried-descendant backlink retry, stacked retention, child remote-branch identity), behind the integration build tag, prefix ^TestIntegrationFinalizeStackCleanup.` Follow it with the same "Declarations only …" sentence the original carries.
- The prefix line: `SHARD_PREFIX="TestIntegrationFinalizeStackCleanup"`.

Keep `# docket-suite: go` on line 2. Then run `chmod +x tests/test_go_integration_app_stackcleanup.sh`.

- [ ] **Step 4: Run the correspondence guard to confirm it fails**

Run: `go test -count=1 -run '^TestRuntimeBudgetsCorrespondence$' ./internal/repoguard/`
Expected: FAIL, naming `tests/test_go_integration_app_stackcleanup.sh` as a test file with no row.

- [ ] **Step 5: Add the provisional row**

Insert `tests/test_go_integration_app_stackcleanup.sh	35	parallel`, tab-separated, directly below the cleanup row. Task 3 resizes it from a measurement.

- [ ] **Step 6: Confirm everything is green**

Run each of these:
- `go test -count=1 -run '^TestRuntimeBudgetsCorrespondence$' ./internal/repoguard/` → PASS
- `bash tests/test_go_integration_contract.sh; echo rc=$?` → `rc=0`, no `NOT OK`
- `bash tests/test_go_integration_app_stackcleanup.sh; echo rc=$?` → `rc=0`, every line `ok - …`
- `bash tests/test_go_integration_app_cleanup.sh; echo rc=$?` → `rc=0`
- `git ls-files -s tests/test_go_integration_app_stackcleanup.sh` (after `git add`) → mode `100755`

- [ ] **Step 7: Commit**

```bash
git add internal/app/finalize_cleanup_integration_test.go internal/app/finalize_cleanup_test.go tests/test_go_integration_app_stackcleanup.sh tests/runtime-budgets.tsv
git commit -m "test(integration): split the stacked-change cleanup tests into their own shard (change 0599)"
```

In the body, list the 8 renames and the contract's red and green results, as `c84d53e09` does.

### Task 2: Leftover-branch and results-artifact cleanup shard

**Files:**
- Modify: `internal/app/finalize_cleanup_integration_test.go`: the 5 leftover `func` names and their doc comments.
- Create: `tests/test_go_integration_app_leftovercleanup.sh` (mode `100755`)
- Modify: `tests/runtime-budgets.tsv`: add one row directly below the stackcleanup row.

**Interfaces:**
- Consumes: Task 1's file state, so the cleanup prefix now matches exactly 14 tests.
- Produces: the shard prefix `TestIntegrationFinalizeLeftoverCleanup` and wrapper `tests/test_go_integration_app_leftovercleanup.sh`. Task 3 measures it.

- [ ] **Step 1: Rename the 5 leftover tests and their doc comments**

Apply the Leftover rows of the rename map.

- [ ] **Step 2: Run the contract to confirm it fails**

Run: `bash tests/test_go_integration_contract.sh; echo rc=$?`
Expected: `rc=1`, with the unmatched-runner `NOT OK` naming the 5 `TestIntegrationFinalizeLeftoverCleanup*` tests.

- [ ] **Step 3: Create the wrapper**

Make it the same way as in Task 1, Step 3. Use `SHARD_PREFIX="TestIntegrationFinalizeLeftoverCleanup"` and this header: `tests/test_go_integration_app_leftovercleanup.sh — Go integration shard (change 0599; split out of tests/test_go_integration_app_cleanup.sh): the finalize cleanup leftover real-repository tests (results-artifact cleanup in real-git, private and never-prepared repositories, leftover local-branch sweep retry, full leftover-branch sweep), behind the integration build tag, prefix ^TestIntegrationFinalizeLeftoverCleanup.` Then run `chmod +x`.

- [ ] **Step 4: Run the correspondence guard to confirm it fails**

Run: `go test -count=1 -run '^TestRuntimeBudgetsCorrespondence$' ./internal/repoguard/`
Expected: FAIL, naming `tests/test_go_integration_app_leftovercleanup.sh`.

- [ ] **Step 5: Add the provisional row**

Insert `tests/test_go_integration_app_leftovercleanup.sh	30	parallel`.

- [ ] **Step 6: Confirm everything is green**

Run the four commands from Task 1, Step 6, substituting the leftovercleanup wrapper. Also run the stackcleanup wrapper. Every command must exit 0, and the new wrapper's mode must be `100755`.

- [ ] **Step 7: Commit**

```bash
git add internal/app/finalize_cleanup_integration_test.go tests/test_go_integration_app_leftovercleanup.sh tests/runtime-budgets.tsv
git commit -m "test(integration): split the leftover-branch and results-artifact cleanup tests into their own shard (change 0599)"
```

### Task 3: Retitle the remaining shard, prove the split is name-only, and size the rows from solo readings

**Files:**
- Modify: `tests/test_go_integration_app_cleanup.sh`: header comment only.
- Modify: `tests/runtime-budgets.tsv`: the three cleanup-family rows' seconds, if the readings call for it.

**Interfaces:**
- Consumes: the three wrappers from Tasks 1–2 and the existing one.

- [ ] **Step 1: Prove membership and that no body changed**

Run:

```bash
listed="$(go test -tags integration -count=1 -list '^TestIntegrationFinalize(Cleanup|StackCleanup|LeftoverCleanup)' ./internal/app/)"; echo "rc=$?"
grep -c -E -e '^TestIntegrationFinalizeCleanup' <<<"$listed"
grep -c -E -e '^TestIntegrationFinalizeStackCleanup' <<<"$listed"
grep -c -E -e '^TestIntegrationFinalizeLeftoverCleanup' <<<"$listed"
changed="$(git diff -U0 a5fb1664796f00f2881c58f1cd463014e669fdb3 -- internal/app/ | grep -E -e '^[-+][^-+]' | grep -v -E -e '^[-+](func Test|// Test|// --- Test)')"; printf '[%s]\n' "$changed"
```

Expected: `rc=0`, then the counts `9`, `8` and `5`, which total 22. The last line prints `[]`: no changed line other than test names and comments.

- [ ] **Step 2: Retitle the existing wrapper's header**

Rewrite the topic clause of the header in `tests/test_go_integration_app_cleanup.sh` to describe what remains. Keep the change-0333 attribution and add the split. For example: `(change 0333; stacked-change and leftover tests split out by change 0599): the finalize cleanup real-repository tests (branch deletion, injected probe errors, foreign trees untouched, only-after-final, retryable, killed retention, workspace remnant and blocked path, PR-backlink retry), behind the integration build tag, prefix ^TestIntegrationFinalizeCleanup. Siblings: tests/test_go_integration_app_stackcleanup.sh and tests/test_go_integration_app_leftovercleanup.sh.` Leave every non-comment line unchanged.

- [ ] **Step 3: Measure each wrapper solo**

First confirm no other suite is running: `pgrep -fl 'docket development test'` prints nothing. Then run this for each of the three wrappers, one at a time:

```bash
uptime; /usr/bin/time -p bash tests/test_go_integration_app_<name>.sh >/dev/null; echo rc=$?; uptime
```

Expected: `rc=0` for each. Record `real` seconds and both load averages (1-minute figure) per wrapper. If the 1-minute load is above 4, wait until it settles and re-measure. Use one reading per wrapper. Use the second only when the first was taken under load above 4.

- [ ] **Step 4: Size the rows**

For each wrapper, set its row to `max(10, ceil5(real) + 5)`. A reading of 29.1s gives 35, and 23.4s gives 30. Edit only the seconds column of the three cleanup-family rows.

If a computed row would be above 40, meaning a reading above 35.0s, rebalance. Move the over shard's fastest tests to whichever other shard has the most room under 35s, and rename them to that shard's prefix. Get per-test times from `go test -tags integration -count=1 -json -run '^<Prefix>' ./internal/app/`, using each test's `pass` event `Elapsed`. Move the fewest tests that bring the shard under 35s. Then update the rename map in the commit body, re-run Step 1 (adjusting the expected counts) and the contract, and re-measure both affected wrappers. Never set a row above 40.

- [ ] **Step 5: Verify**

Run:
- `go test -count=1 ./internal/repoguard/` → PASS
- `bash tests/test_go_integration_contract.sh; echo rc=$?` → `rc=0`

- [ ] **Step 6: Commit**

```bash
git add tests/test_go_integration_app_cleanup.sh tests/runtime-budgets.tsv
git commit -m "test(integration): size the three cleanup shard rows from solo readings (change 0599)"
```

The body must carry, for each wrapper: the declared test count, the solo `real` seconds, the load average before and after, the row, the remaining margin to the row (`row − real`), and the remaining margin to the confirmed-breach line (`row × 3/2 − real`). Give both margins as numbers. Also give the CPU count from `sysctl -n hw.ncpu`. These readings go into the results file for acceptance item 3.

## Build gate (run by docket-build, not a task)

The gate runs the whole suite through `build.test_command` (`go run ./cmd/docket development test`), entered from this worktree. It must pass, with the integration contract unmodified and `TestRuntimeBudgetsCorrespondence` green. Read the budget report even on a green run. The run must print no `SERIAL CONFIRMED OVER BUDGET:` line for any of the three cleanup-family wrappers (acceptance 4). Record any `BUDGET WATCH:` or `PARALLEL-SENSITIVE:` line for them as a screening note.
