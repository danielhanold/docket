# Skills and agents inventory

A skill is a named, reusable instruction set an agent loads for one job; an agent is a separately
launched worker with its own context, pinned to a model and effort. The lists below are derived from
the `skills/` and `agents/` directories at writing time — those two directories
([`../../skills/`](../../skills/) and [`../../agents/`](../../agents/)) are the authoritative
inventory, and each skill's `SKILL.md` and each agent's markdown file own the current detail. Which
agents are actually dispatchable depends on your harness (the tool that runs the agent: Claude Code,
Cursor, Codex, or opencode): the harness's own agent registry, not this page, decides availability.

## Skills

Each line names one skill directory under `skills/` and its job.

- **docket-adr** — record, supersede, reverse, and index architecture decisions.
- **docket-auto-groom** — drain the auto-groomable needs-grooming queue with no human, gated by an adversarial critic.
- **docket-brainstorm** — the consultant-author brainstorm flow that produces or critiques a spec.
- **docket-build** — the build role: route each plan task to a tier worker and run one full-suite gate at the end.
- **docket-build-task** — the per-task worker contract: one plan task from focused test through one commit.
- **docket-convention** — the shared contract: config, layout, manifest and ADR format, lifecycle, branch model (pure reference).
- **docket-export** — export a change, spec, plan, or results file through docket's own export, or put one into a document, message, or email; in a private repository it also rewrites docket references out and shows you before posting.
- **docket-finalize-change** — close a change out: merge if approved, verify, archive, clean up, refresh the board.
- **docket-groom-next** — groom the next needs-grooming change to build-ready through an interactive brainstorm, or kill, defer, or close it as done outside docket.
- **docket-implement-next** — implement the next build-ready change end to end to an open PR with no human interaction.
- **docket-link-ticket** — link a change to a ticket in your team's ticket system, create a ticket from a change, or make a change from a ticket; always with you present.
- **docket-new-change** — capture a new unit of planned work into the backlog through up-front design, or close a proposed change whose work was done outside docket.
- **docket-review** — the bounded read-only whole-branch reviewer role.
- **docket-status** — refresh the backlog, sweep merged changes to done, and run health checks.
- **docket-update-ticket** — post a short update to a change's linked ticket when you ask, or automatically after an event whose `tickets.auto` switch is on (spec written, PR opened, PR merged, results completed; a revision, blocker, or kill only when you ask), with links pinned to the commit that holds them; in a private repository it attaches cleaned copies of the spec and results instead, and an automatic update there is posted only when a final leak check finds nothing in it.

## Default workflow roles

docket runs five workflow steps, and each one is carried out by a fixed default skill. Three come
from the superpowers plugin; docket owns `build` and `review` itself.

| Role | Default skill | Where it runs |
|---|---|---|
| `brainstorm` | `superpowers:brainstorming` | up-front design, before the spec |
| `plan` | `superpowers:writing-plans` | the task plan built from the spec |
| `build` | `docket-build` | executing the plan task by task |
| `review` | `docket-review` | whole-branch review before the pull request |
| `finish` | `superpowers:finishing-a-development-branch` | pushing the branch and opening the pull request |

If a superpowers skill is not installed, that step runs inline at the agent's own model, with a
prominent warning.

## Agents

Each line names one of the nineteen agent files under `agents/` and its job. Every harness gets all
nineteen, installed for your user only.

- **docket-adr** — dispatch wrapper for the ADR-recording workflow.
- **docket-auto-groom-critic** — adversarially review an auto-groom draft and return one verdict.
- **docket-auto-groom** — dispatch wrapper for autonomous grooming.
- **docket-brainstorm-consultant** — pinned design consultant that authors a spec or returns critique concerns.
- **docket-build-economy** — cheapest build tier: fully-specified, pattern-following plan tasks.
- **docket-build-max** — strongest build tier: tasks whose mistakes cannot be walked back.
- **docket-build-premium** — build tier for consequential but correctable named risk.
- **docket-build-standard** — default build tier and uncertainty sink for normal tasks.
- **docket-finalize-change** — dispatch wrapper for the finalize sequence.
- **docket-implement-next** — dispatch wrapper for the autonomous backlog-drainer.
- **docket-integration-repair** — re-green the suite after finalize's rebase within the configured repair-attempt budget (default 6).
- **docket-memory-reader** — pick the memories that bear on a change or stub and return them verbatim.
- **docket-memory-writer** — propose memories after a change merges through finalize, is killed by a docket workflow, or is closed as done outside docket on a merge docket verified in this repository.
- **docket-plan-writer** — write the implementation plan and attach it on the metadata branch.
- **docket-rebase-resolver** — resolve rebase conflicts during finalize's rebase gate.
- **docket-review-deep** — the deep tier of the whole-branch reviewer.
- **docket-review-lean** — the lean tier of the whole-branch reviewer.
- **docket-review-standard** — the standard tier of the whole-branch reviewer.
- **docket-status** — dispatch wrapper for the status refresh and health scan.

(The `agents/` directory also holds `harness-defaults.yml`, the shipped default model/effort pins —
data the wrappers read, not an agent.)
