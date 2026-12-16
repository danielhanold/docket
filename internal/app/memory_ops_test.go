package app

import (
	"context"
	"github.com/danielhanold/docket/internal/config"
	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/repository/transaction"
	"strings"
	"testing"
)

// --- fixtures --------------------------------------------------------------

// memoryDisabledPin builds a pin whose resolved configuration has docket memory
// disabled (every other leaf as planningTestConfig).
func memoryDisabledPin() StatusPin {
	eff := planningTestConfig([]string{})
	eff.Memory.Enabled.Value = false
	return StatusPin{
		DefaultBranch: "main",
		Config:        config.Snapshot{Effective: eff},
		Layout:        testSharedLayout(),
	}
}

// memoryPath is the canonical memory-dir record path for a slug.
func memoryPath(slug string) string {
	return "docs/changes/memory/" + slug + ".md"
}

// fixtureMemory renders a canonical memory carrying an unknown
// frontmatter field and an unknown authored body section so source-preservation
// is observable through an update.
func fixtureMemory(slug string) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("slug: " + slug + "\n")
	b.WriteString("hook: 'the original hook'\n")
	b.WriteString("topics: ['shell']\n")
	b.WriteString("changes: [3]\n")
	b.WriteString("created: 2026-08-01\n")
	b.WriteString("updated: 2026-08-01\n")
	b.WriteString("promotion_state: retained\n")
	b.WriteString("promoted_to:\n")
	b.WriteString("custom_field: 'unknown survives'\n")
	b.WriteString("---\n\n")
	b.WriteString("## Apply\n\nDo the thing.\n\n")
	b.WriteString("## War story\n\nIt broke once.\n\n")
	b.WriteString("## Custom notes\n\nUnknown section survives.\n")
	return b.String()
}

func validMemoryRecordRequest() MemoryRecordRequest {
	return MemoryRecordRequest{
		RequestID: "learn-00000001",
		Slug:      "a-lesson",
		Hook:      "when the widget spins, check the bearing",
		Topics:    []string{"shell", "git"},
		Changes:   []int{3},
		Apply:     "Check the bearing first.\n",
		WarStory:  "We spent a day on it.\n",
	}
}

func validMemoryUpdateRequest() MemoryUpdateRequest {
	return MemoryUpdateRequest{
		Path:     memoryPath("a-lesson"),
		Revision: blobV,
		Hook:     "a revised hook",
		Topics:   []string{"shell", "portability"},
		Changes:  []int{3, 4},
		Sections: []SectionEditRequest{
			{Heading: "## War story", Intent: "replace", Markdown: "A longer war story.\n"},
		},
	}
}

// --- request-shape validation (no engine call) -----------------------------

func TestMemoryRecordRejectsBadShapeWithoutEngineCall(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*MemoryRecordRequest)
		code string
	}{
		{"short request id", func(r *MemoryRecordRequest) { r.RequestID = "short" }, "invalid-request_id"},
		{"invalid slug", func(r *MemoryRecordRequest) { r.Slug = "Bad Slug" }, "invalid-slug"},
		{"empty hook", func(r *MemoryRecordRequest) { r.Hook = "  " }, "empty-hook"},
		{"empty apply", func(r *MemoryRecordRequest) { r.Apply = "" }, "empty-apply"},
		{"empty war story", func(r *MemoryRecordRequest) { r.WarStory = "" }, "empty-war_story"},
		{"duplicate change", func(r *MemoryRecordRequest) { r.Changes = []int{3, 3} }, "duplicate-changes"},
		{"blank topic", func(r *MemoryRecordRequest) { r.Topics = []string{"ok", "  "} }, "invalid-topics"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := validMemoryRecordRequest()
			c.mut(&req)
			engine := &recordingEngine{}
			reader := &fakeChangeReader{pin: mainModePin([]string{})}
			deps := PlanningDeps{Engine: engine, Reader: reader, Clock: testClock()}

			res := MemoryRecordOp(context.Background(), deps, "", req)

			if res.Result != ResultInvalidInput {
				t.Fatalf("result = %q, want invalid-input", res.Result)
			}
			if len(engine.calls) != 0 {
				t.Errorf("engine called %d times on a shape failure, want 0", len(engine.calls))
			}
			if !hasFindingCode(res.Findings, c.code) {
				t.Errorf("missing finding %q; got %v", c.code, res.Findings)
			}
		})
	}
}

func TestMemoryUpdateRejectsBadShapeWithoutEngineCall(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*MemoryUpdateRequest)
		code string
	}{
		{"empty path", func(r *MemoryUpdateRequest) { r.Path = "" }, "empty-path"},
		{"empty revision", func(r *MemoryUpdateRequest) { r.Revision = "" }, "empty-revision"},
		{"unknown heading", func(r *MemoryUpdateRequest) {
			r.Sections = []SectionEditRequest{{Heading: "## Why", Intent: "replace", Markdown: "x"}}
		}, "invalid-section-heading"},
		{"duplicate change", func(r *MemoryUpdateRequest) { r.Changes = []int{4, 4} }, "duplicate-changes"},
		{"blank topic", func(r *MemoryUpdateRequest) { r.Topics = []string{"  "} }, "invalid-topics"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := validMemoryUpdateRequest()
			c.mut(&req)
			engine := &recordingEngine{}
			reader := &fakeChangeReader{pin: mainModePin([]string{})}
			deps := PlanningDeps{Engine: engine, Reader: reader, Clock: testClock()}

			res := MemoryUpdate(context.Background(), deps, "", req)

			if res.Result != ResultInvalidInput {
				t.Fatalf("result = %q, want invalid-input", res.Result)
			}
			if len(engine.calls) != 0 {
				t.Errorf("engine called %d times on a shape failure, want 0", len(engine.calls))
			}
			if !hasFindingCode(res.Findings, c.code) {
				t.Errorf("missing finding %q; got %v", c.code, res.Findings)
			}
		})
	}
}

// --- memory-disabled preflight check ---------------------------------------

func TestMemoryRecordRefusesWhenMemoryDisabled(t *testing.T) {
	engine := &recordingEngine{}
	reader := &fakeChangeReader{pin: memoryDisabledPin()}
	deps := PlanningDeps{Engine: engine, Reader: reader, Clock: testClock()}

	res := MemoryRecordOp(context.Background(), deps, "", validMemoryRecordRequest())

	if res.Result != ResultUnsupportedConfig {
		t.Fatalf("result = %q, want unsupported-config", res.Result)
	}
	if len(engine.calls) != 0 {
		t.Errorf("engine called despite memory disabled")
	}
	if !hasFindingCode(res.Findings, ReasonMemoryDisabled) {
		t.Errorf("missing %q finding; got %v", ReasonMemoryDisabled, res.Findings)
	}
	assertMemoryDisabledRefusal(t, res)
}

// assertMemoryDisabledRefusal pins the exact wire reason and message of the
// memory-disabled preflight refusal.
func assertMemoryDisabledRefusal(t *testing.T, res MemoryResult) {
	t.Helper()
	const wantMsg = "memory.enabled is not true; memory record/update are unsupported in this configuration"
	if ReasonMemoryDisabled != "memory-disabled" {
		t.Errorf("ReasonMemoryDisabled = %q, want memory-disabled", ReasonMemoryDisabled)
	}
	for _, f := range res.Findings {
		if f.Code == "memory-disabled" {
			if f.Message != wantMsg {
				t.Errorf("refusal message = %q, want %q", f.Message, wantMsg)
			}
			return
		}
	}
	t.Errorf("no memory-disabled finding; got %v", res.Findings)
}

// domainFindingMessage returns the detail message of the first finding with code.
func domainFindingMessage(findings []domain.Finding, code string) string {
	for _, f := range findings {
		if f.Code == code {
			return f.Detail["message"]
		}
	}
	return ""
}

func TestMemoryOperationIDs(t *testing.T) {
	if OperationMemoryRecord != "memory.record" || OperationMemoryUpdate != "memory.update" {
		t.Errorf("operation ids = %q, %q; want memory.record, memory.update", OperationMemoryRecord, OperationMemoryUpdate)
	}
}

func TestMemoryUpdateRefusesWhenMemoryDisabled(t *testing.T) {
	engine := &recordingEngine{}
	reader := &fakeChangeReader{pin: memoryDisabledPin()}
	deps := PlanningDeps{Engine: engine, Reader: reader, Clock: testClock()}

	res := MemoryUpdate(context.Background(), deps, "", validMemoryUpdateRequest())

	if res.Result != ResultUnsupportedConfig {
		t.Fatalf("result = %q, want unsupported-config", res.Result)
	}
	if len(engine.calls) != 0 {
		t.Errorf("engine called despite memory disabled")
	}
	assertMemoryDisabledRefusal(t, res)
}

// --- outcome mapping (engine reached; Discover over a real temp repo) -------

// --- record plan closure ---------------------------------------------------

func baseMemoryRecordOp() memoryRecordOp {
	return memoryRecordOp{
		req:       validMemoryRecordRequest(),
		clock:     testClock(),
		memoryDir: "docs/changes/memory",
	}
}

func memoryRecordPlanFor(t *testing.T, files map[string]string, op memoryRecordOp) (transaction.MutationPlan, transaction.OperationResult) {
	t.Helper()
	op.eff = planningTestConfig([]string{})
	tree := newFakeTree(files)
	loader := newPlanningLoader(op.eff)
	before, err := loader.Load(context.Background(), tree)
	if err != nil {
		t.Fatalf("loader.Load: %v", err)
	}
	if before.Report.HasErrors() {
		t.Fatalf("before-state has errors: %v", before.Report.Findings())
	}
	plan, opRes, err := op.Plan(context.Background(), transaction.AttemptState{
		Base: tree.Revision(), State: before, Tree: tree,
	})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	return plan, opRes
}

func TestMemoryRecordPlanFileSetExcludesIndex(t *testing.T) {
	files := map[string]string{
		"docs/changes/active/0003-three.md": fixtureChange(3, "three"),
		// A pre-existing index and a sibling memory must be left untouched.
		"docs/changes/memory/README.md": "# ledger\n",
		"docs/changes/memory/other.md":  fixtureMemory("other"),
	}
	plan, opRes := memoryRecordPlanFor(t, files, baseMemoryRecordOp())
	if opRes.Refused {
		t.Fatalf("unexpected refusal: %v", opRes.Findings)
	}
	// The plan touches EXACTLY the new memory record — never the index.
	assertPlanPaths(t, plan, map[string]transaction.MutationKind{
		memoryPath("a-lesson"): transaction.MutationCreate,
	})
	if plan.CommitSubject != "memory a-lesson recorded" {
		t.Errorf("commit subject = %q, want %q", plan.CommitSubject, "memory a-lesson recorded")
	}
}

func TestMemoryRecordPlanCanonicalContent(t *testing.T) {
	files := map[string]string{
		"docs/changes/active/0003-three.md": fixtureChange(3, "three"),
	}
	plan, _ := memoryRecordPlanFor(t, files, baseMemoryRecordOp())
	rec := planFileBytes(t, plan, memoryPath("a-lesson"))
	for _, want := range []string{
		"slug: 'a-lesson'",
		"hook: 'when the widget spins, check the bearing'",
		"promotion_state: 'retained'",
		"created: '2026-08-16'",
		"updated: '2026-08-16'",
		"## Apply\n\nCheck the bearing first.",
		"## War story\n\nWe spent a day on it.",
	} {
		if !strings.Contains(rec, want) {
			t.Errorf("record missing %q:\n%s", want, rec)
		}
	}
}

func TestMemoryRecordPlanRefusesDuplicateSlug(t *testing.T) {
	files := map[string]string{
		"docs/changes/memory/a-lesson.md": fixtureMemory("a-lesson"),
	}
	plan, opRes := memoryRecordPlanFor(t, files, baseMemoryRecordOp())
	if !opRes.Refused {
		t.Fatalf("duplicate slug was not refused")
	}
	if len(plan.Files) != 0 {
		t.Errorf("refused plan still carries files: %v", plan.Files)
	}
	if !hasDomainFindingCode(opRes.Findings, "duplicate-slug") {
		t.Errorf("missing duplicate-slug finding: %v", opRes.Findings)
	}
	if got, want := domainFindingMessage(opRes.Findings, "duplicate-slug"), `a memory with slug "a-lesson" already exists`; got != want {
		t.Errorf("duplicate-slug message = %q, want %q", got, want)
	}
}

// --- update plan closure ---------------------------------------------------

func baseMemoryUpdateOp(req MemoryUpdateRequest) memoryUpdateOp {
	return memoryUpdateOp{
		req:   req,
		eff:   planningTestConfig([]string{}),
		clock: testClock(),
	}
}

func memoryUpdatePlanFor(t *testing.T, files map[string]string, op memoryUpdateOp) (transaction.MutationPlan, transaction.OperationResult) {
	t.Helper()
	tree := newFakeTree(files)
	loader := newPlanningLoader(op.eff)
	before, err := loader.Load(context.Background(), tree)
	if err != nil {
		t.Fatalf("loader.Load: %v", err)
	}
	if before.Report.HasErrors() {
		t.Fatalf("before-state has errors: %v", before.Report.Findings())
	}
	plan, opRes, err := op.Plan(context.Background(), transaction.AttemptState{
		Base: tree.Revision(), State: before, Tree: tree,
	})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	return plan, opRes
}

func TestMemoryUpdatePlanFileSetAndPreservation(t *testing.T) {
	files := map[string]string{
		memoryPath("a-lesson"):          fixtureMemory("a-lesson"),
		"docs/changes/memory/README.md": "# ledger\n",
	}
	plan, opRes := memoryUpdatePlanFor(t, files, baseMemoryUpdateOp(validMemoryUpdateRequest()))
	if opRes.Refused {
		t.Fatalf("unexpected refusal: %v", opRes.Findings)
	}
	// The plan touches EXACTLY the memory record — never the index.
	assertPlanPaths(t, plan, map[string]transaction.MutationKind{
		memoryPath("a-lesson"): transaction.MutationReplace,
	})

	if plan.CommitSubject != "memory a-lesson updated" {
		t.Errorf("commit subject = %q, want %q", plan.CommitSubject, "memory a-lesson updated")
	}

	rec := planFileBytes(t, plan, memoryPath("a-lesson"))
	if !strings.Contains(rec, "hook: 'a revised hook'") {
		t.Errorf("hook not updated:\n%s", rec)
	}
	if !strings.Contains(rec, "## War story\n\nA longer war story.\n") {
		t.Errorf("war story section not replaced:\n%s", rec)
	}
	if !strings.Contains(rec, "updated: '2026-08-16'") {
		t.Errorf("updated not stamped from the clock:\n%s", rec)
	}
	// Identity, created, promotion, unknown field, and unknown section survive.
	for _, want := range []string{
		"created: 2026-08-01",
		"promotion_state: retained",
		"custom_field: 'unknown survives'",
		"## Custom notes\n\nUnknown section survives.\n",
	} {
		if !strings.Contains(rec, want) {
			t.Errorf("expected preserved bytes %q missing:\n%s", want, rec)
		}
	}
}

func TestMemoryUpdatePlanNoOpWhenNothingChanges(t *testing.T) {
	files := map[string]string{
		memoryPath("a-lesson"): fixtureMemory("a-lesson"),
	}
	// A request that re-sends the record's exact current hook/topics/changes and
	// makes no section change: the planned bytes equal the source, so the plan is
	// empty (the engine's no-op) and `updated` is NOT bumped.
	req := MemoryUpdateRequest{
		Path:     memoryPath("a-lesson"),
		Revision: blobV,
		Hook:     "the original hook",
		Topics:   []string{"shell"},
		Changes:  []int{3},
	}
	plan, opRes := memoryUpdatePlanFor(t, files, baseMemoryUpdateOp(req))
	if opRes.Refused {
		t.Fatalf("unexpected refusal: %v", opRes.Findings)
	}
	if len(plan.Files) != 0 {
		t.Errorf("no-op update still planned files: %v", planPaths(plan))
	}
	if plan.CommitSubject != "memory a-lesson unchanged" {
		t.Errorf("commit subject = %q, want %q", plan.CommitSubject, "memory a-lesson unchanged")
	}
}

func TestMemoryUpdatePlanRefusesUnknownPath(t *testing.T) {
	files := map[string]string{
		memoryPath("a-lesson"): fixtureMemory("a-lesson"),
	}
	req := validMemoryUpdateRequest()
	req.Path = memoryPath("nonexistent")
	plan, opRes := memoryUpdatePlanFor(t, files, baseMemoryUpdateOp(req))
	if !opRes.Refused {
		t.Fatalf("update of an absent record was not refused")
	}
	if len(plan.Files) != 0 {
		t.Errorf("refused plan still carries files: %v", plan.Files)
	}
}

// TestMemoryUpdatePlanRefusesNonMemoryPath pins the not-a-memory refusal: a
// path that loads as a record source but carries no memory.
func TestMemoryUpdatePlanRefusesNonMemoryPath(t *testing.T) {
	files := map[string]string{
		"docs/changes/active/0003-three.md": fixtureChange(3, "three"),
	}
	req := validMemoryUpdateRequest()
	req.Path = "docs/changes/active/0003-three.md"
	plan, opRes := memoryUpdatePlanFor(t, files, baseMemoryUpdateOp(req))
	if !opRes.Refused {
		t.Fatalf("update of a non-memory record was not refused")
	}
	if len(plan.Files) != 0 {
		t.Errorf("refused plan still carries files: %v", plan.Files)
	}
	if got, want := domainFindingMessage(opRes.Findings, "not-a-memory"), `no memory is present at "docs/changes/active/0003-three.md"`; got != want {
		t.Errorf("not-a-memory message = %q, want %q; findings %v", got, want, opRes.Findings)
	}
}

// planFileBytes returns the planned bytes for path, failing if absent.
func planFileBytes(t *testing.T, plan transaction.MutationPlan, path string) string {
	t.Helper()
	for _, f := range plan.Files {
		if string(f.Path) == path {
			return string(f.Bytes)
		}
	}
	t.Fatalf("path %q not planned; files: %v", path, planPaths(plan))
	return ""
}
