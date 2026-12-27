---
id: 602
slug: 'let-docket-workflows-start-their-own-agents-on-opencode'
title: 'Let docket workflows start their own agents on OpenCode'
status: 'killed'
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

## Open questions

- Who sets the limit? Options: `docket install` adds the setting when it is absent, docket only documents it, or `docket-status` reports it as a finding. New checks inform; they never block a run.
- Which setting and value? OpenCode 1.19.6 takes a top-level `subagent_depth`, default 1. OpenCode's development source reads `experimental.subagent_depth` instead, and its docs give the default as 1 in one place and 2 in another. Check the released version at grooming.
- Would running a workflow as the main agent (`opencode run --agent …`) avoid the limit? Docket's generated files currently mark every workflow as a subagent.
- The development docs also say subagents always run in the background and the parent gets a message when the child goes idle. That affects how #601's waiting rule works there. Re-run its probe on that version.

## Why killed

OpenCode v2 already does what this change asked for. Its default nesting limit is 2, which is the depth docket needs, so a workflow started from the main session can start its own agents with nothing set. A probe on OpenCode 2.6.7 on 2026-12-27, with stand-in agents and default settings, returned the nested agent's reply. The limit remains only on v1.

On 2026-12-27 the human decided docket needs to support only OpenCode v2. #604 replaces this change: it makes docket's OpenCode files work on v2 and names v2 as the required version.
