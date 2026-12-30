# Docket memory — full mechanics

Deep mechanics behind the convention's *Docket memory* section (which owns docket memory's
identity, readers, and the best-effort rule). This reference owns the record side: memory-file shape,
recording, the harvest, promotion, and the off switch.

- [Structure — index + detail](#structure--index--detail)
- [Memory-file frontmatter](#memory-file-frontmatter)
- [Recording a memory — create / extend, never merge](#recording-a-memory--create--extend-never-merge)
- [Harvest — submitting the writer's proposals](#harvest--submitting-the-writers-proposals)
- [Promotion — the shrink valve](#promotion--the-shrink-valve)
- [Off switch](#off-switch)

## Structure — index + detail

A **memory** is one lesson or one consolidated family. The memory *files* are curated prose,
written by the `memory.record` and `memory.update` operations — **never regenerated**. The
*index* (`memory/README.md`) is a derived view both operations regenerate in the same commit. That split is the
whole design: readers pay for a small hint surface, not for history.

## Memory-file frontmatter

```yaml
---
slug: guards-are-code
hook: "A guard is code — mutation-test it or it is decoration."   # QUOTED (carries a colon-space)
topics: [testing, sentinels]        # first tag is the PRIMARY grouping topic
changes: [14, 15, 21]               # provenance: the change ids it came from
created: 2026-06-17
updated: 2026-07-16
promotion_state: retained           # retained | candidate | promoted  (default retained, ADR-0032)
promoted_to:                        # set only when promoted: the agent-instructions file it graduated into
---

## Apply
<the distilled, actionable rule>

## War story
- 2026-07-14 — <what happened>. …
```

## Recording a memory — create / extend, never merge

The `memory.record` operation **creates** a new memory (`slug`, `hook`, `topics`, `changes`,
`## Apply`, `## War story`) under its `request_id` idempotency key; the `memory.update`
operation **extends** an existing one, pinned by its exact record revision (append a dated
`## War story` entry, add the change id to `changes:`). Both write only the one memory file and its index on the metadata branch and refuse
when `memory.enabled` is not `true`. Neither **merges two distinct memories** — that is a human
act. Zero memories is normal; a kill applied by a docket workflow is harvested like a merge.

## Harvest — submitting the writer's proposals

The parent that dispatched `docket-memory-writer` submits its proposals; every failure here is
one line under the convention's *Docket memory* best-effort rule.

1. **Payload.** Every path is absolute under `metadata_worktree_path`. The change file is the
   result's `archive_path` — for `stacked-merged`, the record's path from `status --records --json`.
   Add the record's `spec:` and `results:` only when it has them, the index, the memory directory, and the
   archive date — the `YYYY-MM-DD` prefix of the archived file's name — for the writer to date its
   war stories with.
2. **PR thread (merged only).** One read-only `gh api graphql` call fetching the PR's `comments`,
   `reviews`, and `reviewThreads` — inline review comments are the main source — into a scratch
   file outside both worktrees. A failed fetch marks the file unavailable in the
   payload; the writer still runs. For an outside close (`change.close-external`) the PR is the
   result's `pr_url`, never `pr:`, which is empty.
3. **Dispatch and wait.** Dispatch the writer with that payload, then wait by the convention's
   *Waiting for a dispatched agent*; nothing below starts before its final report has reached you.
4. **Parse.** The text between `MEMORY_PROPOSALS` and `END_MEMORY_PROPOSALS` must be a JSON array
   of `create`/`extend` elements; anything else is one best-effort line.
5. **`create`.** Write a request file `{"request_id":"harvest-<id>-<slug>", "slug", "hook", "topics",
   "changes":[<id>], "apply", "war_story", "promotion_state"}` — the key is `harvest-<id>-<slug>` —
   and run `memory.record --request <file>`.
6. **`extend`.** Look up the memory's `path` and `revision` (`kind: memory`, `identity: <slug>`) in
   `status --records --json` and read the file. Run `memory.update` with that `path` and `revision`,
   `changes` = existing ∪ {id}, `sections: [{"heading":"## War story","intent":"replace","markdown":
   <existing body + "\n" + new entry>}]`, and `promotion_state` when given.
7. **One at a time.** each element is submitted on its own: a refusal or a missing slug is one
   `Memory not written for #<id>: <reason>` line, then the next element.
8. **Report.** One line per submitted memory — `Memory recorded for #<id>: <slug>` or
   `Memory extended for #<id>: <slug>` — or `No memories for #<id>.`

## Promotion — the shrink valve

Tiering criterion: *"will the agent know to search for this?"* A rule that must fire
**unprompted** graduates; a war story stays in retrieval. A candidate carries
`promotion_state: candidate` on the metadata branch and **never touches the integration branch**
(ADR-0005). A human lands the graduation in the integration-branch agent-instructions file
(`AGENTS.md`/`CLAUDE.md`, symlink-aware; `AGENTS.md` is the neutral spelling when neither
exists) and flips `promoted` + `promoted_to:`. In a private repository the graduation lands
instead in the private instructions file `.git/dckt/AGENTS.md`, outside its managed
`docket:dispatch` block, since a private repository carries no agent-instructions file in its
tree. A promoted memory leaves the topic groups for a
compressed `## Promoted` appendix — but its file is **kept**, never deleted: it is the graduated rule's receipt, the dedup record against
re-recording a duplicate, and a one-line-reversible demotion path.

## Off switch

`memory.enabled: false` makes the whole subsystem a no-op **read/write gate, never a purge**:
readers skip. Existing `memory/` files are left byte-untouched, and re-enabling resumes from
them.
