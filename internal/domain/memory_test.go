package domain

import (
	"slices"
	"testing"
)

// memoryRec builds a memory with a promotion state and topics.
func memoryRec(slug string, promotion PromotionState, topics ...string) Memory {
	return NewMemory(MemorySpec{Slug: slug, Promotion: promotion, Topics: topics})
}

// memorySnapshot builds a snapshot with docket memory enabled or disabled.
func memorySnapshot(enabled bool, memories ...Memory) Snapshot {
	return NewSnapshot(SnapshotSpec{
		Policy:   RepositoryPolicy{MemoryEnabled: enabled},
		Memories: memories,
	})
}

// memorySlugs renders a catalog's findings as their slugs, in order.
func memorySlugs(c MemoryCatalog) []string {
	out := make([]string, 0, len(c.Memories))
	for _, l := range c.Memories {
		out = append(out, l.Slug())
	}
	return out
}

func TestMemoryCandidatesDisabledPolicy(t *testing.T) {
	s := memorySnapshot(false,
		memoryRec("a", PromotionRetained, "shell"),
		memoryRec("b", PromotionCandidate, "go"),
	)

	got := MemoryCandidates(s)

	if !got.Disabled {
		t.Fatalf("Disabled = false; want true with docket memory disabled")
	}
	if got.Memories != nil {
		t.Fatalf("Findings = %v; want nil when disabled", memorySlugs(got))
	}
	if filtered := FilterMemories(s, []string{"shell"}, nil); !filtered.Disabled || filtered.Memories != nil {
		t.Fatalf("FilterMemories = %+v; want disabled with no memories", filtered)
	}
}

func TestMemoryCandidatesExcludesPromoted(t *testing.T) {
	s := memorySnapshot(true,
		memoryRec("retained-one", PromotionRetained, "shell"),
		memoryRec("promoted-one", PromotionPromoted, "shell"),
		memoryRec("candidate-one", PromotionCandidate, "go"),
	)

	got := MemoryCandidates(s)

	if got.Disabled {
		t.Fatalf("Disabled = true; want false with docket memory enabled")
	}
	want := []string{"retained-one", "candidate-one"}
	if !slices.Equal(memorySlugs(got), want) {
		t.Fatalf("Findings = %v; want %v in authored order", memorySlugs(got), want)
	}
}

func TestFilterMemories(t *testing.T) {
	s := memorySnapshot(true,
		memoryRec("shell-pipe", PromotionRetained, "shell", "pipefail"),
		memoryRec("go-tests", PromotionCandidate, "go"),
		memoryRec("yaml-quoting", PromotionRetained, "yaml", "shell"),
		memoryRec("promoted-shell", PromotionPromoted, "shell"),
	)

	cases := []struct {
		name   string
		topics []string
		slugs  []string
		want   []string
	}{
		{"no filters returns the active catalog", nil, nil, []string{"shell-pipe", "go-tests", "yaml-quoting"}},
		{"by topic", []string{"shell"}, nil, []string{"shell-pipe", "yaml-quoting"}},
		{"topics OR within the dimension", []string{"go", "yaml"}, nil, []string{"go-tests", "yaml-quoting"}},
		{"by slug", nil, []string{"go-tests"}, []string{"go-tests"}},
		{"slugs OR within the dimension", nil, []string{"go-tests", "shell-pipe"}, []string{"shell-pipe", "go-tests"}},
		{"AND across dimensions", []string{"shell"}, []string{"yaml-quoting", "go-tests"}, []string{"yaml-quoting"}},
		{"promoted never matches", []string{"shell"}, []string{"promoted-shell"}, nil},
		{"unknown topic matches nothing", []string{"nope"}, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FilterMemories(s, tc.topics, tc.slugs)

			if got.Disabled {
				t.Fatalf("Disabled = true; want false")
			}
			if !slices.Equal(memorySlugs(got), tc.want) {
				t.Fatalf("Findings = %v; want %v", memorySlugs(got), tc.want)
			}
		})
	}
}

func TestFilterMemoriesMatchesTopicsExactly(t *testing.T) {
	s := memorySnapshot(true, memoryRec("one", PromotionRetained, "Shell"))

	if got := FilterMemories(s, []string{"shell"}, nil); len(got.Memories) != 0 {
		t.Fatalf("case-folded topic matched: %v", memorySlugs(got))
	}
}

func TestMemoryQueriesDoNotRetainOrAliasCallerState(t *testing.T) {
	s := memorySnapshot(true, memoryRec("one", PromotionRetained, "shell"))

	topics := []string{"shell"}
	slugs := []string{"one"}
	got := FilterMemories(s, topics, slugs)
	if len(got.Memories) != 1 {
		t.Fatalf("Findings = %v; want the single match", memorySlugs(got))
	}
	topics[0] = "mutated"
	slugs[0] = "mutated"
	if again := FilterMemories(s, []string{"shell"}, []string{"one"}); len(again.Memories) != 1 {
		t.Fatalf("filter inputs were retained: %v", memorySlugs(again))
	}

	got.Memories[0] = memoryRec("tamper", PromotionRetained)
	if fresh := MemoryCandidates(s); fresh.Memories[0].Slug() != "one" {
		t.Fatalf("catalog aliased stored state: %q", fresh.Memories[0].Slug())
	}
}
