<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0604 — Make docket's OpenCode files work on OpenCode v2](../changes/archive/2026-12-27-0604-make-docket-s-opencode-files-work-on-opencode-v2.md)**
<!-- docket:backlink:end -->

# Make docket's OpenCode files work on OpenCode v2 — Results

**Human action:** Yes, after the merge. Reinstall docket, restart OpenCode, and check three things no automated test covers: the installed agents, a private repository's instructions, and one real workflow that starts another agent.

## Outcome

Docket's OpenCode files were written for OpenCode v1. On v2 the plugin did not load, so a private repository's instructions were missing. The effort docket chose for each agent was also never sent to the model.

- **Plugin:** it now has the form v2 loads. It still adds whatever `dckt instructions` prints, which is nothing outside a private repository.
- **Effort:** each agent file now holds the model and effort as one value, such as `model: openrouter/moonshotai/kimi-k3.1-pro#high`. A model you configured with its own `#effort` is written as you set it.
- **Built-in agents:** they moved to DeepSeek V4.1 Flash, Kimi K3.1 Pro and GPT-6 Luna. The plan writer stays on DeepSeek V4 Pro. No agent uses `medium` any more, because the Kimi and DeepSeek models don't offer it.
- **Install page:** it names OpenCode v2 as the required version. It also explains the error for an effort the model doesn't offer.

One addition to the agreed design: the install pages now say `opencode models` instead of `opencode models openrouter`, which only prints help on v2.

ADR-0077 has a dated note about the new effort format. Its rule, that an effort without a model is dropped, is unchanged.

## Human actions and testing

### Important — Check the installed files on your own OpenCode

This matters before you rely on docket in OpenCode. The run checked a throwaway install, not your real one, and it never sent a request to a model. If you skip this, you won't know whether your own configuration produces agents that start.

Setup: merge the PR, update your `main` checkout, and be signed in to OpenRouter in OpenCode (`opencode auth login`).

1. Run `docket development install --source /Users/homer/dev/docket`.
   Expected: the install succeeds. If it names `dckt-instructions.js` or an agent file as a conflict, you edited that file by hand: move it away and run the install again.
2. Quit OpenCode, then run `opencode service restart`.
   Expected: the service restarts. A running OpenCode keeps the old files until you do this.
3. Run `opencode debug agents`.
   Expected: 19 `docket-*` agents. Unless you overrode them, each `model.id` and `model.variant` matches the `opencode:` block in `agents/harness-defaults.yml`.
4. In any repository, ask OpenCode to have the `docket-status` agent reply with one word.
   Expected: it replies. `Variant unavailable for …` means the model doesn't offer that effort: set another `effort`, or `effort: auto`, in `~/.config/docket/config.yml` and reinstall.

### Important — Check a private repository's instructions

This matters if you use docket in a private repository with OpenCode. The run did not try the new plugin in a real private repository.

Setup: finish the check above first. You need a repository where docket is set to private.

1. In that repository, run `dckt instructions`.
   Expected: it prints the repository's instructions.
2. Start a new OpenCode session there and ask: "What do your instructions say about docket agents?"
   Expected: the answer reflects the text from step 1.
3. Start a new session in a directory that isn't a private docket repository, run `dckt instructions` there, and ask the same question.
   Expected: the command prints nothing, and the plugin adds nothing to the session. A shared docket repository can still answer from its own `AGENTS.md`, so use a directory without one.

### Important — Run one workflow that starts another agent

Docket's workflows start their own agents, and v2 is meant to allow that by default. During design a stand-in agent got its nested reply in two of four runs; in the other two the free test model never tried. No real docket workflow has run on v2.

Setup: finish the first check. Pick a small ungroomed change you're happy to have designed automatically, and make sure its `auto_groomable: true` is committed on the `docket` branch.

1. In OpenCode, ask: "Use docket-auto-groom on change <id>".
   Expected: the auto-groom agent starts, then starts `docket-auto-groom-critic` and receives its verdict.
2. Look at the change on the board.
   Expected: it has a spec, or a note explaining why auto-groom stopped. A note saying the critic could not be started means nested agents don't work.

This changes the change you picked. If you don't want the result, revise it with `docket-groom-next <id>`.

## Verification performed

- The full test suite passed on the final code.
- The new plugin ran in Node against a fake OpenCode context. It added the text when `dckt` printed something, and nothing when `dckt` printed a blank line, failed, or was missing.
- A build of this branch was installed into a throwaway home directory and loaded by OpenCode 2.6.7 with a private server. The log showed the plugin loading with no plugin error, and `opencode debug agents` listed all 19 agents with the intended models and efforts. No request was sent to a model.
- Tests confirm that reinstalling replaces an unmodified v1 plugin and agent file, and that a plugin you edited is kept and reported.
- Whole-branch review (standard tier): no findings.

## Known issues and follow-ups

### A hung `dckt` command would delay an OpenCode session

The plugin waits for `dckt instructions` with no time limit. If that command hung, the session would wait with it. This is a possibility read from the code, not something seen: a missing or failing `dckt` was tested and adds nothing. The v1 plugin had no limit either. If a session ever stalls at the start, run `dckt instructions` in that directory to see whether it returns.
