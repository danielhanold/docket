# opencode: running docket under opencode

docket needs **OpenCode v2**. Install it as `anomalyco/tap/opencode-v2` with Homebrew or
`@opencode/cli` with npm. Homebrew's `anomalyco/tap/opencode` and npm's `opencode-ai` are v1, which
docket does not support. `opencode --version` shows which one you have.

opencode installs with docket but is untested. An install writes three kinds of opencode artifact:

- **User-level skills and agent definitions**, under
  `${XDG_CONFIG_HOME:-~/.config}/opencode/`: docket's skills are linked under `skills/`, and its 19
  agent definitions are written to `agents/docket-*.md` — markdown with YAML frontmatter, one per
  docket agent. The **filename is the agent identifier**, so no `name:` field is written.
  Definitions are user-level only; no repository carries its own copies. The built-in table (mirrored
  in `agents/harness-defaults.yml`) has a complete `opencode:` block, so every definition is
  generated **pinned** with no configuration at all.
- **A `docket` dispatch block in `AGENTS.md`, on opt-in only** — the same marker-bounded repo-root
  block, **shared with Codex**: opencode reads the same committed project-root `AGENTS.md`, so one
  managed block serves both. A repo targeting either harness gets it; a repo targeting both gets it
  exactly once. It is **committed and machine-neutral** (ADR-0036).
- **The `plugins/dckt-instructions.js` plugin**, under the same user-level opencode directory. This
  content-free plugin runs `dckt instructions` and adds whatever it prints to the system prompt.
  Outside a private repository the command prints nothing, so the plugin is inert. It needs no
  opt-in, and uninstall removes it only while it is unchanged.

### The opt-in you need

The user-level definitions need no opt-in. The `AGENTS.md` block is written only when a
repository's own `.docket.yml` or `.docket.local.yml` lists `opencode` in `agent_harnesses`:

```yaml
agent_harnesses: [claude, opencode]
```

A global `agent_harnesses` writes nothing into a repository; the installer ignores it. The first of
local-then-committed that declares the key wins the list outright. Re-run the install after editing
it. The three opt-in states (absent / non-empty / explicit empty) and the shared-block removal rule
are exactly as described for [Codex](codex.md); because the block is shared, it is removed only when
the **last** `AGENTS.md`-dispatch harness is de-listed, and your own `AGENTS.md` content outside the
docket markers is preserved untouched.

### Pinning models and effort

The generated definitions carry the model and effort resolved from your **global** config's
`agents:` table over the built-in `opencode:` block; agent overrides belong in the global file
only (a pin in `.docket.yml` or `.docket.local.yml` makes docket refuse to change the repository
until you move it there), and your value overrides the shipped pin. **Models are reached through OpenRouter**,
so authenticate that provider first (`opencode auth login`). OpenRouter model IDs are
**double-prefixed** — `openrouter/<vendor>/<model>`, e.g.
`openrouter/deepseek/deepseek-v4.1-flash-1214`. opencode splits that into a provider id (`openrouter`)
and a model id itself; docket passes the whole string through untouched and validates nothing
(ADR-0015). Use exactly the IDs opencode reports; the OpenRouter ones start with `openrouter/`:

```sh
opencode models
```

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

### Verifying it works

After opting a repo in and running the install:

1. `${XDG_CONFIG_HOME:-~/.config}/opencode/agents/docket-*.md` exist — 19 of them.
2. The opted-in repository's `AGENTS.md` contains the marker-bounded `docket` dispatch block.
3. Ask opencode what it loaded:

```sh
opencode debug agents
```

It prints every agent as JSON and should include 19 `docket-*` entries. In each one, `model` holds
the provider (`providerID`), the model (`id`), and the effort (`variant`). Compare them with the
`opencode:` block in `agents/harness-defaults.yml`, the shipped mirror of the built-in table — a
field you set in your global config wins over the shipped value. The command lists an effort the
model does not offer without complaint; only starting the agent shows that error.

### Restart after (re)generating

opencode loads its agents and plugins when it starts. After an install writes new files, quit
opencode and run `opencode service restart` before invoking a docket skill — a running opencode
keeps the old definitions.
