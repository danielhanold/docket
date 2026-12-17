<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0597 — Docket memory: cheap reader and writer agents, wired into finalize, kills, implement-next, and grooming](../../changes/archive/2026-12-17-0597-docket-memory-cheap-reader-and-writer-agents-wired-into-fina.md)**
<!-- docket:backlink:end -->

# Docket memory: cheap reader and writer agents Implementation Plan

> **For agentic workers:** this plan is executed by `docket-build`, task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add two skill-less, cheaply pinned agents. `docket-memory-writer` harvests memories after a finalize closeout or an applied kill. `docket-memory-reader` hands a verbatim memory digest to implement-next, groom-next and auto-groom. Memory work is best-effort everywhere.

**Architecture:** The agents are plain `agents/*.md` sources with no `skills:` line, `worktree-scope: metadata`, rendered for every harness from the built-in model table. The behavior lives in skill prose. The convention's *Docket memory* section states one shared best-effort rule and a new `skip — best-effort` dispatch posture. The convention's memory reference owns the harvest submission procedure. Each writer site and reader site points at those instead of restating them. The standing "automatic harvest is deferred" config notice is deleted.

**Tech Stack:** Go (config tables, harness renderers, repoguard prose tests), Markdown skills and agents, `go generate ./internal/assets/` for the embedded bundle.

**Spec:** `docs/superpowers/specs/2026-12-16-docket-memory-cheap-reader-and-writer-agents-wired-into-fina-design.md` (on the metadata branch; read it from the metadata worktree).

## Global Constraints

- Feature worktree: `/Users/homer/dev/docket/.worktrees/docket-memory-cheap-reader-and-writer-agents-wired-into-fina`. Every path below is relative to it.
- Build gate: `go run ./cmd/docket development test` (the whole suite; run it at the end, never only the focused tests).
- Focused test runs and mutation probes always use `go test -count=1 …`, because a cached result is not evidence.
- Agent short names: `memory-reader`, `memory-writer`. Full names: `docket-memory-reader`, `docket-memory-writer`.
- Pins (copied from each harness's `status` row, except claude's effort):
  - claude `claude-haiku-5-5` / `xhigh`
  - cursor `claude-haiku-5-5-thinking-medium` / `auto`
  - codex `gpt-5.6-luna` / `xhigh`
  - opencode `openrouter/deepseek/deepseek-v4-flash-0731` / `low`
- Agent count goes from 17 to 19 everywhere it is stated. Never touch `internal/install/legacy_inputs.go:legacyBuiltinAgents` or `internal/install/legacydata/*`: they are the frozen v0.9.2 set.
- Both agents: no `skills:` line, no `launch:` line (defaults to `child`), `worktree-scope: metadata`. Neither may appear in any `docket:feature-dispatch` marker's `targets=`.
- Report lines: `Memory not written for #<id>: <reason>` and `Memory not read: <reason>`.
- Shared pointer clause, verbatim at every writer and reader site: `under the convention's *Docket memory* best-effort rule`.
- The reader returns each memory's `## Apply` verbatim and never a `## War story`. The writer never runs a docket, `gh`, or git command. The parent submits every proposal.
- Writer fires only after a **fresh** closeout (`done-archived`, `stacked-merged`, `root-archived`), never for `carried_ids`, never after `already-closed-out`, `contended`, `blocked`, `unknown`. It also fires after a `change.kill` that returned `applied`.
- Every skill file under `skills/` that you touch sits at its `TestSkillSizeBudgets` ceiling (`internal/repoguard/budgets_test.go`, `skillBudgets`). After editing, re-pin that row to the file's exact new `wc -l`/`wc -w` counts. Prepend `0597: <why> (<old lines>/<old words> -> <new lines>/<new words>); ` to the row comment. Keep additions tight. `agents/*.md` has no budget.
- After any edit to `agents/`, `skills/`, `cursor-rules/`, `.docket.example.yml` or `agents/harness-defaults.yml`, run `go generate ./internal/assets/`. Otherwise `TestEmbeddedMatchesAuthored` goes red.
- Docs describe current behavior only: no change numbers, no "previously", no PR citations in `docs/` or skill prose.
- The ADR superseding ADR-0005 is recorded by the parent through `docket-adr`. It is not a task here. Do not cite its number in prose.
- This repository is shared: ordinary commit messages are fine (`feat(memory): …`, `docs(memory): …`, `test(memory): …`).

## Review Focus

1. **`stacked-merged` closeout has no `archive_path`.** The record stays in place. The writer must get the record's live path from `status --records --json`, not an empty archive path. Pinned by a contract row in Task 3 (the memory reference's *Harvest* section).
2. **One bad proposal must not sink the rest.** For example, a hook with a line break makes `memory.record` refuse `invalid-hook`. That proposal costs one line and the next proposal is still submitted. Pinned by a contract row in Task 3.
3. **A replayed closeout (`already-closed-out`) must not harvest twice.** Pinned by a contract row in Task 4 (finalize site).
4. **`memory.enabled: false` means no dispatch and no extra line**, at every site. Pinned by the convention row in Task 3 plus the shared pointer that every site must carry (Task 4 site test).
5. **A resumed implement-next run that reaches review with no plan-time digest** dispatches the reader once there. It must neither skip memory silently nor read the store itself. Pinned by a contract row in Task 5.

---

### Task 1: Built-in agent table grows to 19 (config, shipped YAML, example)

**Files:**
- Modify: `internal/config/schema.go` (`agentShortNames` and its "17x4" comment)
- Modify: `internal/config/defaults.go` (`builtinAgentDefaults`, the "17 canonical agents" comment, and the `builtinAgents` "17x4" comment)
- Modify: `internal/config/schema_test.go` (`TestNameSets`)
- Modify: `internal/config/defaults_test.go` (`TestBuiltinAgentsShape` doc comment: "exactly the 17" -> 19)
- Modify: `agents/harness-defaults.yml`
- Modify: `.docket.example.yml` (`agents:` commented table, four blocks, and "seventeen per harness")
- Regenerate: `internal/assets/embedded/**` via `go generate ./internal/assets/`

**Interfaces:**
- Produces: short names `memory-reader`, `memory-writer` in `agentShortNames`, inserted between `"integration-repair"` and `"plan-writer"`. They also get rows in every harness block of `builtinAgentDefaults`, `agents/harness-defaults.yml` and `.docket.example.yml`. The YAML and example blocks are alphabetical, so the rows sit between `integration-repair` and `plan-writer` there too.

- [ ] **Step 1: Write the failing test.** In `TestNameSets`, add `"memory-reader", "memory-writer"` to `wantAgents` after `"integration-repair"`. Change the length check to `!= 19` and its message to `want 19`.
- [ ] **Step 2: Run it and watch it fail.** `go test -count=1 ./internal/config/ -run 'TestNameSets'`. Expected: FAIL, `agentShortNames = [...]` mismatch.
- [ ] **Step 3: Implement.**
  - Add both names to `agentShortNames` at that position.
  - Add both rows to each harness map in `builtinAgentDefaults`, with the pins from Global Constraints.
  - Add both rows to each block in `agents/harness-defaults.yml`, aligned like their neighbours.
  - In `agents/harness-defaults.yml`:
    - Header line "carries a complete 17-agent block" -> 19.
    - Add one comment above claude's two memory rows: the memory agents run Haiku, unlike the build workers, because each has one short contract and a fumble costs one report line, never a halt.
    - Update the cursor block comment "status, plan-writer, and build-max run Claude models selected through Cursor" to also name the two memory agents.
  - In `.docket.example.yml`: add both rows to each of the four commented blocks, keeping each block's column alignment, and change "seventeen per harness" to "nineteen per harness".
  - Update the Go comments that state 17.
- [ ] **Step 4: Regenerate and run the config and assets tests.** Run `go generate ./internal/assets/`, then `go test -count=1 ./internal/config/ ./internal/assets/`. Expected: PASS, including `TestBuiltinAgentsParityWithShippedDefaults`, `TestBuiltinAgentsShape`, `TestExampleSchemaCorrespondence` and `TestEmbeddedMatchesAuthored`.
- [ ] **Step 5: Mutation check.** Delete codex's `memory-writer` row from `agents/harness-defaults.yml` only. Run `go test -count=1 ./internal/config/ -run TestBuiltinAgentsParityWithShippedDefaults` and expect FAIL. Restore the row from a backup copy, never `git checkout --`.
- [ ] **Step 6: Commit.**
  ```bash
  git add internal/config/schema.go internal/config/schema_test.go internal/config/defaults.go internal/config/defaults_test.go agents/harness-defaults.yml .docket.example.yml internal/assets/embedded
  git commit -m "feat(agents): pin docket-memory-reader and docket-memory-writer on every harness"
  ```

### Task 2: The two agent sources, inventory assertions, harness goldens

**Files:**
- Create: `agents/docket-memory-reader.md`, `agents/docket-memory-writer.md`
- Modify: `internal/harness/inventory_test.go` (`TestParseInventory…`, the block that checks `brainstorm-consultant`)
- Modify: the pin-case tables in `internal/harness/claude/claude_test.go` (`TestClaudeAgentPinCases`), `internal/harness/codex/codex_test.go`, `internal/harness/cursor/cursor_test.go` and `internal/harness/opencode/opencode_test.go`. Each harness has a row for `docket-brainstorm-consultant` marked "no table entry, no skills".
- Create (via `-update`): `internal/harness/{claude,cursor,opencode}/testdata/golden/docket-memory-{reader,writer}.md` and `internal/harness/codex/testdata/golden/docket-memory-{reader,writer}.toml`
- Regenerate: `internal/assets/embedded/**`

**Interfaces:**
- Consumes: Task 1's short names. The harness fixtures use their own fixed table, so the new goldens carry no model.
- Produces: the reader's reply block `MEMORY_DIGEST` … `END_MEMORY_DIGEST` (or the failure line `MEMORY_READER_FAILED: <reason>`). The writer's reply block `MEMORY_PROPOSALS` … `END_MEMORY_PROPOSALS` holding a JSON array (or the failure line `MEMORY_WRITER_FAILED: <reason>`). Tasks 3–6 refer to these tokens.

- [ ] **Step 1: Write the failing tests.**
  - In the inventory test, after the `brainstorm-consultant` block, loop over `[]string{"memory-reader", "memory-writer"}`. For each, assert it is present in `byShort`, `len(s.Skills) == 0`, `s.LaunchPosture == LaunchChild` and `s.WorktreeScope == WorktreeScopeMetadata`.
  - Add one pin-case row per agent to each harness table, shaped like that harness's consultant row: claude `{"docket-memory-reader.md", "", "", "", false, false, false}`, codex `{"docket-memory-reader.toml", "", ""}`, cursor `{"docket-memory-reader.md", ""}`, opencode `{"docket-memory-reader.md", "", ""}`, and the same four for `docket-memory-writer`.
- [ ] **Step 2: Run them and watch them fail.** `go test -count=1 ./internal/harness/...`. Expected: FAIL with `memory-reader missing from the inventory` and `no rendered file docket-memory-reader.md`.
- [ ] **Step 3: Write `agents/docket-memory-reader.md`.** Use this exact frontmatter, and a body that carries every decision in the bullets below.
  ```
  ---
  name: docket-memory-reader
  description: Cheap pinned reader of docket memory — picks the memories that bear on one piece of work and returns their Apply sections verbatim as a digest. Loads no skill; dispatched by docket-implement-next, docket-groom-next, and docket-auto-groom.
  worktree-scope: metadata
  ---
  ```
  Body decisions:
  - **Payload.** The work's change title, its `## Why`, its `## What changes`, and the spec path when one exists. Also the memory index path (`memory/README.md`) and the memory directory path.
  - **Reads files only.** It runs no command, writes no file, and touches no git state.
  - **The store's format.** Explain it in the body, because the agent loads no convention:
    - Each index row is a link to `<slug>.md`, then ` — <hook>`, then `· also: <topics>`, and sometimes `⟨needs promotion⟩`.
    - Rows of the form `[slug](slug.md) → AGENTS.md` are promoted and already reach every agent, so skip them.
    - Each file has frontmatter, a `## Apply` section and a `## War story` section.
  - **Procedure.**
    1. Read the index and choose rows whose hook or topics bear on the work. The test: would a builder or designer of this work get something wrong without it? Open the file when unsure.
    2. Open the chosen files and confirm each one.
    3. Return at most ten memories, the most relevant first.
  - **Never paraphrase.** Never summarize or rewrite a rule: copy the `## Apply` body exactly. Never include a `## War story`.
  - **Reply.** Exactly this block, last in the reply:
    ```
    MEMORY_DIGEST
    ### <slug>
    Hook: <hook as in the index>
    <## Apply body, verbatim>

    ### <next slug>
    …
    END_MEMORY_DIGEST
    ```
    When nothing bears on the work, the block's only line is `no relevant memories`. When a payload path cannot be read, the reply is the single line `MEMORY_READER_FAILED: <reason>`.
  - **Autonomy.** It runs autonomously: never ask a question. An unmet precondition is the failure line.
- [ ] **Step 4: Write `agents/docket-memory-writer.md`.** Use this exact frontmatter, and a body that carries every decision in the bullets below.
  ```
  ---
  name: docket-memory-writer
  description: Cheap pinned harvester of docket memory — reads what happened when a change merged or was killed and proposes zero or more memories as JSON for its caller to submit. Loads no skill; dispatched after a finalize closeout and after an applied kill.
  worktree-scope: metadata
  ---
  ```
  Body decisions:
  - **Payload.** The change id, the outcome (`merged` or `killed`), the memory index path and the memory directory path, and the source files:
    - `merged`: the change file (its `## Reconcile log`, `## Closeout notes` and build evidence), the results file, the spec, and a file holding the PR's review comments and conversation. The payload may say this file is unavailable.
    - `killed`: the change file (`## Why killed`, `## Reconcile log`) and the spec when one exists.
  - **Reads files only.** It never runs a docket, `gh` or git command and never writes.
  - **What a memory is for.** A rule that a future build or design would get wrong without it, including what not to do.
    - **Zero memories is the normal answer.** A duplicate or consolidation kill almost never teaches one; a kill whose premise turned out wrong often does.
    - Never record what the change did, a decision already recorded in an ADR, or a fact readable from the code.
  - **Dedup first.** Read the index. If a memory already carries the same lesson, return `extend` for that slug instead of a near-duplicate `create`.
  - **`promotion_state`.** Use `candidate` when the rule must fire without anyone knowing to look for it (the test: "will the agent know to search for this?"). Otherwise use `retained`. Never `promoted`: the operations refuse it.
  - **Field rules.**
    - `slug`: lowercase hyphenated words naming the lesson, not the change. A `create` slug must not already be in the index.
    - `hook`: one sentence on one line.
    - `topics`: one to three lowercase one-line tags, the first being the primary grouping. Reuse an existing index topic where one fits.
    - `apply`: the Markdown body of `## Apply`, written for an agent in any repository.
    - `war_story`: one list entry `- <YYYY-MM-DD> — #<id>: <what happened and what it cost>`.
    - No line break in a hook or any topic: the operations refuse it.
  - **Reply.** Exactly this block, last in the reply:
    ```
    MEMORY_PROPOSALS
    [ … ]
    END_MEMORY_PROPOSALS
    ```
    The block holds a JSON array whose elements are each one of:
    - `{"action":"create","slug":…,"hook":…,"topics":[…],"apply":…,"war_story":…,"promotion_state":"retained"|"candidate"}`
    - `{"action":"extend","slug":…,"war_story":…,"promotion_state":…}`, where `promotion_state` is optional.

    `[]` when there is nothing to record. An unreadable payload path is the single line `MEMORY_WRITER_FAILED: <reason>`.
  - **Autonomy.** It runs autonomously: never ask a question.
- [ ] **Step 5: Regenerate the bundle and the goldens.** Run `go generate ./internal/assets/`. Then, one per harness package: `go test -count=1 ./internal/harness/claude/ -run TestClaudeGoldenAgents -update`, and the same with `codex`/`TestCodexGoldenAgents`, `cursor`/`TestCursorGoldenAgents` and `opencode`/`TestOpencodeGoldenAgents`. Inspect the four new pairs: no `skills` key and no skills preamble.
- [ ] **Step 6: Run the tests.** `go test -count=1 ./internal/harness/... ./internal/assets/ ./internal/repoguard/`. Expected: PASS, including `TestInventoryLaunchPostureCorrespondsToDispatchOwningSkill`, `TestInventoryWorktreeScopeIsClosedAndComplete` and `TestFeatureDispatchPayloadsCarryCanonicalWorktree`.
- [ ] **Step 7: Mutation check.** Add `skills: [docket-convention]` to the reader's frontmatter, regenerate, and run the inventory test. Expected: FAIL (`skills = [docket-convention], want none`). Restore from a backup copy and regenerate.
- [ ] **Step 8: Commit.** Commit `agents/docket-memory-*.md`, the four test files, the new goldens and `internal/assets/embedded` with `feat(agents): add the skill-less docket memory reader and writer`.

### Task 3: Convention — best-effort rule, dispatch posture, memory section, harvest procedure

**Files:**
- Modify: `skills/docket-convention/SKILL.md`. Sections: *Startup check* step 3, *Dispatch-capability resolution* table, *Agent layer* (first paragraph and *Composition*), *Directory layout* results-artifact paragraph, *Docket memory*.
- Modify: `skills/docket-convention/references/memory.md` (new `## Harvest — submitting the writer's proposals` section and its TOC line; the "kills are not recorded" sentence)
- Create: `internal/repoguard/memory_agents_contracts_test.go`
- Modify: `internal/repoguard/prose_contracts_test.go` (`change_0510_convention_backlog_match` row)
- Modify: `internal/repoguard/budgets_test.go` (rows `docket-convention/SKILL.md`, `docket-convention/references/memory.md`)

**Interfaces:**
- Produces:
  - The shared pointer clause `under the convention's *Docket memory* best-effort rule`.
  - The blocking pointer sites use for submission: `read ../docket-convention/references/memory.md *Harvest* now (blocking)`.
  - The test scaffold `type memoryContract struct{ file string; present, absent []string }`, `var memoryContracts []memoryContract`, `func memoryContractViolations(c memoryContract, body string) []string` (built on the existing `collapseWS`), and `func TestMemoryAgentContracts(t *testing.T)` with a `non_vacuity` subtest and a check-count floor. Later tasks append rows and raise the floor.

- [ ] **Step 1: Write the failing test.** Create `memory_agents_contracts_test.go` modelled on `ticket_auto_updates_contracts_test.go`: whitespace-collapsed, file-wide, `readRepoFile`, the same `non_vacuity` subtest shape, and a floor equal to the number of checks in the table. Add these rows.
  - `skills/docket-convention/SKILL.md`
    - present:
      - `` `skip` — best-effort ``
      - `` `docket-memory-reader` ``
      - `` `docket-memory-writer` ``
      - `Memory not written for #<id>: <reason>`
      - `Memory not read: <reason>`
      - `never a prompt, a wait, a retry loop, a halt, a blocked marker, or a changed disposition`
      - `neither agent is dispatched`
      - ``and the docket memory switch (`memory.enabled`)``
    - absent:
      - `never mints a change, issue, ADR, or memory automatically`
      - ``**Readers:** `docket-implement-next` at plan time and at review``
      - `1. Load \`memory/README.md\` (the index) always`
  - `skills/docket-convention/references/memory.md`
    - present:
      - `## Harvest — submitting the writer's proposals`
      - `` `harvest-<id>-<slug>` ``
      - ``for `stacked-merged`, the record's path from `status --records --json` ``
      - `each element is submitted on its own`
    - absent:
      - `kills are not recorded`

  In `prose_contracts_test.go`, change the `change_0510_convention_backlog_match` present string to `the run checks proposed and deferred changes and names any match, but never mints a change, issue, or ADR automatically`. Add the old phrase to that row's `absent`.
- [ ] **Step 2: Run them and watch them fail.** `go test -count=1 ./internal/repoguard/ -run 'TestMemoryAgentContracts|TestProseContracts'`. Use the real prose-contract test function name in `prose_contracts_test.go`. Expected: FAIL, with every present row missing and the absent phrases found.
- [ ] **Step 3: Edit the convention.**
  - **Startup check step 3:** the context list ends "…, the finalize configuration, and the docket memory switch (`memory.enabled`)".
  - **Dispatch-capability resolution:** add a fourth table row.
    - Fallback: **`skip` — best-effort**.
    - Dispatch: the `docket-memory-reader` and `docket-memory-writer` dispatches.
    - Posture: skip the memory step with one report line, per *Docket memory*'s best-effort rule. Never a halt and never inline.
  - **Agent layer:**
    - Add both agents to the "except these" list of wrappers that load no convention, and to "the others perform none".
    - In *Composition*: name the writer's three dispatchers (`docket-finalize-change` after a fresh closeout, the kill paths of `docket-new-change` and `docket-implement-next`) and the reader's three (`docket-implement-next`, `docket-groom-next`, `docket-auto-groom`). Both are foreground, both return in-context, both are skill-less, and the writer performs zero docket operations: the parent submits.
    - Add both to "load **no convention either**".
  - **Directory layout results paragraph:** change "never mints a change, issue, ADR, or memory automatically" to "never mints a change, issue, or ADR automatically; memories come from the harvest (*Docket memory*)".
  - **Docket memory section:**
    - Keep the opening paragraph unchanged.
    - Replace the *Read contract* list and the **Readers:**/**Writers:** sentence. **Readers** dispatch `docket-memory-reader` once per piece of work and use its digest: `docket-implement-next` before planning (the digest is reused at review), and `docket-groom-next` and `docket-auto-groom` before brainstorming. No other agent reads the store. **Writers:** `memory.record` creates and `memory.update` extends, both gated on `memory.enabled`, and neither merges. `docket-memory-writer` proposes them after a fresh finalize closeout and after an applied `change.kill` by a docket agent. The parent submits them per the reference's *Harvest*.
    - Add the **best-effort rule** paragraph. It must contain the present phrases above, and says:
      - When the prepared context's `memory.enabled` is `false`, neither agent is dispatched and nothing more is said.
      - Otherwise an unavailable dispatch (per *Dispatch-capability resolution*), a reply that does not parse, or a refused submission costs one report line, `Memory not read: <reason>` or `Memory not written for #<id>: <reason>`, and the run carries on.
      - Never a prompt, a wait, a retry loop, a halt, a blocked marker, or a changed disposition.
  - **Reference `memory.md`:**
    - Change "Zero memories is normal; kills are not recorded." to "Zero memories is normal; a kill by a docket agent is harvested like a merge."
    - Add `## Harvest — submitting the writer's proposals` with its TOC entry. It owns:
      1. **Payload.** All paths are absolute under `metadata_worktree_path`. The change file is the result's `archive_path`; for `stacked-merged`, use the record's path from `status --records --json`. Add the record's `spec:` and, when merged, its `results:`, plus the index and memory directory.
      2. **PR thread (merged only).** One read-only `gh` call, e.g. `gh pr view <pr> --json comments,reviews`, into a scratch file outside both worktrees. A failed fetch marks the file unavailable in the payload, and the writer still runs.
      3. **Parse.** The text between `MEMORY_PROPOSALS` and `END_MEMORY_PROPOSALS` must be a JSON array of the two shapes. Otherwise the result is one best-effort line.
      4. **`create`.** Write a request file `{"request_id":"harvest-<id>-<slug>","slug","hook","topics","changes":[<id>],"apply","war_story","promotion_state"}` and run `memory.record --request <file>`.
      5. **`extend`.** Look up the memory's `path`/`revision` (`kind: memory`, `identity: <slug>`) in `status --records --json`, then read the file. Run `memory.update` with that `path` and `revision`, `changes` = existing ∪ {id}, `sections: [{"heading":"## War story","intent":"replace","markdown":<existing body + "\n" + new entry>}]`, and `promotion_state` when given.
      6. **Each element is submitted on its own.** A refusal or missing slug is one `Memory not written for #<id>: <reason>` line, then the next element.
      7. **Report.** One line per submitted memory (`Memory recorded for #<id>: <slug>` / `Memory extended for #<id>: <slug>`), or `No memories for #<id>.`
- [ ] **Step 4: Run the tests.** `go test -count=1 ./internal/repoguard/`. Expected: only the two budget rows fail. Re-pin them to the exact counts the failure prints, with `0597:` comments, and rerun. Expected: PASS.
- [ ] **Step 5: Mutation check.** Strip the sentence carrying `neither agent is dispatched` from the convention. Expected: `TestMemoryAgentContracts` FAIL. Restore from a backup copy. Count-check the edit landed with `grep -c` before and after.
- [ ] **Step 6: Regenerate and commit.** Run `go generate ./internal/assets/`. Commit the convention, the reference, the three test files and `internal/assets/embedded` with `docs(convention): docket memory reader/writer agents and the best-effort rule`.

### Task 4: Writer sites — finalize closeout and both kill paths, with a derived site guard

**Files:**
- Modify: `skills/docket-finalize-change/SKILL.md` (step 9, a new **Memory harvest.** paragraph right after **Ticket update.**)
- Modify: `skills/docket-new-change/SKILL.md` (`## Proposed-kill sub-path`)
- Modify: `skills/docket-implement-next/references/edge-paths.md` (`## Reconcile-kill`)
- Modify: `internal/repoguard/memory_agents_contracts_test.go` (rows and a new site test)
- Modify: `internal/repoguard/budgets_test.go` (three rows)

**Interfaces:**
- Consumes: Task 3's pointer clause and *Harvest* section, and Task 2's writer reply tokens.
- Produces: `func TestMemoryAgentDispatchSites(t *testing.T)` and `var memoryDispatchSites map[string]string` (repo-relative file -> `"writer"` or `"reader"`). Tasks 5 and 6 add reader entries.

- [ ] **Step 1: Write the failing tests.**
  - **Discovery.** `TestMemoryAgentDispatchSites` walks every `skills/**/*.md` except under `skills/docket-convention/`, which is the definition tree and is excluded by one named constant. It splits each file into blank-line blocks and collapses whitespace in each. A block is a site when it matches ``(?i)\bdispatch\w*\b[^.]{0,80}`docket-memory-(reader|writer)` ``.
  - **Pointer.** Each site block must contain `under the convention's *Docket memory* best-effort rule`.
  - **Both directions.** The map of discovered file -> agent kind must equal `memoryDispatchSites`. Every expected file must be discovered, and every discovered file must be expected.
  - **Floor.** At least `len(memoryDispatchSites)` sites must be discovered.
  - **Initial map:** `skills/docket-finalize-change/SKILL.md`, `skills/docket-new-change/SKILL.md` and `skills/docket-implement-next/references/edge-paths.md`, each `"writer"`.
  - **Contract rows:**
    - finalize present: ``dispatch `docket-memory-writer` with outcome `merged` ``, ``never after `already-closed-out` ``, ``never for a `root-archived` result's `carried_ids` ``.
    - new-change and edge-paths present: ``dispatch `docket-memory-writer` with outcome `killed` ``, ``returned `applied` ``.
- [ ] **Step 2: Run them and watch them fail.** `go test -count=1 ./internal/repoguard/ -run 'TestMemoryAgent'`. Expected: FAIL, with expected sites not discovered and contract phrases missing.
- [ ] **Step 3: Write the three sites.** Each one names its trigger, the outcome, and "read `../docket-convention/references/memory.md` *Harvest* now (blocking)". Each carries the pointer clause and stays to two or three sentences.
  - **Finalize.** After `finalize.closeout` returns a fresh `done-archived`, `stacked-merged`, or `root-archived` for a change this run closed out, dispatch `docket-memory-writer` with outcome `merged`, once per change a closeout call was made for. Never for a `root-archived` result's `carried_ids`. Never after `already-closed-out`, `contended`, `blocked`, or `unknown`. The lines go in the final report and never change the disposition.
  - **New-change proposed-kill.** After `change.kill` returned `applied`, dispatch `docket-memory-writer` with outcome `killed`, reading the archived record. A kill that did not apply dispatches nothing. Groom-next's kill exit already delegates here, so this one site covers both.
  - **Edge-paths reconcile-kill.** The same sentence for implement-next's kill.
- [ ] **Step 4: Run the tests and re-pin the budgets.** Run `go test -count=1 ./internal/repoguard/`. Re-pin the `docket-finalize-change/SKILL.md`, `docket-new-change/SKILL.md` and `docket-implement-next/references/edge-paths.md` rows to their exact counts with `0597:` comments. Expected: PASS.
- [ ] **Step 5: Mutation checks.**
  - (a) Remove the pointer clause from the new-change site: expect FAIL naming that file.
  - (b) Delete the edge-paths site sentence: expect FAIL (expected site not discovered).
  - (c) Add a stray "dispatch `docket-memory-writer`" sentence to `skills/docket-status/SKILL.md`: expect FAIL (unexpected site).

  Restore each from a backup copy and count-check each edit.
- [ ] **Step 6: Regenerate and commit.** Run `go generate ./internal/assets/`. Commit with `feat(memory): harvest memories after finalize closeout and applied kills`.

### Task 5: Reader sites — implement-next, plan-writer, review

**Files:**
- Modify: `skills/docket-implement-next/SKILL.md`. Step 4 gets a new **Memory digest.** paragraph at the start of Step 4, before the `workspace.prepare` block. Also edit: the plan-writer payload sentence inside the `docket-plan-writer` feature-dispatch block, the review payload and "Re-read docket memory's index…" sentence inside the review feature-dispatch block, and the Known-issues sentence "the run **never** mints a change, issue, ADR, or memory automatically".
- Modify: `skills/docket-implement-next/references/results-artifact.md` (`## 4. Review`)
- Modify: `agents/docket-plan-writer.md` (payload sentence and step 2)
- Modify: `skills/docket-review/SKILL.md` (`## Inputs`)
- Modify: `cursor-rules/dispatch/docket-plan-writer.md` and `cursor-rules/dispatch/docket-review-{lean,standard,deep}.md` (memory wording)
- Modify: `internal/repoguard/memory_agents_contracts_test.go`, `internal/repoguard/prose_contracts_test.go` (only if a row pins the changed implement-next sentence), `internal/repoguard/budgets_test.go`
- Regenerate: plan-writer goldens on all four harnesses (`-update`) and `internal/assets/embedded`

**Interfaces:**
- Consumes: Task 2's `MEMORY_DIGEST` block and Task 4's `memoryDispatchSites`.
- Produces: the phrase "the memory digest", the payload item every consumer receives. Task 6's consultant uses the same phrase.

- [ ] **Step 1: Write the failing tests.**
  - Add `skills/docket-implement-next/SKILL.md: "reader"` to `memoryDispatchSites`.
  - Contract rows:
    - implement-next SKILL present:
      - ``dispatch `docket-memory-reader` once``
      - `the memory digest`
      - ``a run that reaches review without a digest (a resumed run) dispatches `docket-memory-reader` once there``
    - implement-next SKILL absent:
      - `Re-read docket memory's index`
      - ``the `memory.enabled` value plus (when true)``
      - `issue, ADR, or memory automatically`
    - results-artifact.md: present `the memory digest`; absent `Re-read docket memory's index`, `relevant memory hooks`.
    - `agents/docket-plan-writer.md`: present `the memory digest`; absent `Selecting the relevant memories is your judgment`, `docket memory's index, then the memory files`.
    - `skills/docket-review/SKILL.md`: present `the memory digest`; absent `relevant memory hooks the controller pulled`.
    - Each `cursor-rules/dispatch/docket-review-*.md`: absent `relevant memory hooks`.
    - `cursor-rules/dispatch/docket-plan-writer.md`: absent `memory index path`.
- [ ] **Step 2: Run them and watch them fail.** `go test -count=1 ./internal/repoguard/ -run 'TestMemoryAgent'`. Expected: FAIL.
- [ ] **Step 3: Edit implement-next.**
  - **Memory digest paragraph (start of Step 4).** Dispatch `docket-memory-reader` once, foreground, under the convention's *Docket memory* best-effort rule. The payload is the change title, `## Why`, `## What changes`, the spec path, and the index and memory directory under `metadata_worktree_path`. Keep the `MEMORY_DIGEST` block as **the memory digest** for the plan-writer and for review. A failure line or an unparsable reply is `Memory not read: <reason>`, and the run continues with no digest. Add: a run that reaches review without a digest (a resumed run) dispatches `docket-memory-reader` once there. This paragraph sits before the results-artifact ending, so both endings have the digest. It is outside every feature-dispatch marker.
  - **Plan-writer payload.** Replace "the `memory.enabled` value plus (when true) `<changes_dir>/memory/README.md`" with "the memory digest (when one was obtained)".
  - **Review payload.** "relevant memory hooks" becomes "the memory digest". Delete the "Re-read docket memory's index … pull the memories relevant …" sentence.
  - **Known-issues sentence.** Becomes "the run **never** mints a change, issue, or ADR automatically".
- [ ] **Step 4: Edit the other consumers.**
  - **`results-artifact.md` §4.** Replace the re-read paragraph with: the payload carries the memory digest from Step 4. Keep "The reviewer touches no docket metadata, so everything it reads travels inline." Inside the marker, "the relevant memory hooks" becomes "the memory digest".
  - **`agents/docket-plan-writer.md`.**
    - The payload sentence ends "…the repository's visibility (`Visibility: <shared|private>`); and, when one was obtained, the memory digest."
    - Step 2 becomes "Read the change file, the spec, the current feature-tree code the plan must touch, and the memory digest when the payload carries one; read no memory file yourself."
  - **`skills/docket-review/SKILL.md` Inputs.** "the relevant memory hooks the controller pulled" becomes "the memory digest the controller obtained".
  - **Cursor rules.** Match the wording: review rules say "the memory digest"; the plan-writer rule names the memory digest instead of the index path.
- [ ] **Step 5: Regenerate and run the tests.** Run `go generate ./internal/assets/` and the four `-update` golden runs from Task 2 Step 5. Only the `docket-plan-writer` goldens should change: check with `git status`. Run `go test -count=1 ./internal/repoguard/ ./internal/harness/... ./internal/assets/`, re-pin the `docket-implement-next/SKILL.md`, `docket-implement-next/references/results-artifact.md` and `docket-review/SKILL.md` budget rows, and rerun. Expected: PASS. Also confirm `TestFeatureDispatchPayloadsCarryCanonicalWorktree` passes: the reader is named in no marker's `targets=`.
- [ ] **Step 6: Mutation check.** Restore the "Re-read docket memory's index" sentence in `results-artifact.md`: expect FAIL. Restore the file from a backup copy.
- [ ] **Step 7: Commit.** `feat(memory): implement-next reads docket memory through the reader agent`.

### Task 6: Reader sites — groom-next, auto-groom, brainstorm, consultant

**Files:**
- Modify: `skills/docket-groom-next/SKILL.md` (`### Step 2 — Scan related context`)
- Modify: `skills/docket-auto-groom/SKILL.md` (`### Step 2 — Designer pass`)
- Modify: `skills/docket-brainstorm/SKILL.md` (the hand-off bullet "relevant memories, drawn from docket memory's index;")
- Modify: `agents/docket-brainstorm-consultant.md` and `cursor-rules/dispatch/docket-brainstorm-consultant.md` (the same phrase)
- Modify: `internal/repoguard/memory_agents_contracts_test.go`, `internal/repoguard/budgets_test.go`
- Regenerate: consultant goldens on all four harnesses (`-update`) and `internal/assets/embedded`

**Interfaces:**
- Consumes: Task 5's "the memory digest" phrase and Task 4's site map.

- [ ] **Step 1: Write the failing tests.**
  - Add `skills/docket-groom-next/SKILL.md: "reader"` and `skills/docket-auto-groom/SKILL.md: "reader"` to `memoryDispatchSites`.
  - Contract rows:
    - groom-next: present ``dispatch `docket-memory-reader` on the stub``; absent `plus docket memory's index`.
    - auto-groom: present ``dispatch `docket-memory-reader` on the stub``; absent `Read docket memory's index`.
    - brainstorm, the consultant agent and the consultant cursor rule: present `the memory digest`; absent `drawn from docket memory's index`.
- [ ] **Step 2: Run them and watch them fail.** `go test -count=1 ./internal/repoguard/ -run 'TestMemoryAgent'`. Expected: FAIL.
- [ ] **Step 3: Edit the grooming sites.**
  - **Groom-next and auto-groom Step 2.** Replace the memory clause with: dispatch `docket-memory-reader` on the stub (its title, `## Why`, `## What changes`), foreground, under the convention's *Docket memory* best-effort rule. Use its digest in the brainstorm.
  - **Groom-next.** Keep "(skipped when `memory.enabled` is `false`)" folded into the shared-rule pointer rather than restated.
  - **Brainstorm bullet.** Becomes "the memory digest its caller obtained;".
  - **Consultant agent and cursor rule.** "relevant memories, drawn from docket memory's index" becomes "the memory digest its caller obtained".
- [ ] **Step 4: Regenerate and run the tests.** Run `go generate ./internal/assets/` and the four golden `-update` runs. Only the consultant goldens should change. Run `go test -count=1 ./internal/repoguard/ ./internal/harness/... ./internal/assets/`, re-pin the groom-next, auto-groom and brainstorm budget rows, and rerun. Expected: PASS.
- [ ] **Step 5: Mutation check.** Remove the pointer clause from auto-groom Step 2: expect `TestMemoryAgentDispatchSites` FAIL. Restore from a backup copy.
- [ ] **Step 6: Commit.** `feat(memory): grooming reads docket memory through the reader agent`.

### Task 7: Delete the standing "automatic harvest is deferred" notice

**Files:**
- Modify: `internal/config/capability.go` (delete `memoryNotice` and its call in `classify`)
- Modify:
  - `internal/config/obsolete_learnings_test.go` (`TestMemoryNotice`)
  - `internal/config/capability_test.go` (the "explicit inactive deferred leaf" expectation, and the two "docket memory enabled/disabled" subtests in `TestClassifyNonBlockingNotices`)
  - `internal/config/fixtures_test.go` (the "standing docket memory notice" block)
  - `internal/app/status_corpus_test.go` (the `deferred-setting`/`memory.enabled` `wantFindings` entry and the comments counting it)
  - `testdata/repositories/status-corpus/PROVENANCE.md` (the `deferred-setting` notice bullet)
- Find any further pin first with `grep -rn -e 'memoryNotice' -e 'automatic harvest' -e 'deferred-setting' internal testdata`.

- [ ] **Step 1: Write the failing test.** Rewrite `TestMemoryNotice` as `TestNoMemoryNotice`. For the built-in snapshot and for `memory:\n  enabled: false\n`, assert that no diagnostic has `Path == "memory.enabled"` and `Code == CodeDeferredSetting`. Change the capability-test expectation for `auto_groom: false` to `[]string{"auto_groom"}`.
- [ ] **Step 2: Run it and watch it fail.** `go test -count=1 ./internal/config/ -run 'TestNoMemoryNotice|TestClassifyNonBlockingNotices'`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - Delete `memoryNotice` and its call.
  - In `capability_test.go`, delete the two memory subtests. A default config must now produce no `CodeDeferredSetting`: keep that as `len(got) == 0` in the subtest that also asserts `len(snap.Capabilities) == 0`.
  - Delete the fixtures block.
  - In the status corpus test, remove the `wantFindings` key and fix the comments, which now count one fewer notice.
  - Drop the PROVENANCE bullet.
- [ ] **Step 4: Run the tests.** `go test -count=1 ./internal/config/ ./internal/app/ -run 'Notice|Classify|Fixture|StatusCorpus'`, then `go test -count=1 ./internal/config/ ./internal/app/`. Expected: PASS.
- [ ] **Step 5: Commit.** `fix(config): drop the deferred-harvest notice now that harvest runs`.

### Task 8: Docs — agent counts, agent list, Cursor exceptions, memory pages

**Files:**
- Modify (count 17 -> 19, "seventeen" -> "nineteen"):
  - `docs/install/models-and-effort.md`
  - `docs/reference/skills-and-agents.md` (two places)
  - `docs/reference/glossary.md` ("17 agents per harness")
  - `docs/install/claude-code.md`, `docs/install/cursor.md`, `docs/install/codex.md`, `docs/install/opencode.md` (two places)
  - `docs/reference/harness/validation.md` (three places)
  - `docs/concepts/skills-agents-dispatch.md`
- Modify: `docs/reference/skills-and-agents.md` agent list. Add `- **docket-memory-reader** — pick the memories that bear on a change or stub and return them verbatim.` and `- **docket-memory-writer** — propose memories after a change merges through finalize or is killed.`, in alphabetical position after `docket-integration-repair`.
- Modify: `docs/reference/harness/validation.md`. "The three deliberate exceptions" becomes five, adding `docket-memory-reader` and `docket-memory-writer` (`claude-haiku-5-5-thinking-medium`).
- Modify: `docs/concepts/memory.md`. Edit "Memories are written deliberately, … Nothing writes a memory automatically" and the invariant "Memories are written only on purpose, …; nothing writes one for you." Both must say:
  - A small writer agent proposes memories when a change merges through finalize or is killed by a docket workflow, and docket records them.
  - People and agents can also record or update one with `docket memory record` / `update`.
  - Changes closed without a docket workflow (a hand-merged PR, a kill typed at the shell) add none.
- Modify: `docs/guide/remembering-why.md`.
  - Replace "Memories are written deliberately, by you or by an agent you ask … Memories are never written for you when a change closes out…" with the same automatic-writer description, plus the manual commands.
  - The **Read on demand** bullet: a small reader agent loads the index and hands the workflow only the memories that bear on the change.
  - The **One switch** bullet adds: and neither memory agent runs.
- Modify: `docs/reference/glossary.md` `### memory.enabled`. "readers perform zero docket memory reads" becomes "neither memory agent is dispatched, so nothing reads or writes docket memory". "Docket never merges or promotes memories on its own" stays.
- Modify: `internal/repoguard/memory_agents_contracts_test.go` (doc rows)

- [ ] **Step 1: Write the failing test.** Add contract rows.
  - `docs/concepts/memory.md`: absent `Nothing writes a memory automatically`, `nothing writes one for you`; present `docket-memory-writer` or the plain-words writer sentence you choose (pin the exact sentence you write).
  - `docs/guide/remembering-why.md`: absent `Memories are never written for you when a change closes out`.
  - `docs/reference/skills-and-agents.md`: present `**docket-memory-reader**`, `**docket-memory-writer**`, `nineteen agent files`; absent `seventeen`.
  - `docs/reference/harness/validation.md`: present `` `docket-memory-reader` ``; absent `all 17 wrappers`, `The three deliberate exceptions`.
- [ ] **Step 2: Run it and watch it fail.** `go test -count=1 ./internal/repoguard/ -run TestMemoryAgentContracts`. Expected: FAIL.
- [ ] **Step 3: Make the edits** listed under **Files**. Then run `grep -rn -i -E -e 'seventeen|\b17 (agent|wrapper)|17-agent|all 17' docs README.md .docket.example.yml agents skills`. Expected: no hits outside `docs/changes/` and dated plans/specs, which are point-in-time records and stay as they are.
- [ ] **Step 4: Run the tests.** `go test -count=1 ./internal/repoguard/`. Expected: PASS, including the existing `test_readme_skill_catalog` and ticket-contract rows on `skills-and-agents.md`.
- [ ] **Step 5: Commit.** `docs(memory): document the memory reader and writer agents and the 19-agent set`.

### Task 9: Whole-suite gate and stale-string sweep

**Files:** none expected. Fix anything the sweep finds in the task that owns it, then commit.

- [ ] **Step 1: Stale-string sweep.** Run these greps across the feature tree, excluding `docs/changes/`, `docs/superpowers/` and `internal/install/legacydata/`:
  - `grep -rn -e "memory's index" -e 'relevant memory hooks' -e 'kills are not recorded' -e 'memory automatically' -e 'automatic harvest' -e 'memoryNotice' skills agents cursor-rules docs internal --include='*.md' --include='*.go'`

  Expected: hits only in the contract test's absent lists and in `internal/assets/embedded` mirrors of already-fixed files (none if regenerated). Also confirm that `grep -rn 'docket-memory-' skills` shows only the six sites plus the convention tree.
- [ ] **Step 2: Embedded bundle current.** Run `go generate ./internal/assets/ && git status --porcelain`. Expected: empty.
- [ ] **Step 3: Whole suite.** `go run ./cmd/docket development test`. Expected: PASS. Read the budget report even when green, and record any breach line as a finding.
- [ ] **Step 4: Commit** any sweep fix under its owning task's subject. If nothing changed, there is no commit.
