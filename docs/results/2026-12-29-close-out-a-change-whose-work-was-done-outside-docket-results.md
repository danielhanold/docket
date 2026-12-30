<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0606 — Close out a change whose work was done outside docket](../changes/active/0606-close-out-a-change-whose-work-was-done-outside-docket.md)**
<!-- docket:backlink:end -->

# Close out a change whose work was done outside docket — Results

**Human action:** Three short checks against real GitHub are recommended after the merged build is installed (about 15 minutes, in a throwaway repository). Nothing else is needed.

## Outcome

Some changes only track work that someone else does outside docket. When that work was finished, there was no honest way to close the change: finalize needs a recorded PR, `docket change complete` needs a results file, and killing it says the work was abandoned.

You can now ask, in plain words, for such a `proposed` change to be closed as done outside docket. `docket-new-change` handles it through the new `docket change close-external` command.

- **A PR merged into this repository's main branch** closes the change with no questions, and the record says docket verified the merge.
- **A PR merged in another repository** also closes with no questions, unless an unfinished change depends on this one or is stacked on it. Then docket names those changes and asks whether the work is ready for them.
- **Anything else** (an open or closed PR, a merge into another branch, a PR docket cannot read, or no PR) returns a warning. You can close anyway after answering it.
- **An answer counts only for the warning it was given to.** If the PR or the waiting changes differ by then, docket asks again.

The closed record has a new `## Closed outside docket` section that says what docket verified and what a person confirmed. `pr:` stays empty, so cleanup and the maintenance sweep never touch the outside PR. When docket verified the merge in this repository, the usual step that saves lessons from the PR runs afterwards.

The design was followed. Two refusals were added while building: a request whose `path` belongs to a different change, and an id that two records share.

One consequence to know: `done` no longer always means the code is on the main branch. ADR-0169 records that decision, and the stacking reference now says so.

## Human actions and testing

### Important — Check the PR reads against real GitHub

The tests use stand-ins for GitHub, so nothing has proved how the real service answers for another repository, a repository you cannot see, or a renamed one. Do this once after the merged build is installed. If you skip it, the risk is an unnecessary question or a wrong "this repository" label; a failed read is always treated as "could not verify", never as merged.

Setup. You need `gh` signed in, `jq`, and permission to create a private repository. Paste this in a terminal:

```bash
mkdir -p ~/tmp && cd ~/tmp
gh repo create outside-close-test --private --add-readme --clone && cd outside-close-test
docket repository init --shared --harnesses none
git add -A && git commit -m "docket setup" ; git push

# Make and merge one real PR here.
git switch -c try && echo hi > hi.txt && git add hi.txt && git commit -m "Add hi" && git push -u origin try
gh pr create --fill && gh pr merge --squash
git switch main && git pull
OWNER=$(gh api user --jq .login)
PR=$(gh pr list --state merged --limit 1 --json number --jq '.[0].number')

new() {   # new <title> : create a placeholder change
  jq -n --arg t "$1" --arg r "$(uuidgen)" \
    '{request_id:$r,title:$t,why:"Test.",what_changes:"Test.",out_of_scope:"Nothing."}' |
    docket change create --request - --json | jq '{result, id, findings}'
}
closeit() {   # closeit <4-digit id> <pr url> : ask docket to close it
  docket repository prepare --repo-dir . --json >/dev/null
  f=$(cd .docket && ls docs/changes/active/$1-*.md)
  jq -n --argjson i "$((10#$1))" --arg p "$f" --arg r "$(git -C .docket rev-parse "HEAD:$f")" --arg u "$2" \
    '{change_id:$i,path:$p,revision:$r,pr_url:$u}' |
    docket change close-external --request - --json |
    jq '{result, disposition, verified, pr_in_this_repository, pr_repository, merged_into, confirmation, findings}'
}
new "Other repository"; new "Unreadable repository"; new "Renamed repository"
```

Expected: three changes are created, with ids 1, 2, and 3.

1. Close against a merged PR in another repository: `closeit 0001 https://github.com/cli/cli/pull/15446`
   Expected: `disposition` is `closed`, `verified` is `true`, `pr_in_this_repository` is `false`, and `pr_repository` is `cli/cli`.
2. Close against a repository you cannot see (any name that does not exist gives the same GitHub answer): `closeit 0002 https://github.com/$OWNER/no-such-repository-here/pull/1`
   Expected: `disposition` is `confirmation-required`, the code is `pr-unverified`, the message gives a reason, and a three-item checklist is shown. `ls .docket/docs/changes/active` still lists change 2.
3. Rename the repository, then close with the old link: `gh repo rename outside-close-renamed --yes`, then `closeit 0003 https://github.com/$OWNER/outside-close-test/pull/$PR`
   Expected: `disposition` is `closed`, and both `verified` and `pr_in_this_repository` are `true`.

Cleanup: `cd ~ && rm -rf ~/tmp/outside-close-test`, then delete the `outside-close-renamed` repository on GitHub under Settings.

## Verification performed

- The full test suite passed on the final code (92 of 92 files). It covers every warning, the answer-to-warning match, all refusals, a dependent change becoming buildable after the close, and cleanup and the sweep making no GitHub call for these changes.
- Whole-branch review (deep tier): 4 findings, plus 1 raised during the build. 4 were fixed in-branch, and the fifth, the missing decision record, was resolved by recording ADR-0169. The full table is in the PR body.
- The command catalog agents load grew from 16518 to 16692 bytes, under its 17408 limit.
- The setup commands and three checks above were written from the command help and code; they have not been run.
- Not verified: whether an agent follows the rule to wait for a person's answer. Tests only prove the instruction is present in the skills. The command itself cannot tell who answered.

## Known issues and follow-ups

### Refusals show no reason in plain-text output

When `docket change close-external` is typed by hand without `--json` and is refused (for example, because the change is already in progress), it prints only `change close-external: invalid-state`. The reason appears with `--json`, which is what the skills use, so the normal path is unaffected. Confirmed. `docket change complete` behaves the same way, while `docket change kill` prints the reason. Suggested action: print the reasons in both commands together. No existing change fits (checked 21); capture a new change.

### Kill and complete do not check that the path belongs to the named change

If a request to `docket change kill` or `docket change complete` names one change's id with another change's file path, neither command compares the two before planning its write. The new command does. Agents build both values from the same record, so this should not happen in practice. The missing check is confirmed by reading the code; whether later validation stops the bad write is not known. Suggested action: test it, and add the same check if needed. No existing change fits (checked 21); capture a new change.
