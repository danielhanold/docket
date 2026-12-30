package repoguard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// memoryContract pins the prose of the docket memory reader and writer agents
// in one file: every present phrase must appear and every absent phrase must
// not. Matching is whitespace-collapsed and file-wide, so a hard-wrapped
// phrase still matches.
type memoryContract struct {
	file    string
	present []string
	absent  []string
}

// memoryContracts is the docket memory reader/writer wiring: the convention's
// best-effort rule, its skip posture, the agent layer, and the memory
// reference's harvest submission procedure. Writer and reader sites append
// their own rows.
var memoryContracts = []memoryContract{
	{file: "skills/docket-convention/SKILL.md",
		present: []string{
			"`skip` — best-effort",
			"`docket-memory-reader`",
			"`docket-memory-writer`",
			"Memory not written for #<id>: <reason>",
			"Memory not read: <reason>",
			"never a prompt, a wait beyond the child's own reply, a retry loop, a halt, a blocked marker, or a changed disposition",
			"neither agent is dispatched",
			"and the memory switch (`memory.enabled`)",
			"a results-artifact change completed through `change.complete` adds no memory",
			"Nothing else is harvested: any other outside close",
		},
		absent: []string{
			"never mints a change, issue, ADR, or memory automatically",
			"**Readers:** `docket-implement-next` at plan time and at review",
			"1. Load `memory/README.md` (the index) always",
			"never a prompt, a wait, a retry loop",
		}},
	{file: "skills/docket-convention/references/memory.md",
		present: []string{
			"## Harvest — submitting the writer's proposals",
			"`harvest-<id>-<slug>`",
			"for `stacked-merged`, the record's path from `status --records --json`",
			"each element is submitted on its own",
			"Dispatch the writer with that payload, then wait by the convention's *Waiting for a dispatched agent*",
			"nothing below starts before its final report has reached you",
			"the PR is the result's `pr_url`, never `pr:`",
		},
		absent: []string{
			"kills are not recorded",
		}},
	{file: "skills/docket-finalize-change/SKILL.md",
		present: []string{
			"dispatch `docket-memory-writer` with outcome `merged`",
			"never after `already-closed-out`",
			"Never for a `root-archived` result's `carried_ids`",
		}},
	{file: "skills/docket-new-change/SKILL.md",
		present: []string{
			"dispatch `docket-memory-writer` with outcome `merged`",
			"only when the disposition is `closed` and both `verified` and `pr_in_this_repository` are true",
			"dispatch `docket-memory-writer` with outcome `killed`",
			"returned `applied`",
		}},
	{file: "skills/docket-implement-next/references/edge-paths.md",
		present: []string{
			"dispatch `docket-memory-writer` with outcome `killed`",
			"returned `applied`",
		}},
	{file: "skills/docket-implement-next/SKILL.md",
		present: []string{
			"dispatch `docket-memory-reader` once",
			"the memory digest",
			"a resumed run that skipped this Step-4 reader dispatch dispatches `docket-memory-reader` once at review",
		},
		absent: []string{
			"a run that reaches review without a digest",
			"Re-read docket memory's index",
			"the `memory.enabled` value plus (when true)",
			"issue, ADR, or memory automatically",
		}},
	{file: "skills/docket-implement-next/references/results-artifact.md",
		present: []string{"the memory digest"},
		absent:  []string{"Re-read docket memory's index", "relevant memory hooks"}},
	{file: "agents/docket-plan-writer.md",
		present: []string{"the memory digest"},
		absent:  []string{"Selecting the relevant memories is your judgment", "docket memory's index, then the memory files"}},
	{file: "skills/docket-review/SKILL.md",
		present: []string{"the memory digest"},
		absent:  []string{"relevant memory hooks the controller pulled"}},
	{file: "cursor-rules/dispatch/docket-review-lean.md",
		absent: []string{"relevant memory hooks"}},
	{file: "cursor-rules/dispatch/docket-review-standard.md",
		absent: []string{"relevant memory hooks"}},
	{file: "cursor-rules/dispatch/docket-review-deep.md",
		absent: []string{"relevant memory hooks"}},
	{file: "cursor-rules/dispatch/docket-plan-writer.md",
		absent: []string{"memory index path"}},
	{file: "skills/docket-groom-next/SKILL.md",
		present: []string{"dispatch `docket-memory-reader` on the stub"},
		absent:  []string{"plus docket memory's index"}},
	{file: "skills/docket-auto-groom/SKILL.md",
		present: []string{"dispatch `docket-memory-reader` on the stub"},
		absent:  []string{"Read docket memory's index"}},
	{file: "skills/docket-brainstorm/SKILL.md",
		present: []string{"the memory digest"},
		absent:  []string{"drawn from docket memory's index"}},
	{file: "agents/docket-brainstorm-consultant.md",
		present: []string{"the memory digest"},
		absent:  []string{"drawn from docket memory's index"}},
	{file: "cursor-rules/dispatch/docket-brainstorm-consultant.md",
		present: []string{"the memory digest"},
		absent:  []string{"drawn from docket memory's index"}},
	{file: "docs/concepts/memory.md",
		present: []string{
			"a small writer agent, `docket-memory-writer`, proposes memories when a change merges through finalize, is killed by a docket workflow, or is closed as done outside docket on a merge docket verified in this repository, and docket records them",
			"any other outside close, a hand-merged PR, a kill typed at the shell, or a results-artifact change completed with `docket change complete`",
		},
		absent: []string{"Nothing writes a memory automatically", "nothing writes one for you", "A change closed without a docket workflow"}},
	{file: "docs/guide/remembering-why.md",
		present: []string{
			"a small writer agent, `docket-memory-writer`, proposes memories when a change merges through finalize, is killed by a docket workflow, or is closed as done outside docket on a merge docket verified in this repository, and docket records them",
			"`docket-memory-reader`",
			"neither memory agent runs",
			"any other outside close, a hand-merged PR, a kill typed at the shell, or a results-artifact change completed with `docket change complete`",
		},
		absent: []string{"Memories are never written for you when a change closes out"}},
	{file: "docs/reference/skills-and-agents.md",
		present: []string{"**docket-memory-reader**", "**docket-memory-writer**", "nineteen agent files"},
		absent:  []string{"seventeen"}},
	{file: "docs/reference/harness/validation.md",
		present: []string{"`docket-memory-reader`", "`docket-memory-writer`"},
		absent:  []string{"all 17 wrappers", "The three deliberate exceptions"}},
	{file: "docs/reference/glossary.md",
		present: []string{
			"neither memory agent is dispatched, so nothing reads or writes docket memory",
			"**`skip`** (the memory reader and writer)",
			"through `docket-memory-reader`",
			"`docket-memory-writer` proposes memories",
		},
		absent: []string{
			"readers perform zero docket memory reads", "17 agents per harness",
			"lessons from past builds, curated by a human",
			"Readers are implement-next (at plan and review time)",
		}},
	{file: "docs/comparison/ai-native-sdlc-playbook.md",
		present: []string{"`docket-memory-writer`", "`docket-memory-reader`"},
		absent:  []string{"harvest and index are human curation today", "Harvest and index deferred"}},
	{file: "docs/guide/capturing-work.md",
		absent: []string{"curated by a human"}},
	{file: "docs/concepts/two-branches.md",
		absent: []string{"curated by a human"}},
	{file: "docs/concepts/memory.md",
		absent: []string{"curated by a human"}},
}

// memoryContractViolations returns one message per missing present phrase and
// per found absent phrase in body, comparing whitespace-collapsed text.
func memoryContractViolations(c memoryContract, body string) []string {
	flat := collapseWS(body)
	var out []string
	for _, p := range c.present {
		if !strings.Contains(flat, collapseWS(p)) {
			out = append(out, c.file+": missing required phrase "+quoteQ(p))
		}
	}
	for _, a := range c.absent {
		if strings.Contains(flat, collapseWS(a)) {
			out = append(out, c.file+": contains forbidden phrase "+quoteQ(a))
		}
	}
	return out
}

// TestMemoryAgentContracts checks every memoryContracts row. An unreadable
// file fails closed (readRepoFile is fatal), and a population floor keeps the
// table from silently shrinking.
func TestMemoryAgentContracts(t *testing.T) {
	t.Run("non_vacuity", func(t *testing.T) {
		c := memoryContract{file: "synthetic",
			present: []string{"must be here", "split across lines"},
			absent:  []string{"must not be here"}}
		if v := memoryContractViolations(c, "must be here; split across\n   lines"); len(v) != 0 {
			t.Fatalf("a present phrase split by a newline must still match; got %v", v)
		}
		if v := memoryContractViolations(c, "split across lines only"); len(v) != 1 || !strings.Contains(v[0], "missing") {
			t.Fatalf("a missing present phrase must be detected; got %v", v)
		}
		if v := memoryContractViolations(c, "must be here, split across lines, must not\nbe here"); len(v) != 1 || !strings.Contains(v[0], "forbidden") {
			t.Fatalf("a present forbidden phrase must be detected; got %v", v)
		}
	})

	const floor = 50
	checks := 0
	for _, c := range memoryContracts {
		body := readRepoFile(t, c.file)
		checks += len(c.present) + len(c.absent)
		for _, v := range memoryContractViolations(c, body) {
			t.Error(v)
		}
	}
	if checks < floor {
		t.Fatalf("memoryContracts ran %d checks, below the floor of %d", checks, floor)
	}
}

// memoryDefinitionTree is the convention's skill tree: it defines the memory
// agents and the best-effort rule, so it names them without being a dispatch
// site and is excluded from site discovery.
const memoryDefinitionTree = "skills/docket-convention/"

// memoryDispatchSites maps every skill file that dispatches a docket memory
// agent to the agent kind it dispatches ("writer" or "reader").
var memoryDispatchSites = map[string]string{
	"skills/docket-finalize-change/SKILL.md":                "writer",
	"skills/docket-new-change/SKILL.md":                     "writer",
	"skills/docket-implement-next/references/edge-paths.md": "writer",
	"skills/docket-implement-next/SKILL.md":                 "reader",
	"skills/docket-groom-next/SKILL.md":                     "reader",
	"skills/docket-auto-groom/SKILL.md":                     "reader",
}

// memorySiteRe recognizes a dispatch of a docket memory agent within one
// whitespace-collapsed blank-line block.
var memorySiteRe = regexp.MustCompile("(?i)\\bdispatch\\w*\\b[^.]{0,80}`docket-memory-(reader|writer)`")

// memorySitePointer is the clause every dispatch site must carry.
const memorySitePointer = "under the convention's *Docket memory* best-effort rule"

// TestMemoryAgentDispatchSites derives the memory dispatch sites from every
// skill file rather than a hand list: each discovered site block must carry
// the shared best-effort pointer, and the discovered file -> kind map must
// equal memoryDispatchSites in both directions.
func TestMemoryAgentDispatchSites(t *testing.T) {
	root, err := Root()
	if err != nil {
		t.Fatalf("resolving repo root: %v", err)
	}
	found := map[string]string{}
	sites := 0
	err = filepath.WalkDir(filepath.Join(root, "skills"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, memoryDefinitionTree) {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, block := range regexp.MustCompile(`\n[ \t]*\n`).Split(string(b), -1) {
			flat := collapseWS(block)
			m := memorySiteRe.FindStringSubmatch(flat)
			if m == nil {
				continue
			}
			sites++
			kind := strings.ToLower(m[1])
			if prev, ok := found[rel]; ok && prev != kind {
				t.Errorf("%s: dispatches both %s and %s", rel, prev, kind)
			}
			found[rel] = kind
			if !strings.Contains(flat, memorySitePointer) {
				t.Errorf("%s: memory %s dispatch site lacks the pointer %q: %s", rel, kind, memorySitePointer, flat)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking skills: %v", err)
	}
	var keys []string
	for k := range memoryDispatchSites {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if got, ok := found[k]; !ok {
			t.Errorf("%s: expected memory %s dispatch site not discovered", k, memoryDispatchSites[k])
		} else if got != memoryDispatchSites[k] {
			t.Errorf("%s: discovered a memory %s dispatch, expected %s", k, got, memoryDispatchSites[k])
		}
	}
	for k, v := range found {
		if _, ok := memoryDispatchSites[k]; !ok {
			t.Errorf("%s: unexpected memory %s dispatch site (add it to memoryDispatchSites)", k, v)
		}
	}
	if sites < len(memoryDispatchSites) {
		t.Fatalf("discovered %d memory dispatch sites, below the floor of %d", sites, len(memoryDispatchSites))
	}
}
