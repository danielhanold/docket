package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/repository"
)

// --- fixtures -------------------------------------------------------------

// memoryBlob builds an active (retained) memory record from real bytes.
func memoryBlob(slug string) StatusBlob {
	fm := fmt.Sprintf("---\nslug: %s\ntitle: Lesson %s\nhook: 'when %s appears do the thing'\npromotion_state: retained\n---\n\nBody of %s.\n",
		slug, slug, slug, slug)
	return StatusBlob{
		Kind:     repository.KindMemory,
		Location: repository.LocationLedger,
		Path:     "docs/changes/memory/" + slug + ".md",
		Revision: "bloblearn-" + slug,
		Data:     []byte(fm),
	}
}

// liveParentBlob builds an in-progress (claimed) change record carrying a
// recorded feature branch — the live stack parent the facts-backed effective
// base resolver consults (domain rule 4: a live parent resolves to its
// recorded branch only when that branch is present in facts).
func liveParentBlob(id int, slug, branch string) StatusBlob {
	fm := fmt.Sprintf("---\nid: %d\nslug: %s\ntitle: Change %d\nstatus: 'in-progress'\npriority: medium\ntype: feat\ncreated: 2026-01-02\nbranch: '%s'\nclaimed_at: '2026-01-03T00:00:00Z'\nreconciled: true\n---\n\nBody of %d.\n",
		id, slug, id, branch, id)
	return StatusBlob{
		Kind:     repository.KindChange,
		Location: repository.LocationActive,
		Path:     fmt.Sprintf("docs/changes/active/%04d-%s.md", id, slug),
		Revision: fmt.Sprintf("blobchange%04d", id),
		Data:     []byte(fm),
	}
}

// contextDeps wraps a fake reader as the read-only deps the operation consumes.
func contextDeps(fake *fakeReader) PlanningDeps {
	return PlanningDeps{Reader: fake, Clock: testClock()}
}

// --- tests ----------------------------------------------------------------

// TestContextImplementationSelectsByPolicy: with no --id the bundle's change is
// SelectQueue's first build-ready candidate; every fact is exact, and the
// change/spec source bytes are byte-identical to the corpus fixtures.
func TestContextImplementationSelectsByPolicy(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-alpha.md"
	specBytes := []byte("# Spec Alpha\n\nAuthoritative design body.\n")
	corpus := []StatusBlob{
		changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n"),
		changeBlob(12, "beta", "fix", "low", ""), // no spec: needs-grooming, not build-ready
	}
	fake := &fakeReader{
		pin:    pin,
		corpus: corpus,
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "specblob-alpha", Data: specBytes},
		},
	}

	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
	if got.Result != ResultApplied {
		t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
	}
	if got.Context == nil {
		t.Fatal("applied result carried no bundle")
	}
	b := got.Context

	if b.Change.Summary == nil || b.Change.Summary.ID != 11 {
		t.Fatalf("selected change = %+v, want id 11", b.Change.Summary)
	}
	if !bytes.Equal(b.Change.Source, corpus[0].Data) {
		t.Errorf("change source bytes not byte-identical:\n got %q\nwant %q", b.Change.Source, corpus[0].Data)
	}
	if b.Change.Revision != corpus[0].Revision {
		t.Errorf("change revision = %q, want %q", b.Change.Revision, corpus[0].Revision)
	}
	if b.Change.Path != corpus[0].Path {
		t.Errorf("change path = %q, want %q", b.Change.Path, corpus[0].Path)
	}
	if !bytes.Equal(b.Spec.Source, specBytes) {
		t.Errorf("spec source bytes not byte-identical:\n got %q\nwant %q", b.Spec.Source, specBytes)
	}
	if b.Spec.Revision != "specblob-alpha" || b.Spec.Path != specPath {
		t.Errorf("spec entity = %+v", b.Spec)
	}
	if b.MetadataCommit != pin.MetadataRevision {
		t.Errorf("metadata commit = %q, want %q", b.MetadataCommit, pin.MetadataRevision)
	}
	if b.MetadataRef != "docket" {
		t.Errorf("metadata ref = %q, want docket", b.MetadataRef)
	}
	if b.Readiness != string(domain.ReadyBuildReady) {
		t.Errorf("readiness = %q, want build-ready", b.Readiness)
	}
	if !b.ClaimEligible || b.ClaimRefusal != "" {
		t.Errorf("claim eligibility = %v / %q, want eligible", b.ClaimEligible, b.ClaimRefusal)
	}
	if b.EffectiveBase.Kind != string(domain.BaseResolved) || b.EffectiveBase.Branch != "main" {
		t.Errorf("effective base = %+v, want resolved/main", b.EffectiveBase)
	}
	if b.Workflow.IntegrationBranch != "main" ||
		b.Workflow.Remote != "origin" || b.Workflow.FeatureBranch != "feat/alpha" {
		t.Errorf("workflow = %+v", b.Workflow)
	}
	// Nil collections normalized to empty slices, never null.
	buf, _ := json.Marshal(got)
	if strings.Contains(string(buf), "null") {
		t.Errorf("null leaked into protocol document: %s", buf)
	}
}

// TestContextImplementationWorkflowExposesBuildPolicy proves the implementation
// context reports the BUILD role's own gate policy (build_gate/build_test_command
// from eff.Build.*) and no longer carries a bare generic test_command key. The
// discriminating fixture sets divergent build/finalize commands, so a workflow
// reading the wrong pair cannot pass (change 0374 Touch point 3).
func TestContextImplementationWorkflowExposesBuildPolicy(t *testing.T) {
	pin := docketPin(t)
	pin.Config.Effective.Build.Gate.Value = "local"
	pin.Config.Effective.Build.TestCommand.Value = "go test ./build-only"
	pin.Config.Effective.Finalize.TestCommand.Value = "make finalize-only"

	specPath := "docs/changes/specs/spec-alpha.md"
	corpus := []StatusBlob{
		changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n"),
	}
	fake := &fakeReader{
		pin:    pin,
		corpus: corpus,
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "sa", Data: []byte("spec a\n")},
		},
	}

	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
	}
	w := got.Context.Workflow
	if w.BuildGate != "local" {
		t.Errorf("workflow.BuildGate = %q, want local", w.BuildGate)
	}
	if w.BuildTestCommand != "go test ./build-only" {
		t.Errorf("workflow.BuildTestCommand = %q; the workflow must expose build.test_command, not finalize's", w.BuildTestCommand)
	}
	// The generic test_command key is retired: the workflow block carries the
	// ownership-named build_gate/build_test_command keys and no bare test_command.
	wire, _ := json.Marshal(w)
	if !bytes.Contains(wire, []byte(`"build_gate"`)) || !bytes.Contains(wire, []byte(`"build_test_command"`)) {
		t.Errorf("workflow JSON must carry build_gate/build_test_command: %s", wire)
	}
	if bytes.Contains(wire, []byte(`"test_command"`)) {
		t.Errorf("workflow JSON must not carry a bare test_command key: %s", wire)
	}
}

// TestContextImplementationExplicitID: an explicit id is returned even when it
// is not first in the selection queue (attributed-retry support).
func TestContextImplementationExplicitID(t *testing.T) {
	pin := docketPin(t)
	specA := "docs/changes/specs/spec-a.md"
	specB := "docs/changes/specs/spec-b.md"
	corpus := []StatusBlob{
		changeBlob(11, "alpha", "feat", "high", "spec: "+specA+"\n"), // ranks first (high)
		changeBlob(12, "beta", "fix", "low", "spec: "+specB+"\n"),    // ranks second (low)
	}
	fake := &fakeReader{
		pin:    pin,
		corpus: corpus,
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specA: {Found: true, Revision: "sa", Data: []byte("spec a\n")},
			sourceMetadata + "|" + specB: {Found: true, Revision: "sb", Data: []byte("spec b\n")},
		},
	}

	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 12})
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
	}
	if got.Context.Change.Summary.ID != 12 {
		t.Errorf("explicit id ignored: got change %d, want 12", got.Context.Change.Summary.ID)
	}
}

// TestContextImplementationFeatureBranchHonorsMintPrefix proves the pre-claim
// context previews the branch the imminent claim will MINT through the single
// constructor — honoring branch_prefix over the change type, never a hardcoded
// feat/<slug>. The context runs before the claim, so no branch is recorded yet;
// the previewed name must equal exactly what claim would stamp.
func TestContextImplementationFeatureBranchHonorsMintPrefix(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-hot.md"
	corpus := []StatusBlob{
		// type fix, with a branch_prefix override of hotfix: the mint is hotfix/<slug>.
		changeBlob(11, "urgent", "fix", "high", "branch_prefix: hotfix\nspec: "+specPath+"\n"),
	}
	fake := &fakeReader{
		pin:    pin,
		corpus: corpus,
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "sh", Data: []byte("hot\n")},
		},
	}

	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
	}
	if got.Context.Workflow.FeatureBranch != "hotfix/urgent" {
		t.Errorf("FeatureBranch = %q, want the minted hotfix/urgent (branch_prefix honored over feat and over the fix type)", got.Context.Workflow.FeatureBranch)
	}
}

// TestContextImplementationRevisionConsistency: every fact derives from one
// pinned snapshot — PinContext is called exactly once.
func TestContextImplementationRevisionConsistency(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-a.md"
	fake := &fakeReader{
		pin:    pin,
		corpus: []StatusBlob{changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n")},
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "sa", Data: []byte("spec a\n")},
		},
	}
	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
	if got.Result != ResultApplied {
		t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
	}
	if fake.pinCount != 1 {
		t.Errorf("PinContext called %d times, want exactly 1", fake.pinCount)
	}
}

// TestContextImplementationTypedAbsence: each absence/refusal is a typed closed
// outcome that fabricates no bundle.
func TestContextImplementationTypedAbsence(t *testing.T) {
	pin := docketPin(t)
	specA := "docs/changes/specs/spec-a.md"

	cases := []struct {
		name       string
		corpus     []StatusBlob
		artifacts  map[string]StatusArtifact
		req        ImplementationContextRequest
		wantResult Result
		wantReason string
	}{
		{
			name:       "no candidate",
			corpus:     []StatusBlob{changeBlob(1, "a", "feat", "high", "")}, // no spec => not build-ready
			req:        ImplementationContextRequest{},
			wantResult: ResultNoOp,
			wantReason: ReasonContextNoCandidate,
		},
		{
			name:       "unknown id",
			corpus:     []StatusBlob{changeBlob(1, "a", "feat", "high", "spec: "+specA+"\n")},
			artifacts:  map[string]StatusArtifact{sourceMetadata + "|" + specA: {Found: true, Data: []byte("x")}},
			req:        ImplementationContextRequest{ID: 999},
			wantResult: ResultInvalidInput,
			wantReason: ReasonContextUnknownChange,
		},
		{
			name: "duplicate id",
			corpus: []StatusBlob{
				changeBlob(13, "dup-one", "feat", "high", "spec: "+specA+"\n"),
				changeBlob(13, "dup-two", "feat", "high", "spec: "+specA+"\n"),
			},
			req:        ImplementationContextRequest{ID: 13},
			wantResult: ResultInvalidState,
			wantReason: ReasonContextAmbiguousID,
		},
		{
			name:       "missing spec file",
			corpus:     []StatusBlob{changeBlob(14, "needs-spec", "feat", "high", "spec: "+specA+"\n")},
			artifacts:  map[string]StatusArtifact{}, // spec link present but file absent
			req:        ImplementationContextRequest{ID: 14},
			wantResult: ResultInvalidState,
			wantReason: ReasonContextMissingArtifact,
		},
		{
			name:       "not ready",
			corpus:     []StatusBlob{changeBlob(15, "no-design", "feat", "high", "")}, // no spec
			req:        ImplementationContextRequest{ID: 15},
			wantResult: ResultInvalidState,
			wantReason: "not-ready-" + string(domain.ReadyNeedsGrooming),
		},
		{
			name: "unresolved effective base",
			corpus: []StatusBlob{
				changeBlob(20, "parent", "feat", "high", "spec: "+specA+"\n"),
				changeBlob(21, "child", "feat", "high", "spec: "+specA+"\nstacked_on: 20\n"),
			},
			artifacts:  map[string]StatusArtifact{sourceMetadata + "|" + specA: {Found: true, Data: []byte("x")}},
			req:        ImplementationContextRequest{ID: 21},
			wantResult: ResultInvalidState,
			wantReason: "not-ready-" + string(domain.ReadyStackBaseUnresolved),
		},
		{
			name:       "in-progress is never auto-selected",
			corpus:     []StatusBlob{inProgressContextBlob("branch: 'hotfix/alpha'\n", "")},
			artifacts:  map[string]StatusArtifact{sourceMetadata + "|" + specA: {Found: true, Data: []byte("x")}},
			req:        ImplementationContextRequest{},
			wantResult: ResultNoOp,
			wantReason: ReasonContextNoCandidate,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeReader{pin: pin, corpus: tc.corpus, artifactData: tc.artifacts}
			got := ContextImplementation(context.Background(), contextDeps(fake), "", tc.req)
			if got.Result != tc.wantResult {
				t.Errorf("result = %q, want %q (reason %q)", got.Result, tc.wantResult, got.Reason)
			}
			if got.Reason != tc.wantReason {
				t.Errorf("reason = %q, want %q", got.Reason, tc.wantReason)
			}
			if got.Context != nil {
				t.Errorf("typed absence fabricated a bundle: %+v", got.Context)
			}
		})
	}
}

// TestContextImplementationMemoryCapability: disabled => an explicit warning
// and no entries; enabled => the index entries are present.
func TestContextImplementationMemoryCapability(t *testing.T) {
	specPath := "docs/changes/specs/spec-a.md"
	art := map[string]StatusArtifact{sourceMetadata + "|" + specPath: {Found: true, Data: []byte("spec\n")}}
	newCorpus := func() []StatusBlob {
		return []StatusBlob{
			changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n"),
			memoryBlob("some-lesson"),
		}
	}

	t.Run("disabled", func(t *testing.T) {
		fake := &fakeReader{pin: memoryDisabledPin(), corpus: newCorpus(), artifactData: art}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
		if got.Result != ResultApplied || got.Context == nil {
			t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
		}
		if len(got.Context.Memories) != 0 {
			t.Errorf("memories listed while docket memory disabled: %+v", got.Context.Memories)
		}
		const wantWarning = "docket memory is disabled in policy; no memory index entries are surfaced"
		if len(got.Context.Warnings) != 1 || got.Context.Warnings[0] != wantWarning {
			t.Errorf("warnings = %q, want exactly [%q]", got.Context.Warnings, wantWarning)
		}
		raw, err := json.Marshal(got.Context)
		if err != nil {
			t.Fatalf("marshal context: %v", err)
		}
		if !strings.Contains(string(raw), `"memories":[]`) || strings.Contains(string(raw), `"learnings"`) {
			t.Errorf("context JSON must carry an empty memories key and no learnings key: %s", raw)
		}
	})

	t.Run("enabled", func(t *testing.T) {
		fake := &fakeReader{pin: docketPin(t), corpus: newCorpus(), artifactData: art}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
		if got.Result != ResultApplied || got.Context == nil {
			t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
		}
		if len(got.Context.Memories) == 0 {
			t.Fatalf("no memory entries surfaced while enabled")
		}
		if got.Context.Memories[0].Slug != "some-lesson" {
			t.Errorf("memory entry = %+v, want slug some-lesson", got.Context.Memories[0])
		}
		if warnsAboutMemory(got.Context.Warnings) {
			t.Errorf("docket memory warning present while enabled: %+v", got.Context.Warnings)
		}
	})
}

func warnsAboutMemory(warnings []string) bool {
	for _, w := range warnings {
		if strings.Contains(strings.ToLower(w), "memory") {
			return true
		}
	}
	return false
}

// TestContextImplementationDoesNotEchoAuthoredBody: the protocol JSON carries
// the source bytes (redaction constraint applies to logs/human text), but
// HumanText never includes an authored document body.
func TestContextImplementationDoesNotEchoAuthoredBody(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-a.md"
	marker := "SECRET_AUTHORED_BODY_MARKER"
	specBytes := []byte("# spec\n\n" + marker + "\n")
	corpus := []StatusBlob{changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n")}
	fake := &fakeReader{
		pin:    pin,
		corpus: corpus,
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "sa", Data: specBytes},
		},
	}
	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
	}

	if strings.Contains(got.HumanText(), marker) {
		t.Errorf("HumanText echoed an authored body: %q", got.HumanText())
	}
	// The JSON document does carry the bytes (base64-encoded []byte).
	buf, _ := json.Marshal(got)
	if !strings.Contains(string(buf), base64.StdEncoding.EncodeToString(specBytes)) {
		t.Errorf("protocol JSON did not carry the spec source bytes")
	}
}

// TestContextImplementationReportsHalt proves the bundle surfaces the durable
// halt checkpoints — a build-ready change carrying a historical "## Run halted"
// section (a prior aborted run) reports Halt.RunHalted so the implementer knows a
// run was halted rather than re-dispatching blind.
func TestContextImplementationReportsHalt(t *testing.T) {
	pin := docketPin(t)
	specA := "docs/changes/specs/spec-a.md"
	src := "---\nid: 11\nslug: alpha\ntitle: Alpha\nstatus: proposed\npriority: high\ntype: feat\ncreated: 2026-01-02\nspec: " + specA +
		"\n---\n\nBody.\n\n## Run halted\n\n### 2026-08-14\n\nPrior run paused.\n"
	corpus := []StatusBlob{{
		Kind: repository.KindChange, Location: repository.LocationActive,
		Path: "docs/changes/active/0011-alpha.md", Revision: "v11", Data: []byte(src),
	}}
	fake := &fakeReader{
		pin: pin, corpus: corpus,
		artifactData: map[string]StatusArtifact{sourceMetadata + "|" + specA: {Found: true, Revision: "sa", Data: []byte("spec a\n")}},
	}
	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 11})
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
	}
	if !got.Context.Halt.RunHalted {
		t.Errorf("bundle did not surface the durable run-halted checkpoint: %+v", got.Context.Halt)
	}
}

// TestContextImplementationStackedLiveParentUsesRemoteFacts: a proposed,
// designed child stacked on a live parent whose recorded branch IS in the
// reader's facts gets an applied bundle — build-ready, claim-eligible, and an
// effective base resolved to the parent's recorded branch — through BOTH
// automatic selection and explicit-id inspection. The reader is asked for
// exactly the deterministic probe set (stackBranches for selection,
// stackBranchesFor for an explicit id — equal here), once, with the original pin.
func TestContextImplementationStackedLiveParentUsesRemoteFacts(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-child.md"
	corpus := []StatusBlob{
		liveParentBlob(20, "parent", "feat/parent"),
		changeBlob(21, "child", "feat", "high", "spec: "+specPath+"\nstacked_on: 20\n"),
	}
	for name, req := range map[string]ImplementationContextRequest{
		"automatic-selection": {},
		"explicit-id":         {ID: 21},
	} {
		t.Run(name, func(t *testing.T) {
			fake := &fakeReader{
				pin:    pin,
				corpus: corpus,
				facts:  domain.NewBranchFacts(map[string]bool{"feat/parent": true}),
				artifactData: map[string]StatusArtifact{
					sourceMetadata + "|" + specPath: {Found: true, Revision: "sc", Data: []byte("spec child\n")},
				},
			}
			got := ContextImplementation(context.Background(), contextDeps(fake), "", req)
			if got.Result != ResultApplied || got.Context == nil {
				t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
			}
			b := got.Context
			if b.Change.Summary == nil || b.Change.Summary.ID != 21 {
				t.Fatalf("selected change = %+v, want the stacked child 21", b.Change.Summary)
			}
			if b.Readiness != string(domain.ReadyBuildReady) {
				t.Errorf("readiness = %q, want build-ready", b.Readiness)
			}
			if !b.ClaimEligible || b.ClaimRefusal != "" {
				t.Errorf("claim eligibility = %v / %q, want eligible", b.ClaimEligible, b.ClaimRefusal)
			}
			if b.EffectiveBase.Kind != string(domain.BaseResolved) || b.EffectiveBase.Branch != "feat/parent" {
				t.Errorf("effective base = %+v, want resolved/feat/parent (the parent's recorded branch, not the integration branch)", b.EffectiveBase)
			}
			// The reader was asked exactly once, for the deterministic
			// probe set, with the original pin threaded.
			if len(fake.branchAsks) != 1 {
				t.Fatalf("BranchFacts called %d times, want exactly 1 (asks: %v)", len(fake.branchAsks), fake.branchAsks)
			}
			if want := []string{"feat/parent"}; !reflect.DeepEqual(fake.branchAsks[0], want) {
				t.Errorf("BranchFacts asked for %v, want %v", fake.branchAsks[0], want)
			}
			for i, seen := range fake.seenPins {
				if !reflect.DeepEqual(seen, pin) {
					t.Errorf("post-pin call %d threaded a different pin", i)
				}
			}
		})
	}
}

// TestContextImplementationStackedParentBranchAbsent: the SAME stacked child
// with the parent branch absent from the returned facts remains refused —
// an empty fact set is a valid "branch does not exist" answer, and docket
// must not claim a child from an invented fallback base. Explicit id refuses
// as not-ready-stack-base-unresolved; automatic selection skips it entirely.
func TestContextImplementationStackedParentBranchAbsent(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-child.md"
	corpus := []StatusBlob{
		liveParentBlob(20, "parent", "feat/parent"),
		changeBlob(21, "child", "feat", "high", "spec: "+specPath+"\nstacked_on: 20\n"),
	}
	art := map[string]StatusArtifact{
		sourceMetadata + "|" + specPath: {Found: true, Revision: "sc", Data: []byte("spec child\n")},
	}

	t.Run("explicit-id", func(t *testing.T) {
		fake := &fakeReader{pin: pin, corpus: corpus, facts: domain.NewBranchFacts(nil), artifactData: art}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 21})
		if got.Result != ResultInvalidState || got.Reason != "not-ready-"+string(domain.ReadyStackBaseUnresolved) {
			t.Errorf("result=%q reason=%q, want invalid-state/not-ready-stack-base-unresolved", got.Result, got.Reason)
		}
		if got.Context != nil {
			t.Errorf("refusal fabricated a bundle: %+v", got.Context)
		}
	})

	t.Run("automatic-selection", func(t *testing.T) {
		fake := &fakeReader{pin: pin, corpus: corpus, facts: domain.NewBranchFacts(nil), artifactData: art}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
		if got.Result != ResultNoOp || got.Reason != ReasonContextNoCandidate {
			t.Errorf("result=%q reason=%q, want no-op/no-candidate (the unresolved child must not be selected)", got.Result, got.Reason)
		}
	})
}

// TestContextImplementationBranchFactsFailure: a failed facts lookup is a
// typed operation failure through classifyStatusError, never an empty fact
// set — an observation failure must not be misreported as proven branch
// absence (learning probe-error-is-not-clean-absence). No partial bundle.
func TestContextImplementationBranchFactsFailure(t *testing.T) {
	pin := docketPin(t)
	specPath := "docs/changes/specs/spec-child.md"
	fake := &fakeReader{
		pin: pin,
		corpus: []StatusBlob{
			changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n"),
		},
		factsErr: fmt.Errorf("git ls-remote: connection reset: %w", ErrStatusExternal),
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "sa", Data: []byte("spec a\n")},
		},
	}
	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
	if got.Result != ResultExternalFailed || got.Reason != ReasonStatusExternal {
		t.Errorf("result=%q reason=%q, want external-failed/external-failed", got.Result, got.Reason)
	}
	if got.Context != nil {
		t.Errorf("failed facts read fabricated a bundle: %+v", got.Context)
	}
}

// TestImplementationContextAutoSelectionSurvivesMalformedStackBranch (change
// 0454, spec Testing 4): automatic selection shares the whole-corpus branch
// probe with status. A change whose recorded branch: is not a valid git branch
// name must not fail selection external-failed: the probe never asks for the
// malformed names (poisoned), their stacked children read
// stack-base-unresolved and are skipped, and the top healthy build-ready
// change is selected.
func TestImplementationContextAutoSelectionSurvivesMalformedStackBranch(t *testing.T) {
	pin := docketPin(t)
	inner := &fakeReader{pin: pin, corpus: malformedStackCorpus(t), facts: domain.NewBranchFacts(map[string]bool{"feat/ok": true}), artifactData: stackFixtureSpecArtifacts()}
	reader := poisoned(inner, "feat/a..parent", "feat/a:b", "feat/a:c")
	got := ContextImplementation(context.Background(), PlanningDeps{Reader: reader, Clock: testClock()}, "", ImplementationContextRequest{})
	if got.Result == ResultExternalFailed {
		t.Fatalf("automatic selection over a malformed stack branch failed external-failed (%s: %s)", got.Reason, got.Message)
	}
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q message=%q, want applied with a bundle", got.Result, got.Reason, got.Message)
	}
	// The top healthy build-ready change is 0006 (stacked on the present,
	// well-formed feat/ok). The malformed parents' children 0003/0004 rank
	// ahead of it by id, so selecting 0006 proves they were skipped as
	// stack-base-unresolved rather than failing the read.
	if s := got.Context.Change.Summary; s == nil || s.ID != 6 {
		t.Fatalf("selected change = %+v, want 0006 (the top healthy build-ready change)", s)
	}
	for _, ask := range reader.asks {
		for _, b := range ask {
			if b == "feat/a..parent" || b == "feat/a:b" || b == "feat/a:c" {
				t.Errorf("branch probe asked for malformed name %q", b)
			}
		}
	}
}

// TestContextImplementationReportsDeliverable: the selected change's summary
// carries its deliverable — stored value, "pr" when absent, raw text when unknown.
func TestContextImplementationReportsDeliverable(t *testing.T) {
	spec := "docs/changes/specs/spec-d.md"
	for _, c := range []struct{ extra, want string }{
		{"deliverable: results-artifact\n", "results-artifact"},
		{"", "pr"},
		{"deliverable: research\n", "research"},
	} {
		t.Run(c.want, func(t *testing.T) {
			fake := &fakeReader{
				pin:    docketPin(t),
				corpus: []StatusBlob{changeBlob(61, "delta", "feat", "high", "spec: "+spec+"\n"+c.extra)},
				artifactData: map[string]StatusArtifact{
					sourceMetadata + "|" + spec: {Found: true, Revision: "sd", Data: []byte("spec d\n")},
				},
			}
			got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 61})
			if got.Result != ResultApplied || got.Context == nil {
				t.Fatalf("result=%q reason=%q", got.Result, got.Reason)
			}
			if d := got.Context.Change.Summary.Deliverable; d != c.want {
				t.Errorf("summary deliverable = %q, want %q", d, c.want)
			}
		})
	}
}

// TestContextImplementationSkipsHeldChange: with no id, selection passes over a
// held change even when it ranks first, and a corpus whose only candidate is
// held yields no candidate.
func TestContextImplementationSkipsHeldChange(t *testing.T) {
	specA := "docs/changes/specs/spec-a.md"
	specB := "docs/changes/specs/spec-b.md"
	held := changeBlob(11, "alpha", "feat", "high", "spec: "+specA+"\nhold: true\n")
	open := changeBlob(12, "beta", "fix", "low", "spec: "+specB+"\n")
	artifacts := map[string]StatusArtifact{
		sourceMetadata + "|" + specA: {Found: true, Revision: "sa", Data: []byte("spec a\n")},
		sourceMetadata + "|" + specB: {Found: true, Revision: "sb", Data: []byte("spec b\n")},
	}

	t.Run("unheld sibling selected", func(t *testing.T) {
		fake := &fakeReader{pin: docketPin(t), corpus: []StatusBlob{held, open}, artifactData: artifacts}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
		if got.Result != ResultApplied || got.Context == nil {
			t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
		}
		if id := got.Context.Change.Summary.ID; id != 12 {
			t.Errorf("selected change %d, want 12 (11 is held)", id)
		}
	})
	t.Run("only held change", func(t *testing.T) {
		fake := &fakeReader{pin: docketPin(t), corpus: []StatusBlob{held}, artifactData: artifacts}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{})
		if got.Result != ResultNoOp || got.Reason != ReasonContextNoCandidate {
			t.Errorf("result=%q reason=%q, want no-op/%q", got.Result, got.Reason, ReasonContextNoCandidate)
		}
	})
}

// TestContextImplementationExplicitIDBuildsHeldChange: a hold is selection-only,
// so naming the held change returns its bundle, claim-eligible.
func TestContextImplementationExplicitIDBuildsHeldChange(t *testing.T) {
	spec := "docs/changes/specs/spec-a.md"
	fake := &fakeReader{
		pin:    docketPin(t),
		corpus: []StatusBlob{changeBlob(11, "alpha", "feat", "high", "spec: "+spec+"\nhold: true\n")},
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + spec: {Found: true, Revision: "sa", Data: []byte("spec a\n")},
		},
	}
	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 11})
	if got.Result != ResultApplied || got.Context == nil {
		t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
	}
	if got.Context.Readiness != string(domain.ReadyOnHold) || !got.Context.ClaimEligible {
		t.Errorf("readiness=%q claim_eligible=%v, want on-hold/true", got.Context.Readiness, got.Context.ClaimEligible)
	}
}

// inProgressContextBlob builds the run's own claimed (in-progress) change 0011
// "alpha" with a spec at docs/changes/specs/spec-a.md. branchLine carries the
// recorded branch: line (or "" for a malformed record without one); tail is
// appended after the body (e.g. a "## Run halted" section).
func inProgressContextBlob(branchLine, tail string) StatusBlob {
	src := "---\nid: 11\nslug: alpha\ntitle: Alpha\nstatus: 'in-progress'\npriority: high\ntype: feat\ncreated: 2026-01-02\nspec: docs/changes/specs/spec-a.md\n" +
		branchLine + "claimed_at: '2026-01-03T00:00:00Z'\nreconciled: true\n---\n\nBody.\n" + tail
	return StatusBlob{
		Kind: repository.KindChange, Location: repository.LocationActive,
		Path: "docs/changes/active/0011-alpha.md", Revision: "v11", Data: []byte(src),
	}
}

// TestContextImplementationServesInProgressChange: an explicit id naming the
// run's own in-progress change (a resume, or a post-claim re-read) is served
// read-only — an applied bundle that reports claim_eligible: false with the
// not-proposed refusal, the current record revision, and the RECORDED feature
// branch rather than a fresh mint (change 0360).
func TestContextImplementationServesInProgressChange(t *testing.T) {
	specA := "docs/changes/specs/spec-a.md"
	artifacts := map[string]StatusArtifact{sourceMetadata + "|" + specA: {Found: true, Revision: "sa", Data: []byte("spec a\n")}}
	run := func(t *testing.T, blob StatusBlob) ImplementationContextResult {
		t.Helper()
		fake := &fakeReader{pin: docketPin(t), corpus: []StatusBlob{blob}, artifactData: artifacts}
		got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 11})
		if got.Result != ResultApplied || got.Context == nil {
			t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
		}
		return got
	}

	got := run(t, inProgressContextBlob("branch: 'hotfix/alpha'\n", ""))
	c := got.Context
	if c.ClaimEligible {
		t.Error("ClaimEligible = true, want false for an already-claimed change")
	}
	if want := "not-ready-" + string(domain.ReadyNotProposed); c.ClaimRefusal != want {
		t.Errorf("ClaimRefusal = %q, want %q", c.ClaimRefusal, want)
	}
	if c.Readiness != string(domain.ReadyNotProposed) {
		t.Errorf("Readiness = %q, want %q", c.Readiness, domain.ReadyNotProposed)
	}
	if c.Change.Revision != "v11" {
		t.Errorf("Change.Revision = %q, want v11", c.Change.Revision)
	}
	if c.Change.Summary == nil || c.Change.Summary.Status != "in-progress" {
		t.Errorf("Change.Summary = %+v, want status in-progress", c.Change.Summary)
	}
	if c.Workflow.FeatureBranch != "hotfix/alpha" {
		t.Errorf("FeatureBranch = %q, want the recorded hotfix/alpha (not the mint feat/alpha)", c.Workflow.FeatureBranch)
	}
	if c.Halt.RunHalted {
		t.Error("Halt.RunHalted = true on a record with no run-halted section")
	}

	t.Run("run halted marker is readable", func(t *testing.T) {
		got := run(t, inProgressContextBlob("branch: 'hotfix/alpha'\n", "\n## Run halted\n\n### 2026-08-14\n\nPaused.\n"))
		if !got.Context.Halt.RunHalted {
			t.Errorf("Halt.RunHalted = false, want true: %+v", got.Context.Halt)
		}
	})
	t.Run("no recorded branch falls back to mint", func(t *testing.T) {
		got := run(t, inProgressContextBlob("", ""))
		if got.Context.Workflow.FeatureBranch != "feat/alpha" {
			t.Errorf("FeatureBranch = %q, want the minted feat/alpha", got.Context.Workflow.FeatureBranch)
		}
	})
}

// TestContextImplementationRefusesOtherNonProposedStatuses: serving an explicit
// id read-only is confined to in-progress; every other non-proposed status
// refuses exactly as before — no bundle, not-ready-not-proposed.
func TestContextImplementationRefusesOtherNonProposedStatuses(t *testing.T) {
	specA := "docs/changes/specs/spec-a.md"
	artifacts := map[string]StatusArtifact{sourceMetadata + "|" + specA: {Found: true, Data: []byte("x")}}
	record := func(id int, slug, status, extra string, loc repository.RecordLocation, path string) StatusBlob {
		src := fmt.Sprintf("---\nid: %d\nslug: %s\ntitle: Change %d\nstatus: '%s'\npriority: high\ntype: feat\ncreated: 2026-01-02\nspec: %s\n%s---\n\nBody.\n",
			id, slug, id, status, specA, extra)
		return StatusBlob{Kind: repository.KindChange, Location: loc, Path: path, Revision: fmt.Sprintf("v%d", id), Data: []byte(src)}
	}
	active := func(id int, slug string) string { return fmt.Sprintf("docs/changes/active/%04d-%s.md", id, slug) }
	archived := func(id int, slug string) string {
		return fmt.Sprintf("docs/changes/archive/2026-01-05-%04d-%s.md", id, slug)
	}
	cases := []struct {
		name string
		id   int
		blob StatusBlob
	}{
		{"blocked", 31, record(31, "blk", "blocked", "blocked_by: 'x'\n", repository.LocationActive, active(31, "blk"))},
		{"deferred", 32, record(32, "dfr", "deferred", "", repository.LocationActive, active(32, "dfr"))},
		{"implemented", 33, record(33, "imp", "implemented",
			"branch: 'feat/imp'\nclaimed_at: '2026-01-03T00:00:00Z'\nreconciled: true\nplan: docs/superpowers/plans/p.md\npr: 'https://example.com/pull/1'\n",
			repository.LocationActive, active(33, "imp"))},
		{"done", 34, record(34, "dn", "done", "", repository.LocationArchive, archived(34, "dn"))},
		{"killed", 35, record(35, "kld", "killed", "", repository.LocationArchive, archived(35, "kld"))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeReader{pin: docketPin(t), corpus: []StatusBlob{tc.blob}, artifactData: artifacts}
			got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: tc.id})
			if got.Result != ResultInvalidState {
				t.Errorf("result = %q, want %q (reason %q)", got.Result, ResultInvalidState, got.Reason)
			}
			if got.Reason != "not-ready-not-proposed" {
				t.Errorf("reason = %q, want not-ready-not-proposed", got.Reason)
			}
			if got.Context != nil {
				t.Errorf("refusal fabricated a bundle: %+v", got.Context)
			}
		})
	}
}

// ticketContext returns the bundle for change 11 carrying the given extra
// frontmatter, failing the test unless the operation applied.
func ticketContext(t *testing.T, extra string) *ImplementationContext {
	t.Helper()
	specPath := "docs/changes/specs/spec-alpha.md"
	fake := &fakeReader{
		pin:    docketPin(t),
		corpus: []StatusBlob{changeBlob(11, "alpha", "feat", "high", "spec: "+specPath+"\n"+extra)},
		artifactData: map[string]StatusArtifact{
			sourceMetadata + "|" + specPath: {Found: true, Revision: "specblob-alpha", Data: []byte("# Spec Alpha\n")},
		},
	}
	got := ContextImplementation(context.Background(), contextDeps(fake), "", ImplementationContextRequest{ID: 11})
	if got.Result != ResultApplied || got.Context == nil || got.Context.Change.Summary == nil {
		t.Fatalf("result=%q reason=%q message=%q", got.Result, got.Reason, got.Message)
	}
	return got.Context
}

// TestContextImplementationCarriesTicket: a change with a valid ticket link
// carries all three stored values in its summary, under the "ticket" JSON key.
func TestContextImplementationCarriesTicket(t *testing.T) {
	b := ticketContext(t, "ticket_provider: jira\nticket_id: CLOUD-123\nticket_url: 'https://tickets.example.com/browse/CLOUD-123'\n")
	want := &ContextTicket{Provider: "jira", ID: "CLOUD-123", URL: "https://tickets.example.com/browse/CLOUD-123"}
	if !reflect.DeepEqual(b.Change.Summary.Ticket, want) {
		t.Fatalf("summary ticket = %+v, want %+v", b.Change.Summary.Ticket, want)
	}
	raw, err := json.Marshal(b.Change.Summary)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"ticket":{"provider":"jira","id":"CLOUD-123","url":"https://tickets.example.com/browse/CLOUD-123"}`) {
		t.Errorf("summary JSON lacks the ticket object: %s", raw)
	}
}

// TestContextImplementationOmitsInvalidTicket: a partial set, an invalid
// complete set, and no ticket fields at all each leave the summary's ticket
// nil, and the JSON carries no "ticket" key.
func TestContextImplementationOmitsInvalidTicket(t *testing.T) {
	cases := map[string]string{
		"partial":     "ticket_provider: jira\nticket_id: CLOUD-123\n",
		"invalid-url": "ticket_provider: jira\nticket_id: CLOUD-123\nticket_url: 'javascript:x'\n",
		"absent":      "",
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			b := ticketContext(t, extra)
			if b.Change.Summary.Ticket != nil {
				t.Errorf("summary ticket = %+v, want nil", b.Change.Summary.Ticket)
			}
			raw, err := json.Marshal(b.Change.Summary)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if strings.Contains(string(raw), `"ticket"`) {
				t.Errorf("summary JSON carries a ticket key: %s", raw)
			}
		})
	}
}
