<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0605 — Test docket's whole workflow on OpenCode v2](../../changes/active/0605-test-docket-s-whole-workflow-on-opencode-v2.md)**
<!-- docket:backlink:end -->

# Test docket's whole workflow on OpenCode v2

## Goal

Know whether docket's workflow runs on OpenCode v2, and record every place it does not.

Change #604 made the installed files load: the plugin, and 19 agents listed with the intended models and efforts. It sent no model request through docket's files, and no real docket workflow has run on v2.

## Approaches considered

1. **The three post-merge checks only** (installed agents, private repository instructions, one auto-groom run). Cheap, but leaves implement-next and finalize, which start the most agents, untested.
2. **The whole lifecycle in throwaway repositories, run by an agent (chosen).** Costs model usage and a throwaway GitHub repository. Covers the path a user actually takes.
3. **The lifecycle plus a forced run of every one of the 19 agents.** Rare agents each need a contrived setup, for much more work.

## Who does what

### The human, before the run

1. Merge #604 and update the `main` checkout.
2. Run `docket development install --source <docket checkout>`.
3. Quit OpenCode and run `opencode service restart`.

The change is held so that no unattended run picks it up before this is done. Naming it builds it.

### The agent

The agent running this change drives OpenCode with `opencode run`, using the installed files and the stored OpenRouter sign-in.

First it confirms the install is current: `opencode debug agents` lists 19 `docket-*` agents, each with the model and effort docket resolves for it. A difference caused by the global config is recorded as such, not as a failure. If the install is stale or missing, it stops and asks for the steps above.

It then creates two throwaway private GitHub repositories with a small project and a working test command: one set up with `docket repository init --shared --harnesses opencode`, one with `--private`. In each, through OpenCode:

| Step | Passes when |
|---|---|
| A new session is asked what it knows about docket agents | The private repository's answer reflects `dckt instructions`. A directory that is not a docket repository gets nothing extra. The shared repository answers from its `AGENTS.md`. |
| Capture a small change | A change record exists with the requested content |
| Auto-groom it | The critic agent starts, its verdict comes back, and a spec is linked |
| Implement it | The plan writer, build worker and reviewer agents each start and reply, and a PR is open |
| Finalize it | The PR is merged, the change is `done`, and its branch and worktree are gone |
| Status, and recording one ADR | The board is correct and the ADR is in the index |

Capture may be driven with a full description so that nothing has to be asked. If it cannot be done without a human, create the stub with `docket change create` and say so.

In the private repository, the PR and the feature branch must also contain nothing that names docket.

### The human, after the agent's run

In the OpenCode terminal app, in one of the throwaway repositories:

1. Run `docket-new-change` on a small idea and answer its questions.
2. Run `docket-groom-next` on an ungroomed stub through to a spec.
3. Ask for `docket-status`.

Each passes when the questions can be answered in the app and the expected records appear. The results file gives the exact steps and repository paths; the agent leaves both repositories in place for this.

## Evidence

A configured agent is not proof that it ran. For every agent reached, record the model and effort taken from the session data (`opencode session export`, including child sessions) or the server log, and how it was obtained. If neither shows the effort, say so rather than inferring it.

## Failures

- Each failure gets the step, the exact message, the agent, and whether it blocks the workflow.
- Nothing in docket is fixed within this change. Each failure is listed as a follow-up for the human to capture.
- When a failure blocks later steps, work around it inside the throwaway repository where possible and say how. Steps still unreachable are recorded as not tested.
- A failure that comes from the model rather than docket (a weak plan, a tool call it gets wrong) is recorded separately, with what was retried.

## Results file

- OpenCode version and docket commit tested.
- Pass, fail or not tested for each step, for each repository.
- All 19 agents, each marked as ran (with the model and effort seen) or not exercised.
- Failures and follow-ups.
- The human's interactive checks, and cleanup of the two repositories.

The docket repository is public. The results name no other repository or machine detail beyond the two throwaway repositories, and include no credentials.

## Out of scope

- Fixing what the run finds.
- Forcing agents the lifecycle does not reach.
- The upgrade guide, release, and the claim that OpenCode is tested, which #513 covers.
- Model tuning (#195), OpenCode v1, and Codex.
