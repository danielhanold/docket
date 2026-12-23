package repoguard

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// This guard enforces change 0394's central invariant on the MAINTAINED workflow
// surfaces (skills/, agents/, cursor-rules/, and the repo-root AGENTS.md /
// CLAUDE.md — change 0395): agent-executed markdown is code
// (agent-executed-markdown-is-code), and the ONLY executable docket CLI spelling
// it may hard-code is the capability bootstrap `docket capabilities --json`. Every
// other executable invocation must be resolved from the catalog at runtime, so a
// hard-coded `docket <argv>` spelling on these surfaces is a defect — except the
// small, asserted set of human-typed bootstrap remedies that run before any
// catalog exists to resolve against.
//
// ---------------------------------------------------------------------------
// KNOWN IMPRECISION — what this SHAPE catches, and the residue it cannot
// ---------------------------------------------------------------------------
//
// SCOPE IS EXECUTABLE POSITION, NOT THE BARE PRODUCT NAME. A naive `docket
// <word>` scan also strikes ~69 legitimate PROSE occurrences on these surfaces:
// product-name English ("docket metadata", "docket backlog", "docket tracks",
// "docket state", "docket board") and bare command-GROUP nouns in backticks
// (`docket gate` used as a noun for the gate subsystem). The exemption set must
// NOT be allowed to absorb those — that is exemption laundering. So the shape is
// narrowed to executable position:
//
//	docket <FAMILY> <token>
//
// i.e. `docket`, then a real catalog command FAMILY, then a THIRD token that is a
// flag (`--x`) or a word (`[a-z][a-z-]*`). Whether a match COUNTS then depends on
// where it sits (capabilityMatchCounts):
//   - IN CODE — a fenced block or an inline backtick span — every
//     `docket <FAMILY> <token>` counts.
//   - IN PROSE, it counts only when the third token is a flag or a real catalog
//     subcommand of that family; both families and subcommands come from
//     catalogVocabulary. So "the docket memory index" or "the docket status
//     report" is English, while "run docket memory record" is an invocation.
// Consequences of the shape:
//   - "docket metadata" / "docket backlog" never match — the second word is not a
//     catalog family.
//   - A bare `docket gate` used as an English noun never matches — a GROUP family
//     with no following token is not a command.
//   - `docket change create ...`, `docket repository migrate` DO count — a GROUP
//     family followed by its real verb is an invocation in prose or code.
//
// THE VOCABULARY IS DERIVED, NEVER HAND-LISTED (enumerated-floor): both the
// family set and each family's subcommand set come from one run of the binary's
// own `docket capabilities --json` at test time (catalogVocabulary), so a family
// or subcommand added to the tree later is covered automatically and no spelling
// this file failed to anticipate can slip through as its own house idiom.
//
// RESIDUE this line-based shape deliberately does not see (byte-pattern-guard-
// matches-a-spelling):
//   - In prose, a nonexistent subcommand ("run docket change frob") is not
//     caught — only a real catalog subcommand or a flag counts there.
//   - In prose, a leaf command with a plain argument ("run docket export spec
//     12") is not caught — the argument is not a subcommand of the leaf.
//   - A noun phrase whose last word is a real subcommand ("a docket memory
//     record") is still flagged; reword it rather than exempting it.
//   - The scan reads one line at a time, so an inline code span that wraps across
//     lines can be misjudged as prose or code.
//   - Only single-backtick inline spans and triple-backtick (```) fences are
//     recognised as code. A double-backtick span (`` docket change frob ``)
//     leaves an even backtick count before `docket` and is judged as prose, and
//     a `~~~` fence never toggles fence state; both get the prose rule. No
//     current surface uses either form.
//   - A bare, COMPLETE leaf command inside an inline-code span with NO third token
//     (e.g. a lone `` `docket status` ``) is below the shape — the migration
//     removed every such executable spelling, and a re-introduced invocation on
//     these surfaces essentially always carries a flag or subcommand and is caught.
// Prose that merely NAMES a command in backticks is byte-identical to an
// instruction to run it; this guard bans the executable SPELLING, not the intent,
// and the asserted human-remedy exemption set is the sanctioned residue.
//
// EXCLUSIONS. The population is drawn from maintainedPop, which already prunes the
// categorical corpora (docs/ immutable history, any testdata/, tests/fixtures,
// .worktrees, internal/install/legacydata). On top of that this guard scans ONLY
// skills/**/*.md, agents/**/*.md, every file under cursor-rules/, and the repo-root
// instruction files AGENTS.md / CLAUDE.md. Excluded by
// that scoping, and called out here because the exclusion is load-bearing:
//   - scripts/*.md are frozen script-layer CONTRACTS (documentation of the shell
//     layer), not agent-executed workflow surfaces — out of scope.
//   - internal/assets/embedded/** is the stale EMBEDDED copy regenerated from the
//     authored trees; this guard scans the AUTHORED surfaces, never the generated
//     mirror (it is not under skills/agents/cursor-rules, so it is out already).

// capabilityExemptions pins the bucket-2 human-typed bootstrap remedies MEASURED
// at HEAD after the skill migration — spellings a HUMAN runs before any catalog
// exists to resolve against, never an agent runtime invocation. Each value is the
// exact occurrence count on the maintained workflow surfaces; a changed count is a
// laundering tripwire, not a number to reconcile (guard-remedy-must-not-teach-the-
// evasion — the failure message leads with the migration remedy, below).
var capabilityExemptions = map[string]int{
	"docket repository migrate":         6,
	"docket repository init":            3,
	"docket repository configure-tests": 3,
	// `docket change create` is exempt ONLY as HUMAN-ACTION prose: the convention/
	// fix-loop/implement-next surfaces describe what a *human* does to capture
	// discovered work ("a human captures reported work deliberately with `docket
	// change create`"), never an agent runtime invocation. The agent-executed sites
	// in docket-new-change were migrated to the `change.create` catalog operation, so
	// this pin certifies human prose only — a rise here means an executable spelling
	// was laundered back in, not that the number is stale.
	"docket change create": 4, // 0502: the convention's auto-capture paragraph is deleted
}

// capabilitySurfaceRemedy is the substantive check the guard's failures lead with,
// before any exemption count is named, so a reader is steered to migrate the site,
// not to launder it into the exemption pin.
const capabilitySurfaceRemedy = "a new `docket <argv>` spelling on a workflow surface must be migrated to a catalog-resolved semantic operation — see docket-convention's startup check"

// capabilitySurfaceCorpus is the maintained workflow surface: every *.md under
// skills/ and agents/, every file under cursor-rules/, and the repo-root
// instruction files AGENTS.md / CLAUDE.md (agent-executed markdown is code).
// Drawn from maintainedPop so the categorical exclusions and fail-closed read
// discipline apply.
func capabilitySurfaceCorpus(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	for _, rel := range maintainedPop(t, root) {
		switch {
		case rel == "AGENTS.md" || rel == "CLAUDE.md":
			// Change 0395: the repo-root instruction files are always-loaded
			// agent-executed surface — both spellings are scanned even though
			// CLAUDE.md is today a symlink to AGENTS.md, so the guard keeps
			// covering both if the alias is ever replaced by a divergent
			// regular file.
			out = append(out, rel)
		case underDir(rel, "cursor-rules"):
			out = append(out, rel)
		case (underDir(rel, "skills") || underDir(rel, "agents")) && hasExt(rel, ".md"):
			out = append(out, rel)
		}
	}
	return out
}

// capabilityVocab is the catalog vocabulary derived from one run of
// `docket capabilities --json`.
type capabilityVocab struct {
	families    []string                   // sorted distinct argv[1]
	subcommands map[string]map[string]bool // family -> set of argv[2], present only when len(argv) >= 3
}

// catalogVocabulary derives the catalog command-family vocabulary and each
// family's subcommand set from the binary's own read-only bootstrap — the
// authoritative source, never a hand-maintained list (enumerated-floor). One run
// yields both. It fails the test closed on any exec/parse error: a guard that
// cannot establish its vocabulary must not silently pass vacuously.
func catalogVocabulary(t *testing.T, root string) capabilityVocab {
	t.Helper()
	cmd := exec.Command("go", "run", "./cmd/docket", "capabilities", "--json")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("derive catalog vocabulary via `go run ./cmd/docket capabilities --json`: %v (fail closed)", err)
	}
	var doc struct {
		Commands []struct {
			Argv []string `json:"argv"`
		} `json:"commands"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("parse capabilities catalog JSON: %v (fail closed)", err)
	}
	set := map[string]bool{}
	subs := map[string]map[string]bool{}
	for _, c := range doc.Commands {
		if len(c.Argv) >= 2 {
			set[c.Argv[1]] = true
		}
		if len(c.Argv) >= 3 {
			if subs[c.Argv[1]] == nil {
				subs[c.Argv[1]] = map[string]bool{}
			}
			subs[c.Argv[1]][c.Argv[2]] = true
		}
	}
	fams := make([]string, 0, len(set))
	for f := range set {
		fams = append(fams, f)
	}
	sort.Strings(fams)
	return capabilityVocab{families: fams, subcommands: subs}
}

// buildCapabilitySurfaceRe compiles the executable-position shape for the given
// derived family vocabulary. Bounded on the left by (^|[^[:alnum:]_./-]) so
// `dev/docket`, `.docket/`, and `docket-status` never match; bounded on the right
// by requiring a THIRD token (flag or subcommand/verb) so a bare group noun and
// product-name English cannot match (byte-pattern-guard-matches-a-spelling).
func buildCapabilitySurfaceRe(families []string) *regexp.Regexp {
	alt := strings.Join(families, "|")
	return regexp.MustCompile(`(^|[^[:alnum:]_./-])docket[[:space:]]+(` + alt + `)[[:space:]]+(--[a-z][a-z-]*|[a-z][a-z-]*)`)
}

// capabilityMatchCounts reports whether a `docket <fam> <third>` match counts:
// always in code (a fenced block or an inline backtick span); in prose only when
// third is a flag or a real catalog subcommand of fam. A leaf family has no
// subcommand entry, and indexing its nil inner map is a safe false.
func capabilityMatchCounts(inCode bool, subcommands map[string]map[string]bool, fam, third string) bool {
	return inCode || strings.HasPrefix(third, "--") || subcommands[fam][third]
}

// scanCapabilitySurface returns the non-exempt violations on one file and the
// per-spelling exemption hits it contributed. A match counts per
// capabilityMatchCounts; fence state follows the scanRawFencedMD idiom (a line
// whose trimmed text starts with three backticks toggles it and is not scanned),
// and a match is inside an inline code span when an odd number of backticks
// precede `docket` on its line. Of the counted matches, `docket capabilities ...`
// is the permitted bootstrap and is neither a violation nor an exemption; a
// spelling in capabilityExemptions is counted, not flagged; everything else is a
// violation.
func scanCapabilitySurface(re *regexp.Regexp, subcommands map[string]map[string]bool, rel, content string) (violations []string, exemptHits map[string]int) {
	exemptHits = map[string]int{}
	inFence := false
	for i, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		for _, m := range re.FindAllStringSubmatchIndex(line, -1) {
			// m[3] is the end of the left-boundary group, i.e. where `docket` starts.
			inCode := inFence || strings.Count(line[:m[3]], "`")%2 == 1
			fam, third := line[m[4]:m[5]], line[m[6]:m[7]]
			if !capabilityMatchCounts(inCode, subcommands, fam, third) {
				continue
			}
			if fam == "capabilities" {
				continue // the one permitted hard-coded bootstrap
			}
			spelling := "docket " + fam + " " + third
			if _, ok := capabilityExemptions[spelling]; ok {
				exemptHits[spelling]++
				continue
			}
			violations = append(violations, fmt.Sprintf("%s:%d: %s", rel, i+1, spelling))
		}
	}
	return violations, exemptHits
}

func TestCapabilitySurface(t *testing.T) {
	root := guardRoot(t)

	vocab := catalogVocabulary(t, root)
	if len(vocab.families) < 10 {
		t.Fatalf("vocabulary floor: derived only %d catalog families (expected >= 10) — the shape would be near-vacuous", len(vocab.families))
	}
	subTotal := 0
	for _, s := range vocab.subcommands {
		subTotal += len(s)
	}
	if subTotal < 40 {
		t.Fatalf("vocabulary floor: derived only %d catalog subcommands (expected >= 40) — the prose arm would count only flags", subTotal)
	}
	re := buildCapabilitySurfaceRe(vocab.families)

	corpus := capabilitySurfaceCorpus(t, root)
	if len(corpus) < 40 {
		t.Fatalf("population floor: capability-surface corpus collapsed to %d files (expected >= 40)", len(corpus))
	}

	// Change 0395 scope extension: the repo-root instruction files must be IN
	// the population, or the coverage this change added is silently gone (a
	// removed corpus case, or a broken CLAUDE.md alias, must redden here).
	inCorpus := map[string]bool{}
	for _, rel := range corpus {
		inCorpus[rel] = true
	}
	for _, want := range []string{"AGENTS.md", "CLAUDE.md"} {
		if !inCorpus[want] {
			t.Errorf("capability-surface corpus is missing the repo-root instruction file %s — the change-0395 scope extension regressed", want)
		}
	}

	var violations []string
	exemptTotals := map[string]int{}
	for _, rel := range corpus {
		v, e := scanCapabilitySurface(re, vocab.subcommands, rel, readMaintained(t, root, rel))
		violations = append(violations, v...)
		for k, n := range e {
			exemptTotals[k] += n
		}
	}

	if len(violations) != 0 {
		t.Errorf("%s\n%s", capabilitySurfaceRemedy, strings.Join(violations, "\n"))
	}

	// Exact per-spelling exemption counts: the pin is the laundering tripwire.
	// Any drift — a launderer adding a spelling into an agent-executed block, or a
	// remedy moved/removed — reddens here. Sorted for a deterministic report.
	spellings := make([]string, 0, len(capabilityExemptions))
	for s := range capabilityExemptions {
		spellings = append(spellings, s)
	}
	sort.Strings(spellings)
	for _, spelling := range spellings {
		want := capabilityExemptions[spelling]
		if got := exemptTotals[spelling]; got != want {
			t.Errorf("%s.\nThe human-typed remedy %q is pinned at %d occurrence(s); the surface now carries %d — a changed count means an argv spelling was added or moved, not that the pin is stale. Migrate the spelling; the pin exists to catch laundering, it is not a number to reconcile.",
				capabilitySurfaceRemedy, spelling, want, got)
		}
	}

	// Bootstrap-presence floor (marker-scoped-guard-needs-a-population-floor): the
	// convention's startup check must spell the one permitted bootstrap at least
	// once, or the allow-rule guards nothing.
	conv := readMaintained(t, root, "skills/docket-convention/SKILL.md")
	if !strings.Contains(conv, "docket capabilities --json") {
		t.Errorf("bootstrap-presence floor: docket-convention's startup check must spell `docket capabilities --json` at least once — the single permitted hard-coded bootstrap; without it the allow-rule and this whole guard are vacuous")
	}

	t.Run("non_vacuity", func(t *testing.T) {
		// The scanner fires on an executable invocation and stays silent on the
		// noun/prose forms the KNOWN IMPRECISION header carves out. Uses a synthetic
		// vocabulary so the shape and the counting rule, not the live catalog, are
		// under test. "status" and "export" deliberately have no subcommand entry:
		// they are leaf families, and a nil inner map must not panic.
		synth := buildCapabilitySurfaceRe([]string{"capabilities", "change", "gate", "memory", "repository", "status", "export"})
		synthSubs := map[string]map[string]bool{
			"change":     {"reconcile": true, "resume-halted": true, "create": true},
			"gate":       {"drive": true},
			"memory":     {"record": true, "update": true},
			"repository": {"migrate": true},
		}

		flags := []string{
			"run `docket status --json` before proceeding",  // leaf + flag
			"then `docket gate drive advance --run-dir $d`", // group + subcommand
			"execute docket change reconcile --repo-dir .",  // unfenced invocation
			"run docket memory record now",                  // prose, real subcommand
			"run docket status --json",                      // prose, flag
			"run docket change resume-halted --id 3",        // prose, hyphenated subcommand
			"use `docket memory record` here",               // inline code, real subcommand
			"use `docket change frob` here",                 // inline code, nonexistent subcommand
			"```bash\ndocket export spec 12\n```",           // fenced, leaf + plain argument
			"```\ndocket change frob\n```",                  // fenced, nonexistent subcommand
		}
		for _, s := range flags {
			if v, _ := scanCapabilitySurface(synth, synthSubs, "x.md", s); len(v) == 0 {
				t.Errorf("scanner missed an executable invocation: %q", s)
			}
		}

		quiet := []string{
			"the `docket gate` facade owns the run",         // bare GROUP noun in backticks
			"synced the docket metadata worktree",           // product-name English
			"drains the docket backlog into build-ready",    // product-name English
			"how docket tracks a change through its states", // product-name English
			"see dev/docket and the docket-status wrapper",  // boundary: path + hyphenated name
			"the docket memory index is rebuilt",            // prose, not a subcommand
			"a docket change record is written",             // prose, not a subcommand of change
			"see the docket status report",                  // prose, leaf family with no subcommands
			"the docket change records list",                // prose, near-miss of no real subcommand
			"run docket change frob",                        // prose, nonexistent subcommand (documented gap)
			"run docket export spec 12",                     // prose, leaf + plain argument (documented gap)
			"`x` then docket status report",                 // prose after a closed inline span
			"```\nls\n```\nthe docket memory index",         // prose after a closed fence
		}
		for _, s := range quiet {
			if v, _ := scanCapabilitySurface(synth, synthSubs, "x.md", s); len(v) != 0 {
				t.Errorf("scanner wrongly flagged a non-invocation %q: %v", s, v)
			}
		}

		// Mechanism pin (assert-pins-outcome-not-mechanism): the same words differ
		// only in code-vs-prose position, so the in-code arm alone decides.
		if v, _ := scanCapabilitySurface(synth, synthSubs, "x.md", "use `docket change frob` here"); len(v) != 1 || v[0] != "x.md:1: docket change frob" {
			t.Errorf("in-code nonexistent subcommand: want exactly [x.md:1: docket change frob], got %v", v)
		}
		if v, _ := scanCapabilitySurface(synth, synthSubs, "x.md", "use docket change frob here"); len(v) != 0 {
			t.Errorf("prose nonexistent subcommand: want no violation, got %v", v)
		}

		// The bootstrap is allowed; the human remedies are counted, not flagged.
		if v, _ := scanCapabilitySurface(synth, synthSubs, "x.md", "run `docket capabilities --json`"); len(v) != 0 {
			t.Errorf("scanner wrongly flagged the permitted bootstrap: %v", v)
		}
		if v, e := scanCapabilitySurface(synth, synthSubs, "x.md", "the human runs `docket repository migrate`"); len(v) != 0 || e["docket repository migrate"] != 1 {
			t.Errorf("exemption not counted as exempt: viol=%v hits=%v", v, e)
		}
	})
}
