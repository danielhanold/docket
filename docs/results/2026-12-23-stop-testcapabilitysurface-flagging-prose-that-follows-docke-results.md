<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0598 — Stop TestCapabilitySurface flagging prose that follows "docket memory"](../changes/archive/2026-12-23-0598-stop-testcapabilitysurface-flagging-prose-that-follows-docke.md)**
<!-- docket:backlink:end -->

# Stop TestCapabilitySurface flagging prose that follows "docket memory" — Results

**Human action:** None needed. The change touches only one repository test, and the full suite passed on the final head.

## Outcome

`TestCapabilitySurface` fails the suite when a skill, agent, cursor rule, or `AGENTS.md`/`CLAUDE.md` hard-codes a docket CLI call. Before this change it flagged any `docket <family> <word>`, so ordinary sentences such as "the docket memory index" or "a docket change record" failed the suite.

The guard now separates code from prose:

- Inside code (a triple-backtick fence or a single-backtick inline span), every `docket <family> <word>` still counts, exactly as before. This includes a misspelled or nonexistent subcommand.
- In prose, a match counts only when the next word is a flag (`--json`) or a real subcommand of that family. The subcommand list is read from `docket capabilities --json` at test time, never hand-listed.

The exemption counts did not change. The guard's header lists what the rule cannot see: a nonexistent subcommand in prose, a leaf command with a plain argument in prose, a noun phrase ending in a real subcommand (still flagged, so reword it), inline spans that wrap across lines, and double-backtick spans or `~~~` fences, which are treated as prose. No current surface uses either of the last two forms.

## Verification performed

- Full suite (`go run ./cmd/docket development test`) passed through the build gate on the final head.
- Five mutation probes, each run with `go test -count=1` and restored from a backup copy: removing the in-code arm, removing the real-subcommand arm, removing the flag arm, or reverting to the old any-word rule each turned the test red. Adding a hard-coded `docket memory record` to `skills/docket-status/SKILL.md` also failed the test, and the failure named that file and line. A sixth probe proved the new subcommand-count floor goes red when no subcommands are derived.
- The standard-tier review returned one minor finding: the header did not say that double-backtick spans and `~~~` fences count as prose. It was fixed in-branch with a comment-only header bullet.
- First gate attempt: my own advance calls left out the worktree's `--repo-dir`, and the drive halted `owner-superseded`. It was not a test failure, and a fresh drive passed. That run's stderr also reported that the suite's budget-state lock was held, so it recorded no budget history. This is harmless: it only skips a duration statistic.
