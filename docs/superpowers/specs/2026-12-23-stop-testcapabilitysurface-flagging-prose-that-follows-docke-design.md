<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0598 — Stop TestCapabilitySurface flagging prose that follows "docket memory"](../../changes/archive/2026-12-23-0598-stop-testcapabilitysurface-flagging-prose-that-follows-docke.md)**
<!-- docket:backlink:end -->

# Stop TestCapabilitySurface flagging prose that follows a docket family name

## Intent

`TestCapabilitySurface` (`internal/repoguard/capability_surface_test.go`) enforces ADR-0104: skills, agents, cursor rules, and the repo-root `AGENTS.md` / `CLAUDE.md` may hard-code only `docket capabilities --json`. Its pattern flags `docket <family> <any lowercase word>`. Once `memory` became a command family, ordinary sentences such as "the docket memory index" began to fail the suite, and one build reworded 16 phrases to get past it.

Every family has the same flaw: "docket status report" and "a docket change record" fail too. The fix must let prose through without weakening the guard on real commands.

## The rule

The match shape stays `docket <family> <third token>`. What changes is when a match counts:

- **In code** (inside a fenced block or an inline backtick span): every match counts, exactly as today.
- **In prose** (everywhere else): a match counts only when the third token is a flag (`--x`) or a real subcommand of that family.

| Text | Today | After |
|---|---|---|
| the docket memory index | flagged | passes |
| a docket change record | flagged | passes |
| docket status report | flagged | passes |
| run docket memory record | flagged | flagged |
| run docket status --json | flagged | flagged |
| `` `docket memory record` `` | flagged | flagged |
| `` `docket change frob` `` (no such subcommand) | flagged | flagged |
| `docket export spec 12` in a fenced block | flagged | flagged |

A counted match is then handled as today: `docket capabilities` is allowed, a spelling in `capabilityExemptions` is tallied, and anything else is a violation.

## Design

Everything stays in `internal/repoguard/capability_surface_test.go`.

- **Subcommands come from the catalog.** Extend the existing derivation from `docket capabilities --json` so it yields each family's subcommands (the third `argv` element, when present) alongside the family names, from one run of the binary. Never hand-list them. Add a non-vacuity floor for the subcommand set, as the family set already has.
- **Fenced blocks.** Track the fence state while scanning lines. `scanRawFencedMD` in `internal/repoguard/gatedriver_test.go` shows the package's existing idiom.
- **Inline code.** A match is in code when an odd number of backticks precede `docket` on its line. No markdown parser.
- **Exemptions.** `capabilityExemptions` and its counts do not change. A simulation of this rule over the current surfaces found every existing match in code, so no count moves. A moved count during the build means the implementation is wrong, not the pin.

Update the KNOWN IMPRECISION header to describe the new rule and name its gaps:

- In prose, a nonexistent subcommand ("run docket change frob") is not caught.
- In prose, a leaf command with a plain argument ("run docket export spec 12") is not caught.
- A noun phrase whose last word is a real subcommand ("a docket memory record") is still flagged; reword it.
- The scan reads one line at a time, so an inline code span that wraps across lines can be misjudged as prose or code.

## Testing

Extend the `non_vacuity` subtest with synthetic families and subcommands, covering every row of the table. The rows where the two halves disagree matter most: a nonexistent subcommand is flagged in backticks and in a fence, and the same words pass in prose. Also cover prose that follows a closed code span on the same line, and prose that follows a closed fence.

Mutation-test each half and see the suite go red each time:

1. Drop the in-code arm, so only real subcommands and flags count.
2. Drop the real-subcommand arm.
3. Drop the flag arm.
4. Restore today's rule, where any word counts everywhere.
5. Add a hard-coded `docket memory record` to a skill file; `TestCapabilitySurface` must fail on it.

Run each probe with `go test -count=1`, confirm the mutation actually landed, and restore from a backup copy, not `git checkout`.

## Out of scope

- Restoring the 16 reworded phrases.
- Changing the capability catalog or how it is read elsewhere.
- Widening or narrowing the set of files scanned.

## Approaches

- **Unchanged in code, real subcommands or flags in prose (chosen).** Fixes every family at once and loses no coverage in code, where every current match sits. Costs a small amount of fence and backtick tracking.
- **Real subcommands everywhere.** Slightly simpler, but misses wrong or outdated commands inside backticks, which is the drift ADR-0104 exists to stop.
- **Code only, ignore prose.** Misses commands written in plain sentences, which the guard catches today.
