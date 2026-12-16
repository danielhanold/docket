<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0595 — Rename the learnings ledger to docket memory](../changes/archive/2026-12-16-0595-rename-the-learnings-ledger-to-docket-memory.md)**
<!-- docket:backlink:end -->

# Results: Rename the learnings ledger to docket memory

**Human action:** Yes. Right after merging and rebuilding the binary, move the `learnings/` directory to `memory/` on the `docket` branch. Until you do, docket memory reads as empty.

## Outcome

The learnings ledger is now called docket memory, and one item in it is a memory. These were renamed:

- the CLI group, now `docket memory record|update`
- the operation ids, now `memory.record|update`
- every wire value, validation code, refusal reason, Go identifier, test name, skill, agent, cursor rule, living doc and guard binding
- the store directory, which docket now reads from `<changes_dir>/memory/`

`memory.enabled` replaces `learnings.enabled`. `learnings.enabled` and `learnings.cap` are now decode-only obsolete tombstones: each one warns and names its successor, if it has one, and docket ignores its value. ADR-0166 narrows ADR-0129 Decision 9 to allow this kind of rename. The old operation ids and CLI spellings (`learning.record`, `learning.update`, `learning record`, `learning update`, `docket learning`) now have rows in the retired-vocabulary seal, and each row was mutation-tested.

## Human actions and testing

### Important: move the memory directory on the metadata branch

- **Why:** the feature branch never touches metadata. The new binary reads `docs/changes/memory/`, and today the memories are in `docs/changes/learnings/`. Until they move, `docket status` counts zero memories and plan-time and review-time memory reads find nothing.
- **When:** right after the PR merges and the `docket` binary is rebuilt from `main`. Do it in every repository whose `docket` branch has a `learnings/` directory.
- **Prerequisites:** the metadata worktree is clean and in sync (`git -C /Users/homer/dev/docket/.docket status` shows nothing to commit).
- **Steps:**
  ```
  git -C /Users/homer/dev/docket/.docket mv docs/changes/learnings docs/changes/memory
  git -C /Users/homer/dev/docket/.docket rm docs/changes/LEARNINGS.md
  git -C /Users/homer/dev/docket/.docket commit -m "docket: rename learnings to memory"
  git -C /Users/homer/dev/docket/.docket push
  ```
- **Expected result:** `docket status` reports `records: … memories` with a count of about 115, not 0.
- **If skipped:** nothing breaks, but docket memory stays empty, and future `memory.record` writes go to a new `memory/` directory alongside the old memories.

### Optional: check the tombstone warning

- Put `learnings: {enabled: false}` in `/Users/homer/dev/docket/.docket.local.yml` and run `docket diagnostic config` (or `docket config`). You should see an obsolete-setting warning telling you to rename the key to `memory.enabled`, and `memory.enabled` should still resolve to `true`. Remove the line afterwards.

## Verification performed

- I ran the full suite (`go run ./cmd/docket development test`) through the gate driver twice. It passed both times: once at the build head 532b6c8e and once at the post-fix head fc051e25.
- I read the budget report from the first gate run. `tests/test_go_integration_app_cleanup.sh` printed "SERIAL CONFIRMED OVER BUDGET" (82s solo against a 60s threshold). This change does not touch the cleanup tests. Two other files printed BUDGET WATCH lines (streak 1/5). The second run's logs carried no budget lines.
- The deep review tier (docket-review-deep) reviewed the branch and returned 5 minor findings. Four were fixed in fc051e25. The fifth, an accidental partial commit, was left in place; see below.
- Workers mutation-tested the tombstones, the rebound prose guards, the directory classifiers and the new seal rows. Each mutation turned its test red, and the test went green again after the restore.

## Known issues and follow-ups

- **Accidental partial commit 216305529.** The Task 1 worker made an extra commit that contains only the `git mv` of `references/learnings.md`. It uses the same subject as e4e4ffe0, and the suite fails at that commit. A rebase merge would put a red commit on `main` and break bisect. Workaround: squash-merge this PR, or fold 216305529 into e4e4ffe0 before a rebase merge. Confirmed. Next action: choose the merge style at merge time.
- **TestCapabilitySurface flags "docket memory <word>" in prose.** `memory` is now a catalog command family, so in skills, agents, cursor rules and `AGENTS.md` any phrase like "docket memory index" reads to the guard as a hard-coded CLI call. Sixteen phrases were reworded to get around it ("docket memory's index"), and future authors will hit the same failure. It is a confirmed false positive, but it only makes the wording a little clumsy. Suggested next action: limit the guard's third token to the family's catalog verbs. That loosens a guard, so a human should decide. No existing change fits (checked 21).
- **Over-budget cleanup test.** `tests/test_go_integration_app_cleanup.sh` took 82s solo against its 60s threshold. This change did not cause it. Suggested next action: look into the test's runtime. No existing change fits (checked 21).
