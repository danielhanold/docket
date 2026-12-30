# ADRs and docket memory: Remembering why

By the end of this page you will know where docket keeps the two kinds of institutional memory a
project accumulates — the decisions it made and the lessons it learned — why they are kept apart,
and how you turn a lesson into a rule the tools always follow.

Two things are worth remembering long after a change (one unit of planned work, roughly one pull
request, tracked as one markdown file) ships: **why** a non-obvious call was made, and **what**
the build taught you that the next build should not have to re-learn. docket keeps each in its own
place — decisions in an immutable ledger, lessons in a curated one — because they age
differently. A decision is fixed the day it is made; a lesson keeps getting refined or retired.

## Architecture decisions (ADRs)

An **ADR** (an architecture decision record: one file per decision, immutable once accepted)
captures the reasoning behind a non-obvious technical choice — the *why* you would otherwise
re-litigate months later, once the context has faded. Decisions are recorded separately from the
code and from the backlog, as their own ledger, so the code stays the single source of truth
about *current* state and never has to double as a record of how it got there.

Three properties make the ledger trustworthy:

- **One file per decision.** Each ADR is self-contained and cited by number, so a change or a
  documentation page can point at exactly the decision it rests on.
- **Immutable once accepted.** You do not edit an accepted ADR to change its mind — rewriting it
  would falsify the record of what was decided, and when.
- **Superseded, not overwritten.** When a later decision changes or reverses an earlier one, you
  record a *new* ADR that supersedes the old, and the old one stays in place marked as superseded.
  The trail of how the thinking moved is preserved, not erased.

Recording decisions, handling supersessions and reversals, and keeping the ADR index current is
the job of the `docket-adr` skill — a **skill** being a named, reusable instruction set an agent
loads for one job.

## Docket memory

The repo gets smarter as changes ship — when someone writes the lesson down. Each lesson in
docket memory is a **memory** that records what a build taught you: *on this change, this bit us,
and here is what we did.* Usually it is written for you: a small writer agent,
`docket-memory-writer`, proposes memories when a change merges through finalize, is killed by a
docket workflow, or is closed as done outside docket on a merge docket verified in this repository,
and docket records them; a change that taught nothing worth keeping adds none. Nothing else adds
one: any other outside close, a hand-merged PR, a kill typed at the shell, or a results-artifact
change completed with `docket change complete` — even when `docket-implement-next` completes it — adds
none. You, or an agent you ask, can also write one directly: `docket memory record` adds a new
memory and `docket memory update` edits an existing one, each from a JSON request.

- **One file per memory.** Each memory is one file under the `memory` directory on the `docket`
  branch (where the backlog, specs, and decisions are stored, separate from the code). A
  generated index file there, `memory/README.md`, lists them; `docket memory record` and
  `docket memory update` rebuild it in the same commit as the memory, so never edit it by hand.
- **Read on demand.** Before design and planning, a small reader agent, `docket-memory-reader`,
  loads the *index* — a small hint surface — and hands the workflow only the memories that bear on
  the change at hand. Nobody pays to re-read the whole history on every run; the index is how a
  growing docket memory stays cheap to carry.
- **One switch.** `memory.enabled: false` turns docket memory off: `docket memory record` and
  `docket memory update` refuse, the workflows stop reading memories, and neither memory agent runs.
  It is a gate, never a purge — your existing memories stay untouched, and turning it back on
  resumes where you left off.

## War story or rule

Most memories stay war stories, pulled in by relevance when a similar change comes along. But some
lessons are not war stories at all — they are **rules** that must fire *unprompted*, on every run,
whether or not anyone thought to look them up.

The test is one question: **will the agent know to search for this?** If it would — the lesson is
discoverable exactly when it is relevant — it stays a memory, pulled by relevance. If it would
not — the agent has to already know it to avoid the mistake — it belongs in the project's
always-in-context instructions (the `AGENTS.md` / `CLAUDE.md` file the agent loads on every run).

Moving a rule there is **your** decision and your edit. docket never edits your always-in-context
file itself — the one place a wrong entry would silently reshape every future run is the one place
a person always decides.
