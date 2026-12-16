package repoguard

import (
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
			"never a prompt, a wait, a retry loop, a halt, a blocked marker, or a changed disposition",
			"neither agent is dispatched",
			"and the memory switch (`memory.enabled`)",
		},
		absent: []string{
			"never mints a change, issue, ADR, or memory automatically",
			"**Readers:** `docket-implement-next` at plan time and at review",
			"1. Load `memory/README.md` (the index) always",
		}},
	{file: "skills/docket-convention/references/memory.md",
		present: []string{
			"## Harvest — submitting the writer's proposals",
			"`harvest-<id>-<slug>`",
			"for `stacked-merged`, the record's path from `status --records --json`",
			"each element is submitted on its own",
		},
		absent: []string{
			"kills are not recorded",
		}},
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

	const floor = 16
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
