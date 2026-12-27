<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0601 — Give every docket dispatch one rule for waiting on a child agent](../../changes/archive/2026-12-27-0601-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co.md)**
<!-- docket:backlink:end -->

# One Rule for Waiting on a Dispatched Agent Implementation Plan

> **For agentic workers:** this plan is executed by `docket-build`, one worker and one commit per `### Task N`. Steps use checkbox (`- [ ]`) syntax; nobody ticks the boxes.

**Goal:** Every docket dispatch waits for its child the same way, nobody treats a waiting run as a finished one, and finalize runs the memory writer last.

**Architecture:** Agent-facing prose plus the Go tests that pin it; no Go operation changes. The convention gets one paragraph, *Waiting for a dispatched agent*, that defines "foreground" for every skill. The run-tracker block gets a new step 2, finalize gets a step 13, and the sentences in other files that contradict the rule are limited or replaced.

**Tech Stack:** Markdown skills and agents, Go tests in `internal/repoguard`, `go generate ./internal/assets/`, harness golden files.

**Spec:** `docs/superpowers/specs/2026-12-27-say-how-a-parent-waits-for-a-child-whose-reply-returns-in-co-design.md`

## Global Constraints

- The rule text (Task 1), run-tracker step 2 (Task 2) and finalize step 13 (Task 3) are the tested wording. Copy them character for character, line breaks included. Do not improve them.
- Do not change Go operations, run-tracker verdicts, retry counting, or the dispatch-fallback table.
- Do not edit `internal/install/legacydata/`, `internal/install/testdata/legacy/`, or anything under `docs/adrs/`, `docs/changes/`, `docs/results/` or `docs/superpowers/`.
- Never cite the new ADR's number in maintained text: it does not exist yet.
- `cursor-rules/dispatch.head.md` stays as it is. Cursor requests a blocking launch, which is step 1 of the rule.
- Never hand-edit `internal/assets/embedded/`. After any edit under `skills/`, `agents/` or `cursor-rules/`, run `go generate ./internal/assets/` and stage what it changed.
- In a budget row (`skillBudgets` in `internal/repoguard/budgets_test.go`), set the two numbers to the exact `wc -l` and `wc -w` of the edited file, and put the given `0601:` note at the front of the existing comment. The counts below were measured on this text; a different count means the text differs from the plan. Run `gofmt -w internal/repoguard/budgets_test.go` afterwards.
- Run every test under `timeout --kill-after=10s 10m`. Never run the full suite in a task.
- **Mutation check** (each task has one): copy the edited file to a temp file first, delete the named clause, run the named test, see it fail naming that clause, and restore from the copy. Never restore with `git checkout`, which would drop your uncommitted edit.

## Review Focus

The tests prove the text is present, not that agents follow it. These five situations are the most likely to bite, and Task 1 pins the clause that answers each one:

1. The report arrives before the parent ends its turn: it must not wait for a reply it already has. ("If the report has already reached you, do not wait.")
2. The harness moves a dispatched agent's own command to the background: it keeps blocking on that command and does not end its turn. (step 5)
3. The person asks something while a child is running: the parent answers, and the child stays pending. ("*A message from the person or your caller:*")
4. A child already treated as failed reports late: the report is ignored. ("Ignore a late report from a child you already treated as failed.")
5. A bare `completed` arrives without a report: it is not proof the child finished. (the *Composition* sentence that stays)

---

### Task 1: The waiting rule in the convention

**Files:**
- Modify: `skills/docket-convention/SKILL.md` (*Composition*; a new paragraph before `### Skill layer — the workflow role skills`; *Docket memory*)
- Modify: `skills/docket-convention/references/memory.md` (*Harvest*)
- Modify: `docs/reference/glossary.md` (*Dispatch*), `docs/concepts/skills-agents-dispatch.md`, `docs/comparison/ai-native-sdlc-playbook.md`
- Test: `internal/repoguard/prose_contracts_test.go`, `internal/repoguard/memory_agents_contracts_test.go`, `internal/repoguard/budgets_test.go`

**Interfaces:**
- Produces: the paragraph title **Waiting for a dispatched agent.** and its step numbers 1 to 6. Later tasks point at it as "the convention's *Waiting for a dispatched agent*" and cite "step 5".

- [ ] **Step 1: Write the failing tests.** In `proseContracts`, replace the `test_composition_wiring` row and its comment with:

```go
	// tests/test_composition_wiring.sh — how a parent waits for a dispatched agent.
	{sentinel: "test_composition_wiring", file: "skills/docket-convention/SKILL.md",
		present: []string{"**Waiting for a dispatched agent.**"}, absent: []string{"will spawn"}},
```

Append to `alignmentContracts` (it matches whitespace-collapsed, so wrapped phrases are fine):

```go
	// change 0601 — one rule for waiting on a dispatched agent. The convention
	// owns it; every other file points at it. Each present phrase binds one
	// step to its claim; each absent phrase is wording the rule replaced.
	{sentinel: "change_0601_waiting_rule", file: "skills/docket-convention/SKILL.md",
		present: []string{
			"**A child has returned when its final report has reached you.** A launch acknowledgement is not a return, and neither is a notice that it has not reported yet.",
			"1. **Ask for a blocking dispatch** wherever the harness offers one.",
			"2. **If the child was launched in the background, end your turn** and let its report wake you.",
			"make sure no command of your own is still running. Do not send your final report.",
			"If the report has already reached you, do not wait.",
			"Ignore a late report from a child you already treated as failed.",
			"*A message from the person or your caller:* handle it normally. The child is still pending.",
			"*A notice that the child is waiting on its own background work and has not reported:* the child is healthy and still working. If you are the main session, end your turn again.",
			"If you were dispatched or forked yourself, first send that child this message, once for each such notice: \"Do not end your turn while a command of yours is running: block until it exits, then carry on with your task from where you were. Send your final report only when the whole task is finished.\"",
			"*A notice that the child failed or was stopped:* it returned nothing usable. Follow the site's own handling for that. If the site has none, use its unavailable-dispatch posture, except that `inline` becomes a halt.",
			"4. **Never** sleep, poll, read the child's transcript, or watch git or files for its result. Never dispatch a second child because the first has not answered.",
			"5. **If you were dispatched or forked, never end your turn while a command of your own is running,** whether you are the parent or the child. If the harness moves your command to the background, keep blocking on that same command with foreground calls until it exits",
			"6. **If the harness makes you report before the child has returned,** say that the child is still running and name it. Never present the child's work as finished.",
			"A caller must **not** read a bare `completed` as proof the child finished",
			"**never adopts or commits a child's uncommitted working-tree files**",
		},
		absent: []string{
			"to await a task-notification",
			"has no channel to receive one",
			"the parent suspends until the child returns",
			"on the same blocking terms",
			"in-context as the dispatch's return",
		}},
	{sentinel: "change_0601_docs", file: "docs/reference/glossary.md",
		present: []string{"A child has returned when its final report has reached the parent."},
		absent:  []string{"it never backgrounds a child and yields"}},
	{sentinel: "change_0601_docs", file: "docs/concepts/skills-agents-dispatch.md",
		present: []string{"hand their result back in their final report"},
		absent:  []string{"back in the dispatch return"}},
	{sentinel: "change_0601_docs", file: "docs/comparison/ai-native-sdlc-playbook.md",
		present: []string{"dispatched agents never end a turn to wait for a command"},
		absent:  []string{"forked children never yield"}},
```

In `memoryContracts`:
- convention row, `present`: change `never a prompt, a wait, a retry loop, a halt, …` to `"never a prompt, a wait beyond the child's own reply, a retry loop, a halt, a blocked marker, or a changed disposition"`; `absent`: add `"never a prompt, a wait, a retry loop"`.
- `references/memory.md` row, `present`: add `"Dispatch the writer with that payload, then wait by the convention's *Waiting for a dispatched agent*"` and `"nothing below starts before its final report has reached you"`.

- [ ] **Step 2: Run them and see them fail.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard -run 'TestProseContracts|TestAlignmentContracts|TestMemoryAgentContracts'`
Expected: FAIL. Every new `present` phrase is reported missing except "**never adopts or commits a child's uncommitted working-tree files**", which already exists and must survive. Every new `absent` phrase is reported present. An `absent` phrase that does not fail here is a broken row.

- [ ] **Step 3: Edit *Composition*** in `skills/docket-convention/SKILL.md`. It is one long line; make exactly these replacements:

| Current text | New text |
|---|---|
| `**foreground** (the parent suspends until the child returns), **unconditional**` | `**foreground** (per *Waiting for a dispatched agent* below), **unconditional**` |
| `foreground and unconditional on the same blocking terms, but hybrid` | `foreground and unconditional on the same terms (*Waiting for a dispatched agent*), but hybrid` |
| `**in-context as the dispatch's return**` | `**in-context as the critic's final report**` |
| from `**Foreground means the parent *actively blocks*` through `Reciprocally, a caller must **not** read a bare` | `Every dispatch waits by *Waiting for a dispatched agent* below. A caller must **not** read a bare` |
| ``then `run.verdict` on the returning run)`` | ``then `run.verdict` once the run has returned)`` |

The rest of the caller sentence (``bare `completed` as proof the child finished: it verifies …``) stays.

- [ ] **Step 4: Add the rule** as its own paragraph after the **Configuring the layer** paragraph and before `### Skill layer — the workflow role skills`, with a blank line on each side:

```markdown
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
```

- [ ] **Step 5: Edit the memory text.** In *Docket memory*'s **Best-effort rule**, change `never a prompt, a wait, a retry loop,` to `never a prompt, a wait beyond the child's own reply, a retry loop,`. In `references/memory.md` *Harvest*, insert this after step 2 (*PR thread*) and renumber the old steps 3 to 7 as 4 to 8. Both kill paths read *Harvest*, so this covers them too:

```markdown
3. **Dispatch and wait.** Dispatch the writer with that payload, then wait by the convention's
   *Waiting for a dispatched agent*; nothing below starts before its final report has reached you.
```

- [ ] **Step 6: Edit the docs.** In the glossary's *Dispatch* entry, replace the first paragraph ("Launching a named agent … never backgrounds a child and yields.") with:

```markdown
Launching a named agent to do a step and waiting for it to return. A child has returned when its
final report has reached the parent. Where the harness blocks, the report comes back with the call;
where it launches the child in the background, the parent ends its turn and the report wakes it. The
parent never sleeps, polls, or launches a second child because the first has not answered.
```

In `docs/concepts/skills-agents-dispatch.md`, change `their result back in the dispatch return. Three do not:` to `their result back in their final report. Three do not:`. In the playbook's "Autonomy without a human channel" row, change `forked children never yield;` to `dispatched agents never end a turn to wait for a command;`.

- [ ] **Step 7: Update the budget rows and regenerate.**

| Row | New numbers | Note |
|---|---|---|
| `docket-convention/SKILL.md` | 389, 8455 | `0601: the waiting rule for every dispatched agent replaces the never-yield sentence (376/7956 -> 389/8455);` |
| `docket-convention/references/memory.md` | 99, 818 | `0601: the Harvest section gains its dispatch-and-wait step (97/788 -> 99/818);` |

Run: `go generate ./internal/assets/`

- [ ] **Step 8: Run the tests and see them pass.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard ./internal/assets`
Expected: both `ok`.

- [ ] **Step 9: Mutation check.** In `skills/docket-convention/SKILL.md`, delete each of the rule's steps 2, 3, 4, 5 and 6 in turn, and then the words "beyond the child's own reply". `TestAlignmentContracts` must fail for each step, and `TestMemoryAgentContracts` for the last one.

- [ ] **Step 10: Commit.**

```bash
git add skills/docket-convention/SKILL.md \
  skills/docket-convention/references/memory.md \
  docs/reference/glossary.md \
  docs/concepts/skills-agents-dispatch.md \
  docs/comparison/ai-native-sdlc-playbook.md \
  internal/repoguard/prose_contracts_test.go \
  internal/repoguard/memory_agents_contracts_test.go \
  internal/repoguard/budgets_test.go \
  internal/assets/embedded/manifest.json \
  internal/assets/embedded/tree/skills/docket-convention/SKILL.md \
  internal/assets/embedded/tree/skills/docket-convention/references/memory.md
git commit -m "docs(skills): one rule for waiting on a dispatched agent (change 0601)"
```

---

### Task 2: The run-tracker step

**Files:**
- Modify: `cursor-rules/run-tracker.md` (step 2), `AGENTS.md` (the same step in the managed `docket:dispatch` block; `CLAUDE.md` is a symlink to it)
- Modify: `skills/docket-convention/references/agent-layer.md`, `docs/concepts/run-tracker.md`
- Test: `internal/repoguard/prose_contracts_test.go`, `internal/repoguard/budgets_test.go`

**Interfaces:**
- Consumes: nothing from Task 1. The block must stand alone, because callers read it without the convention.

- [ ] **Step 1: Write the failing tests.** Append to `alignmentContracts`:

```go
	{sentinel: "change_0601_run_tracker_step", file: "cursor-rules/run-tracker.md",
		present: []string{
			"2. The run has returned when its **final report has reached you**. Then run `run.verdict` with `<key>`, even if the notice also mentions leftover background work.",
			"A notice that the agent failed or was stopped counts as a return too.",
			"A notice that the agent has **not reported yet**, or is waiting on its own background work, is not a return: the run is alive and wakes itself. End your turn again and leave it alone",
			"Without a key, run the verdict with `--unattributed` plus any change id the report names.",
		},
		absent: []string{"or its completion notification arrives"}},
	{sentinel: "change_0601_docs", file: "skills/docket-convention/references/agent-layer.md",
		present: []string{"Once the coordinator's final report has arrived, the parent asks that keyed run tracker for the verdict"},
		absent:  []string{"After foreground completion"}},
	{sentinel: "change_0601_docs", file: "docs/concepts/run-tracker.md",
		present: []string{
			"worker runs, then its final report arrives",
			"A notice that the worker has not reported yet, or is waiting on its own background work, means the run is alive",
		},
		absent: []string{"then a completion notification arrives"}},
```

- [ ] **Step 2: Run them and see them fail.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard -run TestAlignmentContracts`
Expected: FAIL on every phrase in the three rows.

- [ ] **Step 3: Replace step 2** (from `2. After the run returns, or its completion notification arrives` up to `3. Only`) in `cursor-rules/run-tracker.md`:

```markdown
2. The run has returned when its **final report has reached you**. Then run `run.verdict` with
   `<key>`, even if the notice also mentions leftover background work. A notice that the agent
   failed or was stopped counts as a return too. A notice that the agent has **not reported yet**, or
   is waiting on its own background work, is not a return: the run is alive and wakes itself. End
   your turn again and leave it alone, because a verdict on a live run can take its test suite away
   or spend its only retry. If the person asks before the report arrives, say the run has not
   reported yet. Without a key, run the verdict with `--unattributed` plus any change id the report
   names. Obey the resulting `run-*` report line exactly, never its exit code or the child's prose.
```

- [ ] **Step 4: Regenerate, then update `AGENTS.md`.** Run `go generate ./internal/assets/`, then make the identical step 2 replacement inside the `docket:dispatch` block of `AGENTS.md`. Touch nothing else in that file. `TestCommittedCodexDispatchMatchesGenerator` compares the block byte for byte with the generator.

- [ ] **Step 5: Edit `agent-layer.md`.** Replace the lines from `transaction. After foreground completion, the parent asks` through `never claim proof.` with:

```markdown
transaction. Once the coordinator's final report has arrived, the parent asks that keyed run tracker
for the verdict; thread/turn ids and coordinator prose are diagnostic output, never claim proof.
```

- [ ] **Step 6: Edit `docs/concepts/run-tracker.md`.** In the diagram, change `worker runs, then a completion notification arrives` to `worker runs, then its final report arrives`. In *The invariants*, change `- A completion notification is the worker's claim, never the parent's` to `- The worker's final report is the worker's claim, never the parent's`. Insert this bullet immediately before the "**The verdict** (`docket run verdict <key>`)" bullet:

```markdown
- **When to ask.** The parent asks for a verdict once the worker's final
  report has arrived, or the harness says the worker failed or was stopped.
  A notice that the worker has not reported yet, or is waiting on its own
  background work, means the run is alive: a verdict then can take its test
  suite away or spend its only retry.
```

- [ ] **Step 7: Update the budgets.** `docket-convention/references/agent-layer.md` becomes 214, 1997 with the note `0601: the parent asks for the verdict once the final report has arrived (214/1993 -> 214/1997);`. `dispatchBudget` goes from 964 to 1060, with `0601: step 2 says when a run has returned and leaves a waiting run alone (was 964);` at the front of its comment. It stays below `dispatchOld` (1156). Run `go generate ./internal/assets/` again for `agent-layer.md`.

- [ ] **Step 8: Run the tests and see them pass.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard ./internal/assets ./internal/harness/... ./internal/reposeed`
Run: `timeout --kill-after=10s 10m go test ./internal/app -run TestDispatchBlockFitsOneClaudeHook -v`
Expected: all `ok`; the largest dispatch section is about 8,485 characters, under the 10,000 cap.

- [ ] **Step 9: Mutation check.** Delete the sentence starting "A notice that the agent has **not reported yet**" from `cursor-rules/run-tracker.md`: `TestAlignmentContracts` fails. Restore it, then change one word of step 2 in `AGENTS.md` only: `TestCommittedCodexDispatchMatchesGenerator` fails. Restore.

- [ ] **Step 10: Commit.**

```bash
git add cursor-rules/run-tracker.md \
  AGENTS.md \
  skills/docket-convention/references/agent-layer.md \
  docs/concepts/run-tracker.md \
  internal/repoguard/prose_contracts_test.go \
  internal/repoguard/budgets_test.go \
  internal/assets/embedded/manifest.json \
  internal/assets/embedded/tree/cursor-rules/run-tracker.md \
  internal/assets/embedded/tree/skills/docket-convention/references/agent-layer.md
git commit -m "docs(run-tracker): ask for a verdict only once the run has reported (change 0601)"
```

---

### Task 3: Finalize runs the memory writer last

**Files:**
- Modify: `skills/docket-finalize-change/SKILL.md` (steps 4, 5 and 9; new step 13)
- Test: `internal/repoguard/finalize_rebuild_test.go`, `internal/repoguard/memory_agents_contracts_test.go`, `internal/repoguard/prose_contracts_test.go`, `internal/repoguard/budgets_test.go`

**Interfaces:**
- Consumes: *Waiting for a dispatched agent*, step 5 (Task 1), and *Harvest*'s dispatch-and-wait step (Task 1).

- [ ] **Step 1: Write the failing tests.** In `finalize_rebuild_test.go`, replace the constant `rebuildTerminator = "## Link check"` with these two, and pass `memoryStepAnchor` as the terminator in `TestFinalizeRebuildContract`'s `sliceSection` call, so the rebuild section still ends where the rebuild does:

```go
	memoryStepAnchor   = "### 13. Memory harvest"
	memoryTerminator   = "## Link check"
```

Add after `TestFinalizeRebuildContract`:

```go
// TestFinalizeMemoryHarvestIsLast pins that the memory writer is dispatched
// only in the last numbered step, after the rebuild, so a writer that is slow,
// fails, or never replies has nothing left to block (change 0601).
func TestFinalizeMemoryHarvestIsLast(t *testing.T) {
	content := readGuarded(t, guardRoot(t), finalizeSkillRel)
	// sliceSection fails when the memory heading is missing or does not follow
	// the rebuild heading.
	sliceSection(t, finalizeSkillRel, content, rebuildStepAnchor, memoryStepAnchor)
	sec := sliceSection(t, finalizeSkillRel, content, memoryStepAnchor, memoryTerminator)
	if strings.Contains(sec, "\n### ") {
		t.Errorf("%s: a step follows the memory harvest — the harvest must be the last step", finalizeSkillRel)
	}
	before, _, _ := strings.Cut(content, memoryStepAnchor)
	if strings.Contains(before, "docket-memory-writer") {
		t.Errorf("%s: docket-memory-writer is named before the memory-harvest step", finalizeSkillRel)
	}
	assertBindings(t, finalizeSkillRel, collapseWS(sec), []binding{
		{"dispatch only after steps 10-12", "only after steps 10–12 have finished or been skipped"},
		{"waits by the convention", "wait by the convention's \\*Waiting for a dispatched agent\\*, and submit its proposals"},
		{"waiting line states the finished steps", "line you leave while waiting states the merge, cleanup, sync, and rebuild outcomes and that only the memories are pending"},
		{"halted run still harvests", "halted on a later change still harvests the changes it closed out"},
		{"bootstrap again after a rebuild", "If step 12 replaced the binary, run the capability bootstrap again before submitting"},
		{"never changes the disposition", "go in the final report and never change the disposition"},
	})
}
```

In `memoryContracts`'s finalize row, change ``never for a `root-archived` result's `carried_ids` `` to a capital **N** (``Never for a …``). Append to `alignmentContracts`:

```go
	{sentinel: "change_0601_gate_yield", file: "skills/docket-finalize-change/SKILL.md",
		present: []string{
			"you may **never** yield to wait for a gate — a gate is a command (the convention's *Waiting for a dispatched agent*, step 5)",
			"(a dispatched agent never yields to wait for a gate)",
		},
		absent: []string{"you have no such channel", "(a dispatched agent never yields)", "**Memory harvest.** After"}},
```

- [ ] **Step 2: Run them and see them fail.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard -run 'TestFinalize|TestMemoryAgent|TestAlignmentContracts'`
Expected: FAIL. Both finalize tests report the missing `### 13. Memory harvest` anchor, the memory row reports the missing `Never for a`, and the `change_0601_gate_yield` row fails on all five phrases.

- [ ] **Step 3: Move the harvest.** Delete the whole **Memory harvest.** paragraph at the end of step 9 (between the **Ticket update.** paragraph, which stays, and `### 10. Cleanup`). Insert this between the end of step 12 and `## Link check`:

```markdown
### 13. Memory harvest — last, best-effort

Dispatch the memory writer only after steps 10–12 have finished or been skipped, so a writer that is slow, fails, or never replies has nothing left to block. For each change this run closed out with a fresh `done-archived`, `stacked-merged`, or `root-archived`, one change at a time: read `../docket-convention/references/memory.md` *Harvest* now (blocking), dispatch `docket-memory-writer` with outcome `merged` under the convention's *Docket memory* best-effort rule, wait by the convention's *Waiting for a dispatched agent*, and submit its proposals. Never for a `root-archived` result's `carried_ids`, never after `already-closed-out`, and never after `contended`, `blocked`, or `unknown`. A run that halted on a later change still harvests the changes it closed out. The line you leave while waiting states the merge, cleanup, sync, and rebuild outcomes and that only the memories are pending. If step 12 replaced the binary, run the capability bootstrap again before submitting. The harvest's lines go in the final report and never change the disposition.
```

- [ ] **Step 4: Limit the two yield sentences to gates.**

| Where | Current text | New text |
|---|---|---|
| step 4 | `Running as a dispatched or forked child you have no such channel, so you may **never** yield — observe by *blocking* instead,` | `Running as a dispatched or forked child you may **never** yield to wait for a gate — a gate is a command (the convention's *Waiting for a dispatched agent*, step 5) — so observe by *blocking* instead,` |
| step 5 | `(a dispatched agent never yields)` | `(a dispatched agent never yields to wait for a gate)` |

- [ ] **Step 5: Update the budget row and regenerate.** `docket-finalize-change/SKILL.md` becomes 248, 6555 with the note `0601: the memory harvest moves from step 9 to a last step 13; the yield rule is limited to gates (246/6446 -> 248/6555);`. Run `go generate ./internal/assets/`.

- [ ] **Step 6: Run the tests and see them pass.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard ./internal/assets`
Expected: both `ok`, including `TestMemoryAgentDispatchSites` (finalize is still a writer site) and `TestFinalizeRebuildContract`.

- [ ] **Step 7: Mutation check.** Move the whole step 13 section above `### 12.`: `TestFinalizeMemoryHarvestIsLast` fails. Restore, then delete "Dispatch the memory writer only after steps 10–12 have finished or been skipped": it fails again. Restore.

- [ ] **Step 8: Commit.**

```bash
git add skills/docket-finalize-change/SKILL.md \
  internal/repoguard/finalize_rebuild_test.go \
  internal/repoguard/memory_agents_contracts_test.go \
  internal/repoguard/prose_contracts_test.go \
  internal/repoguard/budgets_test.go \
  internal/assets/embedded/manifest.json \
  internal/assets/embedded/tree/skills/docket-finalize-change/SKILL.md
git commit -m "docs(finalize): run the memory writer last, after the rebuild (change 0601)"
```

---

### Task 4: Auto-groom, its critic, and integration repair

**Files:**
- Modify: `skills/docket-auto-groom/SKILL.md` (Step 3), `agents/docket-auto-groom-critic.md`, `agents/docket-integration-repair.md`
- Regenerate: `internal/harness/{claude,codex,cursor,opencode}/testdata/golden/` for the two agents
- Test: `internal/repoguard/prose_contracts_test.go`, `internal/repoguard/budgets_test.go`

**Interfaces:**
- Consumes: *Waiting for a dispatched agent* and its step 5 (Task 1).

- [ ] **Step 1: Write the failing tests.** Append to `alignmentContracts`:

```go
	{sentinel: "change_0601_auto_groom_critic", file: "skills/docket-auto-groom/SKILL.md",
		present: []string{
			"this re-check is dispatched and waited for exactly like the first pass, per the convention's *Waiting for a dispatched agent*",
			"The verdict is the critic's **final report** and nothing else. Wait for it by the convention's *Waiting for a dispatched agent*",
			"These steps start only when the critic has **returned without a legible verdict or has failed** — never while it has not reported yet.",
			"Still no verdict ⇒ the groom **abstains** for this stub",
			"Never a third dispatch",
		},
		absent: []string{
			"never-yield rule",
			"actively blocking on",
			"The groom never waits for a message, a notification",
			"whatever mechanism makes the parent block",
			"treat it as a failed dispatch attempt",
			"never an indefinite wait",
		}},
	{sentinel: "change_0601_auto_groom_critic", file: "agents/docket-auto-groom-critic.md",
		present: []string{"your dispatcher is waiting for it"},
		absent:  []string{"your dispatcher is blocking on it"}},
	{sentinel: "change_0601_child_commands", file: "agents/docket-integration-repair.md",
		present: []string{
			"**Never end your turn while a command of your own is running.**",
			"keep blocking on that same command with foreground calls until it exits",
		}},
```

- [ ] **Step 2: Run them and see them fail.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard -run TestAlignmentContracts`
Expected: FAIL on every phrase in the three rows except "Never a third dispatch", which already exists and must survive.

- [ ] **Step 3: Edit auto-groom's Step 3.** In its first paragraph, change `dispatched foreground exactly like the first pass, per the convention's *Composition* never-yield rule)` to `dispatched and waited for exactly like the first pass, per the convention's *Waiting for a dispatched agent*)`. Replace the next two paragraphs with the text below. The second drops "never an indefinite wait", because the rule sets no timeout for a child that never replies.

```markdown
**Receiving the verdict.** The verdict is the critic's **final report** and nothing else. Wait for it by the convention's *Waiting for a dispatched agent*: the report comes back with the dispatch call or wakes you after it. The critic never sends a verdict as an agent message, so never wait for one.

**No-verdict posture (bounded — two steps, then out).** These steps start only when the critic has **returned without a legible verdict or has failed** — never while it has not reported yet. Make **one collect attempt** (read the critic's completed final report where the harness surfaces it, never its transcript), and failing that **one fresh foreground re-dispatch** of the critic over the same draft. Still no verdict ⇒ the groom **abstains** for this stub (→ Step 4's **Abstain** exit in full, the `auto_groomable: false` flip included — left armed, the stub stays auto-groomable and the drain re-selects it, forfeiting *Termination & concurrency*), recording the return-channel diagnostic in the `blocked_note`, the human's re-enable cue. Never a third dispatch. Re-dispatching a critic is safe where a build worker is not — it is read-only over prose, holds no worktree, and writes no git state, so `yielded-worker-return-closes-every-door`'s closed-doors analysis does not bind here.
```

- [ ] **Step 4: Edit the agents.** In `agents/docket-auto-groom-critic.md`, change `your dispatcher is blocking on it.` to `your dispatcher is waiting for it.`. In `agents/docket-integration-repair.md`, insert this paragraph between the `Charter:` paragraph and `Your dispatch payload names the repository's visibility`:

```markdown
**Never end your turn while a command of your own is running.** A suite run is yours until it exits. If the harness moves your command to the background, keep blocking on that same command with foreground calls until it exits, then carry on (the convention's *Waiting for a dispatched agent*, step 5).
```

- [ ] **Step 5: Update the budget row and regenerate.** `docket-auto-groom/SKILL.md` becomes 69, 1640 with the note `0601: the critic is waited for by the convention's one waiting rule; the no-verdict steps start only after a return or failure (69/1676 -> 69/1640);`. Then run:

```bash
go generate ./internal/assets/
for h in claude codex cursor opencode; do timeout --kill-after=10s 10m go test "./internal/harness/$h" -run Golden -update; done
git diff --stat -- internal/harness
```

Expected: exactly eight golden files change, the critic and integration-repair files in each harness, and their diff is only the text of Step 4.

- [ ] **Step 6: Run the tests and see them pass.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard ./internal/assets ./internal/harness/...`
Expected: all `ok`.

- [ ] **Step 7: Mutation check.** Delete "— never while it has not reported yet" from auto-groom, then the bold sentence from `agents/docket-integration-repair.md`: `TestAlignmentContracts` fails each time. Restore each.

- [ ] **Step 8: Commit.**

```bash
git add skills/docket-auto-groom/SKILL.md \
  agents/docket-auto-groom-critic.md \
  agents/docket-integration-repair.md \
  internal/repoguard/prose_contracts_test.go \
  internal/repoguard/budgets_test.go \
  internal/assets/embedded/manifest.json \
  internal/assets/embedded/tree/skills/docket-auto-groom/SKILL.md \
  internal/assets/embedded/tree/agents/docket-auto-groom-critic.md \
  internal/assets/embedded/tree/agents/docket-integration-repair.md \
  internal/harness/claude/testdata/golden/docket-auto-groom-critic.md \
  internal/harness/claude/testdata/golden/docket-integration-repair.md \
  internal/harness/codex/testdata/golden/docket-auto-groom-critic.toml \
  internal/harness/codex/testdata/golden/docket-integration-repair.toml \
  internal/harness/cursor/testdata/golden/docket-auto-groom-critic.md \
  internal/harness/cursor/testdata/golden/docket-integration-repair.md \
  internal/harness/opencode/testdata/golden/docket-auto-groom-critic.md \
  internal/harness/opencode/testdata/golden/docket-integration-repair.md
git commit -m "docs(agents): auto-groom and integration repair follow the waiting rule (change 0601)"
```

---

### Task 5: A child that has not reported is not a malformed return

**Files:**
- Modify: `skills/docket-build/SKILL.md` (*Reading a worker's return*, *Halting conditions*, *Gate run posture*)
- Modify: `skills/docket-implement-next/references/fix-pass.md` (*Tasks, batching, commits*), `skills/docket-implement-next/SKILL.md` (Step 4, **Verification (parent).**)
- Test: `internal/repoguard/prose_contracts_test.go`, `internal/repoguard/budgets_test.go`

**Interfaces:**
- Consumes: *Waiting for a dispatched agent* and its step 5 (Task 1).

The rule never to replace a worker that may still be running stays everywhere. What changes is when a return is judged: only after the worker has returned or failed.

- [ ] **Step 1: Write the failing tests.** Append to `alignmentContracts`:

```go
	{sentinel: "change_0601_unreported_worker", file: "skills/docket-build/SKILL.md",
		present: []string{
			"Read a return only once the worker **has returned or failed**, per the convention's *Waiting for a dispatched agent*. A worker that has not reported yet has no outcome to judge: keep waiting for it.",
			"**A worker that has returned or failed left a malformed or unverifiable return** (one that has not reported yet is waited for, never halted on)",
			"may **never** yield to wait for a gate — a gate is a command",
			"**Waiting for a gate is not waiting for a worker (clause 4).**",
			"Waiting for a dispatched worker follows the convention's *Waiting for a dispatched agent* instead.",
		},
		absent: []string{
			"has no such channel",
			"does not relax the never-yield rule",
			"yielding control across execution phases",
		}},
	{sentinel: "change_0601_unreported_worker", file: "skills/docket-implement-next/references/fix-pass.md",
		present: []string{
			"A fix worker that has not reported yet is waited for, per the convention's *Waiting for a dispatched agent*. One that **has returned or failed** without a schema-valid outcome may still be **running**",
		},
		absent: []string{"a blocked foreground controller has no clock"}},
	{sentinel: "change_0601_unreported_worker", file: "skills/docket-implement-next/SKILL.md",
		present: []string{
			"Verify only once the plan-writer has returned or failed (convention, *Waiting for a dispatched agent*); one that has not reported yet is waited for.",
		}},
```

- [ ] **Step 2: Run them and see them fail.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard -run TestAlignmentContracts`
Expected: FAIL on every phrase in the three rows.

- [ ] **Step 3: Edit `skills/docket-build/SKILL.md`** in four places.

(a) New first paragraph under `## Reading a worker's return`, before "Valid outcomes are":

```markdown
Read a return only once the worker **has returned or failed**, per the convention's *Waiting for a
dispatched agent*. A worker that has not reported yet has no outcome to judge: keep waiting for it.
```

(b) In *Halting conditions*, change `- **A worker return is malformed or unverifiable** — a missing,` to the two lines below. The rest of the bullet stays:

```markdown
- **A worker that has returned or failed left a malformed or unverifiable return** (one that has not
  reported yet is waited for, never halted on) — a missing,
```

(c) Replace clause 4 of *Gate run posture*. The rule is unchanged; only its reason is:

```markdown
4. Whether you may **yield** while the gate runs is decided by *your own* dispatch posture, never by
   the gate's. Only a **top-level session agent**, able to receive a resumption signal, may yield and
   then make short observations of that artifact. A build role running as a **dispatched or forked
   child** may **never** yield to wait for a gate — a gate is a command, so step 5 of the
   convention's *Waiting for a dispatched agent* applies: it observes by *blocking* instead —
   repeated short foreground reads of the artifact, control never handed back to its caller mid-gate.
```

(d) Replace the paragraph starting "**This does not relax the never-yield rule for dispatched subagents (clause 4).**", up to `### Build-findings checkpoint`:

```markdown
**Waiting for a gate is not waiting for a worker (clause 4).** An external **gate process**
continuing while the responsible agent makes bounded observations of its durable result is
permitted; a dispatched or forked agent ending its turn to wait for that gate is not. Which branch
applies is settled by *who observes*, not by what is running — yielding on a gate belongs to a
**top-level session agent** only, and docket's default path has none: this role runs inside
`docket-implement-next` Step 5, itself dispatched. Not hypothetical — dispatched build workers here
have yielded to await a gate completion event and gone unresumed. Waiting for a dispatched worker
follows the convention's *Waiting for a dispatched agent* instead.
```

- [ ] **Step 4: Edit `fix-pass.md`.** Replace the paragraph starting "A fix worker that returns without a schema-valid outcome":

```markdown
A fix worker that has not reported yet is waited for, per the convention's *Waiting for a dispatched
agent*. One that **has returned or failed** without a schema-valid outcome may still be **running**:
never discard the worktree and dispatch a fresh worker for that finding, however dead the first one
looks. Halt instead — abort-and-report, the change staying `in-progress` with the reason
recorded, the worktree left exactly as it stands. The trigger is the malformed return you
observed, never elapsed time; a waiting controller has no clock.
```

- [ ] **Step 5: Edit `skills/docket-implement-next/SKILL.md`.** In Step 4's **Verification (parent).** paragraph, insert before "On a malformed return, a missing or mismatched `plan:`":

```markdown
Verify only once the plan-writer has returned or failed (convention, *Waiting for a dispatched agent*); one that has not reported yet is waited for.
```

- [ ] **Step 6: Update the budget rows and regenerate.**

| Row | New numbers | Note |
|---|---|---|
| `docket-build/SKILL.md` | 392, 3969 | `0601: worker-return rules apply only to a worker that has returned or failed; the yield rule is limited to gates (386/3878 -> 392/3969);` |
| `docket-implement-next/SKILL.md` | 230, 8989 | `0601: a plan-writer that has not reported yet is waited for, never read as malformed (230/8965 -> 230/8989);` |
| `docket-implement-next/references/fix-pass.md` | 190, 1973 | `0601: a fix worker that has not reported yet is waited for, never read as malformed (189/1954 -> 190/1973);` |

Run: `go generate ./internal/assets/`

- [ ] **Step 7: Run the tests and see them pass.**

Run: `timeout --kill-after=10s 10m go test ./internal/repoguard ./internal/assets`
Expected: both `ok`, including `TestTaskTestTimeLimitContract` and `TestInlineRoleStopScoping`, which pin neighboring sentences in `docket-build`.

- [ ] **Step 8: Check for leftovers.**

Run: `git grep -n -i -E 'never-yield|task-notification|no such channel|actively block|(is|are) blocking on|completion notification arrives' -- skills agents cursor-rules AGENTS.md docs/concepts docs/guide docs/reference docs/comparison docs/install`
Expected: no output (exit 1).

- [ ] **Step 9: Mutation check.** Delete paragraph (a), then the parenthesis in (b), then "Waiting for a dispatched worker follows …" in (d), then the first sentence of the fix-pass paragraph, then the implement-next sentence. `TestAlignmentContracts` fails each time. Restore each.

- [ ] **Step 10: Commit.**

```bash
git add skills/docket-build/SKILL.md \
  skills/docket-implement-next/SKILL.md \
  skills/docket-implement-next/references/fix-pass.md \
  internal/repoguard/prose_contracts_test.go \
  internal/repoguard/budgets_test.go \
  internal/assets/embedded/manifest.json \
  internal/assets/embedded/tree/skills/docket-build/SKILL.md \
  internal/assets/embedded/tree/skills/docket-implement-next/SKILL.md \
  internal/assets/embedded/tree/skills/docket-implement-next/references/fix-pass.md
git commit -m "docs(build): judge a worker's return only once it has returned (change 0601)"
```

---

## Coordinator work outside the tasks

Build workers do none of this. These are writes on the metadata branch, made by the implement-next coordinator after the build.

1. **A new ADR through `docket-adr`.** Decision: a parent may end its turn to wait for a child agent; a dispatched agent never ends its turn to wait for a command. It rests on the 2026-12-27 probes in the spec's *What the harnesses do* table (Claude Code 2.1.330 to 2.1.358, OpenCode 1.19.6), and it records those versions and modes with the finding. It replaces two things: ADR-0024's "Update — 2026-07-12" never-yield note, and the "while the dispatcher actively blocks" part of ADR-0085's decision. ADR-0085's single channel, the critic's final report, stands.
2. **Dated pointers** to the new ADR on ADR-0024 and ADR-0085.
3. **Docket memory `yielded-worker-return-closes-every-door`**, through `memory.update`: correct `## Apply` itself, not only the war story, because agents receive *Apply* word for word.
   - Keep: never race, replace, or adopt the files of a child that may still be running.
   - Remove: that a subagent has no channel for a notification, and that a pause is a malformed return.
   - Add: a notice that the child is waiting on its own background work means it is alive. Message that same child as the convention's rule says, and wait. The closed doors apply to a child that returned without a valid outcome.
   - Check that the `hook` line still matches the corrected text.

## Human steps for the results file

Skills and agents load when a session starts, so these need the merged binary installed and a fresh terminal session. They are not tasks:

1. The next finalize that dispatches the memory writer: the writer starts after the rebuild, there is no sleep or polling, one report names the memories, and nothing is left running.
2. The next implement-next: every child is waited for by the rule, and `run.verdict` runs once, after the final report.
3. The next auto-groom: one critic run per round.
4. Any run whose child pauses on its own command: the child finishes its whole task, and the caller does not check the run tracker early. This cannot be scheduled, so look for it in the first few long builds.

If a check fails, revert the whole change, rebuild and reinstall the binary, and start a new session. Reverting only the convention paragraph would leave the other sites pointing at nothing.
