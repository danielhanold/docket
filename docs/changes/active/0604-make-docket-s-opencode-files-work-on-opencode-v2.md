---
id: 604
slug: 'make-docket-s-opencode-files-work-on-opencode-v2'
title: 'Make docket''s OpenCode files work on OpenCode v2'
status: 'proposed'
priority: 'medium'
type: 'fix'
deliverable: 'pr'
created: '2026-12-27'
updated: '2026-12-27'
depends_on: []
stacked_on:
related: [513, 601, 602]
discovered_from: [602]
adrs: []
spec:
plan:
results:
auto_groomable:
hold:
branch_prefix:
branch:
pr:
ticket_provider:
ticket_id:
ticket_url:
blocked_by:
reconciled: false
---

## Artifacts

<!-- docket:artifacts:start (generated — do not hand-edit) -->
<!-- docket:artifacts:end -->

## Why

OpenCode v2 is a released major version (2.6.7 on 2026-12-22), and docket's OpenCode files were written for v1. Two things stop working, according to the v2.6.7 source and migration guide:

- **The plugin does not run.** Docket installs `plugins/dckt-instructions.js`, which adds a private repository's instructions to the system prompt. It uses the v1 plugin API, and v2 does not run v1 plugins. The instructions would no longer load in a private repository.
- **The effort setting likely has no effect.** Docket writes `reasoningEffort:` into each agent file. v2 reads that as a v1 option, keeps it, and does not send it to the model. v2 expects the effort as part of the model name, as in `model: openrouter/vendor/name#high`.

Neither was seen in a live docket run on v2.

The nesting limit that #602 was about is gone on v2, which lets a subagent start its own agents by default. A probe on 2.6.7 with stand-in agents confirmed it.

The only OpenCode user docket has to support is moving to v2, so v1 support can go.

## What changes

- Rewrite the OpenCode plugin for the v2 plugin API, with the same behavior: it adds what `dckt instructions` prints, and does nothing outside a private repository.
- Write each agent's effort in the form v2 sends to the model.
- Say on the OpenCode install page that docket needs OpenCode v2, how to move from v1, and drop the v1-only details.

## Acceptance criteria

- On OpenCode v2, a session in a private repository gets that repository's docket instructions, and a session elsewhere gets nothing extra.
- On OpenCode v2, a docket agent runs with the model and effort docket resolved for it.
- A docket agent started from the main session can start its own agent and gets the reply.
- The install page names v2 as the required version.

## Out of scope

- Support for OpenCode v1.
- The upgrade guide, full human test and release that #513 covers.
- Changing which models or effort levels docket ships.
- Codex.
