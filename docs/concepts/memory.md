# Docket memory and ADRs

## The problem it solves

A team that builds continuously accumulates two very different kinds of
knowledge, and loses both by default. There is the reasoning behind a
decision — why the backlog lives on its own branch, why one thing is refused
where another is allowed — which a code diff never captures and which a
newcomer, or the same person a year later, has to reverse-engineer from the
result. And there are the hard-won lessons of a build gone wrong — the shell
footgun, the tool that lies about its own exit code — which live in one
person's memory and die there.

Write neither down and every decision gets relitigated and every mistake gets
repeated. Write everything down with no discipline and you get a swamp nobody
reads. The two kinds of knowledge need different shapes and different curation.

Docket keeps two separate records. An **ADR** — an architecture decision
record: one file per decision, immutable once accepted — captures why a
non-obvious decision was made. **Docket memory** — the lessons from past
builds, one memory per lesson, proposed by an agent and promoted by a human — captures what a build taught. They are
kept and written differently on purpose.

## The moving parts

```
   a decision is made              a build teaches a lesson
        │                                │
        ▼                                ▼
   ADR: one immutable file          a memory, written with
   per decision                     docket memory record / update
        │                                │
   status-only edits on             a human asks: "will an agent know
   supersede / reverse              to search for this?"
        │                                │
        ▼                                ▼
   generated, validated             no  → moved by hand into the
   ADR index                              always-in-context rules;
                                    yes → it stays a memory
```

- An ADR is written once and then immutable: after it is accepted, only its
  status line changes, and only when a later decision supersedes or reverses
  it. The record of *why* is never rewritten to match the present.
- The ADR index is generated and validated by docket, never hand-edited, so the
  list of decisions cannot silently drift away from the files it indexes.
- A memory is a war story from one build, kept as one file in the `memory`
  directory on the `docket` branch and pulled in by relevance rather than
  loaded into every context. A small writer agent, `docket-memory-writer`,
  proposes memories when a change merges through finalize, is killed by a
  docket workflow, or is closed as done outside docket on a merge docket
  verified in this repository, and docket records them. People and agents can
  also record or update one directly: `docket memory record` adds one and
  `docket memory update` edits one, each from a JSON request. Nothing else
  adds one: any other outside close, a hand-merged PR, a kill typed at the
  shell, or a results-artifact change completed with `docket change complete` — even when
  `docket-implement-next` completes it — adds none, and `memory.enabled: false`
  turns docket memory off.
- A human decides whether a memory has become a standing rule, using one test:
  will an **agent** — a separately launched worker with its own context, pinned
  to a model and effort — know to search for this on its own? If not, the
  lesson must fire unprompted, so the human moves it into the always-in-context
  rules (the `AGENTS.md` / `CLAUDE.md` file an agent loads on every run);
  otherwise it stays a memory, pulled in only when relevant.

## The invariants

- An ADR is immutable once accepted; only its status line changes, and only on
  supersession or reversal.
- The ADR index is generated and validated, never hand-edited into disagreement
  with the ADR files it lists.
- A memory is a war story first, pulled in by relevance; only a human turns it
  into an always-in-context rule, and docket never edits that file itself.
- That decision turns on one question — will the agent know to search for
  this? — and the rule that must fire unprompted is the one that moves.
- Memories are written in two ways: a small writer agent,
  `docket-memory-writer`, proposes memories when a change merges through
  finalize, is killed by a docket workflow, or is closed as done outside docket
  on a merge docket verified in this repository, and docket records them; anyone
  can also run `docket memory record` or `docket memory update`. Nothing else
  adds one: any other outside close, a hand-merged PR, a kill typed at the
  shell, or a results-artifact change completed with `docket change complete` adds none.
- Point-in-time records — accepted ADRs, archived changes, results — are never
  rewritten to match the present; rewriting them would falsify history.

## Decided in

- [ADR-0013](../adrs/0013-adr-0012-boundary-extends-to-docket-adr-surface.md) —
  kept the ADR index deterministically generated by docket rather than written
  by a model.
- [ADR-0041](../adrs/0041-learnings-findings-directory-and-promotion-valve.md) —
  structured docket memory as one file per lesson, with the move into
  always-in-context rules left to a human.
