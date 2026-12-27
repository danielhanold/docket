---
id: 602
slug: 'let-docket-workflows-start-their-own-agents-on-opencode'
title: 'Let docket workflows start their own agents on OpenCode'
status: 'proposed'
priority: 'medium'
type: 'fix'
deliverable: 'pr'
created: '2026-12-27'
updated: '2026-12-27'
depends_on: []
stacked_on:
related: [513, 601]
discovered_from: [601]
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

On OpenCode, a docket workflow that runs as a subagent cannot start agents of its own. OpenCode limits subagent nesting to one level by default, and docket never mentions or checks that limit.

A probe on OpenCode 1.19.6 on 2026-12-27 used throwaway agents shaped like docket's:

| Setting | Session starts a parent agent, which starts a child agent |
|---|---|
| Default | The second dispatch failed: "Subagent depth limit reached (1). Increase 'subagent_depth' to allow nested subagents." |
| `subagent_depth: 3` in `opencode.json` | Worked. The dispatch waited and returned the child's reply. |

Docket's own workflows were not run. From the convention's fallback table, a workflow dispatched as a subagent would be expected to do this:

- `docket-implement-next` halts when it cannot dispatch the plan writer.
- `docket-auto-groom` abstains when it cannot dispatch the critic, which also turns off `auto_groomable` on a stub that has nothing wrong with it.
- `docket-finalize-change` skips the memory writer, and stops if it needs the rebase resolver or the integration repair agent.

Docket's generated OpenCode files mark every workflow as a subagent.

## What changes

- Make docket's workflows able to start their own agents on OpenCode, or tell the user clearly what to set before they run one.
- Settle how (see Open questions). Docket needs two levels below the main session.
- Say it where someone setting up OpenCode will read it.

## Acceptance criteria

- On OpenCode, a docket workflow dispatched from the main session can dispatch its own agent and gets the reply.
- Someone installing docket for OpenCode learns about the nesting limit before a workflow fails on it.
- An OpenCode setting the user already has is never lowered or overwritten.

## Out of scope

- How a parent waits for a child's reply, which #601 covers.
- The upgrade guide, full human test and release that #513 covers.
- Codex.
