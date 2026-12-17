<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0597 — Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next, and grooming](../../changes/archive/2026-12-17-0597-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md)**
<!-- docket:backlink:end -->

# Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next and grooming

## Intent

Bring back automatic memory, the feature the Bash version had as the "learnings harvest", and do it
cheaply. Both halves run on a cheap, pinned subagent that loads no docket skill:

- **Writing:** when a change closes out (merged through finalize, or killed by a docket agent), a
  writer agent reads what happened and proposes memories; the parent submits them.
- **Reading:** before planning or grooming, a reader agent picks the memories that bear on the work
  and returns them verbatim; the expensive agents stop reading the store themselves.

The goal is cost. Today plan-writer (Opus, high effort) reads the store, implement-next (Opus) reads
it again at review, auto-groom reads it on Opus, and groom-next reads it at the session model. None of
that needs a large model: choosing relevant memories and distilling a lesson from a PR thread are
small, well-bounded jobs.

The preceding change (#596, itself after the rename #595) made the Go side ready:
- `memory.record` and `memory.update` regenerate the index (`memory/README.md`) in the same commit as
  the memory they write;
- both accept an optional `promotion_state` of `retained` or `candidate`, and refuse `promoted`
  (`invalid-promotion_state`: promotion is a human edit);
- both refuse a hook or topic containing a line break (`invalid-hook`, `invalid-topics`), because each
  becomes one index row;
- `repository.prepare`'s context carries `"memory": {"enabled": <bool>}`;
- `docket status` counts the memories awaiting promotion;
- the standing `memory.enabled` notice is narrowed to "automatic harvest is deferred".

**Quoted prose is #596's wording.** Sentences quoted below are taken from #596's branch (PR #461, head
`192cd3074`), which also rewrote the "no operation refreshes the index" prose in the convention, its
memory reference, `docket-status`, the glossary and `docs/guide/remembering-why.md`. This change starts
from that wording. Re-derive each target from the repository at build time.

## Goals

1. Two new agents, `docket-memory-reader` and `docket-memory-writer`: no skills, cheap pinned models on
   every harness, overridable in the global config like every agent.
2. The writer runs after a finalize closeout and after a `change.kill` that applied, and proposes zero
   or more memories, which the parent submits.
3. The reader runs once per piece of work (implement-next before planning; groom-next and auto-groom
   before brainstorming) and its digest replaces every direct read of the store.
4. Memory work is **best-effort everywhere**: an unavailable dispatch, a fumbled reply, or a refused
   submission costs one report line and never changes how the run ends.

## Non-goals

- Harvesting changes that close without a docket agent present: PRs merged by hand and closed by the
  status sweep, and kills typed at the shell. Decided in grooming: those produce no memories, and
  nothing catches up later.
- Automatic promotion. The writer may propose `candidate`; a human still promotes.
- Merging two existing memories. That stays human curation.
- Any change to what `memory.record` / `memory.update` accept beyond the preceding change.

## Anti-goals

- **A memory problem never stops a run.** No halt, no `## Run halted`, no `## Finalize blocked`, no
  changed disposition, no retry loop.
- **The cheap model never rewrites a memory's rule when reading.** The reader selects and quotes;
  paraphrase is how a small model would silently drift a rule.
- **The writer never runs docket commands.** It reads text and returns JSON; the parent submits.

## Design

### 1. The two agents

Both are `agents/docket-memory-{reader,writer}.md` with frontmatter `name`, `description`,
`worktree-scope: metadata`, and **no `skills:` line** (the mechanism `docket-brainstorm-consultant`
uses; leaving `skills:` out means no skill and no convention is loaded). No `launch:` line (defaults
to `child`, which `TestInventoryLaunchPostureCorrespondsToDispatchOwningSkill` requires of a skill-less
agent). Everything the agent needs, including the memory file format, is in its own agent file and its
dispatch payload. Both run autonomously: an unmet precondition is a returned diagnostic, never a prompt.

**Reader contract.**
- Payload: what the work is about (change title, `## Why`, `## What changes`, and the spec path when
  one exists), the memory index path and the memory directory path.
- It reads the index, decides from each row's hook and topics which memories bear on the work, opens
  those files, and returns a digest.
- Digest: at most about ten memories, each as `slug`, `hook`, and the `## Apply` section **verbatim**.
  Or the single line `no relevant memories`. It reads no `## War story` into the digest.
- It returns a fixed, parseable shape (e.g. a fenced block beginning `MEMORY_DIGEST`), so the parent
  can tell a digest from a fumble.

**Writer contract.**
- Payload: the change id, the outcome (`merged` or `killed`), the memory index and directory paths,
  and the sources for that outcome:
  - merged: the archived change file (its `## Reconcile log`, `## Closeout notes`, build evidence), the
    results file, the spec, and a file holding the PR's review comments and conversation, which the
    parent fetched (a skill-less agent may have no `gh` access on every harness, so the writer reads
    files only).
  - killed: the archived change file (`## Why killed`, `## Reconcile log`) and the spec when one exists.
- It is told plainly that **zero memories is the normal answer**, especially for kills that are
  duplicates or consolidations, and what a memory is for: a rule a future build or design would get
  wrong without it, including "what not to do".
- Before proposing a new memory it checks the index for an existing one on the same lesson and prefers
  extending it (a new war story) over creating a near-duplicate.
- It marks `candidate` when the rule must fire without anyone knowing to look for it (the promotion
  test: "will the agent know to search for this?"). It never proposes `promoted`, which the operations
  refuse.
- Each hook and each topic is a single line; the operations refuse a line break in either.
- It returns a JSON array, each element one of:
  - `{"action": "create", "slug", "hook", "topics", "apply", "war_story", "promotion_state"}`
  - `{"action": "extend", "slug", "war_story", "promotion_state"?}`
  or `[]`.

**Harness rows.** One row per agent under each of `claude`, `cursor`, `codex`, `opencode` in
`agents/harness-defaults.yml`, reusing each harness's existing `status` pin (its cheap model):
claude `claude-haiku-5-5` / `xhigh`; cursor `claude-haiku-5-5-thinking-medium` / `auto`; codex
`gpt-5.6-luna` / `xhigh`; opencode `openrouter/deepseek/deepseek-v4-flash-0731` / `low`. Copied from
`status` unchanged (codex's `xhigh` included), except claude's effort, raised from `status`'s `medium` to
`xhigh` for both memory agents. Mirror the rows in `internal/config/defaults.go:builtinAgentDefaults`, add the short names to
`internal/config/schema.go:agentShortNames`, and update the count everywhere it is stated (17 → 19):
the YAML header comment, `defaults.go` comment, `schema.go` comment, `schema_test.go:TestNameSets`
(`wantAgents` and the length check), `defaults_test.go:TestBuiltinAgentsShape` comment,
`.docket.example.yml`'s commented `agents:` table (`example_correspondence_test.go` keeps it equal to
the built-ins) and its "seventeen per harness" prose, and `docs/install/models-and-effort.md`
("seventeen agent wrappers"). Do **not** touch `internal/install/legacy_inputs.go:legacyBuiltinAgents`
or `internal/install/legacydata/*` (frozen v0.9.2 set).

**Generated surfaces.** `go generate ./internal/assets/` regenerates the embedded bundle
(`TestEmbeddedMatchesAuthored`). Add the per-harness goldens with `-update`:
`internal/harness/{claude,cursor,opencode}/testdata/golden/docket-memory-{reader,writer}.md` and the
codex `.toml` pair. The per-harness "no skills ⇒ no skills key/preamble" tests should cover the new
agents through their case tables, as they do the consultant.

**No feature-dispatch markers.** Both agents are metadata-scoped. `TestFeatureDispatchPayloadsCarryCanonicalWorktree`
rejects a metadata-scoped agent listed in a `docket:feature-dispatch` marker's `targets=`. A reader
dispatch line may sit inside the existing plan-writer marker block as long as `targets=` doesn't list it.

### 2. The best-effort posture

Add a fourth posture to the convention's *Dispatch-capability resolution* table, e.g. `skip —
best-effort`, for the two memory dispatches: when dispatch is genuinely unavailable (established by the
existing resolution rule, never from a tool name) the run skips the memory step with one report line.
State the full best-effort rule once, in the convention's *Docket memory* section, and have every site
reference it, the way the *Automatic ticket updates* shared definition works:

- unavailable dispatch, a reply that doesn't parse, or a refused `memory.record` / `memory.update` → one
  report line (`Memory not written for #<id>: <reason>` / `Memory not read: <reason>`), then carry on;
- never a prompt, a wait, a retry loop, a halt, a blocked marker, or a changed disposition;
- when docket memory is off (`repository.prepare` context), neither agent is dispatched and no line is
  printed beyond what the skill already says about the switch.

ADR-0045 (auto-capture is best-effort) is the precedent and already anticipates this ("a failed
learnings harvest is likewise best-effort").

### 3. Writer sites

**Finalize.** In `skills/docket-finalize-change/SKILL.md`, beside step 9's *Ticket update* paragraph
and on the same terms:
- After `finalize.closeout` returns a **fresh** closeout, `done-archived`, `stacked-merged`, or
  `root-archived`, for a change this run closed out, fetch the PR's review comments and conversation into
  a scratch file (one read-only `gh` call) and dispatch `docket-memory-writer` with outcome `merged`,
  passing the full merged payload from section 1: the archived change file, the results file, the
  spec, and the PR-comments file.
  Once per change a closeout call was made for; never for a `root-archived` result's `carried_ids`;
  never after `already-closed-out` (an earlier run already did the closeout, and the harvest with it, or
  crashed before the harvest: either way no harvest now), `contended`, `blocked`, or `unknown`. Each
  change gets at most one harvest, so no earlier-harvest check is needed.
- Submit each returned element: `create` → `memory.record` with a deterministic `request_id`
  (e.g. `harvest-<id>-<slug>`, so a lost-response retry within the run replays instead of duplicating) and
  `changes: [<id>]`; `extend` → look the memory up (path and exact record revision from
  `status --records --json`, the established revision lookup), then `memory.update` adding `<id>` to
  `changes`, appending the war story as a dated `## War story` entry, and setting `promotion_state`
  when given.
- Report one line per submitted memory and one line for zero.

**Kills.** Add the same dispatch, with outcome `killed`, after a `change.kill` that returned `applied`:
- `skills/docket-new-change/SKILL.md` `## Proposed-kill sub-path`, which `docket-groom-next`'s kill exit
  already delegates to (one site covers both);
- `docket-implement-next`'s reconcile-kill (`references/edge-paths.md` `## Reconcile-kill`, referenced
  from SKILL.md's "Change now OBSOLETE" step).
The writer runs after the kill commit, so it reads the archived record. A kill that did not apply
dispatches nothing.

### 4. Reader sites

- **`docket-implement-next`.** Dispatch the reader once, after reconcile and before the plan-writer
  dispatch. Pass the digest:
  - to the plan-writer in its payload, **replacing** "the `memory.enabled` value plus (when true)
    `<changes_dir>/memory/README.md`"; `agents/docket-plan-writer.md` step 2 changes from reading the
    store itself ("when `memory.enabled` is true — docket memory's index, then the memory files whose
    hook + topics bear on this change. Selecting the relevant memories is your judgment, not the
    parent's.") to using the digest it was handed;
  - to review, **replacing** "Re-read docket memory's index `<changes_dir>/memory/README.md` first and
    pull the memories relevant to what this change touched" in SKILL.md, and "Re-read docket memory's
    index `<changes_dir>/memory/README.md` first and pull the hooks relevant to the work" in
    `references/results-artifact.md`. The review payloads' "relevant memory hooks" (SKILL.md and
    `references/results-artifact.md`) become the digest. Review reuses the plan-time digest; there is
    no second read.
  - The sentence "Resolve nothing new: the `memory.enabled` value and every repo path come from the
    startup-check prepared context" is accurate since #596 added the context field; leave it.
- **`docket-groom-next`** Step 2 ("plus docket memory's index `<changes_dir>/memory/README.md` and any
  memories whose hook bears on the stub") and **`docket-auto-groom`** Step 2 ("Read docket memory's
  index `<changes_dir>/memory/README.md` and pull any memories whose hook bears on the stub"): replace
  each with dispatching the reader on the stub (title, why, what changes) and using its digest.
- **`docket-brainstorm`** ("relevant memories, drawn from docket memory's index") and
  **`agents/docket-brainstorm-consultant.md`** ("relevant memories, drawn from docket memory's index"):
  the consultant receives the digest its caller obtained; wording only.
- `skills/docket-review/SKILL.md` receives "the relevant memory hooks the controller pulled"; reword to
  "the memory digest".

### 5. Prose that contradicts automatic writing

These sentences forbid what this change adds, or leave out what it adds, and must change in the same
diff:
- `skills/docket-convention/SKILL.md`, results-artifact paragraph: "never mints a change, issue, ADR, or
  memory automatically" (pinned by `prose_contracts_test.go`'s `change_0510_convention_backlog_match`
  sentinel; update the sentinel with it). Drop "memory" from the list and point at the writer.
- `skills/docket-implement-next/SKILL.md`: "the run **never** mints a change, issue, ADR, or memory
  automatically" — same treatment.
- The convention's *Startup check* step 3: the list of the closed typed context's values ("…, the
  `build` configuration (`gate`, `test_command`, `max_attempts`), and the finalize configuration") gains
  the docket memory switch (`memory.enabled`). #596 added the field to the context but left this list
  to this change.
- The convention's *Docket memory* section. Keep #596's sentence "The memory files are written by the
  `memory.record` and `memory.update` operations, which also regenerate the index (`memory/README.md`),
  a **derived view**, in the same commit; readers consult its recorded bytes." Change "**Readers:**
  `docket-implement-next` at plan time and at review; `docket-groom-next` before a brainstorm;
  `docket-auto-groom` before its self-brainstorm." so they read through `docket-memory-reader`, and
  "**Writers:** the `memory.record` operation creates a memory and the `memory.update` operation extends
  one, both gated on `memory.enabled`; neither merges two distinct memories." so it also names
  `docket-memory-writer` and its sites. The best-effort rule (section 2) goes here too.
- The convention's memory reference: keep #596's "Both write only the one memory file and its index on
  the metadata branch"; change "Zero memories is normal; kills are not recorded." → kills are harvested
  by the writer when a docket agent kills.
- The convention's *Agent layer*: add both agents to the list of wrappers that load no convention, and
  to the Composition paragraph.
- `docs/concepts/memory.md`: "Memories are written deliberately, by a person or by an agent asked to:
  … Nothing writes a memory automatically" and "Memories are written only on purpose, through
  `docket memory record` or `docket memory update`; nothing writes one for you." → describe the
  automatic writer and its sites. Docs describe current behavior only.
- `docs/guide/remembering-why.md`: "Memories are written deliberately, by you or by an agent you ask" →
  also describe the automatic writer. (#596 already fixed this file's index sentence.)

Already correct after #596, so not edited here: the index wording in the convention's directory layout,
its memory reference, `docket-status`, the glossary and `docs/guide/remembering-why.md`.

### 5a. The standing "deferred" notice

Delete `config/capability.go`'s `memoryNotice()` (after #596 its message reads "docket memory is
enabled: manual reads and explicit record/update of memories are supported and every write re-renders
the memory index, but automatic harvest is deferred in Go v1") and the expectations that pin it: with
this change nothing about docket memory is deferred any more. Find the pins with a whole-repo grep; at
#596's head they include `capability_test.go`, `fixtures_test.go`, `obsolete_learnings_test.go`,
`status_corpus_test.go` and the status-corpus `PROVENANCE.md`.

### 6. Size budgets

Every skill file this touches sits at or near its `TestSkillSizeBudgets` ceiling (implement-next,
finalize, groom-next, auto-groom, brainstorm, review, new-change, the convention, its memory reference,
agent-layer.md, edge-paths.md, results-artifact.md). Read the current ceilings from
`internal/repoguard/budgets_test.go` at build time; #596 raised the memory reference's and
`docket-status`'s. Keep additions tight (reference the shared best-effort rule rather
than restating it) and raise each ceiling in the same diff with a row comment saying why, as earlier
changes have done. `agents/*.md` have no budget.

### 7. Decision record

Record one ADR (via `docket-adr` during the build) that supersedes ADR-0005 (close-out-only harvest):
the harvest moments are now finalize closeout and an applied kill by a docket agent; the status sweep is
no longer a harvest driver; harvesting and reading run on pinned cheap agents with no docket skill; the
writer proposes and the parent submits; and memory work is best-effort. It relates to ADR-0041
(findings directory and promotion valve), ADR-0045 (best-effort precedent) and ADR-0012 (script vs
model boundary: selection and distillation are judgment, so they stay in an agent).

## Tests (minimum)

- Inventory: both agents parse, are metadata-scoped, carry no skills, launch as `child`.
- Config: 19 agent short names; every harness block complete; YAML equals built-ins; example table equals
  built-ins.
- Harness goldens for both agents on all four harnesses; no skills key or preamble emitted.
- Embedded bundle matches authored sources.
- Prose sentinels: updated `change_0510_convention_backlog_match`; the memory section names both agents
  and the best-effort rule; the startup check's context list names `memory.enabled`; each writer and reader site references the shared rule. Mutation-test each
  new sentinel (strip the sentence, watch it redden).
- Budgets: raised ceilings with row comments; read the budget report even when green.

## Approaches considered

- **Writer timing: finalize vs end of implement-next.** Finalize was chosen: it is the only point that
  sees the human's PR review comments, the most valuable source. implement-next only has its own review.
- **Who submits: the writer or the parent.** The parent submits. The writer then needs no docket
  knowledge (it reads text and returns JSON), the Go operations validate every request, and a fumble is
  one report line. The two submit commands cost the parent almost nothing; all the judgment stays on the
  cheap model.
- **One agent with two modes vs two agents.** Two agents, each with one short contract, which is what
  makes a small model reliable. A comment in `agents/harness-defaults.yml` records why haiku was kept off
  the build workers: long strict contracts and halting fumbles. Both are avoided here.
- **Harvesting kills.** Originally excluded ("`## Why killed` already records the rationale"), but
  nothing reads that section later. Mid-build kills where the premise turned out wrong are the most
  valuable "what not to do" lessons, so they are harvested.
- **Catching up on sweep-closed and shell-typed closes.** Rejected in grooming: those produce no memories.
  The same applies to a finalize run that crashes between closeout and the harvest.
- **An earlier-harvest check.** Dropped: with only fresh closeouts and applied kills dispatching the
  writer, each change is harvested at most once.

## Left to the builder

- The exact digest and JSON shapes, within the contracts above.
- The exact report-line wording.
- Where in each skill the new sentences sit, within the budget constraint.
