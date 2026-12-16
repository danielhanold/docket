package app

import (
	"testing"

	"github.com/danielhanold/docket/internal/domain"
)

// summaryMemory is a memory fixture carrying only what summarize reads: a slug
// and a promotion state.
func summaryMemory(slug string, state domain.PromotionState) domain.Memory {
	return domain.NewMemory(domain.MemorySpec{Slug: slug, Promotion: state, Path: "docs/changes/memory/" + slug + ".md"})
}

func summaryMemories() []domain.Memory {
	return []domain.Memory{
		summaryMemory("retained-one", domain.PromotionRetained),
		summaryMemory("candidate-one", domain.PromotionCandidate),
		summaryMemory("candidate-two", domain.PromotionCandidate),
		summaryMemory("promoted-one", domain.PromotionPromoted),
		summaryMemory("unknown-one", domain.PromotionState("bogus")),
	}
}

// TestSummarizePromotionPendingCountsCandidatesOnly: only candidate memories
// count as awaiting promotion; retained, promoted, and unknown states do not,
// while every memory still counts toward Memories.
func TestSummarizePromotionPendingCountsCandidatesOnly(t *testing.T) {
	snap := domain.NewSnapshot(domain.SnapshotSpec{
		Policy:   domain.RepositoryPolicy{MemoryEnabled: true},
		Memories: summaryMemories(),
	})
	got := summarize(snap, nil, nil, nil)
	if got.PromotionPending != 2 {
		t.Errorf("PromotionPending = %d, want 2", got.PromotionPending)
	}
	if got.Memories != 5 {
		t.Errorf("Memories = %d, want 5", got.Memories)
	}
	if !got.MemoryEnabled {
		t.Errorf("MemoryEnabled = false, want true")
	}
}

// TestSummarizeMemoryOff: with docket memory off the summary says so and
// counts nothing as awaiting promotion.
func TestSummarizeMemoryOff(t *testing.T) {
	snap := domain.NewSnapshot(domain.SnapshotSpec{
		Policy: domain.RepositoryPolicy{MemoryEnabled: false},
	})
	got := summarize(snap, nil, nil, nil)
	if got.MemoryEnabled {
		t.Errorf("MemoryEnabled = true, want false")
	}
	if got.PromotionPending != 0 {
		t.Errorf("PromotionPending = %d, want 0", got.PromotionPending)
	}
}

// TestSummarizePendingIsNotHealth: pending promotions are visibility only —
// they never become a finding or move the health counts.
func TestSummarizePendingIsNotHealth(t *testing.T) {
	snap := domain.NewSnapshot(domain.SnapshotSpec{
		Policy:   domain.RepositoryPolicy{MemoryEnabled: true},
		Memories: summaryMemories(),
	})
	findings := []StatusFinding{}
	got := summarize(snap, nil, nil, findings)
	if got.ErrorFindings != 0 || got.WarningFindings != 0 {
		t.Errorf("health counts = %d errors, %d warnings; want 0, 0", got.ErrorFindings, got.WarningFindings)
	}
	if len(findings) != 0 {
		t.Errorf("findings grew to %d", len(findings))
	}
}
