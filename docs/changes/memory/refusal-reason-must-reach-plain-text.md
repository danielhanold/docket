---
slug: 'refusal-reason-must-reach-plain-text'
hook: 'A refusal''s reason must reach a command''s plain-text output, not only its --json result, or a person at the terminal sees a refusal with no reason.'
topics: ['cli', 'ux']
changes: [606]
created: '2026-12-30'
updated: '2026-12-30'
promotion_state: 'candidate'
promoted_to:
---

## Apply

Any command that can refuse a request must print the refusal reason in its plain-text output, not only in its structured (--json) result. A status word alone, such as refused or invalid-state, tells a person that something was turned away but not why, and the reason is the part they need.

- Give every refusal path a plain-text line that carries the same reason the structured result holds.
- Audit the refusal paths of existing sibling commands too. A command written before this rule, or copied from one, can carry the gap, and a new command copied from it inherits the gap.
- Assert the plain-text output for at least one case per refusal path. A test that reads only the structured result stays green while the terminal shows nothing.

## War story

- 2026-12-30 — #606: close-external and change complete refusals printed no reason in plain text, only in --json. Found after the PR opened and fixed on the branch; change complete had the same gap before this change, so the fix reached a command this change did not add.
