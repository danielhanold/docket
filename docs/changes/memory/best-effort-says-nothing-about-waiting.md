---
slug: 'best-effort-says-nothing-about-waiting'
hook: '''Best-effort'' bounds what a failure costs, never how long a step may wait, so an optional step that waits on its reply must be ordered last.'
topics: ['process', 'design', 'subagents']
changes: [601]
created: '2026-12-27'
updated: '2026-12-27'
promotion_state: 'retained'
promoted_to:
---

## Apply

A step labelled best-effort is best-effort about its failure: when it errors or emits nothing, the sequence carries on. The label says nothing about how long the step may take. A step that waits on a child agent's reply, a network call, or a lock holds up every step after it for as long as it hangs, however soft its label.

So when you add an optional step to a sequence, place every step that must complete before it, and every step that might hang after it. A hung optional step then delays only itself, and the required work is already done.

Write the wait into the step's own text: say whether it blocks and for how long, for example 'wait for its reply, no timeout'. Never write 'never wait' for an optional step. A reader who takes it literally skips the reply the step exists to collect.

## War story

- 2026-12-27 — #601: The first spec ran finalize's memory writer before the sync and rebuild, because the writer was best-effort. A writer that hung would have held up the sync and rebuild, and on a harness where dispatch blocks, the cleanup too. The convention's best-effort rule also said 'never ... a wait', which a literal reader takes as 'skip the reply'. Both were fixed in the spec before the build, so the cost was a rewritten draft, not a shipped hang. Related: [[best-effort-helper-on-a-sole-deliverable-path]].
