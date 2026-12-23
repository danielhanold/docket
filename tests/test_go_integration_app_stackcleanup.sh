#!/usr/bin/env bash
# docket-suite: go
# tests/test_go_integration_app_stackcleanup.sh — Go integration shard (change 0599;
# split out of tests/test_go_integration_app_cleanup.sh): the finalize cleanup
# stacked-change real-repository tests (carried children at two and three levels,
# fail-closed, moved branch, open stacked PR, carried-descendant backlink retry,
# stacked retention, child remote-branch identity), behind the `integration` build
# tag, prefix ^TestIntegrationFinalizeStackCleanup. Declarations only — execution
# and inspection live in tests/lib/go-integration-shard.sh; the completeness
# contract is tests/test_go_integration_contract.sh.
set -uo pipefail
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$REPO" || exit 1
fail=0
assert(){ if eval "$2"; then printf 'ok - %s\n' "$1"; else printf 'NOT OK - %s\n' "$1"; fail=1; fi; }

SHARD_PKG="./internal/app"
SHARD_PREFIX="TestIntegrationFinalizeStackCleanup"
SHARD_MODE="normal"

. "$REPO/tests/lib/go-integration-shard.sh"
shard_inspect_maybe
run_integration_shard
exit "$fail"
