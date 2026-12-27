<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0604 — Make docket's OpenCode files work on OpenCode v2](../../changes/archive/2026-12-27-0604-make-docket-s-opencode-files-work-on-opencode-v2.md)**
<!-- docket:backlink:end -->

# Make docket's OpenCode files work on OpenCode v2 Implementation Plan

> **For agentic workers:** this plan is executed by `docket-build`, one worker and one commit per `### Task N`. Steps use checkbox (`- [ ]`) syntax; nobody ticks the boxes.

**Goal:** Docket's installed OpenCode files work on OpenCode v2: the plugin loads and adds a private repository's instructions, and every docket agent starts with the model and effort docket resolved for it.

**Architecture:** Three independent pieces of program data change behind unchanged install plumbing. The plugin bytes become a v2 default export, the agent renderer joins model and effort into one `model: <id>#<effort>` value, and the built-in OpenCode table moves to newer models with efforts those models offer. The docs follow.

**Tech Stack:** Go 1.26, one JavaScript plugin held as a Go string constant, YAML and Markdown assets embedded by `go generate`.

**Spec:** `docs/superpowers/specs/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-design.md`

## Global Constraints

- OpenCode v2 only. No v1 fallback and no code that handles both.
- The plugin must not import `@opencode/plugin`, must not contain the word "docket", and must carry no rule text.
- The plugin's file name (`dckt-instructions.js`), target kind, role and ownership stay as they are.
- Docket never checks whether a model exists or offers an effort (ADR-0015). Add no allowlist and no test that claims to prove either.
- An effort with no model is dropped (ADR-0077).
- Leave these untouched: `internal/install/legacy.go`, `internal/install/legacydata/`, `internal/install/testdata/legacy/`, and everything under `docs/changes`, `docs/results`, `docs/superpowers` and `docs/adrs`. They reproduce or record old versions and keep `reasoningEffort`.
- The docs keep calling opencode untested.
- Docs, comments under `docs/`, `skills/` and `agents/` describe current behavior only and cite no change or PR numbers.
- `internal/assets/embedded/` is generated. Never edit it by hand: run `go generate ./internal/assets/` in the same commit as any edit to `agents/`, `skills/` or `.docket.example.yml`.
- **Mutation check:** copy the edited file to a temp file, make the named edit, see the named test fail, and restore from the copy. Never restore with `git checkout`, which would drop the uncommitted work.
- The ADR-0077 update, the results file, the PR, the full-suite gate and the checks on a real OpenCode install belong to the coordinator or a person, not to a task here.

## Review Focus

- A user sets only `model: x#low` and inherits the built-in effort: the file must say `x#low`, never `x#low#high`, which makes OpenCode skip the agent. Pinned in Task 2.
- A model ID that contains a colon, such as `…/kimi-k3.1-pro:tee`: the suffix goes after the whole ID and the value survives YAML. Pinned in Task 2.
- `dckt` is missing, fails, or prints only whitespace: the session starts normally with nothing added. Probed in Task 1, because no Go test runs the JavaScript.
- A user edited the v1 plugin before reinstalling: install keeps the edit and names the file rather than overwriting it. Pinned in Task 2.
- A user overrides only the model with one that lacks the built-in effort: the agent does not start, and the install page must say why and how to fix it. Covered by the Task 4 copy.

---

### Task 1: Rewrite the OpenCode plugin for v2

**Files:**
- Modify: `internal/harness/trigger.go` (the `OpenCodePlugin` constant only)
- Test: `internal/harness/trigger_test.go`

**Interfaces:**
- Produces: `harness.OpenCodePlugin`, still an untyped string constant with the plugin's exact bytes.

- [ ] **Step 1: Write the failing test** in `trigger_test.go`

```go
// TestOpenCodePluginHasTheV2Shape pins the parts OpenCode v2 needs to load the
// plugin: a default export with an id and a setup function, and the context
// hook. It compares bytes and cannot prove that OpenCode loads the file; that
// takes a real session.
func TestOpenCodePluginHasTheV2Shape(t *testing.T) {
	for _, want := range []string{
		"\nexport default {\n",
		"\n  id: \"dckt.instructions\",\n",
		"\n  async setup(ctx) {\n",
		"ctx.session.hook(\"context\", async (event) => {",
		"execFile(\"dckt\", [\"instructions\"], { cwd: ctx.location.directory }",
		"event.system.push({ type: \"text\", text })",
	} {
		if !strings.Contains(harness.OpenCodePlugin, want) {
			t.Errorf("the plugin lacks %q:\n%s", want, harness.OpenCodePlugin)
		}
	}
	for _, banned := range []string{
		"export const",                       // v1's named export, which v2 does not load
		"experimental.chat.system.transform", // v1's hook
		"@opencode/plugin",                   // would add a dependency to the user's config directory
	} {
		if strings.Contains(harness.OpenCodePlugin, banned) {
			t.Errorf("the plugin still contains %q:\n%s", banned, harness.OpenCodePlugin)
		}
	}
}
```

- [ ] **Step 2: Run it and see it fail**

Run: `go test ./internal/harness -run 'TestOpenCodePluginHasTheV2Shape|TestTriggers' -count=1`
Expected: FAIL, with every wanted string reported missing and `export const` and `experimental.chat.system.transform` reported present.

- [ ] **Step 3: Replace the constant** with exactly these bytes. They are the draft tested on OpenCode 2.6.7.

```go
	OpenCodePlugin     = "// Adds a private repository's instructions to the system prompt.\n" +
		"// `dckt instructions` prints nothing outside a private repository.\n" +
		"import { execFile } from \"node:child_process\"\n" +
		"\n" +
		"export default {\n" +
		"  id: \"dckt.instructions\",\n" +
		"  async setup(ctx) {\n" +
		"    await ctx.session.hook(\"context\", async (event) => {\n" +
		"      const text = await new Promise((resolve) =>\n" +
		"        execFile(\"dckt\", [\"instructions\"], { cwd: ctx.location.directory }, (error, stdout) =>\n" +
		"          resolve(error ? \"\" : stdout),\n" +
		"        ),\n" +
		"      )\n" +
		"      if (text.trim()) event.system.push({ type: \"text\", text })\n" +
		"    })\n" +
		"  },\n" +
		"}\n"
```

- [ ] **Step 4: Run the package tests**

Run: `gofmt -l internal/harness && go test ./internal/harness/... -count=1`
Expected: no gofmt output, all `ok`. `TestTriggersCarryNoRuleTextAndNoDocket` and `TestTriggerTargets` pass unchanged.

- [ ] **Step 5: Run the real bytes in Node once.** The Go test cannot see a JavaScript syntax error. This is a one-time check in a temp directory; commit none of it.

```bash
D=$(mktemp -d "${TMPDIR:-/tmp}/plugin-probe.XXXXXX"); mkdir "$D/bin"
cat > "$D/extract.py" <<'PY'
import json, re, sys
decl = open(sys.argv[1]).read().split("OpenCodePlugin     = ", 1)[1].split("\n\n", 1)[0]
print("".join(json.loads('"%s"' % s) for s in re.findall(r'"((?:[^"\\]|\\.)*)"', decl)), end="")
PY
python3 "$D/extract.py" internal/harness/trigger.go > "$D/plugin.mjs"
cat > "$D/probe.mjs" <<'JS'
import plugin from "./plugin.mjs"
const system = []
await plugin.setup({
  location: { directory: process.argv[2] },
  session: { hook: async (name, fn) => { await fn({ system }); console.log(plugin.id, name, JSON.stringify(system)) } },
})
JS
NODE=$(command -v node)
probe() { PATH="$D/bin:/bin" "$NODE" "$D/probe.mjs" "$D"; }
stub() { printf '#!/bin/sh\n%s\n' "$1" > "$D/bin/dckt"; chmod +x "$D/bin/dckt"; }
stub 'echo rules'; probe
stub 'echo'; probe
stub 'echo partial; exit 3'; probe
rm "$D/bin/dckt"; probe
```

Expected, in order:

```
dckt.instructions context [{"type":"text","text":"rules\n"}]
dckt.instructions context []
dckt.instructions context []
dckt.instructions context []
```

If `node` is not installed, say so in the task report and go on.

- [ ] **Step 6: Mutation check.** Change `export default {` to `export const Plugin = {` in the constant. `TestOpenCodePluginHasTheV2Shape` must fail. Restore.

- [ ] **Step 7: Commit**

```bash
git add internal/harness/trigger.go internal/harness/trigger_test.go
git commit -m "fix(opencode): load the instructions plugin on OpenCode v2 (change 0604)"
```

---

### Task 2: Write the effort as a suffix on the model

**Files:**
- Modify: `internal/harness/opencode/opencode.go` (`renderAgent`, `verifyRoundTrip`, their comments)
- Modify: `internal/harness/opencode/testdata/golden/docket-build-standard.md` (regenerated)
- Test: `internal/harness/opencode/opencode_test.go`, `internal/install/service_test.go`, `internal/config/schema_test.go`

**Interfaces:**
- Consumes: `harness.OpenCodePlugin` from Task 1. `harness.ResolvedAgent` already turns effort `auto` and model `inherit` into `""`, so the renderer needs no case for either.
- Produces: `func modelValue(model, effort string) string` in package `opencode`; `verifyRoundTrip(rendered []byte, s harness.AgentSource, model string) error`, where `model` is the combined value.

- [ ] **Step 1: Write the failing renderer tests** in `opencode_test.go`

Add:

```go
// The effort is a suffix on the model. A model that already carries one keeps
// it: OpenCode skips a file with two suffixes, so the agent would not exist.
func TestOpencodeModelSuffix(t *testing.T) {
	cases := []struct{ agent, model, effort, want string }{ // want "" means no model line
		{"build-max", "openrouter/x/y", "high", "openrouter/x/y#high"},
		{"status", "openrouter/x/y:tee", "low", "openrouter/x/y:tee#low"},
		{"adr", "openrouter/x/y#low", "high", "openrouter/x/y#low"},
		{"auto-groom", "openrouter/x/y", "", "openrouter/x/y"},
		{"build-economy", "openrouter/x/y", "auto", "openrouter/x/y"},
		{"build-standard", "inherit", "high", ""},
		{"review-lean", "", "high", ""},
	}
	in := fixtureInput(t)
	table := map[string]config.AgentSetting{}
	for _, tc := range cases {
		table[tc.agent] = config.AgentSetting{
			Model:  config.Value[string]{Value: tc.model},
			Effort: config.Value[string]{Value: tc.effort},
		}
	}
	in.Agents = config.AgentsTable{"opencode": table}
	targets, err := New().Plan(in)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	byBase := map[string]string{}
	for _, tg := range targets {
		byBase[filepath.Base(tg.Path)] = string(tg.Content)
	}
	for _, tc := range cases {
		content, ok := byBase["docket-"+tc.agent+".md"]
		if !ok {
			t.Fatalf("no rendered file for %s", tc.agent)
		}
		fm := frontmatterOf(content)
		if tc.want == "" {
			if strings.Contains(fm, "\nmodel:") || strings.Contains(fm, "#") {
				t.Errorf("%s: model %q effort %q left a trace:\n%s", tc.agent, tc.model, tc.effort, fm)
			}
		} else if !strings.Contains(fm, "\nmodel: "+tc.want+"\n") {
			t.Errorf("%s: model %q effort %q, want model: %s, got:\n%s", tc.agent, tc.model, tc.effort, tc.want, fm)
		}
	}
}
```

In `TestOpencodeGoldenAgents`:

- Drop the `wantEffort` field and both of its assertions. The `docket-build-standard.md` case wants the model `openrouter/anthropic/claude-opus-5#high`; every other case keeps its model value. Fix the comment on the table so it speaks of one model value.
- In the loop over `sources` that calls `checkGolden`, also fail when `content` contains `reasoningEffort`. That covers every rendered agent, body included.

`TestOpencodeEffortDrop` stays as it is.

- [ ] **Step 2: Write the failing install test** at the end of `internal/install/service_test.go`

```go
// TestInstallReplacesV1OpenCodeFiles proves the upgrade from docket's OpenCode
// v1 files: a recorded, unmodified plugin and agent file are rewritten, and an
// edited plugin is kept and named.
func TestInstallReplacesV1OpenCodeFiles(t *testing.T) {
	const v1Plugin = "export const DcktInstructions = async ({ $, directory }) => ({\n" +
		"  \"experimental.chat.system.transform\": async (_input, output) => {},\n" +
		"})\n"
	const v1Agent = "---\ndescription: 'x'\nmode: subagent\nmodel: openrouter/x/y\nreasoningEffort: medium\n---\n\nbody\n"
	agents := config.AgentsTable{"opencode": {"status": {
		Model:  config.Value[string]{Value: "openrouter/x/y"},
		Effort: config.Value[string]{Value: "low"},
	}}}
	setup := func(t *testing.T) (*world, string, string) {
		t.Helper()
		w := newWorld(t, ".config/opencode")
		plugin := w.path(".config", "opencode", "plugins", harness.OpenCodePluginFile)
		agent := w.path(".config", "opencode", "agents", "docket-status.md")
		o := w.options(agents)
		for i := range o.Planners {
			if o.Planners[i].Name != opencode.Name {
				continue
			}
			plan := o.Planners[i].Plan
			o.Planners[i].Plan = func(mode install.Mode, assetsDir string, cat assets.Catalog) ([]install.Target, error) {
				targets, err := plan(mode, assetsDir, cat)
				for j := range targets {
					switch targets[j].Path {
					case plugin:
						targets[j].Content = []byte(v1Plugin)
					case agent:
						targets[j].Content = []byte(v1Agent)
					}
				}
				return targets, err
			}
		}
		if out := install.Install(o); out.Err != nil {
			t.Fatalf("v1 Install: %v (reason %q)", out.Err, out.Reason)
		}
		if readFile(t, plugin) != v1Plugin || readFile(t, agent) != v1Agent {
			t.Fatalf("the v1 fixture did not land")
		}
		return w, plugin, agent
	}

	t.Run("unmodified files are replaced", func(t *testing.T) {
		w, plugin, agent := setup(t)
		if out := install.Install(w.options(agents)); out.Err != nil || !out.Applied {
			t.Fatalf("v2 Install: applied=%v err=%v (reason %q)", out.Applied, out.Err, out.Reason)
		}
		if got := readFile(t, plugin); got != harness.OpenCodePlugin {
			t.Errorf("plugin not replaced:\n%s", got)
		}
		body := readFile(t, agent)
		if !strings.Contains(body, "\nmodel: openrouter/x/y#low\n") || strings.Contains(body, "reasoningEffort") {
			t.Errorf("agent file not replaced:\n%s", body)
		}
	})

	t.Run("an edited plugin is kept and named", func(t *testing.T) {
		w, plugin, _ := setup(t)
		edited := v1Plugin + "// mine\n"
		writeFile(t, plugin, edited)
		out := install.Install(w.options(agents))
		if out.Reason != install.ReasonOwnershipConflict || !hasAction(out, install.OpConflict, plugin) {
			t.Fatalf("reason = %q, actions %v; want a conflict naming %s", out.Reason, out.Actions, plugin)
		}
		if got := readFile(t, plugin); got != edited {
			t.Errorf("the user's edit was overwritten:\n%s", got)
		}
	})
}
```

- [ ] **Step 3: Add one row** to the opaque-model cases in `internal/config/schema_test.go`, right after `{"model opaque", …}`. It passes already, and pins that the config layer lets a suffix through to the renderer.

```go
		{"model with an effort suffix", "agents.*.*.model", "openrouter/moonshotai/kimi-k3.1-pro#low", "openrouter/moonshotai/kimi-k3.1-pro#low", ""},
```

- [ ] **Step 4: Run them and see the right ones fail**

Run: `go test ./internal/harness/opencode ./internal/install ./internal/config -run 'TestOpencode|TestInstallReplacesV1OpenCodeFiles|TestLeafValidators' -count=1`
Expected: FAIL in `TestOpencodeModelSuffix`, `TestOpencodeGoldenAgents` and the "unmodified files are replaced" subtest (agent file only). "an edited plugin is kept and named" passes, because the installer already does this.

- [ ] **Step 5: Implement in `opencode.go`**

- Add `modelValue(model, effort string) string`: return `model` unchanged when `model` is empty, `effort` is empty, or `model` contains `#`; otherwise return `model + "#" + effort`. Comment why an existing `#` wins: model and effort resolve separately, so someone who sets only `x#low` still inherits the built-in effort, and OpenCode skips a file with two suffixes.
- In `renderAgent`, replace the block that blanks an orphan effort with `model = modelValue(model, effort)`, write only the `model:` line, and never write `reasoningEffort:`.
- `verifyRoundTrip` takes the combined value as its only model parameter. Remove `Effort` from both of its structs and from the comparison.
- Rewrite `renderAgent`'s doc comment for v2: the mapping row becomes `resolved model + effort -> model: <id>#<effort> (omitted when unpinned)`; delete the claim that OpenCode forwards unknown keys to the provider and the sentence that starts "opencode has no"; keep the paragraph about the dropped effort being docket's own policy, but remove "opencode would honor an orphan effort", which is false when the effort is part of the model. The comment must no longer say it mirrors `emit_opencode_md` "exactly".

- [ ] **Step 6: Regenerate the golden files**

Run: `go test ./internal/harness/opencode -run TestOpencodeGoldenAgents -update -count=1; git diff --stat -- internal/harness/opencode/testdata`
Expected: only `docket-build-standard.md` changes. Its `model:` line gains `#high` and its `reasoningEffort: high` line is gone. No other golden pins an effort.

- [ ] **Step 7: Run the tests**

Run: `gofmt -l internal && go test ./internal/harness/... ./internal/install ./internal/config -count=1`
Expected: no gofmt output, all `ok`.

- [ ] **Step 8: Mutation check.** Remove the `strings.Contains(model, "#")` condition from `modelValue`. `TestOpencodeModelSuffix` must fail on `adr` with `openrouter/x/y#low#high`. Restore.

- [ ] **Step 9: Commit**

```bash
git add internal/harness/opencode internal/install/service_test.go internal/config/schema_test.go
git commit -m "fix(opencode): write the effort as a model suffix (change 0604)"
```

---

### Task 3: Move the built-in OpenCode agents to current models and offered efforts

**Files:**
- Modify: `internal/config/defaults.go` (the `"opencode"` block of `builtinAgentDefaults`)
- Modify: `agents/harness-defaults.yml` (the `opencode:` block and the comment above it)
- Modify: `.docket.example.yml` (the commented `opencode:` block)
- Modify: `internal/assets/embedded/` (generated)
- Test: existing `TestBuiltinAgentsParityWithShippedDefaults`, `TestBuiltinAgentsShape` and the example correspondence tests in `internal/config`

**Interfaces:**
- Consumes: nothing from other tasks. The table stores model and effort separately; Task 2's renderer joins them.

The existing mirror tests are this task's test cycle. Do not add a test that repeats the table: it could only compare the values with themselves, and whether a model exists or offers an effort was checked against OpenCode 2.6.7 during design.

- [ ] **Step 1: Replace the block in `defaults.go`**

```go
	"opencode": {
		"adr":                   {"openrouter/moonshotai/kimi-k3.1-pro", "high"},
		"auto-groom":            {"openrouter/deepseek/deepseek-v4.1-flash-1214", "high"},
		"auto-groom-critic":     {"openrouter/openai/gpt-6-luna", "high"},
		"brainstorm-consultant": {"openrouter/moonshotai/kimi-k3.1-pro", "high"},
		"build-economy":         {"openrouter/deepseek/deepseek-v4.1-flash-1214", "low"},
		"build-standard":        {"openrouter/deepseek/deepseek-v4.1-flash-1214", "high"},
		"build-premium":         {"openrouter/moonshotai/kimi-k3.1-pro", "high"},
		"build-max":             {"openrouter/moonshotai/kimi-k3.1-pro", "max"},
		"finalize-change":       {"openrouter/deepseek/deepseek-v4.1-flash-1214", "high"},
		"implement-next":        {"openrouter/deepseek/deepseek-v4.1-flash-1214", "high"},
		"integration-repair":    {"openrouter/moonshotai/kimi-k3.1-pro", "high"},
		"memory-reader":         {"openrouter/deepseek/deepseek-v4.1-flash-1214", "low"},
		"memory-writer":         {"openrouter/deepseek/deepseek-v4.1-flash-1214", "high"},
		"plan-writer":           {"openrouter/deepseek/deepseek-v4-pro-0813", "high"},
		"rebase-resolver":       {"openrouter/moonshotai/kimi-k3.1-pro", "high"},
		"review-lean":           {"openrouter/deepseek/deepseek-v4.1-flash-1214", "high"},
		"review-standard":       {"openrouter/moonshotai/kimi-k3.1-pro", "high"},
		"review-deep":           {"openrouter/moonshotai/kimi-k3.1-pro", "max"},
		"status":                {"openrouter/deepseek/deepseek-v4.1-flash-1214", "low"},
	},
```

- [ ] **Step 2: Run the mirror tests and see them fail**

Run: `go test ./internal/config -count=1`
Expected: FAIL in `TestBuiltinAgentsParityWithShippedDefaults` and in the example file's correspondence test, both reporting that the tables differ.

- [ ] **Step 3: Copy the same 19 pairs** into the `opencode:` block of `agents/harness-defaults.yml` and the commented block of `.docket.example.yml`. Keep each file's row format, including the aligned `effort:` column in the example file.

- [ ] **Step 4: Replace the comment above `opencode:`** in `agents/harness-defaults.yml`, from "# opencode's full wrapper set." to the line before `opencode:`, with:

```yaml
  # opencode's full wrapper set, for OpenCode v2. The effort is a suffix on the model, so docket
  # writes `model: <id>#<effort>`. The vocabulary is model-specific, and an effort the model does
  # not offer stops the agent when it starts: no Kimi or DeepSeek model here offers `medium`.
  # Every pair below was started on opencode 2.6.7 with its effort seen in the request.
  #
  # Models are reached through OpenRouter, so IDs are double-prefixed (`openrouter/<vendor>/<id>`).
  # The table is chosen for very cheap high intelligence: DeepSeek V4.1 Flash carries every volume
  # row (sweep, grooming, orchestration, the memory agents, the economy and standard build tiers,
  # the lean review tier), DeepSeek V4 Pro writes plans, Kimi K3.1 Pro carries the judgment rows —
  # design prose, ADRs, merge-intent reconstruction, red-suite repair — and the upper tiers, and
  # GPT-6 Luna is one deliberate diversity row so the adversarial critic does not share the
  # drafter's blind spots.
  #
  # As in every other block the PAIR is the role, not the model. Tiers that share a model differ by
  # effort: build-economy runs Flash at `low` and build-standard at `high`; build-max and
  # review-deep run Kimi at `max`, one step above build-premium and review-standard.
```

- [ ] **Step 5: Regenerate the embedded copies**

Run: `go generate ./internal/assets/`
Expected: a `genassets: wrote internal/assets/embedded` line, and changes only in `manifest.json`, `tree/.docket.example.yml` and `tree/agents/harness-defaults.yml`.

- [ ] **Step 6: Run the tests and check for leftovers**

Run: `gofmt -l internal/config && go test ./internal/config ./internal/assets/... ./internal/harness/... ./internal/repoguard/... -count=1`
Expected: no gofmt output, all `ok`.

Run: `grep -nE 'kimi-k3,|kimi-k3"|v4-flash-0731|openai/gpt-5\.6-luna|openrouter/.*effort: medium|openrouter/.*"medium"' internal/config/defaults.go agents/harness-defaults.yml .docket.example.yml`
Expected: no output. The Codex block's bare `gpt-5.6-luna` rows are not OpenCode's and stay.

- [ ] **Step 7: Commit**

```bash
git add internal/config/defaults.go agents/harness-defaults.yml .docket.example.yml internal/assets/embedded
git commit -m "feat(opencode): current models, with efforts they offer (change 0604)"
```

---

### Task 4: Document OpenCode v2

**Files:**
- Modify: `docs/install/opencode.md`
- Modify: `docs/install/models-and-effort.md` (the opencode row under **Finding model IDs.**)
- Modify: `skills/docket-convention/references/agent-layer.md` (the opencode row of the wrapper table)
- Modify: `internal/assets/embedded/` (generated)
- Test: existing guards in `internal/repoguard` and `internal/assets`

**Interfaces:**
- Consumes: the behavior from Tasks 1 to 3. No code depends on this task.

- [ ] **Step 1: Edit `docs/install/opencode.md`**

Insert under the title, before "opencode installs with docket but is untested.", which stays:

```markdown
docket needs **OpenCode v2**. Install it as `anomalyco/tap/opencode-v2` with Homebrew or
`@opencode/cli` with npm. Homebrew's `anomalyco/tap/opencode` and npm's `opencode-ai` are v1, which
docket does not support. `opencode --version` shows which one you have.
```

Under *Pinning models and effort*:

- The example ID becomes `openrouter/deepseek/deepseek-v4.1-flash-1214`.
- The sentence that introduces the list command ends "Use exactly the IDs opencode reports; the OpenRouter ones start with `openrouter/`:", and the command becomes `opencode models`. v2's `models` takes no provider argument: `opencode models openrouter` prints the help text and lists nothing.
- Replace the paragraph that starts "**Effort is a provider model option" with:

````markdown
**Effort is a suffix on the model.** docket writes the two as one value:

```yaml
model: openrouter/moonshotai/kimi-k3.1-pro#high
```

- **The effort needs a model.** With no model, or with `model: inherit` (which has no opencode
  equivalent), docket writes neither.
- **A model you set with its own suffix wins.** docket writes an ID that already contains `#`
  unchanged and does not add the effort.
- **Each model offers its own set of efforts, and docket does not check yours.** An effort the model
  does not offer stops the agent when it starts, with
  `Variant unavailable for <model>: <effort>`.
- **Overriding only the model keeps the built-in effort.** If your model does not offer that effort,
  set `effort` to one it does, or set `effort: auto` to write the model with no suffix.
````

Under *Verifying it works*, replace item 3 and everything after it in that section with:

````markdown
3. Ask opencode what it loaded:

```sh
opencode debug agents
```

It prints every agent as JSON and should include 19 `docket-*` entries. In each one, `model` holds
the provider (`providerID`), the model (`id`), and the effort (`variant`). Compare them with the
`opencode:` block in `agents/harness-defaults.yml`, the shipped mirror of the built-in table — a
field you set in your global config wins over the shipped value. The command lists an effort the
model does not offer without complaint; only starting the agent shows that error.
````

Replace the paragraph under *Restart after (re)generating* with:

```markdown
opencode loads its agents and plugins when it starts. After an install writes new files, quit
opencode and run `opencode service restart` before invoking a docket skill — a running opencode
keeps the old definitions.
```

- [ ] **Step 2: Fix the same list command** in `docs/install/models-and-effort.md`: the opencode row becomes `` | opencode | `opencode models` | ``.

- [ ] **Step 3: Replace the opencode row** in `skills/docket-convention/references/agent-layer.md`. The file sits exactly at its 1997-word budget in `internal/repoguard/budgets_test.go`, and this row is one word shorter than the old one, so the budget stays as it is.

```markdown
| opencode | `.md` | `model: <id>#<e>` (existing `#` kept) | *(inside the model value)* | body preamble |
```

- [ ] **Step 4: Regenerate and test**

Run: `go generate ./internal/assets/ && go test ./internal/repoguard/... ./internal/assets/... -count=1`
Expected: all `ok`.

- [ ] **Step 5: Sweep for v1 leftovers**

Run: `git grep -nE 'reasoningEffort|opencode debug agent([^s]|$)|opencode models openrouter|1\.18\.11|experimental\.chat' -- ':!docs/changes' ':!docs/results' ':!docs/superpowers' ':!docs/adrs' ':!internal/install/legacy*' ':!internal/install/testdata/legacy'`
Expected: matches only in tests: the assertions in `internal/harness/opencode/opencode_test.go` and `internal/harness/trigger_test.go`, and the v1 fixture in `internal/install/service_test.go`. A match in any other file is a leftover to fix.

- [ ] **Step 6: Commit**

```bash
git add docs/install/opencode.md docs/install/models-and-effort.md skills/docket-convention/references/agent-layer.md internal/assets/embedded
git commit -m "docs(opencode): require OpenCode v2 and describe the effort suffix (change 0604)"
```
