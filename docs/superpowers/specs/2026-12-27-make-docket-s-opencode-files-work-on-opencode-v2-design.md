<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0604 — Make docket's OpenCode files work on OpenCode v2](../../changes/archive/2026-12-27-0604-make-docket-s-opencode-files-work-on-opencode-v2.md)**
<!-- docket:backlink:end -->

# Make docket's OpenCode files work on OpenCode v2

Change #604, groomed 2026-12-27.

## Goal

Docket's installed OpenCode files work on OpenCode v2: a private repository's instructions load, and every docket agent runs with the model and effort docket chose for it.

The only OpenCode user docket has to support runs v2, so v1 support is dropped rather than kept alongside.

## What was tested

All on the released OpenCode 2.6.7 on 2026-12-27, with `opencode run` and agents and plugins in a scratch project. Outgoing requests were logged by a probe plugin.

| Tested | Result |
|---|---|
| Docket's installed plugin | Not loaded: "Plugin must export a default definition with an id and an effect or setup function" |
| Agent file with `reasoningEffort: low` | No effort in the request |
| Agent file with `model: <id>#low` | `reasoning.effort` is `low` in the request |
| `#medium` on `kimi-k3` or `deepseek-v4-flash-0731` | The run fails: "Variant unavailable for …: medium" |
| Two suffixes, `model: <id>#low#high` | The file is skipped and the agent does not exist. The only trace is a log warning. |
| Every model and effort pair in the table below | Starts, and the effort is in the request |
| The plugin draft below, with a stand-in `dckt` that prints a line | The line reaches the model on Kimi, DeepSeek and Luna |
| The same draft with the real `dckt`, outside a private repository | Adds nothing |
| A stand-in subagent starting its own subagent, default settings | The nested reply came back in two of four runs. In the other two the free test model never tried to start it. No limit error was seen. |

Not tested: docket's real workflows on v2, the interactive terminal app, and a real private repository.

## Design

### Plugin

Replace the bytes of `OpenCodePlugin` in `internal/harness/trigger.go`. The file name, target kind, role and ownership stay the same, so a normal install replaces the v1 file and uninstall works as it does now.

The tested draft:

```js
// Adds a private repository's instructions to the system prompt.
// `dckt instructions` prints nothing outside a private repository.
import { execFile } from "node:child_process"

export default {
  id: "dckt.instructions",
  async setup(ctx) {
    await ctx.session.hook("context", async (event) => {
      const text = await new Promise((resolve) =>
        execFile("dckt", ["instructions"], { cwd: ctx.location.directory }, (error, stdout) =>
          resolve(error ? "" : stdout),
        ),
      )
      if (text.trim()) event.system.push({ type: "text", text })
    })
  },
}
```

- A plain default export is enough. Do not import `@opencode/plugin`, which would add a dependency to the user's config directory.
- A missing or failing `dckt` adds nothing and never breaks a session, as today.
- The plugin still carries no rule text and never says "docket". `TestTriggersCarryNoRuleTextAndNoDocket` already guards both.

### Effort

`renderAgent` in `internal/harness/opencode/opencode.go` writes the effort as a suffix on the model and no longer writes `reasoningEffort:`:

```yaml
model: openrouter/moonshotai/kimi-k3.1-pro#high
```

- **No effort, or `auto`:** the model alone.
- **No model, or `inherit`:** neither. ADR-0077's rule stands: an effort without a model is dropped.
- **The configured model already contains `#`:** write it unchanged and do not add the effort. Model and effort resolve separately, so someone who sets only `model: x#low` still inherits the built-in effort, and a second suffix would make the agent disappear.
- `verifyRoundTrip` checks the combined `model` value.

Docket does not check whether a model offers an effort (ADR-0015). OpenCode reports a wrong one by name when the agent starts.

### Built-in models and efforts

Move each model to its newest version, and replace `medium`, which none of the Kimi or DeepSeek models offer. All 19 OpenCode agents after the change:

| Agent | Model (after `openrouter/`) | Effort | Was |
|---|---|---|---|
| `adr` | `moonshotai/kimi-k3.1-pro` | high | K3, medium |
| `auto-groom` | `deepseek/deepseek-v4.1-flash-1214` | high | V4 Flash, medium |
| `auto-groom-critic` | `openai/gpt-6-luna` | high | GPT-5.6 Luna, high |
| `brainstorm-consultant` | `moonshotai/kimi-k3.1-pro` | high | K3, medium |
| `build-economy` | `deepseek/deepseek-v4.1-flash-1214` | low | V4 Flash, medium |
| `build-standard` | `deepseek/deepseek-v4.1-flash-1214` | high | V4 Flash, high |
| `build-premium` | `moonshotai/kimi-k3.1-pro` | high | K3, medium |
| `build-max` | `moonshotai/kimi-k3.1-pro` | max | K3, high |
| `finalize-change` | `deepseek/deepseek-v4.1-flash-1214` | high | V4 Flash, high |
| `implement-next` | `deepseek/deepseek-v4.1-flash-1214` | high | V4 Flash, high |
| `integration-repair` | `moonshotai/kimi-k3.1-pro` | high | K3, high |
| `memory-reader` | `deepseek/deepseek-v4.1-flash-1214` | low | V4 Flash, low |
| `memory-writer` | `deepseek/deepseek-v4.1-flash-1214` | high | V4 Flash, low |
| `plan-writer` | `deepseek/deepseek-v4-pro-0813` | high | V4 Pro 0813, medium |
| `rebase-resolver` | `moonshotai/kimi-k3.1-pro` | high | K3, high |
| `review-lean` | `deepseek/deepseek-v4.1-flash-1214` | high | V4 Flash, high |
| `review-standard` | `moonshotai/kimi-k3.1-pro` | high | K3, medium |
| `review-deep` | `moonshotai/kimi-k3.1-pro` | max | K3, high |
| `status` | `deepseek/deepseek-v4.1-flash-1214` | low | V4 Flash, low |

- `build-max` and `review-deep` move to `max` so they stay stronger than the tier below them.
- `build-economy` goes to `low` so it stays a cheaper tier than `build-standard`, which runs the same model at `high`.
- V4 Pro 0813 is still the newest DeepSeek Pro. Kimi K3.2 Flash is newer than K3.1 Pro but is the smaller model, so it does not replace K3.
- Prices per million tokens on OpenRouter on 2026-12-27, input / output: Flash goes from $0.06 / $0.18 to $0.02 / $0.10, Kimi from $0.19 / $15.90 to $0.30 / $8.00, and Luna from $0.20 / $1.20 to $0.10 / $0.50.

The table lives in `internal/config/defaults.go`. Update its mirrors in `agents/harness-defaults.yml` and `.docket.example.yml`, then regenerate the embedded copies with `go generate ./internal/assets/`. Rewrite the comment above the `opencode:` block in `harness-defaults.yml`, which describes the v1 effort key, `opencode debug agent` and the old models.

### Documentation

- **`docs/install/opencode.md`:**
  - Say docket needs OpenCode v2. Homebrew's `anomalyco/tap/opencode` and npm's `opencode-ai` are v1. The v2 names are `anomalyco/tap/opencode-v2` and `@opencode/cli`.
  - Describe the effort as a suffix on the model. Say which error an unsupported effort gives, and that `effort: auto` drops it. Someone who overrides only the model needs this, because the built-in effort still applies.
  - Replace the `opencode debug agent <name>` check, which v2 does not have, with `opencode debug agents`.
  - Update the example model ID.
- **`skills/docket-convention/references/agent-layer.md`:** correct the opencode row of the wrapper table.
- **ADR-0077:** add a dated update saying the effort is now a model suffix and the rule is unchanged.

The docs keep calling OpenCode untested. #513 owns that claim.

### Left alone

`internal/install/legacy.go`, `legacydata/` and `testdata/legacy/` reproduce files written by old docket versions, so they keep `reasoningEffort:`.

## Approaches considered

1. **Effort as a model suffix (chosen).** It is OpenCode's own format, needs little code, and a wrong effort fails with a clear message.
2. **The plugin sets the effort on each request.** `medium` could stay, but nobody could see whether a model honored it, and the plugin would have to carry docket's agent settings.
3. **Support v1 and v2 together.** Rejected because nobody docket supports runs v1.

## Tests

- Plugin: update the content checks and keep the no-rule-text guard. Assert the default export with an `id` and `setup`, since their absence is what broke v1's file.
- Renderer: cover model with effort, model alone, `auto`, `inherit`, and a model that already has a suffix. Assert that no file contains `reasoningEffort`. Regenerate the golden files.
- Install: an unmodified v1 plugin and agent file from the previous install are replaced.
- The existing mirror checks cover the defaults table. They cannot prove that a model exists or offers an effort. The probes above did that for 2.6.7.

## Checks after the merge

These need a person. Rebuild and install docket, then quit and restart OpenCode, including its background service.

1. `opencode debug agents` lists 19 `docket-*` agents, each with the model and effort from the table.
2. In a private repository, a new session knows the repository's docket instructions. In any other directory it does not.
3. Run one real docket workflow that starts another agent, such as auto-groom on a small stub. The nested agent starts and its reply comes back.

## Out of scope

- OpenCode v1.
- The upgrade guide, full human test and release that #513 covers.
- Moving agents between model families, which #195 covers.
- Codex.
