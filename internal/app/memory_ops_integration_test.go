//go:build integration

package app

// Real-git proof that the memory index rides in the same commit as the memory
// record and survives the engine's verify-delta rule ("a declared path is not
// an actual change"); run by tests/test_go_integration_app_recordops.sh
// (prefix ^TestIntegrationRecordOps).

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// TestIntegrationRecordOpsMemoryIndexRidesTheCommit drives record, then a
// war-story-only update, then a hook update through the real engine: the first
// write creates the index, the index-invisible edit commits the record alone,
// and the index-visible edit commits both.
func TestIntegrationRecordOpsMemoryIndexRidesTheCommit(t *testing.T) {
	requireRealGit(t)
	repo := newWorkingRepo(t, map[string]string{
		"docs/changes/active/0003-three.md": fixtureChange(3, "three"),
	})
	node := planningDepsFor(t, repo.invocation)
	rec := memoryPath("a-lesson")

	assertCommit := func(t *testing.T, step string, res MemoryResult, want []string) {
		t.Helper()
		if res.Result != ResultApplied {
			t.Fatalf("%s = %q (findings %v, failure %v), want applied", step, res.Result, res.Findings, res.Failure)
		}
		got := originCommitPaths(t, repo.origin, res.Revision)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s committed paths = %v, want %v", step, got, want)
		}
	}

	res := MemoryRecordOp(context.Background(), node.deps, node.dir, validMemoryRecordRequest())
	assertCommit(t, "record into a store with no index", res, []string{rec, memoryIndexTestPath})
	index, ok := originFile(t, repo.origin, "docket", memoryIndexTestPath)
	if !ok || !strings.Contains(index, "- [a-lesson](a-lesson.md) — when the widget spins, check the bearing · also: git\n") {
		t.Fatalf("published memory index lacks the new row:\n%s", index)
	}

	warStory := MemoryUpdateRequest{
		Path: rec, Revision: blobRevisionAt(t, repo.origin, "docket", rec),
		Sections: []SectionEditRequest{{Heading: "## War story", Intent: "replace", Markdown: "A longer war story.\n"}},
	}
	res = MemoryUpdate(context.Background(), node.deps, node.dir, warStory)
	assertCommit(t, "war-story-only update", res, []string{rec})

	hook := MemoryUpdateRequest{Path: rec, Revision: blobRevisionAt(t, repo.origin, "docket", rec), Hook: "a revised hook"}
	res = MemoryUpdate(context.Background(), node.deps, node.dir, hook)
	assertCommit(t, "hook update", res, []string{rec, memoryIndexTestPath})
	if index, _ := originFile(t, repo.origin, "docket", memoryIndexTestPath); !strings.Contains(index, "- [a-lesson](a-lesson.md) — a revised hook · also: git\n") {
		t.Errorf("published memory index does not follow the hook edit:\n%s", index)
	}
}
