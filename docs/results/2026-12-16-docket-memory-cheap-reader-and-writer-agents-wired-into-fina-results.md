<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0597 — Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next, and grooming](../changes/archive/2026-12-17-0597-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md)**
<!-- docket:backlink:end -->

# Results: Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next, and grooming

**Human action:** One optional check. No code or design question is open.

## Outcome

Docket memory is written automatically again and is cheaper to read. Two new skill-less agents, `docket-memory-reader` and `docket-memory-writer`, are pinned on every harness to the same cheap model used for `docket-status`. The writer runs after a fresh finalize closeout and after a `change.kill` applied by a docket agent. It proposes memories as JSON, and the parent submits them through `memory.record` / `memory.update`. The reader runs once per piece of work: implement-next before planning (its digest is reused at review), and groom-next and auto-groom before brainstorming. No expensive agent reads the memory store directly any more. All memory work is best-effort: a failure costs one report line and never changes how a run ends. ADR-0167 supersedes ADR-0005's close-out-only harvest, and the config notice that said harvest was deferred is gone.

## Human actions and testing

- **Optional: watch one real harvest after merge.** Prerequisites: this PR merged, the binary rebuilt (`development.install`), and a new Claude session started so the two new agents register. Steps: finalize any small implemented change with `docket-finalize-change`. Expected: the finalize report has one memory line, either the memories recorded (new files under `docs/changes/memory/` on the `docket` branch, plus a regenerated `memory/README.md`) or "no memory proposed". A failure appears as one report line, and the change still reaches `done`. Cleanup: none. A memory you don't want can be removed by hand on the `docket` branch.

## Verification performed

- The full suite (`go run ./cmd/docket development test`) passed at the final head `03c8d489e`. The Step 5 build gate had also passed at `dccdc020a`.
- A deep-tier review ran and returned 9 findings (3 important, 6 minor). All 9 were fixed in-branch (`05342c85d`, `e245b0f50`, `7553fd15c`, `03c8d489e`).
- Only the generated-surface and contract tests cover the agent wiring. No test runs the reader or writer agent against a live model.

## Known issues and follow-ups

- **Some closeouts are never harvested (by design, confirmed).** A PR merged by hand and closed by the sweep, a kill typed in a shell, a results-artifact change completed through `change.complete`, and a finalize run that crashes before the harvest all record no memory. The impact is that lessons from those changes are lost unless someone records them by hand with `memory.record`. This is in the change's stated scope limits. No action is needed unless the gap proves costly.
