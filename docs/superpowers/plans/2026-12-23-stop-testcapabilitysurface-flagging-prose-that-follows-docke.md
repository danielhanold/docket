<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0598 — Stop TestCapabilitySurface flagging prose that follows "docket memory"](../../changes/archive/2026-12-23-0598-stop-testcapabilitysurface-flagging-prose-that-follows-docke.md)**
<!-- docket:backlink:end -->

# Stop TestCapabilitySurface flagging prose that follows a docket family name — Implementation Plan

> **For agentic workers:** this plan is executed by `docket-build`, task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make `TestCapabilitySurface` count a `docket <family> <word>` match in prose only when `<word>` is a flag or a real catalog subcommand of that family, while every match inside code (fenced block or inline backtick span) still counts exactly as today.

**Architecture:** Everything stays in `internal/repoguard/capability_surface_test.go`. The existing catalog derivation is extended to return each family's subcommands (the third `argv` element) from the same single `docket capabilities --json` run. The scanner keeps its regex, gains fence-state tracking and an odd-backtick inline-code test per match, and applies the new counting rule before the unchanged allow/exempt/violation handling.

**Tech Stack:** Go standard library (`regexp`, `strings`, `encoding/json`, `os/exec`), `go test`.

**Spec:** `docs/superpowers/specs/2026-12-23-stop-testcapabilitysurface-flagging-prose-that-follows-docke-design.md` (on the `docket` metadata branch).

## Global Constraints

- Only `internal/repoguard/capability_surface_test.go` changes. No skill, agent, cursor-rule, AGENTS.md, or CLAUDE.md edits ship; the 16 reworded phrases from change 595 are NOT restored.
- Subcommands are derived from the catalog, never hand-listed. One run of the binary yields both families and subcommands.
- `capabilityExemptions` and its counts do not change. A moved count during the build means the implementation is wrong, not the pin.
- `docket capabilities ...` stays the one permitted bootstrap; a spelling in `capabilityExemptions` is tallied; anything else counted is a violation — unchanged.
- Fence detection follows the package idiom in `scanRawFencedMD` (`internal/repoguard/gatedriver_test.go`): a line whose `strings.TrimSpace` starts with three backticks toggles fence state and is not itself scanned. No markdown parser.
- Inline code: a match is in code when an odd number of backticks precede `docket` on its line.
- Cross-references in comments anchor on symbol names, never line numbers (ADR-0054).
- Every mutation probe uses `go test -count=1`, confirms the mutation landed (grep/count before and after), and restores with `cp f f.bak` … `mv -f f.bak f` — never `git checkout`.
- Build gate: the whole suite via `build.test_command` (`go run ./cmd/docket development test`), not just this test.

## Review Focus

1. A prose line that follows a closed inline code span on the same line ("`` `x` `` then docket status report") must be treated as prose — the backtick count before `docket` is even. Pinned in Task 2's `quiet` list.
2. Prose on the line after a closed fence must be prose again (fence state toggles back). Pinned in Task 2's multi-line fixture.
3. A hyphenated real subcommand in prose ("run docket change resume-halted") must still count — the regex's `[a-z][a-z-]*` third token must match the whole catalog spelling. Pinned in Task 2's `flags` list.
4. A plural or near-miss of a real subcommand in prose ("the docket change records") must pass — set membership is exact, not prefix. Pinned in Task 2's `quiet` list.
5. A family with no subcommands at all (a leaf such as `status`) in prose with a plain word ("docket status report") must pass without a nil-map panic. Pinned in Task 2's `quiet` list (synthetic `status` has no subcommand entry).

---

### Task 1: Derive the per-family subcommand set from the catalog

**Files:**
- Modify: `internal/repoguard/capability_surface_test.go` (replace `catalogFamilies`; update its call site in `TestCapabilitySurface`; update the "derived, never hand-listed" header paragraph that names `catalogFamilies`)

**Interfaces:**
- Consumes: nothing new.
- Produces:
  ```go
  // capabilityVocab is the catalog vocabulary derived from one run of
  // `docket capabilities --json`.
  type capabilityVocab struct {
      families    []string                   // sorted distinct argv[1]
      subcommands map[string]map[string]bool // family -> set of argv[2], present only when len(argv) >= 3
  }
  func catalogVocabulary(t *testing.T, root string) capabilityVocab
  ```
  `catalogFamilies` is removed (its only caller is `TestCapabilitySurface`). Same exec, same fail-closed `t.Fatalf` on exec/parse error.

- [ ] **Step 1: Add the subcommand non-vacuity floor to `TestCapabilitySurface` (failing — does not compile yet)**

  Replace `families := catalogFamilies(t, root)` with `vocab := catalogVocabulary(t, root)`; keep the family floor on `len(vocab.families) < 10`; build `re` from `vocab.families`. Add directly after the family floor:

  ```go
  subTotal := 0
  for _, s := range vocab.subcommands {
      subTotal += len(s)
  }
  if subTotal < 40 {
      t.Fatalf("vocabulary floor: derived only %d catalog subcommands (expected >= 40) — the prose arm would count only flags", subTotal)
  }
  ```
  (The live catalog yields 76 subcommands across 25 families today.)

- [ ] **Step 2: Run to verify it fails**

  Run: `go test -count=1 -run TestCapabilitySurface ./internal/repoguard/`
  Expected: build failure, `undefined: catalogVocabulary`.

- [ ] **Step 3: Implement `catalogVocabulary`** by extending the existing `catalogFamilies` body: in the same loop over `doc.Commands`, also record `argv[2]` under `argv[1]` when `len(argv) >= 3`. Update the header paragraph "THE FAMILY VOCABULARY IS DERIVED…" to say families and subcommands are both derived by `catalogVocabulary`.

- [ ] **Step 4: Run to verify it passes**

  Run: `go test -count=1 -run TestCapabilitySurface ./internal/repoguard/`
  Expected: PASS (scanner unchanged so far).

- [ ] **Step 5: Mutation-probe the floor**

  Back up with `cp internal/repoguard/capability_surface_test.go "$probe/cs.bak"`, where `probe=$(mktemp -d "${TMPDIR:-/tmp}/cs-probe.XXXXXX")`; change `len(c.Argv) >= 3` to `len(c.Argv) >= 99` in `catalogVocabulary`; confirm with grep the edit landed; run `go test -count=1 -run TestCapabilitySurface ./internal/repoguard/`; expect FAIL with `derived only 0 catalog subcommands`; restore with `mv -f "$probe/cs.bak" internal/repoguard/capability_surface_test.go` and confirm with grep.

- [ ] **Step 6: Commit**

  ```bash
  git add internal/repoguard/capability_surface_test.go
  git commit -m "test(repoguard): derive catalog subcommands for TestCapabilitySurface"
  ```

### Task 2: Count prose matches only for flags or real subcommands; code matches always

**Files:**
- Modify: `internal/repoguard/capability_surface_test.go` (`scanCapabilitySurface`, its call sites, the `non_vacuity` subtest, the KNOWN IMPRECISION header)

**Interfaces:**
- Consumes: `capabilityVocab` / `catalogVocabulary` from Task 1; `buildCapabilitySurfaceRe(families []string) *regexp.Regexp` (unchanged).
- Produces:
  ```go
  func scanCapabilitySurface(re *regexp.Regexp, subcommands map[string]map[string]bool, rel, content string) (violations []string, exemptHits map[string]int)
  // capabilityMatchCounts reports whether a `docket <fam> <third>` match counts:
  // always in code; in prose only when third is a flag or a real subcommand of fam.
  func capabilityMatchCounts(inCode bool, subcommands map[string]map[string]bool, fam, third string) bool
  ```
  Body of `capabilityMatchCounts` is `inCode || strings.HasPrefix(third, "--") || subcommands[fam][third]` — three distinct arms, each mutation-probed below.

- [ ] **Step 1: Rewrite the `non_vacuity` subtest (failing — new signature)**

  Synthetic vocabulary: families `[]string{"capabilities", "change", "gate", "memory", "repository", "status", "export"}`, subcommands:
  ```go
  synthSubs := map[string]map[string]bool{
      "change":     {"reconcile": true, "resume-halted": true, "create": true},
      "gate":       {"drive": true},
      "memory":     {"record": true, "update": true},
      "repository": {"migrate": true},
      // "status" and "export" deliberately have no entry: leaf families
  }
  ```
  Keep the existing `flags`/`quiet` cases (they all still hold) and add, each run through `scanCapabilitySurface(synth, synthSubs, "x.md", s)`:

  `flags` (must yield >= 1 violation):
  - `"run docket memory record now"` — prose, real subcommand
  - `"run docket status --json"` — prose, flag
  - `"run docket change resume-halted --id 3"` — prose, hyphenated subcommand
  - `` "use `docket memory record` here" `` — inline code, real subcommand
  - `` "use `docket change frob` here" `` — inline code, nonexistent subcommand
  - `"```bash\ndocket export spec 12\n```"` — fenced, leaf + plain argument
  - `"```\ndocket change frob\n```"` — fenced, nonexistent subcommand

  `quiet` (must yield 0 violations):
  - `"the docket memory index is rebuilt"` — prose, not a subcommand
  - `"a docket change record is written"` — prose, not a subcommand of change
  - `"see the docket status report"` — prose, leaf family with no subcommands
  - `"the docket change records list"` — prose, near-miss of no real subcommand
  - `"run docket change frob"` — prose, nonexistent subcommand (documented gap)
  - `"run docket export spec 12"` — prose, leaf + plain argument (documented gap)
  - `` "`x` then docket status report" `` — prose after a closed inline span
  - `"```\nls\n```\nthe docket memory index"` — prose after a closed fence

  Keep the bootstrap-allowed and exemption-counted asserts, now passing `synthSubs`. Add one disagreement assert that pins the mechanism, not just the outcome: the same words `docket change frob` yield exactly one violation spelled `x.md:1: docket change frob` inside backticks and zero in prose.

- [ ] **Step 2: Run to verify it fails**

  Run: `go test -count=1 -run TestCapabilitySurface ./internal/repoguard/`
  Expected: build failure (too many arguments to `scanCapabilitySurface`).

- [ ] **Step 3: Implement the rule in `scanCapabilitySurface`**

  Track `inFence` across lines with the `scanRawFencedMD` idiom (a fence line toggles state and is `continue`d). For each line use `re.FindAllStringSubmatchIndex`; the `docket` token starts at `m[3]` (end of the left-boundary group 1); `inCode := inFence || strings.Count(line[:m[3]], "`")%2 == 1`; extract `fam := line[m[4]:m[5]]`, `third := line[m[6]:m[7]]`; skip when `!capabilityMatchCounts(inCode, subcommands, fam, third)`; then the existing capabilities/exempt/violation handling, unchanged. Pass `vocab.subcommands` at the `TestCapabilitySurface` call site.

- [ ] **Step 4: Update the KNOWN IMPRECISION header**

  Replace the "SCOPE IS EXECUTABLE POSITION" shape description and the RESIDUE paragraph so they state the two-arm rule (code: every `docket <FAMILY> <token>` counts; prose: only a flag or a catalog subcommand of that family counts, both from `catalogVocabulary`) and name these gaps verbatim in substance:
  - In prose, a nonexistent subcommand ("run docket change frob") is not caught.
  - In prose, a leaf command with a plain argument ("run docket export spec 12") is not caught.
  - A noun phrase whose last word is a real subcommand ("a docket memory record") is still flagged; reword it.
  - The scan reads one line at a time, so an inline code span that wraps across lines can be misjudged as prose or code.
  Keep the existing note that a lone `` `docket status` `` with no third token is below the shape, and the EXCLUSIONS paragraph unchanged.

- [ ] **Step 5: Run to verify it passes, with exemption counts unchanged**

  Run: `go test -count=1 -run TestCapabilitySurface ./internal/repoguard/ -v`
  Expected: PASS for `TestCapabilitySurface` and `TestCapabilitySurface/non_vacuity`. A pin failure (`is pinned at N occurrence(s)`) means the implementation is wrong — fix the scanner, never the pin.

- [ ] **Step 6: Mutation-probe each arm (all five must go red)**

  For each probe: back up with `cp` into a `mktemp -d "${TMPDIR:-/tmp}/cs-probe.XXXXXX"` dir, apply the edit, grep to confirm it landed, run `go test -count=1 -run TestCapabilitySurface ./internal/repoguard/`, expect FAIL, restore with `mv -f`, grep to confirm restored.
  1. Drop the in-code arm (`inCode ||` removed from `capabilityMatchCounts`) — expect `non_vacuity` to miss the inline/fenced `frob` and `export spec 12` cases.
  2. Drop the real-subcommand arm (`|| subcommands[fam][third]` removed) — expect a miss on `run docket memory record now`.
  3. Drop the flag arm (`|| strings.HasPrefix(third, "--")` removed) — expect a miss on `run docket status --json`.
  4. Restore today's rule (`capabilityMatchCounts` returns `true`) — expect the new `quiet` prose cases to be wrongly flagged.
  5. Append the line ``Run `docket memory record --id 1` now.`` to `skills/docket-status/SKILL.md` (back up that file, not the test) — expect the top-level `TestCapabilitySurface` to fail naming `skills/docket-status/SKILL.md:<n>: docket memory record`.
  Any probe that stays green is a defect: fix the test, re-run the probe.

- [ ] **Step 7: Run the whole suite (build gate)**

  Run: `go run ./cmd/docket development test`
  Expected: green; read the budget report.

- [ ] **Step 8: Commit**

  ```bash
  git add internal/repoguard/capability_surface_test.go
  git commit -m "test(repoguard): stop TestCapabilitySurface flagging prose after a docket family name"
  ```
