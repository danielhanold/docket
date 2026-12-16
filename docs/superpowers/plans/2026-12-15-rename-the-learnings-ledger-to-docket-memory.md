<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0595 — Rename the learnings ledger to docket memory](../../changes/archive/2026-12-16-0595-rename-the-learnings-ledger-to-docket-memory.md)**
<!-- docket:backlink:end -->

# Rename the learnings ledger to docket memory Implementation Plan

> **For agentic workers:** executed by `docket-build` (task-by-task under the `docket-build-task` contract). Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rename docket's "learnings ledger" to **docket memory** (one item: **a memory**) across the CLI, operation ids, wire values, finding codes, Go identifiers, config, skills, agents, docs, and guards, with no behavior change beyond retiring the `learnings.*` config keys as obsolete tombstones and dropping the `LEARNINGS.md` stub's classification.

**Architecture:** A mechanical rename, split so each task leaves a green tree: config first (the key that every other surface names), then the store model and its wire values (domain, repository, transaction, render, plus the two app-side path classifiers that must agree with them), then the operations and CLI surface, then the prose and its guards, then the slug-citing comment sweep, and last the retired-vocabulary seal and a closing whole-repo grep. Every site list in the spec is a starting point; each task re-derives its sites from a whole-repo grep.

**Tech Stack:** Go (stdlib, cobra, yaml.v3); Markdown skills, agents, and cursor rules mirrored into `internal/assets/embedded/tree` by `go generate ./internal/assets/`; per-harness goldens rewritten with each harness package's `-update` test flag.

**Spec:** `docs/superpowers/specs/2026-12-16-rename-the-learnings-ledger-to-docket-memory-design.md` (on the metadata branch; read it from the metadata worktree `.docket/`). Its *Naming rule* and *Token table* are the authority for every old → new spelling; this plan does not repeat the table.

## Global Constraints

- **Naming rule (spec, verbatim in effect):** the store, the config switch, the directory, and the index are `memory` (singular); one item is `memory`, a collection or count is `memories`; agent-facing prose never says a bare "memory" for the store, it says "docket memory"; "finding" in the lesson sense becomes "memory", "finding" in the validation sense is untouched (`learningFinding()` → `memoryFinding()`, it stays a validation-finding constructor).
- **Never renamed:** memory-file frontmatter fields (`slug`, `hook`, `topics`, `changes`, `created`, `updated`, `promotion_state`, `promoted_to`), the `## Apply` / `## War story` headings, request JSON keys, agent names, `PromotionState`, and the four generic registry codes `empty-hook`, `empty-apply`, `empty-war_story`, `invalid-topics`.
- **Never edited (historical or frozen):** `docs/superpowers/**`, `docs/changes/**`, `docs/results/**`, `docs/adrs/**`, `docs/release/v1.0.0/**`, `internal/install/legacydata/**`, `internal/install/testdata/legacy/**`, `internal/export/testdata/corpus/**`, and the CONTENT of every sample under `testdata/repositories/**` (the `testdata/README.md` rule: never edit a sample to make a test pass; change the test's expectation instead). The only sample-tree edits allowed are the file renames and `PROVENANCE` updates the spec's *Paths and files* table names.
- **English-verb "learning" stays** (e.g. `internal/harness/dispatch.go`'s "without every adapter learning the new spelling"). Classify each hit; never sed blindly.
- **Re-derive sites, never trust a list:** each task starts from `git grep -n -i -E 'learning|LEARNINGS'` scoped to its surface, minus the frozen set above. Run sweeps under explicit `bash -c` (zsh does not word-split) and verify with `git grep` or `command grep` (the shell's `grep` is ugrep and strips `./`). Assert on effect (`git diff --stat`, a re-grep count), never on a loop's exit status.
- **Docs describe current behavior only:** no change or PR citations in living docs (`TestLivingDocsAlignment`). Cross-references anchor on symbols or quoted clauses, never line numbers.
- **Skills hard-code no `docket <family> <verb>` invocation** (`internal/repoguard/capability_surface_test.go`); prose names operations as "the `memory.record` operation".
- Every edit to `skills/`, `agents/`, `cursor-rules/`, or `.docket.example.yml` is mirrored with `go generate ./internal/assets/` **in the same commit**; every agent or cursor-rule edit also rewrites the harness goldens in the same commit: `go test ./internal/harness/claude ./internal/harness/codex ./internal/harness/cursor ./internal/harness/opencode -update -count=1`, then re-run without `-update` to confirm.
- Every skill whose size moves gets its `internal/repoguard/budgets_test.go` row set to the exact new line/word counts with a leading `0595: <what> (old -> new);` note, per that table's convention.
- Every new or rebound guard is mutation-tested: `cp f f.bak; <mutate>; go test … -count=1` (must redden); `mv -f f.bak f`. Never restore with `git checkout --` (it discards uncommitted work).
- Go test cache is defeated with `-count=1` on every verification run.
- `.docket.yml` and docket's real `.docket.local.yml` / global config carry no `learnings:` key; do not add `memory:` to `.docket.yml`.
- Commit subjects: `refactor(memory): …` (shared repository; the subject may describe the rename plainly).
- The ADR narrowing ADR-0129 Decision 9 is **not** a build task (see *Parent hand-off*). The metadata-branch directory move is a human step, never done by the build.

## Review Focus

1. **A repository whose metadata branch still has `learnings/` (the window before the human move).** The new binary must read an empty store without error: no memory records, no finding that misreads `learnings/*.md` or `LEARNINGS.md` as a broken record, `summary.memories == 0`. Task 2's `TestClassifyCorpusPathMemoryDirectory` and `TestDerivedKindByPathMemory` pin it.
2. **`learnings.enabled: false` in a machine-local or global layer.** The value is dropped, docket memory is on, and the warning names `memory.enabled` and says memory is on. A reader expects the old key never to override the new one: `learnings.enabled: true` beside `memory.enabled: false` leaves memory off. Task 1's `TestLearningsKeysAreObsoleteTombstones` and `TestMemoryEnabledIgnoresOldKey` pin both.
3. **A wrong-typed old key (`learnings: {cap: many}`, the `invalid/wrong-type` sample).** It keeps failing its type check exactly as the `reclaim.*` tombstones do (validation runs before the obsolete case); the tombstone must not swallow the type error or turn it into a resolved value. Task 1 keeps `fixtures_test.go`'s `{"invalid/wrong-type", CodeInvalidType}` row green unchanged.
4. **A stray `memory.cap`.** No `memory.cap` row exists; a user who guesses one gets the ordinary `unknown-key` diagnostic, never a silent accept. Task 1's `TestNoMemoryCap` pins it.
5. **An old spelling creeping back** (`learning.record` in a skill, `docket learning` in a test script, an old op id in the live catalog). Task 6's seal rows catch it on every maintained surface and in the live capability catalog; each row is mutation-tested.

---

### Task 1: Config — `memory.enabled` and the `learnings.*` tombstones

**Build tier:** premium — config is upstream of every skill's startup; a wrong layer rule or a tombstone that leaks the old value is correctable but silently changes behavior on machines no test sees.

**Files:**
- Modify: `internal/config/schema.go` (the `// 11-12: learnings.` rows), `decode.go` (`decodeLeaf` switch), `config.go` (`Effective.Learnings`, type `Learnings`), `defaults.go`, `resolve.go`, `capability.go` (`learningsNotice`)
- Create: `internal/config/obsolete_learnings_test.go`
- Modify tests: `internal/config/{schema,decode,resolve,capability,fixtures,setting_paths,defaults,fs,unsupported_key_shapes,example_correspondence}_test.go` (whatever the grep finds)
- Modify consumers of the renamed field: `internal/app/config.go` (the `leafLine("learnings.enabled", …)` row), `internal/app/status_git.go`, `internal/app/learning_ops.go`, `internal/repository/build.go`, and any other `eff.Learnings` / `cfg.Learnings` site (`git grep -n '\.Learnings\.Enabled'`); `internal/app/config_test.go`, `internal/app/status_corpus_test.go`
- Modify prose that names the key (every `learnings.enabled` / `learnings.cap` / `learnings:` key spelling on a living-doc root): `.docket.example.yml` (section header "memory — docket memory", key `memory:` / `enabled:`), `docs/reference/config-keys.md`, `docs/reference/glossary.md` (the `learnings.enabled` entry and its TOC anchor), `docs/release/upgrading-from-bash.md` (the inert-cap row becomes an obsolete-key row for `learnings.enabled` and `learnings.cap`), `skills/docket-convention/SKILL.md` config block and gate mentions, `skills/docket-convention/references/learnings.md`, `skills/docket-status/SKILL.md`, `skills/docket-implement-next/references/results-artifact.md`, plus any other site `TestLivingDocsAlignment` flags
- Modify guards: `internal/repoguard/docs_alignment_test.go` (positive control "raise learnings.cap" stays a flagged example since the key is now obsolete; the negative control `"learnings.enabled"` becomes `"memory.enabled"`), `internal/repoguard/prose_contracts_test.go` (the `align_0502_publish_learnings_groom` absent lists: keep `learnings.cap` absent and add `memory.cap`), `internal/repoguard/budgets_test.go` rows for any resized skill
- Regenerate: `internal/assets/embedded/**` via `go generate ./internal/assets/`

**Interfaces:**
- Produces (Tasks 2–3 rely on these exact names):
  - `type Memory struct { Enabled <same leaf type as Learnings.Enabled> }` in `internal/config/config.go`
  - `Effective.Memory Memory` with tag `json:"memory"` (replaces `Effective.Learnings`, `json:"learnings"`)
  - schema row `memory.enabled`: `kindBool`, `def: true`, `mergeScalar`, `scopeAny`, `dispSupported`, `boolLeaf()` (the old `learnings.enabled` row's shape)
  - tombstone rows `learnings.enabled` (`kindBool`, `boolLeaf()`) and `learnings.cap` (`kindInt`, `intLeaf(0)`), both `mergeScalar`, `dispObsolete`, no `def`
  - `func (c *classifier) memoryNotice()` (replaces `learningsNotice`), path `memory.enabled`
  - `docket config` human row label `memory.enabled`

- [ ] **Step 1: Write the failing tests** in `internal/config/obsolete_learnings_test.go`, mirroring `TestSkipResultsOnlyDeltaIsObsoleteTombstone` (`decode_test.go`) and its helpers (`srcR`, `srcL`, `srcG`, `mustResolve`, `diagsWithCode`, `diagSummary`, `mustSnapshot`, `PreflightMutation`):
  - `TestLearningsKeysAreObsoleteTombstones`: for `learnings.enabled` (`"learnings:\n  enabled: false\n"`, flow `"learnings: {enabled: false}\n"`) and `learnings.cap` (`"learnings:\n  cap: 300\n"`), in each of `srcR`, `srcL`, `srcG`: the path is absent from `res.declared`; exactly one `CodeObsoleteSetting` diagnostic on that path, `SeverityWarning`, `Obsolete`; for `learnings.enabled` the remedy equals `"rename learnings.enabled to memory.enabled in " + src.Name` and the message contains ``renamed to `memory.enabled` and is ignored`` and ``docket memory is on unless you set `memory.enabled: false` ``; for `learnings.cap` the remedy equals `"remove learnings.cap from " + src.Name`; no deferred/shared-setting diagnostics; `PreflightMutation` allowed; the resolved `Effective.Memory.Enabled.Value` is `true` with built-in provenance (the old `false` is dropped).
  - `TestMemoryEnabledIgnoresOldKey`: repository `"memory:\n  enabled: false\n"` plus local `"learnings:\n  enabled: true\n"` → `Memory.Enabled.Value == false`, provenance layer repository; and local `memory.enabled: false` beats repository `memory.enabled: true` (ordinary precedence).
  - `TestNoMemoryCap`: `SettingPaths()` has no `memory.cap`; `"memory:\n  cap: 300\n"` yields one `CodeUnknownKey` diagnostic on `memory.cap`.
  - `TestEffectiveJSONNamesMemory`: `json.Marshal` of a resolved `Effective` contains `"memory":{"enabled"` and no `"learnings"`.
  - `TestMemoryNotice`: with the effective value true (built-in), one `CodeDeferredSetting` notice on path `memory.enabled` whose message says "docket memory" and "memories" and still lists the deferral (automatic harvest, index rendering, capacity checks, promotion); with `memory.enabled: false`, none.

- [ ] **Step 2: Run them to verify they fail**

Run: `go test ./internal/config/ -run 'TestLearningsKeys|TestMemoryEnabled|TestNoMemoryCap|TestEffectiveJSON|TestMemoryNotice' -count=1`
Expected: FAIL to compile (`Effective.Memory` undefined).

- [ ] **Step 3: Implement** the schema rows (replace the `// 11-12: learnings.` block with the `memory.enabled` row and the two tombstone rows, with a comment in the `reclaim.*` style saying why they are obsolete and that `learnings.enabled` was renamed); a `case "learnings.enabled":` and a `case "learnings.cap":` in `decodeLeaf` after the type check, each emitting the warning above and returning before `res.declared`; rename the config type, field, defaults line, resolve `assign` path, and notice. Then update every consumer the compiler names, the `docket config` row, and the existing config/app tests whose expectations the rename changes: the four-layer-collision `learnings.cap` provenance test becomes one obsolete warning per declaring layer (the `reclaim.lease_ttl` collision assertion beside it is the precedent); `example-activated` gains the expected obsolete warnings; the deferred-setting notice expectations move to `memory.enabled` (`fixtures_test.go`, `status_corpus_test.go`); `schema_test.go`'s int-leaf validation cases may keep `learnings.cap` (its validator is unchanged) or move to another int row — either is fine. Do not edit any sample under `testdata/repositories/`.

- [ ] **Step 4: Fix the prose the schema change now flags.** Run `go test ./internal/repoguard/ -run 'TestLivingDocsAlignment|TestExampleCorrespondence' -count=1` and `go test ./internal/config/ -run Example -count=1`; change each flagged site to the `memory.enabled` spelling (minimal wording only; the broader vocabulary sweep is Task 4). Rewrite `.docket.example.yml`'s section as `memory:` / `enabled:` under the header "memory — docket memory" (no `cap`). Update the two `docs_alignment_test.go` controls and the `prose_contracts_test.go` absent lists as listed above. `go generate ./internal/assets/`; update any budget row that moved.

- [ ] **Step 5: Mutation-test the tombstones.** Delete the `case "learnings.enabled":` arm (backup copy first): `TestLearningsKeysAreObsoleteTombstones` and `TestMemoryEnabledIgnoresOldKey` must redden (the old key becomes an unknown key or leaks). Restore with `mv -f`. Repeat for the `learnings.cap` arm.

- [ ] **Step 6: Verify**

Run: `go build ./... && go vet ./internal/config/ ./internal/app/ ./internal/repository/ && go test ./internal/config/ ./internal/app/ ./internal/repository/ ./internal/repoguard/ ./internal/assets/ -count=1`
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add -A internal/config internal/app internal/repository internal/repoguard internal/assets .docket.example.yml skills docs
git commit -m "refactor(memory): rename learnings.enabled to memory.enabled and retire the learnings keys"
```
(Stage only files this task changed; check `git status --short` before committing.)

---

### Task 2: The store model — domain, repository, transaction, render, and the `memory/` directory

**Build tier:** standard — wide but mechanical; the compiler and the existing tests catch most mistakes, and the directory-classification pair must move together.

**Files:**
- Rename (`git mv`): `internal/domain/learning.go` → `memory.go`, `internal/domain/learning_test.go` → `memory_test.go`; `internal/render/testdata/records/learning.golden.md` → `memory.golden.md`; `internal/repository/testdata/corpus/docs/changes/learnings/` → `…/memory/`; `testdata/repositories/documents/learning-frontmatter-anchored-read.md` → `memory-frontmatter-anchored-read.md`
- Modify: `internal/domain/{entities,findings,snapshot,types}.go`, `internal/repository/{input,build,decode,validate}.go`, `internal/repository/transaction/scope.go`, `internal/render/{record,section}.go`, and their tests (`domain/{entities,snapshot,findings}_test.go`, `repository/{decode,validate,build}_test.go`, `repository/transaction/*_test.go`, `render/record_test.go`)
- Modify (the app-side pair that must agree with the repository's classification): `internal/app/status_git.go` (`corpusPrefixes`, `classifyCorpusPath`, `learnPfx` → `memoryPfx`, `isDerivedIndex` drops `LEARNINGS.md`), the `"learnings"` path literal inside `learningsDir` in `internal/app/learning_ops.go` (literal only; the function rename is Task 3)
- Modify every app/cli call site the identifier renames reach, by identifier only (`snap.Learnings()` → `snap.Memories()`, `domain.EntityLearning` → `domain.EntityMemory`, `repository.KindLearning` → `repository.KindMemory`, the `CodeLearning*` constants, `render.NewLearningRecord`, etc.)
- Modify app tests whose paths or wire strings change: every `docs/changes/learnings/…` literal (`git grep -n 'changes/learnings' -- '*.go'`), assertions on `"learning"` record/entity kinds and `learning-*` codes
- Regenerate: `internal/app/testdata/finding-catalog.txt` via `go test ./internal/app/ -run TestFindingCatalogGolden -update -count=1`
- Update provenance: `internal/repository/testdata/corpus/PROVENANCE.txt`, `internal/render/testdata/records/PROVENANCE.md`, `testdata/repositories/documents/PROVENANCE.md` (file names and the directory name only)

**Interfaces:**
- Consumes: Task 1's `Effective.Memory.Enabled`.
- Produces (Task 3 relies on these exact names; the full list is the spec's *Go identifiers* section): `domain.Memory`, `domain.MemorySpec`, `domain.NewMemory`, `domain.MemoryCatalog` (field `Memories`), `domain.MemoryCandidates`, `domain.FilterMemories`, `domain.DerivedMemoryIndex = "memory-index"`, `RepositoryPolicy.MemoryEnabled`, `domain.EntityMemory = "memory"`, `SnapshotSpec.Memories`, `Snapshot.Memory(slug)`, `Snapshot.Memories()`; `render.NewMemoryRecord`, `render.MemoryRecord`, `render.MemoryOwnedHeadings`; `repository.KindMemory = "memory"`, `repository.CodeMemoryPromotionUnknown = "memory-promotion-unknown"`, `CodeMemorySlugInvalid = "memory-slug-invalid"`, `CodeMemoryFilenameMismatch = "memory-filename-mismatch"`, `CodeMemorySlugDuplicate = "memory-slug-duplicate"`, `CodeMemoryTopicInvalid = "memory-topic-invalid"`, `CodeMemoryPromotionDestination = "memory-promotion-destination-invalid"`, `CodeMemoryReferenceDangling = "memory-reference-dangling"`; `transaction.EntityMemory`, `transaction.Memories`. The memory directory is `<changes_dir>/memory/`; its index is `<changes_dir>/memory/README.md`.

- [ ] **Step 1: Write the failing tests**
  - `TestDerivedKindByPathMemory` (`internal/repository/decode_test.go`): `derivedKindByPath` returns `domain.DerivedMemoryIndex` for `docs/changes/memory/README.md`, `domain.DerivedOther` for `docs/changes/LEARNINGS.md` and `docs/changes/learnings/README.md`, `domain.DerivedBoard` for `docs/changes/BOARD.md`; and `string(domain.DerivedMemoryIndex) == "memory-index"`.
  - `TestMemoryWireValues` (`internal/repository/validate_test.go`): the seven codes above equal their exact strings; `string(repository.KindMemory) == "memory"`; `string(domain.EntityMemory) == "memory"`.
  - `TestClassifyCorpusPathMemoryDirectory` (`internal/app/status_git_test.go`): with memory enabled, `docs/changes/memory/a.md` → `(KindMemory, LocationLedger, true)`; `docs/changes/memory/README.md`, `docs/changes/learnings/a.md`, `docs/changes/learnings/README.md`, `docs/changes/LEARNINGS.md` → `ok == false`; `corpusPrefixes` contains `docs/changes/memory` and no `docs/changes/learnings`; with memory disabled, `docs/changes/memory/a.md` → `ok == false`.

- [ ] **Step 2: Run them to verify they fail**

Run: `go test ./internal/repository/ ./internal/app/ -run 'TestDerivedKindByPathMemory|TestMemoryWireValues|TestClassifyCorpusPathMemoryDirectory' -count=1`
Expected: FAIL to compile (undefined `DerivedMemoryIndex`, `KindMemory`).

- [ ] **Step 3: Rename** the identifiers (prefer `gopls rename`, which updates callers across packages; otherwise word-bounded edits checked by `go build ./...` after each package), the wire values, the file and fixture names, and `derivedKindByPath` (a `README.md` whose directory is `memory` is the memory index; the `LEARNINGS.md` case is removed). Update test and helper names in these packages by the naming rule, and the comments inside the files this task touches. Regenerate the finding catalog golden.

- [ ] **Step 4: Verify**

Run: `go build ./... && go vet ./... && go test ./internal/domain/... ./internal/repository/... ./internal/render/... ./internal/app/ -count=1`
Expected: PASS. Then `git grep -n -E 'KindLearning|EntityLearning|DerivedLearningsIndex|CodeLearning|LearningCatalog|NewLearning|LearningOwnedHeadings|LearningsEnabled|changes/learnings|learnings-index|"learning-' -- '*.go'` returns nothing (the remaining `"learning"` literals in `validation_text.go`, `cli/learning.go`, and `install.go` are Task 3's).

- [ ] **Step 5: Commit**

```bash
git add -A internal/domain internal/repository internal/render internal/app internal/cli testdata/repositories/documents
git commit -m "refactor(memory): rename the learning store model to memory"
```

---

### Task 3: Operations and CLI — `memory.record`, `memory.update`, `docket memory`

**Build tier:** standard — mechanical renames of wire-visible strings across the app and cli packages; every string is pinned by an existing or new test.

**Files:**
- Rename (`git mv`): `internal/app/learning_ops.go` → `memory_ops.go`, `learning_ops_test.go` → `memory_ops_test.go`; `internal/cli/learning.go` → `memory.go`, `learning_test.go` → `memory_test.go`
- Modify: `internal/app/{memory_ops,implementation_context,schema_registry,status,status_result,status_human,planning,validation_text,finding_codes}.go`, `internal/cli/{memory,root,change,install}.go`, and the tests: `internal/app/{memory_ops,change_integration,implementation_context,validation_text,shadow,schema_tags,schema_revision,planning,status_human,finding_codes,status_corpus}_test.go`, `internal/cli/{memory,revision_rename}_test.go` (whatever the grep finds)
- Regenerate: `internal/app/testdata/finding-catalog.txt` (`-update`, as in Task 2)

**Interfaces:**
- Consumes: Task 2's domain/repository names; Task 1's `Effective.Memory.Enabled`.
- Produces (prose in Task 4 and the seal in Task 6 name these): operation ids `memory.record`, `memory.update`; CLI group `docket memory` with verbs `record` and `update`; install command keys `memory`, `memory record`, `memory update`; refusal reasons `memory-disabled` (`ReasonMemoryDisabled`) and `not-a-memory`; status JSON `summary.memories`, `records[].kind: "memory"`, `findings[].entity_kind: "memory"`; `context.implementation` key `memories` (`ContextMemoryEntry`); derived-view kind `memory-index`. Every Go identifier on the spec's `app/learning_ops.go` and `app/implementation_context.go` lines takes its listed new name.

- [ ] **Step 1: Write the failing tests** (rename and re-point the existing ones; add only what is missing):
  - `internal/cli/memory_test.go`: the op-id table becomes `{"record", "memory.record"}`, `{"update", "memory.update"}`; JSON output contains `"operation":"memory.record"`; `docket memory --help` short text is `Record and update docket memories`; `docket memory record --help` contains `Record a new memory`; `docket memory update --help` contains `Update an existing memory`; bare `docket memory` errors `missing command`; `docket learning` is an unknown command.
  - `internal/app/memory_ops_test.go`: the disabled refusal has reason `memory-disabled` and message exactly `memory.enabled is not true; memory record/update are unsupported in this configuration`; a duplicate slug refuses with `a memory with slug "x" already exists`; an update at a missing path refuses with `no memory is present at "…"` and reason `not-a-memory`; commit subjects are `memory <slug> recorded` / `updated` / `unchanged`; error prefixes `memory record:` / `memory update:` where the existing tests reach them.
  - `internal/app/status_human_test.go`: the human status line reads `records: %d adrs, %d memories`.
  - `internal/app/implementation_context_test.go`: the bundle key is `memories`; with memory disabled the warning is exactly `docket memory is disabled in policy; no memory index entries are surfaced`.
  - `internal/app/validation_text_test.go`: entity text `The memory \`<slug>\``, `a memory record`, and the impact sentences say "memory" / "the memory index" per the spec's validation-text row; `status.go`'s parse impact for a memory reads `docket skips the record, so the memory is missing from every check.`

- [ ] **Step 2: Run them to verify they fail**

Run: `go test ./internal/app/ ./internal/cli/ -count=1`
Expected: FAIL (compile errors on renamed identifiers, then string mismatches).

- [ ] **Step 3: Rename** identifiers, operation ids, the cobra group (`Use: "memory"`, help texts above), `install.go`'s three command keys, refusal reasons and messages, commit subjects, error prefixes, the status summary field (`StatusSummary.Memories`, `json:"memories"`), the record-kind comment, the context key and warning, `unnumbered("memory", …)`, every validation sentence, the refusal text "path must name the memory's current canonical record path", `learningFinding` → `memoryFinding` with `finding_codes_test.go`'s constructor regex and the registry comments in `finding_codes.go`; rename test and helper names by the naming rule (`TestLearning*` → `TestMemory*`, `TestIntegrationChangeAuthoringLearning*` → `…Memory*`, `fxLearning` → `fxMemory`, the `learning.update` row in `revision_rename_test.go`); update comments in the files this task renames. Regenerate the finding catalog golden.

- [ ] **Step 4: Check the surfaces that read the catalog.** Run `go test ./internal/repoguard/ ./internal/assets/ -count=1`. If a guard reddens because prose still names `learning.record` / `learning.update` / `docket learning` against the live catalog, fold only that minimal prose op-id edit into this task (with `go generate ./internal/assets/`); otherwise leave all prose to Task 4. The capability catalog shrinks (shorter id and help text), so `TestCapabilitiesPayloadWithinByteBudget` needs no change.

- [ ] **Step 5: Verify**

Run: `go build ./... && go vet ./... && go test ./internal/app/ ./internal/cli/ ./internal/repoguard/ -count=1 && go run ./cmd/docket capabilities --json | command grep -c -E '"(memory\.record|memory\.update)"'`
Expected: tests PASS; the count is 2 or more; `go run ./cmd/docket capabilities --json | command grep -c learning` prints `0`.

- [ ] **Step 6: Commit**

```bash
git add -A internal/app internal/cli
git commit -m "refactor(memory): rename the learning operations and CLI group to memory"
```

---

### Task 4: Prose, docs, agents, and the guards that bind them

**Build tier:** standard — prose edits are simple, but sentinel rebinding is where a rename silently loses coverage (tests grep the copy, not the source).

**Files:**
- Rename (`git mv`): `skills/docket-convention/references/learnings.md` → `references/memory.md` (the generator renames its embedded twin and `manifest.json` entry)
- Modify skills: `skills/docket-convention/SKILL.md` (layout lines: drop the `LEARNINGS.md` line, `memory/` "one memory per file"; the results-artifact paragraph's "…or learning automatically" → "…or memory automatically"; `### Learnings ledger` → `### Docket memory`; the reference link), `references/memory.md` (headings "Docket memory — full mechanics", "Memory-file frontmatter", "Recording a memory — create / extend, never merge"; keep "## Promotion — the shrink valve" and "## Off switch" text), `skills/docket-status/SKILL.md` (`### Learnings` → `### Docket memory`), `skills/docket-implement-next/SKILL.md` and `references/results-artifact.md`, `skills/docket-{auto-groom,groom-next,brainstorm,review,build-task}/SKILL.md` — wording only; every `<changes_dir>/learnings/README.md` becomes `<changes_dir>/memory/README.md`
- Modify agents and rules: `agents/docket-plan-writer.md`, `agents/docket-brainstorm-consultant.md`, `cursor-rules/dispatch/docket-{plan-writer,brainstorm-consultant,review-lean,review-standard,review-deep}.md`
- Modify: `AGENTS.md` (the opening paragraph's pointer: "docket memory on the `docket` branch, and the docket-convention skill's *Docket memory* section"; `CLAUDE.md` is a symlink, do not edit it separately), `README.md` ("Promoting a learning. Findings graduate…" → memory wording)
- Modify living docs: `docs/README.md`, `docs/concepts/memory.md` (retitle "Docket memory and ADRs"), `docs/concepts/README.md`, `docs/concepts/two-branches.md`, `docs/guide/remembering-why.md` ("## The learnings ledger" → "## Docket memory"), `docs/guide/README.md`, `docs/guide/capturing-work.md`, `docs/guide/where-the-metadata-lives.md`, `docs/reference/cli.md` (`docket memory` line), `docs/reference/glossary.md` (the "Learnings / finding / promotion", "Learnings index", "Learnings ledger" entries, their TOC anchors, and the `--request finding.json` examples; leave every validation-sense "finding"), `docs/comparison/ai-native-sdlc-playbook.md`; fix every in-repo link to a renamed heading anchor (`git grep -n -E '#(the-)?learnings' -- docs skills README.md AGENTS.md`)
- Modify guards: `internal/repoguard/prose_contracts_test.go` (rename `test_learnings_ledger` and `align_0502_publish_learnings_groom` sentinels and their bound strings to the new headings and op ids; the `align_0502_one_layout` and other entries bound to `references/learnings.md` move to `references/memory.md`; the bound phrase "…ADR, or learning automatically" becomes "…ADR, or memory automatically"; every other `learning` hit in the file), `internal/repoguard/private_instructions_docs_test.go` (`privatePromotionSection` file path), `internal/repoguard/budgets_test.go` (the `references/learnings.md` row moves to `references/memory.md` and every resized skill row is re-measured)
- Regenerate: `go generate ./internal/assets/`; harness goldens (`internal/harness/{claude,cursor,opencode}/testdata/golden/*.md`, `internal/harness/codex/testdata/golden/*.toml`) with the `-update` command in *Global Constraints*

**Interfaces:**
- Consumes: Task 3's operation ids and CLI group; Task 1's `memory.enabled`; Task 2's `<changes_dir>/memory/` and `memory/README.md`.
- Produces: no code names; Task 6's closing grep expects no `learning` spelling left on these surfaces.

- [ ] **Step 1: Find every guard that binds the prose you will change.** Before editing, `git grep -n -i -F` each old heading and phrase (`Learnings ledger`, `references/learnings.md`, `learning automatically`, `` `learning.record` ``, `will the agent know to search for this?`, …) across `internal/` and `tests/`; list every assert that reads them.

- [ ] **Step 2: Rebind the guards first** (rename sentinels, re-point files, swap the bound strings to the new wording). Run `go test ./internal/repoguard/ -count=1`: the rebound sentinels must FAIL (the prose still says the old words).

- [ ] **Step 3: Edit the prose** per the file list, then `go generate ./internal/assets/` and the harness `-update` command. Re-measure and update budget rows.

- [ ] **Step 4: Mutation-test the rebound sentinels.** For the renamed `### Docket memory` heading sentinel and the moved `references/memory.md` binding: remove the bound text (backup copy), run `go test ./internal/repoguard/ -run TestProseContracts -count=1` (or the owning test name), confirm red, restore with `mv -f`.

- [ ] **Step 5: Verify**

Run: `go test ./internal/repoguard/ ./internal/assets/ ./internal/harness/... ./internal/config/ -count=1`
Expected: PASS. Then `git grep -n -i -E 'learning|LEARNINGS' -- skills agents cursor-rules AGENTS.md README.md .docket.example.yml 'docs/*.md' docs/concepts docs/guide docs/reference docs/comparison` returns nothing, and `docs/release/upgrading-from-bash.md` holds only the obsolete-key row.

- [ ] **Step 6: Commit**

```bash
git add -A skills agents cursor-rules AGENTS.md README.md docs/README.md docs/concepts docs/guide docs/reference docs/comparison internal/assets internal/harness internal/repoguard
git commit -m "docs(memory): rename the learnings ledger to docket memory in skills, agents, and docs"
```

---

### Task 5: Comment sweep — slug-citing comments

**Build tier:** economy — comments only, fully specified, no behavior; nothing checks them.

**Files:**
- Modify: every maintained Go, shell, and script file whose comment cites a memory by slug or names the store — `(learning <slug>)`, `(learnings: <slug>)`, `learning: <slug>`, `LEARNINGS: …`, "repo learning …", "the learning <slug>" — across `cmd/`, `internal/` (including `*_test.go`), `tests/`, and `scripts/` (including `scripts/release-smoke.md`). Find them with `git grep -n -i -E 'learnings?[: ]' -- cmd internal tests scripts ':!internal/install/legacydata' ':!internal/install/testdata/legacy' ':!internal/export/testdata/corpus' ':!internal/repository/testdata/corpus'`.

**Interfaces:**
- Consumes: nothing. Produces: nothing.

- [ ] **Step 1: List the sites** into a scratch file made with `mktemp "${TMPDIR:-/tmp}/memory-sweep.XXXXXX"`, then mark each line slug-citation, store-name, or English verb (keep the English verbs untouched, e.g. `internal/harness/dispatch.go`'s "adapter learning the new spelling").

- [ ] **Step 2: Rewrite** each slug citation as `(memory <slug>)` (keep the slug and the surrounding sentence; a multi-slug citation becomes `(memories: a, b)`), and each store mention as "docket memory". Change only comment text: no string literal, identifier, or test assertion changes in this task. `gofmt -l` must print nothing.

- [ ] **Step 3: Verify**

Run: `go build ./... && go vet ./... && gofmt -l cmd internal && bash -n tests/*.sh scripts/*.sh`
Expected: no output from `gofmt -l`, no syntax errors. The Step 1 grep, re-run, now lists only the English-verb lines and Task 1's tombstone comments. Only comment lines changed in code: `git diff -U0 -- '*.go' '*.sh' | command grep -E '^[+-][^+-]' | command grep -v -E '^[+-]\s*(//|#|\*)'` prints nothing (markdown under `scripts/` is checked by reading its diff).

- [ ] **Step 4: Commit**

```bash
git add -A cmd internal tests scripts
git commit -m "refactor(memory): cite memories by slug in comments"
```

---

### Task 6: Retired-vocabulary seal rows and the closing grep

**Build tier:** standard — the seal's matcher kinds and non-vacuity harness exist; the work is choosing the right kind per row and proving each row reddens.

**Files:**
- Modify: `internal/repoguard/retired_vocabulary_test.go` (append rows to `retiredVocabulary`; add a header paragraph for this family in the existing style; raise `testRetiredTableIntegrity`'s `floor` by the number of rows added)

**Interfaces:**
- Consumes: Task 3's names (the replacements the rows print).
- Produces: five `kindToken` rows, all with `Row: "memory"`:
  - `Old: "learning.record"`, `New: "memory.record"`
  - `Old: "learning.update"`, `New: "memory.update"`
  - `Old: "learning record"`, `New: "memory record"`
  - `Old: "learning update"`, `New: "memory update"`
  - `Old: "docket learning"`, `New: "docket memory"`
  
  Do **not** add rows for `learnings.enabled` or `learnings.cap` (the tombstones keep those literals in Go).

- [ ] **Step 1: Add the rows** and run `go test ./internal/repoguard/ -run TestRetiredVocabularySeal -count=1`. Expected: PASS — `testRetiredNonVacuity` plants each new row on a skill, a shell test, and a Go string literal and must detect all three; `testRetiredMaintainedSurfaces`, `testRetiredGeneratorOutput`, and `testRetiredCatalogVocabulary` must find no live site (if one appears, it is a missed rename from Tasks 3–5: fix it, do not narrow the row).

- [ ] **Step 2: Mutation-test each row on a real maintained surface.** For each of the five, append one line containing the old token to `skills/docket-convention/references/memory.md` (backup copy first), run `go test ./internal/repoguard/ -run TestRetiredVocabularySeal -count=1`, confirm it fails naming that row and its replacement, restore with `mv -f`. For the two op ids, also plant the token in a non-test Go string literal (e.g. a temporary `var _ = "learning.record"` in `internal/cli/memory.go`) and confirm red; restore.

- [ ] **Step 3: Closing whole-repo grep.**

Run: `git grep -n -i -E 'learning|LEARNINGS' -- . ':!docs/superpowers' ':!docs/changes' ':!docs/results' ':!docs/adrs' ':!docs/release/v1.0.0' ':!internal/install/legacydata' ':!internal/install/testdata/legacy' ':!internal/export/testdata/corpus' ':!internal/repository/testdata/corpus' ':!testdata/repositories'`
Expected: every remaining hit is one of: the `learnings.enabled` / `learnings.cap` tombstone rows, decode cases, their tests, and the comments explaining them (`internal/config/`); the two `docs_alignment_test.go` / `example_correspondence_test.go` controls; the seal rows and their header; the obsolete-key row in `docs/release/upgrading-from-bash.md`; English-verb uses. Anything else is a missed rename: fix it in this commit. Paste the classified residue (path:line → reason) into the commit body.

- [ ] **Step 4: Verify**

Run: `go test ./internal/repoguard/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/repoguard/retired_vocabulary_test.go <any missed-rename files>
git commit -m "test(memory): seal the retired learning operation ids and CLI spellings"
```

---

### Build gate

`docket-build` runs the whole suite once at the end with the command `build.test_command` resolves to (read from config). Read the budget report even on a green run (AGENTS.md *Guards and tests*). Also confirm `go generate ./internal/assets/` leaves the tree clean (`git status --short` empty) and the harness goldens match without `-update`.

## Parent hand-off (not build tasks)

- **ADR narrowing ADR-0129 Decision 9.** The parent records it with `docket-adr`: a config key may be renamed when the old key becomes an obsolete tombstone whose warning names the new key (here `learnings.enabled` → `memory.enabled`); agent names and memory-file frontmatter fields stay unrenamed, as Decision 9 says. Rejected: keeping `learnings.enabled` pinned. Relates to ADR-0129 and ADR-0041. Add its id to the change record's `adrs:`.
- **Results file — Important human action, right after the merge and the binary rebuild**, in every repository whose metadata branch has a `learnings/` directory (docket's own included), with the exact commands:

  ```
  git -C <metadata worktree> mv <changes_dir>/learnings <changes_dir>/memory
  git -C <metadata worktree> rm <changes_dir>/LEARNINGS.md
  git -C <metadata worktree> commit -m "docket: rename learnings to memory"
  git -C <metadata worktree> push
  ```

  State plainly that until this runs, the new binary reads an empty store (harmless: nothing writes memories in that window, and `docket status` counts zero), and that the moved `README.md` keeps its old header until the follow-up renderer rewrites it. Also note that a machine-local or global config carrying `learnings.enabled` now gets an obsolete warning naming `memory.enabled` (docket's own config layers carry none).
- **Learnings index path in later dispatches.** After the merge and the move, implement-next's dispatch payloads name `<changes_dir>/memory/README.md`; no build action needed.
