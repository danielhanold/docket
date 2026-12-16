package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/danielhanold/docket/internal/config"
	"github.com/danielhanold/docket/internal/document"
	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/gitcli"
	"github.com/danielhanold/docket/internal/render"
	"github.com/danielhanold/docket/internal/repository/transaction"
)

// This file is the `memory record` and `memory update` planning operations:
// the two manual-authoring mutations over docket memory. `memory
// record` allocates a brand-new canonical memory under an idempotency key;
// `memory update` is a non-allocating edit of an existing memory pinned by
// its exact submitted blob revision. Both refuse with unsupported-config at
// preflight when memory.enabled is not true. Each re-renders the memory
// README/index (includeMemoryIndex) from its in-memory after-state, so the index
// rides in the same commit as the memory record — declared only when its bytes
// change, since the engine refuses a declared path that is not an actual change.
// Neither operation renders or reads the inline board — memories are not a
// board surface — so no board-surface check runs here.

// OperationMemoryRecord and OperationMemoryUpdate are the operation keys the
// two memory mutations record in their result envelopes, transaction
// trailers, and (for record) idempotency digests.
const (
	OperationMemoryRecord = "memory.record"
	OperationMemoryUpdate = "memory.update"
)

// ReasonMemoryDisabled is the stable machine reason both operations report
// when memory.enabled is not true — an unsupported configuration refused at
// preflight before any transaction.
const ReasonMemoryDisabled = "memory-disabled"

// MemoryRecordRequest is the closed, caller-supplied request for one brand-new
// memory. Slug is the caller-chosen canonical slug (shape-validated);
// Topics and Changes are the complete values; Apply and War story are the
// authored section bodies. Authored text rides inside the string fields and is
// never interpolated into any shell command.
type MemoryRecordRequest struct {
	RequestID string   `json:"request_id" docket:"required"`
	Slug      string   `json:"slug" docket:"required"`
	Hook      string   `json:"hook" docket:"required"`
	Topics    []string `json:"topics"`
	Changes   []int    `json:"changes"`
	Apply     string   `json:"apply" docket:"required"`
	WarStory  string   `json:"war_story" docket:"required"`
	// PromotionState is optional: retained (the default when empty) or
	// candidate. promoted is refused — promotion stays a human edit.
	PromotionState string `json:"promotion_state"`
}

// MemoryUpdateRequest is the closed, caller-supplied request for one update.
// Path and Revision pin the exact submitted record. Hook (when non-empty),
// Topics (when non-nil), and Changes (when non-nil) are the complete desired
// values; Sections carries the owned ## Apply / ## War story edits. A request
// whose planned bytes match the current record commits nothing (the engine's
// no-op). PromotionState (when non-empty) is the desired promotion state.
type MemoryUpdateRequest struct {
	Path     string               `json:"path" docket:"required"`
	Revision string               `json:"revision" docket:"required"`
	Hook     string               `json:"hook"`
	Topics   []string             `json:"topics"`
	Changes  []int                `json:"changes"`
	Sections []SectionEditRequest `json:"sections"`
	// PromotionState, when non-empty, is the desired state: retained or
	// candidate. promoted is refused — promotion stays a human edit.
	PromotionState string `json:"promotion_state"`
}

// MemoryResult is the protocol-v1 document both memory operations return. It
// embeds the envelope; the identity fields are populated on a successful apply
// or an idempotent replay (record only), and Findings carries every refusal or
// validation diagnostic (marshalled as [] never null).
type MemoryResult struct {
	Envelope
	Slug     string          `json:"slug,omitempty"`
	Path     string          `json:"path,omitempty"`
	Revision string          `json:"committed_revision,omitempty"`
	Replayed bool            `json:"replayed,omitempty"`
	Findings []StatusFinding `json:"findings"`
}

// HumanText renders the one-line human summary of a memory outcome.
func (r MemoryResult) HumanText() string {
	switch r.Result {
	case ResultApplied:
		return fmt.Sprintf("%s %s (%s) — %s", r.Operation, r.Slug, r.Path, r.Revision)
	default:
		return fmt.Sprintf("%s: %s", r.Operation, r.Result)
	}
}

// newMemoryResult stamps the envelope for opKey and normalizes Findings to an
// empty slice so the array marshals as [] on every path.
func newMemoryResult(opKey string, result Result, r MemoryResult) MemoryResult {
	r.Envelope = NewEnvelope(opKey, result)
	if r.Findings == nil {
		r.Findings = []StatusFinding{}
	}
	return r
}

// memoryReceipt is the canonical receipt persisted with a memory commit and
// replayed verbatim on an idempotent re-run (record). Field order is
// alphabetical so json.Marshal emits the canonical, sorted-key compact form the
// engine's receipt validator requires.
type memoryReceipt struct {
	Op   string `json:"op"`
	Path string `json:"path"`
	Slug string `json:"slug"`
}

// memoryRecordPayload is the request's semantic content — every input that
// governs the produced record — minus the caller-chosen RequestID. It is the
// digest payload.
type memoryRecordPayload struct {
	Slug     string   `json:"slug"`
	Hook     string   `json:"hook"`
	Topics   []string `json:"topics"`
	Changes  []int    `json:"changes"`
	Apply    string   `json:"apply"`
	WarStory string   `json:"war_story"`
	// PromotionState is omitted for an absent or retained state, so a record
	// request made before the field existed replays with the same digest.
	PromotionState string `json:"promotion_state,omitempty"`
}

func memoryRecordSemanticPayload(req MemoryRecordRequest) memoryRecordPayload {
	state := req.PromotionState
	if state == string(domain.PromotionRetained) {
		state = ""
	}
	return memoryRecordPayload{
		Slug:           req.Slug,
		Hook:           req.Hook,
		Topics:         req.Topics,
		Changes:        req.Changes,
		Apply:          req.Apply,
		WarStory:       req.WarStory,
		PromotionState: state,
	}
}

// memoryDir is the directory memory records live in, derived from
// the configured changes directory exactly as corpusPrefixes/classifyCorpusPath
// derive it.
func memoryDir(eff config.Effective) string {
	return path.Join(eff.ChangesDir.Value, "memory")
}

// requireMemoryEnabled refuses at preflight when memory.enabled is not true:
// an unsupported configuration for either memory operation, refused before any
// transaction runs.
func requireMemoryEnabled(eff config.Effective) error {
	if !eff.Memory.Enabled.Value {
		return &planningError{
			Result:  ResultUnsupportedConfig,
			Reason:  ReasonMemoryDisabled,
			Message: "memory.enabled is not true; memory record/update are unsupported in this configuration",
		}
	}
	return nil
}

// MemoryRecordOp validates the request, pins authoritative context, refuses if
// docket memory is disabled, and drives one atomic transaction that lands a canonical
// new memory. Every failure that predates the transaction (bad request
// shape, memory disabled) returns without an engine call.
func MemoryRecordOp(ctx context.Context, deps PlanningDeps, repoDir string, req MemoryRecordRequest) MemoryResult {
	if findings := validateMemoryRecordShape(req); len(findings) > 0 {
		return newMemoryResult(OperationMemoryRecord, ResultInvalidInput, MemoryResult{Findings: findings})
	}

	pin, err := deps.Reader.PinContext(ctx, repoDir)
	if err != nil {
		result, reason := classifyStatusError(ctx, err)
		return newMemoryResult(OperationMemoryRecord, result, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(reason), err.Error())}})
	}
	eff := pin.Config.Effective

	if err := requireMemoryEnabled(eff); err != nil {
		return memoryPreflightRefusal(OperationMemoryRecord, err)
	}

	digest, err := canonicalDigest(OperationMemoryRecord, memoryRecordSemanticPayload(req))
	if err != nil {
		return newMemoryResult(OperationMemoryRecord, ResultInternalError, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(ReasonStatusInternalError), err.Error())}})
	}

	repo, err := deps.Client.Discover(ctx, gitcli.DiscoverOptions{InvocationPath: repoDir})
	if err != nil {
		result, reason := classifyStatusError(ctx, classifyGitFailure(err))
		return newMemoryResult(OperationMemoryRecord, result, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(reason), err.Error())}})
	}

	op := memoryRecordOp{
		req:       req,
		eff:       eff,
		clock:     deps.Clock,
		memoryDir: memoryDir(eff),
	}

	res, execErr := deps.Engine.Execute(ctx, transaction.Request{
		Repository:  repo,
		Remote:      metadataRemote(pin.Layout),
		TargetRef:   metadataRef(pin.Layout),
		Idempotency: &transaction.IdempotencyKey{RequestID: req.RequestID, Digest: digest},
		Loader:      newPlanningLoader(eff),
		Operation:   op,
	})

	// A refusal from record is request-shaped (a caller-chosen slug that
	// collides with an existing memory), so the refusal maps onto invalid-input.
	result, replayed := mapOutcome(res, execErr, ResultInvalidInput)
	out := MemoryResult{Findings: findingsToStatus(res.Findings)}
	if result == ResultApplied {
		if rec, ok := decodeMemoryReceipt(res.Receipt); ok {
			out.Slug = rec.Slug
			out.Path = rec.Path
		}
		out.Revision = string(res.AppliedCommit)
		out.Replayed = replayed
	}
	r := newMemoryResult(OperationMemoryRecord, result, out)
	r.Failure = failureStatus(res, execErr)
	return r
}

// MemoryUpdate validates the request, pins authoritative context, refuses if
// docket memory is disabled, and drives one atomic transaction that edits the pinned
// memory. Every failure that predates the transaction (bad request shape,
// memory disabled) returns without an engine call.
func MemoryUpdate(ctx context.Context, deps PlanningDeps, repoDir string, req MemoryUpdateRequest) MemoryResult {
	if findings := validateMemoryUpdateShape(req); len(findings) > 0 {
		return newMemoryResult(OperationMemoryUpdate, ResultInvalidInput, MemoryResult{Findings: findings})
	}

	pin, err := deps.Reader.PinContext(ctx, repoDir)
	if err != nil {
		result, reason := classifyStatusError(ctx, err)
		return newMemoryResult(OperationMemoryUpdate, result, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(reason), err.Error())}})
	}
	eff := pin.Config.Effective

	if err := requireMemoryEnabled(eff); err != nil {
		return memoryPreflightRefusal(OperationMemoryUpdate, err)
	}

	repo, err := deps.Client.Discover(ctx, gitcli.DiscoverOptions{InvocationPath: repoDir})
	if err != nil {
		result, reason := classifyStatusError(ctx, classifyGitFailure(err))
		return newMemoryResult(OperationMemoryUpdate, result, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(reason), err.Error())}})
	}

	op := memoryUpdateOp{
		req:   req,
		eff:   eff,
		clock: deps.Clock,
	}

	res, execErr := deps.Engine.Execute(ctx, transaction.Request{
		Repository: repo,
		Remote:     metadataRemote(pin.Layout),
		TargetRef:  metadataRef(pin.Layout),
		Expected: []transaction.EntityExpectation{{
			Path:     gitcli.RepoPath(req.Path),
			Revision: transaction.ExpectedRevision{Kind: transaction.RevisionBlob, ObjectID: gitcli.ObjectID(req.Revision)},
		}},
		Loader:    newPlanningLoader(eff),
		Operation: op,
	})

	// A refusal from update is state-shaped (an absent or mistyped record), so
	// the refusal maps onto invalid-state.
	result, _ := mapOutcome(res, execErr, ResultInvalidState)
	out := MemoryResult{Findings: findingsToStatus(res.Findings)}
	if result == ResultApplied {
		if rec, ok := decodeMemoryReceipt(res.Receipt); ok {
			out.Slug = rec.Slug
			out.Path = rec.Path
		}
		out.Revision = string(res.AppliedCommit)
	}
	r := newMemoryResult(OperationMemoryUpdate, result, out)
	r.Failure = failureStatus(res, execErr)
	return r
}

// memoryPreflightRefusal folds a preflight *planningError into a result
// document, or reports an internal error for any other error.
func memoryPreflightRefusal(opKey string, err error) MemoryResult {
	if pe, ok := asPlanningError(err); ok {
		return newMemoryResult(opKey, pe.Result, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(pe.Reason), pe.Message)}})
	}
	return newMemoryResult(opKey, ResultInternalError, MemoryResult{Findings: []StatusFinding{memoryFinding(FindingCode(ReasonStatusInternalError), err.Error())}})
}

// memoryFinding builds one error-severity request-shape finding from a
// registry FindingCode. TestNoInlineFindingCodeLiterals lists it among the
// finding constructors, so a string-literal first argument reddens the guard.
func memoryFinding(code FindingCode, msg string) StatusFinding {
	return StatusFinding{Code: string(code), Severity: string(domain.SeverityError), Message: msg}
}

// decodeMemoryReceipt decodes a persisted or replayed receipt into its
// identity fields.
func decodeMemoryReceipt(b []byte) (memoryReceipt, bool) {
	if len(b) == 0 {
		return memoryReceipt{}, false
	}
	var rec memoryReceipt
	if err := json.Unmarshal(b, &rec); err != nil {
		return memoryReceipt{}, false
	}
	return rec, true
}

// validateMemoryRecordShape runs the configuration-independent request checks:
// the idempotency id shape, the slug grammar, the required authored fields, and
// the collection shapes.
func validateMemoryRecordShape(req MemoryRecordRequest) []StatusFinding {
	var findings []StatusFinding
	addShape := func(code FindingCode, msg string) {
		findings = append(findings, memoryFinding(code, msg))
	}

	if !validRequestID(req.RequestID) {
		addShape(FCInvalidRequestID, "request_id must be 8–128 ASCII characters matching ^[A-Za-z0-9][A-Za-z0-9._-]*$")
	}
	if !domain.ValidSlugToken(req.Slug) {
		addShape(FCInvalidSlug, fmt.Sprintf("slug %q is not a valid record slug", req.Slug))
	}
	for _, f := range []struct {
		name string
		val  string
		code FindingCode
	}{
		{"hook", req.Hook, FCEmptyHook}, {"apply", req.Apply, FCEmptyApply}, {"war_story", req.WarStory, FCEmptyWarStory},
	} {
		if strings.TrimSpace(f.val) == "" {
			addShape(f.code, f.name+" must be non-empty")
		}
	}
	findings = append(findings, validateHookLine(req.Hook)...)
	findings = append(findings, validateIDCollection("changes", req.Changes, FCInvalidChanges, FCDuplicateChanges)...)
	findings = append(findings, validateTopics(req.Topics)...)
	findings = append(findings, validatePromotionState(req.PromotionState)...)
	return findings
}

// validateMemoryUpdateShape runs the pinned-entity request checks: a non-empty
// path and revision, the owned-section edits, and the collection shapes.
func validateMemoryUpdateShape(req MemoryUpdateRequest) []StatusFinding {
	var findings []StatusFinding
	if strings.TrimSpace(req.Path) == "" {
		findings = append(findings, memoryFinding(FCEmptyPath, "path must name the memory's current canonical record path"))
	}
	if strings.TrimSpace(req.Revision) == "" {
		findings = append(findings, memoryFinding(FCEmptyRevision, "revision must be the exact full blob object id of the submitted record"))
	}
	findings = append(findings, validateMemorySections(req.Sections)...)
	findings = append(findings, validateHookLine(req.Hook)...)
	findings = append(findings, validateIDCollection("changes", req.Changes, FCInvalidChanges, FCDuplicateChanges)...)
	findings = append(findings, validateTopics(req.Topics)...)
	findings = append(findings, validatePromotionState(req.PromotionState)...)
	return findings
}

// validatePromotionState accepts an absent, retained, or candidate state.
// promoted is refused with a message naming the human edit it needs; any other
// value is outside the closed set.
func validatePromotionState(s string) []StatusFinding {
	switch domain.PromotionState(s) {
	case "", domain.PromotionRetained, domain.PromotionCandidate:
		return nil
	case domain.PromotionPromoted:
		return []StatusFinding{memoryFinding(FCInvalidPromotionState,
			`promotion_state "promoted" is a human edit: promoting a memory needs promoted_to and an edit to the agent-instructions file, so record or update it as retained or candidate`)}
	default:
		return []StatusFinding{memoryFinding(FCInvalidPromotionState,
			fmt.Sprintf("promotion_state %q must be retained or candidate", s))}
	}
}

// hasLineBreak reports whether s holds a newline or carriage return. The hook
// and every topic render into a single memory index row, so a line break would
// split the row and could inject a fake heading.
func hasLineBreak(s string) bool {
	return strings.ContainsAny(s, "\n\r")
}

// validateHookLine refuses a hook that spans more than one line.
func validateHookLine(hook string) []StatusFinding {
	if hasLineBreak(hook) {
		return []StatusFinding{memoryFinding(FCInvalidHook, "hook must be a single line: it must not contain a newline or carriage return")}
	}
	return nil
}

// validateTopics reports every blank topic entry — a topic must carry text —
// and every topic that spans more than one line.
func validateTopics(topics []string) []StatusFinding {
	var findings []StatusFinding
	for _, tpc := range topics {
		if strings.TrimSpace(tpc) == "" {
			findings = append(findings, memoryFinding(FCInvalidTopics, "topics must not contain a blank entry"))
		} else if hasLineBreak(tpc) {
			findings = append(findings, memoryFinding(FCInvalidTopics, "each topic must be a single line: it must not contain a newline or carriage return"))
		}
	}
	return findings
}

// validateMemorySections checks each section edit against the owned memory
// headings and the intent grammar, enforcing the empty-Markdown rule for
// non-replace intents — the same rules render.ApplySectionEdits enforces,
// surfaced here as request-shape findings so a malformed request never reaches
// the engine.
func validateMemorySections(sections []SectionEditRequest) []StatusFinding {
	owned := make(map[string]bool, len(render.MemoryOwnedHeadings))
	for _, h := range render.MemoryOwnedHeadings {
		owned[h] = true
	}
	var findings []StatusFinding
	for _, s := range sections {
		if !owned[s.Heading] {
			findings = append(findings, memoryFinding(FCInvalidSectionHeading,
				fmt.Sprintf("section heading %q is not an owned memory heading", s.Heading)))
			continue
		}
		switch render.SectionIntent(s.Intent) {
		case render.SectionPreserve, render.SectionRemove:
			if s.Markdown != "" {
				findings = append(findings, memoryFinding(FCInvalidSectionMarkdown,
					fmt.Sprintf("intent %q for %q must carry empty markdown", s.Intent, s.Heading)))
			}
		case render.SectionReplace:
			// Markdown may be non-empty.
		default:
			findings = append(findings, memoryFinding(FCInvalidSectionIntent,
				fmt.Sprintf("section intent %q must be one of preserve, replace, remove", s.Intent)))
		}
	}
	return findings
}

// stringSeqValue renders a string slice as a flow sequence of quoted scalars; an
// empty slice renders "[]", never null.
func stringSeqValue(ss []string) document.Value {
	items := make([]document.Value, len(ss))
	for i, s := range ss {
		items[i] = document.String(s)
	}
	return document.Seq(items...)
}

// memoryRecordOp is the SemanticOperation the engine drives per attempt for a
// new memory. Every field is fixed before the transaction; the duplicate-slug
// gate and serialization re-run from the attempt's own fresh state.
type memoryRecordOp struct {
	req       MemoryRecordRequest
	eff       config.Effective
	clock     transaction.Clock
	memoryDir string
}

func (o memoryRecordOp) Key() transaction.OperationKey { return OperationMemoryRecord }

// Plan refuses when a memory with the requested slug already exists, then
// serializes one canonical memory and plans its create, plus the memory index
// re-rendered over the after-state (the attempt snapshot's memories and the new
// one) whenever its bytes change — always on a store with no index yet.
func (o memoryRecordOp) Plan(ctx context.Context, st transaction.AttemptState) (transaction.MutationPlan, transaction.OperationResult, error) {
	snap := st.State.Snapshot

	if _, out := snap.Memory(o.req.Slug); out == domain.LookupFound {
		return refuseMemory("duplicate-slug", fmt.Sprintf("a memory with slug %q already exists", o.req.Slug))
	}

	recordBytes, err := render.MemoryRecord(render.NewMemoryRecord{
		Slug:      o.req.Slug,
		Hook:      o.req.Hook,
		Topics:    o.req.Topics,
		Changes:   toChangeIDs(o.req.Changes),
		Created:   o.clock.Now().UTC(),
		Apply:     o.req.Apply,
		WarStory:  o.req.WarStory,
		Promotion: domain.PromotionState(o.req.PromotionState),
	})
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory record: serializing record: %w", err)
	}

	recPath := path.Join(o.memoryDir, o.req.Slug+".md")
	receipt, err := json.Marshal(memoryReceipt{Op: OperationMemoryRecord, Path: recPath, Slug: o.req.Slug})
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory record: encoding receipt: %w", err)
	}

	files := []transaction.FileMutation{
		{Path: gitcli.RepoPath(recPath), Kind: transaction.MutationCreate, Bytes: recordBytes},
	}
	promotion := domain.PromotionState(o.req.PromotionState)
	if promotion == "" {
		promotion = domain.PromotionRetained
	}
	after := append(snap.Memories(), domain.NewMemory(domain.MemorySpec{
		Slug: o.req.Slug, Hook: o.req.Hook, Topics: o.req.Topics, Promotion: promotion, Path: recPath,
	}))
	if err := includeMemoryIndex(ctx, st.Tree, memoryIndexPath(o.eff), after, &files); err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory record: %w", err)
	}

	return transaction.MutationPlan{
		Files:         files,
		CommitSubject: fmt.Sprintf("memory %s recorded", o.req.Slug),
		Receipt:       receipt,
	}, transaction.OperationResult{}, nil
}

// memoryUpdateOp is the SemanticOperation the engine drives per attempt for an
// edit. Every field is fixed before the transaction; the source lookup, section
// splicing, field patching, and no-op comparison re-run from fresh state.
type memoryUpdateOp struct {
	req   MemoryUpdateRequest
	eff   config.Effective
	clock transaction.Clock
}

func (o memoryUpdateOp) Key() transaction.OperationKey { return OperationMemoryUpdate }

// Plan applies the section edits and the complete-desired field values over the
// exact source bytes, then bumps `updated` and plans one replace — unless the
// planned content is byte-identical to the source, in which case it returns an
// empty plan (the engine's no-op) so `updated` is not spuriously bumped. On a
// real change it also re-renders the memory index over the after-state (the
// attempt snapshot with this memory edited), declaring it only when its bytes
// change: an edit the index cannot see, over a current index, plans the record
// alone.
func (o memoryUpdateOp) Plan(ctx context.Context, st transaction.AttemptState) (transaction.MutationPlan, transaction.OperationResult, error) {
	snap := st.State.Snapshot

	src, ok := st.State.Sources[o.req.Path]
	if !ok {
		return refuseMemory("path-mismatch", fmt.Sprintf("no memory record source loaded at %q", o.req.Path))
	}
	slug := memorySlugAtPath(snap, o.req.Path)
	if slug == "" {
		return refuseMemory("not-a-memory", fmt.Sprintf("no memory is present at %q", o.req.Path))
	}
	// Demotion, like promotion, is a human edit: a promoted memory's state is
	// never moved by a request, whatever state it asks for.
	if o.req.PromotionState != "" && memoryHasPromotion(snap, slug, domain.PromotionPromoted) {
		return refuseMemory(string(FCInvalidPromotionState), fmt.Sprintf(
			`memory %q is promoted, and demoting it is a human edit: clear promoted_to and remove it from the agent-instructions file by hand, or omit promotion_state`, slug))
	}

	// Splice the owned authored sections first, over the exact source bytes.
	edited, err := render.ApplySectionEdits(src, render.MemoryOwnedHeadings, toSectionEdits(o.req.Sections))
	if err != nil {
		return refuseMemory("section-edit-failed", err.Error())
	}

	// Patch the complete-desired typed fields. `updated` is intentionally NOT
	// set here: it is bumped only after the no-op comparison confirms some
	// semantic input actually changed.
	doc1, err := document.Parse(edited)
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory update: reparsing edited record: %w", err)
	}
	var ps document.PatchSet
	if strings.TrimSpace(o.req.Hook) != "" {
		ps.SetField("hook", document.String(o.req.Hook))
	}
	if o.req.Topics != nil {
		ps.SetField("topics", stringSeqValue(o.req.Topics))
	}
	if o.req.Changes != nil {
		ps.SetField("changes", intSeqValue(o.req.Changes))
	}
	// A request that re-sends the record's current state patches nothing, so
	// an unquoted `promotion_state: retained` is not rewritten into a commit.
	if o.req.PromotionState != "" && !memoryHasPromotion(snap, slug, domain.PromotionState(o.req.PromotionState)) {
		ps.SetField("promotion_state", document.String(o.req.PromotionState))
	}
	intermediate, err := doc1.Apply(ps)
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory update: patching record fields: %w", err)
	}

	receipt, err := json.Marshal(memoryReceipt{Op: OperationMemoryUpdate, Path: o.req.Path, Slug: slug})
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory update: encoding receipt: %w", err)
	}

	// No semantic input differs from the current record: commit nothing (the
	// engine's no-op). An empty plan still carries a valid subject/receipt so
	// validatePlan passes; the engine short-circuits before materializing.
	if bytes.Equal(intermediate, src) {
		return transaction.MutationPlan{
			CommitSubject: fmt.Sprintf("memory %s unchanged", slug),
			Receipt:       receipt,
		}, transaction.OperationResult{}, nil
	}

	// Some input changed: bump `updated` and plan the replace.
	doc2, err := document.Parse(intermediate)
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory update: reparsing patched record: %w", err)
	}
	var ps2 document.PatchSet
	ps2.SetField("updated", document.String(o.clock.Now().UTC().Format("2006-01-02")))
	finalBytes, err := doc2.Apply(ps2)
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory update: stamping updated: %w", err)
	}

	files := []transaction.FileMutation{
		{Path: gitcli.RepoPath(o.req.Path), Kind: transaction.MutationReplace, Bytes: finalBytes},
	}
	after := snap.Memories()
	for i, m := range after {
		if m.Path() == o.req.Path {
			after[i] = memoryAfterUpdate(m, o.req)
		}
	}
	if err := includeMemoryIndex(ctx, st.Tree, memoryIndexPath(o.eff), after, &files); err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("memory update: %w", err)
	}

	return transaction.MutationPlan{
		Files:         files,
		CommitSubject: fmt.Sprintf("memory %s updated", slug),
		Receipt:       receipt,
	}, transaction.OperationResult{}, nil
}

// memorySlugAtPath returns the slug of the memory whose canonical path is p,
// or "" when no memory is present at that path.
func memorySlugAtPath(snap domain.Snapshot, p string) string {
	for _, l := range snap.Memories() {
		if l.Path() == p {
			return l.Slug()
		}
	}
	return ""
}

// memoryAfterUpdate is m as req leaves it, for rendering the index: Hook when
// non-blank, Topics when non-nil, and Promotion when non-empty override the
// snapshot's values exactly as memoryUpdateOp.Plan patches them; every other
// field carries over.
func memoryAfterUpdate(m domain.Memory, req MemoryUpdateRequest) domain.Memory {
	spec := domain.MemorySpec{
		Slug:       m.Slug(),
		Hook:       m.Hook(),
		Topics:     m.Topics(),
		Changes:    m.Changes(),
		Created:    m.Created(),
		Updated:    m.Updated(),
		Promotion:  m.Promotion(),
		PromotedTo: m.PromotedTo(),
		Content:    m.Content(),
		Path:       m.Path(),
	}
	if strings.TrimSpace(req.Hook) != "" {
		spec.Hook = req.Hook
	}
	if req.Topics != nil {
		spec.Topics = req.Topics
	}
	if req.PromotionState != "" {
		spec.Promotion = domain.PromotionState(req.PromotionState)
	}
	return domain.NewMemory(spec)
}

// memoryHasPromotion reports whether the memory with slug already carries
// state in the attempt snapshot.
func memoryHasPromotion(snap domain.Snapshot, slug string, state domain.PromotionState) bool {
	l, out := snap.Memory(slug)
	return out == domain.LookupFound && l.Promotion() == state
}

// refuseMemory builds a refusing OperationResult carrying one finding — a
// helper for the Plan closures' domain refusals.
func refuseMemory(code, msg string) (transaction.MutationPlan, transaction.OperationResult, error) {
	return transaction.MutationPlan{}, transaction.OperationResult{
		Refused: true,
		Findings: []domain.Finding{{
			Code:     code,
			Severity: domain.SeverityError,
			Entity:   domain.EntityRef{Kind: domain.EntityMemory},
			Detail:   map[string]string{"message": msg},
		}},
	}, nil
}
