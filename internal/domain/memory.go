package domain

import "slices"

// MemoryCatalog is the result of a memory-consumption query. Disabled is
// the explicit "docket memory is off in policy" answer: it is never inferred from
// an empty Memories slice, so a caller can tell "off" from "none matched".
type MemoryCatalog struct {
	Disabled bool
	Memories []Memory // active = retained + candidate; promoted excluded
}

// MemoryCandidates returns the active catalog in authored record order.
// Promoted memories stay readable historical records but are not active, so
// they never appear here. With memory consumption disabled in policy the
// result is the explicit disabled catalog with no memories at all.
func MemoryCandidates(s Snapshot) MemoryCatalog {
	return FilterMemories(s, nil, nil)
}

// FilterMemories returns the active catalog narrowed by explicit topic and
// slug inputs: OR within a dimension, AND across the two when both are
// supplied, and no filtering at all when both are empty. Matching is exact —
// the domain does not judge semantic relevance, which stays with the calling
// skill. The inputs are never retained, and the returned slice is fresh.
func FilterMemories(s Snapshot, topics []string, slugs []string) MemoryCatalog {
	if !s.Policy().MemoryEnabled {
		return MemoryCatalog{Disabled: true}
	}
	var out []Memory
	for _, l := range s.Memories() {
		if l.Promotion() == PromotionPromoted {
			continue
		}
		if len(topics) > 0 && !slices.ContainsFunc(l.Topics(), func(t string) bool {
			return slices.Contains(topics, t)
		}) {
			continue
		}
		if len(slugs) > 0 && !slices.Contains(slugs, l.Slug()) {
			continue
		}
		out = append(out, l)
	}
	return MemoryCatalog{Memories: out}
}
