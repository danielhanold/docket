---
name: docket-convention
description: Use when any docket skill runs — docket-new-change, docket-groom-next, docket-implement-next, docket-status, docket-finalize-change, and docket-adr load this first (their blocking startup check) — or when you need to understand how docket tracks work. The shared contract — .docket.yml configuration, directory layout, the change manifest and lifecycle, ADR format, build-readiness and selection, the bootstrap guard, and the branch model. Pure reference — defines the convention; performs no reads, writes, or git operations.
---

# docket-convention — the shared contract (pure reference)

This skill defines the docket convention and does nothing else: no procedure, no reads or writes, no git.

## Convention

docket tracks planned work as **changes** — one markdown file each, roughly one PR — and records architecture decisions as **ADRs**. This skill is the single source of the convention; the operating skills load it in their blocking startup check, use its vocabulary, and never restate it.

### Configuration — `.docket.yml` (optional, committed to the default branch)

Read at startup by every docket skill. Absent ⇒ all defaults. It is **committed** (never gitignored), because it governs cross-agent coordination and must be identical for every clone, agent, and device.

```yaml
# .docket.yml — committed to the default branch; every key is optional
integration_branch: auto     # auto (origin's HEAD branch) | main | develop — where code lands
changes_dir: docs/changes
adrs_dir: docs/adrs
results_dir: docs/results
change_types: [chore, docs, feat, fix, refactor, perf]  # a higher layer replaces this list
board_surfaces: [inline]     # inline (BOARD.md); [] = no board
build:                       # the build role's own gate
  gate: local                # local | off
  test_command: ""           # "" = unconfigured; `docket repository configure-tests`
  max_attempts: 4
finalize:                    # rebase onto the base and re-test before merge
  gate: local                # local | off
  test_command: ""
  require_pr_approval: false
  resolver_max_attempts: 10
  repair_max_attempts: 6
run:
  max_attempts: 2
review:
  min_fix_severity: minor
  max_fix_tasks: 10
memory:
  enabled: true              # false = read/write gate, never a purge
gate_observation_budget: 30  # minutes; enforced by the gate driver
agent_harnesses: [claude]    # no default; absent = install writes no repository dispatch surface
```

The board's presentation is configurable too: `board.section_order` (a permutation of the board sections) and, per section, `board.sorting.<section>.by` (`id` | `updated` | `created`) and `board.sorting.<section>.direction` (`asc` | `desc`) — all optional.

Every operation reads the committed `.docket.yml` from the fetched tip of origin's default branch, never the working tree, so an unpushed edit has no effect; `.docket.local.yml` and the global `${XDG_CONFIG_HOME:-~/.config}/docket/config.yml` are read from disk. The repository setup operations (`repository.prepare`, `repository.init`, `repository.check`, `repository.migrate`, `repository.repair`) instead resolve every layer from the primary worktree's files on disk. `integration_branch` resolves where code lands: `auto` (the default) resolves origin's HEAD branch, and an unresolvable remote HEAD is an error, not a fallback to `main`; an explicit value is used verbatim. A genuinely absent file ⇒ defaults apply.

**Config layers.** Two more optional layers: a **user-level** `${XDG_CONFIG_HOME:-~/.config}/docket/config.yml` (every repo on this machine) and a **machine-local** `<repo>/.docket.local.yml` (gitignored; this repo, this machine only). Every key resolves **per-field**: **repo-local > repo-committed > global > built-in**. Agent model/effort pins (`agents.<harness>.<agent>.model|effort`) are honoured **from the global config only**; an agent pin in `.docket.yml` or `.docket.local.yml` blocks writes. Any explicit role-skill value blocks writes — the workflow role skills are fixed (see *Skill layer*). **Shared-setting guard:** the repository-identity keys (`integration_branch`, `changes_dir`, `adrs_dir`, `results_dir`) are per-repo-only — set in either machine-scoped file they are warned-and-ignored, never honored, never fatal (ADR-0019). An unknown key is an error on every read except the `install` operation, which downgrades it to a warning. The per-key classification and the malformed-file postures are authoritative in docket's config schema and discoverable via the `diagnostic.config` / schema operations — not restated here.

This resolution — read configuration, apply defaults, resolve `integration_branch` — runs inside the **`repository.prepare`** operation (the *startup check*), which returns the resolved values in its typed context.

**Reaching docket's operations.** Maintained skills reach every docket operation through the native `docket` binary on `PATH`, but never by hard-coding its argv: each skill resolves the executable spelling from the capability catalog (`docket capabilities --json` — the one spelling this convention permits a skill to hard-code) and constructs the invocation from the entry for the semantic operation it names (`repository.prepare`, `maintenance.sweep`, `status`, `change.*`, `context.*`, `adr.*`, …) — never a shell facade, and never a `DOCKET_*` transport variable resolved into a command. An operation's **request/result payload shape** resolves the same way — per-operation, from the catalog-resolved **`schema`** operation, validated fail-closed as the capability bootstrap is (refuse `protocol_version` ≠ 1 or an unsupported `schema_version`, a malformed envelope, or an id the surface does not carry) — building the body from the descriptor's real JSON keys, required markers, and named vocabularies, **never** from `--help`, `strings`, the source tree, or a probe. The two bootstrap remedies a **human** types — `docket repository migrate` and `docket repository init` — are the deliberate exception: they run before any catalog exists to resolve against, are human-initiated, and are never an agent runtime invocation. If the `docket` binary is missing from `PATH`, the install is broken — stop and fix it, never silently degrade to hand-worked operations. Every env var docket introduces is **DOCKET_-namespaced**.

**`board_surfaces` — the board as 0..n derived views.** The board is a *derived view* over the change files; `board_surfaces` lists which surfaces to render. `inline` (the committed, offline-safe `BOARD.md`) is the one supported surface; default `[inline]`. **`[]` disables the board entirely** — the change files plus git history remain fully authoritative. An unknown token is warned-and-ignored (a typo must never abort a build).

**`finalize` — the finalize gate.** `finalize.gate` governs `docket-finalize-change`'s
merge step — rebase onto `origin/<integration_branch>`, re-validate, merge only if green: `local`
(default) runs the repo's suite locally; **`off`** merges trusting the PR's own CI.
**Finalize-only** — the `docket-status` sweep never merges. The gate flow and its agents live in
`docket-finalize-change`.

### Startup check (every operating skill)

Every operating skill starts identically; skill bodies compress to a pointer here plus one line naming where their writes land.

1. Load this convention (blocking).
2. **Capability bootstrap.** If the current agent context does not already carry a validated capability catalog, run `docket capabilities --json` **as its own Bash call** — the one executable docket CLI spelling this convention permits skills to hard-code — and validate the response **fail-closed before any other docket invocation**:
   - the `capabilities` verb is unknown to the binary → the installed binary predates the capability contract: **stop** and instruct the human to update or reinstall Docket. Never fall back to `--help`, guessed verbs, or probe invocations.
   - **refuse** (stop and surface the diagnostic) on any of: `protocol_version` ≠ 1 or an unsupported `capability_version`; a malformed envelope; duplicate `id`s; an effect outside the allowed values (`read` | `local-write` | `metadata-write` | `external-write` | `process-control`); an entry with a missing/empty `argv`; an absent or empty `commands` array.
   - a validated catalog **may be reused** by later skills in the **same** agent context; a **separately dispatched** agent fetches its own. No cache file, no repository metadata, no environment transport.
3. **Prepare.** Resolve the `repository.prepare` entry from the catalog and run its argv with `--repo-dir <dir> --json` **as its own Bash call** — never compounded with other commands — then validate the protocol-v1 envelope and carry its typed context values forward as literals in later commands (no `eval`, no `source`). `repository.prepare` resolves config, enforces the bootstrap guard **fail-closed**, and ensures + syncs the metadata working tree (the persistent metadata worktree, parked on the metadata branch, shared hooks disabled), returning a **closed typed context** (repo root, origin, the default/integration/metadata branches with pinned revisions, the metadata worktree path `metadata_worktree_path`, the metadata remote `metadata_remote` and its remote-tracking ref `metadata_tracking_ref`, the repository's `visibility` (`shared` | `private`), the changes/ADR/results dirs, the `build` configuration (`gate`, `test_command`, `max_attempts`), the finalize configuration, and the memory switch (`memory.enabled`) — no `DOCKET_*` names, no shell quoting). Its **disposition** takes the allowed values `applied` | `no-op` | `refused` | `error`: an `applied`/`no-op` carries the context; a `refused`/`error` carries a structured finding whose remedy names the exact next command instead.
4. Act on the disposition: `applied`/`no-op` → continue. A `refused` on a **legacy single-branch** layout → refuse and point the human at `docket repository migrate` (human-typed remedy, human-initiated, never an agent runtime invocation). A `refused` on a **fresh repository** (once, human-attended) → the human runs `docket repository init` (human-typed remedy), then re-run `repository.prepare`. Any other `refused`/`error` (dirty, ahead, diverged, foreign, ambiguous, or an unresolved probe) → surface the finding's remedy and stop; it is a human's to resolve.

**Mid-run posture.** Construct every subsequent docket invocation from the fetched catalog entry for the semantic operation the skill names. An operation the workflow needs that is **absent** from the catalog → the workflow's existing hard-error posture; never guess a spelling. An invocation resolved from a validated catalog that returns **unknown-command mid-run** → the binary was replaced or is inconsistent: **stop**; do not silently refetch and switch interfaces mid-workflow. An operation whose cataloged `effects` **exceed the workflow's authorized boundary** → stop with a capability-mismatch diagnostic. A `--request`/`--input` body is built from that operation's `schema` descriptor (per *Reaching docket's operations*), never guessed, probed, or read from source.

All metadata reads and writes happen in the metadata worktree (`metadata_worktree_path` in the `repository.prepare` context) on the metadata branch, pushed to the metadata remote (`metadata_remote`) immediately. Every mid-run metadata re-sync — pre-read syncs and **conflict-checked push retries alike** — is a fresh `repository.prepare` run (for a push retry: re-run `repository.prepare`, then retry the push); plain git plumbing (`git add`/`commit`/`push`, `git -C` forms) stays direct — and stages by explicit path: that tree is SHARED, so `git add -A`, `git add .`, or `commit -a` there sweeps up whatever another agent had staged at that instant, committing it under your message and pushing it. Stage by explicit path.

### Harness-native recovery after sandbox or permission denial

On host **sandbox** or **permission** denial of a required `docket` command or direct Git command, retry the **exact command** once through the host harness's native approval mechanism — no changed arguments, no broadened sandbox, no shell-level elevation (`sudo` included). If approval is unavailable or the retry fails, preserve the diagnostic and follow the caller's **existing failure posture**. Ordinary Git failures do not qualify. In the startup check, retry the outer `repository.prepare`, never an inner fetch. Normative skill prose is **harness-neutral**: never name product-specific retry syntax.

### Dispatch-capability resolution

A dispatch-dependent step — a composition dispatch, or a role skill that dispatches internally — may be declared unavailable only after the agent has, in order: (1) **resolved** a subagent-dispatch mechanism, **including searching any deferred or lazily-loaded tool surface** the harness exposes, since a partially-loaded tool set makes absence observable without anything having been resolved, and resolving from the agent's **own active, top-level tool surface** — a **nested namespace or inventory** exposed from inside another tool is **non-authoritative**, because it may omit controls that cannot be invoked from within that tool, so absence there establishes nothing; and (2) **attempted one trivial dispatch**, if resolution was inconclusive. Only a **failed attempt** or an explicit **policy denial** establishes unavailability. **The absence of a specifically-named tool never does** — the rule is stated by capability, and a tool name is a diagnostic string, **never a decision input**. A failure diagnostic MAY report what was searched for; naming it there commits docket to nothing — such a name is an observed internal, not an interface. Neither does inspecting a nested inventory, an absent spelling, or an irrelevant tool-search result — if direct dispatch is present on the active surface, call it; only that call's failure (or an explicit policy denial) is evidence.

When dispatch is genuinely unavailable the kinds are **not** equivalent, so the fallback differs by kind:

| Fallback | Dispatch | Posture |
|---|---|---|
| **`inline` — deterministic** | the `docket-status` and `docket-adr` composition dispatches | Run the same work **inline** — a **first-class equivalent path**, neither a degradation nor a warning, because the contract is git state on the metadata branch, not an in-context return. Every obligation holds unchanged: re-sync before reading, derive from fresh origin, never adopt or commit another agent's uncommitted files. |
| **`abstain` — adversarial** | the `docket-auto-groom-critic` gate | **Abstain**, per *Autonomous grooming*. Self-critique by the agent that drafted the spec is not an adversarial gate, and the abstain is a path that skill already owns. |
| **`halt` — discipline** | the **plan-writer dispatch**, the `build` role skill's required nested dispatches, the controller's own review-tier dispatch (the `docket-review` skill itself never dispatches), and the in-branch fix workers (which run the `build` role's own contract) | **`halt`** — the run stops: the change stays `in-progress` with the halt reason recorded through `change.halt`. **No new status, no new field** — the caller resumes it by id, through `change.resume-halted`. |
| **`skip` — best-effort** | the `docket-memory-reader` and `docket-memory-writer` dispatches | **Skip** the memory step with one report line, per *Docket memory*'s best-effort rule — never a halt, never inline. |

**Outside the table — `no-fallback`.** `docket-finalize-change`'s two finalize-gate dispatches — `docket-rebase-resolver` and `docket-integration-repair` — sit **outside** this table rather than in a row of it, because their contract is an **in-context report** gating the merge, not git state on the metadata branch. Neither fallback can be borrowed for them: `inline`'s first-class-equivalent path presupposes a git-state transition to reproduce, and `halt` belongs to the workflow roles, and these dispatches are not a role. When dispatch is genuinely unavailable for either — established per the resolution rule above, never from a tool name — the posture is finalize's own pre-existing **abort-and-report**: the gate stops, the PR stays open, the change stays `implemented`, and the reason is recorded through the three channels `docket-finalize-change`'s failure reference owns. **Inline substitution is forbidden** for both, and that is the point of `no-fallback` rather than a table row: reconciling the conflict, or authoring the repair, inside the very agent that would then merge that work is the same self-approval shape `abstain` exists to avoid for the critic.

The *Skill layer*'s **missing-skill rule** and `halt` are two conditions with two postures: a role skill that cannot be **invoked** is done inline by the running agent, with a prominent warning, while an invoked role skill whose required nested **dispatch** cannot run is `halt`. One symptom in the run log, two causes.

**Three-boundary separation.** A dispatch spans **three non-overlapping places**: the **workflow edge** (child, posture, payload, receipt) in the **caller skill**; the **role behavior** in `agents/docket-*.md`; the **harness launch mechanics** only in the docket binary's harness adapter and its generated surfaces. The first two stay **harness-neutral**: *dispatch the named agent*, never product syntax.

### Agent layer — model/effort-pinned subagents

Each **autonomous** docket skill can run as a model/effort-pinned **subagent** instead of inline at the session model. The autonomous skills get a wrapper — `docket-implement-next`, `docket-auto-groom`, `docket-finalize-change`, `docket-status`, `docket-adr`, `docket-build-task` (shared by its four tier agents), and `docket-review` (shared by its three tier wrappers); the two **interactive** skills (`docket-new-change`, `docket-groom-next`), `docket-export`, `docket-link-ticket`, and `docket-update-ticket` stay inline and run at the session model. `docket-convention` is not an agent — it is listed in the skills list of every wrapper except these: `docket-brainstorm-consultant` (ADR-0022), **`docket-plan-writer`**, the `docket-build-*` tier workers, the `docket-review-*` tier wrappers, `docket-memory-reader`, and `docket-memory-writer`. Of these wrapper-bearing exceptions the plan-writer performs exactly one docket metadata operation (`change.attach-plan`) and the others, the memory agents included, perform none — a boundary each worker contract's own *Scope* states normatively; the consultant wraps nothing at all (see *Composition*).

A wrapper is a thin installed file: it carries the resolved `model` and `effort`, when they resolve, and lists the skill and `docket-convention` in its skills list; the skill body stays the single source of behavior. Because a subagent cannot pause to ask a human, every autonomous wrapper carries an **abort-and-report** rule: an unmet precondition or blocking ambiguity is surfaced and stopped on — never turned into an interactive prompt. The Go install generates each wrapper from the compiled built-in model/effort table plus the global configuration's overrides, and installs it at user level, never per repository. A **directly-invoked** autonomous skill is still routed to its pinned wrapper by a harness dispatch mechanism, so the pin holds either way; mechanics live in [`references/agent-layer.md`](references/agent-layer.md).

**Composition.** `docket-implement-next` dispatches `docket-adr` (step 6) — **foreground** (per *Waiting for a dispatched agent* below), **unconditional**, and resting on **git state** on the metadata remote, re-read after a re-sync: that is the whole contract, never an in-context return. Its step-0 implementation preflight is **not a dispatch**: it runs the `maintenance.preflight` operation inline — the implementation-scope sweep (the `maintenance.sweep` behavior at `--scope implementation`, so startup still no longer implies a full historical sweep) plus a compact post-sweep read, one process, one protocol-v1 envelope keyed on its `preflight` verdict — and it is **selection-path only**: an invocation naming exactly one explicit change id skips the preflight and goes directly to `context.implementation --id` and the claim/resume path, with a bounded closeout for only that change's own merged-but-unclosed dependencies. `docket-implement-next` also dispatches `docket-plan-writer` (step 4) — foreground and unconditional on the same terms (*Waiting for a dispatched agent*), but hybrid: its receipt (`PLAN_PATH=<path>`) flows back in-context, while the proof is **git state on the metadata branch** (`plan:` set, the plan file with its backlink at the tip), which the parent verifies after a re-sync; unavailable dispatch falls back `halt`, per *Dispatch-capability resolution*. Feature roles use the agent-layer scope matrix. `docket-auto-groom` dispatches `docket-auto-groom-critic` for its adversarial gate on the same terms, but its verdict flows back **in-context as the critic's final report** — never via git state and never via agent messaging, because a dispatched groom is not registered under its skill name and no name-addressed delivery to it resolves. Every dispatch waits by *Waiting for a dispatched agent* below. A caller must **not** read a bare `completed` as proof the child finished: it verifies the child's git-state transition and **never adopts or commits a child's uncommitted working-tree files**. For an interactive dispatch that obligation is mechanical: the managed `docket:dispatch` block in each harness's parent-facing instructions file brackets the dispatch with the run tracker (`run.start`, then `run.verdict` once the run has returned) and re-dispatches only when that verdict authorizes it (`run-retry-once`, or a `run-continue` continuation). `docket-finalize-change` dispatches `docket-rebase-resolver` on a finalize-gate rebase conflict and `docket-integration-repair` on a red rebased suite — also foreground, but their reports flow **back to finalize in-context** to gate the merge, acting in the feature worktree. Each uses wrapper-resolved model/effort; never restate literal model IDs or efforts. Several generated wrappers wrap **no skill**: `docket-auto-groom-critic`, `docket-rebase-resolver`, and `docket-integration-repair` each load only `docket-convention`; `docket-brainstorm-consultant`, `docket-plan-writer`, `docket-memory-reader`, and `docket-memory-writer` load **no convention either** — the consultant authors prose and performs zero docket operations (ADR-0022), the plan-writer invokes `superpowers:writing-plans` at runtime, never as a preload. `docket-memory-writer` is dispatched by `docket-finalize-change` after a fresh closeout and by the kill paths of `docket-new-change` and `docket-implement-next`; `docket-memory-reader` by `docket-implement-next`, `docket-groom-next`, and `docket-auto-groom`. Both are foreground and return in-context; the writer performs zero docket operations — the parent submits its proposals. All are auto-discovered by the Go install's `agents/docket-*.md` glob.

**Configuring the layer** — global model/effort pins, `agent_harnesses`, model IDs (ADR-0015), wrapper shapes, and dispatch blocks — is a separate read: **read [`references/agent-layer.md`](references/agent-layer.md) now (blocking) before configuring agent model/effort pins or `agent_harnesses`, or debugging the agent install.**

**Waiting for a dispatched agent.** **Foreground** means: until the child has returned, do nothing that depends on it or touches what it is working on. **A child has returned when its final report has reached you.** A launch acknowledgement is not a return, and neither is a notice that it has not reported yet.

1. **Ask for a blocking dispatch** wherever the harness offers one. If the reply comes back with the call, carry on.
2. **If the child was launched in the background, end your turn** and let its report wake you. First finish only the work the dispatch site allows meanwhile, which is none unless it says so, and make sure no command of your own is still running. Do not send your final report. Leave one plain line saying what you are waiting for. If the report has already reached you, do not wait.
3. **When something wakes you:**
   - *The report of the child you are waiting for:* continue. Ignore a late report from a child you already treated as failed. A later notice that only repeats it is not a second reply. If you resumed the child, its next report is a new one.
   - *A notice that the child is waiting on its own background work and has not reported:* the child is healthy and still working. If you are the main session, end your turn again. If you were dispatched or forked yourself, first send that child this message, once for each such notice: "Do not end your turn while a command of yours is running: block until it exits, then carry on with your task from where you were. Send your final report only when the whole task is finished." There is no limit on these notices, because they count pauses, not failures.
   - *A notice that the child failed or was stopped:* it returned nothing usable. Follow the site's own handling for that. If the site has none, use its unavailable-dispatch posture, except that `inline` becomes a halt. Before halting for `docket-adr`, re-sync and check git: the ADR may already be recorded.
   - *A message from the person or your caller:* handle it normally. The child is still pending.
4. **Never** sleep, poll, read the child's transcript, or watch git or files for its result. Never dispatch a second child because the first has not answered. While a child is running, dispatch is not "unavailable": no fallback applies, and its work is never done inline.
5. **If you were dispatched or forked, never end your turn while a command of your own is running,** whether you are the parent or the child. If the harness moves your command to the background, keep blocking on that same command with foreground calls until it exits, as the site's own rule for that command says.
6. **If the harness makes you report before the child has returned,** say that the child is still running and name it. Never present the child's work as finished. Record a halt where the workflow has one, except for the memory reader and writer: those cost their one report line and never change the outcome.

### Skill layer — the workflow role skills

docket's workflow steps are **roles**, each done by one fixed skill:

| Role | Skill | Invoked by | Final artifact — stop-point |
|---|---|---|---|
| brainstorm | `superpowers:brainstorming` | `docket-new-change` §2, `docket-groom-next` | a spec file at the configured spec path; stop at the spec |
| plan | `superpowers:writing-plans` | `docket-implement-next` §4 | a plan file on the metadata branch, recorded in `plan:` |
| build | `docket-build` | `docket-implement-next` §5 | the plan executed on the feature branch |
| review | `docket-review` | `docket-implement-next` §6 | a whole-branch review before the PR opens, over a branch whose build evidence is green |

- **Role invocation is a skill invocation.** A role names a skill to **invoke**, not a same-name
  agent to dispatch; any nested agent dispatch belongs to the invoked skill's own contract, and the
  driver never infers or adds a topology from the role noun or the skill name. A rejected attempt
  to dispatch a nonexistent same-name role agent is the wrong operation: it is neither this
  section's missing-skill condition nor *Dispatch-capability resolution*'s `halt` evidence, which
  attaches only at a required nested dispatch the invoked skill's contract actually reaches.
- **Missing-skill rule.** A role skill that cannot be invoked (for example, the superpowers plugin
  is not installed) is done inline by the running agent, which produces the role's final artifact
  (column 4) — never a different one — and warns prominently in the run output and, for
  plan/build/review, in the PR body. Skill availability is per-machine, not repo state, which is
  why this warns rather than halts.
- **`docket-brainstorm`.** The consultant-authored brainstorm (ADR-0022) runs only when a human
  asks for it in that run; otherwise brainstorm is `superpowers:brainstorming`.
- **Autonomy precedence — pre-specified at the call site.** An invoked skill's interactive step never outranks the caller's autonomy contract. An **autonomous** caller (a skill with a generated wrapper, carrying its abort-and-report rule) states the outcome up front in its direction to a role skill — the house marker is `DIRECTED to:` — and answers any choice the sub-skill poses internally from the run's own inputs, emitting one run-output line naming the role and skill **only when** a hand-off was actually met and suppressed. Phrase the direction by **shape** ("any execution-mode or option choice it poses"), never by citing a vendored heading a plugin upgrade would silently stale. This paragraph is durability, **not** the enforcement — what beats a specific instruction read at the moment of invocation is a specific counter-instruction at that same moment, so a future slim must not keep it and drop the call-site directions. Interactive skills — those with no generated wrapper — are unaffected: their prompts are the product. `docket-finalize-change`'s human-present close-out is the one exception inside an autonomous file, stated as an explicit condition.

### Directory layout (paths relative to the configured knobs)

```
<changes_dir>/            # default docs/changes/
  active/                 # every NON-final change:      <id>-<slug>.md            (id zero-padded to 4 digits)
  archive/                # the two final outcomes:       <YYYY-MM-DD>-<id>-<slug>.md
  BOARD.md                # generated board (NEVER hand-edited); spans active + archive
  README.md               # small static blurb linking to BOARD.md (NOT generated)
  memory/                 # docket memory: curated lessons from builds; written by memory.record / memory.update (see "Docket memory")
    <slug>.md             # one memory per file, per lesson/family — living files, extended on re-hit
    README.md             # derived index; regenerated by memory.record / memory.update, never hand-edited
<adrs_dir>/               # default docs/adrs/  — flat; ADRs are NEVER archived
  <NNNN>-<slug>.md        # immutable once Accepted (only its status: line ever changes)
  README.md               # generated ADR index
<results_dir>/            # default docs/results/  — required close-out artifacts (one per implemented change) (on the metadata branch; NEVER archived)
  <YYYY-MM-DD>-<slug>-results.md
```

The `archive/` filename date prefix is **UTC**: the merge date for a merged change, and the transaction date for a completed results artifact, a change closed as done outside docket, and a killed change.

All of the above lives on the metadata branch, written through the persistent **metadata worktree**: `<primary>/.docket/` in a shared repository (gitignored, deliberately not under `.worktrees/` — slug collisions, prune blast radius), or a checkout outside the clone in a private one; skills always use `metadata_worktree_path` (see *Branch model*).

**Results artifact shape and lifecycle.** The results file is a required close-out artifact for every implemented change. Its template opens with a required `**Human action:**` statement immediately after the title (a settled assessment at finalization) and carries a required `## Outcome` section plus the conditional sections `## Human actions and testing` (items labeled Important or Optional; optional walkthroughs may cover automated behavior), `## Verification performed`, and `## Known issues and follow-ups` — omit any conditional section, subsections and all, when it would hold no substantive content, and never pad one with `None`/`N/A` filler. The results **file** lives on the metadata branch at `<results_dir>/<YYYY-MM-DD>-<slug>-results.md`; the `change.attach-results` operation writes the file and the `results:` **field** together, in one commit. The coordinator captures findings at defined checkpoints during implementation (docket-implement-next's Step 6.5 is normative), not in a single final pass. Follow-ups recorded here hold out-of-scope work for human triage — the run checks proposed and deferred changes and names any match, but never mints a change, issue, or ADR automatically; memories come from the harvest (*Docket memory*).

### Change manifest (frontmatter at the top of each change file)

`change.create` renders a new change with these fields, in this order:

```yaml
---
id: 7                     # integer; zero-padded to 4 digits in the filename
slug: quicklook-interactions
title: Quick Look interactions — external links + local images
status: proposed          # proposed | in-progress | blocked | deferred | implemented | stacked-merged | done | killed
priority: medium          # low | medium | high | critical   (default: medium)
type: feat                # a configured change_type; `all`/`untyped` are reserved
deliverable: pr           # pr (default; ends in a merged PR) | results-artifact (ends when change.complete archives it with its results attached) | external (set only by change.close-external; never requested); absent reads as pr
created: 2026-05-30
updated: 2026-05-30
depends_on: [4]           # change ids that must reach `done` first
stacked_on:               # optional: parent change id whose branch this one is built on
related: [4, 6]           # cross-links the reconcile pass reads
discovered_from: [62]     # change id(s) whose work surfaced this one; informational like related:, never a readiness gate
adrs: [24]                # ADRs this change cites or produces
spec:                     # superpowers design doc path; set at brainstorm (propose) time, on the metadata branch
plan:                     # plan FILE on the metadata branch; FILE and FIELD written together by change.attach-plan at build time
results:                  # results FILE on the metadata branch; FILE and FIELD written together by change.attach-results at the first checkpoint, required before the implemented transition
auto_groomable:           # `true` makes a stub auto-groomable; unset or `false` means not
hold:                     # `true` keeps a groomed change out of autonomous build selection; naming it still builds it
branch_prefix:            # optional one unqualified branch-path component; overrides <type> at mint, consumed only at claim, inert once branch: is populated
branch:                   # minted <type>/<slug> (or <branch_prefix>/<slug>) name, set on claim; sole feature-head source of truth after, never reconstructed; branch itself created at build (step 4)
pr:                       # set when the PR is opened
ticket_provider:          # the ticket system of the linked ticket (jira, linear, …); the three ticket fields are written together by change.link-ticket
ticket_id:                # the ticket's id as that system shows it (CLOUD-123)
ticket_url:               # the ticket's web address
blocked_by:               # free text; set only when status: blocked
reconciled: false         # set true after the just-in-time reconcile pass
---
```

`stacked_on:` names exactly one parent as a single **integer scalar** (never a flow collection), is
the sole source of truth for that relationship — the parent-side link is derived at render time —
and is never copied into `related:` or `depends_on:`.

**Ticket link.** A change links to a ticket in the team's ticket system through all three fields —
`ticket_provider:`, `ticket_id:`, and `ticket_url:` — or none. The `change.link-ticket` operation
(request file: `change_id`, `path`, `revision`, then either the three fields or `unlink: true`)
links in any status, archived changes included, and re-renders `## Artifacts` with a Ticket row.
Re-linking the same ticket writes nothing. A link to a different ticket is refused unless the
request carries `replace: true`. A human's plain-words request ("switch it to CLOUD-456", "this is
actually CLOUD-456") is that explicit replace request, and the agent sends `replace: true` for it;
an agent must never replace a link on its own initiative. `change.create` accepts the same three
fields. A hand-edited partial or invalid set counts as not linked and is reported as the warning
`ticket-link-invalid`, never a block.

**Closed-out plans and results are frozen build records.** Once a change is closed out, its `plan:` and
`results:` files are never hand-edited again — not to correct a stale line reference, not to update a
superseded instruction. The only later write re-stamps the generated `docket:backlink` block, done by
the archive transaction; authored content never changes.
They record what a build was *told* to do at the time it ran, which is the
only thing that makes a completed run auditable; editing one destroys that record while silently
changing what a re-read of the artifact would say the build was asked for. Corrections go in a new
change, never in the frozen artifact.

### Change body sections

`change.create` writes `## Artifacts`, `## Why`, `## What changes`, `## Acceptance criteria` (only when given), and `## Out of scope`; `## Open questions` and every later section are added by later operations.

- `## Artifacts` — **first body section** (immediately after the frontmatter closing `---`, above `## Why`). Marker-bounded (`<!-- docket:artifacts:start (generated — do not hand-edit) -->` / `<!-- docket:artifacts:end -->`); rendered from frontmatter by the Go app-layer link-block renderer inside the owning metadata transaction; **never hand-edited** — the renderer is the sole writer. Seeded empty by `change.create`; regenerated after every frontmatter field write. Its **reciprocal** is the `docket:backlink` block (markers `<!-- docket:backlink:start … -->` / `<!-- docket:backlink:end -->`) stamped at the TOP of each artifact (spec, plan, results, PR body) pointing home to the change on the metadata branch, from one shared renderer. Same-branch links (rows and file backlinks) are relative; the PR body's are absolute. `change.attach-plan`, `change.attach-results`, and `change.groom` write the file blocks, `pr.publish` the PR body's, which `finalize.closeout` (retried by `finalize.cleanup`, `maintenance.sweep`) or `repository.repair` with `--pr-backlinks` repoints at the archived record (ADRs excluded, back-referenced by `change:`).
- `## Why` — the motivation, as detailed as warranted (no length limit).
- `## What changes` — scope of the work.
- `## Acceptance criteria` — optional; verifiable conditions that belong to this change. Written by `change.create` (between What changes and Out of scope) when given; a later owned-section edit that adds it places it in proposal order. Never a build gate.
- `## Out of scope` — explicit non-goals.
- `## Open questions` — unknowns to resolve during reconcile/design.
- `## Reconcile log` — dated entries appended by the implementer's reconcile pass.
- `## Closeout notes` — final-only, **optional**, and the **final authored body section** of an archived record. Written solely by the `finalize.closeout` operation from its structured request (`verification_outcomes` / `late_findings`, rendered as `### Verification` / `### Late findings` bullet lists); never hand-edited, copied to a stacked descendant, or a link-bearing artifact. The closed-out `results:` file stays a frozen build record — the freeze rule above is unchanged.
- `## Closed outside docket` — how a change whose work was done outside docket was closed: the PR when one was given, and whether docket verified the merge or a person confirmed it. Written only by `change.close-external`; never hand-edited.
- `## Auto-groom blocked` — dated abstain record written by `change.groom` `outcome: abstain`; contents and lifecycle (including removal by `outcome: re-enable`) are defined by the *Autonomous grooming* shared definition below.
- `## Finalize blocked` — dated record appended by `docket-finalize-change` when a gate failure leaves a change needing a human; presence drives the board's `finalize blocked — needs you` cell. It is a visible note that never stops finalize selection or merge, so the next finalize run retries the change. The clearing rule is owned by `docket-finalize-change` and not restated here.
- `## Run halted` — written by the `change.halt` operation when an autonomous run stops needing a human (the `halted` disposition); the heading is **bare**, never dated — the reader is a whole-line match, so the date sits inside the body. **Marker-section state**, in the same family as `## Auto-groom blocked` and `## Finalize blocked`: while the section is present the `run.verify` operation reports `run-halted`, which is what makes a `halted` disposition verifiable in git rather than a claim in a completion report. It is removed by the `change.resume-halted` operation, and by the claim when a halted change is claimed again.
- `## Build evidence` — the build-evidence block for the certified feature head, written by `change.mark-implemented`, `finalize.publish`, and `evidence.recertify`; never hand-edited.
- `## Why deferred` / `## Why killed` — added when entering those states.
- `## Why on hold` — the optional hold reason, written only by the `hold_reason` key; lifting the hold removes it.

The proposal sections keep the order `## Why`, `## What changes`, `## Acceptance criteria`, `## Out of scope`, `## Open questions` — an edit that adds one places it in that order; every other section added later is appended at the end of the file.

The change body is a **PM-altitude proposal** (intent + scope). Detailed design lives in the linked superpowers spec; the task breakdown in the linked superpowers plan. Different zoom levels, no duplication.

### ADR file (`<adrs_dir>/<NNNN>-<slug>.md`)

```yaml
---
id: 24                    # integer; zero-padded to 4 digits in the filename
slug: quicklook-interaction-limits
title: Quick Look interaction limits under sandbox
status: Accepted          # Accepted | Superseded by ADR-NN | Reversed by ADR-NN | Deprecated
date: 2026-05-20
supersedes: []            # ADR ids this replaces (sets the old one's status)
reverses: []              # ADR ids this undoes
relates_to: [22]          # cross-links
change: 4                 # back-link: the change that produced this decision, if any
---

## Context       — the forces / problem that prompted the decision
## Decision      — what was chosen, and the rule a reader needs to know
## Consequences  — what it enables, what it costs, what is given up
## Alternatives considered — the options rejected, and why
```

An `Accepted` ADR is immutable except its `status:` line; a non-reversing context change is appended as a dated `## Update` note, never an edit to the decision. A reversal/supersession is always a **new** ADR.

### Lifecycle

```
  proposed ──claim──▶ in-progress ──PR open──▶ implemented ──merge+sweep──▶ done
     │                    │                              │                   (archive/)
     │                    ├──results attached + change.complete (results-artifact; also from proposed)──▶ done
     │                    │                              └──into stack parent──▶ stacked-merged ──root lands──▶ done
     │                    └──blocker──▶ blocked ──clears──▶ in-progress
     ├──── work done outside docket + change.close-external ──▶ done (→ archive/)
     ├──── deferred (shelved; revive → proposed)
     └──── killed (obsolete — from proposed, or from in-progress via reconcile; → archive/) ────▶
```

| status | meaning | directory |
|---|---|---|
| `proposed` | drafted, awaiting work | `active/` |
| `in-progress` | claimed, being built | `active/` |
| `blocked` | external blocker (`blocked_by:`) | `active/` |
| `deferred` | consciously shelved, may revive | `active/` |
| `implemented` | built, PR open — **PR handoff** | `active/` |
| `stacked-merged` | merged into its stack parent — awaiting the stack root | `active/` |
| `done` | PR merged, results artifact completed (`change.complete`), or work done outside docket (`change.close-external`); filed away (happy final status) | `archive/` |
| `killed` | abandoned — obsolete or never shipped (sad final status) | `archive/` |

**Rules.** `active/` holds every non-final status; `archive/` holds the two final outcomes. `stacked-merged` is non-final for that reason: merged into its stack parent, not the integration branch, so it stays in `active/` until the stack close-out promotes it when the stack root lands. The single physical move (`active/ → archive/`, date-prefixed) happens once on the final transition and is **idempotent**: re-pull, re-read `status` on the metadata branch, no-op if already final. `deferred` is entered only from `proposed` (add `## Why deferred`; a change being built is blocked or killed instead) and revived to `proposed`; clear a blocker with `change.unblock` (`blocked` → `in-progress`, clearing `blocked_by`) and revive with `change.revive` (`deferred` → `proposed`) — typed operations, no file move. A change whose `depends_on` is unsatisfied is *implicitly* blocked — the selector skips it and the board shows it **waiting on #N**. A dependency is **satisfied when it reaches `done`**; if `#N` is still `implemented` the board flags **waiting on #N — needs your merge**, distinct from **waiting on #N — not yet built**. Reserve explicit `blocked` for external blockers the system can't infer.

**Board refresh on status writes.** Every board-authoritative typed mutation re-renders `BOARD.md` **atomically inside its own metadata commit** — the same commit that writes the change record it reflects — so there is **no separate Board pass**, and no skill hand-renders, hand-commits, or three-way-merges the board. The shared app-layer inclusion path owns the whole decision: it resolves the enabled surfaces (fail-closed), renders the `inline` surface, and writes `BOARD.md` only when it actually changed. **No surfaces value is ever passed or spelled by a skill**: the caller never resolves or forwards one — so an unresolved config can never be mistaken for a disabled board. A read-only `status` read never writes a board; a repo with `board_surfaces: []` renders and commits nothing, and a pre-existing `BOARD.md` is left untouched rather than truncated. Exceptional out-of-band board drift (a hand-edit, an interrupted legacy write) is surfaced by `repository.check` and repaired by the authorized `repository.repair` operation (resolve argv from the capability catalog; a human authorizes its `--yes` apply) — never a hand-render. The board is a derived view and must never trail the change files.

### Build-readiness & selection (shared definition)

A change is **build-ready** — eligible for `docket-implement-next` — only when it is `proposed`, has a `spec:`, and all `depends_on` are satisfied (`done`). A `proposed` change with no spec is **needs-grooming** (not build-ready). A change carrying `stacked_on:` is additionally build-ready only when the binary resolves its **effective base**; until then its readiness is `stack-base-unresolved` and the board reads *waiting on #A — stack base not built* (*stack parent #A killed — re-parent, un-stack, or kill* when an ancestor was killed). Stacking adds this eligibility condition only — never a ranking one. The implementer's deterministic selection order is `priority` (`critical` > `high` > `medium` > `low`) → age (`created`) → **lowest `id`**. A `created:` that is missing or malformed (not a well-formed `YYYY-MM-DD`) sorts last within its priority band — unknown age never preempts dated work. A held change (`hold: true`) that would be build-ready reads `on-hold`: autonomous selection never picks it, and naming it builds it.

### Autonomous grooming (shared definition)

A change is opted into autonomous grooming only by its own `auto_groomable: true`; unset or `false` means not. The field is human input with one exception: `docket-auto-groom`'s abstain is the single agent write (`change.groom` `outcome: abstain` sets it to `false`). Likewise `hold` is human input except the auto-groomer's `hold: true` on a spec that needs a person's step.

A stub is **auto-groomable** — selectable by `docket-auto-groom` — when it is needs-grooming (`proposed`, no `spec:`) AND it carries `auto_groomable: true`. Unsatisfied `depends_on` does NOT exclude it (the same design-ahead rule as interactive grooming; the implementer's reconcile re-validates at build time). Ranking is the same deterministic selection order as build-ready selection.

**Abstain rule.** When autonomous grooming cannot safely default a decision, it emits NO spec; it applies `change.groom` with `outcome: abstain`, which flips `auto_groomable: false`, appends a dated entry to the `## Auto-groom blocked` body section, and re-renders the board in one commit. The stub stays needs-grooming — out of the autonomous queue, still in the interactive one. Re-enable = a human supplies the missing context and applies `change.groom` with `outcome: re-enable` (optionally with owned-section edits carrying that context): it sets the flag back to `true` and removes the `## Auto-groom blocked` section in the same commit — never a hand edit (git history keeps the section; its presence drives the board's needs-you cell, so a stale one would mislabel a re-enabled stub). Kill and defer are never autonomous: they surface inside the blocked section as recommendations.

**Interactive selection bands.** `docket-groom-next` still sees every needs-grooming stub, but its default order prefers stubs that need a human: (1) abstained (`## Auto-groom blocked` present), (2) `auto_groomable` unset or `false`, (3) `auto_groomable: true` — flagged "docket-auto-groom will handle it unless you want it now." Within each band, the deterministic selection order applies. The board renders abstained stubs as **auto-groom blocked — needs you**, distinct from plain needs-grooming.

### Automatic ticket updates (shared definition)

A `tickets.auto.<event>` switch lets the workflow that just finished an event post that event's update to the change's ticket by itself. Each workflow's own site names its event and the point it fires at. Every site does these three things, in order:

1. **Read.** Run the `context.ticket` operation (argv from the capability catalog) with `--id <id> --event <event> --json`.
2. **Stay silent** when `context.event.switch` is `false` or `context.ticket.state` is `not-linked`: do nothing more and say nothing — no post, no prompt, no report line.
3. **Otherwise invoke `docket-update-ticket`** with the site's own `DIRECTED to:` direction, which names the change and the event and says the update is automatic.

A read that does not return `result: applied` costs one report line, `Ticket update for #<id> not checked: <reason>`, and the run carries on. An automatic update never prompts, waits, queues, retries, or records an update as owed. Its outcome never changes a run's disposition, writes a halt or blocked marker, or stops a later step: a failed or impossible post is one report line. A replayed success posts like a first success, so a retried run may post a duplicate, which is deleted by hand. Only the sites post. A closeout run as housekeeping (the maintenance sweep, a status refresh, or implement-next's closeout of a named change's merged dependencies) posts nothing, and when a stack root lands only the root's ticket is updated.

### Discovered work

Work an autonomous skill discovers mid-run is **reported in the run's final report, never silently
minted or discarded** — a human captures reported work deliberately with `docket change create`.

### Docket memory

`<changes_dir>/memory/` — the project's **docket memory**: one curated memory per file,
on the metadata branch only, never published to the integration branch. The memory files are written by the
`memory.record` and `memory.update` operations, which also regenerate the index
(`memory/README.md`), a **derived view**, in the same commit; readers consult its recorded bytes.

**Full mechanics — memory-file frontmatter, recording (create/extend), promotion, and the
off-switch — are in [references/memory.md](references/memory.md); read it before
recording, promoting, or curating memories.**

**Readers** dispatch `docket-memory-reader` once per piece of work and use its digest: `docket-implement-next` before planning (the digest is reused at review), `docket-groom-next` and `docket-auto-groom` before brainstorming. No other agent reads the store to select memories; the writer and the harvest parent read it only to dedup and extend. **Writers:** the `memory.record` operation creates a memory and the `memory.update` operation extends one, both gated on `memory.enabled`; neither merges two distinct memories. `docket-memory-writer` proposes them after a fresh finalize closeout, after an applied `change.kill` by a docket agent, and after `docket-new-change` closes a change on an outside merge docket verified in this repository; the parent submits them per the reference's *Harvest*. Nothing else is harvested: any other outside close, a hand-merged PR the sweep closes, a kill typed at the shell, or a results-artifact change completed through `change.complete` adds no memory.

**Best-effort rule.** When the prepared context's `memory.enabled` is `false`, neither agent is dispatched and nothing more is said. Otherwise an unavailable dispatch (per *Dispatch-capability resolution*), a reply that does not parse, or a refused submission costs one report line — `Memory not read: <reason>` or `Memory not written for #<id>: <reason>` — and the run carries on: never a prompt, a wait beyond the child's own reply, a retry loop, a halt, a blocked marker, or a changed disposition.

Compressed rules (detail in the reference): the promotion tiering criterion is
*"will the agent know to search for this?"* — a rule that must fire unprompted graduates
(`promotion_state: retained | candidate | promoted`; promotion and consolidation are human acts);
`memory.enabled: false` is a no-op **read/write gate, never a purge** — existing files stay byte-untouched, re-enabling resumes.

### Derived views (shared definition)

The derived views over the change files — the `inline` board, each change's `## Artifacts` link block, and the reciprocal per-artifact `docket:backlink` block — are rendered by the **Go app inside the owning metadata transaction** (the board, `## Artifacts` block, and file backlinks re-render atomically in the same commit that writes the record they reflect). Each generated block has a **sole writer** and is **never hand-edited** (ADR-0012).

### Bootstrap guard (first-run safety)

At startup, after resolving config, fetch origin and evaluate a 2×2 over two probes:

- **`DOCKET`** = the metadata branch exists (on the metadata remote OR locally).
- **`LIVE`** = the **live planning surface** still sits on the integration branch — probe ONLY the pruned surface (`<changes_dir>/active`, `README.md`, `BOARD.md`) via `git ls-tree origin/<integration_branch>`; `archive/`, `<adrs_dir>/`, and pre-migration specs deliberately *stay* on integration, so probing them would read `LIVE` forever. An unresolvable `origin/<integration_branch>` is a **hard config error**, not `¬LIVE`.

| | `LIVE` | `¬LIVE` |
|---|---|---|
| **`¬DOCKET`** | existing single-branch repo → `refused` (`repository-legacy`), remedy `docket repository migrate`; never auto-create or move data | fresh repo → `refused` (`repository-fresh`), remedy: initialize the metadata branch (below); never created implicitly |
| **`DOCKET`** | **half-migrated** (interrupted run) → `refused` (`migration-incomplete`), remedy `docket repository migrate` to finish its prune | migrated → `applied` / `no-op` |

`repository.prepare` computes this 2×2 **fail-closed** and reports it as the disposition the *startup check* acts on: `applied`/`no-op` when the repository is migrated, otherwise `refused` (or `error`) with a finding whose remedy names the human-typed `docket repository migrate` or `docket repository init`. Probe mechanics, the read-only export default, and the guarded bootstrap write path live in `repository.prepare`. The migration itself lives in the human-typed `docket repository migrate`.

### Branch model

Metadata (change files, `BOARD.md`, ADRs, specs) commits to the metadata branch (`docket` in a shared repository) via the persistent **metadata worktree** (ADR-0099: docket is the sole metadata topology) — and is **always pushed to the metadata remote immediately**: `origin` in a shared repository (the planning surface stays browsable there), the local `dckt` bare remote in a private one. The `repository.prepare` context values — `metadata_worktree_path`, `metadata_remote`, `metadata_tracking_ref` — are authoritative; never assume a worktree path or remote.

A private repository (`.git/dckt/` present) spells the metadata branch and remote `dckt`, keeps its config in `.git/dckt/config.yml`, and never reads `.docket.yml`. Editing `visibility` never moves a repository; the `repository.set-visibility` operation does, keeping every record.

**Private-repository writing rule.** In a private repository (`visibility: private` in the `repository.prepare` context), nothing that ships through the feature branch or the PR may contain the words "docket" or "dckt", docket marker comments, `Docket-` trailers, `.docket`/`dckt` paths, change ids or change references (`change 0612`, `#0612`, `(0612)`), docket ADR numbers, or references to the backlog or board. The metadata branch's own files (plan, results, records) are exempt and must not be copied from. `workspace.publish`, `pr.publish`, and `finalize.publish` enforce it with a blocking leak check (`leak-detected`); `leak_check.match_word: false` lets the bare word "docket" through. A shared repository is unaffected.

A change's feature branch is minted at claim as `<type>/<slug>`, or `<branch_prefix>/<slug>` when the override is present; after claim the recorded `branch:` is the sole source of truth and is never reconstructed. That branch is **ALWAYS cut from `origin/<integration_branch>`** — the metadata branch only receives bookkeeping commits, never where code branches start — with **one exception, stated here rather than left to contradict this rule**: a change carrying `stacked_on:` is cut from its **resolved effective base** (its parent's unmerged branch), and its PR targets that base. The resolution, the `stacked-merged` state, the parent's finalize gate, and the killed-parent policy are owned by [`references/stacked-changes.md`](references/stacked-changes.md) — **when the change at hand carries `stacked_on:` or has stacked children, read it now (blocking)**. The feature branch adds only the spec copy and the code and **never modifies** docket metadata.

The metadata worktree has the repo's shared git hooks disabled (worktree-scoped `core.hooksPath` → an empty docket-owned dir, set by the `repository.prepare` operation), so machine-generated bookkeeping commits coexist with a hook framework on the integration branch; feature-branch code commits still run the team's hooks.

On a final transition (`done` *or* `killed`), the driving skill runs the shared **close-out** sequence — archive → re-render → cleanup → board. Archived records and ADRs stay on the metadata branch; the integration branch gets code and specs through PRs alone. Ordering and per-caller failure postures live in **[`references/close-out.md`](references/close-out.md) — read it before driving any final transition.** The close-out embeds no integration-branch sync. Instead, the `repository.sync-integration` operation runs once at the end of the finalize workflow and once at the end of both maintenance-sweep scopes (full and implementation), fast-forwarding a clean primary checkout that is already on the configured integration branch to the freshly fetched tip and reporting an explicit skip otherwise.
