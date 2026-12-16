<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0595 — Rename the learnings ledger to docket memory](../../changes/archive/2026-12-16-0595-rename-the-learnings-ledger-to-docket-memory.md)**
<!-- docket:backlink:end -->

# Rename "learnings" to "docket memory"

## Intent

Docket keeps a store of lessons from past builds, today called the "learnings ledger", one "finding"
per file. Two later changes (#596, #597) bring back its automatic writing and its cheap reading. Before they add
new names, rename the store once, so nothing new is born with a name that is about to change:

- the store is **docket memory** ("docket's memory store");
- one item in it is **a memory**, plural **memories**.

It is the same concept other agent tools call memory (Claude Code, ChatGPT, Windsurf, mem0, GitHub
Copilot). The difference is whose memory it is: this one belongs to the repository. Renaming also ends
an existing clash: "finding" today means both a lesson and every validation result docket reports.
After the rename, "finding" means only a validation result.

This change is **mechanical**: no behavior changes, except that the old config key and the old stub
file are retired.

## Naming rule (apply uniformly; the table below is derived from it)

1. **The store, the config switch, the directory, and the index → `memory` (singular).**
   `memory.enabled`, `docs/changes/memory/`, the memory index, `DerivedMemoryIndex`.
2. **One item → `memory`; a collection or a count of items → `memories`.**
   `domain.Memory`, `snap.Memory(slug)`, `snap.Memories()`, `summary.memories`.
3. **Agent-facing prose never says a bare "memory" for the store**: it says "docket memory", so an agent
   can't confuse it with its harness's own memory (Claude Code's `CLAUDE.md` and auto-memory).
4. **"finding" in the lesson sense becomes "memory"; "finding" in the validation sense is untouched.**
   (`learningFinding()` is a validation-finding constructor: only its "learning" part changes, to
   `memoryFinding()`.)
5. **Unchanged:** the fields inside a memory file (`slug`, `hook`, `topics`, `changes`, `created`,
   `updated`, `promotion_state`, `promoted_to`), the `## Apply` / `## War story` headings, request JSON
   keys (none contain "learning"), historical records (archived changes, specs, plans, results, Accepted
   ADRs and their filenames, `internal/install/legacydata/*`, `internal/install/testdata/legacy/**`).

## Token table

### Wire and user-visible tokens

| Old | New | Meaning |
|---|---|---|
| `docket learning` (CLI group) | `docket memory` | command group |
| `docket learning record` / `update` | `docket memory record` / `update` | write one item |
| `learning.record` / `learning.update` | `memory.record` / `memory.update` | operation ids (catalog, schema registry, transaction key, receipt `op`, idempotency key) |
| CLI short help "Record and update manual learning findings", "Record a new manual learning finding…", "Update an existing manual learning finding…" | "Record and update docket memories", "Record a new memory…", "Update an existing memory…" | help text |
| asset-independent command keys `learning`, `learning record`, `learning update` (`internal/cli/install.go`) | `memory`, `memory record`, `memory update` | install-time command set |
| commit subjects `learning <slug> recorded` / `updated` / `unchanged` | `memory <slug> recorded` / `updated` / `unchanged` | metadata commits |
| error prefixes `learning record:` / `learning update:` | `memory record:` / `memory update:` | messages |
| `learnings.enabled` | `memory.enabled` | config switch (old key tombstoned, below) |
| `learnings.cap` | tombstoned (no successor) | inert since v0.9.2 |
| Effective config JSON `learnings: {enabled}` | `memory: {enabled}` | resolved config |
| `docket config` row `learnings.enabled` | `memory.enabled` | human config output |
| `status` `summary.learnings` | `summary.memories` | count |
| `status` `records[].kind: "learning"` | `"memory"` | record kind |
| `status` `findings[].entity_kind: "learning"` | `"memory"` | entity kind |
| human status `records: %d adrs, %d learnings` | `records: %d adrs, %d memories` | status line |
| `context.implementation` key `learnings` | `memories` | digest entries |
| warning "the learnings capability is disabled in policy; no learning index entries are surfaced" | "docket memory is disabled in policy; no memory index entries are surfaced" | context warning |
| derived-view kind `learnings-index` | `memory-index` | derived view |
| `learning-slug-invalid` | `memory-slug-invalid` | validation code |
| `learning-filename-mismatch` | `memory-filename-mismatch` | validation code |
| `learning-slug-duplicate` | `memory-slug-duplicate` | validation code |
| `learning-topic-invalid` | `memory-topic-invalid` | validation code |
| `learning-promotion-destination-invalid` | `memory-promotion-destination-invalid` | validation code |
| `learning-reference-dangling` | `memory-reference-dangling` | validation code |
| `learning-promotion-unknown` | `memory-promotion-unknown` | decode code |
| `learnings-disabled` (`ReasonLearningsDisabled`) | `memory-disabled` (`ReasonMemoryDisabled`) | refusal reason |
| `not-a-learning` | `not-a-memory` | refusal reason |
| message "learnings.enabled is not true; learning record/update are unsupported in this configuration" | "memory.enabled is not true; memory record/update are unsupported in this configuration" | refusal text |
| "a learning finding with slug %q already exists" | "a memory with slug %q already exists" | refusal text |
| "no learning finding is present at %q" | "no memory is present at %q" | refusal text |
| "path must name the finding's current canonical record path" | "path must name the memory's current canonical record path" | refusal text |
| validation text: "The learning `<slug>`", `unnumbered("learning", …)`, "a learning record", "…the learnings index can't place it", "The learnings index can't link the learning…", "The learning file `%s`…", "…can't group the learning under that topic", "…unless the learning is promoted", "…so the learning is missing from every check" (`status.go` parse-impact) | same sentences with "memory" / "the memory index" | `validation_text.go`, `status.go` |
| `learningsNotice()` deferred-setting diagnostic on `learnings.enabled` ("learnings are enabled: manual learning reads and explicit record/update are supported, but automatic harvest, index rendering, capacity checks, and promotion are deferred in Go v1") | same notice on `memory.enabled`, reworded with "docket memory" / "memories"; the deferral list stays true until the two follow-up changes land (they narrow and then delete it) | config diagnostic |

The `finding-catalog.txt` golden (`internal/app/testdata/`) and any schema or status goldens are
regenerated to match. The four generic registry codes used by the ops (`empty-hook`, `empty-apply`,
`empty-war_story`, `invalid-topics`) keep their names; only registry comments that say "learning" change.

### Paths and files

| Old | New |
|---|---|
| `<changes_dir>/learnings/` (115 memories + `README.md`, on the metadata branch) | `<changes_dir>/memory/` — moved by the human step below |
| `<changes_dir>/LEARNINGS.md` (pointer stub) | deleted (human step below) |
| `skills/docket-convention/references/learnings.md` | `skills/docket-convention/references/memory.md` (and its embedded twin; `manifest.json` entry) |
| `internal/repository/testdata/corpus/docs/changes/learnings/…` | `…/memory/…` (update `PROVENANCE.txt`) |
| `internal/render/testdata/records/learning.golden.md` | `memory.golden.md` (update `PROVENANCE.md`) |
| `testdata/repositories/documents/learning-frontmatter-anchored-read.md` | `memory-frontmatter-anchored-read.md` |
| `internal/cli/learning.go`, `learning_test.go` | `memory.go`, `memory_test.go` |
| `internal/app/learning_ops.go`, `learning_ops_test.go` | `memory_ops.go`, `memory_ops_test.go` |
| `internal/domain/learning.go`, `learning_test.go` | `memory.go`, `memory_test.go` |
| path literals `docs/changes/learnings/...` in tests (`workflow_integration_test.go`, `derived_views_test.go`, `repomigration_integration_test.go`, `validation_text_test.go`, `implementation_context_test.go`, `finding-catalog.txt`) | `docs/changes/memory/...` |

### Go identifiers (by rule; every one in production and test code)

Production:
- `app/learning_ops.go`: `OperationLearningRecord→OperationMemoryRecord`, `OperationLearningUpdate→OperationMemoryUpdate`, `ReasonLearningsDisabled→ReasonMemoryDisabled`, `LearningRecordRequest→MemoryRecordRequest`, `LearningUpdateRequest→MemoryUpdateRequest`, `LearningResult→MemoryResult`, `newLearningResult→newMemoryResult`, `learningReceipt→memoryReceipt`, `learningRecordPayload→memoryRecordPayload`, `learningRecordSemanticPayload→memoryRecordSemanticPayload`, `learningsDir→memoryDir` (function and field), `requireLearningsEnabled→requireMemoryEnabled`, `LearningRecordOp→MemoryRecordOp`, `LearningUpdate→MemoryUpdate`, `learningPreflightRefusal→memoryPreflightRefusal`, `learningFinding→memoryFinding`, `decodeLearningReceipt→decodeMemoryReceipt`, `validateLearningRecordShape→validateMemoryRecordShape`, `validateLearningUpdateShape→validateMemoryUpdateShape`, `validateLearningSections→validateMemorySections`, `learningRecordOp→memoryRecordOp`, `learningUpdateOp→memoryUpdateOp`, `learningSlugAtPath→memorySlugAtPath`, `refuseLearning→refuseMemory`.
- `app/implementation_context.go`: `ContextLearningEntry→ContextMemoryEntry`, `learningEntries→memoryEntries`, field `Learnings→Memories`.
- `app/schema_registry.go`, `status.go`, `status_result.go` (`StatusSummary.Learnings→Memories`), `status_human.go`, `status_git.go` (`learnPfx→memoryPfx`, corpus prefix `learnings→memory`), `planning.go`, `validation_text.go`, `config.go`: follow the renamed names.
- `app/finding_codes.go` comments; `finding_codes_test.go`'s constructor regex (`learningFinding→memoryFinding`).
- `cli/learning.go`, `cli/root.go`, `cli/change.go` comment: `newLearningCommand→newMemoryCommand`, `learningCmd→memoryCmd`.
- `config/config.go`: type `Learnings→Memory`, field `Effective.Learnings→Memory` (`json:"memory"`); `config/defaults.go`, `config/resolve.go`: follow; `config/capability.go`: `learningsNotice→memoryNotice`.
- `domain/entities.go`: `LearningSpec→MemorySpec`, `Learning→Memory`, `NewLearning→NewMemory`, `DerivedLearningsIndex→DerivedMemoryIndex` (`"memory-index"`), `RepositoryPolicy.LearningsEnabled→MemoryEnabled`.
- `domain/findings.go`: `EntityLearning→EntityMemory` (`"memory"`).
- `domain/learning.go`: `LearningCatalog→MemoryCatalog` (field `Findings→Memories`), `LearningCandidates→MemoryCandidates`, `FilterLearnings→FilterMemories`.
- `domain/snapshot.go`: `SnapshotSpec.Learnings→Memories`, `learnings→memories`, `learningIndex→memoryIndex`, methods `Learning→Memory`, `Learnings→Memories`.
- `domain/types.go`: comments only (`PromotionState` keeps its name).
- `render/record.go`: `NewLearningRecord→NewMemoryRecord`, `LearningRecord→MemoryRecord`; `render/section.go`: `LearningOwnedHeadings→MemoryOwnedHeadings`.
- `repository/input.go`: `KindLearning→KindMemory` (`"memory"`); `repository/build.go`: `decodeLearning→decodeMemory`, locals; `repository/decode.go`: `CodeLearningPromotionUnknown→CodeMemoryPromotionUnknown`, `learningWire→memoryWire`, `decodeLearning→decodeMemory`, `derivedKindByPath` (`README.md` in a directory named `memory`; the `LEARNINGS.md` case is removed); `repository/validate.go`: the six `CodeLearning*→CodeMemory*`, `learningRef→memoryRef`, `validateLearnings→validateMemories`, `learningPromotion→memoryPromotion`, `learningSlugs→memorySlugs`.
- `repository/transaction/scope.go`: `EntityLearning→EntityMemory`, `Learnings→Memories`.
- `app/status_git.go:isDerivedIndex`: drop `LEARNINGS.md` from the set.

Tests: every test and helper name containing `Learning`/`learning` follows the same rule
(`learning_ops_test.go`'s ten `TestLearning*` tests and nine helpers, `change_integration_test.go`'s
five `TestIntegrationChangeAuthoringLearning*` tests, `implementation_context_test.go`,
`validation_text_test.go:fxLearning`, `cli/learning_test.go`'s seven tests, `cli/revision_rename_test.go`'s
`learning.update` row, `domain/learning_test.go`, `domain/entities_test.go`, `domain/snapshot_test.go`,
`render/record_test.go`, `repository/{decode,validate,build}_test.go`, `repository/transaction/*_test.go`,
`config/*_test.go`). The build re-derives this list from a whole-repo grep rather than trusting it.

Comments that cite a memory by slug ("(learning probe-error-is-not-clean-absence)", "LEARNINGS: …",
"learnings: idempotency-keying"; ~65 production lines, ~54 test lines, ~20 in `tests/` and `scripts/`)
become "(memory <slug>)". They are comments, so nothing checks them; rename them for consistency in the
same sweep.

### Prose (each skill, agent and cursor rule has an embedded twin; regenerate with `go generate ./internal/assets/`)

- `skills/docket-convention/SKILL.md`: config block (`memory:` / `enabled: true`), layout lines (drop the
  `LEARNINGS.md` line; `memory/` directory with "one memory per file"), the results-artifact paragraph's
  "…or learning automatically" → "…or memory automatically" (wording only; the follow-up agents change
  rewrites it), and the `### Learnings ledger` section → `### Docket memory`.
- `skills/docket-convention/references/memory.md` (renamed): headings "Docket memory — full mechanics",
  "Memory-file frontmatter", "Recording a memory — create / extend, never merge"; "## Promotion — the
  shrink valve" and "## Off switch" keep their text (a guard binds them, below).
- `skills/docket-status/SKILL.md` `### Learnings` → `### Docket memory`; `docket-implement-next`
  (SKILL.md and `references/results-artifact.md`), `docket-auto-groom`, `docket-groom-next`,
  `docket-brainstorm`, `docket-review`, `docket-build-task`: wording only.
- `agents/docket-plan-writer.md`, `agents/docket-brainstorm-consultant.md`, and `cursor-rules/dispatch/docket-{plan-writer,brainstorm-consultant,review-lean,review-standard,review-deep}.md`; regenerate the per-harness goldens (`internal/harness/{claude,cursor,opencode}/testdata/golden/*.md`, codex `*.toml`).
- `.docket.example.yml` section "learnings — the learnings ledger" → "memory — docket memory".
- `AGENTS.md` (`CLAUDE.md` is a symlink): the opening paragraph's "learnings ledger on the `docket`
  branch, and the docket-convention skill's *Learnings ledger* section" → "docket memory … *Docket memory*
  section". This edits a pointer, not a promoted rule.
- `README.md` ("Promoting a learning. Findings graduate…").
- Living docs: `docs/README.md`, `docs/concepts/memory.md` (retitle "Docket memory and ADRs"),
  `docs/concepts/README.md`, `docs/concepts/two-branches.md`, `docs/guide/remembering-why.md` ("## The
  learnings ledger" → "## Docket memory"), `docs/guide/README.md`, `docs/guide/capturing-work.md`,
  `docs/guide/where-the-metadata-lives.md`, `docs/reference/cli.md`, `docs/reference/config-keys.md`,
  `docs/reference/glossary.md` (the "Learnings / finding / promotion" entries and anchors, the
  `learnings.enabled` entry, `--request finding.json` examples; leave the ~35 validation-finding hits),
  `docs/comparison/ai-native-sdlc-playbook.md`, `docs/release/upgrading-from-bash.md` (the inert-cap row
  becomes an obsolete-key row). `docs/release/v1.0.0/release-notes.md` is a point-in-time record: leave it.
  Docs describe current behavior only: no change or PR citations.

### Guards that bind the old prose (update with the prose)

- `internal/repoguard/prose_contracts_test.go`: `test_learnings_ledger` (requires `### Learnings ledger`
  and "will the agent know to search for this?"), `align_0502_publish_learnings_groom` (requires
  `` `learning.record` ``, `` `learning.update` ``, `### Learnings ledger`; requires `learnings.cap`
  absent; binds `references/learnings.md`), `change_0510` phrase, `align_0502_one_layout` on
  `references/learnings.md`. Rename sentinels and their bound strings; keep the cap-absent assertion
  (now for both `learnings.cap` and any `memory.cap`).
- `internal/repoguard/private_instructions_docs_test.go`: `privatePromotionSection` file path.
- `internal/repoguard/budgets_test.go`: the `references/learnings.md` budget row moves to `memory.md`.
- `internal/repoguard/docs_alignment_test.go`: positive control "raise learnings.cap" and the
  `learnings.enabled` negative control move to the new spelling.
- `internal/config/example_correspondence_test.go`: `documentedUnsupported` will flag a `learnings:`
  section left in the example; there must be none.

## Retiring the old config keys

Both `learnings.enabled` and `learnings.cap` become **decode-only obsolete tombstones**, the
`finalize.skip_results_only_delta` / `reclaim.lease_ttl` shape (a `dispObsolete` schema row plus a
`case` in `layerDecoder.decodeLeaf` that emits a `CodeObsoleteSetting` warning with the remedy
"remove `learnings.<key>` from <file>" — for `learnings.enabled`, "rename it to `memory.enabled`" — and
returns before the key reaches `res.declared`). A repository that had `learnings.enabled: false`
therefore gets docket memory back on: the old value is dropped, not carried over. The warning says so
plainly: "`learnings.enabled` was renamed to `memory.enabled` and is ignored; docket memory is on unless
you set `memory.enabled: false`". No migration code: `metadata_branch`'s
`reposetup` migration half is not copied. `memory.enabled` gets the old key's schema row (bool, default
`true`, any scope, supported). There is no `memory.cap`.

Tombstoning both retires the whole `learnings:` section, so no inert key keeps a dead section name
alive. Update the inert-cap tests and fixtures (`four-layer-collision`, `invalid/wrong-type`, and the
`decode`, `resolve`, `capability`, `schema`, `fixtures`, `setting_paths` tests) to assert the obsolete
warning instead, and add a tombstone test beside `obsolete_metadata_branch_test.go`.

**This conflicts with ADR-0129's Decision 9** ("config keys, agent names and frontmatter fields are never
renamed", because a renamed key is silently ignored as unknown). The tombstone removes that risk: an old
key warns with the new name. Record the deviation in a new ADR that narrows Decision 9 (see *Decided with the owner*).

## Retired-vocabulary seal

Append rows to `internal/repoguard/retired_vocabulary_test.go`'s `retiredVocabulary` for the retired
spellings, so they can't creep back into maintained surfaces: `learning.record`, `learning.update`
(operation ids), `learning record`, `learning update` (CLI spellings), `docket learning`. Do **not** seal
`learnings.enabled` / `learnings.cap`: the tombstones must keep those literals in Go, and a kept
exception would need its own mutation tests (ADR-0129 Decision 10) for little gain. Mutation-test each
new row (reintroduce the token on a maintained surface, watch it redden).

## The metadata-branch move (a human step)

The feature branch never touches metadata, so the directory move is a human step right after the merge
and the binary rebuild, in every repository whose metadata branch has a `learnings/` directory:

```
git -C <metadata worktree> mv <changes_dir>/learnings <changes_dir>/memory
git -C <metadata worktree> rm <changes_dir>/LEARNINGS.md
git -C <metadata worktree> commit -m "docket: rename learnings to memory"
git -C <metadata worktree> push
```

Between the binary rebuild and this commit, the new binary finds no `memory/` directory and reads an
empty store: harmless, since nothing writes memories in that window (the follow-up changes that add
automatic writes are not built yet), and `docket status` simply counts zero. The move keeps `README.md`
(still carrying the old header; the next change's renderer rewrites it).

The results file lists this step under `## Human actions and testing` as **Important**, with the exact
commands, so it is done right after the merge. The change carries no `hold`: a hold only keeps a change
out of autonomous building, and this step happens after the merge, not before the build.

## Out of scope

- Registering `memory-disabled` and `not-a-memory` in `AllFindingCodes` (they are unregistered today; a
  pre-existing gap, not this rename's).
- Any behavior: index rendering, `promotion_state` on record, harvest checks, agents.
- Historical records and frozen legacy captures (listed in the naming rule).

## Tests

The whole suite at the build gate (`build.test_command`), the budget report read even when green, and:
- a whole-repo grep (excluding the historical set) finds no `learning`/`Learning`/`LEARNINGS` outside the
  tombstones, the seal table, and comments that explain the rename;
- tombstone tests for both keys, in every layer;
- the new seal rows' mutation tests;
- the embedded bundle and all harness goldens regenerated and matching.

## Approaches considered

- **Rename now vs later.** Now: the two follow-up changes would otherwise create new `learnings-*` names
  (two agents, a status line, an index renderer) only to rename them weeks later.
- **One rename change vs folding into the revival.** A separate change, landing first: a 1,300-hit
  mechanical diff mixed into new behavior can't be reviewed line by line.
- **Item name.** "lesson", "insight", "note", "entry", "fact", "takeaway", "strategy" and "bullet" were
  weighed against comparable systems (Claude Code, ChatGPT, Windsurf, mem0, Copilot: "memory"; A-MEM:
  "note"; ExpeL: "insight"; ACE: "bullet"; ReasoningBank: "memory item"; Zep: "fact"; Letta: "block" /
  "passage") and against docket's own vocabulary ("note", "entry", "fact", "item" are already heavily
  used). "A memory" in "docket's memory store" was chosen.
- **Keeping the old key pinned vs tombstoning.** Tombstoning, per the owner's standing preference to reset
  names rather than pin legacy ones when nothing else depends on them.

## Decided with the owner

- **ADR-0129 Decision 9.** Record a new ADR (via `docket-adr` during the build) that narrows Decision 9:
  a config key may be renamed when the old key becomes an obsolete tombstone whose warning names the new
  key. Agent names and memory-file frontmatter fields stay unrenamed, as Decision 9 says.
- **The metadata move.** A named, Important human step in the results file, right after the merge; no
  hold, no detector, no migration operation.
