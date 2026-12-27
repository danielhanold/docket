<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0600 — Run the release-candidate workflow only on PRs that touch packaging or installation](../../changes/active/0600-run-the-release-candidate-workflow-only-on-prs-that-touch-pa.md)**
<!-- docket:backlink:end -->

# Run the release-candidate workflow only on PRs that touch packaging or installation

## Intent

The `release-candidate` workflow uses GitHub's shared Apple silicon Macs twice per run: once for `source-gate` and once for the darwin/arm64 smoke test. When none is free, the job gives up and a healthy PR goes red. The current filter matched 65 of the last 70 merged PRs (measured 2026-12-23), and most of those runs repeat the full suite docket's local gate had already run.

Start the workflow only for PRs that change packaging or the installer, and by hand before every release. Because PR runs become rare, make the manual run complete: it must include the upgrade test, which today runs only on PRs.

## Current behavior

- `.github/workflows/release-candidate.yml` is the repository's only workflow. Its `pull_request.paths` covers all of `cmd/`, `internal/`, `skills/`, `agents/`, `scripts/` and `tests/`, plus `go.mod`, `go.sum`, `install.sh`, `.docket.yml` and the workflow file.
- `main` has no required status checks, so a PR that does not start the workflow can still merge.
- The base candidate is built, uploaded, downloaded and passed to `scripts/release-smoke.sh` only when `github.event_name == 'pull_request'`. Without it the smoke script skips block G, the upgrade test. Manual runs therefore never test an upgrade.
- The base candidate comes from the same commit as the head, stamped with a different version. It does not depend on a PR's base branch, so it can be built on a manual run too.

## Design

### 1. Pull-request paths

Replace `on.pull_request.paths` with exactly:

```yaml
- 'cmd/releasepkg/**'
- 'internal/release/**'
- 'internal/install/**'
- 'internal/app/install*.go'
- 'install.sh'
- 'scripts/release-smoke.sh'
- 'go.mod'
- 'go.sum'
- '.github/workflows/release-candidate.yml'
```

A comment above the list says what it is for: packaging and installer files only, with the local gate covering everything else.

`tests/**` and `.docket.yml` were added on purpose by change 361, so that a change to the suite or its command was proven on GitHub. That is reversed here: the build and finalize gates run the same suite locally.

`internal/cli/install.go` is left out deliberately. It also holds the per-command list of which commands need installed assets, so almost every new command touches it.

### 2. Upgrade test on manual runs

Remove the PR-only conditions, so both triggers take the same path:

- `package`: always resolve and validate `base_version`; always build and upload `candidate-base`.
- `smoke`: always download `candidate-base` and always pass `--base-bundle` and `--base-version`.

Update the header and step names that say "PR only". The `summary` job already records `base_version` and needs no change. `workflow_dispatch` and its `ref` and `version` inputs stay as they are. The head candidate, which is what a release publishes, is built exactly as before.

### 3. Stale comments

Two workflow comments and one entry in `scripts/release-smoke.md` cite `tests/test_release_package.sh`, which was deleted. Remove those citations. Keep the rules the comments state (pinned action SHAs, read-only permissions) without claiming a test enforces them. Do not recreate the test.

## Approaches considered

Matches are out of the last 70 merged PRs.

- **Packaging files only (5).** Misses real installer changes, such as the PR that added Claude Code allow rules.
- **Packaging and installer files (10). Chosen.**
- **Everything an install writes (26).** Adds agent-file generation, asset embedding and `internal/cli/install.go`; mostly noise.

**Accepted gap:** a PR that changes only agent-file generation (`internal/harness`), embedded assets, or `internal/cli/install.go` does not start the workflow. The local suite and the manual pre-release run cover it.

## Non-goals

- Retrying when GitHub has no Mac available.
- Changing runners, moving the suite to Linux, or changing what `source-gate` runs.
- Adding a test that pins the path list; it would only restate the list.

## Verification

- The full local suite passes, and the workflow file parses as valid YAML.
- No `github.event_name == 'pull_request'` condition remains in the workflow.
- This change's own PR edits the workflow file, so it must start the workflow, and every job must pass.
- How GitHub applies the filter and the manual trigger cannot be proven locally. List both as human checks in the results file:
  1. After merge, a PR touching none of the listed files does not start the workflow.
  2. After merge, a manual run on `main` passes all four smoke tests, and each smoke log shows `block G: upgrade`.
