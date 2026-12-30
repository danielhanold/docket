# Stacked changes — building on another change's unmerged branch

> The mechanics behind `stacked_on:` and the `stacked-merged` lifecycle state: how a child's base
> branch is resolved, how its PR is opened and merged, what finalize owes a parent that still has
> open children, and what happens when a parent is killed. Read on trigger — the change at hand
> carries `stacked_on:`, or has stacked children. Loaded on demand from `docket-convention/SKILL.md`;
> sibling files are not auto-loaded with the skill.

## The governing invariant

**`done` means the change's code is reachable from the integration branch**, with one exception in a
stack: an `external` change (`deliverable: external`), closed because docket verified a merge or a
person confirmed the work. Its code may live elsewhere, and its `## Closed outside docket` section
says what is known.

A change merged only into its stack parent is not `done`, however green its PR looks. Every rule
below is downstream of that reachability: the extra state exists because a merge happened, the
promotion exists because reachability arrived later, and the finalize gate exists because deleting a
parent branch early destroys the path by which reachability was going to arrive.

## Declaring the stack — `stacked_on:`

`stacked_on: <parent id>` on the child names exactly one parent, as a single **integer scalar**
(never a flow collection, never quoted). It is the sole source of truth for the relationship: the
parent-side **Stacked children** row is rendered by the Go link-block renderer, and no
`stacked_children:` field exists. The parent id is never copied into `related:` or `depends_on:`.
That row is a **human view, not an oracle**: it is regenerated when something writes the parent, so
it can lag a child added later. Anything that decides — a gate, a report, a close-out — reads the
typed descendant set from the `context.finalize` operation (its `descendants` and `open_child_prs`
fields) instead.

The key is **optional**, and a change body discussing `stacked_on:` is ordinary content, so no skill
reads the stack from the record text: it reads the typed fields the binary parses from frontmatter —
`effective_base` on the `status` operation's `--json` output, and the `context.*` operations below.

A chain must be **acyclic and complete**: every ancestor exists and no id repeats. A chain that is
neither is a data defect — a cycle is the `change-stack-cycle` validation finding, a missing ancestor
resolves to the `missing-parent` kind below — and is never worked around.

`stacked_on` is orthogonal to `depends_on`. `depends_on` gates *readiness* on a dependency reaching
`done`; `stacked_on` says *where this change's code sits*. Stacking a change on a parent does not
make it depend on that parent, and a `depends_on` entry is never satisfied by anything short of
`done` — see the next section.

## The `stacked-merged` state

`stacked-merged` is the sixth **active**, non-final status: the change's PR merged into its stack
parent's branch rather than into the integration branch. The change file stays in `active/`, its
feature branch is **not** deleted, and no archived record is published — there is no final
transition yet to publish.

What it satisfies:

- **The board** — it renders in its own section.

What it does **not** satisfy:

- **`run.verify`'s `run-complete`.** That verdict requires `implemented`; a `stacked-merged` change
  is a claimed run, never `run-unclaimed`, but it reports `run-incomplete`.
- **`depends_on` for anything.** A dependency is satisfied at `done` and at nothing else. A change
  depending on a `stacked-merged` change is still waiting, correctly: that code has not shipped.
- **Close-out.** Nothing is archived, published, or cleaned up until the stack root lands.

The merge sweep (the `maintenance.sweep` operation) is the only producer of the state; the typed finalize
close-out (the `finalize.closeout` operation's `root-archived` disposition) is the only consumer that takes
a change out of it, when the stack root reaches integration. That same root close-out also takes an
`implemented` child whose PR merged into its parent's branch straight to `done`. See *The stack close-out is idempotent*
below.

## Resolving the base — `context.implementation` effective-base

Every branch cut, PR base, and rebase target for a change resolves through one policy, applied
**unconditionally**: an unstacked change resolves to the integration branch, so no caller needs to
know in advance whether a change is stacked. The `context.implementation` operation delivers the
resolution as the typed **`effective_base`** field (a `ContextBase`); the `workspace.prepare`
operation applies the same domain policy internally — no skill runs a separate resolver.

```
context.implementation  --id <id>   # → .effective_base: { kind, branch, source_change }; resolve argv from the capability catalog
```

The walk applies four rules, upward from the change:

1. **A live parent whose branch is pushed is the base** — the parent's `branch:` is the answer. The
   remote ref must actually exist: `branch:` is stamped at *claim* and the branch is pushed at the
   *PR* step, so an `in-progress` parent routinely carries a valid-looking name with nothing behind
   it.
2. **A parent that is `done` or already merged contributes no branch** — and its status decides the
   answer. A `done` parent resolves to the **integration branch**: its code is there, while a
   still-open grandparent's branch was cut before that merge and lacks the parent's own work. An
   `external` parent resolves there too, though its code may live elsewhere; its
   `## Closed outside docket` section says what is known. A `stacked-merged` parent whose branch is
   gone merged into **its parent** instead, so the answer is whatever *its* base resolves to,
   recursively, until the walk reaches a live branch or an unstacked ancestor.
3. **A `killed` parent stops the walk.**
4. **Anything else is invalid** — a missing parent, a cycle, or a parent branch with no remote ref.

`effective_base.kind` takes a fixed set of values; `branch` is meaningful **only** when `kind` is
`resolved`, and `source_change` names the exact ancestor the walk stopped at:

| `kind` | Meaning | What you must do |
|---|---|---|
| `resolved` | Resolved; `branch` carries the base branch name. | Cut from it, open the PR against it, rebase onto it. |
| `parent-killed` | The chain reaches a **killed** parent (named by `source_change`). | Stop and surface it. This is a **scoping decision** a human makes — see *When a parent is killed*. |
| `missing-parent` / `cycle` / `malformed-edge` / `branch-absent` | **Invalid resolution.** | Treat as a **data repair**: fix `stacked_on:`/`branch:`, or push the parent's branch. |

**Never fall back to the integration branch on a `parent-killed` or an invalid `kind`.** Each carries
an empty `branch` so a caller cannot mistake a broken stack for a fine one; a silent
fallback produces a branch nobody designed while every surface still reports it as stacked. The kinds
are separate because the remedies are.

A change whose base does not resolve is **not build-ready**: the board reads
*waiting on #A — stack base not built* (*stack parent #A killed — re-parent, un-stack, or kill*
when the chain reaches a killed parent) and the digest token is `stack-base-unresolved`.

## Building a stacked child

At the branch cut, the resolved effective base replaces `origin/<integration_branch>` — and only
there. Everything else about the feature branch is unchanged: it is cut after claim and reconcile,
carries only the spec copy and code, and never modifies docket metadata.

```
workspace.prepare  --id <id> --revision <revision>   # cuts <type>/<slug> from the effective base; resolve argv from the capability catalog
```

The `workspace.prepare` operation cuts the branch; no skill runs `git worktree` by hand. The PR
**targets that same base**, not the integration branch.

**The child's rebase is lazy.** A child is not rebased when the parent's branch moves; it is rebased
at the child's **own next finalize gate**, which already rebases onto its base and re-runs the suite
before merging. Rebasing children eagerly on every parent push would rewrite branches with open PRs
for no gain the gate does not already deliver.

## Finalizing a parent that has open children

Before merging a change that has stacked children, resolve every child's state. **Get that child set
from the scan, never from the parent's rendered `## Stacked children` row** — that row is a view
regenerated when something writes the *parent*, so a child stacked on an already-`implemented`
parent is absent from it. The `context.finalize` operation delivers this set typed, applied
**unconditionally** — as with the effective-base resolution, an unstacked change's candidate
carries an empty descendant set.

```
context.finalize  --id <this change's id>   # resolve argv from the capability catalog
#   → candidate.descendants[]   : { id, slug, status, pr_destination }, parents before children
#   → candidate.open_child_prs[]: the OPEN child PR numbers based on this parent's branch
```

An empty `open_child_prs` means no open children, so this section's gate does not fire. An id naming
no change is a typed refusal, never an all-clear. `descendants` carries the whole transitive graph
(each child's lifecycle and PR destination), which is what step 3.5's close-out gate asks for;
`open_child_prs` is the open subset finalize's merge step keys on.

- **Children still open** (any status short of `stacked-merged` or `done`, with a PR whose base is
  this parent's branch):
  - **Autonomous finalize hard-blocks.** It cannot ask, and merging would strand child PRs against a
    branch about to be deleted. Abort-and-report through the channels the gate-failure reference
    owns, naming the blocking children.
  - **Interactive finalize warns and lets the human override.** State which children are open and
    what the override costs (their PRs must be retargeted now, by this run), then proceed only on an
    explicit go-ahead.
- **Retarget every open child PR explicitly, BEFORE the parent's branch is deleted** — the
  `finalize.retarget-children` operation moves each onto the parent's own effective base and reports
  a per-child outcome, so each edit is verified. **Docket
  never relies on GitHub's delete-time base retargeting**: it is a platform behaviour docket does not
  control, it is silent, and it does not exist at all for a branch deleted by any route other than
  the PR merge UI.
- **A parent branch with open child PRs that cannot be retargeted is RETAINED, not deleted.** Skip
  the cleanup step for it and say so in the report. A retained branch is a tidiness cost a human
  clears in a minute; a deleted one closes its children's PRs and loses their review history.

A child already at `stacked-merged` blocks nothing — its merged code rides the parent's branch
through the merge, which the stack close-out then promotes, but only after proving in Git it did: the
merged destination establishes the carry relationship, never that the content shipped.

## When a parent is killed

Killing a parent invalidates its descendants' base. Every descendant was written against work that
was abandoned, so **nothing is auto-rebased, auto-promoted, or blocked** — re-scoping a change off
a killed parent is a design decision, not a fallback. A kill never changes a descendant's status.

**`change.kill` refuses while the change has built stacked descendants**: an `implemented` or
`stacked-merged` descendant reached only through live changes. Its code exists only on the parent's
branch, so finish the parent, or pause it with `change.block` (its branch stays, and
`change.unblock` resumes it). A descendant below a `done` or `killed` link does not count.

A descendant that survives a kill surfaces as `effective_base.kind` `parent-killed`; on the board a
proposed one reads *stack parent #A killed — re-parent, un-stack, or kill*. Its exits:

| Descendant status | Exits |
|---|---|
| `proposed` | re-parent or un-stack through `change.groom` (`stacked_on: <id>` / `0`, while it has no `branch:`), or `change.kill` |
| `in-progress` | `change.kill` |
| `blocked` | `change.unblock`, then `change.kill` |
| `deferred` | `change.revive`, then the `proposed` exits |

## The stack close-out is idempotent

When a stack **root** merges, the typed close-out — the `finalize.closeout` operation's **`root-archived`**
disposition — archives the root and every carried descendant to `done` in **one
transaction**, all under the **root's** merge date, and renders the root's marker-bounded **Stack
carried** table on the root's archived record. A descendant counts as *carried* only when **both**
hold: its PR merged into its parent's branch (it reads `stacked-merged`, or still `implemented`
because its own close-out never ran), down an unbroken chain of such links from the root, **and** its
work is proven still present in Git — reachable in the pinned integration history, or exact-content at the
root's merge result. A merged destination alone is only a relationship: a stale-worktree rebase can
drop a descendant's work while every record still reads merged, so the Git carry is the promotion
condition. One unproven descendant leaves the root recoverable with zero descendant writes
(fail-closed). A child in any other state — an open or retargeted PR, not yet built, killed, already
`done` — is not carried, never blocks the root, and is left alone; a child beneath it waits for its
own parent.

Finalize and the sweep then clean each carried child's folder and branches right after the root's,
once cleanup proves the child's work reached the integration branch. Until then the child keeps
everything and reports `pending` with no delete advice; every full sweep retries it.

**Two invokers reach this one transaction**, and neither substitutes for the other: the merge sweep
(the `maintenance.sweep` operation), right after it sweeps a root to `done`; and `docket-finalize-change`,
in its step-9 close-out. The sweep cannot cover for finalize — it only ever enumerates `active/` for
a merged PR, and a root finalize has archived is never re-enumerated while a `stacked-merged`
descendant has no merged PR of its own to find — so a close-out finalize skips strands a stack
permanently. The transaction gates on the root actually carrying descendants, so an unstacked change
pays nothing.

The archive date is the root's `mergedAt` in **UTC**, derived inside the transaction, never `now()`,
so a re-run reuses the same descendant filenames. Route on the typed `disposition`: `done-archived` (nothing carried),
`root-archived` (every carried descendant proven), or `contended`/`blocked`/`unknown`.

Re-running it is the designed recovery from a partial pass: an `already-closed-out` disposition replays a
response-lost success as a keyed no-op, keyed on the descendant already being **archived on the
metadata branch**. The atomic transaction never half-archives a descendant, so a re-run either
completes the rest or returns `already-closed-out`, and never abandons the proven siblings.
