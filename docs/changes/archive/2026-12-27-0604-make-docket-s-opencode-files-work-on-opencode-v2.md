---
id: 604
slug: 'make-docket-s-opencode-files-work-on-opencode-v2'
title: 'Make docket''s OpenCode files work on OpenCode v2'
status: 'done'
priority: 'medium'
type: 'fix'
deliverable: 'pr'
created: '2026-12-27'
updated: '2026-12-27'
depends_on: []
stacked_on:
related: [195, 513, 601, 602]
discovered_from: [602]
adrs: [15, 64, 77, 145]
spec: 'docs/superpowers/specs/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-design.md'
plan: 'docs/superpowers/plans/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2.md'
results: 'docs/results/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-results.md'
auto_groomable:
hold:
branch_prefix:
branch: 'fix/make-docket-s-opencode-files-work-on-opencode-v2'
pr: 'https://github.com/danielhanold/docket/pull/467'
ticket_provider:
ticket_id:
ticket_url:
blocked_by:
reconciled: true
---

## Artifacts

<!-- docket:artifacts:start (generated — do not hand-edit) -->
| Artifact | Link |
|---|---|
| Spec | [2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-design.md](../../superpowers/specs/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-design.md) |
| Spec (merged) | [2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-design.md](https://github.com/danielhanold/docket/blob/main/docs/superpowers/specs/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-design.md) |
| Plan | [2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2.md](../../superpowers/plans/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2.md) |
| Results | [2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-results.md](../../results/2026-12-27-make-docket-s-opencode-files-work-on-opencode-v2-results.md) |
| ADRs | [ADR-0015](../../adrs/0015-harness-portable-agent-config.md), [ADR-0064](../../adrs/0064-shipped-agent-defaults-live-in-a-harness-indexed-sidecar.md), [ADR-0077](../../adrs/0077-orphan-effort-dropped-as-docket-policy-not-vendor-constraint.md), [ADR-0145](../../adrs/0145-private-repository-parent-facing-rules-load-through-content.md) |
<!-- docket:artifacts:end -->

## Why

OpenCode v2 is a released major version, and docket's OpenCode files were written for v1. Tests on 2.6.7 on 2026-12-27 showed what breaks:

- **The plugin does not load.** It adds a private repository's instructions to the system prompt, so those instructions are missing on v2.
- **The effort setting is never sent.** Docket writes `reasoningEffort:` into each agent file, and v2 does not pass it to the model. v2 takes the effort as part of the model name, as in `model: openrouter/vendor/name#high`.
- **`medium` is not available on most of the models docket ships.** Seven of the 19 OpenCode agents use it. Written in v2's form, it stops the agent from starting.

The nesting limit that #602 was about is gone on v2, which lets a subagent start its own agents by default.

The only OpenCode user docket has to support runs v2, so v1 support can go.

## What changes

- Rewrite the OpenCode plugin for v2 with the same behavior: it adds what `dckt instructions` prints, and does nothing outside a private repository.
- Write each agent's effort as a suffix on its model.
- Move the shipped OpenCode agents to the newest versions of their DeepSeek, Kimi and GPT Luna models, and replace every `medium` effort with one the model offers.
- Say on the OpenCode install page that docket needs OpenCode v2, and drop the v1 details.

## Acceptance criteria

- On OpenCode v2, a session in a private repository gets that repository's docket instructions, and a session elsewhere gets nothing extra.
- On OpenCode v2, every docket agent starts, with the model and effort docket resolved for it.
- A model setting that already names an effort still produces a working agent.
- A docket agent started from the main session can start its own agent and gets the reply.
- Reinstalling docket replaces the v1 plugin and agent files.
- The install page names v2 as the required version.

## Out of scope

- Support for OpenCode v1.
- The upgrade guide, full human test and release that #513 covers.
- Moving agents to a different model family, which #195 covers.
- Codex.

## Reconcile log

### 2026-12-27

Unchanged against `c0102981f`. Every model in the spec table is listed by `opencode models` on 2.6.7. #601 merged after the draft and does not touch the OpenCode adapter. #602 was killed in favor of this change.

## Build evidence

<!-- docket:build-evidence:start -->
command:  go run ./cmd/docket development test
result:   green
head_sha: 648a0b62c7a5a9c8f7519d564a750bfe169c51f4
ran_at:   2026-12-27T13:19:22Z
<!-- docket:build-evidence:end -->
