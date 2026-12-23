---
slug: enumerated-floor
hook: "Every hand-written enumeration is a floor, not the set — derive the sites from a whole-repo grep, then treat that grep as a floor too."
topics: [process, inventory, review]
changes: [14, 32, 42, 52, 54, 56, 64, 67, 71, 74, 78, 84, 96, 98, 99, 167, 184, 255, 244, 208, 324, 593]
created: 2026-06-12
updated: '2026-12-23'
promotion_state: promoted
promoted_to: AGENTS.md
---

## Apply
Never hand-list the sites of a literal, a count, or an operation you are gating — derive them
from a grep of the WHOLE repo (case-INSENSITIVE, every file type, never `--include="*.sh"`; the
variable is uppercase in prose and lowercase in YAML), then sort them into prose vs executable,
because only the executable ones can violate a gate. But treat even that grep as a floor: when a
change NARROWS an exception, the sites that matter assert the OLD exception was the only one, and
that shape carries none of your keywords — only a semantic whole-branch read finds it, so budget for
one. Let reconcile pin the inventory before the build, and never let a reconcile grep OVERRIDE a spec
that named a site — re-read the file. Guard the list's completeness with a structural sentinel —
whose corpus is itself an enumeration, so derive that too. Name every dimension you need audited as
an explicit goal. And run the WHOLE suite at the merge/build gate, never only the tests the spec
enumerated.

## War story

- 2026-08-05 (#78, PR #89 — merged) — **A prose warning about staleness is not a guard; the
  glob-derived assertion is.** The codex validation runbook hand-listed docket's "nine agents" in
  two places — a `.docket.local.yml` pin block and an enumerated built-in set. Sitting unmerged for
  three weeks, the roster grew to sixteen (four `docket-build-*` workers, three `docket-review-*`
  rungs), and the rebase at finalize turned both hand-lists stale at once. What makes this instance
  worth recording is that **the doc predicted its own decay in prose**: Phase 1 step 6 told the
  operator "Don't trust that printed list as a ceiling — the set grows; … If the set has grown, add
  the new keys to step 4's pin." That warning changed nothing, because no reader ever executed the
  runbook. What actually caught it was the branch's own structural guard deriving the roster from
  `ls agents/docket-*.md` and diffing against the doc — two assertions, both red, naming all seven
  missing agents exactly. So: an enumeration that KNOWS it is a floor is still a floor. Only a
  derived assertion converts that knowledge into an error. The corollary for long-lived branches is
  sharper still — a hand-list decays against `main` while the branch sits idle, so the merge gate's
  post-rebase full-suite run is what surfaces it, which is a second reason never to narrow that run
  to the tests a spec enumerated.

- 2026-06-12 → 2026-07-16 (#14 PR #10; #32 PR #43; #42 PR #52; #56 PR #68; #64 PR #75; #52 PR #61;
  #54 PR #66; #71 PR #81; #74 PR #82; #84 PR #90; #67 PR #91 — merged, one enumerated-floor family) — **Every
  hand-written enumeration is a floor, not the set** — of sites, of audit dimensions, of tests — and
  the miss always lands in the surface that mattered most.
  (a) **Sites.** A hand-listed "everywhere X appears" undercounted again and again: 4 test assertions
  still hardcoding old model aliases plus two un-named id-read sites; a 9th generated wrapper leaving
  the convention's "eight wrappers" line, one `test_finalize_gate` assertion and seven
  `test_sync_agents` assertions stale at once; an earlier skill leaving "six skills" in README and the
  convention; and 0064's gating knob listing every *prose* site while missing `scripts/docket-status.sh`,
  the one **executable** invocation, in the headless merge sweep — precisely the agent the gate exists
  to serve. The same undercount hits a sentinel's own CORPUS: #71's structural sentinel scanned a file
  set that omitted `skills/docket-convention/github-board-mirror.md` — the one reference doc *about*
  board surfaces (widened in review to `skills/*/*.md` + `skills/*/references/*.md`). #67 hit the same
  shape **three times in one plan**, which is the useful part — the miss is not rare, it is the
  default: the plan listed **3** learnings-reader sites and a whole-repo grep found **5**
  (`docket-auto-groom` and `docket-brainstorm` would have been left silently reading a ledger that had
  become a pointer stub — a dead read, shipped green); it listed **12** finding families for the
  migration where the real derivation found **14**; and it listed **no** co-located script contracts
  when **three** (`docket-config.md`, `docket.md`, `docket-status.md`) were stale and needed fixing.
  A plan's enumeration is a floor even when the plan is fresh, specific, and written by someone who
  just read the code.
  (b) **The grep that derives the inventory is itself a floor.** #84 inverted 0064's shape: its four
  EXECUTABLE default sites were derived by whole-repo grep and held exactly, while ~10 PROSE sites
  went unfixed — because the inventory grep used `--include="*.sh"` for the `TERMINAL_PUBLISH:-`
  pattern and a case-sensitive lowercase `terminal_publish` for `.md` files, so an uppercase
  `${TERMINAL_PUBLISH:-true}` quoted inside `scripts/docket-status.md` fell through both filters.
  Reconcile then "cleared" that file on the strength of the bad grep, overriding a spec that had
  correctly listed it. Worse, the dominant defect shape was keyword-INVISIBLE: prose naming `main`-mode
  as the **sole** no-op exception to publishing — exhaustive and true *before* the change, exactly half
  the gate after it — carries neither "default" nor "true", so every keyword search was structurally
  blind to it. Nine live sites had it, including one *instruction* (`docket-convention/SKILL.md`) that
  would have made a parent agent read a healthy opted-out run as a failure. Found only by the final
  whole-branch semantic read.
  (c) **Audit dimensions.** A goal-scoped rewrite only examines the dimensions in its goal set; anything
  outside it passes unaudited even when every claim it makes is TRUE — a README rewrite audited hard
  against its three named goals shipped clean yet stayed Claude-centric for a tool that first-classes
  three harnesses; the owner caught it at the merge gate.
  (d) **Tests.** A behavior-neutral slim passed its own goal-scoped review, yet finalize's FULL suite
  caught a regression its 7 enumerated sentinels missed. #74 re-hit it from the other direction: its
  edits reddened a *pre-existing* sentinel in a file its plan never enumerated, in a change whose
  subject was a different file entirely. The blast radius of retiring a string is every guard keyed on
  that string, repo-wide.
- 2026-07-19 (#96, PR #102) — **A PLAN's self-review is an enumeration, and it dropped a spec
  deliverable.** The plan's *Self-review notes* §"Spec coverage" walked the spec's numbered sections
  §1–§4 and pronounced coverage complete — but the spec also carried an unnumbered `## Expected ADR`
  section requiring an ADR, which no task produced. The numbering was the enumeration, and everything
  outside it was structurally invisible: coverage-check a plan against **every section of its spec**,
  not only the ones that happen to be numbered. Caught by the whole-branch review, not by the plan
  that reviewed itself. (e) **A floor doing double duty stops being a floor.** The same change's
  `checked >= 5` assert was written as a vacuity floor but was accidentally also the only detector of
  a spelling-keyed discovery bypass (see [[guards-are-code]]). Once the spelling half was fixed
  properly, the floor went back to being a floor — and must now track the real site count to stay
  meaningful, since a stale floor silently under-protects the moment a legitimate site is added.
- 2026-07-19 (#98, PR #106) — **A prose COUNT of a script's checks is an enumeration nothing tests,
  so it drifts silently and compounds.** Adding the `stale-finalize-blocked` check to
  `scripts/board-checks.sh` left `skills/docket-status/SKILL.md` still saying "Five mechanical …
  checks" and listing five — a count that was *already* stale by two (`merged-orphan`,
  `unknown-commit-ref` were never reflected) and is now stale by three. The drift survived because
  the count lives in a *different* file from the script, in prose, with no sentinel keyed on it:
  every reader of the skill trusts a number that no build gate has ever checked. When a change adds
  a member to a set, grep the whole repo for the set's CARDINALITY ("five", "5", "N checks"), not
  only for the members' names — a stale count carries none of the new member's keywords. Caught only
  because the whole-branch review read the neighboring skill file; filed as a follow-up rather than
  fixed in-change (out of the change's file set).
- 2026-07-19 (#99, PR #107) — **When a roster goes stale three times inside one change, stop
  resting the claim on the roster.** The stub's premise counted **two** readers of
  `## Finalize blocked`; the reconcile pass found change 0098 had added a **third** the same day
  the spec was authored; the whole-branch review found a **fourth** (`scripts/github-mirror.sh:141`,
  live since 0097) — and that fourth was the *strongest evidence for the change's own thesis*,
  being the only reader that scans `archive/` at all. Three counts across one change's lifetime,
  each derived carefully, each already stale. The remedy here was not a better grep: the shipped
  text asserts the **scoping property** ("every reader is scoped to a pre-`done` change") and marks
  the parenthetical roster `today:`, so a fifth reader added tomorrow makes the prose incomplete
  rather than **false**. When an enumeration keeps drifting under you, ask whether the claim needs
  the enumeration at all — a stated invariant with an explicitly-dated example list degrades
  gracefully where a bare count degrades into a lie.
- 2026-07-30 (#167, PR #139) — The rule re-confirmed at its plainest, this time against a *plan*.
  The build-profile roster moved 9 → 12; the plan named **five** surfaces carrying the count and a
  whole-repo grep found **four more** (`test_sync_agents.sh`'s second assert, `test_sync_agents_cursor.sh`,
  `test_sync_agents_codex.sh`, and a prose comment in `test_docket_example_yml.sh`). A plan's
  enumeration of sites is a floor exactly as a change file's is — being written by the pass that
  greps does not exempt it. Second-order: one README site the report claimed to have edited had not
  been edited, caught only because the reviewer re-read the file rather than trusting the report
  ([[verify-the-claim]]).
- 2026-08-01 (#184, PR #147) — **The whole-tree guard paid for itself on its first run.** Renaming
  the build profiles shipped a repo-wide retirement guard forbidding the old names anywhere in the
  tree, alongside the usual per-file asserts. Its first execution caught a surface every per-file
  assert had missed — a `build-premium` reference surviving in `tests/test_docket_example_yml.sh`'s
  anchor-rationale comment. That is the case for the whole-tree form stated as cheaply as it gets:
  no per-file assert can see a surface nobody thought to list. The guard's polarity is the load-
  bearing detail — it forbids the OLD names rather than confirming the new ones ([[assert-detects-removal-not-replacement]]).
- 2026-08-08 (#255, PR #182) — **The inventory was complete for every site that LOOKED like the
  pattern.** The spec enumerated the two validators needing ADR-0065's quote leg (`hd_validate`,
  `validate_user_agent_values`), both recognizable as a `field`/`field_raw` reader pair. A third
  existed: `validate_harness_defaults` in `sync-agents.sh`, which short-circuits to `hd_validate`
  only on Bash < 4 — so on Bash 4+ (the default, and both call sites) a single awk program inlining
  both readings runs instead, carrying the same whitespace-only `consumed != raw` test. It was the
  site that mattered most: a quoted pin passed and shipped on the **primary execution path** with
  the entire suite green. Nothing keyword-searchable distinguished it, because it has no
  `field`/`field_raw` functions to grep for — only a semantic whole-branch read found it. The
  durable form of the fix was not a better grep but ADR-0076: state the rule so it binds by **role**
  (any code judging whether a config value is consumable) rather than by reader **shape**, the same
  move #99 made when it replaced a drifting roster with a scoping property.
- 2026-08-08 (#244, PR #184) — **The spec's census had drifted before the build started.** Roughly
  a third of the call sites it enumerated were already migrated by intervening changes
  (`board-checks.sh`'s archive leg, `docket-status.sh:636/641`, `github-mirror.sh` and
  `render-board.sh` type reads, all of `render-artifact-backlink.sh`), and one consumer was absent
  from the census entirely — `scripts/verify-run.sh` — which already read `status`/`pr`/`branch`/
  `claimed_at` correctly without ever having been told the rule. Reconcile re-took the census
  rather than inheriting it. The durable fix was to stop shipping the enumeration as data: the
  census guard now **parses the guaranteed sets out of the library header's own sentence** instead
  of restating them, so the guard cannot drift from the rule it guards. The one enumeration that
  survives — the (script, file-argument) corpus map — is a known floor, and its logged follow-up is
  to derive the corpus from the walker's directory literal instead.
- 2026-08-11 (#208, PR #195) — **A whole POPULATION of the surface, not a stray site.** The plan
  hand-counted "three skill sites" carrying dispatch prose for the new `worktree-scope:` fact and
  built the change around that number. A whole-repo grep found a **fourth population**:
  `cursor-rules/dispatch/`, a per-harness rendering of the same dispatch prose that carries none of
  the skill directory's path shape, so every inventory rooted at `skills/` was structurally blind to
  it. The distinguishing detail against the rest of this family is the *unit* of the miss — the
  earlier entries missed individual sites inside a surface the enumerator was already looking at;
  here an entire parallel surface was outside the search root. When a repo renders one source of
  prose into multiple harness-specific trees, the grep must be rooted at the repo, not at the tree
  you happen to be editing — which is exactly what the promoted rule says, and exactly what a
  hand-count skips past. Filed as a direct instance rather than a new lesson: the rule was already
  in `CLAUDE.md`, promoted, and it still lost to a number written into a plan.
- 2026-08-15 (#324, PR #209 — merged) — **A NEGATIVE scope claim is an enumeration too.** The spec
  and plan both asserted the change "touches no Go source," and that sentence functioned exactly
  like a hand-list: it named the set of languages in play by naming what was excluded, and nothing
  had derived it. It was false. Registering the seventeenth shipped agent reconciles the Go built-in
  agent registry (`defaults.go`) and its frozen parity fixture, so the change necessarily reached
  into Go — plus four harness golden refreezes, a new sparse `testdata/repositories/v0.9.3/` frozen
  tree, and an embedded-asset regen. The miss was caught by a human before the build rather than by
  a guard, and folded into 0324 as an extra task. What this entry adds to the family: the existing
  rule tells you to derive a list of *sites you will touch*, and a negative claim slips past it
  because it looks like a boundary rather than a list — but "no X is involved" is refuted by exactly
  the same whole-repo grep that would have built the positive list, run for X. Treat every
  scope-narrowing sentence in a spec as an enumeration awaiting its grep, and note that the shape is
  most dangerous where a repo spans languages: a roster expressed in YAML in one tree and compiled
  into a registry in another has no textual overlap for a same-language search to find.
- 2026-12-23 — #593: The spec hand-listed the install-page sites for a wording change and named only the fork-frontmatter sentence in docs/install/models-and-effort.md, missing the same skill's sentence in that page's opening paragraph. The builder's own search of pages naming docket-update-ticket also reported nothing else, so the miss got through the build; the human caught it after the build and asked for a follow-up commit on PR #463, which the lean review never read.
